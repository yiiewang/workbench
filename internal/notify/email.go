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

// AdviceRequest 生成 AI 建议所需的邮件上下文：主题与正文说明"这封邮件在说什么"，
// Meta 是结构化补充（任务元信息、定时任务名），让模型不必从自然语言里反推事实。
// 刻意不带 OrgID/UserID：建议只依据邮件本身，生成侧拿不到身份就查不了站内数据
// （邮件会抄送给他人，把用户其他任务写进建议等于泄露）。
type AdviceRequest struct {
	Kind    string // task.due / task.reminder / user.notify
	Subject string
	Body    string
	Meta    string
}

// AdviceGenerator 由 server 注入：阅读邮件内容与元信息，产出 2-4 条 markdown 建议。
// 返回空串与错误都视为"没有建议"，邮件照发。
type AdviceGenerator func(ctx context.Context, req AdviceRequest) (string, error)

// defaultAdviceTimeout 建议生成的硬超时：多轮检索可能很慢，但不能拖住投递。
const defaultAdviceTimeout = 90 * time.Second

// EmailNotifier 邮件通知器：订阅 task.due → 发邮件给任务归属用户
type EmailNotifier struct {
	cfg           config.EmailNotifyConfig
	siteURL       string // 全局站点根地址（Config.SiteURL），生成邮件跳转链接用
	db            *db.DB
	format        BodyFormatter
	advice        AdviceGenerator
	adviceTimeout time.Duration
}

// SubscribeEmailNotifier 创建通知器并订阅三类事件（enabled=false 时静默跳过）。
// enabled 时校验必填项 host/user（SMTP 认证）；from 可选，
// 缺省回退 user（个人邮箱两者相同；仅企业邮局/代发服务场景才需要不同值）。
// siteURL 由 server 装配时从全局配置传入，notify 包不依赖整个 Config。
// 事件总线持有订阅的方法值，实例无需返回给调用方。
func SubscribeEmailNotifier(cfg config.EmailNotifyConfig,
	siteURL string, database *db.DB, bus *schedule.EventBus, format BodyFormatter,
	advice AdviceGenerator, adviceTimeout time.Duration) error {
	if !cfg.Enabled {
		return nil
	}
	if cfg.Host == "" || cfg.User == "" {
		return fmt.Errorf("notify.email: host and user (SMTP auth) are required when enabled")
	}
	n := &EmailNotifier{cfg: cfg, siteURL: siteURL, db: database, format: format,
		advice: advice, adviceTimeout: adviceTimeout}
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

// taskEmailAllowed 「任务邮件提醒」功能开关（user_org_feature.task_email）：
// 关系非 active 或开关关闭时不投递；无 db（离线单测）按允许处理。
func (n *EmailNotifier) taskEmailAllowed(ctx context.Context, userID, orgID int64) bool {
	if n.db == nil {
		return true
	}
	ok, err := n.db.UserHasFeature(ctx, userID, orgID, db.FeatureTaskEmail)
	if err != nil {
		slog.Warn("email notify: check task_email feature failed", "user", userID, "org", orgID, "err", err)
		return false
	}
	return ok
}

// onTaskDue task.due 事件处理：查用户邮箱 → 组装正文 → 投递。
// 无邮箱/投递失败只记日志（提醒尽力而为，不影响总线与其他订阅者）。
func (n *EmailNotifier) onTaskDue(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.TaskDueEvent)
	if !ok {
		return
	}
	if !n.taskEmailAllowed(ctx, ev.UserID, ev.OrgID) {
		slog.Info("email notify: task_email feature disabled, skip task.due", "user", ev.UserID, "task", ev.Task.ID)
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

	subject := dueMailSubject(ev)
	advice := n.advise(ctx, AdviceRequest{
		Kind:    "task.due",
		Subject: subject,
		Body:    ev.Task.Content,
		Meta: fmt.Sprintf("任务：%s｜逾期：%d 天｜截止：%s｜状态：%s｜优先级：%s｜进度：%d%%",
			ev.Task.Title, ev.OverdueDays, ev.DueDate, statusLabel(ev.Task.Status),
			priorityLabel(ev.Task.Priority), ev.Task.Progress),
	})
	subject, text, html := dueMailContent(ev, n.siteURL, advice)
	cc := n.taskCCEmails(ctx, ev.Task, ev.OrgID, ev.UserID)
	rec := db.MailLog{
		OrgID: ev.OrgID, UserID: ev.UserID, Source: "task.due",
		To: to, CC: cc, Subject: subject, Body: text,
		RelatedType: "task", RelatedID: string(ev.Task.ID), RelatedLabel: ev.Task.Title,
	}
	if err := n.deliver(ctx, rec, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "cc", len(cc), "task", ev.Task.ID, "err", err)
		return
	}
	slog.Info("email notify: sent", "to", to, "cc", len(cc), "task", string(ev.Task.ID), "overdue", ev.OverdueDays)
}

