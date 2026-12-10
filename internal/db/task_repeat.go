package db

// 重复任务的实例生成（RFC 5545 RRULE 子集：freq/interval/byDay/until/count）。
//
// 语义：系列首条任务（parent_task_id = ''）保存规则；完成或「跳过本次」时，
// 在同一个事务里按下一条日期插入一条新的真实任务，新任务的 parent_task_id
// 指向系列首条。新实例同样是普通任务行——提醒、进度、编辑、删除全部复用现有链路。
//
// 日历仍按 repeat_rule 展开未来虚拟实例（预览），前端按 parent_task_id 去重：
// 同系列已生成的真实实例优先，避免「预览 + 真实行」重复显示。

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrTaskNotFound 任务不存在或不属于当前用户
var ErrTaskNotFound = errors.New("task not found")

// ErrNotRepeatable 一次性任务不能「跳过本次」
var ErrNotRepeatable = errors.New("task is not repeating")

// ErrInvalidDeleteScope 删除范围非法（只接受 one / after / series）
var ErrInvalidDeleteScope = errors.New("invalid delete scope")

const taskDateLayout = "2006-01-02"

const day = 24 * time.Hour

// nextRepeatDate 计算 base 之后的下一个重复日期（YYYY-MM-DD）。
// base 为当前实例的计划开始日期；ok=false 表示规则无法继续（非法日期/频率）。
func nextRepeatDate(base string, rule *RepeatRule) (string, bool) {
	t, err := time.Parse(taskDateLayout, base)
	if err != nil {
		return "", false
	}
	r := normalizeRepeatRule(rule)
	if r == nil {
		return "", false
	}
	var next time.Time
	switch r.Freq {
	case "daily":
		next = t.AddDate(0, 0, r.Interval)
	case "weekdays":
		// 步进 N 个工作日（跳过周六周日）
		next = t
		for stepped := 0; stepped < r.Interval; {
			next = next.AddDate(0, 0, 1)
			if wd := next.Weekday(); wd != time.Saturday && wd != time.Sunday {
				stepped++
			}
		}
	case "weekly":
		next = t.AddDate(0, 0, 7*r.Interval)
	case "monthly":
		if len(r.ByDay) > 0 {
			return nextMonthlyByDay(t, r)
		}
		next = addMonthsClamped(t, r.Interval)
	case "yearly":
		next = addMonthsClamped(t, 12*r.Interval)
	default:
		return "", false
	}
	return next.Format(taskDateLayout), true
}

// repeatHitsDate 判断「跨度内重复提醒」在某天是否该提醒。
// 只用于跨天任务（due 晚于 scheduled）：任务本身覆盖这几天，repeat 仅决定提醒节奏，
// 因此按同一套 freq/interval 判断「今天是否落在提醒节拍上」，而不是生成新实例。
func repeatHitsDate(base string, rule *RepeatRule, date string) bool {
	r := normalizeRepeatRule(rule)
	b, err := time.Parse(taskDateLayout, base)
	if r == nil || err != nil {
		return false
	}
	d, err := time.Parse(taskDateLayout, date)
	if err != nil || d.Before(b) {
		return false
	}
	days := int(d.Sub(b) / day)
	switch r.Freq {
	case "daily":
		return days%r.Interval == 0
	case "weekdays":
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			return false
		}
		return workdaysBetween(b, d)%r.Interval == 0
	case "weekly":
		return days%(7*r.Interval) == 0
	case "monthly":
		months := (d.Year()-b.Year())*12 + int(d.Month()) - int(b.Month())
		if months%r.Interval != 0 {
			return false
		}
		// 31 号遇短月夹到月末（与 nextRepeatDate 的推进口径一致）
		lastDay := time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, d.Location()).Day()
		return d.Day() == b.Day() || (b.Day() > lastDay && d.Day() == lastDay)
	case "yearly":
		return (d.Year()-b.Year())%r.Interval == 0 && d.Month() == b.Month() && d.Day() == b.Day()
	}
	return false
}

// workdaysBetween 统计 (a, b] 内的工作日数（不含 a、含 b），与「每 N 个工作日」的步进口径一致。
func workdaysBetween(a, b time.Time) int {
	n := 0
	for t := a.AddDate(0, 0, 1); !t.After(b); t = t.AddDate(0, 0, 1) {
		if t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
			n++
		}
	}
	return n
}

