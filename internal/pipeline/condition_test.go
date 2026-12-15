package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"
)

// condition/eval 真值表：equality / 数值与日期字典序 / in / contains / regex /
// and or not / 裸引用，全部只读 run.* 与 steps.*，不依赖模型。
func TestConditionTruthTable(t *testing.T) {
	r := NewRunContext(1, 2)
	// 2026-12-17 是周四：日期与星期都固定，避免用 time.Now 造成跨天抖动
	r.StartedAt = time.Date(2026, 12, 17, 14, 0, 0, 0, time.Local)
	r.Outputs["n"] = "12"
	r.Outputs["s"] = "今日无超预期发布"
	r.Outputs["d"] = "2026-12-18"
	r.Outputs["b"] = map[string]any{"pass": true}

	cases := []struct {
		expr string
		want bool
	}{
		{"{{ run.date }} eq '2026-12-17'", true},
		{"{{ run.date }} eq '2026-12-18'", false},
		{"{{ run.date }} neq '2026-12-18'", true},
		{"{{ run.weekday }} in ['周三','周四']", true},
		{"{{ run.weekday }} in ['周一']", false},
		{"{{ steps.n.output }} gte 10", true},
		{"{{ steps.n.output }} lte 10", false},
		// 字符串按字典序：ISO 日期可直接比较
		{"{{ run.date }} gte '2026-12-01'", true},
		{"{{ run.date }} lte '2026-12-01'", false},
		{"{{ steps.s.output }} contains '超预期'", true},
		{"{{ steps.s.output }} contains '涨停'", false},
		{"{{ steps.d.output }} regex '^\\d{4}-\\d{2}-\\d{2}$'", true},
		{"{{ run.date }} eq '2026-12-18' or {{ steps.n.output }} gte 10", true},
		{"{{ run.date }} eq '2026-12-18' and {{ steps.n.output }} gte 10", false},
		{"not ({{ run.date }} eq '2026-12-18')", true},
		{"{{ steps.n.output }} eq 12", true},
		{"{{ steps.b.pass }}", true},
		{"true and not false", true},
	}
	for _, c := range cases {
		pass, reason := evalCond(t, r, c.expr)
		if pass != c.want {
			t.Errorf("%s = %v, want %v（reason: %s）", c.expr, pass, c.want, reason)
		}
		if !strings.Contains(reason, "→") {
			t.Errorf("%s reason 缺少求值结果: %s", c.expr, reason)
		}
	}
}

// 求值失败的场景必须报错，不能静默当作 false。
func TestConditionErrors(t *testing.T) {
	r := NewRunContext(1, 2)
	r.Outputs["s"] = "普通文本"
	for _, c := range []struct{ expr, wantErr string }{
		{"{{ steps.missing.output }} eq 'x'", "unresolved reference"},
		{"{{ steps.s.output }}", "not a boolean"},
		{"{{ steps.s.output }} regex '('", "invalid regex"},
	} {
		_, err := evalConditionStep("eval", map[string]any{"expr": c.expr}, r)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: err=%v, want contains %q", c.expr, err, c.wantErr)
		}
	}
	// 内置求值器只负责 eval；condition/llm 由注入的 Executor 执行（Runner 分流）
	if _, err := evalConditionStep("llm", map[string]any{"expr": "true"}, r); err == nil {
		t.Error("builtin evaluator should reject condition/llm")
	}
}

func evalCond(t *testing.T, r *RunContext, expr string) (bool, string) {
	t.Helper()
	out, err := evalConditionStep("eval", map[string]any{"expr": expr}, r)
	if err != nil {
		t.Fatalf("%s: %v", expr, err)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("%s 产出不是对象: %#v", expr, out)
	}
	return m["pass"].(bool), m["reason"].(string)
}

// Validate：condition/eval 的 expr 必填且语法合法，非法引用与字面量正则在保存期拒绝。
func TestDefinitionValidateCondition(t *testing.T) {
	cond := func(uses string, with map[string]any) Definition {
		return Definition{Steps: []Step{{ID: "c", Uses: uses, With: with}}}
	}
	cases := []struct {
		name    string
		def     Definition
		wantErr string
	}{
		{"valid", cond("condition/eval", map[string]any{"expr": "{{ run.date }} eq '2026-12-18'"}), ""},
		{"params ref", cond("condition/eval", map[string]any{"expr": "{{ params.kind }} eq 'daily'"}), ""},
		{"missing expr", cond("condition/eval", nil), "with.expr is required"},
		{"llm cond without prompt", cond("condition/llm", map[string]any{"expr": "true"}), "with.prompt is required"},
		{"unknown cond", cond("condition/regex", map[string]any{"expr": "true"}), "want condition/eval or condition/llm"},
		{"bad syntax", cond("condition/eval", map[string]any{"expr": "{{ run.date }} eq"}), "unexpected end"},
		{"bad ref", cond("condition/eval", map[string]any{"expr": "{{ tasks }} eq 'x'"}), "unsupported reference"},
		{"bad regex", cond("condition/eval", map[string]any{"expr": "{{ run.date }} regex '('"}), "invalid regex"},
		{"in without list", cond("condition/eval", map[string]any{"expr": "{{ run.date }} in 'x'"}), "needs a list"},
		{"bare non-bool", cond("condition/eval", map[string]any{"expr": "hello"}), "not a boolean"},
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

// 端到端：condition 步由 Runner 内置执行（不进 Executor），产出 steps.<id>.pass
// 供后续步骤的 if 使用——FORCE 场景「日期判断确定性」的最小闭环。
func TestConditionStepRunner(t *testing.T) {
	def := Definition{Steps: []Step{
		{ID: "is_final_day", Uses: "condition/eval",
			With: map[string]any{"expr": "{{ run.date }} eq '2026-12-18'"}},
		{ID: "send", Uses: "tool/notify_user", Needs: []string{"is_final_day"},
			If: "{{ steps.is_final_day.pass }}"},
	}}
	for _, c := range []struct {
		day      int
		wantPass bool
		wantSend string
	}{
		{17, false, "skipped"},
		{18, true, "ok"},
	} {
		calls := 0
		runner := NewRunner(func(_ context.Context, stepID, _, _ string, _ map[string]any, _ *RunContext) (any, error) {
			calls++
			return "ok", nil
		}, nil)
		rctx := NewRunContext(1, 2)
		rctx.StartedAt = time.Date(2026, 12, c.day, 14, 0, 0, 0, time.Local)
		results, err := runner.Run(context.Background(), def, rctx)
		if err != nil {
			t.Fatalf("12/%d: %v", c.day, err)
		}
		if results[0].Status != "ok" {
			t.Fatalf("12/%d: condition = %+v", c.day, results[0])
		}
		m, _ := results[0].Output.(map[string]any)
		if m["pass"] != c.wantPass {
			t.Fatalf("12/%d: pass = %v, want %v", c.day, m["pass"], c.wantPass)
		}
		if results[1].Status != c.wantSend {
			t.Fatalf("12/%d: send = %s, want %s", c.day, results[1].Status, c.wantSend)
		}
		// condition 走内置求值，不该出现在 Executor 里：只有 send 会调用
		wantCalls := 0
		if c.wantSend == "ok" {
			wantCalls = 1
		}
		if calls != wantCalls {
			t.Fatalf("12/%d: executor calls = %d, want %d", c.day, calls, wantCalls)
		}
	}
}
