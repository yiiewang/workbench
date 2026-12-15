package server

// 定时任务触发入口：注册为 schedule.TriggerHandler（target_type="job"）。
// 规则只提供 target_id；任务定义读取、全局展开、执行、留痕与通知都在这里。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/schedule"
)

// triggerJob 通用调度器回调：读任务 → 执行 → 写历史 → 发通知。
func (s *Server) triggerJob(ctx context.Context, t db.CronTriggerWithOwner) error {
	job, err := s.db.GetAIJobAny(ctx, t.TargetID)
	if err != nil {
		return err
	}
	if job == nil {
		return fmt.Errorf("job %d not found", t.TargetID)
	}
	if !job.IsGlobal {
		return s.runAIJobOnce(ctx, *job, "cron")
	}
	// 全局公共任务：按有邮箱的用户逐个以本人身份执行，各自留痕与通知。
	targets, err := s.db.ListUsersWithEmail(ctx)
	if err != nil {
		return err
	}
	var firstErr error
	for _, u := range targets {
		perUser := *job
		perUser.UserID = u.UserID
		perUser.OrgID = u.OrgID
		if err := s.runAIJobOnce(ctx, perUser, "cron"); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	slog.Info("global job dispatched", "job", job.ID, "users", len(targets))
	return firstErr
}

// RunJobNow 按 id 立即执行一次任务（手动触发）：读任务 → 执行 → 写历史 → 发通知。
// 与 cron 路径的差异：
//   - 归属校验以调用者身份；全局公共任务只按调用者跑一次，不 ListUsersWithEmail 展开；
//   - 不占用/改写 cron 的租约，避免和定时触发互相阻塞（副作用由界面审批兜底）。
func (s *Server) RunJobNow(ctx context.Context, orgID, userID, jobID int64) error {
	job, err := s.db.GetAIJob(ctx, orgID, userID, jobID)
	if err != nil {
		return err
	}
	if job != nil {
		return s.runAIJobOnce(ctx, db.AIJobWithOwner{AIJob: *job, OrgID: orgID, UserID: userID}, "manual")
	}
	// 全局公共任务（user_id IS NULL）GetAIJob 查不到：按调用者身份跑一次
	anyJob, err := s.db.GetAIJobAny(ctx, jobID)
	if err != nil {
		return err
	}
	if anyJob == nil || !anyJob.IsGlobal {
		return fmt.Errorf("job %d not found or not owned by current user", jobID)
	}
	perUser := *anyJob
	perUser.OrgID = orgID
	perUser.UserID = userID
	return s.runAIJobOnce(ctx, perUser, "manual")
}

// runAIJobOnce 执行一次任务并投递结果；返回执行错误供规则状态回写。
// 投递策略（docs/08）：默认只写站内信 + 审计，不发邮件；邮件必须显式开启
// （任务 notify.email=true，或流程内 tool/send_email 步骤自行发布通知事件）。
func (s *Server) runAIJobOnce(ctx context.Context, job db.AIJobWithOwner, trigger string) error {
	// 打扰预算：静默时段 / 每日上限命中时整轮跳过——不写 run、不发信、不烧 token
	if skip, why := s.jobPolicySkip(ctx, job, trigger); skip {
		slog.Info("job skipped by policy", "job", job.ID, "name", job.Name, "reason", why)
		return nil
	}
	res, err := s.execAIJob(ctx, job, trigger)
	attempts := 1
	// 仅无写操作时按 job.Retry 重试；写操作重跑可能重复副作用。
	for attempt := 1; err != nil && res.Retryable && attempt <= job.Retry; attempt++ {
		select {
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
		slog.Warn("retry scheduled job", "job", job.ID, "attempt", attempt)
		res, err = s.execAIJob(ctx, job, trigger)
		attempts++
	}
	// 空跑：模型明确表示「没什么可说的」时，不投递——但历史与审计照记
	noop := err == nil && isNoOpOutput(res.Output)
	subject, body := s.renderAIJobNotify(job, res, err)
	// 站内信：默认渠道，主题用任务名（失败加前缀），正文与邮件同源
	inboxSubject := job.Name
	if err != nil {
		inboxSubject = "失败 · " + job.Name
	}
	channels := "inbox"
	if noop {
		channels = ""
	}
	ccTargets, ccSkipped := s.jobCCUsers(context.Background(), job)
	if s.db != nil && !noop {
		link := inboxRunLink(job.ID, res)
		status, summary, entType, entID, anchor := inboxOutcome(res, err)
		if _, ierr := s.db.InsertInboxMessage(context.Background(), db.InboxMessage{
			OrgID: job.OrgID, UserID: job.UserID, Source: "job_run",
			SourceID: fmt.Sprint(res.RunRowID), Subject: inboxSubject, Body: body,
			Link: link, Status: status, Summary: summary,
			EntityType: entType, EntityID: entID, Anchor: anchor,
		}); ierr != nil {
			slog.Warn("inbox write failed", "job", job.ID, "user", job.UserID, "err", ierr)
		}
		// 抄送对象也收一条站内信：邮件里出现的内容，系统内要能追溯
		// 禁用账户（邮箱联系人）没有站内信入口，跳过
		for _, t := range ccTargets {
			if t.Disabled {
				continue
			}
			if _, cerr := s.db.InsertInboxMessage(context.Background(), db.InboxMessage{
				OrgID: job.OrgID, UserID: t.ID, Source: "job_run",
				SourceID: fmt.Sprint(res.RunRowID), Subject: ccInboxSubject(inboxSubject), Body: body,
				Link: link, Status: status, Summary: summary,
				EntityType: entType, EntityID: entID, Anchor: anchor,
			}); cerr != nil {
				slog.Warn("inbox cc write failed", "job", job.ID, "user", t.ID, "err", cerr)
			}
		}
	}
	if !noop && jobEmailNotifyEnabled(job.Notify) && s.bus != nil &&
		s.userFeatureEnabled(ctx, job.UserID, job.OrgID, db.FeatureTaskEmail) {
		channels = "inbox,email"
		userName := ""
		if s.db != nil {
			if _, name, e := s.db.GetUserNames(context.Background(), job.OrgID, job.UserID); e == nil {
				userName = name
			}
		}
		ccEmails := make([]string, 0, len(ccTargets))
		for _, t := range ccTargets {
			if email, err := s.db.GetUserEmail(context.Background(), t.ID); err == nil && strings.TrimSpace(email) != "" {
				ccEmails = append(ccEmails, strings.TrimSpace(email))
			}
		}
		// 发布事件用独立 ctx：runCtx 结束后异步订阅者仍要执行。
		s.bus.Publish(context.Background(), schedule.Event{
			Topic: schedule.TopicUserNotify,
			Payload: schedule.UserNotifyEvent{
				UserID: job.UserID, OrgID: job.OrgID, Subject: subject, Body: body,
				UserName: userName, JobName: job.Name, CC: ccEmails,
				Source: "job.run", JobID: job.ID,
			},
		})
	}
	// 审计：一次执行一条 finish，记录最终状态与实际投递渠道
	status := "ok"
	if err != nil {
		status = "error: " + err.Error()
	}
	finishDetail, _ := json.Marshal(map[string]any{
		"job": job.Name, "pipelineRunId": res.PipelineRunID, "runRowId": res.RunRowID,
		"attempts": attempts, "error": errMsgOf(err), "noop": noop,
		"cc": map[string]any{"resolved": ccUserIDs(ccTargets), "skipped": ccSkipped},
	})
	_ = s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: job.OrgID, UserID: job.UserID, Action: "job.run.finish", Category: "job",
		TargetType: "job", TargetID: fmt.Sprint(job.ID), TargetLabel: job.Name, Trigger: trigger,
		Status: status, DurationMs: res.DurationMs, Channels: channels, Detail: string(finishDetail),
	})
	return err
}