// nextMonthlyByDay 按「每月第 N 个星期 X」推进，并保留当前实例相对锚点的日偏移。
// 例：锚点 = 每月第一个周五，当前实例 scheduled = 锚点 - 7 天；
// 下一条 = 下月锚点 - 7 天。偏移量取「最近锚点」反推，因此提前/延后提醒都能表达。
func nextMonthlyByDay(t time.Time, rule *RepeatRule) (string, bool) {
	anchor, entry, ok := nearestMonthlyAnchor(t, rule.ByDay)
	if !ok {
		return "", false
	}
	offset := int(t.Sub(anchor).Round(day) / day)
	// 从锚点所在月开始，按 interval 逐月重算「第 N 个星期 X」——
	// 不能直接在锚点日期上加月份（12 月的第一个周五 ≠ 1 月的第一个周五）。
	month := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, t.Location())
	for cycle := 0; cycle < 12; cycle++ {
		month = month.AddDate(0, rule.Interval, 0)
		nextAnchor, exists := monthlyAnchor(month.Year(), month.Month(), entry, t.Location())
		if !exists {
			continue // 该月没有第 N 个星期 X（如第五个周五），跳过本周期
		}
		return nextAnchor.AddDate(0, 0, offset).Format(taskDateLayout), true
	}
	return "", false
}

// nearestMonthlyAnchor 在 t 前后 3 个月内找与 t 距离最近的锚点（连同命中的 byDay 项）。
// 取最近而非「当月」，是为了让「非农日提前一周」这类负偏移落在正确的月份。
func nearestMonthlyAnchor(t time.Time, byDay []RepeatByDay) (time.Time, RepeatByDay, bool) {
	var best time.Time
	var entry RepeatByDay
	bestDiff := int(^uint(0) >> 1)
	found := false
	for m := -1; m <= 2; m++ {
		month := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location()).AddDate(0, m, 0)
		for _, d := range byDay {
			a, ok := monthlyAnchor(month.Year(), month.Month(), d, t.Location())
			if !ok {
				continue
			}
			diff := int(t.Sub(a).Round(day) / day)
			if diff < 0 {
				diff = -diff
			}
			if diff < bestDiff {
				best, entry, bestDiff, found = a, d, diff, true
			}
		}
	}
	return best, entry, found
}

// monthlyAnchor 返回某月第 ordinal 个 weekday 的日期；越界（如某月只有 4 个周五却要第 5 个）返回 false。
func monthlyAnchor(year int, month time.Month, d RepeatByDay, loc *time.Location) (time.Time, bool) {
	goWeekday := time.Weekday(d.Weekday % 7) // RFC 1=周一…7=周日 → Go 0=周日
	ordinal := d.Ordinal
	if ordinal == 0 {
		ordinal = 1
	}
	if ordinal > 0 {
		first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
		delta := (int(goWeekday) - int(first.Weekday()) + 7) % 7
		got := first.AddDate(0, 0, delta+(ordinal-1)*7)
		if got.Month() != month {
			return time.Time{}, false
		}
		return got, true
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, loc) // 下月第 0 天 = 本月最后一天
	delta := (int(last.Weekday()) - int(goWeekday) + 7) % 7
	got := last.AddDate(0, 0, -delta+(ordinal+1)*7)
	if got.Month() != month {
		return time.Time{}, false
	}
	return got, true
}

// addMonthsClamped 按月推进并把「31 号遇短月」夹到月末，避免实例永久中断。
func addMonthsClamped(t time.Time, months int) time.Time {
	year, month := t.Year(), t.Month()
	target := time.Date(year, month, 1, 0, 0, 0, 0, t.Location()).AddDate(0, months, 0)
	lastDay := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
	d := t.Day()
	if d > lastDay {
		d = lastDay
	}
	return time.Date(target.Year(), target.Month(), d, 0, 0, 0, 0, t.Location())
}

