package server

// condition/llm：强制 {pass, reason} 结构化输出，schema 不合按步失败并可配 retry。

import (
	"context"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/pipeline"
)

func TestParseConditionResult(t *testing.T) {
	cases := []struct {
		name       string
		raw        string
		wantPass   bool
		wantReason string
		wantErr    string
	}{
		{"plain", `{"pass": true, "reason": "文中提到超预期发布"}`, true, "文中提到超预期发布", ""},
		{"fenced", "```json\n{\"pass\": false, \"reason\": \"没有超预期\"}\n```", false, "没有超预期", ""},
		{"wrapped in prose", `判定结果：{"pass": true, "reason": "有"} 以上`, true, "有", ""},
		{"string pass", `{"pass": "true", "reason": "x"}`, false, "", "必须是布尔值"},
		{"missing reason", `{"pass": true}`, false, "", `"reason" 必须是非空字符串`},
		{"empty reason", `{"pass": true, "reason": "  "}`, false, "", `"reason" 必须是非空字符串`},
		{"not json", `我认为成立`, false, "", "不是合法 JSON"},
	}
	for _, c := range cases {
		pass, reason, err := parseConditionResult(c.raw)
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: err=%v, want contains %q", c.name, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
			continue
		}
		if pass != c.wantPass || reason != c.wantReason {
			t.Errorf("%s: pass=%v reason=%q", c.name, pass, reason)
		}
	}
}

// 一次模型调用拿结构化布尔；prompt 里必须带上判定指令与用户问题
func TestExecPipelineConditionLLM(t *testing.T) {
	s, closeSrv := agentTestServer(t, func(_ int, payload map[string]any) map[string]any {
		prompt := payloadUserPrompt(payload)
		if !strings.Contains(prompt, "布尔判定器") || !strings.Contains(prompt, "报告里是否出现超预期发布") {
			t.Errorf("prompt 缺判定指令或用户问题：%s", prompt)
		}
		return chatReply(`{"pass": true, "reason": "文中提到超预期发布"}`)
	})
	defer closeSrv()

	out, err := s.execPipelineCondition("gate", context.Background(), "llm",
		map[string]any{"prompt": "报告里是否出现超预期发布？"}, pipeline.NewRunContext(1, 2))
	if err != nil {
		t.Fatalf("condition/llm: %v", err)
	}
	m, _ := out.(map[string]any)
	if m["pass"] != true || m["reason"] != "文中提到超预期发布" {
		t.Fatalf("out = %+v", out)
	}
}

// schema 不合 → 步骤失败；配了 retry 时由 Runner 重试到成功
func TestPipelineConditionLLMRetryOnSchemaError(t *testing.T) {
	calls := 0
	s, closeSrv := agentTestServer(t, func(round int, _ map[string]any) map[string]any {
		calls++
		if round == 0 {
			return chatReply(`{"pass": "true", "reason": "x"}`) // 字符串布尔 → schema 失败
		}
		return chatReply(`{"pass": false, "reason": "没有超预期发布"}`)
	})
	defer closeSrv()

	def := pipeline.Definition{Steps: []pipeline.Step{{
		ID: "gate", Uses: "condition/llm", Retry: 1,
		With: map[string]any{"prompt": "报告里是否出现超预期发布？"},
	}}}
	runner := pipeline.NewRunner(func(c context.Context, stepID, kind, name string, args map[string]any, rctx *pipeline.RunContext) (any, error) {
		return s.execPipelineCondition(stepID, c, name, args, rctx)
	}, nil)
	results, err := runner.Run(context.Background(), def, pipeline.NewRunContext(1, 2))
	if err != nil {
		t.Fatalf("retry should recover: %v", err)
	}
	if calls != 2 || results[0].Attempt != 2 {
		t.Fatalf("calls=%d attempt=%d, want 2/2", calls, results[0].Attempt)
	}
	m, _ := results[0].Output.(map[string]any)
	if m["pass"] != false {
		t.Fatalf("out = %+v", results[0].Output)
	}
}

// 上游输出不合 schema 且没配 retry：步骤失败并写明原因
func TestPipelineConditionLLMSchemaFailure(t *testing.T) {
	s, closeSrv := agentTestServer(t, func(_ int, _ map[string]any) map[string]any {
		return chatReply("报告看起来不错，但没有给 JSON")
	})
	defer closeSrv()

	def := pipeline.Definition{Steps: []pipeline.Step{{
		ID: "gate", Uses: "condition/llm", With: map[string]any{"prompt": "是否超预期？"},
	}}}
	runner := pipeline.NewRunner(func(c context.Context, stepID, kind, name string, args map[string]any, rctx *pipeline.RunContext) (any, error) {
		return s.execPipelineCondition(stepID, c, name, args, rctx)
	}, nil)
	results, err := runner.Run(context.Background(), def, pipeline.NewRunContext(1, 2))
	if err == nil || !strings.Contains(err.Error(), "不是合法 JSON") {
		t.Fatalf("want schema failure, got %v", err)
	}
	if results[0].Status != "failed" || !strings.Contains(results[0].Error, "报告看起来不错") {
		t.Fatalf("step = %+v", results[0])
	}
}

// payloadUserPrompt 取上游请求里最后一条 user 消息
func payloadUserPrompt(payload map[string]any) string {
	msgs, _ := payload["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		m, _ := msgs[i].(map[string]any)
		if role, _ := m["role"].(string); role == "user" {
			s, _ := m["content"].(string)
			return s
		}
	}
	return ""
}
