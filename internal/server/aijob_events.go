package server

// 事件触发：让任务不是只在 cron 到点时醒，也能被「平台里发生的事」唤醒。
//
// 设计约束（见 docs/09）：
//   - 不新增表：订阅写 jobs.context_json.subscribe，游标写 job_state.meta（两者都已存在）
//   - 复用同一条执行路径：命中事件就调 runAIJobOnce(trigger="event")，与 cron 完全一致
//   - 事件只给「发生了什么」，不给细节：任务醒来后用 query_activity 自己查（audit / tasks）
//   - 去重靠游标：同一事件不会重复唤醒；任务逾期按天去重，不会每分钟轰炸
//
// 支持的事件（都来自既有数据）：
//   job.failed    —— 平台内任一任务执行失败（游标 = job_runs.id）
//   task.overdue  —— 当前用户有逾期未完成的任务（游标 = 日期，一天一次）

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// 事件名常量
const (
	eventJobFailed   = "job.failed"
	eventTaskOverdue = "task.overdue"
)

// supportedEvents 订阅白名单；写错的名字不会静默生效
var supportedEvents = map[string]bool{
	eventJobFailed:   true,
	eventTaskOverdue: true,
}

// jobSubscribe 解析 context_json.subscribe
func jobSubscribe(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var wrapper struct {
		Subscribe []string `json:"subscribe"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil
	}
	out := make([]string, 0, len(wrapper.Subscribe))
	for _, e := range wrapper.Subscribe {
		e = strings.TrimSpace(e)
		if supportedEvents[e] {
			out = append(out, e)
		}
	}
	return out
}

// eventCursor job_state.meta 里的游标：{"cursor":{"job.failed":12,"task.overdue":"2026-12-08"}}
type eventCursor map[string]string

func cursorFromMeta(meta string) eventCursor {
	out := eventCursor{}
	if strings.TrimSpace(meta) == "" {
		return out
	}
	var wrapper struct {
		Cursor map[string]string `json:"cursor"`
	}
	if err := json.Unmarshal([]byte(meta), &wrapper); err != nil {
		return out
	}
	for k, v := range wrapper.Cursor {
		out[k] = v
	}
	return out
}

func (c eventCursor) encode() string {
	b, _ := json.Marshal(map[string]any{"cursor": c})
	return string(b)
}

// dispatchJobEvents 每轮扫描所有订阅了事件的任务；同一分钟最多唤醒一次
func (s *Server) dispatchJobEvents(ctx context.Context) {
	if s.db == nil {
		return
	}
	jobs, err := s.db.ListAllAIJobs(ctx)
	if err != nil {
		slog.Warn("list jobs for events failed", "err", err)
		return
	}
	for _, job := range jobs {
		events := jobSubscribe(job.Context)
		if len(events) == 0 || !job.Enabled {
			continue
		}
		if job.IsGlobal || job.OrgID == 0 || job.UserID == 0 {
			continue
		}
		for _, name := range events {
			hit, token, detail := s.checkEvent(ctx, job, name)
			if !hit {
				continue
			}
			if skip, why := s.jobPolicySkip(ctx, job, "event"); skip {
				slog.Info("event skipped by policy", "job", job.ID, "event", name, "reason", why)
				continue
			}
			slog.Info("event triggers job", "job", job.ID, "event", name, "detail", detail)
			if err := s.runAIJobOnce(ctx, job, "event"); err != nil {
				slog.Warn("event run failed", "job", job.ID, "event", name, "err", err)
				continue // 失败不前进游标，下一分钟重试
			}
			s.advanceCursor(ctx, job, name, token)
		}
	}
}

// checkEvent 判断事件是否发生；token 是前进游标要写入的值
func (s *Server) checkEvent(ctx context.Context, job db.AIJobWithOwner, name string) (bool, string, string) {
	st, err := s.db.GetJobState(ctx, job.ID)
	if err != nil {
		return false, "", ""
	}
	meta := ""
	if st != nil {
		meta = st.Meta
	}
	cur := cursorFromMeta(meta)

	switch name {
	case eventJobFailed:
		since := int64(0)
		if v := cur[eventJobFailed]; v != "" {
			fmt.Sscan(v, &since)
		}
		rows, err := s.db.RecentFailedRuns(ctx, job.OrgID, job.UserID, since, 20)
		if err != nil || len(rows) == 0 {
			return false, "", ""
		}
		last := rows[len(rows)-1].ID
		return true, fmt.Sprint(last), fmt.Sprintf("%d 个任务执行失败，最近一条 #%d", len(rows), last)

	case eventTaskOverdue:
		today := time.Now().Format("2006-01-02")
		if cur[eventTaskOverdue] == today {
			return false, "", "" // 一天只唤醒一次
		}
		n, err := s.db.CountOverdueTasks(ctx, job.OrgID, job.UserID, today)
		if err != nil || n == 0 {
			return false, "", ""
		}
		return true, today, fmt.Sprintf("%d 个任务已逾期", n)
	}
	return false, "", ""
}

// advanceCursor 写回 job_state.meta；state 行不存在时先建
func (s *Server) advanceCursor(ctx context.Context, job db.AIJobWithOwner, name, token string) {
	st, err := s.db.GetJobState(ctx, job.ID)
	if err != nil {
		return
	}
	if st == nil {
		if err := s.db.EnsureJobState(ctx, job.ID, ""); err != nil {
			slog.Warn("ensure job state for cursor failed", "job", job.ID, "err", err)
			return
		}
		st, err = s.db.GetJobState(ctx, job.ID)
		if err != nil || st == nil {
			return
		}
	}
	cur := cursorFromMeta(st.Meta)
	cur[name] = token
	if err := s.db.UpdateJobStateMeta(ctx, job.ID, cur.encode()); err != nil {
		slog.Warn("advance event cursor failed", "job", job.ID, "event", name, "err", err)
	}
}
