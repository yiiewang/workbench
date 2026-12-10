package schedule

// 内置定时任务：Todo 到期扫描。
//
// 触发：cron 表达式（默认每 5 分钟）
// 逻辑：扫所有用户 due <= 今天 且未完成的任务 → 逐条去重
// （同任务同一天只提醒一次：截止日当天 + 逾期每天各一次）→
// Publish("task.due", TaskDueEvent)。任务完成后不再命中扫描条件，
// 自然停止提醒；当天稍后完成也已收到一次（当天不会重发）。
//
// 提醒口径（与 todo_time_reminder 分工，详见 docs/02「提醒」与 docs/03 §5.8）：
//   - 只兜底「日期级」：09:00 之前不扫，当天到期且配了截止时刻 / 自定义提醒的任务跳过；
//   - 逾期提醒最多催 dueScanOverdueDays 天。

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// TopicTaskDue 任务到期事件主题
const TopicTaskDue = "task.due"

// TopicUserNotify 用户自定义通知事件主题（AI notify_user 工具发布，
// EmailNotifier 等渠道订阅投递给用户本人）
const TopicUserNotify = "user.notify"

// UserNotifyEvent 用户自定义通知事件载荷
type UserNotifyEvent struct {
	UserID   int64
	OrgID    int64
	Subject  string   // 通知主题（邮件标题）
	Body     string   // 通知正文，可能是 Markdown / 纯文本 / JSON / HTML 等任意格式
	To       string   // 收件邮箱；空则投递到 UserID 本人邮箱（send_email 覆盖收件人时非空）
	CC       []string // 抄送地址（定时任务 notify_json.cc 解析而来；其它通知为空）
	UserName string   // 信件式模板的问候名；空则降级为「你好！」
	JobName  string   // 非空表示定时任务结果邮件，正文交给 AI 排版器整理
	// Source 邮件来源（mail_logs.source）：job.run / tool.send_email / tool.notify_user；
	// 空 = 老生产者，notify 侧按 JobName 推断。
	Source string
	// JobID 定时任务 id（Source=job.run 时用于关联跳转）
	JobID int64
}

// TopicTaskReminder 任务精确时间提醒事件主题（每分钟扫描 scheduled_time/due_time）
const TopicTaskReminder = "task.reminder"

// dueScanEarliest 到期兜底提醒最早发信时刻：09:00 之前不扫，避免 0 点邮件；
// 9 点后创建的当天任务由后续 5 分钟扫描补发（去重按天，仍只发一次）。
const dueScanEarliest = "09:00"

// dueScanOverdueDays 逾期催办上限：逾期超过 N 天的任务不再催，避免长期挂着的任务天天轰炸
const dueScanOverdueDays = 7

// TaskReminderEvent 精确时间提醒事件载荷
type TaskReminderEvent struct {
	UserID int64
	OrgID  int64
	Task   db.TaskItem
	// Kind 提醒类型：start（计划开始时刻到）| due（截止时刻到且未完成）| custom（多重提醒）
	Kind string
	// At 命中时刻 HH:mm
	At string
	// Offset 自定义提醒的提前分钟数（Kind=custom 时有意义，0 = 准时）
	Offset int
}

// TimeReminderQuerier 时间提醒 job 依赖的数据访问子集
type TimeReminderQuerier interface {
	ScanTimeReminders(ctx context.Context, today, hhmm string) ([]db.TimeReminderRow, error)
	// ScanSpanRepeatReminders 跨天任务的「跨度内重复提醒」：任务本身覆盖整天，repeat 只管提醒节奏
	ScanSpanRepeatReminders(ctx context.Context, today, hhmm string) ([]db.TimeReminderRow, error)
	ScanCustomReminders(ctx context.Context, now time.Time) ([]db.CustomReminderRow, error)
	MarkNotified(ctx context.Context, topic, dedupKey, notifyDate string) (bool, error)
}

// NewTodoTimeReminderJob 精确时间提醒任务：每分钟扫描，
// scheduled_time/due_time 命中当前时刻（且日期为今天）→ 发 task.reminder 事件。
// 显式优先：配了自定义提醒的任务不由这里发（扫描已排除），交给 runCustomReminderScan。
// 去重键只到「任务 + 分钟」：同一任务同一分钟只发一封（准点与自定义凑到一起也不重复）。
func NewTodoTimeReminderJob(q TimeReminderQuerier, loc *time.Location) (*Job, error) {
	spec, err := ParseCron("* * * * *")
	if err != nil {
		return nil, err
	}
	return &Job{
		Name: "todo_time_reminder",
		Spec: spec,
		Run: func(ctx context.Context, fireAt time.Time, bus *EventBus) {
			runTimeReminderScan(ctx, fireAt, q, loc, bus)
		},
	}, nil
}

