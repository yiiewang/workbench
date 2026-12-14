package db

import (
	"strconv"
	"strings"
	"testing"
)

// 站内信写入与按用户裁剪：只保留最近 inboxKeepPerUser 条，且不影响其他用户。
func TestInboxInsertAndTrim(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	if _, err := d.conn.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	ctx := ctx()

	// 另一个用户先写一条，裁剪不应波及
	if _, err := d.InsertInboxMessage(ctx, InboxMessage{UserID: 8, Subject: "other"}); err != nil {
		t.Fatalf("insert other: %v", err)
	}
	var lastID int64
	for i := 0; i < inboxKeepPerUser+3; i++ {
		id, err := d.InsertInboxMessage(ctx, InboxMessage{UserID: 7, Subject: "s", Body: "b"})
		if err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
		lastID = id
	}

	var n int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = 7`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != inboxKeepPerUser {
		t.Fatalf("kept %d rows, want %d", n, inboxKeepPerUser)
	}
	var minID int64
	if err := d.conn.QueryRow(`SELECT MIN(id) FROM inbox_messages WHERE user_id = 7`).Scan(&minID); err != nil {
		t.Fatal(err)
	}
	if want := lastID - int64(inboxKeepPerUser) + 1; minID != want {
		t.Fatalf("min kept id = %d, want %d（应保留最近 %d 条）", minID, want, inboxKeepPerUser)
	}
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = 8`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("other user rows = %d, want 1（裁剪不能跨用户）", n)
	}
}

// 保留策略（docs/10 §5.3 方案 C）：未归档只留最近 200 条，归档件不被新消息挤掉。
func TestInboxTrimKeepsArchived(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	orgID, err := d.EnsureOrg(ctx, "org-inbox-trim")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "trim@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	kept, err := d.InsertInboxMessage(ctx, InboxMessage{OrgID: orgID, UserID: uid, Subject: "要留着的归档件"})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ArchiveInboxMessage(ctx, uid, kept); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < inboxKeepPerUser+5; i++ {
		if _, err := d.InsertInboxMessage(ctx, InboxMessage{OrgID: orgID, UserID: uid, Subject: "s"}); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}

	if _, ok, _ := d.GetInboxMessage(ctx, uid, kept); !ok {
		t.Fatal("archived message was trimmed by unarchived churn")
	}
	var live, arch int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = ? AND archived_at = ''`, uid).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != inboxKeepPerUser {
		t.Fatalf("unarchived kept %d, want %d", live, inboxKeepPerUser)
	}
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM inbox_messages WHERE user_id = ? AND archived_at <> ''`, uid).Scan(&arch); err != nil {
		t.Fatal(err)
	}
	if arch != 1 {
		t.Fatalf("archived kept %d, want 1", arch)
	}
}

// 归档与筛选（迁移 000028）：归档件默认不出现在列表，仍可按「已归档」取出；
// 归档同时补已读，未读数与三档计数随之变化。
func TestInboxArchiveAndFilter(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	orgID, err := d.EnsureOrg(ctx, "org-inbox-archive")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "inbox@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	id1, err := d.InsertInboxMessage(ctx, InboxMessage{OrgID: orgID, UserID: uid, Subject: "a"})
	if err != nil {
		t.Fatal(err)
	}
	id2, err := d.InsertInboxMessage(ctx, InboxMessage{OrgID: orgID, UserID: uid, Subject: "b"})
	if err != nil {
		t.Fatal(err)
	}

	// 初始：两条都在默认列表，未读 2
	all, err := d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterAll)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("all = %d, want 2", len(all))
	}
	if st, _ := d.CountInboxStats(ctx, uid); st.Unread != 2 || st.Archived != 0 || st.Total != 2 {
		t.Fatalf("stats before archive = %+v", st)
	}

	// 归档一条：默认列表消失、归档列表可见、未读降为 1、已读被补上
	if err := d.ArchiveInboxMessage(ctx, uid, id1); err != nil {
		t.Fatal(err)
	}
	if err := d.ArchiveInboxMessage(ctx, uid, id1); err != nil {
		t.Fatalf("archive should be idempotent: %v", err)
	}
	all, _ = d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterAll)
	if len(all) != 1 || all[0].ID != id2 {
		t.Fatalf("all after archive = %+v", all)
	}
	arch, _ := d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterArchived)
	if len(arch) != 1 || arch[0].ID != id1 || arch[0].ArchivedAt == "" || arch[0].ReadAt == "" {
		t.Fatalf("archived = %+v", arch)
	}
	unreadList, _ := d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterUnread)
	if len(unreadList) != 1 || unreadList[0].ID != id2 {
		t.Fatalf("unread = %+v", unreadList)
	}
	if st, _ := d.CountInboxStats(ctx, uid); st.Unread != 1 || st.Archived != 1 || st.Total != 2 {
		t.Fatalf("stats after archive = %+v", st)
	}

	// 取消归档 → 回到默认列表（已读保持），未读不回升
	if err := d.UnarchiveInboxMessage(ctx, uid, id1); err != nil {
		t.Fatal(err)
	}
	all, _ = d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterAll)
	if len(all) != 2 {
		t.Fatalf("all after unarchive = %d, want 2", len(all))
	}
	if st, _ := d.CountInboxStats(ctx, uid); st.Unread != 1 || st.Archived != 0 {
		t.Fatalf("stats after unarchive = %+v", st)
	}

	// 失败档按 status 走，不靠标题前缀：标题叫「周报」也要能筛出来
	failID, err := d.InsertInboxMessage(ctx, InboxMessage{
		OrgID: orgID, UserID: uid, Subject: "周报", Status: "failed", Summary: "model timeout",
	})
	if err != nil {
		t.Fatal(err)
	}
	failed, _ := d.ListInboxMessages(ctx, uid, 20, 0, InboxFilterFailed)
	if len(failed) != 1 || failed[0].ID != failID || failed[0].Summary != "model timeout" {
		t.Fatalf("failed filter = %+v", failed)
	}
	if st, _ := d.CountInboxStats(ctx, uid); st.Failed != 1 {
		t.Fatalf("failed count = %d, want 1", st.Failed)
	}
	// 结果字段能原样读回
	one, ok, err := d.GetInboxMessage(ctx, uid, failID)
	if err != nil || !ok || one.Status != "failed" || one.Summary != "model timeout" {
		t.Fatalf("GetInboxMessage = %+v ok=%v err=%v", one, ok, err)
	}
	if _, ok, _ := d.GetInboxMessage(ctx, uid+1, failID); ok {
		t.Fatal("GetInboxMessage should be user-scoped")
	}
}

