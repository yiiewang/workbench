package server

// 记忆自动整理：每轮对话结束后在后台跑一次抽取，把这一轮里值得长期留下的事实、
// 偏好与决定写进 memories；与此前记忆重复的改写、确认过时的删掉。
//
// 为什么不让主对话顺手记：主对话是流式回答，让它分心产出结构化操作会污染正文；
// 独立一次调用只读对话摘要，不参与回答，失败也不影响用户（只记日志）。
// 写入与改写复用 remember / update_memory 背后的同一套 db 接口，不另开旁路。

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

const (
	// aiMemoryExtractTimeout 单次抽取调用的总超时（后台跑，不阻塞对话）
	aiMemoryExtractTimeout = 60 * time.Second
	// aiMemoryExtractMaxTokens 输出上限：一次最多几条 op，留一点思考余量
	aiMemoryExtractMaxTokens = 1200
	// aiMemoryExtractMaxOps 一次抽取最多落几条（模型偶尔会把整段对话拆成十条）
	aiMemoryExtractMaxOps = 4
	// aiMemoryExtractInputRunes 输入正文上限（用户话 + 回答）
	aiMemoryExtractInputRunes = 6000
	// aiMemoryExtractMinUserRunes 太短的一轮（"好""继续"）不值得花一次调用
	aiMemoryExtractMinUserRunes = 6
	// aiMemoryExtractRecallLimit 作为上下文带上的已有记忆条数
	aiMemoryExtractRecallLimit = 10
	// aiMemorySource 自动抽取写入的 source，与用户主动 remember 的 chat/job 区分开
	aiMemorySource = "auto"
)

// aiMemoryExtractPrompt 抽取指令：只记结论，输出严格 JSON。
const aiMemoryExtractPrompt = `你在做「对话记忆整理」。输入是用户与助手刚刚完成的一轮对话，以及此前的相关记忆。
只保留三类内容：
1. 用户明确表达的偏好、规矩、约束（例如"周报用 Markdown""不要动 site/"）；
2. 已经做出的决定与得出的结论；
3. 以后还需要跟进的事。
不要记：一次性的操作细节、寒暄、临时代码片段、没有被确认的猜测、与本轮无关的闲聊。

输出严格 JSON，不要 markdown 代码块，不要任何解释：
{"ops":[]}
每个 op 是以下三种之一：
{"op":"add","content":"一句话事实","kind":"fact|preference|decision|todo","tags":["标签"],"pinned":false}
{"op":"update","id":12,"content":"改写后的完整正文","kind":"preference","tags":["标签"],"pinned":true}
{"op":"delete","id":13}
规则：
- content 必须是完整陈述句，脱离上下文也能读懂（把"这个/那个/上面说的"换成具体名词）；
- 只有用户明确强调过的硬规矩才 pinned=true，其余一律 false；
- 与已有记忆是同一件事、只是措辞或细节更新 → 用 update（id 取已有记忆的 id），不要 add 一条近似的；
- 已有记忆确认过时或被否定 → delete；
- 没有值得记的内容就输出 {"ops":[]}；一次最多 4 条。`

// aiMemoryOp 一条抽取结果。update 用指针字段区分"没传"与"显式改成 false/空"。
type aiMemoryOp struct {
	Op      string   `json:"op"`
	ID      int64    `json:"id"`
	Content string   `json:"content"`
	Kind    string   `json:"kind"`
	Tags    []string `json:"tags"`
	Pinned  *bool    `json:"pinned"`
}

type aiMemoryOpList struct {
	Ops []aiMemoryOp `json:"ops"`
}

// asyncExtractMemories 异步跑一次抽取：从请求 ctx 上剥掉取消信号（对话结束时
// runCtx 会被 cancel），套自己的超时。失败只记日志，不影响对话结果。
func (s *Server) asyncExtractMemories(ctx context.Context, orgID, userID int64, gw config.ChatGateway,
	sessionID, userText, answer string) {
	if s.db == nil || s.cfg == nil || orgID == 0 || userID == 0 {
		return
	}
	if !s.cfg.AI.Chat.MemoryExtractEnabled() {
		return
	}
	if runeLen(strings.TrimSpace(userText)) < aiMemoryExtractMinUserRunes || strings.TrimSpace(answer) == "" {
		return
	}
	base := context.WithoutCancel(ctx)
	go func() {
		runCtx, cancel := context.WithTimeout(base, aiMemoryExtractTimeout)
		defer cancel()
		n, err := s.extractMemories(runCtx, orgID, userID, gw, sessionID, userText, answer)
		if err != nil {
			slog.Warn("memory extract failed", "org", orgID, "user", userID, "err", err)
			return
		}
		if n > 0 {
			slog.Info("memory extract applied", "org", orgID, "user", userID, "ops", n)
		}
	}()
}

// extractMemories 同步执行一次抽取并落库，返回实际生效的 op 数（测试直接调它）。
func (s *Server) extractMemories(ctx context.Context, orgID, userID int64, gw config.ChatGateway,
	sessionID, userText, answer string) (int, error) {
	// 候选记忆取「pinned + 最近若干条」而不是按本轮原话检索：
	// SearchMemories 的关键词是整串 LIKE，用户一句话那么长基本命不中任何条目。
	candidates, err := s.db.SearchMemories(ctx, orgID, userID, "", aiMemoryExtractRecallLimit)
	if err != nil {
		return 0, err
	}
	msg, _, err := s.aiChatCompletionWith(ctx, gw, map[string]any{
		"messages": []aiMessage{
			{Role: "system", Content: aiMemoryExtractPrompt},
			{Role: "user", Content: aiMemoryExtractInput(candidates, userText, answer)},
		},
		"max_tokens": aiMemoryExtractMaxTokens,
		// 纯整理任务：思考 token 只会挤掉正文，且这里本就没有推理需求
		"_thinking": false,
	})
	if err != nil {
		return 0, err
	}
	ops := parseAIMemoryOps(msg.Content)
	if len(ops) == 0 {
		return 0, nil
	}
	if len(ops) > aiMemoryExtractMaxOps {
		ops = ops[:aiMemoryExtractMaxOps]
	}
	return s.applyMemoryOps(ctx, orgID, userID, sessionID, ops), nil
}

