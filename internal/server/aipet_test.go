package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// ---- 测试夹具 ----

type petThinkTestEnv struct {
	baseURL   string
	db        *db.DB
	dbPath    string
	secret    []byte
	authToken string
}

func setupPetThinkTestEnv(t *testing.T, mutate func(*config.Config)) *petThinkTestEnv {
	t.Helper()
	dbDir, err := os.MkdirTemp("", "wbpetdb")
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dbDir, "test.db")
	d, err := db.Open(dbPath)
	if err != nil {
		_ = os.RemoveAll(dbDir)
		t.Fatalf("open db: %v", err)
	}
	staticDir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = staticDir
	off := false
	cfg.AI.Chat.MemoryExtract = &off
	if mutate != nil {
		mutate(cfg)
	}
	secret := []byte("pet-think-test-secret")
	srv, err := New(d, cfg, secret, filepath.Join(t.TempDir(), "access.log"))
	if err != nil {
		_ = d.Close()
		_ = os.RemoveAll(dbDir)
		t.Fatalf("new server: %v", err)
	}
	app := srv.App()
	if err := app.Build(); err != nil {
		_ = d.Close()
		_ = os.RemoveAll(dbDir)
		t.Fatalf("iris build: %v", err)
	}
	ts := httptest.NewServer(app)
	t.Cleanup(func() {
		ts.Close()
		_ = d.Close()
		time.Sleep(10 * time.Millisecond)
		_ = os.RemoveAll(dbDir)
	})
	token := createUser(t, d, secret, "acme", "alice", "p")
	return &petThinkTestEnv{
		baseURL:   ts.URL,
		db:        d,
		dbPath:    dbPath,
		secret:    secret,
		authToken: token,
	}
}

func validPetThinkRequestMap() map[string]any {
	return map[string]any{
		"context": map[string]any{
			"version": 1,
			"character": map[string]any{
				"id":            "calico-cat",
				"label":         "三花小猫",
				"personalityId": "calico-cat",
			},
			"state": map[string]any{
				"behavior":   "idle",
				"mood":       "neutral",
				"emotion":    "calm",
				"idleBucket": 2,
				"zone":       "center",
			},
			"environment": map[string]any{
				"timeOfDay":     "morning",
				"pageVisible":   true,
				"roam":          true,
				"reducedMotion": false,
			},
			"interaction": map[string]any{
				"lastEvent":   "click",
				"countBucket": 1,
			},
		},
		"personality": map[string]any{
			"id":      "calico-cat",
			"name":    "三花小猫",
			"summary": "安静、好奇、亲近人的 Q 版三花小猫；喜欢安静观察和轻量活动，不频繁打扰用户。",
			"traits": map[string]any{
				"curiosity": 0.72,
				"energy":    0.45,
				"affection": 0.78,
				"calmness":  0.65,
			},
		},
	}
}

func petTestJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func validPetThinkBody(t *testing.T) []byte {
	t.Helper()
	return petTestJSON(t, validPetThinkRequestMap())
}

func validPetIntentJSON(action string) string {
	return fmt.Sprintf(`{"action":%q,"reason":"想安静地观察周围","priority":"normal","duration":2000,"interruptible":true}`, action)
}

func petSSEBody(content, finishReason string) string {
	chunk := map[string]any{
		"choices": []any{
			map[string]any{
				"delta":         map[string]any{"content": content},
				"finish_reason": finishReason,
			},
		},
	}
	b, _ := json.Marshal(chunk)
	return "data: " + string(b) + "\n\n" +
		`data: {"choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}` + "\n\n" +
		"data: [DONE]\n\n"
}

type petThinkHTTPResponse struct {
	httpStatus int
	code       float64
	msg        string
	raw        string
	env        map[string]any
}

