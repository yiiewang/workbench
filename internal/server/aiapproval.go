package server

// AI 写操作审批协调器（Human-in-the-loop）。
//
// 背景：Agent 模式下写类工具（write_file / update_task）不能静默执行，
// 必须先经用户确认。但确认动作发生在另一个 HTTP 请求（POST /api/ai/approval），
// 与 SSE 对话流（POST /api/ai/chat）是两条独立连接，需要一个跨请求的
// 协调层把两边接起来：
//
//	SSE 流（chat）                     审批回调（approval）
//	──────────────                     ──────────────────
//	create(id) → 发 approval_request
//	                                   收到用户决定
//	select 等待 ch  ←—————————————————— resolve(id) 发送决定
//	批准 → 执行工具
//	拒绝/超时 → 结果告知模型
//
// 安全设计：
//   - 每个审批绑定发起用户，回调时校验 userID（防止替他人批/探测他人审批）；
//   - 一次性：resolve 后立即删除，重复提交同一 id 返回失败；
//   - 等待方超时/断开时由 remove 作废，channel 接收方始终只有 create 的调用方；
//   - 会话级放行（「本会话内允许该工具」）只记在内存里，按用户 + 前端会话 ID
//     分桶，有效期 aiApprovalAllowTTL；删除类与 MCP 工具永不放行（见
//     aiTool.AlwaysConfirm）。

import (
	"strconv"
	"sync"
	"time"
)

// aiApprovalTimeout 审批等待时长：超时视为用户未确认（拒绝处理）。
// 人工操作场景给足时间（用户可能不在屏幕前）。
const aiApprovalTimeout = 5 * time.Minute

// aiApprovalAllowTTL 会话级放行的有效期：授权不落库，超时或服务重启即失效，
// 避免一次授权长期留存。
const aiApprovalAllowTTL = 12 * time.Hour

// aiApprovalAllowPruneAt 放行表条目达到该数量时顺带清理过期会话。
const aiApprovalAllowPruneAt = 256

// aiApprovalDecision 审批回调的选择：拒绝 / 本次批准 / 批准且本会话内不再询问。
type aiApprovalDecision int

const (
	aiApprovalDecline aiApprovalDecision = iota
	aiApprovalApprove
	aiApprovalAllowSession
)

// aiApproval 单个待审批项
type aiApproval struct {
	ch chan aiApprovalDecision // 缓冲 1：resolve 方非阻塞发送，等待方 select 读取
	// userID 发起对话的用户（回调校验归属）
	userID int64
	// sessionKey 放行表键（用户 + 前端会话 ID），空串表示该对话不支持记住
	sessionKey string
	toolName   string
	// rememberable 该工具是否允许被「本会话内允许」记住
	rememberable bool
}

// aiAllowEntry 一个会话已放行的工具集合
type aiAllowEntry struct {
	tools    map[string]struct{}
	lastUsed time.Time
}

// aiApprovalHub 待审批表与会话放行表：Agent 循环 create/等待，审批接口 resolve。
// 零值可用（mu 零值即解锁态，pend/allow 惰性初始化）。
type aiApprovalHub struct {
	mu    sync.Mutex
	pend  map[string]*aiApproval
	allow map[string]*aiAllowEntry
}

// aiApprovalScope 放行表键：用户 + 前端会话 ID。会话 ID 为空时返回空串，
// 表示无法绑定会话——这类对话逐次确认（退化为原行为）。
func aiApprovalScope(userID int64, sessionID string) string {
	if sessionID == "" {
		return ""
	}
	return strconv.FormatInt(userID, 10) + "|" + sessionID
}

// create 注册一个待审批项，返回用于等待决定的 channel。
// id 直接复用上游模型的 tool_call ID（一次对话内天然唯一）。
func (h *aiApprovalHub) create(id string, userID int64, sessionKey, toolName string, rememberable bool) <-chan aiApprovalDecision {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pend == nil {
		h.pend = make(map[string]*aiApproval)
	}
	ch := make(chan aiApprovalDecision, 1)
	h.pend[id] = &aiApproval{
		ch:           ch,
		userID:       userID,
		sessionKey:   sessionKey,
		toolName:     toolName,
		rememberable: rememberable && sessionKey != "",
	}
	return ch
}

// resolve 提交审批决定：校验存在性与用户归属，成功返回 true。
// 一次性：归属校验通过才删除条目（归属不符时不能作废他人审批），
// 重复提交同 id 返回 false。决定为「本会话内允许」时顺带写入放行表，
// 返回 remembered 表示是否真的记住（不可记住的工具降级为本次批准）。
func (h *aiApprovalHub) resolve(id string, userID int64, decision aiApprovalDecision) (remembered, ok bool) {
	h.mu.Lock()
	ap, found := h.pend[id]
	if found && ap.userID != userID {
		h.mu.Unlock()
		return false, false // 非本人发起：条目保留，不消费
	}
	if found {
		delete(h.pend, id)
		if decision == aiApprovalAllowSession && ap.rememberable {
			h.rememberLocked(ap.sessionKey, ap.toolName)
			remembered = true
		}
	}
	h.mu.Unlock()
	if !found {
		return false, false
	}
	ap.ch <- decision // 缓冲 1，等待方一定在读或已超时离开，不阻塞
	return remembered, true
}

// rememberLocked 写入放行表（调用方持锁）。条目数超过阈值时先清过期会话。
func (h *aiApprovalHub) rememberLocked(sessionKey, toolName string) {
	if h.allow == nil {
		h.allow = make(map[string]*aiAllowEntry)
	}
	if len(h.allow) >= aiApprovalAllowPruneAt {
		cutoff := time.Now().Add(-aiApprovalAllowTTL)
		for k, e := range h.allow {
			if e.lastUsed.Before(cutoff) {
				delete(h.allow, k)
			}
		}
	}
	e := h.allow[sessionKey]
	if e == nil {
		e = &aiAllowEntry{tools: make(map[string]struct{})}
		h.allow[sessionKey] = e
	}
	e.tools[toolName] = struct{}{}
	e.lastUsed = time.Now()
}

// allowed 该会话是否已放行某工具（过期的会话视为未放行并清除）。
func (h *aiApprovalHub) allowed(sessionKey, toolName string) bool {
	if sessionKey == "" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.allow[sessionKey]
	if e == nil {
		return false
	}
	if time.Since(e.lastUsed) > aiApprovalAllowTTL {
		delete(h.allow, sessionKey)
		return false
	}
	if _, ok := e.tools[toolName]; !ok {
		return false
	}
	e.lastUsed = time.Now()
	return true
}

// remove 作废一个待审批项（等待方超时/客户端断开时调用）。
// channel 里可能已有决定（回调先到、等待方刚好超时离开）——直接丢弃。
func (h *aiApprovalHub) remove(id string) {
	h.mu.Lock()
	delete(h.pend, id)
	h.mu.Unlock()
}