func runTimeReminderScan(ctx context.Context, fireAt time.Time, q TimeReminderQuerier, loc *time.Location, bus *EventBus) {
	local := fireAt.In(loc)
	today := local.Format("2006-01-02")
	hhmm := local.Format("15:04")
	rows, err := q.ScanTimeReminders(ctx, today, hhmm)
	if err != nil {
		slog.Error("time reminder scan failed", "err", err)
		return
	}
	for _, r := range rows {
		// 统一去重键：任务 + 命中分钟（不再带 kind）。同一分钟内多条原因只发第一封，
		// 顺带消除「准时（custom 0）」与 start 撞车时各发一封的问题。
		ok, err := q.MarkNotified(ctx, TopicTaskReminder, string(r.Task.ID)+":"+hhmm, today)
		if err != nil {
			slog.Error("time reminder mark failed", "task", r.Task.ID, "err", err)
			continue
		}
		if !ok {
			continue
		}
		bus.Publish(ctx, Event{
			Topic: TopicTaskReminder,
			Payload: TaskReminderEvent{
				UserID: r.UserID,
				OrgID:  r.OrgID,
				Task:   r.Task,
				Kind:   r.Kind,
				At:     hhmm,
			},
		})
	}
	if len(rows) > 0 {
		slog.Info("time reminder scan published", "hits", len(rows), "at", hhmm)
	}
	runSpanRepeatReminderScan(ctx, local, q, bus)
	runCustomReminderScan(ctx, local, q, bus)
}

// runSpanRepeatReminderScan 跨天任务的「跨度内重复提醒」：任务从 scheduled 覆盖到 due，
// repeat 只决定提醒节奏（默认每天），在 scheduled_time 命中的那天发一封。
// 去重键与其它提醒共用「任务:分钟」，与「准时」撞在同一分钟时只发一封。
func runSpanRepeatReminderScan(ctx context.Context, local time.Time, q TimeReminderQuerier, bus *EventBus) {
	hhmm := local.Format("15:04")
	today := local.Format("2006-01-02")
	rows, err := q.ScanSpanRepeatReminders(ctx, today, hhmm)
	if err != nil {
		slog.Error("span repeat reminder scan failed", "err", err)
		return
	}
	for _, r := range rows {
		ok, err := q.MarkNotified(ctx, TopicTaskReminder, string(r.Task.ID)+":"+hhmm, today)
		if err != nil {
			slog.Error("span repeat reminder mark failed", "task", r.Task.ID, "err", err)
			continue
		}
		if !ok {
			continue
		}
		bus.Publish(ctx, Event{
			Topic: TopicTaskReminder,
			Payload: TaskReminderEvent{
				UserID: r.UserID,
				OrgID:  r.OrgID,
				Task:   r.Task,
				Kind:   "repeat",
				At:     hhmm,
			},
		})
	}
	if len(rows) > 0 {
		slog.Info("span repeat reminder scan published", "hits", len(rows), "at", hhmm)
	}
}

// runCustomReminderScan 多重提醒扫描：reminders 里每个偏移分钟数到点各发一次。
// 与 start/due 互斥（配了 reminders 的任务不再走默认到点提醒），
// 去重键与默认提醒共用「任务:分钟」，同一分钟只发一封。
func runCustomReminderScan(ctx context.Context, local time.Time, q TimeReminderQuerier, bus *EventBus) {
	rows, err := q.ScanCustomReminders(ctx, local)
	if err != nil {
		slog.Error("custom reminder scan failed", "err", err)
		return
	}
	hhmm := local.Format("15:04")
	today := local.Format("2006-01-02")
	for _, r := range rows {
		key := string(r.Task.ID) + ":" + hhmm
		ok, err := q.MarkNotified(ctx, TopicTaskReminder, key, today)
		if err != nil {
			slog.Error("custom reminder mark failed", "task", r.Task.ID, "err", err)
			continue
		}
		if !ok {
			continue
		}
		bus.Publish(ctx, Event{
			Topic: TopicTaskReminder,
			Payload: TaskReminderEvent{
				UserID: r.UserID,
				OrgID:  r.OrgID,
				Task:   r.Task,
				Kind:   "custom",
				At:     hhmm,
				Offset: r.Offset,
			},
		})
	}
	if len(rows) > 0 {
		slog.Info("custom reminder scan published", "hits", len(rows), "at", hhmm)
	}
}

