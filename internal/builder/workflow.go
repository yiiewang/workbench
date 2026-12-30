package builder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workflow"
)

const (
	maxToolBriefs    = 40
	maxToolDescRunes = 120
)

// ToolBrief 注入工作流 prompt 的只读工具说明；Desc 来自工具注册表（服务端配置）。
type ToolBrief struct {
	Name string
	Desc string
}

// WorkflowPolicy 由 server 注入的只读策略；返回的错误文本会进入修复 prompt 与 Attempt.Error，不得含用户数据。
type WorkflowPolicy func(workflow.Definition) error

type WorkflowResult struct {
	Definition workflow.Definition
	RawJSON    string
	Attempts   []Attempt
}

// ParseWorkflowDefinition 严格解码工作流定义：拒绝结构体未知字段、尾随数据、超大输入、空 steps 与非空 allowWrite。
// with 是 map，不受 DisallowUnknownFields 约束，其内部键由调用方策略校验。
func ParseWorkflowDefinition(raw []byte) (workflow.Definition, error) {
	var d workflow.Definition
	if len(raw) > business.MaxJSONBytes {
		return d, business.ErrInputTooLarge
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return workflow.Definition{}, fmt.Errorf("invalid workflow json: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return workflow.Definition{}, fmt.Errorf("invalid workflow json: trailing data")
	}
	if len(d.Steps) == 0 {
		return workflow.Definition{}, fmt.Errorf("steps is required")
	}
	if len(d.AllowWrite) > 0 {
		return workflow.Definition{}, fmt.Errorf("allowWrite must be empty")
	}
	return d, nil
}

// CheckWorkflowStructure 复用 pipeline 结构校验，并要求每个 llm 步带非空 prompt。
func CheckWorkflowStructure(d workflow.Definition) error {
	pd := pipeline.Definition{Name: d.Name, AllowWrite: d.AllowWrite}
	for _, s := range d.Steps {
		pd.Steps = append(pd.Steps, pipeline.Step{
			ID: s.ID, Uses: s.Uses, Needs: s.Needs, When: s.When, If: s.If, Retry: s.Retry, With: s.With,
		})
	}
	if err := pd.Validate(); err != nil {
		return err
	}
	for _, s := range d.Steps {
		if s.Uses != "llm" {
			continue
		}
		prompt, _ := s.With["prompt"].(string)
		if strings.TrimSpace(prompt) == "" {
			return fmt.Errorf("step %q: llm step requires a non-empty with.prompt", s.ID)
		}
	}
	return nil
}

// BuildWorkflow 生成工作流草案：严格解码 → 结构校验 → policy；任一失败进入修复轮。
func (b *Builder) BuildWorkflow(ctx context.Context, req Request, policy WorkflowPolicy) (WorkflowResult, error) {
	if !b.Enabled() || policy == nil {
		return WorkflowResult{}, ErrDisabled
	}
	requirement, ok := normalizeRequirement(req.Requirement)
	if !ok || len(req.Tools) == 0 {
		return WorkflowResult{}, ErrInvalidInput
	}
	var def workflow.Definition
	attempts, raw, err := b.run(ctx, WorkflowSystemPrompt(req.Tools), WorkflowUserPrompt, WorkflowRepairPrompt, requirement, func(raw string) error {
		d, err := ParseWorkflowDefinition([]byte(raw))
		if err != nil {
			return err
		}
		if err := CheckWorkflowStructure(d); err != nil {
			return err
		}
		if err := policy(d); err != nil {
			return err
		}
		def = d
		return nil
	})
	if err != nil {
		return WorkflowResult{Attempts: attempts}, err
	}
	return WorkflowResult{Definition: def, RawJSON: raw, Attempts: attempts}, nil
}

const workflowSystemPromptHead = `你是工作流定义生成器。根据用户需求输出一个 JSON 对象，描述按步骤执行的只读工作流。

输出要求：
1. 只输出一个 JSON 对象，不要 Markdown、代码围栏或任何解释文字。
2. 顶层键只能是 name、steps；不得输出 allowWrite 或其他任何键。
3. steps[] 每项键只能是 id、uses、needs、when、if、retry、with；id 匹配 ^[A-Za-z0-9_-]{1,64}$ 且不重复；最多 50 步。
4. uses 只能是 "llm" 或 "tool/<工具名>"，工具名只能从下方「可用只读工具」中原样选择。
5. llm 步的 with 只能包含 prompt（必填，非空字符串）与 tools（可选，字符串数组，只能填下方列出的工具名；不得使用 files、web_search、sandbox 等别名）。
6. tool 步的 with 为该工具的参数。
7. needs 省略表示依赖上一步；显式 [] 表示无依赖。if 只能是 true/false 或单个 {{ steps.<id>.<字段> }} 引用，且只能引用 needs 链上的前序步骤。

可用只读工具：
`

const workflowExample = `

合法示例：
{"name":"weekly_digest","steps":[{"id":"tasks","uses":"tool/list_tasks"},{"id":"summary","uses":"llm","with":{"prompt":"根据 {{ steps.tasks.output }} 汇总本周待办，按优先级列出"}}]}`

// WorkflowSystemPrompt 生成含只读工具清单的 system prompt；按名称排序，最多 40 个，描述截断 120 字。
func WorkflowSystemPrompt(tools []ToolBrief) string {
	sorted := append([]ToolBrief(nil), tools...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	if len(sorted) > maxToolBriefs {
		sorted = sorted[:maxToolBriefs]
	}
	var sb strings.Builder
	sb.WriteString(workflowSystemPromptHead)
	for _, t := range sorted {
		sb.WriteString("- ")
		sb.WriteString(t.Name)
		if d := truncateRunes(strings.Join(strings.Fields(t.Desc), " "), maxToolDescRunes); d != "" {
			sb.WriteString(": ")
			sb.WriteString(d)
		}
		sb.WriteString("\n")
	}
	sb.WriteString(workflowExample)
	return sb.String()
}

// WorkflowUserPrompt 把不可信的用户需求放入分隔块。
func WorkflowUserPrompt(requirement string) string {
	return "请为以下需求生成工作流定义 JSON。\n\n需求：\n<<<\n" + requirement + "\n>>>"
}

// WorkflowRepairPrompt 携带上次回复（截断）与校验错误，请求模型重新输出完整 JSON。
func WorkflowRepairPrompt(requirement, previousReply, parseErr string) string {
	return WorkflowUserPrompt(requirement) +
		"\n\n你上次的输出未通过校验。\n\n上次输出：\n<<<\n" + truncateBytes(previousReply, maxRepairReplyBytes) +
		"\n>>>\n\n校验错误：" + parseErr + "\n\n请修正后重新输出完整的 JSON 对象。"
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
