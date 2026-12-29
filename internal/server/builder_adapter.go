package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/builder"
	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/workflow"
)

const (
	builderMaxOutputTokens = 4096
	builderTemperature     = 0.2
)

var errBuilderLLM = errors.New("llm generate failed")

// llmGenerator 把 builder.Generator 接到 capability.LLM；不开放工具，错误不透传上游内容。
type llmGenerator struct {
	s  *Server
	gw config.ChatGateway
}

func (g llmGenerator) Generate(ctx context.Context, system, user string) (string, error) {
	payload := map[string]any{
		"messages": []aiMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		"max_tokens":       builderMaxOutputTokens,
		"temperature":      builderTemperature,
		"_thinking":        false,
		"reasoning_effort": "none",
	}
	msg, finish, err := g.s.aiChatCompletionWith(ctx, g.gw, payload)
	if err != nil || finish == "length" || len(msg.ToolCalls) > 0 {
		return "", errBuilderLLM
	}
	return msg.Content, nil
}

func newBuilderEnabled(s *Server) bool {
	return s != nil && s.cfg != nil && s.business.Enabled()
}

type BusinessDraftRequest struct {
	Requirement  string
	Name         string
	Description  string
	DefinitionID string
	Gateway      string
	SampleJSON   string
}

type BusinessDraftResult struct {
	Definition business.BusinessDefinition
	Version    business.BusinessVersion
	Simulation business.SimulationResult
	Attempts   []builder.Attempt
}

// BuildBusinessDraft 由自然语言生成业务定义草案并校验、模拟；绝不发布。
func (s *Server) BuildBusinessDraft(ctx context.Context, orgID, userID int64, req BusinessDraftRequest) (BusinessDraftResult, error) {
	var out BusinessDraftResult
	if s == nil || !s.builderEnabled {
		return out, builder.ErrDisabled
	}
	gw, ok := s.cfg.AI.Chat.Gateway(req.Gateway)
	if !ok {
		return out, builder.ErrInvalidInput
	}
	if req.DefinitionID == "" && strings.TrimSpace(req.Name) == "" {
		return out, builder.ErrInvalidInput
	}
	if req.DefinitionID != "" {
		if _, err := s.business.GetDefinition(ctx, orgID, userID, req.DefinitionID); err != nil {
			return out, err
		}
	}

	res, err := builder.New(llmGenerator{s: s, gw: gw}, true).Build(ctx, builder.Request{Requirement: req.Requirement})
	out.Attempts = res.Attempts
	if err != nil {
		return out, err
	}

	var defID string
	if req.DefinitionID == "" {
		def, ver, err := s.business.CreateDraft(ctx, orgID, userID, res.RawJSON, req.Name, req.Description)
		if err != nil {
			return out, err
		}
		out.Definition, out.Version, defID = def, ver, def.ID
	} else {
		ver, err := s.business.SaveDraft(ctx, orgID, userID, req.DefinitionID, res.RawJSON)
		if err != nil {
			return out, err
		}
		out.Version, defID = ver, req.DefinitionID
		def, err := s.business.GetDefinition(ctx, orgID, userID, defID)
		if err != nil {
			return out, err
		}
		out.Definition = def
	}

	s.appendBuilderDrafted(ctx, orgID, userID, defID, out.Version.ID, len(res.Attempts),
		utf8.RuneCountInString(strings.TrimSpace(req.Requirement)), gw.ID)

	validated, err := s.business.Validate(ctx, orgID, userID, defID, out.Version.ID)
	if err != nil {
		return out, err
	}
	out.Version = validated

	sim, err := s.business.Simulate(ctx, orgID, userID, defID, out.Version.ID, req.SampleJSON)
	if err != nil {
		return out, err
	}
	out.Simulation = sim
	return out, nil
}

// appendBuilderDrafted 写来源标注事件；不含需求原文与模型输出，失败只告警。
func (s *Server) appendBuilderDrafted(ctx context.Context, orgID, userID int64, defID, versionID string, attempts, requirementRunes int, gatewayID string) {
	if s.db == nil {
		return
	}
	payload, err := json.Marshal(struct {
		DefinitionID     string `json:"definitionId"`
		Attempts         int    `json:"attempts"`
		RequirementRunes int    `json:"requirementRunes"`
		Gateway          string `json:"gateway"`
	}{defID, attempts, requirementRunes, gatewayID})
	if err != nil {
		slog.Warn("builder audit marshal failed")
		return
	}
	err = s.db.AppendDomainEvent(ctx, workflow.DomainEvent{
		OrgID: orgID, UserID: userID, Type: "business.builder_drafted",
		SubjectType: "business_version", SubjectID: versionID,
		PayloadJSON: string(payload), Actor: "builder",
	})
	if err != nil {
		slog.Warn("builder audit append failed", "definition_id", defID)
	}
}
