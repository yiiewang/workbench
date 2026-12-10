package server

// 定时任务触发入口：注册为 schedule.TriggerHandler（target_type="job"）。
// 规则只提供 target_id；任务定义读取、全局展开、执行、留痕与通知都在这里。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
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
		link := "/jobs?id=" + fmt.Sprint(job.ID)
		if _, ierr := s.db.InsertInboxMessage(context.Background(), db.InboxMessage{
			OrgID: job.OrgID, UserID: job.UserID, Source: "job_run",
			SourceID: fmt.Sprint(res.RunRowID), Subject: inboxSubject, Body: body,
			Link: link,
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
				Link: link,
			}); cerr != nil {
				slog.Warn("inbox cc write failed", "job", job.ID, "user", t.ID, "err", cerr)
			}
		}
	}
	if !noop && jobEmailNotifyEnabled(job.Notify) && s.bus != nil {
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
		return subject, body
	}
	switch job.TargetType {
	case aiJobTypeTool, aiJobTypeInterface:
		if strings.TrimSpace(body) != "" {
			body = "```\n" + body + "\n```"
		}
	case aiJobTypePipeline:
		if strings.TrimSpace(s.cfg.SiteURL) != "" {
			body += "\n\n详细结果：" + strings.TrimRight(s.cfg.SiteURL, "/") + "/jobs?id=" + fmt.Sprint(job.ID)
		}
	}
	return subject, body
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
