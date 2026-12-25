package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/pipeline"
)

const (
	petReactionQueueLimit   = 3
	petReactionQueueTTL     = 30 * time.Minute
	petMindQueueCapacity    = 32
	petMindDefaultTimeout   = 30 * time.Second
	petReactionMaxRunes     = 120
	petReactionDefaultRound = 2
)

type petReaction struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	SourceKind string `json:"sourceKind"`
	SourceID   string `json:"sourceId"`
	CreatedAt  string `json:"createdAt"`
	ts         time.Time
}

type petMindJob struct {
	Kind   string // inbox | attention
	OrgID  int64
	UserID int64
	Msg    *db.InboxMessage
}

type petSubsystem struct {
	mu             sync.Mutex
	working        map[int64]*petWorkingMemory
	reactions      map[string][]petReaction
	reactionSeq    int64
	queue          chan petMindJob
	workerOnce     sync.Once
	attentionHits  map[int64][]time.Time
	lastEvalAt     map[int64]time.Time
	evalWindow     map[int64][]time.Time
	attentionPend  map[int64]bool
	attentionDirty map[int64]bool
	organizeRun    map[int64]bool
	organizeAgain  map[int64]bool
	lastOrganize   map[int64]time.Time
	maxRecent      int
}

func newPetSubsystem() *petSubsystem {
	return &petSubsystem{
		working:        map[int64]*petWorkingMemory{},
		reactions:      map[string][]petReaction{},
		queue:          make(chan petMindJob, petMindQueueCapacity),
		attentionHits:  map[int64][]time.Time{},
		lastEvalAt:     map[int64]time.Time{},
		evalWindow:     map[int64][]time.Time{},
		attentionPend:  map[int64]bool{},
		attentionDirty: map[int64]bool{},
		organizeRun:    map[int64]bool{},
		organizeAgain:  map[int64]bool{},
		lastOrganize:   map[int64]time.Time{},
	}
}

func (s *Server) petMindWorker(st *petSubsystem) {
	for job := range st.queue {
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Error("pet mind panic", "panic", r)
				}
			}()
			s.processPetMindJob(job)
		}()
	}
}

func (s *Server) enqueuePetMindJob(job petMindJob) {
	if s == nil || s.cfg == nil {
		return
	}
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	st.workerOnce.Do(func() { go s.petMindWorker(st) })
	select {
	case st.queue <- job:
	default:
		slog.Warn("pet mind queue full, drop", "kind", job.Kind)
	}
}

func (s *Server) enqueueAttentionJob(orgID, userID int64) {
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	st.mu.Lock()
	if st.attentionPend[userID] {
		st.attentionDirty[userID] = true
		st.mu.Unlock()
		return
	}
	st.attentionPend[userID] = true
	st.mu.Unlock()
	s.enqueuePetMindJob(petMindJob{Kind: "attention", OrgID: orgID, UserID: userID})
}

func (s *Server) enqueueReaction(orgID, userID int64, text, sourceKind, sourceID string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	now := s.petNow()
	st.mu.Lock()
	defer st.mu.Unlock()
	st.reactionSeq++
	key := fmt.Sprintf("%d:%d", orgID, userID)
	list := st.reactions[key]
	// TTL 清理
	kept := list[:0]
	for _, r := range list {
		if now.Sub(r.ts) <= petReactionQueueTTL {
			kept = append(kept, r)
		}
	}
	if len(kept) >= petReactionQueueLimit {
		kept = kept[len(kept)-petReactionQueueLimit+1:]
	}
	kept = append(kept, petReaction{
		ID:         fmt.Sprintf("pr-%d", st.reactionSeq),
		Text:       text,
		SourceKind: sourceKind,
		SourceID:   sourceID,
		CreatedAt:  now.Format(time.RFC3339),
		ts:         now,
	})
	// 清理过期
	final := kept[:0]
	for _, r := range kept {
		if now.Sub(r.ts) <= petReactionQueueTTL {
			final = append(final, r)
		}
	}
	st.reactions[key] = final
}

func (s *Server) takeReactions(orgID, userID int64) []petReaction {
	st := s.petSubsystemState()
	if st == nil {
		return []petReaction{}
	}
	now := s.petNow()
	st.mu.Lock()
	defer st.mu.Unlock()
	key := fmt.Sprintf("%d:%d", orgID, userID)
	list := st.reactions[key]
	out := make([]petReaction, 0, len(list))
	for _, r := range list {
		if now.Sub(r.ts) <= petReactionQueueTTL {
			out = append(out, r)
		}
	}
	delete(st.reactions, key)
	return out
}

func (s *Server) handlePetReactions(ctx iris.Context) {
	userID, orgID := currentUserID(ctx), currentOrgID(ctx)
	writeOK(ctx, map[string]any{"reactions": s.takeReactions(orgID, userID)})
}

// insertInboxMessage 收件箱统一写入包装：写库成功且开启时非阻塞入队桌宠反应。
func (s *Server) insertInboxMessage(ctx context.Context, m db.InboxMessage) (int64, error) {
	if s == nil || s.db == nil {
		return 0, fmt.Errorf("db unavailable")
	}
	id, err := s.db.InsertInboxMessage(ctx, m)
	if err != nil {
		return id, err
	}
	m.ID = id
	if s.petReactionEnabled() {
		msgCopy := m
		s.enqueuePetMindJob(petMindJob{Kind: "inbox", OrgID: m.OrgID, UserID: m.UserID, Msg: &msgCopy})
	}
	return id, nil
}

