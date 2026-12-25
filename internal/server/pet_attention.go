package server

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
)

// 桌宠主动感知：POST /api/pet/attention + 工作记忆（内存态，按 org+user 隔离，TTL 30min）。
// 只接收对象指针与行为元数据，不接受正文/自由文本；权限与限流均在服务端强制。

const (
	petAttentionMaxBodyBytes   = 16 * 1024
	petAttentionMaxRecent      = 10
	petAttentionMaxObjectRunes = 200
	petAttentionMaxDwellMs     = 24 * 60 * 60 * 1000
	petAttentionRatePerMinute  = 12
)

var (
	petAttentionModules     = map[string]bool{"home": true, "file": true, "todo": true, "jobs": true, "runs": true, "inbox": true, "ai-chat": true, "admin": true, "other": true}
	petAttentionObjectTypes = map[string]bool{"none": true, "file": true, "task": true, "job": true, "run": true, "inbox-message": true, "ai-session": true}
	petAttentionModes       = map[string]bool{"view": true, "edit": true}
	petAttentionActivity    = map[string]bool{"active": true, "idle": true}
)

type petFocusSnapshot struct {
	Module     string `json:"module"`
	ObjectType string `json:"objectType"`
	ObjectID   string `json:"objectId"`
	Mode       string `json:"mode"`
	DwellMs    int64  `json:"dwellMs"`
}

type petWorkingMemory struct {
	OrgID         int64
	UserID        int64
	Current       petFocusSnapshot
	Recent        []petFocusSnapshot
	ActivityState string
	IdleMs        int64
	UpdatedAt     time.Time
	ChangedAt     time.Time
}

func (s *Server) petNow() time.Time {
	if s != nil && s.petNowFunc != nil {
		return s.petNowFunc()
	}
	return time.Now()
}

func (s *Server) petReactionEnabled() bool {
	if s == nil || s.cfg == nil || !s.cfg.AI.PetReaction.IsEnabled() {
		return false
	}
	_, ok := s.cfg.AI.Chat.DefaultGateway()
	return ok
}

func (s *Server) petAttentionEnabled() bool {
	return s != nil && s.cfg != nil && s.cfg.AI.PetAttention.IsEnabled()
}

// petTools 复用 stage12-0 的 pet Profile；web_search 关闭时剔除 web.search 能力工具。
func (s *Server) petTools() []aiTool {
	tools := s.toolsForProfile("pet")
	if s.cfg != nil && !s.cfg.AI.PetReaction.UseWebSearch() {
		out := make([]aiTool, 0, len(tools))
		for _, tool := range tools {
			if containsString(tool.Capabilities, "web.search") {
				continue
			}
			out = append(out, tool)
		}
		return out
	}
	return tools
}

func toolNamesOf(tools []aiTool) []string {
	out := make([]string, 0, len(tools))
	for _, tool := range tools {
		out = append(out, tool.Name)
	}
	return out
}

// petGrant 只读 pet Profile 的完整授权快照：AllowedTools 限制模型可调用全集（含无审批写工具也拒绝）。
func (s *Server) petGrant() toolGrant {
	names := map[string]bool{}
	for _, name := range toolNamesOf(s.petTools()) {
		names[name] = true
	}
	return toolGrant{
		Profile:      "pet",
		AllowedTools: cloneBoolMap(names),
		AllowTools:   cloneBoolMap(names),
		AllowEntries: map[string]bool{},
		Stack:        []string{"agent:pet"},
		Depth:        0,
	}
}

func (s *Server) petSubsystemState() *petSubsystem {
	if s == nil {
		return nil
	}
	s.petMu.Lock()
	defer s.petMu.Unlock()
	if s.petSubsys == nil {
		s.petSubsys = newPetSubsystem()
	}
	return s.petSubsys
}

