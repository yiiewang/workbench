package pipeline

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// transform/map：字段原样输出，pass 归一布尔、cc 归一 []string（几种写法都收）
func TestTransformMapNormalize(t *testing.T) {
	out, err := normalizeTransformOutput("map", map[string]any{
		"pass":    "false",
		"cc":      "a@x.test, b@x.test",
		"subject": "FORCE 收官",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["pass"] != false {
		t.Fatalf("pass = %#v, want bool false", out["pass"])
	}
	if cc, _ := out["cc"].([]string); len(cc) != 2 || cc[0] != "a@x.test" || cc[1] != "b@x.test" {
		t.Fatalf("cc = %#v", out["cc"])
	}
	if out["subject"] != "FORCE 收官" {
		t.Fatalf("subject = %#v", out["subject"])
	}

	cases := []struct {
		name string
		cc   any
		want int
	}{
		{"json array text", `["x@a.test","y@b.test"]`, 2},
		{"any list", []any{"x@a.test", "y@b.test"}, 2},
		{"string list", []string{"x@a.test"}, 1},
	}
	for _, c := range cases {
		got, err := normalizeTransformOutput("map", map[string]any{"cc": c.cc})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		list, ok := got["cc"].([]string)
		if !ok || len(list) != c.want {
			t.Fatalf("%s: cc = %#v", c.name, got["cc"])
		}
	}

	// 已是 bool 原样保留；没有 cc / pass 时不凭空造字段
	got, _ := normalizeTransformOutput("map", map[string]any{"pass": true, "subject": "s"})
	if got["pass"] != true {
		t.Fatalf("bool pass = %#v", got["pass"])
	}
	if _, ok := got["cc"]; ok {
		t.Fatal("cc should not be synthesized")
	}

	if _, err := normalizeTransformOutput("other", nil); err == nil {
		t.Fatal("unknown transform must fail")
	}
}

// Validate：transform 只认 map；condition/llm 必须给 prompt
func TestDefinitionValidateTransformAndLLMCondition(t *testing.T) {
	cases := []struct {
		name    string
		def     Definition
		wantErr string
	}{
		{"transform map", Definition{Steps: []Step{{ID: "t", Uses: "transform/map", With: map[string]any{"subject": "s"}}}}, ""},
		{"transform other", Definition{Steps: []Step{{ID: "t", Uses: "transform/assign"}}}, "only transform/map"},
		{"llm cond ok", Definition{Steps: []Step{{ID: "c", Uses: "condition/llm", With: map[string]any{"prompt": "报告里是否出现超预期发布？"}}}}, ""},
		{"llm cond no prompt", Definition{Steps: []Step{{ID: "c", Uses: "condition/llm", With: map[string]any{"expr": "true"}}}}, "with.prompt is required"},
		{"unknown cond", Definition{Steps: []Step{{ID: "c", Uses: "condition/regex"}}}, "want condition/eval or condition/llm"},
	}
	for _, c := range cases {
		err := c.def.Validate()
		if c.wantErr == "" {
			if err != nil {
				t.Errorf("%s: unexpected error %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: err=%v, want contains %q", c.name, err, c.wantErr)
		}
	}
}

// 端到端：condition/eval → transform/map → 按 pass 分路，transform 由引擎内置执行
func TestTransformStepRunner(t *testing.T) {
	def := Definition{Steps: []Step{
		{ID: "is_final_day", Uses: "condition/eval",
			With: map[string]any{"expr": "{{ run.date }} eq '2026-12-18'"}},
		{ID: "route", Uses: "transform/map", Needs: []string{"is_final_day"},
			With: map[string]any{
				"pass":    "{{ steps.is_final_day.pass }}",
				"cc":      []any{"a@x.test", "b@x.test"},
				"subject": "FORCE 大会追踪",
			}},
		{ID: "send", Uses: "tool/notify_user", Needs: []string{"route"},
			If: "{{ steps.route.pass }}"},
	}}
	for _, c := range []struct {
		day      int
		wantPass bool
		wantSend string
	}{
		{17, false, "skipped"},
		{18, true, "ok"},
	} {
		var calls atomic.Int32
		runner := NewRunner(func(_ context.Context, _, _, _ string, _ map[string]any, _ *RunContext) (any, error) {
			calls.Add(1)
			return "ok", nil
		}, nil)
		rctx := NewRunContext(1, 2)
		rctx.StartedAt = time.Date(2026, 12, c.day, 14, 0, 0, 0, time.Local)
		results, err := runner.Run(context.Background(), def, rctx)
		if err != nil {
			t.Fatalf("12/%d: %v", c.day, err)
		}
		route, _ := results[1].Output.(map[string]any)
		if route["pass"] != c.wantPass {
			t.Fatalf("12/%d: route.pass = %#v, want %v", c.day, route["pass"], c.wantPass)
		}
		if cc, _ := route["cc"].([]string); len(cc) != 2 {
			t.Fatalf("12/%d: route.cc = %#v", c.day, route["cc"])
		}
		if results[2].Status != c.wantSend {
			t.Fatalf("12/%d: send = %s, want %s", c.day, results[2].Status, c.wantSend)
		}
		wantCalls := int32(0)
		if c.wantSend == "ok" {
			wantCalls = 1
		}
		// condition + transform 都在内置路径，只有 send 会进 Executor
		if calls.Load() != wantCalls {
			t.Fatalf("12/%d: executor calls = %d, want %d", c.day, calls.Load(), wantCalls)
		}
	}
}
