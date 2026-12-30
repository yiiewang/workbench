package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/builder"
	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/workflow"
)

const (
	builderMaxBodyBytes     = 32 << 10
	builderRateLimitMax     = 5
	builderRateLimitWindow  = time.Minute
	builderRateLimitCleanup = 256
	// statusClientClosedRequest 非标准 499（nginx 约定）；iris 无同名常量
	statusClientClosedRequest = 499
)

// builderUpstreamTimeout 覆盖整次生成（最多 3 次 LLM 调用 + 写入）；包级变量便于测试注入。
var builderUpstreamTimeout = 90 * time.Second

type builderRateWindow struct {
	count   int
	resetAt time.Time
}

// builderRateLimiter 按用户固定窗口限流（两个生成接口共享），只保存 userID 与计数。
type builderRateLimiter struct {
	mu      sync.Mutex
	entries map[int64]builderRateWindow
}

func (l *builderRateLimiter) allow(userID int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.entries == nil {
		l.entries = make(map[int64]builderRateWindow)
	}
	entry := l.entries[userID]
	if entry.resetAt.IsZero() || !now.Before(entry.resetAt) {
		entry = builderRateWindow{resetAt: now.Add(builderRateLimitWindow)}
	}
	if entry.count >= builderRateLimitMax {
		return false
	}
	entry.count++
	l.entries[userID] = entry
	if len(l.entries) > builderRateLimitCleanup {
		for id, w := range l.entries {
			if !now.Before(w.resetAt) {
				delete(l.entries, id)
			}
		}
	}
	return true
}

