package server

// 邮件 AI 建议：prompt 口径、工具白名单、开关与输出清理。

import (
	"context"
	"strings"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/notify"
)

func TestMailAdvicePrompt(t *testing.T) {
	req := notify.AdviceRequest{
		Kind:    "task.due",
		Subject: "任务提醒：写周报（已逾期 2 天）",
		Body:    "你的任务「写周报」已逾期 2 天。",
		Meta:    "任务：写周报｜逾期：2 天｜截止：2026-11-11",
	}
	p := mailAdvicePrompt(req)
	for _, want := range []string{
		"任务到期提醒", "任务提醒：写周报（已逾期 2 天）",
		"任务：写周报｜逾期：2 天", "你的任务「写周报」已逾期 2 天",
	} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt missing %q: %s", want, p)
		}
	}
	// 正文为空时给占位，避免模型把「没有正文」当成「没有内容可建议」
	empty := mailAdvicePrompt(notify.AdviceRequest{Kind: "user.notify", Subject: "提醒"})
	if !strings.Contains(empty, "(邮件没有正文)") {
		t.Fatalf("empty body placeholder missing: %s", empty)
	}
}

// system 提示词的关键约束不能丢：条数、行动优先、不编造、不出链接、不碰站内数据
func TestMailAdviceSystemProtocol(t *testing.T) {
	sys := mailAdviceSystem()
	for _, want := range []string{
		"2-4 条", "行动建议", "风险提示", "不要编造", "不输出任何 URL",
		// 信息边界：邮件会抄送他人，禁止带出用户其他任务/记忆
		"信息边界", "站内数据", "Todo 任务", "记忆", "泄漏",
		// 不评价邮件本身（"哪段被截断"这类话不该出现在给收件人的建议里）
		"不要评价这封邮件",
	} {
		if !strings.Contains(sys, want) {
			t.Fatalf("system prompt missing %q", want)
		}
	}
}

// 关闭开关：返回空串且不碰上游（reply 里断言即视为失败）
func TestGenerateMailAdviceDisabled(t *testing.T) {
	s, closeSrv := agentTestServer(t, func(int, map[string]any) map[string]any {
		t.Error("upstream must not be called when advice is disabled")
		return chatReply("x")
	})
	defer closeSrv()
	off := false
	s.cfg.Notify.Email.AIAdvice.Enabled = &off
	got, err := s.generateMailAdvice(context.Background(), notify.AdviceRequest{Kind: "task.due", Subject: "x"})
	if err != nil || got != "" {
		t.Fatalf("disabled advice = %q, %v", got, err)
	}
}

// 建议白名单只有外部检索：站内工具一律不给（邮件会被抄送，读了任务就是泄漏）
func TestMailAdviceToolNames(t *testing.T) {
	s, closeSrv := agentTestServer(t, func(int, map[string]any) map[string]any { return chatReply("x") })
	defer closeSrv()
	// 默认 MCP 里没有检索工具 → 无工具，退化为纯推理
	if got := s.mailAdviceToolNames(); len(got) != 0 {
		t.Fatalf("no search tool configured, want empty: %v", got)
	}
	// 有检索工具时只放行 mcp_*
	s.mcpTools = append(s.mcpTools, aiTool{Name: "mcp_exa_web_search", Desc: "检索"})
	got := s.mailAdviceToolNames()
	if len(got) != 1 || got[0] != "mcp_exa_web_search" {
		t.Fatalf("tool names = %v", got)
	}
	joined := strings.Join(got, ",")
	for _, bad := range []string{"list_tasks", "recall", "read_file", "write_file", "search_files"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("internal tool %q leaked into advice whitelist: %s", bad, joined)
		}
	}
	// 关掉联网 → 空（纯推理）
	off := false
	s.cfg.Notify.Email.AIAdvice.WebSearch = &off
	if got := s.mailAdviceToolNames(); len(got) != 0 {
		t.Fatalf("web_search disabled, want empty: %v", got)
	}
}

// 端到端：第一轮检索（MCP 工具），第二轮给建议；输出不带工具标记
func TestGenerateMailAdviceWithToolRound(t *testing.T) {
	s, closeSrv := agentTestServer(t, func(round int, payload map[string]any) map[string]any {
		if round == 0 {
			return chatReply("", agentCall("c1", "mcp_exa_web_search", `{"query":"FOMC 点阵图"}`))
		}
		return chatReply("- 今晚先确认点阵图变化，再决定仓位\n- 风险：FOMC 前后波动放大")
	})
	defer closeSrv()
	s.mcpTools = append(s.mcpTools, aiTool{
		Name: "mcp_exa_web_search", Desc: "检索",
		Params: map[string]any{"type": "object", "properties": map[string]any{}},
		Exec: func(_ *Server, _ iris.Context, args map[string]any) any {
			return map[string]any{"results": []string{"ok"}, "echo": args}
		},
	})
	out, err := s.generateMailAdvice(context.Background(), notify.AdviceRequest{
		Kind: "user.notify", Subject: "[定时任务] 盘前简报", Body: "FOMC 点阵图公布",
	})
	if err != nil {
		t.Fatalf("advice: %v", err)
	}
	if !strings.Contains(out, "今晚先确认点阵图变化") || strings.Contains(out, "<tool_call") {
		t.Fatalf("advice output = %q", out)
	}
}

// 输出清理：工具标记、连续空行、超长截断（按 rune，不切半字）
func TestTrimMailAdvice(t *testing.T) {
	raw := "\n\n<tool_calls:abc></tool_calls:abc>\n\n- 建议一\n\n\n- 建议二\n"
	got := trimMailAdvice(raw)
	if strings.Contains(got, "tool_call") {
		t.Fatalf("tool marker survived: %q", got)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Fatalf("blank lines not collapsed: %q", got)
	}
	if !strings.HasPrefix(got, "- 建议一") {
		t.Fatalf("leading newline not trimmed: %q", got)
	}

	long := strings.Repeat("建议", 300) // 600 rune
	clipped := trimMailAdvice(long)
	if len([]rune(clipped)) != mailAdviceMaxRunes+1 { // 400 + 省略号
		t.Fatalf("clip length = %d, want %d", len([]rune(clipped)), mailAdviceMaxRunes+1)
	}
	if !strings.HasSuffix(clipped, "…") {
		t.Fatalf("clip should append ellipsis: %q", clipped[len(clipped)-8:])
	}
}
