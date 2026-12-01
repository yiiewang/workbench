// Package notify 事件订阅通知器。当前实现：EmailNotifier——
// 订阅 schedule 总线的 task.due 事件，向任务归属用户的邮箱投递到期提醒。
//
// 邮件发送：net/smtp + STARTTLS（587）。部署环境 465 出站 SSL 常被云厂商
// 干预不可用，统一走 587。SMTP 凭据经环境变量注入（EMAIL_USER/EMAIL_PASS），
// 不落 config 文件与仓库。
package notify

import (
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"log/slog"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/schedule"
)

// emailTimeout 单封邮件投递超时
const emailTimeout = 30 * time.Second

// notifyFormatTimeout AI 排版单次超时；超时降级回卡片式模板，邮件照发。
const notifyFormatTimeout = 60 * time.Second

// BodyFormatter 把任意格式的 user.notify 正文整理成语义化 HTML 片段。
// 由 server 装配时注入，notify 包不依赖 AI 配置与 Server。
type BodyFormatter func(ctx context.Context, subject, body, siteURL string) (string, error)

// EmailNotifier 邮件通知器：订阅 task.due → 发邮件给任务归属用户
type EmailNotifier struct {
	cfg     config.EmailNotifyConfig
	siteURL string // 全局站点根地址（Config.SiteURL），生成邮件跳转链接用
	db      *db.DB
	format  BodyFormatter
}

// SubscribeEmailNotifier 创建通知器并订阅三类事件（enabled=false 时静默跳过）。
// enabled 时校验必填项 host/user（SMTP 认证）；from 可选，
// 缺省回退 user（个人邮箱两者相同；仅企业邮局/代发服务场景才需要不同值）。
// siteURL 由 server 装配时从全局配置传入，notify 包不依赖整个 Config。
// 事件总线持有订阅的方法值，实例无需返回给调用方。
func SubscribeEmailNotifier(cfg config.EmailNotifyConfig,
	siteURL string, database *db.DB, bus *schedule.EventBus, format BodyFormatter) error {
	if !cfg.Enabled {
		return nil
	}
	if cfg.Host == "" || cfg.User == "" {
		return fmt.Errorf("notify.email: host and user (SMTP auth) are required when enabled")
	}
	n := &EmailNotifier{cfg: cfg, siteURL: siteURL, db: database, format: format}
	bus.Subscribe(schedule.TopicTaskDue, n.onTaskDue)
	bus.Subscribe(schedule.TopicTaskReminder, n.onTaskReminder)
	bus.Subscribe(schedule.TopicUserNotify, n.onUserNotify)
	slog.Info("email notifier subscribed", "host", cfg.Host, "from", n.from())
	return nil
}

// from 系统发件邮箱：配置显式指定，缺省回退认证用户名（个人邮箱场景）
func (n *EmailNotifier) from() string {
	if n.cfg.From != "" {
		return n.cfg.From
	}
	return n.cfg.User
}

// onTaskDue task.due 事件处理：查用户邮箱 → 组装正文 → 投递。
// 无邮箱/投递失败只记日志（提醒尽力而为，不影响总线与其他订阅者）。
func (n *EmailNotifier) onTaskDue(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.TaskDueEvent)
	if !ok {
		return
	}
	to, err := n.db.GetUserEmail(ctx, ev.UserID)
	if err != nil {
		slog.Error("email notify: get user email failed", "user", ev.UserID, "err", err)
		return
	}
	if to == "" {
		slog.Info("email notify: user has no email, skip", "user", ev.UserID, "task", ev.Task.ID)
		return
	}

	subject, text, html := dueMailContent(ev, n.siteURL)
	if err := n.send(ctx, to, subject, text, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "task", ev.Task.ID, "err", err)
		return
	}
	slog.Info("email notify: sent", "to", to, "task", string(ev.Task.ID), "overdue", ev.OverdueDays)
}