func (s *Server) petWorkingMemoryPrompt(orgID, userID int64) string {
	now := s.petNow()
	st := s.petSubsystemState()
	if st == nil {
		return ""
	}
	ttl := 30 * time.Minute
	if s.cfg != nil {
		ttl = s.cfg.AI.PetAttention.WorkingTTL()
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	s.petPurgeWorkingLocked(st, now, ttl)
	wm := st.working[userID]
	if wm == nil || wm.OrgID != orgID {
		return ""
	}
	var b strings.Builder
	b.WriteString("## 你当前关注的事\n")
	b.WriteString("（以下只是对象指针与停留元数据，不是正文；需要内容请按需调用只读工具）\n")
	if wm.Current.ObjectType != "" && wm.Current.ObjectType != "none" {
		b.WriteString(fmt.Sprintf("- 当前：%s / %s %s（%s，停留 %ds）\n", wm.Current.Module, wm.Current.ObjectType, wm.Current.ObjectID, wm.Current.Mode, wm.Current.DwellMs/1000))
	} else {
		b.WriteString(fmt.Sprintf("- 当前页面：%s\n", wm.Current.Module))
	}
	start := 0
	if len(wm.Recent) > 10 {
		start = len(wm.Recent) - 10
	}
	for _, seg := range wm.Recent[start:] {
		if seg.ObjectType == "none" {
			continue
		}
		b.WriteString(fmt.Sprintf("- 最近：%s / %s %s（%s，%ds）\n", seg.Module, seg.ObjectType, seg.ObjectID, seg.Mode, seg.DwellMs/1000))
	}
	b.WriteString(fmt.Sprintf("- 活动状态：%s（空闲 %ds）\n", wm.ActivityState, wm.IdleMs/1000))
	return b.String()
}

func (s *Server) petPurgeWorkingLocked(st *petSubsystem, now time.Time, ttl time.Duration) {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	for uid, wm := range st.working {
		if now.Sub(wm.UpdatedAt) > ttl {
			delete(st.working, uid)
		}
	}
}

func validPetObjectID(ot, id string) bool {
	if utf8.RuneCountInString(id) > petAttentionMaxObjectRunes {
		return false
	}
	for _, r := range id {
		if r == '\n' || r == '\r' || r == '\t' || r < 0x20 || r == 0x7f {
			return false
		}
	}
	if ot == "none" {
		return id == ""
	}
	return strings.TrimSpace(id) != ""
}

func validatePetAttentionPayload(req *petAttentionRequest) string {
	if req == nil {
		return "invalid payload"
	}
	f := req.Focus
	if !petAttentionModules[f.Module] || !petAttentionObjectTypes[f.ObjectType] || !petAttentionModes[f.Mode] || !petAttentionActivity[req.ActivityState] {
		return "invalid focus/activity enum"
	}
	if !validPetObjectID(f.ObjectType, f.ObjectID) {
		return "invalid objectId"
	}
	if f.DwellMs < 0 || f.DwellMs > petAttentionMaxDwellMs || req.IdleMs < 0 || req.IdleMs > petAttentionMaxDwellMs {
		return "invalid dwell/idle duration"
	}
	if len(req.Recent) > petAttentionMaxRecent {
		return "recent too large"
	}
	for _, seg := range req.Recent {
		if !petAttentionModules[seg.Module] || !petAttentionObjectTypes[seg.ObjectType] || !petAttentionModes[seg.Mode] || !validPetObjectID(seg.ObjectType, seg.ObjectID) || seg.DwellMs < 0 || seg.DwellMs > petAttentionMaxDwellMs {
			return "invalid recent segment"
		}
	}
	return ""
}

type petAttentionRequest struct {
	Focus         petFocusSnapshot   `json:"focus"`
	Recent        []petFocusSnapshot `json:"recent"`
	ActivityState string             `json:"activityState"`
	IdleMs        int64              `json:"idleMs"`
}

func decodePetAttentionBody(ctx iris.Context) (*petAttentionRequest, string) {
	body, err := io.ReadAll(io.LimitReader(ctx.Request().Body, petAttentionMaxBodyBytes+1))
	if err != nil {
		return nil, "read body failed"
	}
	if len(body) > petAttentionMaxBodyBytes {
		return nil, "request body too large"
	}
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	var req petAttentionRequest
	if err := dec.Decode(&req); err != nil {
		return nil, "invalid attention payload: " + err.Error()
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, "invalid attention payload: trailing data"
	}
	if msg := validatePetAttentionPayload(&req); msg != "" {
		return nil, msg
	}
	return &req, ""
}

// handlePetAttention POST /api/pet/attention：更新工作记忆并按条件触发主动评估。
func (s *Server) handlePetAttention(ctx iris.Context) {
	userID, orgID := currentUserID(ctx), currentOrgID(ctx)
	if userID <= 0 || orgID <= 0 {
		writeFail(ctx, iris.StatusUnauthorized, CodeUnauthorized)
		return
	}
	if !s.petAttentionEnabled() {
		writeOK(ctx, map[string]any{"ok": true, "ignored": true})
		return
	}
	st := s.petSubsystemState()
	now := s.petNow()
	if st != nil && !st.allowAttention(now, userID) {
		writeFailMsg(ctx, iris.StatusTooManyRequests, CodeTooManyRequests, "too many pet attention requests, try later")
		return
	}
	req, msg := decodePetAttentionBody(ctx)
	if msg != "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, msg)
		return
	}
	if st != nil {
		if st.maxRecent == 0 && s.cfg != nil {
			st.mu.Lock()
			st.maxRecent = s.cfg.AI.PetAttention.MaxRecent()
			st.mu.Unlock()
		}
		st.updateWorking(orgID, userID, req, now)
	}
	s.maybeEnqueueAttentionEval(orgID, userID, req.Focus.DwellMs, req.ActivityState)
	writeOK(ctx, map[string]any{"ok": true})
}

