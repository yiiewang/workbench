package server

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pattern"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workflow"
)

type PatternSuggestion struct {
	Key                string
	LastSeenAt         string
	Steps              []string
	ExecutionIDs       []string
	Count              int
	ExcludedWriteSteps int
}

type PatternConfirmResult struct {
	Workflow workflow.Workflow
	Version  workflow.Version
	Simulate workflow.Simulation
}

func (s *Server) signalsFromEvents(evts []events.Event) ([]pattern.StepSignal, int) {
	signals := make([]pattern.StepSignal, 0, len(evts))
	excluded := 0
	for _, e := range evts {
		if e.Kind != events.KindToolCall && e.Kind != events.KindStepStarted {
			continue
		}
		var payload map[string]any
		if json.Unmarshal(e.Payload, &payload) != nil {
			excluded++
			continue
		}
		raw, _ := payload["name"].(string)
		if e.Kind == events.KindStepStarted {
			raw, _ = payload["uses"].(string)
		}
		uses, err := pattern.NormalizeToolName(e.Kind, raw)
		if err != nil {
			excluded++
			continue
		}
		name := strings.TrimPrefix(uses, "tool/")
		tool := s.aiToolByName(name)
		if tool == nil || tool.Access == toolAccessInference || tool.NeedApproval || scheduledJobBlacklist[uses] {
			excluded++
			continue
		}
		signals = append(signals, pattern.StepSignal{Kind: e.Kind, Name: uses})
	}
	return signals, excluded
}

// SuggestPatterns 只读分析同 org/user 已完成执行的结构化只读工具序列；不写任何表/事件。
func (s *Server) SuggestPatterns(ctx context.Context, orgID, userID int64) ([]PatternSuggestion, error) {
	if s == nil || !s.patternsEnabled || s.db == nil || s.workflows == nil {
		return nil, workflow.ErrDisabled
	}
	execs, err := s.db.ListRecentDoneExecutions(ctx, orgID, userID, 100)
	if err != nil {
		return nil, err
	}
	sigs := make([]pattern.Signature, 0, len(execs))
	for _, exec := range execs {
		evts, err := s.db.ListExecutionEvents(ctx, orgID, userID, exec.ID)
		if err != nil {
			return nil, err
		}
		signals, excluded := s.signalsFromEvents(evts)
		sig, err := pattern.ExtractSignature(exec.ID, orgID, userID, exec.StartedAt, signals, excluded)
		if err != nil || len(sig.Steps) == 0 {
			continue
		}
		sigs = append(sigs, sig)
	}
	patterns := pattern.Cluster(sigs, 3, 30, time.Now())
	out := make([]PatternSuggestion, 0, len(patterns))
	for _, p := range patterns {
		out = append(out, PatternSuggestion{
			Key: p.Key, LastSeenAt: p.LastSeenAt, Steps: p.Steps,
			ExecutionIDs: p.ExecutionIDs, Count: p.Count, ExcludedWriteSteps: p.ExcludedWriteSteps,
		})
	}
	return out, nil
}

// ConfirmPattern 用户显式确认后创建 draft + 校验 + 模拟；绝不自动 Publish。
func (s *Server) ConfirmPattern(ctx context.Context, orgID, userID int64, key, name string) (PatternConfirmResult, error) {
	var out PatternConfirmResult
	if s == nil || !s.patternsEnabled || s.db == nil || s.workflows == nil {
		return out, workflow.ErrDisabled
	}
	suggestions, err := s.SuggestPatterns(ctx, orgID, userID)
	if err != nil {
		return out, err
	}
	var found *PatternSuggestion
	for i := range suggestions {
		if suggestions[i].Key == key {
			found = &suggestions[i]
			break
		}
	}
	if found == nil {
		return out, pattern.ErrPatternNotFound
	}
	def, err := pattern.BuildDraft(pattern.Pattern{Key: found.Key, Steps: found.Steps}, name)
	if err != nil {
		return out, err
	}
	// 校验在 CreateDraft 之前，避免留下不可删除的孤儿 draft。
	pdef := pipeline.Definition{Name: def.Name, Steps: make([]pipeline.Step, 0, len(def.Steps))}
	for _, st := range def.Steps {
		pdef.Steps = append(pdef.Steps, pipeline.Step{ID: st.ID, Uses: st.Uses})
	}
	if err := pdef.Validate(); err != nil {
		return out, err
	}
	raw, err := json.Marshal(def)
	if err != nil {
		return out, err
	}
	wf, ver, err := s.workflows.CreateDraft(ctx, orgID, userID, name, "crystallized from execution patterns", string(raw))
	if err != nil {
		return out, err
	}
	if _, err := s.workflows.Validate(ctx, orgID, userID, wf.ID, ver.ID); err != nil {
		return out, err
	}
	sim, err := s.workflows.Simulate(ctx, orgID, userID, wf.ID, ver.ID)
	if err != nil {
		return out, err
	}
	return PatternConfirmResult{Workflow: wf, Version: ver, Simulate: sim}, nil
}