// onUserNotify 用户自定义通知事件处理（AI notify_user 工具发布）：
// 按事件里的 userID 查邮箱投递，主题/正文直接采用事件内容。
func (n *EmailNotifier) onUserNotify(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.UserNotifyEvent)
	if !ok {
		return
	}
	to, err := n.db.GetUserEmail(ctx, ev.UserID)
	if err != nil {
		slog.Error("email notify: get user email failed", "user", ev.UserID, "err", err)
		return
	}
	if to == "" {
		slog.Info("email notify: user has no email, skip", "user", ev.UserID, "subject", ev.Subject)
		return
	}
	kind := "WORKBENCH · 用户通知"
	title := ev.Subject
	actionPath, actionLabel := "/todo", "打开 Workbench"
	if strings.HasPrefix(ev.Subject, "[定时任务") {
		kind = "WORKBENCH · AI 定时任务"
		// 类型标识已在顶部灰字，标题去掉 "[定时任务] " 前缀避免重复
		title = strings.TrimSpace(strings.TrimPrefix(ev.Subject, "[定时任务]"))
		actionPath, actionLabel = "/jobs", "管理定时任务"
	}
	actionURL := siteActionURL(n.siteURL, actionPath)
	text, html := n.notifyUserBody(ctx, ev, kind, title, actionURL, actionLabel)
	if err := n.send(ctx, to, ev.Subject, text, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "subject", ev.Subject, "err", err)
		return
	}
	slog.Info("email notify: sent (user.notify)", "to", to, "subject", ev.Subject)
}

// notifyUserBody 组装 user.notify 的纯文本与 HTML 两部分。
// 定时任务结果邮件（JobName 非空）先交给注入的 AI 排版器把任意格式正文
// 整理成语义化 HTML 片段；排版失败或未配置时降级回卡片式模板，保证投递。
func (n *EmailNotifier) notifyUserBody(ctx context.Context, ev schedule.UserNotifyEvent,
	kind, title, actionURL, actionLabel string) (string, string) {
	cardText := ev.Body
	if actionURL != "" {
		cardText += "\n\n" + actionLabel + "：" + actionURL
	}
	cardHTML := renderEmailHTML(emailContent{
		Kind:        kind,
		Title:       title,
		BodyHTML:    mdToHTML(ev.Body, n.siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: actionLabel,
		Footer:      "Workbench · " + time.Now().Format("2006-01-02 15:04"),
	})
	if ev.JobName == "" || n.format == nil {
		return cardText, cardHTML
	}
	fmtCtx, cancel := context.WithTimeout(ctx, notifyFormatTimeout)
	defer cancel()
	formatted, err := n.format(fmtCtx, ev.Subject, ev.Body, n.siteURL)
	if err != nil || strings.TrimSpace(formatted) == "" {
		slog.Warn("email notify: AI format failed, fallback to card template",
			"user", ev.UserID, "job", ev.JobName, "err", err)
		return cardText, cardHTML
	}
	letterText := htmlToPlainText(formatted)
	if actionURL != "" {
		letterText += "\n\n" + actionLabel + "：" + actionURL
	}
	return letterText, renderLetterEmailHTML(emailLetterContent{
		UserName:  ev.UserName,
		JobName:   ev.JobName,
		BodyHTML:  sanitizeAIHTML(formatted, n.siteURL),
		ActionURL: template.URL(actionURL),
	})
}

// onTaskReminder 精确时间提醒事件处理：scheduled_time/due_time 到点触发
func (n *EmailNotifier) onTaskReminder(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.TaskReminderEvent)
	if !ok {
		return
	}
	to, err := n.db.GetUserEmail(ctx, ev.UserID)
	if err != nil {
		slog.Error("email notify: get user email failed", "user", ev.UserID, "err", err)
		return
	}
	if to == "" {
		return
	}
	subject, text, html := reminderMailContent(ev, n.siteURL)
	if err := n.send(ctx, to, subject, text, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "kind", ev.Kind, "err", err)
		return
	}
	slog.Info("email notify: sent (task.reminder)", "to", to, "kind", ev.Kind, "task", string(ev.Task.ID))
}

// reminderOffsetLabel 提前量的人话（0 = 准时，60 = 提前 1 小时，1440 = 提前 1 天）
func reminderOffsetLabel(min int) string {
	switch {
	case min == 0:
		return "准时"
	case min%1440 == 0:
		return fmt.Sprintf("提前 %d 天", min/1440)
	case min%60 == 0:
		return fmt.Sprintf("提前 %d 小时", min/60)
	default:
		return fmt.Sprintf("提前 %d 分钟", min)
	}
}

