package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/builder"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workflow"
)

// ErrWorkflowNotReadOnly 工作流不满足 Builder 只读策略（仅只读工具 + llm 步骤）。
var ErrWorkflowNotReadOnly = errors.New("builder: workflow is not read-only")

// readOnlyToolSet 一次性快照工具目录中的只读工具：Access=read、免审批、不在定时黑名单、不是别名。
// 以 ByName（首见优先）为准，与运行时 aiToolByName 的解析口径一致。
func (s *Server) readOnlyToolSet() map[string]aiTool {
	out := map[string]aiTool{}
	for name, tool := range s.toolCatalog().ByName {
		if tool.Access != toolAccessRead || tool.NeedApproval {
			continue
		}
		if scheduledJobBlacklist["tool/"+name] {
			continue
		}
		if _, alias := toolAliases[name]; alias {
			continue
		}
		out[name] = tool
	}
	return out
}

// checkReadOnlyWorkflow 只读策略：allowWrite 为空；步骤只能是只读工具或无副作用的 llm 步。
// llm 步 with 只允许 prompt/tools，tools 只接受具体只读工具名（禁止别名：别名在运行期才展开）。
func checkReadOnlyWorkflow(def workflow.Definition, set map[string]aiTool) error {
	if len(def.AllowWrite) > 0 {
		return fmt.Errorf("%w: allowWrite must be empty", ErrWorkflowNotReadOnly)
	}
	for _, step := range def.Steps {
		if step.Uses != strings.TrimSpace(step.Uses) {
			return fmt.Errorf("%w: step %q uses has surrounding whitespace", ErrWorkflowNotReadOnly, step.ID)
		}
		kind, name, ok := pipeline.ParseUses(step.Uses)
		if !ok {
			return fmt.Errorf("%w: step %q has invalid uses", ErrWorkflowNotReadOnly, step.ID)
		}
		switch kind {
		case "tool":
			if _, ok := set[name]; !ok {
				return fmt.Errorf("%w: step %q uses %q which is not a read-only tool", ErrWorkflowNotReadOnly, step.ID, step.Uses)
			}
		case "llm":
			if name != "" {
				return fmt.Errorf("%w: step %q uses %q (only plain llm is allowed)", ErrWorkflowNotReadOnly, step.ID, step.Uses)
			}
			for key := range step.With {
				if key != "prompt" && key != "tools" {
					return fmt.Errorf("%w: step %q llm with.%s is not allowed", ErrWorkflowNotReadOnly, step.ID, key)
				}
			}
			// 与运行期同一解析函数（trim、去空、去重），保证判定与执行看到同一份工具名。
			names, err := stepToolNames(step.With)
			if err != nil {
				return fmt.Errorf("%w: step %q llm with.tools must be an array of tool names", ErrWorkflowNotReadOnly, step.ID)
			}
			for _, n := range names {
				if _, alias := toolAliases[n]; alias {
					return fmt.Errorf("%w: step %q llm with.tools must not use alias %q", ErrWorkflowNotReadOnly, step.ID, n)
				}
				if _, ok := set[n]; !ok {
					return fmt.Errorf("%w: step %q llm with.tools contains %q which is not a read-only tool", ErrWorkflowNotReadOnly, step.ID, n)
				}
			}
		default:
			return fmt.Errorf("%w: step %q uses %q (only read-only tools and llm steps are allowed)", ErrWorkflowNotReadOnly, step.ID, step.Uses)
		}
	}
	return nil
}

func toolBriefs(set map[string]aiTool) []builder.ToolBrief {
	out := make([]builder.ToolBrief, 0, len(set))
	for name, tool := range set {
		out = append(out, builder.ToolBrief{Name: name, Desc: tool.Desc})
	}
	return out
}

type WorkflowDraftRequest struct {
	Requirement string
	Name        string
	Description string
	WorkflowID  string
	Gateway     string
}

type WorkflowDraftResult struct {
	Workflow   workflow.Workflow
	Version    workflow.Version
	Warnings   []string
	Simulation workflow.Simulation
	Attempts   []builder.Attempt
}

func (s *Server) workflowBuilderEnabled() bool {
	return s != nil && s.builderEnabled && s.workflows.Enabled()
}

