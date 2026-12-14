package notify

// AI 建议：模板区块渲染、空建议不渲染、失败与超时降级。

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/schedule"
)

func adviceDueEvent() schedule.TaskDueEvent {
	return schedule.TaskDueEvent{
		Task:        db.TaskItem{ID: "t1", Title: "写周报", Due: "2026-11-11", Status: "progress", Priority: "high"},
		DueDate:     "2026-11-11",
		OverdueDays: 2,
	}
}

// 建议同时进 HTML 区块与纯文本，且区块在正文之后、按钮之前
func TestDueMailContentWithAdvice(t *testing.T) {
	advice := "- 今天先补上周报，避免影响月末统计\n- 风险：已逾期 2 天，连续逾期会被标记"
	_, text, html := dueMailContent(adviceDueEvent(), "https://wb.example.com", advice)
	for _, want := range []string{"AI 建议 · 仅供参考", "今天先补上周报", "风险：已逾期 2 天"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q", want)
		}
	}
	if !strings.Contains(text, "AI 建议（仅供参考）：") || !strings.Contains(text, "今天先补上周报") {
		t.Fatalf("text missing advice: %q", text)
	}
	// 顺序：正文（备注/状态）→ 建议 → 查看任务链接
	if strings.Index(html, "AI 建议") > strings.Index(html, "查看任务") {
		t.Fatal("advice should render before the action button")
	}
}

// advice 为空时邮件与接入 AI 前完全一致
func TestDueMailContentWithoutAdvice(t *testing.T) {
	_, text, html := dueMailContent(adviceDueEvent(), "https://wb.example.com", "")
	if strings.Contains(html, "AI 建议") || strings.Contains(text, "AI 建议") {
		t.Fatal("empty advice must not render the block")
	}
}

func TestReminderMailContentWithAdvice(t *testing.T) {
	ev := schedule.TaskReminderEvent{
		Task: db.TaskItem{ID: "t2", Title: "评审 MR", Status: "todo", Priority: "medium"},
		Kind: "due", At: "18:00",
	}
	_, text, html := reminderMailContent(ev, "", "- 18:00 前提交评审结论")
	if !strings.Contains(html, "AI 建议 · 仅供参考") || !strings.Contains(html, "18:00 前提交评审结论") {
		t.Fatalf("reminder html missing advice: %s", html)
	}
	if !strings.Contains(text, "AI 建议（仅供参考）：") {
		t.Fatalf("reminder text missing advice: %q", text)
	}
}

// 信件式模板：建议在落款之前，且纯文本同步
func TestNotifyUserBodyWithAdvice(t *testing.T) {
	n := testFormatNotifier(nil)
	ev := schedule.UserNotifyEvent{UserID: 1, Subject: "周报提醒", Body: "本周还没写周报"}
	text, html := n.notifyUserBody(context.Background(), ev, "", "打开 Workbench",
		"- 今天周五，建议下班前补完周报")
	if !strings.Contains(html, "AI 建议 · 仅供参考") || !strings.Contains(html, "今天周五") {
		t.Fatalf("letter html missing advice: %s", html)
	}
	if strings.Index(html, "今天周五") > strings.Index(html, "Workbench 团队") {
		t.Fatal("advice should render before the signature")
	}
	if !strings.Contains(text, "AI 建议（仅供参考）：") || !strings.Contains(text, "今天周五") {
		t.Fatalf("letter text missing advice: %q", text)
	}
}

// 生成失败：返回空串（邮件照发），错误不外抛
func TestAdviseDegradesOnError(t *testing.T) {
	n := &EmailNotifier{
		adviceTimeout: time.Second,
		advice: func(context.Context, AdviceRequest) (string, error) {
			return "", errors.New("upstream down")
		},
	}
	if got := n.advise(context.Background(), AdviceRequest{Kind: "task.due"}); got != "" {
		t.Fatalf("failed advice should degrade to empty, got %q", got)
	}
}

// 未注入生成器（未配置 AI）：不产生调用，也不影响邮件
func TestAdviseWithoutGenerator(t *testing.T) {
	n := &EmailNotifier{}
	if got := n.advise(context.Background(), AdviceRequest{}); got != "" {
		t.Fatalf("nil generator should return empty, got %q", got)
	}
}

// 超时：上下文到点即放弃，不拖住投递
func TestAdviseTimeout(t *testing.T) {
	n := &EmailNotifier{
		adviceTimeout: 20 * time.Millisecond,
		advice: func(ctx context.Context, _ AdviceRequest) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
	}
	start := time.Now()
	if got := n.advise(context.Background(), AdviceRequest{}); got != "" {
		t.Fatalf("timed out advice should return empty, got %q", got)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("advice timeout not enforced: %s", elapsed)
	}
}

// 空白建议同样视为没有建议
func TestAdviseTrimsWhitespace(t *testing.T) {
	n := &EmailNotifier{advice: func(context.Context, AdviceRequest) (string, error) {
		return "  \n\t ", nil
	}}
	if got := n.advise(context.Background(), AdviceRequest{}); got != "" {
		t.Fatalf("whitespace advice should trim to empty, got %q", got)
	}
}
