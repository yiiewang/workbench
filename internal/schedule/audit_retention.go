package schedule

// 审计与邮件记录的保留策略（docs/08）：每天 04:30 删除 keepDays 天前的数据。
// 全平台审计与邮件记录都会持续增长，保留窗口由调用方给定（当前 180 天）。

import (
	"context"
	"log/slog"
	"time"
)

// AuditPurger 审计与邮件记录清理能力（由 db.DB 实现）
type AuditPurger interface {
	PurgeAuditLogs(ctx context.Context, before string) (int64, error)
	PurgeMailLogs(ctx context.Context, before string) (int64, error)
}

// NewAuditRetentionJob 审计 + 邮件记录清理任务（同一窗口，各自独立失败）
func NewAuditRetentionJob(q AuditPurger, keepDays int) (*Job, error) {
	spec, err := ParseCron("30 4 * * *")
	if err != nil {
		return nil, err
	}
	return &Job{
		Name: "audit_retention",
		Spec: spec,
		Run: func(ctx context.Context, fireAt time.Time, _ *EventBus) {
			if keepDays <= 0 {
				return
			}
			before := fireAt.AddDate(0, 0, -keepDays).Format("2006-01-02 15:04:05")
			if n, err := q.PurgeAuditLogs(ctx, before); err != nil {
				slog.Error("audit retention purge failed", "before", before, "err", err)
			} else {
				slog.Info("audit retention purged", "before", before, "rows", n)
			}
			if n, err := q.PurgeMailLogs(ctx, before); err != nil {
				slog.Error("mail retention purge failed", "before", before, "err", err)
			} else if n > 0 {
				slog.Info("mail retention purged", "before", before, "rows", n)
			}
		},
	}, nil
}