type builderDraftBody struct {
	Requirement  string `json:"requirement"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	DefinitionID string `json:"definitionId"`
	Gateway      string `json:"gateway"`
	SampleJSON   string `json:"sampleJson"`
}

type builderPublishBody struct {
	VersionID string `json:"versionId"`
}

type builderDefinitionDTO struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	CurrentVersionID   string `json:"currentVersionId"`
	PublishedVersionID string `json:"publishedVersionId"`
	Status             string `json:"status"`
	CreatedAt          string `json:"createdAt"`
	UpdatedAt          string `json:"updatedAt"`
}

type builderVersionDTO struct {
	ID             string `json:"id"`
	DefinitionID   string `json:"definitionId"`
	Version        int64  `json:"version"`
	Status         string `json:"status"`
	Checksum       string `json:"checksum"`
	DefinitionJSON string `json:"definitionJson"`
	PublishedAt    string `json:"publishedAt"`
	CreatedAt      string `json:"createdAt"`
}

type builderSimulationDTO struct {
	Valid                   bool     `json:"valid"`
	DefinitionErrors        []string `json:"definitionErrors,omitempty"`
	RecordErrors            []string `json:"recordErrors,omitempty"`
	ReachableStates         []string `json:"reachableStates,omitempty"`
	UnreachableStates       []string `json:"unreachableStates,omitempty"`
	GuardBlockedTransitions int      `json:"guardBlockedTransitions"`
}

type builderAttemptDTO struct {
	N     int    `json:"n"`
	Error string `json:"error,omitempty"`
}

func toBuilderDefinitionDTO(d business.BusinessDefinition) builderDefinitionDTO {
	return builderDefinitionDTO{
		ID: d.ID, Name: d.Name, Description: d.Description,
		CurrentVersionID: d.CurrentVersionID, PublishedVersionID: d.PublishedVersionID,
		Status: d.Status, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func toBuilderVersionDTO(v business.BusinessVersion) builderVersionDTO {
	return builderVersionDTO{
		ID: v.ID, DefinitionID: v.DefinitionID, Version: v.Version, Status: v.Status,
		Checksum: v.Checksum, DefinitionJSON: v.DefinitionJSON,
		PublishedAt: v.PublishedAt, CreatedAt: v.CreatedAt,
	}
}

func toBuilderSimulationDTO(s business.SimulationResult) builderSimulationDTO {
	return builderSimulationDTO{
		Valid: s.Valid, DefinitionErrors: s.DefinitionErrors, RecordErrors: s.RecordErrors,
		ReachableStates: s.ReachableStates, UnreachableStates: s.UnreachableStates,
		GuardBlockedTransitions: s.GuardBlockedTransitions,
	}
}

func toBuilderAttemptDTOs(as []builder.Attempt) []builderAttemptDTO {
	out := make([]builderAttemptDTO, 0, len(as))
	for _, a := range as {
		out = append(out, builderAttemptDTO{N: a.N, Error: a.Error})
	}
	return out
}

// readBuilderBody 读取并解析 JSON 请求体，上限 builderMaxBodyBytes；超限 413，空/非法 400。
func readBuilderBody(ctx iris.Context, dst any) bool {
	if ctx.Request() == nil || ctx.Request().Body == nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return false
	}
	body, err := io.ReadAll(io.LimitReader(ctx.Request().Body, builderMaxBodyBytes+1))
	if err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return false
	}
	if len(body) > builderMaxBodyBytes {
		writeFailMsg(ctx, iris.StatusRequestEntityTooLarge, CodeInvalidParam, "request body too large")
		return false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return false
	}
	if err := json.Unmarshal(body, dst); err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return false
	}
	return true
}

// handleBuilderBusinessDraft 处理 POST /api/builder/business/drafts（需 auth）。
func (s *Server) handleBuilderBusinessDraft(ctx iris.Context) {
	if !s.builderEnabled || s.business == nil {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	if s.cfg == nil || !s.cfg.AI.Enabled() {
		writeFail(ctx, iris.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}
	var body builderDraftBody
	if !readBuilderBody(ctx, &body) {
		return
	}
	if !s.builderLimiter.allow(currentUserID(ctx), time.Now()) {
		writeFailMsg(ctx, iris.StatusTooManyRequests, CodeTooManyRequests, "too many builder requests, try later")
		return
	}

	upstreamCtx, cancel := context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)
	defer cancel()
	res, err := s.BuildBusinessDraft(upstreamCtx, currentOrgID(ctx), currentUserID(ctx), BusinessDraftRequest{
		Requirement: body.Requirement, Name: body.Name, Description: body.Description,
		DefinitionID: body.DefinitionID, Gateway: body.Gateway, SampleJSON: body.SampleJSON,
	})
	if err != nil {
		var attempts []builderAttemptDTO
		if errors.Is(err, builder.ErrNoValidDraft) {
			attempts = toBuilderAttemptDTOs(res.Attempts)
		}
		writeBuilderError(ctx, err, attempts)
		return
	}
	writeOK(ctx, map[string]any{
		"definition": toBuilderDefinitionDTO(res.Definition),
		"version":    toBuilderVersionDTO(res.Version),
		"simulation": toBuilderSimulationDTO(res.Simulation),
		"attempts":   toBuilderAttemptDTOs(res.Attempts),
	})
}

// handleBuilderBusinessPublish 处理 POST /api/builder/business/{defId}/publish（需 auth）。
func (s *Server) handleBuilderBusinessPublish(ctx iris.Context) {
	if s.business == nil || !s.business.Enabled() {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	var body builderPublishBody
	if !readBuilderBody(ctx, &body) {
		return
	}
	defID := strings.TrimSpace(ctx.Params().Get("defId"))
	versionID := strings.TrimSpace(body.VersionID)
	if defID == "" || versionID == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "defId and versionId are required")
		return
	}
	def, ver, err := s.business.Publish(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), defID, versionID)
	if err != nil {
		writeBuilderError(ctx, err, nil)
		return
	}
	writeOK(ctx, map[string]any{
		"definition": toBuilderDefinitionDTO(def),
		"version":    toBuilderVersionDTO(ver),
	})
}

type builderWorkflowDraftBody struct {
	Requirement string `json:"requirement"`
	Name        string `json:"name"`
	Description string `json:"description"`
	WorkflowID  string `json:"workflowId"`
	Gateway     string `json:"gateway"`
}

type builderWorkflowDTO struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	CurrentVersionID string `json:"currentVersionId"`
	Status           string `json:"status"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

type builderWorkflowVersionDTO struct {
	ID             string `json:"id"`
	DefinitionID   string `json:"definitionId"`
	Version        int64  `json:"version"`
	Status         string `json:"status"`
	Checksum       string `json:"checksum"`
	DefinitionJSON string `json:"definitionJson"`
	ValidatedAt    string `json:"validatedAt"`
	PublishedAt    string `json:"publishedAt"`
	CreatedAt      string `json:"createdAt"`
}

type builderWorkflowSimulationDTO struct {
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
	Checksum string   `json:"checksum"`
}

func toBuilderWorkflowDTO(w workflow.Workflow) builderWorkflowDTO {
	return builderWorkflowDTO{
		ID: w.ID, Name: w.Name, Description: w.Description, CurrentVersionID: w.CurrentVersionID,
		Status: w.Status, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
	}
}

func toBuilderWorkflowVersionDTO(v workflow.Version) builderWorkflowVersionDTO {
	return builderWorkflowVersionDTO{
		ID: v.ID, DefinitionID: v.DefinitionID, Version: v.Version, Status: v.Status, Checksum: v.Checksum,
		DefinitionJSON: v.DefinitionJSON, ValidatedAt: v.ValidatedAt, PublishedAt: v.PublishedAt, CreatedAt: v.CreatedAt,
	}
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// handleBuilderWorkflowDraft 处理 POST /api/builder/workflows/drafts（需 auth）。
func (s *Server) handleBuilderWorkflowDraft(ctx iris.Context) {
	if !s.workflowBuilderEnabled() {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	if s.cfg == nil || !s.cfg.AI.Enabled() {
		writeFail(ctx, iris.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}
	var body builderWorkflowDraftBody
	if !readBuilderBody(ctx, &body) {
		return
	}
	if !s.builderLimiter.allow(currentUserID(ctx), time.Now()) {
		writeFailMsg(ctx, iris.StatusTooManyRequests, CodeTooManyRequests, "too many builder requests, try later")
		return
	}

	upstreamCtx, cancel := context.WithTimeout(ctx.Request().Context(), builderUpstreamTimeout)
	defer cancel()
	res, err := s.BuildWorkflowDraft(upstreamCtx, currentOrgID(ctx), currentUserID(ctx), WorkflowDraftRequest{
		Requirement: body.Requirement, Name: body.Name, Description: body.Description,
		WorkflowID: body.WorkflowID, Gateway: body.Gateway,
	})
	if err != nil {
		var attempts []builderAttemptDTO
		if errors.Is(err, builder.ErrNoValidDraft) {
			attempts = toBuilderAttemptDTOs(res.Attempts)
		}
		writeBuilderError(ctx, err, attempts)
		return
	}
	writeOK(ctx, map[string]any{
		"workflow": toBuilderWorkflowDTO(res.Workflow),
		"version":  toBuilderWorkflowVersionDTO(res.Version),
		"warnings": nonNilStrings(res.Warnings),
		"simulation": builderWorkflowSimulationDTO{
			Errors: nonNilStrings(res.Simulation.Errors), Warnings: nonNilStrings(res.Simulation.Warnings),
			Checksum: res.Simulation.Checksum,
		},
		"attempts": toBuilderAttemptDTOs(res.Attempts),
	})
}

// handleBuilderWorkflowPublish 处理 POST /api/builder/workflows/{wfId}/publish（需 auth）。
func (s *Server) handleBuilderWorkflowPublish(ctx iris.Context) {
	if s == nil || !s.workflows.Enabled() {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	var body builderPublishBody
	if !readBuilderBody(ctx, &body) {
		return
	}
	wfID := strings.TrimSpace(ctx.Params().Get("wfId"))
	versionID := strings.TrimSpace(body.VersionID)
	if wfID == "" || versionID == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "wfId and versionId are required")
		return
	}
	wf, ver, err := s.PublishBuilderWorkflow(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), wfID, versionID)
	if err != nil {
		writeBuilderError(ctx, err, nil)
		return
	}
	writeOK(ctx, map[string]any{
		"workflow": toBuilderWorkflowDTO(wf),
		"version":  toBuilderWorkflowVersionDTO(ver),
	})
}

// writeBuilderError 把 Builder/business 错误映射为固定响应；不记 err 文本、需求、attempts 或模型输出。
func writeBuilderError(ctx iris.Context, err error, attempts []builderAttemptDTO) {
	switch {
	case errors.Is(err, context.Canceled):
		slog.Debug("builder request canceled")
		writeFailMsg(ctx, statusClientClosedRequest, CodeBuilderClientClosed, "client closed request")
	case errors.Is(err, context.DeadlineExceeded):
		slog.Warn("builder upstream timeout")
		writeFail(ctx, iris.StatusGatewayTimeout, CodeAIUpstreamTimeout)
	case errors.Is(err, builder.ErrDisabled), errors.Is(err, business.ErrDisabled):
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
	case errors.Is(err, builder.ErrInvalidInput):
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid requirement, name or gateway")
	case errors.Is(err, business.ErrNotFound):
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
	case errors.Is(err, business.ErrInvalidDefinition), errors.Is(err, business.ErrInvalidRecord), errors.Is(err, business.ErrInputTooLarge):
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid definition")
	case errors.Is(err, business.ErrInvalidTransition), errors.Is(err, business.ErrVersionImmutable):
		writeFailMsg(ctx, iris.StatusConflict, CodeBuilderConflict, "version is not publishable")
	case errors.Is(err, business.ErrVersionConflict):
		writeFailMsg(ctx, iris.StatusConflict, CodeBuilderConflict, "definition name already exists or version conflict")
	case errors.Is(err, workflow.ErrDisabled):
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
	case errors.Is(err, workflow.ErrNotFound), errors.Is(err, workflow.ErrVersionNotFound), errors.Is(err, workflow.ErrUnauthorizedOwner):
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
	case errors.Is(err, workflow.ErrInvalidTransition), errors.Is(err, workflow.ErrVersionImmutable):
		writeFailMsg(ctx, iris.StatusConflict, CodeBuilderConflict, "version is not publishable")
	case isWorkflowNameConflict(err):
		writeFailMsg(ctx, iris.StatusConflict, CodeBuilderConflict, "workflow name already exists")
	case errors.Is(err, ErrWorkflowNotReadOnly):
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "workflow must use read-only tools and llm steps only")
	case errors.Is(err, workflow.ErrValidationFailed):
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid workflow")
	case errors.Is(err, workflow.ErrChecksumMismatch):
		slog.Error("builder checksum mismatch", "kind", "checksum_mismatch")
		writeFail(ctx, iris.StatusInternalServerError, CodeInternalError)
	case errors.Is(err, builder.ErrNoValidDraft):
		writeFailData(ctx, iris.StatusUnprocessableEntity, CodeBuilderInvalid, map[string]any{"attempts": attempts})
	case errors.Is(err, builder.ErrGenerate):
		slog.Warn("builder generate failed")
		writeFail(ctx, iris.StatusBadGateway, CodeBuilderUpstreamError)
	case errors.Is(err, business.ErrChecksumMismatch):
		slog.Error("builder checksum mismatch", "kind", "checksum_mismatch")
		writeFail(ctx, iris.StatusInternalServerError, CodeInternalError)
	default:
		slog.Error("builder internal error", "kind", "internal")
		writeFail(ctx, iris.StatusInternalServerError, CodeInternalError)
	}
}