// generateNextRepeatInstance 事务内生成下一条实例，返回新任务 id（空 = 规则已结束）。
// 规则优先取当前任务；实例自身没带规则时回落到系列首条（parent）的规则。
func generateNextRepeatInstance(ctx context.Context, tx *sql.Tx, orgID, userID int64, task TaskItem) (string, error) {
	rule := normalizeRepeatRule(task.Repeat)
	root := task.ParentTaskID
	if root == "" {
		root = string(task.ID)
	}
	if rule == nil && task.ParentTaskID != "" {
		var raw string
		err := tx.QueryRowContext(ctx,
			`SELECT repeat_rule FROM tasks WHERE org_id=? AND user_id=? AND id=?`,
			orgID, userID, task.ParentTaskID).Scan(&raw)
		if err != nil && err != sql.ErrNoRows {
			return "", err
		}
		rule = decodeTaskRepeat(raw)
	}
	if rule == nil || task.Scheduled == "" {
		return "", nil
	}
	// 跨天任务（due 晚于 scheduled）的 repeat 是「跨度内重复提醒」，不是系列：
	// 任务本身已经覆盖这几天，完成/跳过都不该再生成下一条实例。
	if task.Due != "" && task.Due > task.Scheduled {
		return "", nil
	}

	nextDate, ok := nextRepeatDate(task.Scheduled, rule)
	if !ok {
		return "", nil
	}
	if rule.Until != "" && nextDate > rule.Until {
		return "", nil
	}
	if rule.Count > 0 {
		var n int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM tasks WHERE org_id=? AND user_id=? AND (id=? OR parent_task_id=?)`,
			orgID, userID, root, root).Scan(&n); err != nil {
			return "", err
		}
		if n >= rule.Count {
			return "", nil
		}
	}

	// 保留 scheduled → due 的跨度（跨天任务）
	span := 0
	if task.Scheduled != "" && task.Due != "" && task.Due >= task.Scheduled {
		start, err1 := time.Parse(taskDateLayout, task.Scheduled)
		end, err2 := time.Parse(taskDateLayout, task.Due)
		if err1 == nil && err2 == nil {
			span = int(end.Sub(start).Round(day) / day)
		}
	}
	nextDue := ""
	if span >= 0 && task.Due != "" {
		if d, err := time.Parse(taskDateLayout, nextDate); err == nil {
			nextDue = d.AddDate(0, 0, span).Format(taskDateLayout)
		}
	}

	newID := newRepeatTaskID()
	repeat := *rule
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tasks (id, user_id, org_id, title, content, status, priority, scheduled, due, scheduled_time, due_time, progress, assignee, postponed_count, auto_postponed, sort_order, files, tags, reminders, cc, repeat_rule, parent_task_id)
		 VALUES (?, ?, ?, ?, ?, 'todo', ?, ?, ?, ?, ?, 0, ?, 0, 0, ?, ?, ?, ?, ?, ?, ?)`,
		newID, userID, orgID, task.Title, task.Content, task.Priority,
		nextDate, nextDue, task.ScheduledTime, task.DueTime,
		string(task.Assignee), task.SortOrder,
		encodeTaskFiles(task.Files), encodeTaskTags(task.Tags), encodeTaskReminders(task.Reminders), encodeTaskCC(task.CC),
		encodeTaskRepeat(&repeat), root,
	); err != nil {
		return "", err
	}
	return newID, nil
}

// newRepeatTaskID 生成实例 id（时间戳 + 随机后缀，与前端/AI 生成的任务 id 不冲突）
func newRepeatTaskID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("rep-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b))
}

// SkipTask 跳过本次重复任务：生成下一条实例后删除当前实例（一次事务）。
// 返回下一条实例 id（空 = 规则已结束，当前实例仍被删除）与新 revision。
func (d *DB) SkipTask(ctx context.Context, orgID, userID int64, taskID string) (string, int64, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var t TaskItem
	var autoP int
	var filesJSON, tagsJSON, remindersJSON, repeatJSON, ccJSON string
	err = tx.QueryRowContext(ctx,
		`SELECT id, title, content, status, priority, scheduled, due, scheduled_time, due_time, progress, assignee, postponed_count, auto_postponed, sort_order, files, tags, reminders, repeat_rule, parent_task_id, cc
		 FROM tasks WHERE org_id=? AND user_id=? AND id=?`,
		orgID, userID, taskID).
		Scan(&t.ID, &t.Title, &t.Content, &t.Status, &t.Priority, &t.Scheduled, &t.Due, &t.ScheduledTime, &t.DueTime, &t.Progress, &t.Assignee, &t.PostponedCount, &autoP, &t.SortOrder, &filesJSON, &tagsJSON, &remindersJSON, &repeatJSON, &t.ParentTaskID, &ccJSON)
	if err == sql.ErrNoRows {
		return "", 0, ErrTaskNotFound
	}
	if err != nil {
		return "", 0, err
	}
	t.AutoPostponed = autoP == 1
	t.Files = decodeTaskFiles(filesJSON)
	t.Tags = decodeTaskTags(tagsJSON)
	t.Reminders = decodeTaskReminders(remindersJSON)
	t.CC = decodeTaskCC(ccJSON)
	t.Repeat = decodeTaskRepeat(repeatJSON)
	if t.Repeat == nil && t.ParentTaskID == "" {
		return "", 0, ErrNotRepeatable
	}

	nextID, err := generateNextRepeatInstance(ctx, tx, orgID, userID, t)
	if err != nil {
		return "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE org_id=? AND user_id=? AND id=?`, orgID, userID, taskID); err != nil {
		return "", 0, err
	}
	rev, err := bumpUserRevision(ctx, tx, userID)
	if err != nil {
		return "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = datetime('now') WHERE id = ?`, userID); err != nil {
		return "", 0, err
	}
	return nextID, rev, tx.Commit()
}

