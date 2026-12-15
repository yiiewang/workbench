package server

// 保存期提示：同构 send_email 步骤与无法展开的占位符；工具参数白名单校验。

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

func TestValidateToolArgs(t *testing.T) {
	tool := &aiTool{
		Name: "send_email",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"subject": map[string]any{"type": "string"},
				"body":    map[string]any{"type": "string"},
				"to":      map[string]any{"type": "string"},
				"cc":      map[string]any{"type": "array"},
			},
		},
	}
	ok := map[string]any{"subject": "s", "body": "b", "cc": []any{"a@x"}}
	if err := validateToolArgs(tool, ok); err != nil {
		t.Fatalf("declared args rejected: %v", err)
	}
	// 幻觉字段：明确报错并列出允许项（此前被静默忽略）
	err := validateToolArgs(tool, map[string]any{"subject": "s", "body": "b", "bcc": "x@y"})
	if err == nil || !strings.Contains(err.Error(), "bcc") || !strings.Contains(err.Error(), "cc") {
		t.Fatalf("unknown arg error = %v", err)
	}
	// 无 properties（无参工具 / 远端 MCP 未给 schema）不限制
	if err := validateToolArgs(&aiTool{Name: "x"}, map[string]any{"anything": 1}); err != nil {
		t.Fatalf("schemaless tool should not restrict args: %v", err)
	}
	if err := validateToolArgs(tool, nil); err != nil {
		t.Fatalf("empty args should pass: %v", err)
	}
}

// 同一封邮件拆成多个 send_email 步骤：提示合并为 cc
func TestDefinitionWarningsDuplicateSend(t *testing.T) {
	def := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "run", Uses: "llm", With: map[string]any{"prompt": "写总结"}},
		{ID: "send", Uses: "tool/send_email", With: map[string]any{"subject": "A股收盘总结", "body": "{{ steps.run.output }}"}},
		{ID: "cc_1", Uses: "tool/send_email", With: map[string]any{"subject": "A股收盘总结", "body": "{{ steps.run.output }}", "to": "a@x.test"}},
		{ID: "cc_2", Uses: "tool/send_email", With: map[string]any{"subject": "A股收盘总结", "body": "{{ steps.run.output }}", "to": "b@x.test"}},
	}}
	warnings := definitionWarnings(def)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "send/cc_1/cc_2") {
		t.Fatalf("warnings = %v", warnings)
	}
	if !strings.Contains(warnings[0], "cc 一次投递") {
		t.Fatalf("warning should suggest cc: %v", warnings[0])
	}

	// to 相同（重复发送同一封）不算群发拆法，不提示
	sameTo := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "a", Uses: "tool/send_email", With: map[string]any{"subject": "s", "body": "b", "to": "a@x.test"}},
		{ID: "b", Uses: "tool/send_email", With: map[string]any{"subject": "s", "body": "b", "to": "a@x.test"}},
	}}
	if got := duplicateSendEmailWarnings(sameTo); len(got) != 0 {
		t.Fatalf("same recipient should not warn: %v", got)
	}
	// 内容不同：各自独立发送，不提示
	diffBody := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "a", Uses: "tool/send_email", With: map[string]any{"subject": "s1", "body": "b1"}},
		{ID: "b", Uses: "tool/send_email", With: map[string]any{"subject": "s2", "body": "b2", "to": "b@x.test"}},
	}}
	if got := duplicateSendEmailWarnings(diffBody); len(got) != 0 {
		t.Fatalf("different content should not warn: %v", got)
	}
}

// prompt 里的占位符：只有 params./run./steps. 会被展开
func TestDefinitionWarningsPlaceholders(t *testing.T) {
	def := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "run", Uses: "llm", With: map[string]any{"prompt": "日期 {{日期}}，上证 {{ 上证点位 }}，参数 {{params.k}}，{{run.date}}，{{steps.a.output}}"}},
	}}
	warnings := promptPlaceholderWarnings(def)
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v", warnings)
	}
	for _, want := range []string{"2 个", "{{日期}}", "{{上证点位}}"} {
		if !strings.Contains(warnings[0], want) {
			t.Fatalf("warning missing %q: %s", want, warnings[0])
		}
	}
	for _, bad := range []string{"params.k", "run.date", "steps.a.output"} {
		if strings.Contains(warnings[0], bad) {
			t.Fatalf("expandable placeholder %q flagged: %s", bad, warnings[0])
		}
	}

	clean := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "run", Uses: "llm", With: map[string]any{"prompt": "只用 {{params.k}} 与 {{run.date}}"}},
	}}
	if got := promptPlaceholderWarnings(clean); len(got) != 0 {
		t.Fatalf("expandable-only prompt should not warn: %v", got)
	}
	// 非 llm 步不检查
	toolStep := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "t", Uses: "tool/send_email", With: map[string]any{"body": "{{日期}}"}},
	}}
	if got := promptPlaceholderWarnings(toolStep); len(got) != 0 {
		t.Fatalf("tool step should not be checked: %v", got)
	}
}

