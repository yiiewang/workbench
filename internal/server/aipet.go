package server

// 桌宠行为 AI 独立接口：POST /api/pet/think（阶段 6-3）。
//
// V2.1 ADR-01/02 边界：
//   - 复用现有 config.AI.Chat 网关与 auth 中间件，API Key 只留在后端；
//   - 独立接口，不调用 /api/ai/chat，不启用 tools / RAG / 长期记忆 / 记忆抽取；
//   - 不写 ai_runs、ai_sessions/ai_session_messages、memories、audit_logs、SQLite；
//   - 只允许固定系统提示词 + 白名单桌宠上下文/性格配置，输出严格 JSON schema，
//     动作只允许 idle/look/walk/run/sit/groom/stretch/paw/jump；
//   - 允许必要的无敏感内容运行指标/安全元数据（仅安全日志级别信息，不含 context/用户输入/
//     模型完整响应/reason/凭据；本实现不落任何指标存储）。
//   - HTTP 业务审计由 internal/server/audit.go 的 shouldAuditHTTP 显式排除该端点。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
)

const (
	petThinkMaxBodyBytes     = 4 << 10 // 请求体硬上限 4KB
	petThinkMaxResponseRunes = 2048
	petThinkMaxReasonRunes   = 120
	petThinkMaxIDRunes       = 48
	petThinkMaxBehaviorRunes = 24
	petThinkMaxMoodRunes     = 24
	petThinkMaxEventRunes    = 32
	petThinkMaxSummaryRunes  = 512
	petThinkMinDurationMs    = 400
	petThinkMaxDurationMs    = 10_000
	petThinkMaxOutputTokens  = 200
)

// petThinkDefaultUpstreamTimeout 前端 PetAIController / HttpPetAIProvider 与后端统一为 4 秒。
// 保持包级变量仅用于测试用短超时覆盖；生产默认 4 秒。
const petThinkDefaultUpstreamTimeout = 4 * time.Second

var petThinkUpstreamTimeout = petThinkDefaultUpstreamTimeout

const petThinkSystemPrompt = `你是 Workbench 的桌面宠物（角色可能为咕嘎、Trump 或 Usagi）的行为决策器。
请只输出一个严格 JSON 对象，不要输出 Markdown、代码围栏、注释或任何额外文字。
JSON 对象必须且只能包含以下 5 个字段：
{"action":"look","reason":"简短内部原因","priority":"normal","duration":2000,"interruptible":true}

规则：
1. action 只能是 idle、look、walk、run、sit、groom、stretch、paw、jump 之一；
2. 严禁输出 sleep、drag、thrown、touch、puff、pounce 或任何其他动作；睡眠只能由本地超时逻辑控制；
3. reason 是简短的中文内部诊断原因（不超过 120 个字符）；
4. priority 只能是 low、normal、high 之一；
5. duration 必须是 400 到 10000 之间的整数（毫秒）；
6. interruptible 必须是布尔值；
7. 不要输出坐标、目标点、DOM、HTML、JavaScript、工具调用、文件内容、聊天记录或用户身份信息；
8. 保持安静、好奇、亲近人但不打扰用户：优先 idle/look/sit/groom/stretch，少用 paw/jump。`

var petThinkAllowedActions = map[string]struct{}{
	"idle":    {},
	"look":    {},
	"walk":    {},
	"run":     {},
	"sit":     {},
	"groom":   {},
	"stretch": {},
	"paw":     {},
	"jump":    {},
}

var petThinkForbiddenActions = map[string]struct{}{
	"sleep":  {},
	"drag":   {},
	"thrown": {},
	"touch":  {},
	"puff":   {},
	"pounce": {},
}

var petThinkBehaviorSet = map[string]struct{}{
	"idle": {}, "walk": {}, "run": {}, "jump": {}, "sit": {}, "sleep": {}, "stretch": {},
	"groom": {}, "look": {}, "paw": {}, "think": {}, "drag": {}, "thrown": {},
	"touch": {}, "puff": {}, "pounce": {},
}

var petThinkMoodSet = map[string]struct{}{
	"neutral": {}, "happy": {}, "worried": {}, "sleepy": {}, "love": {},
}

