package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
)

func TestE2ERouteDiscoveryAndProbe(t *testing.T) {
	s := &Server{app: iris.New()}
	s.ConfigureE2EReadyProbe("probe-nonce", "run-1", "e2e")
	api := s.app.Party("/api")
	api.Get("/tasks", func(ctx iris.Context) { ctx.StatusCode(http.StatusNoContent) })
	api.Get("/tasks/{id:uint64}", func(ctx iris.Context) { ctx.StatusCode(http.StatusNoContent) })
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/__e2e/routes", nil)
	req.Header.Set(E2EReadyNonceHeader, "wrong")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("wrong nonce status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/__e2e/routes", nil)
	req.Header.Set(E2EReadyNonceHeader, "probe-nonce")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("routes status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var routes e2eRoutesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &routes); err != nil {
		t.Fatalf("decode routes: %v", err)
	}
	if routes.ProtocolVersion != E2EProbeVersion || routes.RouteSetHash == "" || len(routes.Routes) < 2 {
		t.Fatalf("routes payload = %+v", routes)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/__e2e/route-probe?method=GET&path=%2Fapi%2Ftasks%2F1", nil)
	req.Header.Set(E2EReadyNonceHeader, "probe-nonce")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("probe status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var probe e2eRouteProbeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &probe); err != nil {
		t.Fatalf("decode probe: %v", err)
	}
	if probe.MatchedPattern != "/api/tasks/{id:uint64}" || probe.RouteID == "" || probe.ProbeSignature == "" {
		t.Fatalf("probe payload = %+v", probe)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/__e2e/route-probe?method=GET&path=%2Fapi%2Fnope", nil)
	req.Header.Set(E2EReadyNonceHeader, "probe-nonce")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("nonmatching probe status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestE2EIdentityProbe(t *testing.T) {
	newServer := func(t *testing.T) *Server {
		t.Helper()
		s := &Server{app: iris.New(), cfg: config.DefaultConfig()}
		s.ConfigureE2EReadyProbe("probe-nonce", "run-1", "backend")
		s.ConfigureE2EIdentityContext(
			"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			"127.0.0.1:18080",
		)
		return s
	}

	// 守卫未配置时 identity 不注册（fail closed）
	s := newServer(t)
	app := s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/__e2e/identity", nil)
	req.Header.Set(E2EReadyNonceHeader, "probe-nonce")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("identity must not be served before guard configured: %s", rec.Body.String())
	}

	if err := s.ConfigureE2EInitGuard(1, true, "BROKEN", true); err == nil {
		t.Fatal("BROKEN state must be rejected")
	}
	if err := s.ConfigureE2EInitGuard(1, true, "OPEN", false); err == nil {
		t.Fatal("unpersisted state must be rejected")
	}

	s = newServer(t)
	if err := s.ConfigureE2EInitGuard(1, true, "OPEN", true); err != nil {
		t.Fatalf("configure guard: %v", err)
	}
	app = s.App()
	if err := app.Build(); err != nil {
		t.Fatalf("build app: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/__e2e/identity", nil)
	req.Header.Set(E2EReadyNonceHeader, "wrong")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("wrong nonce status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/__e2e/identity", nil)
	req.Header.Set(E2EReadyNonceHeader, "probe-nonce")
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("identity status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode identity: %v", err)
	}
	if _, hasNonce := raw["nonce"]; hasNonce {
		t.Fatal("identity response must not echo nonce")
	}
	var resp e2eIdentityResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode identity struct: %v", err)
	}
	if resp.IdentityProtocolVersion != E2EIdentityProtocol || resp.Service != E2EIdentityService {
		t.Fatalf("identity protocol/service = %+v", resp)
	}
	if resp.RunID != "run-1" || resp.PID != os.Getpid() || resp.ListenAddress != "127.0.0.1:18080" {
		t.Fatalf("identity runtime fields = %+v", resp)
	}
	if resp.ConfigSHA256 == "" || resp.DBPathSHA256 == "" {
		t.Fatalf("identity hashes missing: %+v", resp)
	}
	if _, err := time.Parse(time.RFC3339Nano, resp.StartedAt); err != nil {
		t.Fatalf("startedAt %q not RFC3339Nano: %v", resp.StartedAt, err)
	}
	if resp.InitGuardProtocolVersion != 1 || !resp.InitGuardEnabled || resp.InitEndpointState != "OPEN" || !resp.InitStatePersisted {
		t.Fatalf("identity guard fields = %+v", resp)
	}
	if len(raw) != 12 {
		t.Fatalf("identity response field count = %d, want 12: %v", len(raw), raw)
	}
}
