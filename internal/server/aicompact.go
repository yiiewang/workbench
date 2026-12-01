package server

// 长会话压缩（P1）：把"即将被前端预算裁掉的旧轮次"交给模型摘要成一段短上下文，
// 摘要与覆盖水位随会话存库（ai_sessions.summary / summary_upto），后续每轮作为
// 前缀注入。与截断的区别在于：约束与已定结论被保留，而不是整段丢弃。
//
// 分工：前端负责判断"这一轮装不下了"，后端负责摘要与落库，避免把模型调用暴露到前端。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
)

const (
	// aiCompactKeepRounds 压缩时保留最近多少轮不纳入摘要（原文继续逐轮发送）
	aiCompactKeepRounds = 4
	// aiCompactKeepRoundsMax 请求可指定的保留轮次上限
	aiCompactKeepRoundsMax = 10
	// aiCompactMaxPromptRunes 单次摘要的输入上限：超出部分不并入，水位只推进到
	// 实际并入的最后一条，剩余留给下一次压缩
	aiCompactMaxPromptRunes = 24000
	// aiCompactMsgRunes 单条消息进入摘要前的截断长度
	aiCompactMsgRunes = 2000
	// aiCompactTimeout 压缩调用的总超时
	aiCompactTimeout = 90 * time.Second
	// aiCompactMaxTokens 摘要输出上限：推理模型会先消耗一段思考 token，
	// 配额太小会出现 finish_reason=length 但正文为空。摘要本身要求不超过 600 字，
	// 这里留出思考开销（也因为 compact 请求显式关掉了 thinking）
	aiCompactMaxTokens = 4000
)

// aiCompactPromptLite 摘要指令：只做整理，不改写事实，重点保住约束与结论。
const aiCompactPromptLite = `你在为一段长期对话生成"压缩摘要"。这段摘要会替代被裁掉的旧消息，作为后续每一轮的上下文前缀，因此必须让模型在不看原文的情况下仍能正确遵守此前的要求。

要求：
1. 完整保留用户已确认的需求、约束与偏好，优先保留原话（例如"只改 master""不要动 site/"）；
2. 保留已经得出的结论、做出的决定，以及仍未完成的事项；
3. 丢弃寒暄、重复确认、试错过程与工具调用的过程细节；
4. 不编造原文没有的信息，不确定的内容直接省略，不要猜测；
5. 用简洁条目输出，不要客套与总结性评论，不超过 600 字。`

// aiCompactMsg 参与摘要的会话消息（只取摘要所需字段）
type aiCompactMsg struct {
	ClientMsgID string `json:"clientMsgId"`
	Role        string `json:"role"`
	Content     string `json:"content"`
}

type aiCompactBody struct {
	// Gateway 跟随用户当前选择的模型网关；空 = 默认网关
	Gateway string `json:"gateway"`
	// KeepRounds 保留多少轮原文（0 = 用默认值）
	KeepRounds int `json:"keepRounds"`
}

// aiCompactResult 压缩结果：未压缩时也返回库里已有的摘要，前端统一按此更新本地状态
type aiCompactResult struct {
	Compacted bool   `json:"compacted"`
	Summary   string `json:"summary"`
	Upto      string `json:"upto"`
	Rounds    int    `json:"rounds"` // 本次并入摘要的消息条数
}