var petThinkEmotionSet = map[string]struct{}{
	"calm": {}, "curious": {}, "happy": {}, "sleepy": {}, "affectionate": {}, "startled": {},
}

var petThinkZoneSet = map[string]struct{}{
	"left": {}, "center": {}, "right": {},
}

var petThinkTimeOfDaySet = map[string]struct{}{
	"morning": {}, "afternoon": {}, "evening": {}, "night": {},
}

// ---- 请求结构：用指针字段区分“缺失/非法类型/null”与合法零值，DisallowUnknownFields 拒绝额外字段 ----

type petThinkRequest struct {
	Context     *petThinkContext     `json:"context"`
	Personality *petThinkPersonality `json:"personality"`
}

type petThinkContext struct {
	Version     *int                 `json:"version"`
	Character   *petThinkCharacter   `json:"character"`
	State       *petThinkState       `json:"state"`
	Environment *petThinkEnvironment `json:"environment"`
	Interaction *petThinkInteraction `json:"interaction"`
}

type petThinkCharacter struct {
	ID            *string `json:"id"`
	Label         *string `json:"label"`
	PersonalityID *string `json:"personalityId"`
}

type petThinkState struct {
	Behavior   *string `json:"behavior"`
	Mood       *string `json:"mood"`
	Emotion    *string `json:"emotion"`
	IdleBucket *int    `json:"idleBucket"`
	Zone       *string `json:"zone"`
}

type petThinkEnvironment struct {
	TimeOfDay     *string `json:"timeOfDay"`
	PageVisible   *bool   `json:"pageVisible"`
	Roam          *bool   `json:"roam"`
	ReducedMotion *bool   `json:"reducedMotion"`
}

type petThinkInteraction struct {
	LastEvent   *string `json:"lastEvent"`
	CountBucket *int    `json:"countBucket"`
}

type petThinkPersonality struct {
	ID      *string         `json:"id"`
	Name    *string         `json:"name"`
	Summary *string         `json:"summary"`
	Traits  *petThinkTraits `json:"traits"`
}

type petThinkTraits struct {
	Curiosity *float64 `json:"curiosity"`
	Energy    *float64 `json:"energy"`
	Affection *float64 `json:"affection"`
	Calmness  *float64 `json:"calmness"`
}

type petThinkIntent struct {
	Action        string `json:"action"`
	Reason        string `json:"reason"`
	Priority      string `json:"priority"`
	Duration      int    `json:"duration"`
	Interruptible bool   `json:"interruptible"`
}

type petThinkData struct {
	Intent petThinkIntent `json:"intent"`
}

