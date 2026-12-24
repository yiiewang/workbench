// Package db SQLite 数据访问层
package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/yiiewang/workbench/internal/sqlitevec"
)

// FlexString 兼容 JSON 中 string 和 number 两种类型的字符串字段
type FlexString string

// UnmarshalJSON 兼容 string 和 number，统一转为 string
func (f *FlexString) UnmarshalJSON(data []byte) error {
	// 尝试作为 string 解析
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	// 尝试作为 number 解析
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexString(n.String())
		return nil
	}
	return fmt.Errorf("FlexString: cannot unmarshal %s into string", string(data))
}

// Scan 实现 sql.Scanner 接口，支持从数据库读取
func (f *FlexString) Scan(src interface{}) error {
	switch v := src.(type) {
	case string:
		*f = FlexString(v)
	case []byte:
		*f = FlexString(string(v))
	case nil:
		*f = ""
	default:
		return fmt.Errorf("FlexString: cannot scan %T into string", src)
	}
	return nil
}

// String 返回底层 string 值
func (f FlexString) String() string {
	return string(f)
}

// DB 封装 SQLite 操作
type DB struct {
	conn     *sql.DB
	path     string
	lockFile *os.File // E2E guard 路径持有的边车锁（e2e-open.lock）；legacy 为 nil
}

// TaskItem 任务条目
type TaskItem struct {
	ID        FlexString `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content,omitempty"`
	Status    string     `json:"status"`
	Priority  string     `json:"priority"`
	Scheduled string     `json:"scheduled"`
	Due       string     `json:"due"`
	// ScheduledTime/DueTime 精确时刻（HH:mm，空 = 无精确时间，仅按日期粒度提醒）：
	// scheduled_time 到点发"开始提醒"，due_time 到点且未完成发"到期提醒"
	ScheduledTime  string     `json:"scheduledTime,omitempty"`
	DueTime        string     `json:"dueTime,omitempty"`
	Progress       int        `json:"progress"`
	Assignee       FlexString `json:"assignee"`
	PostponedCount int        `json:"postponedCount"`
	AutoPostponed  bool       `json:"autoPostponed"`
	SortOrder      int        `json:"sort_order,omitempty"`
	// ContentPreview 列表响应中的正文预览（截断）：
	// 列表/详情分离——列表不传 content 全文（响应瘦身），编辑/详情场景
	// 经 GET /api/tasks/{id} 拉取完整任务。详情与编辑保存场景不填此字段。
	ContentPreview string `json:"contentPreview,omitempty"`
	// Files 关联的文件路径（相对用户根目录），todo ↔ file 联动用。
	// omitempty + 读出归一为 nil：保证无关联任务的 md5 与旧版一致（recomputeVersion 兼容）
	Files []string `json:"files,omitempty"`
	// Tags 任务标签（对应 iOS 日历的「日历分类」，如 pipeline / 移动端）。
	// 同 Files：omitempty + 读出归一为 nil。
	Tags []string `json:"tags,omitempty"`
	// Reminders 多重提醒：相对计划开始时刻提前的分钟数（0 = 准时），如 [0,15,1440]。
	// 与 scheduled_time/due_time 的到点提醒并存，属额外提醒。
	Reminders []int `json:"reminders,omitempty"`
	// CC 邮件抄送：同组织用户 id 数组（任务到期/提醒邮件带 Cc）。
	// 与 job notify_json.cc 同一套语义；omitempty + 读出归一为 nil。
	CC []int64 `json:"cc,omitempty"`
	// Repeat 重复规则：非空即「重复任务」。日历仍按规则展开未来虚拟实例（预览），
	// 完成/跳过当前实例时由服务端生成下一条真实任务（ParentTaskID 指向系列首条）。
	Repeat *RepeatRule `json:"repeat,omitempty"`
	// ParentTaskID 自动生成实例的系列首条（模板）任务 id；空 = 一次性任务 / 系列首条。
	ParentTaskID string `json:"parentTaskId,omitempty"`
	// CreatedAt 创建时间（YYYY-MM-DD HH:MM:SS，库默认值）；只读，前端展示用
	CreatedAt string `json:"createdAt,omitempty"`
	// CompletedAt 完成时间：status 迁到 done 时写入，迁出时清空。
	// 日历用它收窄渲染区间（已完成只画到完成当天），不要拿 updated_at 顶替——
	// 改标题/调优先级/拖排序都会刷新 updated_at。
	CompletedAt string `json:"completedAt,omitempty"`
}