// 集成：saveAIJob 把提示随保存结果返回（不阻断）
func TestSaveAIJobReturnsWarnings(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "org")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{
		"type": "pipeline",
		"definition": map[string]any{
			"steps": []any{
				map[string]any{"id": "run", "uses": "llm", "with": map[string]any{"prompt": "写 {{日期}} 的总结"}},
				map[string]any{"id": "a", "uses": "tool/send_email", "with": map[string]any{
					"subject": "总结", "body": "{{ steps.run.output }}", "to": "a@x.test"}},
				map[string]any{"id": "b", "uses": "tool/send_email", "with": map[string]any{
					"subject": "总结", "body": "{{ steps.run.output }}", "to": "b@x.test"}},
			},
		},
	}
	raw, _ := json.Marshal(target)
	body := &aiJobBody{Name: "日报", CronExpr: "0 9 * * *", Target: raw}
	id, warnings, err := srv.saveAIJob(ctx, orgID, uid, body, 0, nil)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d", id)
	}
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want 2（群发拆法 + 占位符）", warnings)
	}
	// 任务照常落库（warning 不阻断）
	if job, err := d.GetAIJob(ctx, orgID, uid, id); err != nil || job == nil {
		t.Fatalf("job not saved: %v", err)
	}
}

// if 引用未来 / 不存在 / 自身步骤：AI 工具保存路径不跑预检，只能靠这条提示兜底
func TestDefinitionWarningsIfRef(t *testing.T) {
	def := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "a", Uses: "llm", If: "{{ steps.b.pass }}"},
		{ID: "b", Uses: "llm"},
		{ID: "self", Uses: "llm", If: "{{ steps.self.pass }}"},
		{ID: "ghost", Uses: "llm", If: "{{ steps.nope.pass }}"},
	}}
	w := definitionWarnings(def)
	if len(w) != 3 {
		t.Fatalf("warnings = %v, want 3", w)
	}
	joined := strings.Join(w, "\n")
	for _, want := range []string{"未来步骤 b", "引用了自己", "不存在的步骤 nope"} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings 缺 %q: %v", want, w)
		}
	}

	// 合法引用不提示
	ok := pipeline.Definition{Steps: []pipeline.Step{
		{ID: "gate", Uses: "condition/eval", With: map[string]any{"expr": "true"}},
		{ID: "send", Uses: "tool/notify_user", If: "{{ steps.gate.pass }}"},
	}}
	if w := definitionWarnings(ok); len(w) != 0 {
		t.Fatalf("valid if should not warn: %v", w)
	}
}

// cc 预授权：静态地址逐个比对 email:<地址>；插值写法只提示运行期规则
func TestDefinitionWarningsCCAllowWrite(t *testing.T) {
	base := pipeline.Definition{AllowWrite: []string{"send_email", "email:bob@x.test"}}
	static := base
	static.Steps = []pipeline.Step{{ID: "send", Uses: "tool/send_email", With: map[string]any{
		"subject": "s", "body": "b", "cc": []any{"bob@x.test", "evil@x.test"},
	}}}
	w := definitionWarnings(static)
	if len(w) != 1 || !strings.Contains(w[0], "evil@x.test") {
		t.Fatalf("warnings = %v", w)
	}

	dynamic := base
	dynamic.Steps = []pipeline.Step{{ID: "send", Uses: "tool/send_email", With: map[string]any{
		"subject": "s", "body": "b", "cc": "{{ steps.route.cc }}",
	}}}
	if w := definitionWarnings(dynamic); len(w) != 1 || !strings.Contains(w[0], "插值") {
		t.Fatalf("interpolated cc warnings = %v", w)
	}

	allowed := base
	allowed.Steps = []pipeline.Step{{ID: "send", Uses: "tool/send_email", With: map[string]any{
		"subject": "s", "body": "b", "cc": []any{"bob@x.test"},
	}}}
	if w := definitionWarnings(allowed); len(w) != 0 {
		t.Fatalf("authorized cc should not warn: %v", w)
	}
}

// 路径逃逸：执行期沙箱必拒的写法在保存期就提示
func TestDefinitionWarningsPathEscape(t *testing.T) {
	for _, bad := range []string{"/notes/../x.md", "http://evil.example/x.md", "/notes/a b.md"} {
		def := pipeline.Definition{Steps: []pipeline.Step{{ID: "w", Uses: "tool/write_file",
			With: map[string]any{"path": bad, "content": "x"}}}}
		w := definitionWarnings(def)
		if len(w) != 1 || !strings.Contains(w[0], "沙箱") {
			t.Fatalf("%q: warnings = %v", bad, w)
		}
	}
	def := pipeline.Definition{Steps: []pipeline.Step{{ID: "w", Uses: "tool/write_file",
		With: map[string]any{"path": "/notes/{{ run.date }}/a.md", "content": "x"}}}}
	if w := definitionWarnings(def); len(w) != 0 {
		t.Fatalf("interpolated readable path should not warn: %v", w)
	}
}