// handlePetThink 处理 POST /api/pet/think（需 auth 中间件）。
func (s *Server) handlePetThink(ctx iris.Context) {
	// 服务端用户级内存限流：不依赖前端节流，不写 SQLite/审计/日志，不影响其他 AI 接口。
	if !s.petThinkLimiter.allow(currentUserID(ctx), time.Now()) {
		writeFailMsg(ctx, iris.StatusTooManyRequests, CodeTooManyRequests, "too many pet AI requests, try later")
		return
	}
	if s.cfg == nil {
		writeFail(ctx, iris.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}
	body, ok := readPetThinkBody(ctx)
	if !ok {
		return
	}
	req, ok := decodeAndValidatePetThinkRequest(ctx, body)
	if !ok {
		return
	}

	gw, configured := s.cfg.AI.Chat.DefaultGateway()
	if !configured {
		writeFail(ctx, iris.StatusServiceUnavailable, CodeAINotConfigured)
		return
	}

	upstreamCtx, cancel := context.WithTimeout(ctx.Request().Context(), petThinkUpstreamTimeout)
	defer cancel()

	userContent, err := buildPetThinkUserPrompt(req)
	if err != nil {
		// 输入已在上一步完整校验；这里只可能是内部序列化异常，不泄露输入内容。
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid pet think request")
		return
	}
	payload := map[string]any{
		"messages": []aiMessage{
			{Role: "system", Content: petThinkSystemPrompt},
			{Role: "user", Content: userContent},
		},
		"max_tokens":  petThinkMaxOutputTokens,
		"temperature": 0.4,
		"_thinking":   false,
		// 推理模型（如环境配置的 hy4）默认会先生成 reasoning_content 并耗尽 max_tokens/超过 4s；
		// 复用项目已有 reasoning_effort 参数显式关闭思考，保证行为 AI 在 4 秒目标内返回最终 JSON。
		"reasoning_effort": "none",
	}

	msg, finish, err := s.aiChatCompletionWith(upstreamCtx, gw, payload)
	if err != nil {
		// 不返回/不记录上游原始错误文本（可能包含上游响应片段或凭据）。
		if errors.Is(upstreamCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			slog.Warn("pet think upstream timeout", "stage", "upstream")
			writeFail(ctx, iris.StatusGatewayTimeout, CodeAIUpstreamTimeout)
			return
		}
		slog.Warn("pet think upstream failed", "stage", "upstream")
		writeFail(ctx, iris.StatusBadGateway, CodeAIUpstreamError)
		return
	}
	if finish == "length" || len(msg.ToolCalls) > 0 || strings.TrimSpace(msg.Content) == "" {
		slog.Warn("pet think invalid output", "stage", "output")
		writeFail(ctx, iris.StatusBadGateway, CodeAIInvalidOutput)
		return
	}
	intent, err := parsePetThinkIntent(msg.Content)
	if err != nil {
		slog.Warn("pet think invalid output", "stage", "output")
		writeFail(ctx, iris.StatusBadGateway, CodeAIInvalidOutput)
		return
	}
	writeOK(ctx, petThinkData{Intent: intent})
}

// readPetThinkBody 读取请求体并强制 4KB 上限；超限返回 413。
func readPetThinkBody(ctx iris.Context) ([]byte, bool) {
	if ctx.Request() == nil || ctx.Request().Body == nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(ctx.Request().Body, petThinkMaxBodyBytes+1))
	if err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return nil, false
	}
	if len(body) > petThinkMaxBodyBytes {
		writeFailMsg(ctx, iris.StatusRequestEntityTooLarge, CodeInvalidParam, "request body too large")
		return nil, false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return nil, false
	}
	return body, true
}

// decodeAndValidatePetThinkRequest 严格解码（拒绝未知字段/尾随数据）并独立校验所有输入字段。
func decodeAndValidatePetThinkRequest(ctx iris.Context, body []byte) (*petThinkRequest, bool) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req petThinkRequest
	if err := dec.Decode(&req); err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return nil, false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidJSON, "invalid request JSON")
		return nil, false
	}
	if err := validatePetThinkRequest(&req); err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid pet think request")
		return nil, false
	}
	return &req, true
}