// handleAISessionCompact POST /api/ai/sessions/{id}/compact
func (s *Server) handleAISessionCompact(ctx iris.Context) {
	if !s.cfg.AI.Enabled() {
		writeFail(ctx, http.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}
	var req aiCompactBody
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)
	if !ok {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "unknown or unavailable gateway: "+req.Gateway)
		return
	}
	id, ok := pathID(ctx)
	if !ok {
		return
	}
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	sess, exists, err := s.db.GetAISession(ctx.Request().Context(), orgID, userID, id)
	if err != nil {
		serverError(ctx, "get ai session failed", err)
		return
	}
	if !exists {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	var msgs []aiCompactMsg
	if len(sess.Messages) > 0 {
		if err := json.Unmarshal(sess.Messages, &msgs); err != nil {
			serverError(ctx, "decode session messages failed", err)
			return
		}
	}

	keep := req.KeepRounds
	if keep <= 0 {
		keep = aiCompactKeepRounds
	}
	if keep > aiCompactKeepRoundsMax {
		keep = aiCompactKeepRoundsMax
	}

	start, found := aiCompactStart(msgs, sess.SummaryUpto)
	prevSummary := sess.Summary
	if !found {
		// 水位消息已不存在（被删除或换了库）：旧摘要无法核对，丢弃重来
		prevSummary = ""
	}
	cutoff := aiCompactCutoff(msgs, keep)
	if start >= cutoff {
		// 没有"装不下且未摘要"的部分：原样返回，前端据此继续用现有摘要
		writeOK(ctx, aiCompactResult{Compacted: false, Summary: sess.Summary, Upto: sess.SummaryUpto})
		return
	}

	body, upto, used := aiCompactBuildInput(msgs[start:cutoff], prevSummary)
	if used == 0 {
		writeOK(ctx, aiCompactResult{Compacted: false, Summary: sess.Summary, Upto: sess.SummaryUpto})
		return
	}

	cctx, cancel := context.WithTimeout(aiToolRunCtx(ctx), aiCompactTimeout)
	defer cancel()
	msg, finish, err := s.aiChatCompletionWith(cctx, gw, map[string]any{
		"messages": []aiMessage{
			{Role: "system", Content: aiCompactPromptLite},
			{Role: "user", Content: body},
		},
		"max_tokens": aiCompactMaxTokens,
		// 摘要是纯整理任务，不需要推理；全局 thinking:true 会把 token 耗在思考上
		"_thinking": false,
	})
	if err != nil {
		serverError(ctx, "ai compact failed", err, "session", id)
		return
	}
	summary := strings.TrimSpace(msg.Content)
	if summary == "" {
		// 带上 finish 与思考字数：区分"思考耗光配额"和"上游真的没回内容"
		writeFailMsg(ctx, iris.StatusBadGateway, CodeInternalError, fmt.Sprintf(
			"compact returned empty summary (finish=%s, reasoning=%d chars)", finish, runeLen(msg.ReasoningContent)))
		return
	}
	if err := s.db.SaveAISessionSummary(ctx.Request().Context(), orgID, userID, id, summary, upto); err != nil {
		serverError(ctx, "save session summary failed", err)
		return
	}
	slog.Info("ai session compacted", "session", id, "user", userID,
		"rounds", used, "summary_runes", runeLen(summary))
	writeOK(ctx, aiCompactResult{Compacted: true, Summary: summary, Upto: upto, Rounds: used})
}

// aiCompactStart 返回未被摘要覆盖的第一条消息下标；水位为空或找不到时从头开始。
func aiCompactStart(msgs []aiCompactMsg, upto string) (int, bool) {
	if upto == "" {
		return 0, true
	}
	for i, m := range msgs {
		if m.ClientMsgID == upto {
			return i + 1, true
		}
	}
	return 0, false
}

// aiCompactCutoff 返回保留区间的起点：最后 keep 轮（以 user 消息为一轮之首）的
// 第一条消息下标。轮数不足时返回 0，表示没有可压缩内容。
func aiCompactCutoff(msgs []aiCompactMsg, keep int) int {
	seen := 0
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role != "user" {
			continue
		}
		seen++
		if seen == keep {
			return i
		}
	}
	return 0
}

// aiCompactBuildInput 拼出摘要输入：沿用旧摘要 + 逐条追加新对话（工具结果不并入，
// 只保留用户与助手的正文）。超过输入上限即停止，返回实际并入的最后一条 clientMsgId。
func aiCompactBuildInput(msgs []aiCompactMsg, prevSummary string) (body, upto string, used int) {
	var b strings.Builder
	if strings.TrimSpace(prevSummary) != "" {
		b.WriteString("已有摘要（继续沿用并并入新内容）：\n")
		b.WriteString(strings.TrimSpace(prevSummary))
		b.WriteString("\n\n")
	}
	b.WriteString("需要并入摘要的新对话：\n")
	budget := aiCompactMaxPromptRunes - runeLen(b.String())

	last := ""
	for _, m := range msgs {
		if m.Role != "user" && m.Role != "assistant" {
			continue // 工具结果与系统消息不进摘要
		}
		content := strings.TrimSpace(m.Content)
		if content == "" {
			continue
		}
		if runeLen(content) > aiCompactMsgRunes {
			content = truncateRunes(content, aiCompactMsgRunes) + "…"
		}
		line := aiCompactRoleLabel(m.Role) + "：" + content + "\n"
		if runeLen(line) > budget {
			if last == "" {
				// 第一条就超限：硬截断也纳入，否则永远无法推进水位
				b.WriteString(truncateRunes(line, budget))
				last = m.ClientMsgID
				used++
			}
			break
		}
		b.WriteString(line)
		budget -= runeLen(line)
		last = m.ClientMsgID
		used++
	}
	return b.String(), last, used
}

func aiCompactRoleLabel(role string) string {
	switch role {
	case "assistant":
		return "助手"
	case "system":
		return "系统"
	default:
		return "用户"
	}
}

// truncateRunes 按 rune 截断（避免切坏多字节字符）
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
