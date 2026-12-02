package server

// 分享访问次数口径：按「一次访问」计（X-Share-Visit 去重），
// 同一次访问里的重复请求不再累加，避免 maxAccessCount=1 时首屏就打不开。

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestHandler_ShareAccessCountedPerVisit(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	root := userTestRoot(staticDir, "org1", "alice")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "a.md"), []byte("# a"), 0644); err != nil {
		t.Fatal(err)
	}

	newShare := func(max int) string {
		return e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
			WithJSON(map[string]any{"resourcePath": "/docs/a.md", "maxAccessCount": max}).
			Expect().Status(http.StatusOK).
			JSON().Object().Value("data").Object().Value("token").String().Raw()
	}
	accessCount := func(token string) float64 {
		return e.GET("/api/share/"+token).WithHeader("X-Share-Visit", "visit-a").
			Expect().Status(http.StatusOK).
			JSON().Object().Value("data").Object().Value("accessCount").Number().Raw()
	}

	// max=1：同一次访问里重复请求（列表 + 内容）都成功，只计一次
	token := newShare(1)
	for i := 0; i < 3; i++ {
		e.GET("/api/share/"+token).WithHeader("X-Share-Visit", "visit-a").
			Expect().Status(http.StatusOK)
	}
	if got := accessCount(token); got != 1 {
		t.Fatalf("same visit should count once, got %v", got)
	}

	// 新的访问次数用尽 → 410
	e.GET("/api/share/"+token).WithHeader("X-Share-Visit", "visit-b").
		Expect().Status(http.StatusGone)

	// 被拒的新访问不会把 visit 标记留下：重试一次仍是 410（不是误判为已计）
	e.GET("/api/share/"+token).WithHeader("X-Share-Visit", "visit-b").
		Expect().Status(http.StatusGone)
}

func TestHandler_ShareEntryServesSPA(t *testing.T) {
	e, d, secret, staticDir := setupTestServer(t)
	tok := createUser(t, d, secret, "org1", "alice", "p")
	root := userTestRoot(staticDir, "org1", "alice")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "a.md"), []byte("# a"), 0644); err != nil {
		t.Fatal(err)
	}
	shareToken := e.POST("/api/share").WithHeader("Authorization", authHeader(tok)).
		WithJSON(map[string]any{"resourcePath": "/docs/a.md"}).
		Expect().Status(http.StatusOK).
		JSON().Object().Value("data").Object().Value("token").String().Raw()

	// 桌面与移动端分享入口都要返回 SPA 页面，而不是 401 鉴权 JSON
	for _, p := range []string{"/s/" + shareToken, "/m/s/" + shareToken} {
		e.GET(p).Expect().Status(http.StatusOK).Body().Contains("<!DOCTYPE html")
	}
}
