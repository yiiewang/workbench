package server

// 编排判定器 condition/llm（P1，AI 布尔检验器）：
// 用一次 LLM 调用回答「条件是否成立」，强制输出 {pass, reason} 结构化 JSON，
// 经 schema 校验后才落步骤产出；校验失败按步失败处理，由步骤 retry 决定是否重试。
//
// 与 condition/eval 的分工：日期/数值这类确定性问题用 eval（零成本、可复现）；
// 语义判断（如「报告里是否出现超预期发布」）才用 llm。结构化布尔直接落字段，
// 不对模型输出做 "true"/"false" 文本匹配。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/pipeline"
)

// conditionLLMInstruction 强制结构化布尔输出的系统级要求（拼在用户 prompt 前面）
const conditionLLMInstruction = `你是流水线里的布尔判定器。根据用户给出的判定要求，输出且只输出一个 JSON 对象：
{"pass": true 或 false, "reason": "一句话判断依据"}

规则：
1. 只输出 JSON，不要 markdown 代码块、不要前后解释；
2. pass 必须是 JSON 布尔值（true / false），不要写成字符串 "true"；
3. reason 必须是非空字符串，写明依据的关键事实；信息不足时 pass=false，并在 reason 里说明缺什么。`

// execPipelineCondition 执行 condition/llm 一步：调一次模型 → 解析 → 校验 schema。
func (s *Server) execPipelineCondition(stepID string, ctx context.Context, name string, args map[string]any, rctx *pipeline.RunContext) (any, error) {
	if name != "llm" {
		return nil, fmt.Errorf("condition/%s 不在执行器路径上（eval 由引擎内置执行）", name)
	}
	prompt, _ := args["prompt"].(string)
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("condition/llm requires with.prompt")
	}
	rctx.Logf(stepID, "判定 prompt %d 字", len([]rune(prompt)))
	start := time.Now()
	raw, err := s.aiChatOnce(ctx, conditionLLMInstruction+"\n\n判定要求：\n"+prompt, nil)
	if err != nil {
		return nil, err
	}
	pass, reason, perr := parseConditionResult(raw)
	if perr != nil {
		// 带一小段原始输出：人和模型都能看出是"没给 JSON"还是"pass 写成了字符串"
		return nil, fmt.Errorf("%w（上游输出：%s）", perr, truncateStr(strings.TrimSpace(raw), 200))
	}
	rctx.Logf(stepID, "判定结果：%v（%s，耗时 %s）", pass, reason, formatLogDuration(time.Since(start)))
	return map[string]any{"pass": pass, "reason": reason}, nil
}

// parseConditionResult 解析并校验判定输出：pass 必须是 JSON 布尔，reason 必须是非空字符串。
// 允许模型把 JSON 裹在 markdown 代码块或解释文字里（取第一个 { 到最后一个 }），
// 但不接受 "pass":"true" 这类字符串写法——结构化的值就该是结构化类型。
func parseConditionResult(raw string) (bool, string, error) {
	body := extractJSONObject(raw)
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		return false, "", fmt.Errorf("判定输出不是合法 JSON：%w", err)
	}
	pass, ok := m["pass"].(bool)
	if !ok {
		return false, "", fmt.Errorf(`判定输出不符合 schema：字段 "pass" 必须是布尔值（不要写成字符串）`)
	}
	reason, ok := m["reason"].(string)
	if !ok || strings.TrimSpace(reason) == "" {
		return false, "", fmt.Errorf(`判定输出不符合 schema：字段 "reason" 必须是非空字符串`)
	}
	return pass, strings.TrimSpace(reason), nil
}

// extractJSONObject 从模型输出里截出 JSON 对象文本；找不到花括号时原样返回（交给 unmarshal 报错）
func extractJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	i := strings.Index(s, "{")
	j := strings.LastIndex(s, "}")
	if i >= 0 && j > i {
		return s[i : j+1]
	}
	return s
}
