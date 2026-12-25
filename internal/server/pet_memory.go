package server

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

const (
	petMemoryOrganizeTimeout  = 60 * time.Second
	petMemoryOrganizeMaxOps   = 4
	petMemoryOrganizeMaxToken = 1200
	petMemoryOrganizeExcerpt  = 1500
)

const petMemoryOrganizePrompt = `你在整理「桌宠长期记忆」。输入包含：用户最近关注的活动摘要（只有对象指针/停留，不是正文）、最近的桌宠对话摘录（可能为空）、以及已有桌宠来源记忆。
只保留稳定的内容：
1. 用户明确的偏好、规矩、约束；
2. 已经做出的决定或结论；
3. 正在推进、值得以后接着跟进的工作/待办。
不要记：一次性的页面切换/停留、寒暄、未确认的猜测、密码/凭据、文件正文片段、与桌宠无关的闲聊。
输出严格 JSON，不要 markdown 代码块或解释：{"ops":[]}
每个 op 只能是：
{"op":"add","content":"一句话完整事实","kind":"fact|preference|decision|todo","tags":["标签"],"pinned":false}
{"op":"update","id":12,"content":"改写后的完整正文","kind":"fact|preference|decision|todo","tags":["标签"],"pinned":false}
{"op":"delete","id":13}
规则：content 脱离上下文也能读懂；与已有桌宠记忆同一件事用 update（id 取已有 id），不要 add 近似条目；只有用户明确强调的硬规矩才 pinned=true；没有值得记的内容输出 {"ops":[]}；一次最多 4 条。
（已有记忆只列出来自 source=pet 的条目；update/delete 只能使用这些 id。）`

func (s *Server) organizeInterval() time.Duration {
	if s != nil && s.cfg != nil {
		return s.cfg.AI.PetAttention.OrganizeInterval()
	}
	return 10 * time.Minute
}

func (s *Server) maybeOrganizeAfterAttention(orgID, userID int64) {
	if s == nil || s.cfg == nil {
		return
	}
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	now := s.petNow()
	st.mu.Lock()
	last, ok := st.lastOrganize[userID]
	if ok && now.Sub(last) < s.organizeInterval() {
		st.mu.Unlock()
		return
	}
	st.lastOrganize[userID] = now
	st.mu.Unlock()
	s.asyncOrganizePetMemory(context.Background(), orgID, userID, "attention", "", "")
}

// asyncOrganizePetMemory 异步单飞整理：同一用户+组织同时最多一个；期间再触发只标记补跑一次。
func (s *Server) asyncOrganizePetMemory(ctx context.Context, orgID, userID int64, sourceRef, userText, answer string) {
	if s == nil || s.db == nil || s.cfg == nil || orgID == 0 || userID == 0 {
		return
	}
	if _, ok := s.cfg.AI.Chat.DefaultGateway(); !ok {
		return
	}
	st := s.petSubsystemState()
	if st == nil {
		return
	}
	st.mu.Lock()
	if st.organizeRun[userID] {
		st.organizeAgain[userID] = true
		st.mu.Unlock()
		return
	}
	st.organizeRun[userID] = true
	st.mu.Unlock()
	base := context.WithoutCancel(ctx)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("pet memory organize panic", "panic", r)
			}
			st.mu.Lock()
			st.organizeRun[userID] = false
			st.mu.Unlock()
		}()
		for {
			runCtx, cancel := context.WithTimeout(base, petMemoryOrganizeTimeout)
			_, _ = s.organizePetMemory(runCtx, orgID, userID, sourceRef, userText, answer)
			cancel()
			st.mu.Lock()
			if st.organizeAgain[userID] {
				st.organizeAgain[userID] = false
				st.mu.Unlock()
				continue
			}
			st.mu.Unlock()
			return
		}
	}()
}

