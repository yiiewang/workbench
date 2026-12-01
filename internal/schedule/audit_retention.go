package schedule

// 审计保留策略（docs/08）：每天 04:30 删除 keepDays 天前的 audit_logs。
// 全平台审计会持续增长，保留窗口由调用方给定（当前 180 天）。

import (
	"context"
	"log/slog"
	"time"
)

// AuditPurger 审计清理能力（由 db.DB 实现）
type AuditPurger interface {
	PurgeAuditLogs(ctx context.Context, before string) (int64, error)
}

// NewAuditRetentionJob 审计清理任务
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
			n, err := q.PurgeAuditLogs(ctx, before)
			if err != nil {
				slog.Error("audit retention purge failed", "before", before, "err", err)
				return
			}
			slog.Info("audit retention purged", "before", before, "rows", n)
		},
	}, nil
}