// 站内信「重跑」需要从 source_id（job_runs.id）反查 job：
// 存在则返回 job_id，越界 / 不存在返回 ok=false 而不是报错。
func TestGetAIJobRunJobID(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	orgID, err := d.EnsureOrg(ctx, "org-rerun")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "rerun@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJob(ctx, orgID, uid, "每日观察", "0 9 * * *", "p", true)
	if err != nil {
		t.Fatal(err)
	}
	runID, err := d.InsertAIJobRun(ctx, jobID, AIJobRun{Status: "running"})
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := d.GetAIJobRunJobID(ctx, runID)
	if err != nil || !ok || got != jobID {
		t.Fatalf("GetAIJobRunJobID = %d ok=%v err=%v, want %d", got, ok, err, jobID)
	}
	if _, ok, err := d.GetAIJobRunJobID(ctx, 999999); err != nil || ok {
		t.Fatalf("missing run should be ok=false, got ok=%v err=%v", ok, err)
	}
}

// 目标名快照（迁移 000013）：写审计时按 target_type 取产物当时的名字，
// 取不到（目标已删 / 类型没有名字）返回空串，展示层据此退回 id。
func TestAuditTargetLabelSnapshot(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	orgID, err := d.EnsureOrg(ctx, "org-audit-label")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJob(ctx, orgID, uid, "每周五个人周报", "0 9 * * 5", "p", true)
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	if _, err := d.AddTask(ctx, orgID, uid, TaskItem{ID: "t1", Title: "sdk 官方文档问题", Status: "todo"}); err != nil {
		t.Fatalf("add task: %v", err)
	}
	longTitle := strings.Repeat("总结", 60)
	sid, err := d.CreateAISession(ctx, orgID, uid, longTitle, "[]")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	cases := []struct{ typ, id, want string }{
		{"job", strconv.FormatInt(jobID, 10), "每周五个人周报"},
		{"task", "t1", "sdk 官方文档问题"},
		{"job", "999999", ""},     // 目标已删/不存在
		{"tool", "read_file", ""}, // 工具名本身就是 id，没有可读名
		{"ai", strconv.Itoa(999999), ""},
	}
	for _, c := range cases {
		if got := d.AuditTargetLabel(ctx, c.typ, c.id); got != c.want {
			t.Fatalf("AuditTargetLabel(%q,%q) = %q, want %q", c.typ, c.id, got, c.want)
		}
	}
	// 整句会话标题按 80 字截断（加省略号），不把整段提示词塞进表格
	label := d.AuditTargetLabel(ctx, "ai", strconv.FormatInt(sid, 10))
	if !strings.HasSuffix(label, "…") || len([]rune(label)) != auditTargetLabelMax+1 {
		t.Fatalf("session label not truncated: %q", label)
	}

	// 快照落库后列表查询带得出来
	jobLabel := d.AuditTargetLabel(ctx, "job", strconv.FormatInt(jobID, 10))
	if err := d.InsertAuditLog(ctx, AuditLog{
		OrgID: orgID, UserID: uid, Action: "job.run.start", TargetType: "job",
		TargetID: strconv.FormatInt(jobID, 10), TargetLabel: jobLabel, Trigger: "manual", Status: "running",
	}); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	logs, err := d.ListAuditLogs(ctx, orgID, uid, false, "", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].TargetLabel != "每周五个人周报" {
		t.Fatalf("target_label not round-tripped: %+v", logs)
	}
}

// 审计追加：字段落库、超长 detail 截断。
func TestInsertAuditLog(t *testing.T) {
	d := newTestDB(t)
	d.conn.SetMaxOpenConns(1)
	ctx := ctx()

	if err := d.InsertAuditLog(ctx, AuditLog{
		OrgID: 1, UserID: 2, Action: "job.run.finish", TargetType: "job", TargetID: "9",
		Trigger: "cron", Status: "ok", DurationMs: 1234, Channels: "inbox",
		Detail: strings.Repeat("x", auditDetailMax+100),
	}); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	var action, trigger, channels, detail string
	if err := d.conn.QueryRow(
		`SELECT action, trigger, channels, detail FROM audit_logs WHERE target_id = '9'`).
		Scan(&action, &trigger, &channels, &detail); err != nil {
		t.Fatal(err)
	}
	if action != "job.run.finish" || trigger != "cron" || channels != "inbox" {
		t.Fatalf("audit fields mismatch: %q %q %q", action, trigger, channels)
	}
	if len(detail) > auditDetailMax+len("…（截断）") || !strings.HasSuffix(detail, "…（截断）") {
		t.Fatalf("detail not truncated correctly: len=%d", len(detail))
	}
}