// petReactionPrompt 收件箱记录指针（不含 Body）；extra 可追加工作记忆/长期记忆块。
func petReactionPrompt(m db.InboxMessage, extra ...string) string {
	var b strings.Builder
	b.WriteString("## 触发：系统推送的记录\n")
	b.WriteString("- source: " + m.Source + "\n")
	if m.Status != "" {
		b.WriteString("- status: " + m.Status + "\n")
	}
	b.WriteString("- subject: " + m.Subject + "\n")
	if m.Summary != "" {
		b.WriteString("- summary: " + m.Summary + "\n")
	}
	if m.Link != "" {
		b.WriteString("- link: " + m.Link + "\n")
	}
	for _, e := range extra {
		if strings.TrimSpace(e) != "" {
			b.WriteString("\n" + e + "\n")
		}
	}
	return b.String()
}

func (s *Server) processPetMindJob(job petMindJob) {
	if job.Kind == "attention" {
		st := s.petSubsystemState()
		if st != nil {
			defer func() {
				st.mu.Lock()
				dirty := st.attentionDirty[job.UserID]
				st.attentionDirty[job.UserID] = false
				if dirty {
					st.attentionPend[job.UserID] = false
				} else {
					delete(st.attentionPend, job.UserID)
				}
				delete(st.attentionDirty, job.UserID)
				st.mu.Unlock()
				if dirty {
					s.enqueueAttentionJob(job.OrgID, job.UserID)
				}
			}()
		}
	}
	if !s.petReactionEnabled() || s.db == nil {
		return
	}
	wmPrompt := s.petWorkingMemoryPrompt(job.OrgID, job.UserID)
	var query string
	var sourceID string
	var payload string
	switch job.Kind {
	case "inbox":
		if job.Msg == nil {
			return
		}
		sourceID = fmt.Sprint(job.Msg.ID)
		query = job.Msg.Subject + " " + job.Msg.Summary
		mem := s.memoryPreamble(context.Background(), job.OrgID, job.UserID, query)
		payload = petReactionPrompt(*job.Msg, wmPrompt, mem)
	case "attention":
		if strings.TrimSpace(wmPrompt) == "" {
			return
		}
		sourceID = fmt.Sprintf("attention-%d", s.petNow().Unix())
		query = wmPrompt
		mem := s.memoryPreamble(context.Background(), job.OrgID, job.UserID, query)
		payload = "## 触发：持续观察\n用户当前的活动与停留（仅指针/元数据）：\n" + wmPrompt + "\n" + mem
	default:
		return
	}
	text, decision := s.runPetMind(job.OrgID, job.UserID, payload)
	if decision == "suggest" && text != "" {
		s.enqueueReaction(job.OrgID, job.UserID, text, job.Kind, sourceID)
	}
	if job.Kind == "attention" {
		s.maybeOrganizeAfterAttention(job.OrgID, job.UserID)
	}
}

func (s *Server) runPetMind(orgID, userID int64, payload string) (text, decision string) {
	tools := s.petTools()
	if len(tools) == 0 {
		return "", "ignore"
	}
	timeout := petMindDefaultTimeout
	if s.cfg != nil {
		timeout = time.Duration(s.cfg.AI.PetReaction.TimeoutSecondsOr(30)) * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	grant := s.petGrant()
	opt := agentOptions{
		StepID:    "pet_mind",
		Prompt:    payload,
		System:    petMindSystemPrompt,
		ToolNames: toolNamesOf(tools),
		Grant:     &grant,
		MaxRounds: petReactionDefaultRound,
	}
	if s.cfg != nil {
		opt.MaxRounds = s.cfg.AI.PetReaction.Rounds(petReactionDefaultRound)
		t := s.cfg.AI.PetReaction.UseThinking()
		opt.Thinking = &t
	}
	content, _, err := s.aiChatAgentWith(opt, ctx, pipeline.NewRunContext(orgID, userID))
	if err != nil {
		slog.Warn("pet mind failed", "org", orgID, "err", err)
		return "", "ignore"
	}
	return parsePetReaction(content)
}

const petMindSystemPrompt = `你是 Workbench 的桌宠思考模块。你的输入有两个来源：系统推送的记录，以及你持续关注的用户当前活动（只有对象指针与停留元数据，不是正文）。
规则：
1. 主动关心要低调、基于事实；不确定用户在做什么时用问句或轻量建议，不要武断断言；
2. 需要核实内容时，只能调用给你的只读工具（例如读取用户正在查看的文件、任务、运行详情）；禁止任何写操作；
3. 如果这件事不需要打扰用户（无关、太琐碎、已有定论），选择 ignore；
4. 只输出严格 JSON：{"decision":"ignore","text":""} 或 {"decision":"suggest","text":"一句中文建议（≤120字）"}；不要输出 markdown 代码块或解释。`

func boolPtr(v bool) *bool { return &v }

// parsePetReaction 解析模型输出为 ignore/suggest；非法输出按 ignore，文本截断 ≤120 rune。
func parsePetReaction(raw string) (text, decision string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "ignore"
	}
	// 去掉 markdown 围栏与前后杂文字
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			s = s[i : j+1]
		}
	}
	var out struct {
		Decision string `json:"decision"`
		Text     string `json:"text"`
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return "", "ignore"
	}
	if out.Decision != "suggest" {
		return "", "ignore"
	}
	txt := strings.TrimSpace(out.Text)
	if txt == "" {
		return "", "ignore"
	}
	if r := []rune(txt); len(r) > petReactionMaxRunes {
		txt = string(r[:petReactionMaxRunes])
	}
	return txt, "suggest"
}