// DeleteTaskScoped 按范围删除任务（DELETE /api/tasks/{id}?scope=）：
//   - one：只删本条。删的是系列首条且还有实例时，把计划日最早的实例提升为新首条，
//     其余实例改指它——否则剩下的实例 parent_task_id 指向已删除行，系列会哑掉。
//   - after：本条 + 同系列计划日不早于本条的行（首条被删时退化为整个系列）。
//   - series：首条 + 该系列全部实例（含已完成）。
//
// 返回删除条数、被提升的新首条 id（无则空串）与新 revision。
func (d *DB) DeleteTaskScoped(ctx context.Context, orgID, userID int64, taskID, scope string) (int, string, int64, error) {
	if scope == "" {
		scope = "one"
	}
	if scope != "one" && scope != "after" && scope != "series" {
		return 0, "", 0, ErrInvalidDeleteScope
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, "", 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var parentID, scheduled, repeatJSON string
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(parent_task_id, ''), scheduled, COALESCE(repeat_rule, '')
		 FROM tasks WHERE org_id=? AND user_id=? AND id=?`, orgID, userID, taskID).
		Scan(&parentID, &scheduled, &repeatJSON)
	if err == sql.ErrNoRows {
		return 0, "", 0, ErrTaskNotFound
	}
	if err != nil {
		return 0, "", 0, err
	}

	root := parentID
	if root == "" {
		root = taskID
	}
	// 首条就是系列起点，「本条及以后」等同于删整个系列
	if scope == "after" && parentID == "" {
		scope = "series"
	}

	deleted := int64(0)
	promoted := ""
	// 只有 DELETE 计入 deleted；提升新首条时的 UPDATE 不算删除条数
	del := func(q string, args ...any) error {
		res, err := tx.ExecContext(ctx, q, args...)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			deleted += n
		}
		return nil
	}

	switch scope {
	case "series":
		if err := del(`DELETE FROM tasks WHERE org_id=? AND user_id=? AND (id=? OR parent_task_id=?)`,
			orgID, userID, root, root); err != nil {
			return 0, "", 0, err
		}
	case "after", "one":
		// after：本条 + 计划日不早于本条的同系列实例（scheduled 为空时只删本条，避免误删整段）
		if scope == "after" && parentID != "" && scheduled != "" {
			if err := del(`DELETE FROM tasks WHERE org_id=? AND user_id=? AND parent_task_id=? AND scheduled>=?`,
				orgID, userID, root, scheduled); err != nil {
				return 0, "", 0, err
			}
		}
		if err := del(`DELETE FROM tasks WHERE org_id=? AND user_id=? AND id=?`, orgID, userID, taskID); err != nil {
			return 0, "", 0, err
		}
		// 首条被删：把剩余实例里计划日最早的那条扶正，接住后续生成
		if parentID == "" {
			var newRoot string
			if err := tx.QueryRowContext(ctx,
				`SELECT id FROM tasks WHERE org_id=? AND user_id=? AND parent_task_id=?
				 ORDER BY scheduled, id LIMIT 1`, orgID, userID, root).Scan(&newRoot); err == nil && newRoot != "" {
				if _, err := tx.ExecContext(ctx, `UPDATE tasks SET parent_task_id='' WHERE org_id=? AND user_id=? AND id=?`,
					orgID, userID, newRoot); err != nil {
					return 0, "", 0, err
				}
				if _, err := tx.ExecContext(ctx, `UPDATE tasks SET parent_task_id=? WHERE org_id=? AND user_id=? AND parent_task_id=?`,
					newRoot, orgID, userID, root); err != nil {
					return 0, "", 0, err
				}
				// 实例创建时就带规则副本；万一为空（历史数据）用原首条的规则补上
				if repeatJSON != "" {
					if _, err := tx.ExecContext(ctx,
						`UPDATE tasks SET repeat_rule=? WHERE org_id=? AND user_id=? AND id=? AND COALESCE(repeat_rule,'')=''`,
						repeatJSON, orgID, userID, newRoot); err != nil {
						return 0, "", 0, err
					}
				}
				promoted = newRoot
			} else if err != nil && err != sql.ErrNoRows {
				return 0, "", 0, err
			}
		}
	}

	rev, err := bumpUserRevision(ctx, tx, userID)
	if err != nil {
		return 0, "", 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = datetime('now') WHERE id = ?`, userID); err != nil {
		return 0, "", 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, "", 0, err
	}
	return int(deleted), promoted, rev, nil
}