// onUserNotify 用户自定义通知事件处理（notify_user / send_email 发布）：
// 收件人优先用事件里的 To（send_email 可覆盖），为空时查事件 userID 的本人邮箱。
func (n *EmailNotifier) onUserNotify(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.UserNotifyEvent)
	if !ok {
		return
	}
	if !n.taskEmailAllowed(ctx, ev.UserID, ev.OrgID) {
		slog.Info("email notify: task_email feature disabled, skip user.notify", "user", ev.UserID, "subject", ev.Subject)
		return
	}
	to := strings.TrimSpace(ev.To)
	if to == "" {
		var err error
		to, err = n.db.GetUserEmail(ctx, ev.UserID)
		if err != nil {
			slog.Error("email notify: get user email failed", "user", ev.UserID, "err", err)
			return
		}
	}
	if to == "" {
		slog.Info("email notify: user has no email, skip", "user", ev.UserID, "subject", ev.Subject)
		return
	}
	actionPath, actionLabel := "/todo", "打开 Workbench"
	if strings.HasPrefix(ev.Subject, "[定时任务") {
		actionPath, actionLabel = "/jobs", "管理定时任务"
	}
	actionURL := siteActionURL(n.siteURL, actionPath)
	advice := n.advise(ctx, AdviceRequest{
		Kind:    "user.notify",
		Subject: ev.Subject,
		Body:    ev.Body,
		Meta:    userNotifyAdviceMeta(ev),
	})
	text, html := n.notifyUserBody(ctx, ev, actionURL, actionLabel, advice)
	rec := db.MailLog{
		OrgID: ev.OrgID, UserID: ev.UserID, Source: userNotifySource(ev),
		To: to, CC: ev.CC, Subject: ev.Subject, Body: text,
	}
	switch {
	case ev.JobID > 0:
		rec.RelatedType, rec.RelatedID, rec.RelatedLabel = "job", fmt.Sprint(ev.JobID), ev.JobName
	case strings.HasPrefix(rec.Source, "tool."):
		rec.RelatedType, rec.RelatedID = "tool", strings.TrimPrefix(rec.Source, "tool.")
	}
	// 定时任务结果邮件支持抄送（jobs.notify_json.cc 解析而来）
	if err := n.deliver(ctx, rec, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "cc", len(ev.CC), "subject", ev.Subject, "err", err)
		return
	}
	slog.Info("email notify: sent (user.notify)", "to", to, "subject", ev.Subject)
}

// userNotifyAdviceMeta 建议生成的结构化补充：来源与定时任务名（正文里通常没有）
func userNotifyAdviceMeta(ev schedule.UserNotifyEvent) string {
	var parts []string
	if ev.JobName != "" {
		parts = append(parts, "定时任务："+ev.JobName)
	}
	if ev.Source != "" {
		parts = append(parts, "来源："+ev.Source)
	}
	return strings.Join(parts, "｜")
}

