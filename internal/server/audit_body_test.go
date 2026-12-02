package server

// 审计中间件会先探测请求体的顶层字段名（上限 64KB）。探测后必须把**完整** body
// 还给 handler：此前只把已读前缀塞回去，超过 64KB 的 JSON 请求会被截成半截，
// handler 一律报 400 Invalid JSON（线上 130KB 的会话消息保存就是这么挂的）。

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestAuditMiddlewareKeepsLargeJSONBody(t *testing.T) {
	e, d, secret, _ := setupTestServer(t)
	auth := authHeader(createUser(t, d, secret, "org1", "alice", "p"))

	id := int64(e.POST("/api/ai/sessions").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"title": "large-body"}).
		Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("id").Number().Raw())

	// 100KB > auditBodyProbeMax(64KB)，且必须是合法 JSON
	big := strings.Repeat("x", 100<<10)
	e.PUT(fmt.Sprintf("/api/ai/sessions/%d/messages", id)).
		WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"messages": []map[string]any{
				{"clientMsgId": "c1", "role": "assistant", "content": big},
			},
		}).Expect().Status(http.StatusOK)
}