func doPetThinkRequest(t *testing.T, baseURL, token string, body []byte, extraHeaders map[string]string) petThinkHTTPResponse {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/pet/think", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /api/pet/think: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	_ = json.Unmarshal(raw, &env)
	out := petThinkHTTPResponse{httpStatus: resp.StatusCode, raw: string(raw), env: env}
	if env != nil {
		if v, ok := env["code"].(float64); ok {
			out.code = v
		}
		if v, ok := env["msg"].(string); ok {
			out.msg = v
		}
	}
	return out
}

// petDBRowCounts 直接只读打开 SQLite，统计所有禁止写入表/隔离确认表的行数。
func petDBRowCounts(t *testing.T, dbPath string) map[string]int {
	t.Helper()
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite for counts: %v", err)
	}
	defer conn.Close()
	tables := []string{
		"audit_logs",
		"ai_runs",
		"ai_sessions",
		"ai_session_messages",
		"memories",
		"mail_logs",
		"notify_log",
		"inbox_messages",
	}
	counts := make(map[string]int, len(tables))
	for _, table := range tables {
		var n int
		if err := conn.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		counts[table] = n
	}
	var petMemoriesTables int
	if err := conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='pet_memories'").Scan(&petMemoriesTables); err != nil {
		t.Fatalf("check pet_memories table: %v", err)
	}
	counts["pet_memories_table_exists"] = petMemoriesTables
	return counts
}

func assertPetDBUnchanged(t *testing.T, before, after map[string]int) {
	t.Helper()
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("DB table/state %q changed: before=%d after=%d", k, v, after[k])
		}
	}
}

func petUpstreamConfig(baseURL, apiKey string) func(*config.Config) {
	return func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{
			ID:      "pet-test-gw",
			BaseURL: baseURL,
			APIKey:  apiKey,
			Model:   "pet-test-model",
		}}
		cfg.AI.Chat.Default = "pet-test-gw"
		cfg.AI.Chat.Tools = true // 即使全局 tools=true，桌宠接口也不能带 tools
	}
}

// ---- 后端接口集成测试 ----

func TestPetThinkSuccessAndIsolation(t *testing.T) {
	var mu sync.Mutex
	var upstreamCalls int
	var capturedPayload map[string]any
	var capturedAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		upstreamCalls++
		capturedAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&capturedPayload)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("look"), "stop"))
	}))
	defer upstream.Close()

	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "super-secret-api-key"))
	before := petDBRowCounts(t, env.dbPath)

	res := doPetThinkRequest(t, env.baseURL, env.authToken, validPetThinkBody(t), map[string]string{"X-Org-Id": "1"})
	if res.httpStatus != http.StatusOK || res.code != 0 {
		t.Fatalf("expected HTTP 200 code 0, got status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
	}
	data, _ := res.env["data"].(map[string]any)
	intent, _ := data["intent"].(map[string]any)
	if intent == nil {
		t.Fatalf("missing data.intent in response: %s", res.raw)
	}
	if intent["action"] != "look" || intent["priority"] != "normal" ||
		intent["duration"] != float64(2000) || intent["interruptible"] != true || intent["reason"] != "想安静地观察周围" {
		t.Fatalf("unexpected intent: %#v", intent)
	}
	if strings.Contains(res.raw, "super-secret-api-key") {
		t.Fatalf("API key leaked in response")
	}

	mu.Lock()
	calls := upstreamCalls
	payload := capturedPayload
	auth := capturedAuth
	mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected 1 upstream call, got %d", calls)
	}
	if auth != "Bearer super-secret-api-key" {
		t.Fatalf("unexpected upstream authorization header: %q", auth)
	}
	// 上游请求边界：固定 system+user 两条消息、无 tools/RAG/记忆/思考注入
	if payload["model"] != "pet-test-model" || payload["stream"] != true {
		t.Fatalf("unexpected upstream model/stream: %#v", payload)
	}
	if payload["reasoning_effort"] != "none" {
		t.Fatalf("reasoning_effort must be none to keep pet think within 4s, got %#v", payload["reasoning_effort"])
	}
	for _, forbidden := range []string{"tools", "tool_choice", "response_format", "chat_template_kwargs", "_thinking", "memory", "rag"} {
		if _, exists := payload[forbidden]; exists {
			t.Fatalf("upstream payload must not contain %q: %#v", forbidden, payload)
		}
	}
	messages, ok := payload["messages"].([]any)
	if !ok || len(messages) != 2 {
		t.Fatalf("expected 2 fixed messages, got %#v", payload["messages"])
	}
	sys, _ := messages[0].(map[string]any)
	usr, _ := messages[1].(map[string]any)
	if sys["role"] != "system" || usr["role"] != "user" {
		t.Fatalf("unexpected message roles: %#v", messages)
	}
	sysContent, _ := sys["content"].(string)
	usrContent, _ := usr["content"].(string)
	for _, want := range []string{"idle", "look", "walk", "run", "sit", "groom", "stretch", "paw", "jump", "sleep", "drag", "thrown", "touch", "puff", "pounce"} {
		if !strings.Contains(sysContent, want) {
			t.Fatalf("system prompt missing allowed/forbidden action %q", want)
		}
	}
	if !strings.Contains(usrContent, `"id":"calico-cat"`) || !strings.Contains(usrContent, `"summary"`) {
		t.Fatalf("user prompt missing whitelisted context/personality: %s", usrContent)
	}
	if payload["max_tokens"] != float64(petThinkMaxOutputTokens) {
		t.Fatalf("unexpected max_tokens: %#v", payload["max_tokens"])
	}

	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
	if after["pet_memories_table_exists"] != 0 {
		t.Fatalf("pet_memories table must not be created")
	}
}

