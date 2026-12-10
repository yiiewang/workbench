package server

import (
	"testing"

	"github.com/yiiewang/workbench/internal/pipeline"
)

// 观察型模板（文件记忆版）必须能通过保存校验：
// read_file / write_file / query_activity 都在工具表里，写工具在 allowWrite 里。
func TestObserveTemplateDefinition(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	def := pipeline.Definition{
		Name:       "每日观察",
		AllowWrite: []string{"write_file"},
		Steps: []pipeline.Step{{
			ID:   "observe",
			Uses: "llm",
			With: map[string]any{
				"maxRounds": 6,
				"tools":     []any{"read_file", "query_activity", "write_file"},
				"prompt":    "x",
			},
		}},
	}
	if err := srv.validateAIJobDefinition(def); err != nil {
		t.Fatalf("observe template must pass validation: %v", err)
	}

	// 反例：白名单里的工具必须真实存在，否则保存时就该报 unknown tool
	def.Steps[0].With["tools"] = []any{"no_such_tool"}
	if err := srv.validateAIJobDefinition(def); err == nil {
		t.Fatal("unknown tool must be rejected at save time")
	}
}