// validatePetThinkRequest 纯校验（返回错误不含用户输入值，便于测试）；调用方负责响应。
func validatePetThinkRequest(req *petThinkRequest) error {
	if req == nil || req.Context == nil || req.Personality == nil {
		return fmt.Errorf("missing context or personality")
	}
	c := req.Context
	if c.Version == nil || *c.Version != 1 {
		return fmt.Errorf("invalid context version")
	}
	if c.Character == nil || c.State == nil || c.Environment == nil || c.Interaction == nil {
		return fmt.Errorf("missing context section")
	}
	if _, err := petThinkText(c.Character.ID, petThinkMaxIDRunes); err != nil {
		return fmt.Errorf("character.id: %w", err)
	}
	if _, err := petThinkText(c.Character.Label, petThinkMaxIDRunes); err != nil {
		return fmt.Errorf("character.label: %w", err)
	}
	if _, err := petThinkText(c.Character.PersonalityID, petThinkMaxIDRunes); err != nil {
		return fmt.Errorf("character.personalityId: %w", err)
	}
	behavior, err := petThinkText(c.State.Behavior, petThinkMaxBehaviorRunes)
	if err != nil || !petThinkInSet(petThinkBehaviorSet, behavior) {
		return fmt.Errorf("state.behavior invalid")
	}
	mood, err := petThinkText(c.State.Mood, petThinkMaxMoodRunes)
	if err != nil || !petThinkInSet(petThinkMoodSet, mood) {
		return fmt.Errorf("state.mood invalid")
	}
	emotion, err := petThinkText(c.State.Emotion, 24)
	if err != nil || !petThinkInSet(petThinkEmotionSet, emotion) {
		return fmt.Errorf("state.emotion invalid")
	}
	if c.State.IdleBucket == nil || *c.State.IdleBucket < 0 || *c.State.IdleBucket > 99 {
		return fmt.Errorf("state.idleBucket invalid")
	}
	zone, err := petThinkText(c.State.Zone, 16)
	if err != nil || !petThinkInSet(petThinkZoneSet, zone) {
		return fmt.Errorf("state.zone invalid")
	}
	timeOfDay, err := petThinkText(c.Environment.TimeOfDay, 16)
	if err != nil || !petThinkInSet(petThinkTimeOfDaySet, timeOfDay) {
		return fmt.Errorf("environment.timeOfDay invalid")
	}
	if c.Environment.PageVisible == nil || c.Environment.Roam == nil || c.Environment.ReducedMotion == nil {
		return fmt.Errorf("environment flags missing")
	}
	if _, err := petThinkText(c.Interaction.LastEvent, petThinkMaxEventRunes); err != nil {
		return fmt.Errorf("interaction.lastEvent: %w", err)
	}
	if c.Interaction.CountBucket == nil || *c.Interaction.CountBucket < 0 || *c.Interaction.CountBucket > 20 {
		return fmt.Errorf("interaction.countBucket invalid")
	}

	p := req.Personality
	if p.Traits == nil {
		return fmt.Errorf("personality.traits missing")
	}
	if _, err := petThinkText(p.ID, petThinkMaxIDRunes); err != nil {
		return fmt.Errorf("personality.id: %w", err)
	}
	if _, err := petThinkText(p.Name, petThinkMaxIDRunes); err != nil {
		return fmt.Errorf("personality.name: %w", err)
	}
	if _, err := petThinkText(p.Summary, petThinkMaxSummaryRunes); err != nil {
		return fmt.Errorf("personality.summary: %w", err)
	}
	for name, v := range map[string]*float64{
		"curiosity": p.Traits.Curiosity,
		"energy":    p.Traits.Energy,
		"affection": p.Traits.Affection,
		"calmness":  p.Traits.Calmness,
	} {
		if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || *v > 1 {
			return fmt.Errorf("personality.traits.%s invalid", name)
		}
	}
	return nil
}

func petThinkText(v *string, maxRunes int) (string, error) {
	if v == nil {
		return "", fmt.Errorf("missing")
	}
	s := strings.TrimSpace(*v)
	if s == "" || utf8.RuneCountInString(s) > maxRunes {
		return "", fmt.Errorf("invalid length")
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("invalid character")
		}
	}
	return s, nil
}

func petThinkInSet(set map[string]struct{}, v string) bool {
	_, ok := set[v]
	return ok
}