// userNotifySource 邮件来源：新代码在事件里显式给；旧生产者没给时按 JobName 推断。
func userNotifySource(ev schedule.UserNotifyEvent) string {
	if ev.Source != "" {
		return ev.Source
	}
	if ev.JobName != "" {
		return "job.run"
	}
	return "tool.notify_user"
}

// deliver 统一投递 + 记录：先写 queued，再发，成功回写 sent、失败回写 failed。
// 所有邮件（Todo 提醒 / 定时任务结果 / 工具发信）都经这里，避免出现「发了但查不到」。
func (n *EmailNotifier) deliver(ctx context.Context, rec db.MailLog, html string) error {
	if n.db == nil {
		return n.send(ctx, rec.To, rec.CC, rec.Subject, rec.Body, html)
	}
	rec.Status = "queued"
	id, err := n.db.InsertMailLog(ctx, rec)
	if err != nil {
		slog.Warn("mail log insert failed", "source", rec.Source, "err", err)
	}
	sendErr := n.send(ctx, rec.To, rec.CC, rec.Subject, rec.Body, html)
	if id > 0 {
		status, errMsg, sentAt := "sent", "", time.Now().Format("2006-01-02 15:04:05")
		if sendErr != nil {
			status, errMsg, sentAt = "failed", sendErr.Error(), ""
		}
		// 独立 ctx：订阅者在 goroutine 里跑，请求 ctx 可能已取消
		if uerr := n.db.UpdateMailLogStatus(context.Background(), id, status, errMsg, sentAt); uerr != nil {
			slog.Warn("mail log update failed", "id", id, "err", uerr)
		}
	}
	return sendErr
}

// advise 生成 AI 建议：未注入、失败、超时或空内容一律返回空串（邮件照发）。
// 建议是增强项，不能因为它把提醒本身拖没。
func (n *EmailNotifier) advise(ctx context.Context, req AdviceRequest) string {
	if n.advice == nil {
		return ""
	}
	timeout := n.adviceTimeout
	if timeout <= 0 {
		timeout = defaultAdviceTimeout
	}
	actx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	advice, err := n.advice(actx, req)
	if err != nil {
		slog.Warn("email notify: advice failed, send without it",
			"kind", req.Kind, "subject", req.Subject, "err", err)
		return ""
	}
	return strings.TrimSpace(advice)
}

// advicePlainBlock 纯文本里的建议段，与 HTML 区块同一份内容（mail_logs 记录一致）
func advicePlainBlock(advice string) string {
	if advice == "" {
		return ""
	}
	return "\nAI 建议（仅供参考）：\n" + advice + "\n"
}

