package notify

import (
	"context"
	"errors"
	"html/template"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/schedule"
)

func testFormatNotifier(format BodyFormatter) *EmailNotifier {
	return &EmailNotifier{siteURL: "https://wb.example.com", format: format}
}

func jobNotifyEvent(body string) schedule.UserNotifyEvent {
	return schedule.UserNotifyEvent{
		UserID:   1,
		Subject:  "[定时任务] 每日工作总结",
		Body:     body,
		UserName: "艺",
		JobName:  "每日工作总结",
	}
}

func TestNotifyUserBodyAIFormat(t *testing.T) {
	n := testFormatNotifier(func(_ context.Context, subject, body, siteURL string) (string, error) {
		if !strings.Contains(body, "原始正文") {
			t.Errorf("formatter got wrong body: %q", body)
		}
		if siteURL != "https://wb.example.com" || !strings.Contains(subject, "每日工作总结") {
			t.Errorf("formatter got wrong context: %q / %q", subject, siteURL)
		}
		return `<h3>建议</h3><p>优先处理 <b>逾期项</b>，` +
			`<a href="https://wb.example.com/todo">看板</a>，` +
			`<a href="https://evil.example.com">外链</a></p>`, nil
	})
	text, html := n.notifyUserBody(context.Background(), jobNotifyEvent("原始正文 Markdown"),
		"", "管理定时任务", "")

	for _, want := range []string{"建议", "逾期项", "看板"} {
		if !strings.Contains(text, want) {
			t.Fatalf("text missing %q: %q", want, text)
		}
	}
	for _, want := range []string{"艺，你好！", "每日工作总结", "Workbench 团队", "<h3", "<b>逾期项</b>"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q", want)
		}
	}
	if strings.Contains(html, "evil.example.com") {
		t.Fatal("external link survived sanitizer")
	}
	if !strings.Contains(html, `href="https://wb.example.com/todo"`) {
		t.Fatal("same-host link lost")
	}
}

// AI 排版失败时不回退到卡片式，而是用 mdToHTML 正文继续走同一套信件式模板。
func TestNotifyUserBodyFallback(t *testing.T) {
	n := testFormatNotifier(func(_ context.Context, _, _, _ string) (string, error) {
		return "", errors.New("upstream down")
	})
	text, html := n.notifyUserBody(context.Background(), jobNotifyEvent("原始正文"),
		"", "管理定时任务", "")
	if !strings.Contains(html, "艺，你好！") || !strings.Contains(html, "原始正文") {
		t.Fatalf("fallback should keep letter shell with markdown body: %s", html)
	}
	if !strings.Contains(text, "原始正文") {
		t.Fatalf("fallback text lost: %q", text)
	}
}

// 非定时任务通知（JobName 空）不调用 AI 排版，但外观仍是信件式模板。
func TestNotifyUserBodyShortNoticeSkipsAI(t *testing.T) {
	called := false
	n := testFormatNotifier(func(_ context.Context, _, _, _ string) (string, error) {
		called = true
		return "<p>x</p>", nil
	})
	ev := schedule.UserNotifyEvent{UserID: 1, Subject: "提醒", Body: "买牛奶"}
	text, html := n.notifyUserBody(context.Background(), ev,
		"https://wb.example.com/todo", "打开 Workbench", "")
	if called {
		t.Fatal("short notice should not invoke AI formatter")
	}
	for _, want := range []string{"你好！", "买牛奶", "Workbench 团队", "本邮件由 Workbench 自动发出", "打开 Workbench"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q", want)
		}
	}
	if !strings.Contains(text, "买牛奶") || !strings.Contains(text, "打开 Workbench：https://wb.example.com/todo") {
		t.Fatalf("short notice text mismatch: %q", text)
	}
}

func TestNotifyUserBodyScriptSanitized(t *testing.T) {
	n := testFormatNotifier(func(_ context.Context, _, _, _ string) (string, error) {
		return `<p>正文</p><script>alert(1)</script><img src="https://evil.example.com/p.png">`, nil
	})
	_, html := n.notifyUserBody(context.Background(), jobNotifyEvent("原始正文"),
		"", "管理定时任务", "")
	for _, bad := range []string{"<script", "alert", "<img", "evil.example.com"} {
		if strings.Contains(html, bad) {
			t.Fatalf("unsafe %q survived: %s", bad, html)
		}
	}
	if !strings.Contains(html, "正文") {
		t.Fatalf("text lost: %s", html)
	}
}

// 事件带 To（send_email 覆盖收件人）时直接用该地址，不再查用户本人邮箱；
// db 为 nil 可验证这一点（查库会 panic）。
func TestOnUserNotifyUsesEventRecipient(t *testing.T) {
	n := &EmailNotifier{siteURL: "https://wb.example.com"}
	ev := schedule.UserNotifyEvent{UserID: 1, To: "boss@x.dev", Subject: "汇报", Body: "正文"}
	// 未配置 SMTP 会返回错误，但收件人解析在前，nil db 下能走到发信即说明未查库。
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked on nil db, recipient lookup not skipped: %v", r)
		}
	}()
	n.onUserNotify(context.Background(), schedule.Event{Payload: ev})
}

// 信件模板的宽度：桌面维持 80% 的窄栏观感，窄屏由媒体查询取消限制铺满。
// 客户端不支持 <style> 时退回 80%，与改动前一致（不算回归）。
func TestLetterEmailMobileWidth(t *testing.T) {
	out := renderLetterEmailHTML(emailLetterContent{
		JobName:  "每日工作总结",
		BodyHTML: template.HTML("<p>正文</p>"),
	})
	if !strings.Contains(out, `width="80%"`) {
		t.Fatalf("letter card lost desktop 80%% width: %s", out)
	}
	for _, want := range []string{
		"@media only screen and (max-width:600px)",
		".letter-card{width:100% !important",
		`class="letter-card"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("letter html missing %q", want)
		}
	}
}

// 卡片式模板：桌面维持 48/36 的卡片留白，窄屏由媒体查询收边，正文不被边距挤窄。
func TestCardEmailMobilePadding(t *testing.T) {
	out := renderEmailHTML(emailContent{
		Kind:     "WORKBENCH · 任务到期提醒",
		Title:    "写周报",
		BodyHTML: template.HTML("<p>正文</p>"),
		Footer:   "测试",
	})
	for _, want := range []string{
		"@media only screen and (max-width:600px)",
		".card-box{padding:22px 18px !important",
		`class="card-box"`,
		`class="card-body"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("card html missing %q", want)
		}
	}
}
