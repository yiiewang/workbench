package server

// 桌宠行为 AI 的最小服务端限流（仅用于 POST /api/pet/think）。
//
// 设计约束（V2.1 最终验收补充任务）：
//   - 仅保护 /api/pet/think，不影响 /api/ai/chat 或其他接口；
//   - 按登录用户 ID 计数（user-level），不依赖 SQLite，不写数据库/审计/日志；
//   - 进程内内存固定窗口，零值可用；并发安全；只保存 userID 与计数/窗口时间，
//     不保存原始上下文、模型响应、reason、API Key 等任何敏感内容。
//   - 默认每用户每 60 秒最多 10 次请求；只作为前端 PetAIController 之外的服务端兜底。

import (
	"sync"
	"time"
)

const (
	petThinkRateLimitMax              = 10
	petThinkRateLimitWindow           = time.Minute
	petThinkRateLimitCleanupThreshold = 256
)

type petThinkRateWindow struct {
	count   int
	resetAt time.Time
}

type petThinkRateLimiter struct {
	mu      sync.Mutex
	entries map[int64]petThinkRateWindow
}

// allow 判断该用户当前是否允许发起一次 /api/pet/think 请求，并在允许时计数。
// now 由调用方传入，便于单元测试验证窗口过期；生产 handler 传 time.Now()。
func (l *petThinkRateLimiter) allow(userID int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.entries == nil {
		l.entries = make(map[int64]petThinkRateWindow)
	}
	entry := l.entries[userID]
	if entry.resetAt.IsZero() || !now.Before(entry.resetAt) {
		entry = petThinkRateWindow{resetAt: now.Add(petThinkRateLimitWindow)}
	}
	if entry.count >= petThinkRateLimitMax {
		return false
	}
	entry.count++
	l.entries[userID] = entry
	if len(l.entries) > petThinkRateLimitCleanupThreshold {
		for id, w := range l.entries {
			if !now.Before(w.resetAt) {
				delete(l.entries, id)
			}
		}
	}
	return true
}
