package server

// 邮件 AI 建议：读邮件主题/正文/结构化元信息，给收件人 2-4 条可执行建议。
//
// 与定时任务的 llm 步共用同一条 Agent 循环（aiChatAgentWith），差别只在
// system 提示词与轮次预算：允许检索（web_search 别名，MCP 未配置时自动缺席）、
// 允许读站内上下文（list_tasks / recall）、允许思考。
//
// 失败语义：本文件只返回错误；notify 侧把它降级为「不带建议照发」，
// 建议是增强项，不能因为它把提醒本身拖没。

import (
	"context"
	"fmt"
	"strings"

	"github.com/yiiewang/workbench/internal/notify"
	"github.com/yiiewang/workbench/internal/pipeline"
)

const (
	// mailAdviceMaxRounds 工具轮次预算：建议生成不值得跑长循环
	mailAdviceMaxRounds = 3
	// mailAdviceMaxRunes 建议正文上限（含符号），超出按 rune 截断
	mailAdviceMaxRunes = 400
	// mailAdviceBodyLimit 送进 prompt 的邮件正文上限（按 rune），防超长任务备注
	mailAdviceBodyLimit = 4000
)

// mailAdviceSystem 建议生成的 system 提示词：约束格式、信息边界与"只写有依据的话"。
//
// 信息边界是硬要求：邮件会被抄送给他人，把用户的其他任务、记忆、文件带进正文
// 等于向收件人泄露——建议只能来自这封邮件本身（必要时加公开信息检索）。
func mailAdviceSystem() string {
	return "你是 Workbench 的邮件建议助手。你的任务不是复述邮件，而是替收件人判断「接下来该做什么」。\n" +
		"输出协议：\n" +
		"1. 只输出 2-4 条 markdown 列表项（每条以「- 」开头），每条一句话，总长不超过 400 字。\n" +
		"2. 先给行动建议（今天或本周可执行的具体动作），再给风险提示（逾期后果、时间冲突、遗漏信息）。\n" +
		"3. 建议必须基于这封邮件里已经出现的信息（主题、正文、结构化信息），必要时可检索公开信息补全事实；信息不足时写「信息不足，建议先…」，不要编造。\n" +
		"4. 信息边界（硬性）：禁止查询、引用或推断用户的站内数据——其他 Todo 任务、定时任务、文件、记忆、对话历史一概不许出现在建议里。这封邮件会抄送给他人，出现任何与邮件无关的个人信息即视为泄漏。\n" +
		"5. 不要评价这封邮件本身（哪里没抓到数据、哪段被截断），只给收件人能执行的判断和动作。\n" +
		"6. 不复述邮件正文，不写开场白、标题或总结段，不输出工具调用标记。\n" +
		"7. 不输出任何 URL；需要引用站内页面时写页面名称。\n" +
		"8. 检索无命中就停止，不要为凑数反复换关键词搜索。\n" +
		"9. 不使用「您」以外的敬语堆砌，直接给判断。"
}

// mailAdviceKindLabel 邮件类型的人话（prompt 里用，模型据此调整建议角度）
func mailAdviceKindLabel(kind string) string {
	switch kind {
	case "task.due":
		return "任务到期提醒（可能已逾期）"
	case "task.reminder":
		return "任务时刻提醒（计划开始 / 即将截止 / 自定义提醒）"
	case "user.notify":
		return "用户通知（工具发信或定时任务结果）"
	}
	return "通知邮件"
}

// mailAdvicePrompt 把邮件上下文整理成一次请求
func mailAdvicePrompt(req notify.AdviceRequest) string {
	var b strings.Builder
	b.WriteString("请为下面这封邮件生成建议。\n\n")
	fmt.Fprintf(&b, "邮件类型：%s\n", mailAdviceKindLabel(req.Kind))
	fmt.Fprintf(&b, "主题：%s\n", req.Subject)
	if meta := strings.TrimSpace(req.Meta); meta != "" {
		fmt.Fprintf(&b, "结构化信息：%s\n", meta)
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		body = "(邮件没有正文)"
	}
	fmt.Fprintf(&b, "\n邮件正文：\n---\n%s\n---\n", clipRunes(body, mailAdviceBodyLimit))
	return b.String()
}

// mailAdviceToolNames 建议可用的工具：**只有**联网检索。
//
// 站内工具（list_tasks / recall / read_file 等）一律不给：邮件会抄送给他人，
// 模型一旦能读用户的任务与记忆，就会把无关任务写进建议（实测泄漏过：
// 「两条 12-09 到期的 SDK 任务已逾期」「11-21 扎堆 4 条高优任务」）。
// web_search 是能力别名（MCP 里带 search 的工具），未配置时展开为空 → 退化为纯推理。
func (s *Server) mailAdviceToolNames() []string {
	if !s.cfg.Notify.Email.AIAdvice.UseWebSearch() {
		return nil
	}
	names := s.expandToolAliases([]string{toolAliasWebSearch})
	// 兜底：只放行外部检索工具（mcp_*）；内置工具被误加进白名单时在这里剔除
	out := make([]string, 0, len(names))
	for _, name := range names {
		if strings.HasPrefix(name, "mcp_") {
			out = append(out, name)
		}
	}
	return out
}

// generateMailAdvice 生成一封邮件的建议；关闭开关时返回空串且不产生调用。
func (s *Server) generateMailAdvice(ctx context.Context, req notify.AdviceRequest) (string, error) {
	adviceCfg := s.cfg.Notify.Email.AIAdvice
	if !adviceCfg.IsEnabled() {
		return "", nil
	}
	prompt := mailAdvicePrompt(req)
	thinking := adviceCfg.UseThinking()
	names := s.mailAdviceToolNames()
	if len(names) == 0 {
		// 没有可用工具（MCP 检索未配置、站内工具也没注册）：退化为单轮推理
		msg, _, err := s.aiChatCompletion(ctx, map[string]any{
			"messages": []aiMessage{
				{Role: "system", Content: mailAdviceSystem()},
				{Role: "user", Content: prompt},
			},
			"_thinking": thinking,
		})
		if err != nil {
			return "", err
		}
		return trimMailAdvice(msg.Content), nil
	}
	// 身份故意置零：建议只该用邮件内容，工具即使被误加也读不到用户的任何数据
	out, _, err := s.aiChatAgentWith(agentOptions{
		StepID:    "mail_advice",
		Prompt:    prompt,
		System:    mailAdviceSystem(),
		ToolNames: names,
		MaxRounds: adviceCfg.Rounds(mailAdviceMaxRounds),
		Thinking:  &thinking,
	}, ctx, pipeline.NewRunContext(0, 0))
	if err != nil {
		return "", err
	}
	return trimMailAdvice(out), nil
}

// trimMailAdvice 清理工具标记、压缩空行并按 rune 截断
func trimMailAdvice(raw string) string {
	text := stripToolMarkers(raw)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		if line == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		out = append(out, line)
	}
	return clipRunes(strings.TrimSpace(strings.Join(out, "\n")), mailAdviceMaxRunes)
}

// clipRunes 按 rune 截断（中文不切半字），超出追加省略号
func clipRunes(s string, limit int) string {
	if limit <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return strings.TrimSpace(string(runes[:limit])) + "…"
}