// buildPetThinkUserPrompt 只序列化已校验的白名单字段，不拼接任何客户端自由文本/工具/系统提示。
func buildPetThinkUserPrompt(req *petThinkRequest) (string, error) {
	// 归一化输出，避免指针/原始格式差异；仅含校验后的固定字段。
	ctxPayload := map[string]any{
		"version": 1,
		"character": map[string]any{
			"id":            strings.TrimSpace(*req.Context.Character.ID),
			"label":         strings.TrimSpace(*req.Context.Character.Label),
			"personalityId": strings.TrimSpace(*req.Context.Character.PersonalityID),
		},
		"state": map[string]any{
			"behavior":   strings.TrimSpace(*req.Context.State.Behavior),
			"mood":       strings.TrimSpace(*req.Context.State.Mood),
			"emotion":    strings.TrimSpace(*req.Context.State.Emotion),
			"idleBucket": *req.Context.State.IdleBucket,
			"zone":       strings.TrimSpace(*req.Context.State.Zone),
		},
		"environment": map[string]any{
			"timeOfDay":     strings.TrimSpace(*req.Context.Environment.TimeOfDay),
			"pageVisible":   *req.Context.Environment.PageVisible,
			"roam":          *req.Context.Environment.Roam,
			"reducedMotion": *req.Context.Environment.ReducedMotion,
		},
		"interaction": map[string]any{
			"lastEvent":   strings.TrimSpace(*req.Context.Interaction.LastEvent),
			"countBucket": *req.Context.Interaction.CountBucket,
		},
	}
	personalityPayload := map[string]any{
		"id":      strings.TrimSpace(*req.Personality.ID),
		"name":    strings.TrimSpace(*req.Personality.Name),
		"summary": strings.TrimSpace(*req.Personality.Summary),
		"traits": map[string]any{
			"curiosity": *req.Personality.Traits.Curiosity,
			"energy":    *req.Personality.Traits.Energy,
			"affection": *req.Personality.Traits.Affection,
			"calmness":  *req.Personality.Traits.Calmness,
		},
	}
	ctxJSON, err := json.Marshal(ctxPayload)
	if err != nil {
		return "", err
	}
	personalityJSON, err := json.Marshal(personalityPayload)
	if err != nil {
		return "", err
	}
	return "只读桌宠上下文（JSON）：\n" + string(ctxJSON) +
		"\n\n只读性格配置（JSON）：\n" + string(personalityJSON) +
		"\n\n请严格按系统约束只返回一个 JSON 对象。", nil
}

// parsePetThinkIntent 严格解析并校验模型正文：必须为单个 JSON 对象、5 个字段齐全且无额外字段，
// 白名单动作/禁用动作/优先级/整数 duration 范围全部由后端独立校验。
func parsePetThinkIntent(raw string) (petThinkIntent, error) {
	content := strings.TrimSpace(raw)
	if content == "" {
		return petThinkIntent{}, fmt.Errorf("empty output")
	}
	if utf8.RuneCountInString(content) > petThinkMaxResponseRunes {
		return petThinkIntent{}, fmt.Errorf("output too large")
	}
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	var rawIntent struct {
		Action        *string  `json:"action"`
		Reason        *string  `json:"reason"`
		Priority      *string  `json:"priority"`
		Duration      *float64 `json:"duration"`
		Interruptible *bool    `json:"interruptible"`
	}
	if err := dec.Decode(&rawIntent); err != nil {
		return petThinkIntent{}, fmt.Errorf("invalid JSON")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return petThinkIntent{}, fmt.Errorf("trailing data")
	}
	if rawIntent.Action == nil || rawIntent.Reason == nil || rawIntent.Priority == nil ||
		rawIntent.Duration == nil || rawIntent.Interruptible == nil {
		return petThinkIntent{}, fmt.Errorf("missing field")
	}
	action := strings.TrimSpace(*rawIntent.Action)
	if _, forbidden := petThinkForbiddenActions[action]; forbidden {
		return petThinkIntent{}, fmt.Errorf("forbidden action")
	}
	if _, allowed := petThinkAllowedActions[action]; !allowed {
		return petThinkIntent{}, fmt.Errorf("invalid action")
	}
	reason := strings.TrimSpace(*rawIntent.Reason)
	if reason == "" || utf8.RuneCountInString(reason) > petThinkMaxReasonRunes || hasPetThinkControlChar(reason) {
		return petThinkIntent{}, fmt.Errorf("invalid reason")
	}
	priority := strings.TrimSpace(*rawIntent.Priority)
	switch priority {
	case "low", "normal", "high":
	default:
		return petThinkIntent{}, fmt.Errorf("invalid priority")
	}
	d := *rawIntent.Duration
	if math.IsNaN(d) || math.IsInf(d, 0) || d != math.Trunc(d) ||
		d < petThinkMinDurationMs || d > petThinkMaxDurationMs {
		return petThinkIntent{}, fmt.Errorf("invalid duration")
	}
	return petThinkIntent{
		Action:        action,
		Reason:        reason,
		Priority:      priority,
		Duration:      int(d),
		Interruptible: *rawIntent.Interruptible,
	}, nil
}

func hasPetThinkControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}