// reminderMailContent 组装精确时间提醒：主题 + 纯文本 + HTML（简约模板）
func reminderMailContent(ev schedule.TaskReminderEvent, siteURL string) (subject, text, html string) {
	var head, action string
	switch ev.Kind {
	case "start":
		head, action = "计划开始", "计划开始时间已到"
	case "custom":
		head = "任务提醒"
		if ev.Offset == 0 {
			action = "提醒时间已到（准时）"
		} else {
			action = reminderOffsetLabel(ev.Offset) + "提醒"
		}
	default:
		head, action = "即将截止", "截止时间已到"
	}
	subject = fmt.Sprintf("%s提醒：%s（%s）", head, ev.Task.Title, ev.At)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("你的任务「%s」%s（%s）。\n", ev.Task.Title, action, ev.At))
	b.WriteString(fmt.Sprintf("计划日期：%s　截止日期：%s\n", ev.Task.Scheduled, ev.Task.Due))
	b.WriteString(fmt.Sprintf("状态：%s　优先级：%s　进度：%d%%\n", ev.Task.Status, ev.Task.Priority, ev.Task.Progress))

	meta := fmt.Sprintf("%s · <b>%s</b> · %s", action, escHTML(ev.At), statusLabel(ev.Task.Status))
	if ev.Task.Priority != "" {
		meta += " · " + priorityLabel(ev.Task.Priority) + "优先级"
	}
	// 任务深链：/todo?task=<id> 会自动打开该任务的编辑弹窗（未登录先走 login?redirect=）
	actionURL := siteActionURL(siteURL, "/todo?task="+url.QueryEscape(string(ev.Task.ID)))
	if actionURL != "" {
		b.WriteString("\n查看任务：" + actionURL + "\n")
	}
	html = renderEmailHTML(emailContent{
		Kind:        "WORKBENCH · 定时提醒",
		Title:       ev.Task.Title,
		Meta:        template.HTML(meta),
		BodyHTML:    mdToHTML(ev.Task.Content, siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: "查看任务",
		Footer:      "到点自动发送 · " + ev.At,
	})
	return subject, b.String(), html
}

// dueMailContent 组装到期提醒：主题 + 纯文本 + HTML（简约模板）
func dueMailContent(ev schedule.TaskDueEvent, siteURL string) (subject, text, html string) {
	var head string
	if ev.OverdueDays == 0 {
		head = "今天截止"
	} else {
		head = fmt.Sprintf("已逾期 %d 天", ev.OverdueDays)
	}
	subject = fmt.Sprintf("任务提醒：%s（%s）", ev.Task.Title, head)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("你的任务「%s」%s。\n", ev.Task.Title, head))
	b.WriteString(fmt.Sprintf("截止日期：%s\n", ev.DueDate))
	b.WriteString(fmt.Sprintf("状态：%s　优先级：%s　进度：%d%%\n", ev.Task.Status, ev.Task.Priority, ev.Task.Progress))
	content := ""
	if ev.Task.Content != "" {
		content = ev.Task.Content
		if len(content) > 500 {
			content = content[:500] + "…"
		}
		b.WriteString("\n备注：\n" + content + "\n")
	}

	meta := fmt.Sprintf("已逾期 <b>%d 天</b> · 截止 %s · %s · %s优先级 · 进度 %d%%",
		ev.OverdueDays, ev.DueDate, statusLabel(ev.Task.Status), priorityLabel(ev.Task.Priority), ev.Task.Progress)
	if ev.OverdueDays == 0 {
		meta = fmt.Sprintf("<b>今天截止</b> · %s · %s · %s优先级 · 进度 %d%%",
			ev.DueDate, statusLabel(ev.Task.Status), priorityLabel(ev.Task.Priority), ev.Task.Progress)
	}
	actionURL := siteActionURL(siteURL, "/todo?task="+url.QueryEscape(string(ev.Task.ID)))
	if actionURL != "" {
		b.WriteString("\n查看任务：" + actionURL + "\n")
	}
	html = renderEmailHTML(emailContent{
		Kind:        "WORKBENCH · 任务到期提醒",
		Title:       ev.Task.Title,
		Meta:        template.HTML(meta),
		BodyHTML:    mdToHTML(content, siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: "查看任务",
		Footer:      "完成任务后不再提醒 · " + time.Now().Format("2006-01-02 15:04"),
	})
	return subject, b.String(), html
}

// statusLabel/priorityLabel 中文标签
func statusLabel(s string) string {
	switch s {
	case "todo":
		return "待办"
	case "progress":
		return "进行中"
	case "done":
		return "已完成"
	}
	return s
}