func (st *petSubsystem) allowAttention(now time.Time, userID int64) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.attentionHits == nil {
		st.attentionHits = map[int64][]time.Time{}
	}
	cutoff := now.Add(-time.Minute)
	hits := st.attentionHits[userID]
	kept := hits[:0]
	for _, t := range hits {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= petAttentionRatePerMinute {
		st.attentionHits[userID] = kept
		return false
	}
	st.attentionHits[userID] = append(kept, now)
	return true
}

func (st *petSubsystem) updateWorking(orgID, userID int64, req *petAttentionRequest, now time.Time) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.working == nil {
		st.working = map[int64]*petWorkingMemory{}
	}
	wm := st.working[userID]
	if wm == nil || wm.OrgID != orgID {
		wm = &petWorkingMemory{OrgID: orgID, UserID: userID}
		st.working[userID] = wm
	}
	maxRecent := st.maxRecent
	if maxRecent <= 0 {
		maxRecent = 20
	}
	if wm.Current.ObjectType != "" && !(wm.Current.ObjectType == req.Focus.ObjectType && wm.Current.ObjectID == req.Focus.ObjectID && wm.Current.Mode == req.Focus.Mode) {
		wm.Recent = append(wm.Recent, wm.Current)
	}
	wm.Current = req.Focus
	for _, seg := range req.Recent {
		if seg.ObjectType == "none" {
			continue
		}
		merged := false
		for i := range wm.Recent {
			if wm.Recent[i].ObjectType == seg.ObjectType && wm.Recent[i].ObjectID == seg.ObjectID && wm.Recent[i].Mode == seg.Mode {
				if seg.DwellMs > wm.Recent[i].DwellMs {
					wm.Recent[i].DwellMs = seg.DwellMs
				}
				merged = true
				break
			}
		}
		if !merged {
			wm.Recent = append(wm.Recent, seg)
		}
	}
	if len(wm.Recent) > maxRecent {
		wm.Recent = wm.Recent[len(wm.Recent)-maxRecent:]
	}
	wm.ActivityState = req.ActivityState
	wm.IdleMs = req.IdleMs
	wm.UpdatedAt = now
	wm.ChangedAt = now
}

func (s *Server) maybeEnqueueAttentionEval(orgID, userID int64, dwellMs int64, activity string) {
	if !s.petReactionEnabled() || !s.petAttentionEnabled() {
		return
	}
	if activity != "active" || time.Duration(dwellMs)*time.Millisecond < s.cfg.AI.PetAttention.MinDwell() {
		return
	}
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	now := s.petNow()
	interval := s.cfg.AI.PetAttention.EvaluateInterval()
	maxPerHour := s.cfg.AI.PetAttention.MaxEvalsPerHour()
	st.mu.Lock()
	if st.lastEvalAt == nil {
		st.lastEvalAt = map[int64]time.Time{}
	}
	if st.evalWindow == nil {
		st.evalWindow = map[int64][]time.Time{}
	}
	if last, ok := st.lastEvalAt[userID]; ok && now.Sub(last) < interval {
		st.mu.Unlock()
		return
	}
	cutoff := now.Add(-time.Hour)
	win := st.evalWindow[userID]
	kept := win[:0]
	for _, t := range win {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= maxPerHour {
		st.evalWindow[userID] = kept
		st.mu.Unlock()
		return
	}
	st.evalWindow[userID] = append(kept, now)
	st.lastEvalAt[userID] = now
	st.mu.Unlock()
	s.enqueueAttentionJob(orgID, userID)
}