// BuildWorkflowDraft 由自然语言生成只读工作流草案并校验、模拟；绝不发布。
func (s *Server) BuildWorkflowDraft(ctx context.Context, orgID, userID int64, req WorkflowDraftRequest) (WorkflowDraftResult, error) {
	var out WorkflowDraftResult
	if !s.workflowBuilderEnabled() {
		return out, builder.ErrDisabled
	}
	gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)
	if !ok {
		return out, builder.ErrInvalidInput
	}
	if req.WorkflowID == "" && strings.TrimSpace(req.Name) == "" {
		return out, builder.ErrInvalidInput
	}
	if req.WorkflowID != "" {
		if _, err := s.workflows.GetWorkflow(ctx, orgID, userID, req.WorkflowID); err != nil {
			return out, err
		}
	}
	set := s.readOnlyToolSet()
	policy := func(d workflow.Definition) error { return checkReadOnlyWorkflow(d, set) }

	res, err := builder.New(llmGenerator{s: s, gw: gw}, true).BuildWorkflow(ctx,
		builder.Request{Requirement: req.Requirement, Tools: toolBriefs(set)}, policy)
	out.Attempts = res.Attempts
	if err != nil {
		return out, err
	}
	if err := checkReadOnlyWorkflow(res.Definition, s.readOnlyToolSet()); err != nil {
		return out, err
	}

	var wfID string
	if req.WorkflowID == "" {
		wf, ver, err := s.workflows.CreateDraft(ctx, orgID, userID, req.Name, req.Description, res.RawJSON)
		if err != nil {
			return out, err
		}
		out.Workflow, out.Version, wfID = wf, ver, wf.ID
	} else {
		ver, err := s.workflows.SaveDraft(ctx, orgID, userID, req.WorkflowID, res.RawJSON)
		if err != nil {
			return out, err
		}
		out.Version, wfID = ver, req.WorkflowID
		wf, err := s.workflows.GetWorkflow(ctx, orgID, userID, wfID)
		if err != nil {
			return out, err
		}
		out.Workflow = wf
	}

	s.appendWorkflowBuilderDrafted(ctx, orgID, userID, wfID, out.Version.ID, len(res.Attempts),
		utf8.RuneCountInString(strings.TrimSpace(req.Requirement)), gw.ID)

	warnings, err := s.workflows.Validate(ctx, orgID, userID, wfID, out.Version.ID)
	if err != nil {
		return out, err
	}
	out.Warnings = warnings
	ver, err := s.workflows.GetVersion(ctx, orgID, userID, out.Version.ID)
	if err != nil {
		return out, err
	}
	out.Version = ver

	sim, err := s.workflows.Simulate(ctx, orgID, userID, wfID, out.Version.ID)
	if err != nil {
		return out, err
	}
	out.Simulation = sim
	return out, nil
}

// PublishBuilderWorkflow 发布前以当前工具目录复检结构与只读策略，再调用 P2-1 Publish。
func (s *Server) PublishBuilderWorkflow(ctx context.Context, orgID, userID int64, wfID, versionID string) (workflow.Workflow, workflow.Version, error) {
	if s == nil || !s.workflows.Enabled() {
		return workflow.Workflow{}, workflow.Version{}, builder.ErrDisabled
	}
	wfID, versionID = strings.TrimSpace(wfID), strings.TrimSpace(versionID)
	if wfID == "" || versionID == "" {
		return workflow.Workflow{}, workflow.Version{}, builder.ErrInvalidInput
	}
	ver, err := s.workflows.GetVersion(ctx, orgID, userID, versionID)
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	if ver.DefinitionID != wfID {
		return workflow.Workflow{}, workflow.Version{}, workflow.ErrUnauthorizedOwner
	}
	def, err := builder.ParseWorkflowDefinition([]byte(ver.DefinitionJSON))
	if err != nil {
		return workflow.Workflow{}, workflow.Version{}, fmt.Errorf("%w: %v", ErrWorkflowNotReadOnly, err)
	}
	if err := builder.CheckWorkflowStructure(def); err != nil {
		return workflow.Workflow{}, workflow.Version{}, fmt.Errorf("%w: %v", ErrWorkflowNotReadOnly, err)
	}
	if err := checkReadOnlyWorkflow(def, s.readOnlyToolSet()); err != nil {
		return workflow.Workflow{}, workflow.Version{}, err
	}
	return s.workflows.Publish(ctx, orgID, userID, wfID, versionID)
}

// appendWorkflowBuilderDrafted 写来源标注事件；不含需求原文与模型输出，失败只告警。
func (s *Server) appendWorkflowBuilderDrafted(ctx context.Context, orgID, userID int64, wfID, versionID string, attempts, requirementRunes int, gatewayID string) {
	if s.db == nil {
		return
	}
	payload, err := json.Marshal(struct {
		WorkflowID       string `json:"workflowId"`
		Attempts         int    `json:"attempts"`
		RequirementRunes int    `json:"requirementRunes"`
		Gateway          string `json:"gateway"`
	}{wfID, attempts, requirementRunes, gatewayID})
	if err != nil {
		slog.Warn("workflow builder audit marshal failed")
		return
	}
	err = s.db.AppendDomainEvent(ctx, workflow.DomainEvent{
		OrgID: orgID, UserID: userID, WorkflowID: wfID, Type: "workflow.builder_drafted",
		SubjectType: "workflow_version", SubjectID: versionID,
		PayloadJSON: string(payload), Actor: "builder",
	})
	if err != nil {
		slog.Warn("workflow builder audit append failed", "workflow_id", wfID)
	}
}

// isWorkflowNameConflict 识别 P2-1 db.CreateDraft 透传的工作流名唯一约束错误（仅匹配 workflow_definitions 表）。
func isWorkflowNameConflict(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: workflow_definitions.")
}