func priorityLabel(p string) string {
	switch p {
	case "high":
		return "高"
	case "medium":
		return "中"
	case "low":
		return "低"
	}
	return p
}

// escHTML 极简 HTML 转义（meta 行与 markdown 正文共用；属性值另用 escHTMLAttr）
func escHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// send 经 SMTP 587 STARTTLS 投递（multipart/alternative：HTML + 纯文本兜底）
func (n *EmailNotifier) send(ctx context.Context, to, subject, textBody, htmlBody string) error {
	pass := emailPass()
	if pass == "" {
		return fmt.Errorf("EMAIL_PASS not set")
	}
	addr := fmt.Sprintf("%s:%d", n.cfg.Host, n.cfg.Port)

	cctx, cancel := context.WithTimeout(ctx, emailTimeout)
	defer cancel()

	conn, err := smtpDial(cctx, addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err = conn.Hello("workbench"); err != nil {
		return err
	}
	// STARTTLS 升级（不支持则拒绝投递，避免明文发送凭据）
	if ok, _ := conn.Extension("STARTTLS"); !ok {
		return fmt.Errorf("smtp server does not support STARTTLS")
	}
	if err = conn.StartTLS(tlsConfig(n.cfg.Host)); err != nil {
		return err
	}
	auth := smtp.PlainAuth("", n.cfg.User, pass, n.cfg.Host)
	if err = conn.Auth(auth); err != nil {
		return err
	}
	if err = conn.Mail(n.from()); err != nil {
		return err
	}
	if err = conn.Rcpt(to); err != nil {
		return err
	}
	w, err := conn.Data()
	if err != nil {
		return err
	}
	msg := buildMail(n.from(), n.fromName(), to, subject, textBody, htmlBody)
	if _, err = w.Write([]byte(msg)); err != nil {
		return err
	}
	return w.Close()
}

// fromName 发件人显示名（配置 from_name，缺省 "Workbench"；含非 ASCII 时 base64 编码）
func (n *EmailNotifier) fromName() string {
	if n.cfg.FromName != "" {
		return n.cfg.FromName
	}
	return "Workbench"
}

// buildMail 组装 RFC 5322 报文：multipart/alternative（HTML + 纯文本兜底，
// 邮件客户端按能力自动选择；UTF-8，base64 编码正文/主题/含非 ASCII 的显示名）
func buildMail(from, fromName, to, subject, textBody, htmlBody string) string {
	const layout = "Mon, 02 Jan 2006 15:04:05 -0700"
	const boundary = "----=_wb_part_7f3a"
	var b strings.Builder
	b.WriteString(fmt.Sprintf("From: %s <%s>\r\n", encodeDisplayName(fromName), from))
	b.WriteString(fmt.Sprintf("To: <%s>\r\n", to))
	b.WriteString("Subject: " + encodeWord(subject) + "\r\n")
	b.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(layout)))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")

	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(b64(textBody))

	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(b64(htmlBody))

	b.WriteString("--" + boundary + "--\r\n")
	return b.String()
}

// encodeWord RFC 2047 B 编码 encoded-word：按 ~40 字节原文切段（不切断多字节
// 字符），每段独立 encoded-word，段间以 CRLF+空格续行折叠。
// 关键：encoded-word 内部不允许换行、必须以 ?= 闭合——此前直接复用 b64()
// （每 76 字符折行且尾随换行）导致 Subject 编码词被截断，收件方无法解码原样显示。
func encodeWord(s string) string {
	src := []byte(s)
	const chunk = 40 // 40 字节 → ~54 base64 字符 + 标记 ≈ 64 < 75（RFC 2047 单行上限）
	var parts []string
	for len(src) > 0 {
		n := chunk
		if n > len(src) {
			n = len(src)
		}
		// 回退到 UTF-8 字符边界，避免切断多字节字符
		for n < len(src) && !runeStart(src[n]) {
			n--
		}
		parts = append(parts, "=?UTF-8?B?"+base64.StdEncoding.EncodeToString(src[:n])+"?=")
		src = src[n:]
	}
	return strings.Join(parts, "\r\n ")
}

// encodeDisplayName 显示名编码：纯 ASCII 原样，否则 RFC 2047 B 编码（支持中文显示名）
func encodeDisplayName(name string) string {
	for i := 0; i < len(name); i++ {
		if name[i] > 126 || name[i] < 32 {
			return encodeWord(name)
		}
	}
	return name
}