// notifyUserBody 组装 user.notify 的纯文本与 HTML：所有 user.notify 邮件
// （notify_user / send_email / 定时任务结果）共用信件式模板，外观一致。
// 定时任务结果（JobName 非空）正文先交给注入的 AI 排版器整理；未配置、
// 排版失败或非定时任务通知时，正文用 mdToHTML 渲染，不产生额外 LLM 调用。
func (n *EmailNotifier) notifyUserBody(ctx context.Context, ev schedule.UserNotifyEvent,
	actionURL, actionLabel, advice string) (string, string) {
	footer := "本邮件由 Workbench 自动发出，内容由 AI 整理，请自行核对关键信息。"
	if ev.JobName != "" {
		footer = "" // 模板默认文案：本邮件由定时任务「…」自动生成
	}
	var bodyHTML template.HTML
	text := ev.Body
	if ev.JobName != "" && n.format != nil {
		fmtCtx, cancel := context.WithTimeout(ctx, notifyFormatTimeout)
		defer cancel()
		formatted, err := n.format(fmtCtx, ev.Subject, ev.Body, n.siteURL)
		switch {
		case err != nil || strings.TrimSpace(formatted) == "":
			slog.Warn("email notify: AI format failed, fallback to markdown",
				"user", ev.UserID, "job", ev.JobName, "err", err)
		default:
			bodyHTML, text = sanitizeAIHTML(formatted, n.siteURL), htmlToPlainText(formatted)
		}
	}
	if bodyHTML == "" {
		bodyHTML = mdToHTML(ev.Body, n.siteURL)
	}
	text += advicePlainBlock(advice)
	if actionURL != "" {
		text += "\n\n" + actionLabel + "：" + actionURL
	}
	return text, renderLetterEmailHTML(emailLetterContent{
		UserName:    ev.UserName,
		JobName:     ev.JobName,
		BodyHTML:    bodyHTML,
		AdviceHTML:  mdToHTML(advice, n.siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: actionLabel,
		Footer:      footer,
	})
}

// onTaskReminder 精确时间提醒事件处理：scheduled_time/due_time 到点触发
func (n *EmailNotifier) onTaskReminder(ctx context.Context, evt schedule.Event) {
	ev, ok := evt.Payload.(schedule.TaskReminderEvent)
	if !ok {
		return
	}
	if !n.taskEmailAllowed(ctx, ev.UserID, ev.OrgID) {
		slog.Info("email notify: task_email feature disabled, skip task.reminder", "user", ev.UserID, "task", ev.Task.ID)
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
	subject := reminderMailSubject(ev)
	advice := n.advise(ctx, AdviceRequest{
		Kind:    "task.reminder",
		Subject: subject,
		Body:    ev.Task.Content,
		Meta: fmt.Sprintf("任务：%s｜提醒：%s｜时刻：%s｜计划：%s｜截止：%s｜状态：%s｜优先级：%s｜进度：%d%%",
			ev.Task.Title, reminderActionLabel(ev), ev.At, ev.Task.Scheduled, ev.Task.Due,
			statusLabel(ev.Task.Status), priorityLabel(ev.Task.Priority), ev.Task.Progress),
	})
	subject, text, html := reminderMailContent(ev, n.siteURL, advice)
	cc := n.taskCCEmails(ctx, ev.Task, ev.OrgID, ev.UserID)
	rec := db.MailLog{
		OrgID: ev.OrgID, UserID: ev.UserID, Source: "task.reminder",
		To: to, CC: cc, Subject: subject, Body: text,
		RelatedType: "task", RelatedID: string(ev.Task.ID), RelatedLabel: ev.Task.Title,
	}
	if err := n.deliver(ctx, rec, html); err != nil {
		slog.Error("email notify: send failed", "to", to, "cc", len(cc), "kind", ev.Kind, "err", err)
		return
	}
	slog.Info("email notify: sent (task.reminder)", "to", to, "cc", len(cc), "kind", ev.Kind, "task", string(ev.Task.ID))
}

// taskCCEmails 解析任务抄送人邮箱：只取同组织、有邮箱的用户；跳过本人、去重。
// 单个抄送人查询失败只跳过该人，不影响主收件人投递。
func (n *EmailNotifier) taskCCEmails(ctx context.Context, task db.TaskItem, orgID, ownerID int64) []string {
	if len(task.CC) == 0 {
		return nil
	}
	out := make([]string, 0, len(task.CC))
	seen := make(map[int64]bool, len(task.CC))
	for _, uid := range task.CC {
		if uid == 0 || uid == ownerID || seen[uid] {
			continue
		}
		seen[uid] = true
		// 同组织校验（不限状态：禁用账户也可被抄送）；跨组织 id 一律忽略
		if ok, err := n.db.IsOrgMember(ctx, uid, orgID); err != nil || !ok {
			continue
		}
		if email, err := n.db.GetUserEmail(ctx, uid); err == nil && strings.TrimSpace(email) != "" {
			out = append(out, strings.TrimSpace(email))
		}
	}
	return out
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

// reminderHeadAction 提醒类型对应的主题词与动作描述（主题与正文共用一份判断）
func reminderHeadAction(ev schedule.TaskReminderEvent) (head, action string) {
	switch ev.Kind {
	case "start":
		return "计划开始", "计划开始时间已到"
	case "custom":
		head = "任务提醒"
		if ev.Offset == 0 {
			return head, "提醒时间已到（准时）"
		}
		return head, reminderOffsetLabel(ev.Offset) + "提醒"
	case "repeat":
		// 跨天任务：任务持续期内按 repeat 节拍每天提醒，今天仍在期内
		return "任务提醒", "持续期内每日提醒"
	default:
		return "即将截止", "截止时间已到"
	}
}

// reminderMailSubject 精确提醒主题（advise 需要先知道这封邮件在说什么）
func reminderMailSubject(ev schedule.TaskReminderEvent) string {
	head, _ := reminderHeadAction(ev)
	return fmt.Sprintf("%s提醒：%s（%s）", head, ev.Task.Title, ev.At)
}

// reminderActionLabel 提醒动作的人话（建议生成的结构化补充信息用）
func reminderActionLabel(ev schedule.TaskReminderEvent) string {
	_, action := reminderHeadAction(ev)
	return action
}

// reminderMailContent 组装精确时间提醒：主题 + 纯文本 + HTML（简约模板）。
// advice 为空时邮件与未接入 AI 前完全一致。
func reminderMailContent(ev schedule.TaskReminderEvent, siteURL, advice string) (subject, text, html string) {
	_, action := reminderHeadAction(ev)
	subject = reminderMailSubject(ev)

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
		AdviceHTML:  mdToHTML(advice, siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: "查看任务",
		Footer:      "到点自动发送 · " + ev.At,
	})
	return subject, b.String() + advicePlainBlock(advice), html
}

// dueMailSubject 到期提醒主题（advise 需要先知道这封邮件在说什么）
func dueMailSubject(ev schedule.TaskDueEvent) string {
	head := "今天截止"
	if ev.OverdueDays > 0 {
		head = fmt.Sprintf("已逾期 %d 天", ev.OverdueDays)
	}
	return fmt.Sprintf("任务提醒：%s（%s）", ev.Task.Title, head)
}

// dueMailContent 组装到期提醒：主题 + 纯文本 + HTML（简约模板）。
// advice 为空时邮件与未接入 AI 前完全一致。
func dueMailContent(ev schedule.TaskDueEvent, siteURL, advice string) (subject, text, html string) {
	subject = dueMailSubject(ev)
	head := "今天截止"
	if ev.OverdueDays > 0 {
		head = fmt.Sprintf("已逾期 %d 天", ev.OverdueDays)
	}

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
		AdviceHTML:  mdToHTML(advice, siteURL),
		ActionURL:   template.URL(actionURL),
		ActionLabel: "查看任务",
		Footer:      "完成任务后不再提醒 · " + time.Now().Format("2006-01-02 15:04"),
	})
	return subject, b.String() + advicePlainBlock(advice), html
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
func (n *EmailNotifier) send(ctx context.Context, to string, cc []string, subject, textBody, htmlBody string) error {
	// 授权码优先取配置里的 ${EMAIL_PASS} 展开值；未配置时回落到环境变量 EMAIL_PASS（兼容旧部署）
	pass := n.cfg.Password
	if pass == "" {
		pass = emailPass()
	}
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
	rcpts := append([]string{to}, cc...)
	for _, rcpt := range rcpts {
		if err = conn.Rcpt(rcpt); err != nil {
			return err
		}
	}
	w, err := conn.Data()
	if err != nil {
		return err
	}
	msg := buildMail(n.from(), n.fromName(), to, cc, subject, textBody, htmlBody)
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
func buildMail(from, fromName, to string, cc []string, subject, textBody, htmlBody string) string {
	const layout = "Mon, 02 Jan 2006 15:04:05 -0700"
	const boundary = "----=_wb_part_7f3a"
	var b strings.Builder
	b.WriteString(fmt.Sprintf("From: %s <%s>\r\n", encodeDisplayName(fromName), from))
	b.WriteString(fmt.Sprintf("To: <%s>\r\n", to))
	if len(cc) > 0 {
		b.WriteString("Cc: " + strings.Join(cc, ", ") + "\r\n")
	}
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