func TestPetThinkUnauthenticated(t *testing.T) {
	var upstreamCalls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("look"), "stop"))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))
	before := petDBRowCounts(t, env.dbPath)

	for name, token := range map[string]string{
		"no_token":    "",
		"invalid_tok": "invalid-token",
	} {
		t.Run(name, func(t *testing.T) {
			res := doPetThinkRequest(t, env.baseURL, token, validPetThinkBody(t), nil)
			if res.httpStatus != http.StatusUnauthorized || res.code == 0 {
				t.Fatalf("expected 401 error, got status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
			}
			if strings.Contains(res.raw, "secret-key") {
				t.Fatalf("secret leaked")
			}
		})
	}
	if upstreamCalls != 0 {
		t.Fatalf("unauthenticated requests must not call upstream, got %d calls", upstreamCalls)
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
}

func TestPetThinkInvalidInputRequests(t *testing.T) {
	var upstreamCalls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("look"), "stop"))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))

	mutateReq := func(fn func(m map[string]any)) []byte {
		m := validPetThinkRequestMap()
		fn(m)
		return petTestJSON(t, m)
	}
	ctxOf := func(m map[string]any) map[string]any { return m["context"].(map[string]any) }
	stateOf := func(m map[string]any) map[string]any { return ctxOf(m)["state"].(map[string]any) }
	envOf := func(m map[string]any) map[string]any { return ctxOf(m)["environment"].(map[string]any) }
	personalityOf := func(m map[string]any) map[string]any { return m["personality"].(map[string]any) }
	traitsOf := func(m map[string]any) map[string]any { return personalityOf(m)["traits"].(map[string]any) }
	characterOf := func(m map[string]any) map[string]any { return ctxOf(m)["character"].(map[string]any) }

	oversized := append(validPetThinkBody(t), bytes.Repeat([]byte(" "), petThinkMaxBodyBytes+1-len(validPetThinkBody(t)))...)
	cases := []struct {
		name       string
		body       []byte
		wantStatus int
	}{
		{"invalid_json", []byte(`{"context":`), http.StatusBadRequest},
		{"empty_body", []byte("   "), http.StatusBadRequest},
		{"missing_context", mutateReq(func(m map[string]any) { delete(m, "context") }), http.StatusBadRequest},
		{"missing_personality", mutateReq(func(m map[string]any) { delete(m, "personality") }), http.StatusBadRequest},
		{"unknown_top_field", mutateReq(func(m map[string]any) { m["messages"] = []any{map[string]any{"role": "user", "content": "hi"}} }), http.StatusBadRequest},
		{"unknown_nested_field", mutateReq(func(m map[string]any) { ctxOf(m)["extra"] = 1 }), http.StatusBadRequest},
		{"bad_version", mutateReq(func(m map[string]any) { ctxOf(m)["version"] = 2 }), http.StatusBadRequest},
		{"empty_character_id", mutateReq(func(m map[string]any) { characterOf(m)["id"] = "" }), http.StatusBadRequest},
		{"bad_emotion", mutateReq(func(m map[string]any) { stateOf(m)["emotion"] = "angry" }), http.StatusBadRequest},
		{"bad_zone", mutateReq(func(m map[string]any) { stateOf(m)["zone"] = "top" }), http.StatusBadRequest},
		{"idle_bucket_out_of_range", mutateReq(func(m map[string]any) { stateOf(m)["idleBucket"] = 100 }), http.StatusBadRequest},
		{"bad_behavior", mutateReq(func(m map[string]any) { stateOf(m)["behavior"] = "fly" }), http.StatusBadRequest},
		{"missing_roam", mutateReq(func(m map[string]any) { delete(envOf(m), "roam") }), http.StatusBadRequest},
		{"bad_trait_range", mutateReq(func(m map[string]any) { traitsOf(m)["curiosity"] = 1.5 }), http.StatusBadRequest},
		{"missing_traits", mutateReq(func(m map[string]any) { delete(personalityOf(m), "traits") }), http.StatusBadRequest},
		{"oversized_body", oversized, http.StatusRequestEntityTooLarge},
	}
	// 每个非法输入子用例使用独立测试用户，避免 10 次/分钟用户限流干扰“非法请求不调用上游”的断言；
	// 限流行为本身由 TestPetThinkRateLimit* 专项验证。
	tokens := make([]string, len(cases))
	for i := range cases {
		tokens[i] = createUser(t, env.db, env.secret, "acme", fmt.Sprintf("pet-in-%d", i), "p")
	}
	before := petDBRowCounts(t, env.dbPath)
	for idx, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := doPetThinkRequest(t, env.baseURL, tokens[idx], tc.body, nil)
			if res.httpStatus != tc.wantStatus || res.code == 0 {
				t.Fatalf("expected status=%d non-zero code, got status=%d code=%v raw=%s", tc.wantStatus, res.httpStatus, res.code, res.raw)
			}
			if strings.Contains(res.raw, "secret-key") || strings.Contains(res.raw, "calico-cat") {
				t.Fatalf("invalid response must not echo input/secret: %s", res.raw)
			}
		})
	}
	if upstreamCalls != 0 {
		t.Fatalf("invalid requests must not call upstream, got %d calls", upstreamCalls)
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
}

