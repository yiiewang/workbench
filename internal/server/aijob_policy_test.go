package server

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// 没有 policy / 格式不对时行为不变
func TestJobPolicyFromContext(t *testing.T) {
	if p := jobPolicyFromContext(nil); p != nil {
		t.Fatal("nil context must yield nil policy")
	}
	if p := jobPolicyFromContext(json.RawMessage(`{"tasks":false}`)); p != nil {
		t.Fatalf("no policy key must yield nil, got %+v", p)
	}
	if p := jobPolicyFromContext(json.RawMessage(`{"policy":{"quota":{"perDay":3}}}`)); p == nil || p.Quota == nil || p.Quota.PerDay != 3 {
		t.Fatalf("perDay not parsed: %+v", p)
	}
	if p := jobPolicyFromContext(json.RawMessage(`not json`)); p != nil {
		t.Fatalf("broken json must yield nil, got %+v", p)
	}
}

// 静默时段：同日区间、跨天区间、非法格式
func TestInQuiet(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 7, h, m, 0, 0, time.Local) }

	same := &aiJobPolicy{Quiet: []string{"09:00", "18:00"}}
	if hit, _ := same.inQuiet(at(10, 0)); !hit {
		t.Fatal("10:00 should be quiet inside 09:00-18:00")
	}
	if hit, _ := same.inQuiet(at(18, 0)); hit {
		t.Fatal("end is exclusive")
	}
	if hit, _ := same.inQuiet(at(8, 59)); hit {
		t.Fatal("08:59 outside")
	}

	cross := &aiJobPolicy{Quiet: []string{"23:00", "08:00"}}
	if hit, _ := cross.inQuiet(at(23, 30)); !hit {
		t.Fatal("23:30 should be quiet")
	}
	if hit, _ := cross.inQuiet(at(2, 0)); !hit {
		t.Fatal("02:00 should be quiet")
	}
	if hit, _ := cross.inQuiet(at(8, 0)); hit {
		t.Fatal("08:00 is the end, not quiet")
	}
	if hit, _ := cross.inQuiet(at(12, 0)); hit {
		t.Fatal("12:00 not quiet")
	}

	bad := &aiJobPolicy{Quiet: []string{"25:00", "08:00"}}
	if hit, _ := bad.inQuiet(at(2, 0)); hit {
		t.Fatal("invalid window must not apply")
	}
	if hit, _ := (&aiJobPolicy{}).inQuiet(at(2, 0)); hit {
		t.Fatal("empty policy must not apply")
	}
}

// 门禁：手动触发永不跳过；达到每日上限后 cron 跳过
func TestJobPolicySkip(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, db.AIJobSpec{
		Name: "每日观察", TargetType: "pipeline",
		TargetJSON:  `{"type":"pipeline","definition":{"steps":[]}}`,
		ContextJSON: `{"policy":{"quota":{"perDay":2},"quiet":["00:00","23:59"]}}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := d.GetAIJobAny(ctx, jobID)
	if err != nil || job == nil {
		t.Fatalf("job: %v %v", job, err)
	}

	// 静默时段覆盖全天：cron 跳过；手动照跑
	if skip, why := srv.jobPolicySkip(ctx, *job, "cron"); !skip {
		t.Fatalf("quiet window should skip, why=%q", why)
	}
	if skip, _ := srv.jobPolicySkip(ctx, *job, "manual"); skip {
		t.Fatal("manual run must bypass policy")
	}

	// 换成不覆盖当前的静默时段，验证配额分支
	job.Context = json.RawMessage(`{"policy":{"quota":{"perDay":2}}}`)
	if skip, _ := srv.jobPolicySkip(ctx, *job, "cron"); skip {
		t.Fatal("quota not reached yet")
	}
	for i := 0; i < 2; i++ {
		if _, err := d.InsertAIJobRun(ctx, jobID, db.AIJobRun{Status: "ok"}); err != nil {
			t.Fatalf("insert run %d: %v", i, err)
		}
	}
	skip, why := srv.jobPolicySkip(ctx, *job, "cron")
	if !skip {
		t.Fatal("quota reached should skip")
	}
	if why == "" {
		t.Fatal("skip reason required for log")
	}

	// 无 policy：不跳过
	job.Context = nil
	if skip, _ := srv.jobPolicySkip(ctx, *job, "cron"); skip {
		t.Fatal("no policy must not skip")
	}

	// 任务自己标 done / paused：cron 与事件都不推进，手动仍可跑
	if err := d.EnsureJobState(ctx, jobID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UpdateJobStateStatus(ctx, jobID, db.JobStateDone); err != nil {
		t.Fatal(err)
	}
	if skip, why := srv.jobPolicySkip(ctx, *job, "cron"); !skip || why == "" {
		t.Fatalf("done must skip: %v %q", skip, why)
	}
	if skip, _ := srv.jobPolicySkip(ctx, *job, "event"); !skip {
		t.Fatal("done must also skip event triggers")
	}
	if skip, _ := srv.jobPolicySkip(ctx, *job, "manual"); skip {
		t.Fatal("manual must still run a done job")
	}
	if _, err := d.UpdateJobStateStatus(ctx, jobID, db.JobStatePaused); err != nil {
		t.Fatal(err)
	}
	if skip, _ := srv.jobPolicySkip(ctx, *job, "cron"); !skip {
		t.Fatal("paused must skip")
	}
}

// 空跑判定：只认首行的短标记，正文里偶然出现 skip 不吞
func TestIsNoOpOutput(t *testing.T) {
	yes := []string{"SKIP", "skip", " SKIP。", "**SKIP**", "无需打扰", "noop", "SKIP\n因为今天没有新动静"}
	for _, s := range yes {
		if !isNoOpOutput(s) {
			t.Fatalf("%q should be no-op", s)
		}
	}
	no := []string{"", "SKIP 了但后面还有很多话要展开说清楚，这条其实是有内容的", "定重码又跑了一轮", "见 SKIP 说明"}
	for _, s := range no {
		if isNoOpOutput(s) {
			t.Fatalf("%q should NOT be no-op", s)
		}
	}
}