// KnownTopics 事件主题注册表：topic → 用途说明（list_events 工具展示给
// AI，让其知道总线能力）。新增 topic 时同步登记。
var KnownTopics = []struct {
	Topic string
	Desc  string
}{
	{TopicTaskDue, "任务到期提醒（TodoDueScan 定时扫描发布，含任务/截止日/逾期天数）"},
	{TopicTaskReminder, "任务精确时间提醒（每分钟扫描 scheduled_time/due_time 的开始/截止时刻；跨天任务按 repeat 节拍在持续期内每天提醒）"},
	{TopicUserNotify, "用户自定义通知（AI notify_user / send_email 工具、定时任务结果发布，邮件投递给用户本人；所有该主题邮件共用信件式模板，定时任务结果由 AI 排版正文）"},
}

// TaskDueEvent 任务到期事件载荷：投递给订阅者（EmailNotifier 等）
type TaskDueEvent struct {
	UserID  int64
	OrgID   int64
	Task    db.TaskItem
	DueDate string // YYYY-MM-DD
	// OverdueDays 逾期天数：0 = 截止日当天，>0 = 已逾期 N 天
	OverdueDays int
}

// TaskQuerier job 依赖的数据访问子集（避免直接耦合 *db.DB，便于单测）
type TaskQuerier interface {
	// ScanDueTasks 返回所有用户 due <= today 且 status != done 的任务
	ScanDueTasks(ctx context.Context, today string) ([]db.DueTaskRow, error)
	// MarkNotified 同 (topic, taskID, date) 只标记一次；false = 今天已发过
	MarkNotified(ctx context.Context, topic, dedupKey, notifyDate string) (bool, error)
}

// NewTodoDueScanJob 构造到期扫描任务（默认 cron "*/5 * * * *"，可覆盖）
func NewTodoDueScanJob(q TaskQuerier, loc *time.Location, cronExpr string) (*Job, error) {
	if cronExpr == "" {
		cronExpr = "*/5 * * * *"
	}
	spec, err := ParseCron(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("todo due scan cron: %w", err)
	}
	return &Job{
		Name: "todo_due_scan",
		Spec: spec,
		Run: func(ctx context.Context, fireAt time.Time, bus *EventBus) {
			runDueScan(ctx, fireAt, q, loc, bus)
		},
	}, nil
}

// runDueScan 单次扫描：查到期任务 → 去重 → 发事件。
//
// 只兜底「日期级」提醒：
//   - 09:00 之前不扫（避免 0 点邮件）；
//   - 配了自定义提醒的任务完全由 reminders 接管，这里一律跳过（显式优先）；
//   - 当天到期且有截止时刻的任务由精确提醒负责，这里跳过（避免一天两封）；
//   - 逾期超过 dueScanOverdueDays 天不再催。
func runDueScan(ctx context.Context, fireAt time.Time, q TaskQuerier, loc *time.Location, bus *EventBus) {
	local := fireAt.In(loc)
	if local.Format("15:04") < dueScanEarliest {
		return
	}
	today := local.Format("2006-01-02")
	due, err := q.ScanDueTasks(ctx, today)
	if err != nil {
		slog.Error("todo due scan failed", "err", err)
		return
	}
	if len(due) == 0 {
		return
	}

	sent := 0
	for _, dt := range due {
		overdue := daysBetween(dt.Task.Due, today)
		if len(dt.Task.Reminders) > 0 {
			continue // 显式优先：自定义提醒接管这个任务
		}
		if overdue > dueScanOverdueDays {
			continue
		}
		if overdue == 0 && dt.Task.DueTime != "" {
			continue // 当天有截止时刻 → 交给 task.reminder 的 due
		}
		ok, err := q.MarkNotified(ctx, TopicTaskDue, string(dt.Task.ID), today)
		if err != nil {
			slog.Error("mark notified failed", "task", dt.Task.ID, "err", err)
			continue
		}
		if !ok {
			continue // 今天已提醒过
		}
		bus.Publish(ctx, Event{
			Topic: TopicTaskDue,
			Payload: TaskDueEvent{
				UserID:      dt.UserID,
				OrgID:       dt.OrgID,
				Task:        dt.Task,
				DueDate:     dt.Task.Due,
				OverdueDays: overdue,
			},
		})
		sent++
	}
	if sent > 0 {
		slog.Info("todo due scan published", "due", len(due), "published", sent)
	}
}

// daysBetween 两个 YYYY-MM-DD 日期差（b-a），解析失败返回 0
func daysBetween(a, b string) int {
	ta, err1 := time.Parse("2006-01-02", a)
	tb, err2 := time.Parse("2006-01-02", b)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}
