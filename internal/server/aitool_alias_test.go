package server

import (
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/pipeline"
)

// 能力别名展开：files 四个、web_search 命中 MCP、sandbox 跟随沙箱开关
func TestExpandToolAliases(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	// 造一个 MCP 检索工具和一个无关 MCP 工具
	srv.mcpTools = append(srv.mcpTools,
		aiTool{Name: "mcp_exa-websearch_web_search_exa", Desc: "x"},
		aiTool{Name: "mcp_other_fetch_page", Desc: "y"},
	)

	got := srv.expandToolAliases([]string{"files", "web_search", "sandbox", "recall"})
	joined := strings.Join(got, ",")
	for _, want := range []string{"read_file", "write_file", "search_files", "list_dir",
		"mcp_exa-websearch_web_search_exa", "recall"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("alias expansion missing %q: %s", want, joined)
		}
	}
	// 非检索类 MCP 工具不该被 web_search 带进来
	if strings.Contains(joined, "mcp_other_fetch_page") {
		t.Fatalf("web_search must only match search tools: %s", joined)
	}
	// 沙箱未启用 → sandbox 展开为空
	if strings.Contains(joined, "run_code") {
		t.Fatalf("sandbox not ready must not add run_code: %s", joined)
	}

	// 打开沙箱后应出现 run_code
	srv.codeSandbox.ready = true
	got = srv.expandToolAliases([]string{"sandbox"})
	if len(got) != 1 || got[0] != "run_code" {
		t.Fatalf("sandbox alias = %v", got)
	}

	// 去重 + 未知名字保留（交给校验报 unknown tool）
	srv.codeSandbox.ready = false
	got = srv.expandToolAliases([]string{"recall", "recall", "no_such_tool"})
	if len(got) != 2 || got[1] != "no_such_tool" {
		t.Fatalf("dedupe/unknown = %v", got)
	}
}

// 模板用别名也能通过保存校验：allowWrite 里的 files 要覆盖 write_file
func TestDefinitionWithToolAliases(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	srv.mcpTools = append(srv.mcpTools, aiTool{Name: "mcp_exa-websearch_web_search_exa", Desc: "x"})
	srv.codeSandbox.ready = true

	def := pipeline.Definition{
		Name:       "每日观察",
		AllowWrite: []string{"files", "web_search", "sandbox"},
		Steps: []pipeline.Step{{
			ID: "observe", Uses: "llm",
			With: map[string]any{
				"maxRounds": 8,
				"tools":     []any{"recall", "query_activity", "remember", "files", "web_search", "sandbox"},
				"prompt":    "x",
			},
		}},
	}
	if err := srv.validateAIJobDefinition(def); err != nil {
		t.Fatalf("aliases must pass validation: %v", err)
	}

	// allowWrite 里的别名要能覆盖到具体写工具；没写就不能写
	if err := srv.checkToolAllowWrite("write_file", def); err != nil {
		t.Fatalf("files alias must authorize write_file: %v", err)
	}
	noAllow := pipeline.Definition{Name: "x"}
	if err := srv.checkToolAllowWrite("write_file", noAllow); err == nil {
		t.Fatal("write_file without allowWrite must be rejected")
	}
}

// 写副作用判定要认出别名里的写工具：jobs 不该在可能写文件时自动重试
func TestDefHasWriteWithAliases(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	srv.codeSandbox.ready = true

	writeDef := pipeline.Definition{AllowWrite: []string{"files"}}
	if !srv.defHasWrite(writeDef) {
		t.Fatal("files alias contains write_file, must count as write")
	}
	readOnly := pipeline.Definition{
		Steps: []pipeline.Step{{ID: "s", Uses: "llm", With: map[string]any{"tools": []any{"recall"}}}},
	}
	if srv.defHasWrite(readOnly) {
		t.Fatal("read-only tools must not count as write")
	}
}

// 运行时放行：allowWrite 里写别名也要能授权具体写工具
func TestAllowWriteAllows(t *testing.T) {
	srv, _ := newAIJobSaveTestServer(t)
	srv.codeSandbox.ready = true

	if !srv.allowWriteAllows([]string{"files"}, "write_file") {
		t.Fatal("files alias must allow write_file")
	}
	if !srv.allowWriteAllows([]string{"sandbox"}, "run_code") {
		t.Fatal("sandbox alias must allow run_code")
	}
	if srv.allowWriteAllows([]string{"files"}, "run_code") {
		t.Fatal("files alias must not allow run_code")
	}
	if srv.allowWriteAllows(nil, "write_file") {
		t.Fatal("empty allowWrite must deny")
	}
}