// organizePetMemory 同步执行一次桌宠记忆整理（测试直接调用）；返回实际生效 op 数。
func (s *Server) organizePetMemory(ctx context.Context, orgID, userID int64, sourceRef, userText, answer string) (int, error) {
	gw, ok := s.cfg.AI.Chat.DefaultGateway()
	if !ok {
		return 0, fmt.Errorf("AI not configured")
	}
	candidates, err := s.db.SearchMemories(ctx, orgID, userID, "", 50)
	if err != nil {
		return 0, err
	}
	petIDs := map[int64]bool{}
	existing := make([]db.Memory, 0, len(candidates))
	for _, m := range candidates {
		if m.Source == "pet" {
			petIDs[m.ID] = true
			existing = append(existing, m)
		}
	}
	wm := s.petWorkingMemoryPrompt(orgID, userID)
	input := petMemoryOrganizeInput(wm, userText, answer, existing)
	msg, _, err := s.aiChatCompletionWith(ctx, gw, map[string]any{
		"messages": []aiMessage{
			{Role: "system", Content: petMemoryOrganizePrompt},
			{Role: "user", Content: input},
		},
		"max_tokens": petMemoryOrganizeMaxToken,
		"_thinking":  false,
	})
	if err != nil {
		return 0, err
	}
	ops := parseAIMemoryOps(msg.Content)
	if len(ops) == 0 {
		return 0, nil
	}
	if len(ops) > petMemoryOrganizeMaxOps {
		ops = ops[:petMemoryOrganizeMaxOps]
	}
	return s.applyPetMemoryOps(ctx, orgID, userID, sourceRef, petIDs, ops), nil
}

func petMemoryOrganizeInput(wmPrompt, userText, answer string, existing []db.Memory) string {
	var b strings.Builder
	b.WriteString("## 最近活动摘要（工作记忆）\n")
	if strings.TrimSpace(wmPrompt) == "" {
		b.WriteString("（无）\n")
	} else {
		b.WriteString(wmPrompt + "\n")
	}
	b.WriteString("\n## 最近桌宠对话摘录\n")
	if strings.TrimSpace(userText) == "" && strings.TrimSpace(answer) == "" {
		b.WriteString("（无）\n")
	} else {
		ex := strings.TrimSpace(userText + "\n" + answer)
		if r := []rune(ex); len(r) > petMemoryOrganizeExcerpt {
			ex = string(r[:petMemoryOrganizeExcerpt])
		}
		b.WriteString(ex + "\n")
	}
	b.WriteString("\n## 已有桌宠来源记忆（source=pet）\n")
	if len(existing) == 0 {
		b.WriteString("（无）\n")
	}
	for _, m := range existing {
		b.WriteString("- id=" + strconv.FormatInt(m.ID, 10) + " [" + m.Kind + "] " + m.Content)
		if len(m.Tags) > 0 {
			b.WriteString("（" + strings.Join(m.Tags, "、") + "）")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func ensurePetTag(tags []string) []string {
	out := make([]string, 0, len(tags)+1)
	hasPet := false
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if t == "pet" {
			hasPet = true
		}
		out = append(out, t)
	}
	if !hasPet {
		out = append([]string{"pet"}, out...)
	}
	return out
}

// applyPetMemoryOps 桌宠整理器落库：add 用 AddMemoryIfAbsent（不覆写非 pet 来源）；
// update/delete 仅允许已有 source=pet 的 id。
func (s *Server) applyPetMemoryOps(ctx context.Context, orgID, userID int64, sourceRef string, petIDs map[int64]bool, ops []aiMemoryOp) int {
	applied := 0
	for _, op := range ops {
		switch strings.ToLower(strings.TrimSpace(op.Op)) {
		case "add":
			content := strings.TrimSpace(op.Content)
			if content == "" {
				continue
			}
			_, inserted, err := s.db.AddMemoryIfAbsent(ctx, orgID, userID, db.Memory{
				Kind: op.Kind, Content: content, Tags: ensurePetTag(op.Tags),
				Source: "pet", SourceRef: sourceRef, Pinned: op.Pinned != nil && *op.Pinned,
			})
			if err != nil {
				slog.Warn("pet memory add failed", "err", err)
				continue
			}
			if inserted {
				applied++
			}
			// 冲突（同内容已存在，可能为 pet 或非 pet）：不覆写既有来源，直接跳过
		case "update":
			if op.ID <= 0 || !petIDs[op.ID] {
				continue
			}
			var patch db.MemoryPatch
			if content := strings.TrimSpace(op.Content); content != "" {
				patch.Content = &content
			}
			if kind := strings.TrimSpace(op.Kind); kind != "" {
				patch.Kind = &kind
			}
			if op.Tags != nil {
				tags := ensurePetTag(op.Tags)
				patch.Tags = &tags
			}
			patch.Pinned = op.Pinned
			if _, err := s.db.UpdateMemory(ctx, orgID, userID, op.ID, patch); err != nil {
				continue
			}
			applied++
		case "delete":
			if op.ID <= 0 || !petIDs[op.ID] {
				continue
			}
			ok, err := s.db.DeleteMemory(ctx, orgID, userID, op.ID)
			if err == nil && ok {
				applied++
			}
		}
	}
	return applied
}
