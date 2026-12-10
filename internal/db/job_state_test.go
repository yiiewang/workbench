package db

import (
	"context"
	"strings"
	"testing"
)

// 调度状态：初始化幂等、状态更新、轮次自增、meta 覆写、随 job 级联删除。
// 内容字段（goal/state/best）已随 000022 删除——内容归 memories。
func TestJobStateLifecycle(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()

	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := d.CreateAIJobWithSpec(ctx, orgID, userID, AIJobSpec{
		Name: "定时观察", TargetType: "pipeline", TargetJSON: `{"type":"pipeline","definition":{"steps":[]}}`,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 初始化幂等：第二次 Ensure 不改已有状态
	if err := d.EnsureJobState(ctx, jobID, JobStateActive); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureJobState(ctx, jobID, JobStateDone); err != nil {
		t.Fatal(err)
	}
	st, err := d.GetJobState(ctx, jobID)
	if err != nil || st == nil {
		t.Fatalf("state: %v %v", st, err)
	}
	if st.Status != JobStateActive || st.Iteration != 0 {
		t.Fatalf("unexpected initial state: %+v", st)
	}

	// 状态更新 + 轮次自增 + meta
	if ok, err := d.UpdateJobStateStatus(ctx, jobID, JobStatePaused); err != nil || !ok {
		t.Fatalf("update status: %v %v", ok, err)
	}
	if err := d.BumpJobStateIteration(ctx, jobID, "2026-12-07 18:00:00"); err != nil {
		t.Fatal(err)
	}
	if err := d.UpdateJobStateMeta(ctx, jobID, `{"cursor":"abc","quota":{"date":"2026-12-07","count":2}}`); err != nil {
		t.Fatal(err)
	}
	st, _ = d.GetJobState(ctx, jobID)
	if st.Iteration != 1 || st.LastRunAt != "2026-12-07 18:00:00" || st.Status != JobStatePaused {
		t.Fatalf("final state mismatch: %+v", st)
	}
	if !strings.Contains(st.Meta, `"count":2`) {
		t.Fatalf("meta not persisted: %q", st.Meta)
	}

	// 批量取
	if m, err := d.ListJobStates(ctx, []int64{jobID, 999999}); err != nil || len(m) != 1 {
		t.Fatalf("list states: %v %v", m, err)
	}

	// 缺失行语义
	if ok, _ := d.UpdateJobStateStatus(ctx, 999999, JobStateActive); ok {
		t.Fatal("update on missing row must report false")
	}
	if missing, _ := d.GetJobState(ctx, 999999); missing != nil {
		t.Fatal("missing state must be nil")
	}

	// 级联删除
	if err := d.DeleteAIJob(ctx, orgID, userID, jobID); err != nil {
		t.Fatal(err)
	}
	if gone, _ := d.GetJobState(ctx, jobID); gone != nil {
		t.Fatal("job_state must cascade with job deletion")
	}
}
