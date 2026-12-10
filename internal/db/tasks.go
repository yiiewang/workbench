package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"time"
)

// encodeTaskFiles 序列化任务关联文件列表为 JSON 数组字符串（SQLite TEXT 列）。
// 空列表存 '[]'（与列默认值一致）。
func encodeTaskFiles(files []string) string {
	if len(files) == 0 {
		return "[]"
	}
	b, err := json.Marshal(files)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// decodeTaskFiles 反序列化关联文件列表；空/非法/空数组一律返回 nil。
func decodeTaskFiles(s string) []string {
	if s == "" || s == "[]" || s == "null" {
		return nil
	}
	var files []string
	if err := json.Unmarshal([]byte(s), &files); err != nil || len(files) == 0 {
		return nil
	}
	return files
}

// encodeTaskTags 序列化标签列表为 JSON 数组字符串（空 = '[]'）。
func encodeTaskTags(tags []string) string {
	if len(tags) == 0 {
		return "[]"
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// decodeTaskTags 反序列化标签列表；空/非法/空数组一律返回 nil（omitempty 不下发）。
func decodeTaskTags(s string) []string {
	if s == "" || s == "[]" || s == "null" {
		return nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(s), &tags); err != nil || len(tags) == 0 {
		return nil
	}
	return tags
}

// encodeTaskCC 序列化抄送用户 id 数组（空 = '[]'）。
func encodeTaskCC(cc []int64) string {
	if len(cc) == 0 {
		return "[]"
	}
	b, err := json.Marshal(cc)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// decodeTaskCC 反序列化抄送用户 id；空/非法/空数组一律返回 nil（omitempty 不下发）。
func decodeTaskCC(s string) []int64 {
	if s == "" || s == "[]" || s == "null" {
		return nil
	}
	var cc []int64
	if err := json.Unmarshal([]byte(s), &cc); err != nil || len(cc) == 0 {
		return nil
	}
	return cc
}

// encodeTaskReminders 序列化多重提醒偏移分钟数组（空 = '[]'）。
func encodeTaskReminders(reminders []int) string {
	if len(reminders) == 0 {
		return "[]"
	}
	b, err := json.Marshal(reminders)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// decodeTaskReminders 反序列化提醒偏移；空/非法/空数组一律返回 nil。
// 负偏移（提前量为负 = 延后）视为非法丢弃。
func decodeTaskReminders(s string) []int {
	if s == "" || s == "[]" || s == "null" {
		return nil
	}
	var raw []int
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, v := range raw {
		if v >= 0 {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// repeatFreqs 合法重复频率
var repeatFreqs = map[string]bool{
	"daily": true, "weekdays": true, "weekly": true, "monthly": true, "yearly": true,
}

// normalizeRepeatRule 归一化重复规则：未知频率返回 nil；interval 缺省 1；
// byDay 丢弃非法项（weekday 必须 1-7；ordinal 0/-1..5，0 视为 1）；count 负数归 0。
// 返回新对象，不修改入参。
func normalizeRepeatRule(r *RepeatRule) *RepeatRule {
	if r == nil || !repeatFreqs[r.Freq] {
		return nil
	}
	out := *r
	if out.Interval <= 0 {
		out.Interval = 1
	}
	if out.Count < 0 {
		out.Count = 0
	}
	if out.LeadDays < 0 {
		out.LeadDays = 0
	}
	out.ByDay = nil
	for _, d := range r.ByDay {
		if d.Weekday < 1 || d.Weekday > 7 {
			continue
		}
		if d.Ordinal == 0 {
			d.Ordinal = 1
		}
		if d.Ordinal < -1 || d.Ordinal > 5 {
			continue
		}
		out.ByDay = append(out.ByDay, d)
	}
	return &out
}

// encodeTaskRepeat 序列化重复规则；空/非法规则存空串（与列默认值一致）。
func encodeTaskRepeat(r *RepeatRule) string {
	n := normalizeRepeatRule(r)
	if n == nil {
		return ""
	}
	b, err := json.Marshal(n)
	if err != nil {
		return ""
	}
	return string(b)
}

// decodeTaskRepeat 反序列化重复规则；空/非法/未知频率返回 nil（omitempty 不下发）。
func decodeTaskRepeat(s string) *RepeatRule {
	if s == "" || s == "null" {
		return nil
	}
	var r RepeatRule
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return nil
	}
	return normalizeRepeatRule(&r)
}

// bumpUserRevision 事务内递增用户任务版本号并读回新值。
// 所有任务写路径都必须经过这里，保证 revision 严格递增（乐观锁基准）。
func bumpUserRevision(ctx context.Context, tx *sql.Tx, userID int64) (int64, error) {
	if _, err := tx.ExecContext(ctx, `UPDATE users SET revision = revision + 1 WHERE id = ?`, userID); err != nil {
		return 0, err
	}
	var rev int64
	if err := tx.QueryRowContext(ctx, `SELECT revision FROM users WHERE id = ?`, userID).Scan(&rev); err != nil {
		return 0, err
	}
	return rev, nil
}

// GetRevision 读取用户当前任务版本号（乐观锁基准；多设备轮询对账也用它）
func (d *DB) GetRevision(ctx context.Context, userID int64) (int64, error) {
	var rev int64
	err := d.conn.QueryRowContext(ctx, `SELECT revision FROM users WHERE id = ?`, userID).Scan(&rev)
	return rev, err
}

// UpdateTask 增量更新单条任务（PATCH /api/tasks/{id}），revision +1 并返回。
func (d *DB) UpdateTask(ctx context.Context, orgID, userID int64, task TaskItem) (int64, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	autoP := 0
	if task.AutoPostponed {
		autoP = 1
	}
	// 完成前状态：只有「非 done → done」的跃迁才生成下一条重复实例，
	// 编辑已完成任务的其它字段不会重复生成。任务不存在时按空处理（UPDATE 0 行）。
	var prevStatus string
	err = tx.QueryRowContext(ctx,
		`SELECT status FROM tasks WHERE org_id=? AND user_id=? AND id=?`,
		orgID, userID, string(task.ID)).Scan(&prevStatus)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	// 完成时间按状态跃迁维护：非 done → done 记一次；迁出 done 清空；其余保持原值
	completedAtSQL := "completed_at"
	switch {
	case task.Status == "done" && prevStatus != "done":
		completedAtSQL = "datetime('now','localtime')"
	case task.Status != "done":
		completedAtSQL = "''"
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE tasks SET title=?, content=?, status=?, priority=?, scheduled=?, due=?, scheduled_time=?, due_time=?, progress=?, assignee=?, postponed_count=?, auto_postponed=?, sort_order=?, files=?, tags=?, reminders=?, cc=?, repeat_rule=?, parent_task_id=?, completed_at=`+completedAtSQL+` WHERE org_id=? AND user_id=? AND id=?`,
		task.Title, task.Content, task.Status, task.Priority, task.Scheduled, task.Due, task.ScheduledTime, task.DueTime, task.Progress, string(task.Assignee), task.PostponedCount, autoP, task.SortOrder, encodeTaskFiles(task.Files), encodeTaskTags(task.Tags), encodeTaskReminders(task.Reminders), encodeTaskCC(task.CC), encodeTaskRepeat(task.Repeat), task.ParentTaskID, orgID, userID, string(task.ID))
	if err != nil {
		return 0, err
	}

	if task.Status == "done" && prevStatus != "done" && task.Repeat != nil {
		if _, err := generateNextRepeatInstance(ctx, tx, orgID, userID, task); err != nil {
			return 0, err
		}
	}

	rev, err := bumpUserRevision(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = datetime('now') WHERE id = ?`, userID); err != nil {
		return 0, err
	}
	return rev, tx.Commit()
}

// AddTask 新增单条任务（POST /api/tasks/{id}）。
// completedAtFor 新建任务时的 completed_at 值：直接完成的任务记当前时刻，其余留空
func completedAtFor(status string) string {
	if status == "done" {
		return time.Now().Format("2006-01-02 15:04:05")
	}
	return ""
}

func (d *DB) AddTask(ctx context.Context, orgID, userID int64, task TaskItem) (int64, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	autoP := 0
	if task.AutoPostponed {
		autoP = 1
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO tasks (id, user_id, org_id, title, content, status, priority, scheduled, due, scheduled_time, due_time, progress, assignee, postponed_count, auto_postponed, sort_order, files, tags, reminders, cc, repeat_rule, parent_task_id, completed_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(task.ID), userID, orgID, task.Title, task.Content, task.Status, task.Priority, task.Scheduled, task.Due, task.ScheduledTime, task.DueTime, task.Progress, string(task.Assignee), task.PostponedCount, autoP, task.SortOrder, encodeTaskFiles(task.Files), encodeTaskTags(task.Tags), encodeTaskReminders(task.Reminders), encodeTaskCC(task.CC), encodeTaskRepeat(task.Repeat), task.ParentTaskID, completedAtFor(task.Status))
	if err != nil {
		return 0, err
	}

	rev, err := bumpUserRevision(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = datetime('now') WHERE id = ?`, userID); err != nil {
		return 0, err
	}
	return rev, tx.Commit()
}

// DeleteTask 删除单条任务（DELETE /api/tasks/{id}）。
func (d *DB) DeleteTask(ctx context.Context, orgID, userID int64, taskID string) (int64, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM tasks WHERE org_id = ? AND user_id = ? AND id = ?`, orgID, userID, taskID); err != nil {
		return 0, err
	}

	rev, err := bumpUserRevision(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = datetime('now') WHERE id = ?`, userID); err != nil {
		return 0, err
	}
	return rev, tx.Commit()
}

// GetTasks 获取用户任务
func (d *DB) GetTasks(ctx context.Context, orgID, userID int64) ([]TaskItem, error) {
	rows, err := d.conn.QueryContext(ctx,
		`SELECT id, title, content, status, priority, scheduled, due, scheduled_time, due_time, progress, assignee, postponed_count, auto_postponed, sort_order, files, tags, reminders, repeat_rule, parent_task_id, created_at, completed_at, cc FROM tasks WHERE org_id = ? AND user_id = ? ORDER BY sort_order`,
		orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskItem
	for rows.Next() {
		var t TaskItem
		var autoP int
		var filesJSON, tagsJSON, remindersJSON, repeatJSON, createdAt, completedAt, ccJSON string
		if err := rows.Scan(&t.ID, &t.Title, &t.Content, &t.Status, &t.Priority, &t.Scheduled, &t.Due, &t.ScheduledTime, &t.DueTime, &t.Progress, &t.Assignee, &t.PostponedCount, &autoP, &t.SortOrder, &filesJSON, &tagsJSON, &remindersJSON, &repeatJSON, &t.ParentTaskID, &createdAt, &completedAt, &ccJSON); err != nil {
			return nil, err
		}
		t.AutoPostponed = autoP == 1
		t.Files = decodeTaskFiles(filesJSON)
		t.Tags = decodeTaskTags(tagsJSON)
		t.Reminders = decodeTaskReminders(remindersJSON)
		t.CC = decodeTaskCC(ccJSON)
		t.Repeat = decodeTaskRepeat(repeatJSON)
		t.CreatedAt = createdAt
		t.CompletedAt = completedAt
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// ScanDueTasks 全库扫描到期任务（schedule 包 TodoDueScan job 用）：
// 所有用户 due <= today 且 status != done 的任务，JOIN users 确保用户存在。
// 提醒去重由调用方经 MarkNotified 完成（notify_log 表），此处不做过滤；
// due_time / reminders 一并带出，由调用方判断「当天到期」是否该由本通道兜底。
func (d *DB) ScanDueTasks(ctx context.Context, today string) ([]DueTaskRow, error) {
	rows, err := d.conn.QueryContext(ctx, `
		SELECT t.id, t.title, t.content, t.status, t.priority, t.scheduled, t.due, t.due_time, t.reminders,
		       t.progress, t.user_id, t.org_id, t.cc
		FROM tasks t
		JOIN users u ON u.id = t.user_id
		WHERE t.due != '' AND t.due <= ? AND t.status != 'done'
		ORDER BY t.due, t.user_id
	`, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DueTaskRow
	for rows.Next() {
		var r DueTaskRow
		var remindersJSON, ccJSON string
		if err := rows.Scan(&r.Task.ID, &r.Task.Title, &r.Task.Content, &r.Task.Status, &r.Task.Priority,
			&r.Task.Scheduled, &r.Task.Due, &r.Task.DueTime, &remindersJSON,
			&r.Task.Progress, &r.UserID, &r.OrgID, &ccJSON); err != nil {
			return nil, err
		}
		r.Task.Reminders = decodeTaskReminders(remindersJSON)
		r.Task.CC = decodeTaskCC(ccJSON)
		out = append(out, r)
	}
	return out, nil
}

// DueTaskRow 到期扫描结果行（schedule 包消费）
type DueTaskRow struct {
	Task   TaskItem
	UserID int64
	OrgID  int64
}

// GetTaskByID 按 id 查单条任务（完整字段，含 content 全文）。
// org/user 归属过滤内嵌在 WHERE 中：不存在或非本人任务统一返回 exists=false。
// GET /api/tasks/{id} 详情接口用（列表响应已瘦身不含 content，编辑前拉详情）。
func (d *DB) GetTaskByID(ctx context.Context, orgID, userID int64, taskID string) (TaskItem, bool, error) {
	var t TaskItem
	var autoP int
	var filesJSON, tagsJSON, remindersJSON, repeatJSON, createdAt, completedAt, ccJSON string
	err := d.conn.QueryRowContext(ctx,
		`SELECT id, title, content, status, priority, scheduled, due, scheduled_time, due_time, progress, assignee, postponed_count, auto_postponed, sort_order, files, tags, reminders, repeat_rule, parent_task_id, created_at, completed_at, cc FROM tasks WHERE org_id = ? AND user_id = ? AND id = ?`,
		orgID, userID, taskID).
		Scan(&t.ID, &t.Title, &t.Content, &t.Status, &t.Priority, &t.Scheduled, &t.Due, &t.ScheduledTime, &t.DueTime, &t.Progress, &t.Assignee, &t.PostponedCount, &autoP, &t.SortOrder, &filesJSON, &tagsJSON, &remindersJSON, &repeatJSON, &t.ParentTaskID, &createdAt, &completedAt, &ccJSON)
	if err == sql.ErrNoRows {
		return TaskItem{}, false, nil
	}
	if err != nil {
		return TaskItem{}, false, err
	}
	t.AutoPostponed = autoP == 1
	t.Files = decodeTaskFiles(filesJSON)
	t.Tags = decodeTaskTags(tagsJSON)
	t.Reminders = decodeTaskReminders(remindersJSON)
	t.CC = decodeTaskCC(ccJSON)
	t.Repeat = decodeTaskRepeat(repeatJSON)
	t.CreatedAt = createdAt
	t.CompletedAt = completedAt
	return t, true, nil
}

// makeContentPreview 生成列表摘要：正文不超过 n 个 rune 时返回空串（短正文原文
// 不下发，避免列表响应携带详情内容），超长时按 rune 截断（防中文乱码）并追加省略号。
func makeContentPreview(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return ""
	}
	return string(runes[:n]) + "…"
}

// taskPreviewLen 列表响应中正文预览的最大 rune 数
const taskPreviewLen = 24

// GetTasksJSONByOwner 获取指定用户的任务（供 /api/tasks GET 使用）。
// 响应结构：orgs.{orgId}.{userId} = {revision, tasks}——revision 是乐观锁基准。
func (d *DB) GetTasksJSONByOwner(ctx context.Context, orgID, userID int64) (map[string]interface{}, error) {
	orgsMap := make(map[string]map[string]interface{})

	rows, err := d.conn.QueryContext(ctx, `
		SELECT ?, u.id, u.revision,
		       t.id, t.title, t.content, t.status, t.priority, t.scheduled, t.due, t.scheduled_time, t.due_time, t.progress, t.assignee, t.postponed_count, t.auto_postponed, t.sort_order, t.files, t.tags, t.reminders, t.repeat_rule, t.parent_task_id, t.created_at, t.cc
		FROM users u
		LEFT JOIN tasks t ON t.org_id = ? AND t.user_id = u.id
		WHERE u.id = ?
		ORDER BY u.id, t.sort_order
	`, orgID, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type userData struct {
		tasks    []TaskItem
		revision int64
	}
	orgUsers := make(map[string]map[string]*userData)

	for rows.Next() {
		var oID, uID int64
		var revision int64
		var taskID, taskTitle, taskContent, taskStatus, taskPriority, taskScheduled, taskDue, taskScheduledTime, taskDueTime, taskAssignee, taskFiles, taskTags, taskReminders, taskRepeat, taskParent, taskCreatedAt, taskCC sql.NullString
		var taskProgress, taskPostponed, taskAutoPostponed, sortOrder sql.NullInt64
		if err := rows.Scan(&oID, &uID, &revision, &taskID, &taskTitle, &taskContent, &taskStatus, &taskPriority, &taskScheduled, &taskDue, &taskScheduledTime, &taskDueTime, &taskProgress, &taskAssignee, &taskPostponed, &taskAutoPostponed, &sortOrder, &taskFiles, &taskTags, &taskReminders, &taskRepeat, &taskParent, &taskCreatedAt, &taskCC); err != nil {
			return nil, err
		}
		orgKey := strconv.FormatInt(oID, 10)
		userKey := strconv.FormatInt(uID, 10)
		if orgUsers[orgKey] == nil {
			orgUsers[orgKey] = make(map[string]*userData)
		}
		if orgUsers[orgKey][userKey] == nil {
			orgUsers[orgKey][userKey] = &userData{revision: revision}
		}
		if taskID.Valid {
			// 列表瘦身：不传 content 全文（TaskItem.Content 已 omitempty，置空即省略），
			// 长正文只给截断预览，短正文不下发；编辑/详情场景走 GET /api/tasks/{id}
			orgUsers[orgKey][userKey].tasks = append(orgUsers[orgKey][userKey].tasks, TaskItem{
				ID:             FlexString(taskID.String),
				Title:          taskTitle.String,
				Content:        "",
				ContentPreview: makeContentPreview(taskContent.String, taskPreviewLen),
				Status:         taskStatus.String,
				Priority:       taskPriority.String,
				Scheduled:      taskScheduled.String,
				Due:            taskDue.String,
				ScheduledTime:  taskScheduledTime.String,
				DueTime:        taskDueTime.String,
				Progress:       int(taskProgress.Int64),
				Assignee:       FlexString(taskAssignee.String),
				PostponedCount: int(taskPostponed.Int64),
				AutoPostponed:  taskAutoPostponed.Int64 == 1,
				SortOrder:      int(sortOrder.Int64),
				Files:          decodeTaskFiles(taskFiles.String),
				Tags:           decodeTaskTags(taskTags.String),
				Reminders:      decodeTaskReminders(taskReminders.String),
				CC:             decodeTaskCC(taskCC.String),
				Repeat:         decodeTaskRepeat(taskRepeat.String),
				ParentTaskID:   taskParent.String,
				CreatedAt:      taskCreatedAt.String,
			})
		}
	}

	for orgKey, users := range orgUsers {
		usersMap := make(map[string]interface{})
		for userKey, ud := range users {
			tasks := ud.tasks
			if tasks == nil {
				tasks = []TaskItem{}
			}
			usersMap[userKey] = map[string]interface{}{
				"revision": ud.revision,
				"tasks":    tasks,
			}
		}
		orgsMap[orgKey] = usersMap
	}
	return map[string]interface{}{"orgs": orgsMap}, nil
}