func TestPetThinkInvalidAIOutput(t *testing.T) {
	var mu sync.Mutex
	content := ""
	finish := "stop"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		c, f := content, finish
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(c, f))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))

	cases := []struct {
		name    string
		content string
		finish  string
		want    float64
	}{
		{"invalid_json", `{"action":`, "stop", CodeAIInvalidOutput},
		{"not_object", `["look"]`, "stop", CodeAIInvalidOutput},
		{"forbidden_sleep", validPetIntentJSON("sleep"), "stop", CodeAIInvalidOutput},
		{"forbidden_drag", validPetIntentJSON("drag"), "stop", CodeAIInvalidOutput},
		{"forbidden_thrown", validPetIntentJSON("thrown"), "stop", CodeAIInvalidOutput},
		{"forbidden_touch", validPetIntentJSON("touch"), "stop", CodeAIInvalidOutput},
		{"forbidden_puff", validPetIntentJSON("puff"), "stop", CodeAIInvalidOutput},
		{"forbidden_pounce", validPetIntentJSON("pounce"), "stop", CodeAIInvalidOutput},
		{"unknown_action", validPetIntentJSON("fly"), "stop", CodeAIInvalidOutput},
		{"missing_field", `{"action":"look","reason":"x","priority":"normal","duration":2000}`, "stop", CodeAIInvalidOutput},
		{"unknown_field", `{"action":"look","reason":"x","priority":"normal","duration":2000,"interruptible":true,"extra":1}`, "stop", CodeAIInvalidOutput},
		{"bad_duration_range", `{"action":"look","reason":"x","priority":"normal","duration":10001,"interruptible":true}`, "stop", CodeAIInvalidOutput},
		{"bad_duration_fraction", `{"action":"look","reason":"x","priority":"normal","duration":2000.5,"interruptible":true}`, "stop", CodeAIInvalidOutput},
		{"bad_duration_type", `{"action":"look","reason":"x","priority":"normal","duration":"2000","interruptible":true}`, "stop", CodeAIInvalidOutput},
		{"bad_priority", `{"action":"look","reason":"x","priority":"urgent","duration":2000,"interruptible":true}`, "stop", CodeAIInvalidOutput},
		{"empty_reason", `{"action":"look","reason":"  ","priority":"normal","duration":2000,"interruptible":true}`, "stop", CodeAIInvalidOutput},
		{"truncated_finish", validPetIntentJSON("look"), "length", CodeAIInvalidOutput},
	}
	tokens := make([]string, len(cases))
	for i := range cases {
		tokens[i] = createUser(t, env.db, env.secret, "acme", fmt.Sprintf("pet-out-%d", i), "p")
	}
	before := petDBRowCounts(t, env.dbPath)
	for idx, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			content, finish = tc.content, tc.finish
			mu.Unlock()
			res := doPetThinkRequest(t, env.baseURL, tokens[idx], validPetThinkBody(t), nil)
			if res.httpStatus != http.StatusBadGateway || res.code != tc.want {
				t.Fatalf("expected 502 code %.0f, got status=%d code=%v raw=%s", tc.want, res.httpStatus, res.code, res.raw)
			}
			if strings.Contains(res.raw, "secret-key") || strings.Contains(res.raw, "想安静地观察") || strings.Contains(res.raw, tc.content) {
				t.Fatalf("error response leaked model/upstream content: %s", res.raw)
			}
		})
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
}

