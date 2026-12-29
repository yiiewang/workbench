package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	irishttptest "github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/profile"
)

func TestActiveProfileDefaultGateway(t *testing.T) {
	var models []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		models = append(models, p["model"].(string))
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"ok"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()

	srv, d, secret, _ := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{
			{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"},
			{ID: "g2", BaseURL: upstream.URL, APIKey: "k", Model: "m2"},
		}
		cfg.AI.Chat.Default = "g1"
	})
	_, userID := createTestOrgUser(t, d)
	_, err := srv.profiles.Create(t.Context(), profile.Profile{ID: "p1", OrgID: 1, UserID: userID, Name: "dev", DefaultGateway: "g2"})
	require.NoError(t, err)
	_, err = srv.profiles.Activate(t.Context(), 1, userID, "p1")
	require.NoError(t, err)

	e := irishttptest.New(t, srv.App())
	auth := authHeader(GenerateToken(userID, secret, 30))
	e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"messages": []map[string]any{{"role": "user", "content": "hi"}}}).
		Expect().Status(http.StatusOK)
	require.Len(t, models, 1)
	assert.Equal(t, "m2", models[0], "active profile gateway applies when req.Gateway is empty")

	e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{"gateway": "g1", "messages": []map[string]any{{"role": "user", "content": "hi"}}}).
		Expect().Status(http.StatusOK)
	require.Len(t, models, 2)
	assert.Equal(t, "m1", models[1], "explicit gateway wins")
}
