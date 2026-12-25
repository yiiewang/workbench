package server

// 长期记忆：管家（定时任务）与人对话共用的一套。
//
// 写入只有两条路——remember 新建、update_memory 改写（id 来自 recall）；
// 读取有两条：recall 工具（模型主动查）与 memoryPreamble（每轮自动注入 pinned + 相关若干条）。
// 这里不区分「任务记忆 / 会话记忆」：job_state 只管调度控制，会话摘要只管压缩。

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// memoryPreambleLimit 每轮自动注入的条数（含 pinned，pinned 优先）
const memoryPreambleLimit = 6

// memoryPreamble 组装注入块：pinned 全量优先，其余按 query 命中。
// 没有任何记忆时返回空串（不占 prompt）。
func (s *Server) memoryPreamble(ctx context.Context, orgID, userID int64, query string) string {
	if s.db == nil || orgID == 0 || userID == 0 {
		return ""
	}
	items, err := s.db.SearchMemories(ctx, orgID, userID, query, memoryPreambleLimit)
	if err != nil || len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## 你记得的事\n")
	b.WriteString("（这些是你在之前的对话与任务里记下的；与当前问题无关就忽略，不要主动复述）\n")
	for _, m := range items {
		mark := ""
		if m.Pinned {
			mark = "[重要] "
		}
		b.WriteString("- " + mark + m.Content)
		if len(m.Tags) > 0 {
			b.WriteString("（" + strings.Join(m.Tags, "、") + "）")
		}
		b.WriteString("\n")
	}
	ids := make([]int64, 0, len(items))
	for _, m := range items {
		ids = append(ids, m.ID)
	}
	_ = s.db.TouchMemories(ctx, ids)
	return b.String()
}

// memoryTool 写记忆
func memoryTool() aiTool {
	return aiTool{
		Name: "remember",
		Desc: "把一条值得长期记住的事实写进记忆（跨会话、跨任务共享）。适用于：用户明确要求记住、" +
			"用户表达了偏好或决定、你观察到某件事值得以后接着跟进。一条只写一件事，写成陈述句。" +
			"同一件事已有记忆（recall 能看到）时改用 update_memory 改写，不要写第二条。",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"content": map[string]any{
					"type":        "string",
					"description": "一句话事实，例如「用户偏好中文回复，不要 emoji」",
				},
				"kind": map[string]any{
					"type":        "string",
					"enum":        []string{"fact", "preference", "decision", "todo"},
					"description": "记忆类型，默认 fact",
				},
				"tags": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "可选标签，用于以后检索",
				},
				"pinned": map[string]any{
					"type":        "boolean",
					"description": "是否固定注入（每轮都带上）；只给用户明确强调过的规矩用",
				},
			},
			"required": []string{"content"},
		},
		Exec: execRemember,
	}
}

// updateMemoryTool 改记忆
func updateMemoryTool() aiTool {
	return aiTool{
		Name: "update_memory",
		Desc: "改写一条已有记忆（id 由 recall 返回）：措辞过时、说错了、补标签、升降 pinned 都用它。" +
			"只传要改的字段；同一件事只该有一条，不要用 remember 再写一条近似的。",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "要改的记忆 id",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "新的正文（一句话陈述）",
				},
				"kind": map[string]any{
					"type":        "string",
					"enum":        []string{"fact", "preference", "decision", "todo"},
					"description": "记忆类型",
				},
				"tags": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "替换后的完整标签列表（不是增量）",
				},
				"pinned": map[string]any{
					"type":        "boolean",
					"description": "是否固定注入（每轮都带上）",
				},
			},
			"required": []string{"id"},
		},
		Exec: execUpdateMemory,
	}
}

// recallTool 查记忆
func recallTool() aiTool {
	return aiTool{
		Name: "recall",
		Desc: "检索长期记忆（你之前记下的事实、用户偏好与决定）。query 为空时返回最近的几条。",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "关键词，例如「周报 格式」；留空则按时间取最近的",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "最多返回几条，默认 8，上限 50",
				},
			},
		},
		Exec: execRecall,
	}
}

// forgetTool 删记忆
func forgetTool() aiTool {
	return aiTool{
		Name: "forget",
		Desc: "删除一条长期记忆。只能按 id 精确删除（id 由 recall 返回）；不确定是哪条时先 recall 再问用户。",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{
					"type":        "integer",
					"description": "要删除的记忆 id",
				},
			},
			"required": []string{"id"},
		},
		Exec: execForget,
	}
}

