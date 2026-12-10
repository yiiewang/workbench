package server

import (
	"testing"

	"github.com/yiiewang/workbench/internal/pipeline"
)

// 回归：query_activity 必须真在工具表里，否则保存用它的任务会报 unknown tool
func TestQueryActivityRegistered(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	if srv.aiToolByName("query_activity") == nil {
		t.Fatal("query_activity must be registered in the tool table")
	}
	// 观察型模板的 Definition 必须能通过保存校验
	def := pipeline.Definition{
		Name: "每日观察",
		Steps: []pipeline.Step{{
			ID: "observe", Uses: "llm",
			With: map[string]any{
				"maxRounds": 4,
				"tools":     []any{"query_activity"},
				"prompt":    "x",
			},
		}},
	}
	if err := srv.validateAIJobDefinition(def); err != nil {
		t.Fatalf("observe template must pass validation: %v", err)
	}
}