// RepeatRule 重复规则（RFC 5545 RRULE 子集）。Freq 取值：daily | weekdays | weekly | monthly | yearly；
// Interval 为间隔倍数（默认 1）；Until 为结束日期（含当天，即 endDate），空 = 不设上限；
// Count 为总次数（含首条），0 = 不设上限；ByDay 用于 monthly（如「每月第一个周五」）。
type RepeatRule struct {
	Freq     string        `json:"freq"`
	Interval int           `json:"interval,omitempty"`
	Until    string        `json:"until,omitempty"`
	Count    int           `json:"count,omitempty"`
	ByDay    []RepeatByDay `json:"byDay,omitempty"`
	// LeadDays 提前天数（0 = 准时）。锚点 = scheduled + LeadDays：
	// 如「每月第一个周五提前 7 天」= byDay 第一个周五 + LeadDays 7，实例 scheduled 落在锚点前 7 天。
	// 仅影响创建/编辑时的推算，实例生成仍按 scheduled 整体平移（提前量恒定）。
	// 多档提前量只存最小档，其余档换算成 TaskItem.Reminders 的分钟偏移。
	LeadDays int `json:"leadDays,omitempty"`
}

// RepeatByDay 按星期定位（RFC 5545 BYDAY）：Weekday 1=周一 … 7=周日；
// Ordinal 1=当月第一个正向序数、-1=最后一个，0 视为 1（每月第一个该星期）。
type RepeatByDay struct {
	Weekday int `json:"weekday"`
	Ordinal int `json:"ordinal,omitempty"`
}

// sqliteBusyTimeoutMs SQLite busy 超时（毫秒）
const sqliteBusyTimeoutMs = 5000

// Open 打开 SQLite 数据库并执行迁移
func Open(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db directory %s: %w", dir, err)
	}

	// 进程级注册 sqlite-vec 扩展（vec0 虚拟表）：此后所有新连接自动加载。
	// cgo 驱动（mattn/go-sqlite3）的代价是交叉编译需 xgo，换来向量 KNN 原生能力。
	sqlitevec.Auto()

	conn, err := sql.Open("sqlite3", fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=%d&_foreign_keys=on", dbPath, sqliteBusyTimeoutMs))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	conn.SetMaxOpenConns(1)

	d := &DB{conn: conn, path: dbPath}
	if err := d.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := d.markInterruptedRuns(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("recover running states: %w", err)
	}
	return d, nil
}

// MarkInterruptedRuns 导出包装：guard CLOSED 启动路径只在校验通过后调用。
func (d *DB) MarkInterruptedRuns() error {
	return d.markInterruptedRuns()
}

// markInterruptedRuns 服务启动时回收上一次进程遗留的 running 状态：
// 进程被强杀时 job_runs / pipeline_runs 会永远停在 running，
// schedule_triggers 的租约也要等 15min 才过期；启动即标记为 interrupted
// 并释放租约。面向单实例部署：多实例同时启动时可能误标另一实例正在跑的任务。
func (d *DB) markInterruptedRuns() error {
	now := time.Now().Format("2006-01-02 15:04:05")
	if _, err := d.conn.Exec(
		`UPDATE job_runs
		 SET status = 'error: interrupted', err_msg = 'service restarted', finished_at = ?
		 WHERE status = 'running'`, now); err != nil {
		return err
	}
	// 编排运行中进度只存内存（见 server/pipeline_live.go），进程没了就再也
	// 不会推进；标成 failed，前端不会对着一条永远 running 的 run 轮询/订阅
	if _, err := d.conn.Exec(
		`UPDATE pipeline_runs
		 SET status = 'failed', err_msg = 'service restarted', updated_at = ?
		 WHERE status = 'running'`, now); err != nil {
		return err
	}
	// AI 对话的 run 同样只在进程内推进（后台 goroutine）：进程没了就不会再更新，
	// 会话列表会一直显示「待确认」、前端也会对着死 run 轮询。标失败并写明原因，
	// 恢复轮询时消息末尾会显示这行原因。
	if _, err := d.conn.Exec(
		`UPDATE ai_runs
		 SET status = 'failed', err_msg = '服务重启，运行已中断', updated_at = ?
		 WHERE status = 'running'`, now); err != nil {
		return err
	}
	_, err := d.conn.Exec(
		`UPDATE schedule_triggers
		 SET last_status = 'error: interrupted', lease_until = ''
		 WHERE last_status = 'running'`)
	return err
}

// Close 关闭数据库连接（E2E guard 路径同时释放边车锁）
func (d *DB) Close() error {
	err := d.conn.Close()
	if d.lockFile != nil {
		_ = syscall.Flock(int(d.lockFile.Fd()), syscall.LOCK_UN)
		if lerr := d.lockFile.Close(); err == nil {
			err = lerr
		}
		d.lockFile = nil
	}
	return err
}
