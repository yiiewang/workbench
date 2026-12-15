package server

// 编排运行明细外置：终态写 /runs/_pipeline/<runId>/steps.json；
// 非法 runId（`..` / 分隔符 / 超长）不落盘。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

func TestPipelineRunDetailExternalized(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	if err := srv.App().Build(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	def := pipeline.Definition{Name: "外置用例", Steps: []pipeline.Step{
		{ID: "gate", Uses: "condition/eval", With: map[string]any{"expr": "true"}},
	}}
	const runID = "run-detail-1"
	results, err := srv.runPipeline(ctx, orgID, uid, runID, def)
	if err != nil {
		t.Fatalf("runPipeline: %v", err)
	}
	if len(results) != 1 || results[0].Status != "ok" {
		t.Fatalf("results = %+v", results)
	}

	// 用户根下、目录可读（不隐藏）
	path := filepath.Join(srv.serDirAbs, "acme", "alice", "runs", "_pipeline", runID, "steps.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("steps.json missing: %v", err)
	}
	var payload struct {
		RunID  string                `json:"runId"`
		Status string                `json:"status"`
		Steps  []pipeline.StepResult `json:"steps"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("parse steps.json: %v", err)
	}
	if payload.RunID != runID || payload.Status != "done" || len(payload.Steps) != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.Steps[0].ID != "gate" || payload.Steps[0].Status != "ok" {
		t.Fatalf("steps = %+v", payload.Steps)
	}

	// 文件是副本：库里的归档仍在，步骤一致（外置不替代 pipeline_runs）
	archived, exists, err := d.GetPipelineRun(ctx, orgID, uid, runID)
	if err != nil || !exists {
		t.Fatalf("archived run: exists=%v err=%v", exists, err)
	}
	var archivedSteps []pipeline.StepResult
	if err := json.Unmarshal(archived.Steps, &archivedSteps); err != nil {
		t.Fatalf("parse archived steps: %v", err)
	}
	if archived.Status != "done" || len(archivedSteps) != 1 || archivedSteps[0].ID != "gate" {
		t.Fatalf("archived = %+v", archived)
	}
}

// 非法 runId 不落盘：拼路径前先挡穿越，连 runs/ 目录都不该被建出来
func TestPipelineRunDetailRejectsBadRunID(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	bad := []string{"../escape", "a/b", "", strings.Repeat("x", 65), "a b"}
	for _, runID := range bad {
		srv.writeRunDetail(orgID, uid, runID, "done", "", []pipeline.StepResult{{ID: "gate", Status: "ok"}})
	}
	if _, err := os.Stat(filepath.Join(srv.serDirAbs, "acme", "escape")); err == nil {
		t.Fatal("path traversal must not create files outside the user root")
	}
	if _, err := os.Stat(filepath.Join(srv.serDirAbs, "acme", "alice", "runs")); err == nil {
		t.Fatal("invalid run id must not create any run directory")
	}
}