// errMsgOf 审计 detail 里的错误文本（无错误时为空串）
func errMsgOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// jobEmailNotifyEnabled 任务是否显式开启邮件投递（notify_json 的 email 字段）。
// 默认 false：执行结果只进站内信；未显式开启时任何路径都不发邮件。
func jobEmailNotifyEnabled(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var cfg struct {
		Email bool `json:"email"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return false
	}
	return cfg.Email
}

// isNoOpOutput 判定「这轮没什么可说的」：首行是 SKIP / NOOP / 无需打扰。
// 只认首行并限制长度，避免正文里偶然出现 skip 就被吞掉。
func isNoOpOutput(out string) bool {
	out = strings.TrimSpace(out)
	if out == "" {
		return false
	}
	first := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	if len([]rune(first)) > 12 {
		return false
	}
	first = strings.Trim(first, "。.！!*`_ \t")
	switch strings.ToLower(first) {
	case "skip", "noop", "no-op", "无需打扰", "无新进展":
		return true
	}
	return false
}

// renderAIJobNotify 按 target 类型组织邮件主题与正文。
func (s *Server) renderAIJobNotify(job db.AIJobWithOwner, res aiJobRunResult, runErr error) (string, string) {
	subject, body := "[定时任务] "+job.Name, res.Output
	if runErr != nil {
		subject = "[定时任务失败] " + job.Name
		if strings.TrimSpace(body) == "" {
			body = "任务「" + job.Name + "」执行失败：" + runErr.Error() +
				"\n\n请检查任务配置或 AI 配置（ai.base_url / AI_API_KEY）后重试。"
		}
		// 失败也要能点进去看断在哪一步，不能只在正文里读一句错误
		if job.TargetType == aiJobTypePipeline && strings.TrimSpace(s.cfg.SiteURL) != "" {
			body += "\n\n详细结果：" + strings.TrimRight(s.cfg.SiteURL, "/") + inboxRunLink(job.ID, res)
		}
		return subject, body
	}
	switch job.TargetType {
	case aiJobTypeTool, aiJobTypeInterface:
		if strings.TrimSpace(body) != "" {
			body = "```\n" + body + "\n```"
		}
	case aiJobTypePipeline:
		if strings.TrimSpace(s.cfg.SiteURL) != "" {
			body += "\n\n详细结果：" + strings.TrimRight(s.cfg.SiteURL, "/") + inboxRunLink(job.ID, res)
		}
	}
	return subject, body
}

// inboxOutcome 把一次执行结果压成消息能自己解释的字段（docs/10 §5.1）：
// 成败、一句话结论、证据指向（哪次运行、哪一步）。
func inboxOutcome(res aiJobRunResult, runErr error) (status, summary, entityType, entityID, anchor string) {
	status = "ok"
	if runErr != nil {
		status = "failed"
	}
	for _, st := range res.Steps {
		if st.Status == "failed" {
			status = "failed"
			if anchor == "" {
				anchor = st.ID
			}
		}
	}
	if id := strings.TrimSpace(res.PipelineRunID); id != "" {
		entityType, entityID = "pipeline_run", id
	} else if res.RunRowID > 0 {
		entityType, entityID = "job_run", strconv.FormatInt(res.RunRowID, 10)
	}
	summary = inboxSummary(res.Output, runErr)
	return
}

// inboxSummaryMax 摘要上限：列表两行、提示条一行都够用
const inboxSummaryMax = 200

// inboxSummary 从输出里取「结论」而不是开头。模型输出常见结构是「过程 → 结论」，
// 直接截开头往往只拿到第一项条目，读起来不知道这轮到底发生了什么。
// 规则：失败取错误文本；否则从后往前找结论段（结论/总结/综上/建议/结果），
// 找不到就取最后一段，再不行取第一段。
func inboxSummary(output string, runErr error) string {
	if runErr != nil {
		if s := strings.TrimSpace(runErr.Error()); s != "" {
			return clipSummary(s)
		}
	}
	text := strings.TrimSpace(output)
	if text == "" {
		return ""
	}
	text = strings.ReplaceAll(text, "```", "")
	paras := strings.Split(text, "\n\n")
	clean := make([]string, 0, len(paras))
	for _, p := range paras {
		p = strings.TrimLeft(strings.TrimSpace(p), "#>-*• ")
		p = strings.Join(strings.Fields(p), " ")
		if p != "" {
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	for i := len(clean) - 1; i >= 0; i-- {
		if conclusionPrefix(clean[i]) {
			return clipSummary(clean[i])
		}
	}
	return clipSummary(clean[len(clean)-1])
}

// conclusionPrefix 段落是否以结论类词开头（标题被 markdown 符号挡住也算）
func conclusionPrefix(s string) bool {
	for _, kw := range []string{"结论", "总结", "综上", "建议", "结果", "一句话"} {
		if strings.HasPrefix(s, kw) {
			return true
		}
	}
	return false
}

func clipSummary(s string) string {
	if r := []rune(s); len(r) > inboxSummaryMax {
		return string(r[:inboxSummaryMax]) + "…"
	}
	return s
}

// inboxRunLink 站内信/邮件正文的落地页：指向那一次运行的可寻址证据页。
// 运行行自带 definition + steps + status，页面不依赖任务表单即可独立解释；
// 失败时带 node=<失败步骤>，点进去直接定位到断掉的那一步（见 docs/10）。
// 没有运行行（工具类 target 未走编排）时退回任务详情。
func inboxRunLink(jobID int64, res aiJobRunResult) string {
	runID := strings.TrimSpace(res.PipelineRunID)
	if runID == "" {
		return "/jobs?id=" + fmt.Sprint(jobID)
	}
	link := "/runs/" + url.PathEscape(runID)
	for _, st := range res.Steps {
		if st.Status == "failed" {
			return link + "?node=" + url.QueryEscape(st.ID)
		}
	}
	return link
}

// upsertAIJobTrigger 写入/更新任务的调度规则（target_type="job"）。
func (s *Server) upsertAIJobTrigger(ctx context.Context, orgID, userID, jobID int64, cronExpr string, enabled bool) error {
	triggers, err := s.db.ListCronTriggers(ctx, orgID, userID, "job", jobID, 1)
	if err != nil {
		return err
	}
	if len(triggers) > 0 {
		return s.db.UpdateCronTrigger(ctx, orgID, userID, triggers[0].ID, cronExpr, enabled)
	}
	_, err = s.db.CreateCronTrigger(ctx, orgID, userID, "job", jobID, cronExpr, enabled)
	return err
}

// deleteAIJobTriggers 删除任务的调度规则，避免留下孤儿规则。
func (s *Server) deleteAIJobTriggers(ctx context.Context, orgID, userID, jobID int64) error {
	return s.db.DeleteCronTriggersForTarget(ctx, orgID, userID, "job", jobID)
}