func TestParsePetThinkIntentStrictSchema(t *testing.T) {
	for _, action := range []string{"idle", "look", "walk", "run", "sit", "groom", "stretch", "paw", "jump"} {
		got, err := parsePetThinkIntent(validPetIntentJSON(action))
		if err != nil {
			t.Fatalf("allowed action %q rejected: %v", action, err)
		}
		if got.Action != action || got.Reason != "想安静地观察周围" || got.Priority != "normal" ||
			got.Duration != 2000 || got.Interruptible != true {
			t.Fatalf("unexpected parsed intent for %q: %#v", action, got)
		}
	}
	for _, action := range []string{"sleep", "drag", "thrown", "touch", "puff", "pounce"} {
		if _, err := parsePetThinkIntent(validPetIntentJSON(action)); err == nil {
			t.Fatalf("forbidden action %q accepted", action)
		}
	}
	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"markdown_fenced", "```json\n" + validPetIntentJSON("look") + "\n```"},
		{"trailing_text", validPetIntentJSON("look") + " ok"},
		{"missing_field", `{"action":"look","reason":"x","priority":"normal","duration":2000}`},
		{"null_field", `{"action":"look","reason":"x","priority":"normal","duration":null,"interruptible":true}`},
		{"unknown_field", `{"action":"look","reason":"x","priority":"normal","duration":2000,"interruptible":true,"extra":true}`},
		{"duration_low", `{"action":"look","reason":"x","priority":"normal","duration":399,"interruptible":true}`},
		{"duration_high", `{"action":"look","reason":"x","priority":"normal","duration":10001,"interruptible":true}`},
		{"duration_fraction", `{"action":"look","reason":"x","priority":"normal","duration":2000.5,"interruptible":true}`},
		{"bad_priority", `{"action":"look","reason":"x","priority":"urgent","duration":2000,"interruptible":true}`},
		{"reason_empty", `{"action":"look","reason":"","priority":"normal","duration":2000,"interruptible":true}`},
		{"reason_too_long", fmt.Sprintf(`{"action":"look","reason":%q,"priority":"normal","duration":2000,"interruptible":true}`, strings.Repeat("长", petThinkMaxReasonRunes+1))},
		{"interruptible_not_bool", `{"action":"look","reason":"x","priority":"normal","duration":2000,"interruptible":"true"}`},
		{"too_large", `{"action":"look",` + strings.Repeat(" ", petThinkMaxResponseRunes+1) + `"reason":"x","priority":"normal","duration":2000,"interruptible":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parsePetThinkIntent(tc.raw); err == nil {
				t.Fatalf("expected reject for %s", tc.name)
			}
		})
	}
	// 合法边界
	for _, raw := range []string{
		`{"action":"idle","reason":"x","priority":"low","duration":400,"interruptible":false}`,
		`{"action":"jump","reason":"x","priority":"high","duration":10000,"interruptible":true}`,
	} {
		if _, err := parsePetThinkIntent(raw); err != nil {
			t.Fatalf("valid boundary rejected: %v (%s)", err, raw)
		}
	}
}

func TestPetThinkGatewayNotConfiguredAndUpstreamError(t *testing.T) {
	body := validPetThinkBody(t)

	t.Run("not_configured", func(t *testing.T) {
		env := setupPetThinkTestEnv(t, func(cfg *config.Config) {
			cfg.AI.Chat.Gateways = nil
		})
		before := petDBRowCounts(t, env.dbPath)
		res := doPetThinkRequest(t, env.baseURL, env.authToken, body, nil)
		if res.httpStatus != http.StatusServiceUnavailable || res.code != CodeAINotConfigured {
			t.Fatalf("expected 503 code 50301, got status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
		}
		after := petDBRowCounts(t, env.dbPath)
		assertPetDBUnchanged(t, before, after)
	})

	t.Run("upstream_error_no_leak", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "UPSTREAM_SECRET_BODY", http.StatusInternalServerError)
		}))
		defer upstream.Close()
		env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "super-secret-api-key"))
		before := petDBRowCounts(t, env.dbPath)
		res := doPetThinkRequest(t, env.baseURL, env.authToken, body, nil)
		if res.httpStatus != http.StatusBadGateway || res.code != CodeAIUpstreamError {
			t.Fatalf("expected 502 code 50201, got status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
		}
		for _, secret := range []string{"UPSTREAM_SECRET_BODY", "super-secret-api-key"} {
			if strings.Contains(res.raw, secret) {
				t.Fatalf("error response leaked %q: %s", secret, res.raw)
			}
		}
		after := petDBRowCounts(t, env.dbPath)
		assertPetDBUnchanged(t, before, after)
	})
}

func TestPetThinkTimeout(t *testing.T) {
	oldTimeout := petThinkUpstreamTimeout
	petThinkUpstreamTimeout = 120 * time.Millisecond
	defer func() { petThinkUpstreamTimeout = oldTimeout }()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("look"), "stop"))
		}
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))
	before := petDBRowCounts(t, env.dbPath)

	start := time.Now()
	res := doPetThinkRequest(t, env.baseURL, env.authToken, validPetThinkBody(t), nil)
	elapsed := time.Since(start)
	if res.httpStatus != http.StatusGatewayTimeout || res.code != CodeAIUpstreamTimeout {
		t.Fatalf("expected 504 code 50401, got status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("timeout response took too long: %v", elapsed)
	}
	if strings.Contains(res.raw, "secret-key") {
		t.Fatalf("secret leaked")
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
}

func TestShouldAuditHTTPExcludesPetThink(t *testing.T) {
	if shouldAuditHTTP(http.MethodPost, "/api/pet/think") {
		t.Fatalf("/api/pet/think must be excluded from business audit")
	}
	if shouldAuditHTTP(http.MethodPost, "/api/ai/chat") {
		t.Fatalf("/api/ai/chat exclusion must remain intact")
	}
	if !shouldAuditHTTP(http.MethodPost, "/api/tasks/1") {
		t.Fatalf("other write routes audit behavior must remain intact")
	}
}

// 确保测试用 DB 在 handler 请求期间没有发生任何隐式写事务（额外防回归检查）。
func TestPetThinkNoSQLiteWriteTransaction(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("sit"), "stop"))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))
	before := petDBRowCounts(t, env.dbPath)
	res := doPetThinkRequest(t, env.baseURL, env.authToken, validPetThinkBody(t), nil)
	if res.httpStatus != http.StatusOK {
		t.Fatalf("unexpected failure: status=%d raw=%s", res.httpStatus, res.raw)
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
	// 额外验证 audit 查询接口返回空（当前用户无记录）
	logs, err := env.db.ListAuditLogs(context.Background(), 1, 1, true, "", "", "", 50)
	if err != nil {
		t.Fatalf("ListAuditLogs: %v", err)
	}
	if len(logs) != 0 {
		t.Fatalf("expected zero audit logs, got %d", len(logs))
	}
	runs, err := env.db.ListAIRuns(context.Background(), 1, 1, 50)
	if err != nil {
		t.Fatalf("ListAIRuns: %v", err)
	}
	if len(runs) != 0 {
		t.Fatalf("expected zero ai_runs, got %d", len(runs))
	}
	sessions, err := env.db.ListAISessions(context.Background(), 1, 1, 50)
	if err != nil {
		t.Fatalf("ListAISessions: %v", err)
	}
	if len(sessions) != 0 {
		t.Fatalf("expected zero ai_sessions, got %d", len(sessions))
	}
	n, err := env.db.CountMemories(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("CountMemories: %v", err)
	}
	if n != 0 {
		t.Fatalf("expected zero memories, got %d", n)
	}
}

func TestPetThinkDefaultTimeoutIsFourSeconds(t *testing.T) {
	if petThinkDefaultUpstreamTimeout != 4*time.Second {
		t.Fatalf("default upstream timeout must be 4s, got %v", petThinkDefaultUpstreamTimeout)
	}
	if petThinkUpstreamTimeout != petThinkDefaultUpstreamTimeout {
		t.Fatalf("current upstream timeout must default to 4s, got %v", petThinkUpstreamTimeout)
	}
}

func TestPetThinkRateLimiterUnit(t *testing.T) {
	var limiter petThinkRateLimiter
	t0 := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	for i := 0; i < petThinkRateLimitMax; i++ {
		if !limiter.allow(1001, t0.Add(time.Duration(i)*time.Millisecond)) {
			t.Fatalf("request %d should be allowed within limit", i+1)
		}
	}
	if limiter.allow(1001, t0) {
		t.Fatalf("request above limit must be rejected")
	}
	if !limiter.allow(1002, t0) {
		t.Fatalf("different user must have an independent quota")
	}
	if limiter.allow(1001, t0.Add(petThinkRateLimitWindow-time.Millisecond)) {
		t.Fatalf("request before window reset must be rejected")
	}
	if !limiter.allow(1001, t0.Add(petThinkRateLimitWindow)) {
		t.Fatalf("request after window reset must be allowed")
	}
}

func TestPetThinkRateLimitNormalRequests(t *testing.T) {
	var upstreamCalls int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&upstreamCalls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("look"), "stop"))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))
	before := petDBRowCounts(t, env.dbPath)
	body := validPetThinkBody(t)
	for i := 0; i < 3; i++ {
		res := doPetThinkRequest(t, env.baseURL, env.authToken, body, nil)
		if res.httpStatus != http.StatusOK || res.code != 0 {
			t.Fatalf("normal request #%d failed: status=%d code=%v raw=%s", i+1, res.httpStatus, res.code, res.raw)
		}
	}
	if got := atomic.LoadInt32(&upstreamCalls); got != 3 {
		t.Fatalf("expected 3 upstream calls, got %d", got)
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)
}

type petThinkRawResult struct {
	httpStatus int
	code       float64
	raw        string
	err        error
}

func postPetThinkRaw(baseURL, token string, body []byte) petThinkRawResult {
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/pet/think", bytes.NewReader(body))
	if err != nil {
		return petThinkRawResult{err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return petThinkRawResult{err: err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return petThinkRawResult{err: err}
	}
	out := petThinkRawResult{httpStatus: resp.StatusCode, raw: string(raw)}
	var env map[string]any
	if json.Unmarshal(raw, &env) == nil {
		if v, ok := env["code"].(float64); ok {
			out.code = v
		}
	}
	return out
}

func TestPetThinkRateLimitHighFrequencyConcurrentAndPerUser(t *testing.T) {
	var upstreamCalls int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&upstreamCalls, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, petSSEBody(validPetIntentJSON("sit"), "stop"))
	}))
	defer upstream.Close()
	env := setupPetThinkTestEnv(t, petUpstreamConfig(upstream.URL, "secret-key"))
	bobToken := createUser(t, env.db, env.secret, "acme", "bob-rate-limit", "p")
	before := petDBRowCounts(t, env.dbPath)
	body := validPetThinkBody(t)

	const total = 16
	results := make(chan petThinkRawResult, total)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- postPetThinkRaw(env.baseURL, env.authToken, body)
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	allowed, limited := 0, 0
	for res := range results {
		if res.err != nil {
			t.Fatalf("concurrent request error: %v", res.err)
		}
		switch res.httpStatus {
		case http.StatusOK:
			if res.code != 0 {
				t.Fatalf("allowed request returned non-zero code: %v raw=%s", res.code, res.raw)
			}
			allowed++
		case http.StatusTooManyRequests:
			if res.code != CodeTooManyRequests {
				t.Fatalf("rate limited response code=%v raw=%s", res.code, res.raw)
			}
			if strings.Contains(res.raw, "secret-key") || strings.Contains(res.raw, "calico-cat") {
				t.Fatalf("rate limit response leaked sensitive content: %s", res.raw)
			}
			limited++
		default:
			t.Fatalf("unexpected concurrent status=%d code=%v raw=%s", res.httpStatus, res.code, res.raw)
		}
	}
	if allowed != petThinkRateLimitMax || limited != total-petThinkRateLimitMax {
		t.Fatalf("expected allowed=%d limited=%d, got allowed=%d limited=%d", petThinkRateLimitMax, total-petThinkRateLimitMax, allowed, limited)
	}
	if got := atomic.LoadInt32(&upstreamCalls); got != petThinkRateLimitMax {
		t.Fatalf("rate-limited requests must not reach upstream; expected %d upstream calls, got %d", petThinkRateLimitMax, got)
	}
	after := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after)

	// 不同用户独立配额：alice 被限流期间 bob 仍可正常请求
	bobRes := doPetThinkRequest(t, env.baseURL, bobToken, body, nil)
	if bobRes.httpStatus != http.StatusOK || bobRes.code != 0 {
		t.Fatalf("another user should have independent quota: status=%d code=%v raw=%s", bobRes.httpStatus, bobRes.code, bobRes.raw)
	}
	if got := atomic.LoadInt32(&upstreamCalls); got != petThinkRateLimitMax+1 {
		t.Fatalf("expected 11 upstream calls after bob request, got %d", got)
	}
	after2 := petDBRowCounts(t, env.dbPath)
	assertPetDBUnchanged(t, before, after2)
}