func execRemember(s *Server, ctx iris.Context, args map[string]any) any {
	content, _ := args["content"].(string)
	if strings.TrimSpace(content) == "" {
		return map[string]any{"error": "content is required"}
	}
	kind, _ := args["kind"].(string)
	pinned, _ := args["pinned"].(bool)
	var tags []string
	if raw, ok := args["tags"].([]any); ok {
		for _, v := range raw {
			if tag, ok := v.(string); ok && strings.TrimSpace(tag) != "" {
				tags = append(tags, strings.TrimSpace(tag))
			}
		}
	}

	source, sourceRef := "chat", ""
	if jobID := jobIDFromIris(ctx); jobID > 0 {
		source, sourceRef = "job", fmt.Sprint(jobID)
	}
	runCtx := aiToolRunCtx(ctx)
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	id, inserted, err := s.db.AddMemoryIfAbsent(runCtx, orgID, userID, db.Memory{
		Kind: kind, Content: content, Tags: tags, Source: source, SourceRef: sourceRef, Pinned: pinned,
	})
	if err != nil {
		return map[string]any{"error": "remember failed"}
	}
	if !inserted {
		existing, gerr := s.db.GetMemory(runCtx, orgID, userID, id)
		if gerr == nil && existing.Source == "pet" {
			return map[string]any{"error": "a pet-sourced memory with the same content already exists"}
		}
		// 非 pet 同内容保持既有 upsert 行为（刷新 kind/tags/source/pinned 并返回原 id）
		id, err = s.db.AddMemory(runCtx, orgID, userID, db.Memory{
			Kind: kind, Content: content, Tags: tags, Source: source, SourceRef: sourceRef, Pinned: pinned,
		})
		if err != nil {
			return map[string]any{"error": "remember failed"}
		}
	}
	return map[string]any{"ok": true, "id": id, "content": strings.TrimSpace(content)}
}

func execUpdateMemory(s *Server, ctx iris.Context, args map[string]any) any {
	id := int64(argInt(args, "id"))
	if id <= 0 {
		return map[string]any{"error": "id is required"}
	}
	var patch db.MemoryPatch
	if v, ok := args["content"].(string); ok {
		if strings.TrimSpace(v) == "" {
			return map[string]any{"error": "content must not be empty"}
		}
		patch.Content = &v
	}
	if v, ok := args["kind"].(string); ok {
		patch.Kind = &v
	}
	if raw, ok := args["tags"].([]any); ok {
		tags := make([]string, 0, len(raw))
		for _, v := range raw {
			if tag, ok := v.(string); ok && strings.TrimSpace(tag) != "" {
				tags = append(tags, strings.TrimSpace(tag))
			}
		}
		patch.Tags = &tags
	}
	if v, ok := args["pinned"].(bool); ok {
		patch.Pinned = &v
	}

	runCtx := aiToolRunCtx(ctx)
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	if existing, gerr := s.db.GetMemory(runCtx, orgID, userID, id); gerr == nil && existing.Source == "pet" {
		return map[string]any{"error": "pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools"}
	}
	m, err := s.db.UpdateMemory(runCtx, orgID, userID, id, patch)
	if err != nil {
		var dup db.ErrMemoryDuplicate
		if errors.As(err, &dup) {
			return map[string]any{"error": fmt.Sprintf("another memory already says this (id=%d); merge them with forget", dup.ID)}
		}
		if errors.Is(err, sql.ErrNoRows) {
			return map[string]any{"error": "memory not found"}
		}
		return map[string]any{"error": "update failed"}
	}
	return map[string]any{
		"ok": true, "id": m.ID, "kind": m.Kind, "content": m.Content, "pinned": m.Pinned,
	}
}

func execRecall(s *Server, ctx iris.Context, args map[string]any) any {
	query, _ := args["query"].(string)
	limit := argInt(args, "limit")
	items, err := s.db.SearchMemories(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), query, limit)
	if err != nil {
		return map[string]any{"error": "recall failed"}
	}
	out := make([]map[string]any, 0, len(items))
	for _, m := range items {
		item := map[string]any{
			"id": m.ID, "kind": m.Kind, "content": m.Content, "updatedAt": m.UpdatedAt,
		}
		if len(m.Tags) > 0 {
			item["tags"] = m.Tags
		}
		if m.Pinned {
			item["pinned"] = true
		}
		out = append(out, item)
	}
	return map[string]any{"memories": out, "count": len(out)}
}

func execForget(s *Server, ctx iris.Context, args map[string]any) any {
	id := int64(argInt(args, "id"))
	if id <= 0 {
		return map[string]any{"error": "id is required"}
	}
	runCtx := aiToolRunCtx(ctx)
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	if existing, gerr := s.db.GetMemory(runCtx, orgID, userID, id); gerr == nil && existing.Source == "pet" {
		return map[string]any{"error": "pet-sourced memories are managed by the pet organizer and cannot be modified by assistant tools"}
	}
	ok, err := s.db.DeleteMemory(runCtx, orgID, userID, id)
	if err != nil {
		return map[string]any{"error": "forget failed"}
	}
	if !ok {
		return map[string]any{"error": "memory not found"}
	}
	return map[string]any{"ok": true, "id": id}
}