// aiMemoryExtractInput 组装抽取输入：已有相关记忆（带 id，供 update/delete 引用）+ 本轮对话
func aiMemoryExtractInput(candidates []db.Memory, userText, answer string) string {
	var b strings.Builder
	b.WriteString("## 已有相关记忆\n")
	if len(candidates) == 0 {
		b.WriteString("（无）\n")
	}
	for _, m := range candidates {
		b.WriteString("- id=" + strconv.FormatInt(m.ID, 10) + " [" + m.Kind + "] " + m.Content)
		if len(m.Tags) > 0 {
			b.WriteString("（" + strings.Join(m.Tags, "、") + "）")
		}
		if m.Pinned {
			b.WriteString(" [pinned]")
		}
		b.WriteString("\n")
	}
	b.WriteString("\n## 本轮对话\n用户：")
	b.WriteString(truncateRunes(strings.TrimSpace(userText), aiMemoryExtractInputRunes/2))
	b.WriteString("\n助手：")
	b.WriteString(truncateRunes(strings.TrimSpace(answer), aiMemoryExtractInputRunes/2))
	b.WriteString("\n")
	return b.String()
}

// parseAIMemoryOps 从模型输出里抠出 JSON：允许前后带解释或代码块围栏，
// 取第一个 { 到最后一个 } 之间的内容解析；解析不了当作"没有要记的"。
func parseAIMemoryOps(text string) []aiMemoryOp {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil
	}
	var list aiMemoryOpList
	if err := json.Unmarshal([]byte(text[start:end+1]), &list); err != nil {
		slog.Warn("memory extract: unparsable ops", "err", err)
		return nil
	}
	return list.Ops
}

// applyMemoryOps 逐条落库：单条失败不打断其余（抽取是尽力而为，不是事务）。
func (s *Server) applyMemoryOps(ctx context.Context, orgID, userID int64, sessionID string, ops []aiMemoryOp) int {
	applied := 0
	for _, op := range ops {
		switch strings.ToLower(strings.TrimSpace(op.Op)) {
		case "add":
			content := strings.TrimSpace(op.Content)
			if content == "" {
				continue
			}
			id, inserted, err := s.db.AddMemoryIfAbsent(ctx, orgID, userID, db.Memory{
				Kind: op.Kind, Content: content, Tags: op.Tags,
				Source: aiMemorySource, SourceRef: sessionID, Pinned: op.Pinned != nil && *op.Pinned,
			})
			if err != nil {
				slog.Warn("memory extract: add failed", "err", err)
				continue
			}
			if !inserted {
				existing, gerr := s.db.GetMemory(ctx, orgID, userID, id)
				if gerr == nil && existing.Source == "pet" {
					continue // 来源隔离：不覆写桌宠记忆
				}
				// 非 pet 同内容保持既有 upsert 刷新行为
				if _, err := s.db.AddMemory(ctx, orgID, userID, db.Memory{
					Kind: op.Kind, Content: content, Tags: op.Tags,
					Source: aiMemorySource, SourceRef: sessionID, Pinned: op.Pinned != nil && *op.Pinned,
				}); err != nil {
					slog.Warn("memory extract: add failed", "err", err)
					continue
				}
			}
			applied++
		case "update":
			if op.ID <= 0 {
				continue
			}
			if existing, gerr := s.db.GetMemory(ctx, orgID, userID, op.ID); gerr == nil && existing.Source == "pet" {
				continue // 来源隔离：自动抽取不得改写桌宠记忆
			}
			var patch db.MemoryPatch
			if content := strings.TrimSpace(op.Content); content != "" {
				patch.Content = &content
			}
			if kind := strings.TrimSpace(op.Kind); kind != "" {
				patch.Kind = &kind
			}
			if op.Tags != nil {
				tags := op.Tags
				patch.Tags = &tags
			}
			patch.Pinned = op.Pinned
			if _, err := s.db.UpdateMemory(ctx, orgID, userID, op.ID, patch); err != nil {
				// 撞上另一条同一句话：说明模型想合并，但两条内容已经一致，跳过即可
				var dup db.ErrMemoryDuplicate
				if !errors.As(err, &dup) {
					slog.Warn("memory extract: update failed", "id", op.ID, "err", err)
				}
				continue
			}
			applied++
		case "delete":
			if op.ID <= 0 {
				continue
			}
			if existing, gerr := s.db.GetMemory(ctx, orgID, userID, op.ID); gerr == nil && existing.Source == "pet" {
				continue // 来源隔离：自动抽取不得删除桌宠记忆
			}
			ok, err := s.db.DeleteMemory(ctx, orgID, userID, op.ID)
			if err != nil || !ok {
				slog.Warn("memory extract: delete failed", "id", op.ID, "err", err)
				continue
			}
			applied++
		}
	}
	return applied
}
