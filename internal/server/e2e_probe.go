package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	iriscontext "github.com/kataras/iris/v12/context"
)

// e2eRouteSource 只需只读路由表，ctx.Application() 与 *iris.Application 均满足。
type e2eRouteSource interface {
	GetRoutesReadOnly() []iriscontext.RouteReadOnly
}

// E2E 只读探针协议常量。探针只证明“这个 HTTP 服务是当前受控实例”，
// 不携带秘密、不回显 nonce、不访问业务 DB、不执行任何业务 handler。
const (
	E2EReadyNonceHeader     = "X-E2E-Nonce"
	E2EProbeVersion         = 1
	E2EIdentityProtocol     = 2
	E2EIdentityService      = "workbench-e2e-identity"
	E2EInitGuardProtocol    = 1
	e2eInitGuardStateOpen   = "OPEN"
	e2eInitGuardStateInit   = "INITIALIZING"
	e2eInitGuardStateClosed = "CLOSED"
)

type e2eProbeConfig struct {
	ProtocolVersion int
	Nonce           string
	RunID           string
	Role            string
	StartToken      string
	PID             int
	ListenAddress   string
	ConfigSHA256    string
	DBPathSHA256    string
	StartedAt       time.Time
	// init guard 运行时能力字段：只有真实守卫初始化完成后才会被填充；
	// 未填充时 identity 端点不注册（fail closed），不得从配置回显。
	InitGuardConfigured  bool
	InitGuardProtocolVer int
	InitGuardEnabled     bool
	InitEndpointState    string
	InitStatePersisted   bool
}

type e2eRoute struct {
	Method      string `json:"method"`
	PathPattern string `json:"pathPattern"`
	RouteID     string `json:"routeID"`
}

type e2eRoutesResponse struct {
	ProtocolVersion int        `json:"protocolVersion"`
	RouteSetHash    string     `json:"routeSetHash"`
	Routes          []e2eRoute `json:"routes"`
}

type e2eRouteProbeResponse struct {
	ProtocolVersion int    `json:"protocolVersion"`
	Method          string `json:"method"`
	Path            string `json:"path"`
	MatchedPattern  string `json:"matchedPattern"`
	RouteID         string `json:"routeID"`
	ProbeSignature  string `json:"probeSignature"`
}

func (s *Server) setE2EProbeConfig(cfg e2eProbeConfig) {
	s.e2eProbe = cfg
}

// ConfigureE2EReadyProbe enables the E2E-only read-only route discovery/probe endpoints.
func (s *Server) ConfigureE2EReadyProbe(nonce, runID, role string) {
	s.setE2EProbeConfig(e2eProbeConfig{Nonce: nonce, RunID: runID, Role: role, ProtocolVersion: E2EProbeVersion})
}

// ConfigureE2EIdentityContext 填充 identity 端点的运行时上下文（由 main 从同一份
// config 原始字节与正在监听的地址计算）。不包含 init guard 能力字段。
func (s *Server) ConfigureE2EIdentityContext(configSHA256, dbPathSHA256, listenAddress string) {
	s.e2eProbe.ConfigSHA256 = configSHA256
	s.e2eProbe.DBPathSHA256 = dbPathSHA256
	s.e2eProbe.ListenAddress = listenAddress
	s.e2eProbe.PID = os.Getpid()
	s.e2eProbe.StartedAt = time.Now().UTC()
}

// ConfigureE2EInitGuard 设置真实初始化守卫的运行时能力快照；只有守卫已实际初始化并
// 校验收据后才允许调用。state 仅暴露 OPEN/INITIALIZING/CLOSED；BROKEN 不提供 HTTP/identity。
func (s *Server) ConfigureE2EInitGuard(protocolVersion int, enabled bool, state string, persisted bool) error {
	if !enabled {
		return fmt.Errorf("e2e init guard must be enabled")
	}
	if protocolVersion != E2EInitGuardProtocol {
		return fmt.Errorf("unsupported e2e init guard protocol %d", protocolVersion)
	}
	if state != e2eInitGuardStateOpen && state != e2eInitGuardStateInit && state != e2eInitGuardStateClosed {
		return fmt.Errorf("invalid e2e init guard state %q", state)
	}
	if !persisted {
		return fmt.Errorf("e2e init guard state must be persisted")
	}
	s.e2eProbe.InitGuardConfigured = true
	s.e2eProbe.InitGuardProtocolVer = protocolVersion
	s.e2eProbe.InitGuardEnabled = enabled
	s.e2eProbe.InitStatePersisted = persisted
	s.e2eInitGuardMu.Lock()
	s.e2eInitGuardEnabled = true
	s.e2eInitGuardState = state
	s.e2eInitBroken = false
	s.e2eInitGuardMu.Unlock()
	return nil
}

type e2eIdentityResponse struct {
	IdentityProtocolVersion  int    `json:"identityProtocolVersion"`
	Service                  string `json:"service"`
	RunID                    string `json:"runId"`
	PID                      int    `json:"pid"`
	ListenAddress            string `json:"listenAddress"`
	ConfigSHA256             string `json:"configSha256"`
	DBPathSHA256             string `json:"dbPathHash"`
	StartedAt                string `json:"startedAt"`
	InitGuardProtocolVersion int    `json:"initGuardProtocolVersion"`
	InitGuardEnabled         bool   `json:"initGuardEnabled"`
	InitEndpointState        string `json:"initEndpointState"`
	InitStatePersisted       bool   `json:"initStatePersisted"`
}

func (s *Server) e2eIdentityEnabled() bool {
	enabled, state, broken := s.e2eGuardSnapshot()
	if !enabled || broken {
		return false
	}
	switch state {
	case e2eInitGuardStateOpen, e2eInitGuardStateInit, e2eInitGuardStateClosed:
	default:
		return false
	}
	return s.e2eProbeEnabled() && s.e2eProbe.InitGuardConfigured &&
		s.e2eProbe.PID > 0 && s.e2eProbe.ListenAddress != "" &&
		s.e2eProbe.ConfigSHA256 != "" && s.e2eProbe.DBPathSHA256 != "" &&
		!s.e2eProbe.StartedAt.IsZero()
}

func (s *Server) handleE2EIdentity(ctx iris.Context) {
	if !s.requireE2ENonce(ctx) {
		return
	}
	enabled, state, broken := s.e2eGuardSnapshot()
	if !enabled || broken {
		ctx.StatusCode(http.StatusNotFound)
		return
	}
	ctx.JSON(e2eIdentityResponse{
		IdentityProtocolVersion:  E2EIdentityProtocol,
		Service:                  E2EIdentityService,
		RunID:                    s.e2eProbe.RunID,
		PID:                      s.e2eProbe.PID,
		ListenAddress:            s.e2eProbe.ListenAddress,
		ConfigSHA256:             s.e2eProbe.ConfigSHA256,
		DBPathSHA256:             s.e2eProbe.DBPathSHA256,
		StartedAt:                s.e2eProbe.StartedAt.Format(time.RFC3339Nano),
		InitGuardProtocolVersion: s.e2eProbe.InitGuardProtocolVer,
		InitGuardEnabled:         enabled,
		InitEndpointState:        state,
		InitStatePersisted:       s.e2eProbe.InitStatePersisted,
	})
}

func (s *Server) e2eProbeEnabled() bool {
	return s.e2eProbe.Nonce != ""
}

func (s *Server) e2eNonceValid(ctx iris.Context) bool {
	if !s.e2eProbeEnabled() {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(ctx.GetHeader(E2EReadyNonceHeader)), []byte(s.e2eProbe.Nonce)) == 1
}

func (s *Server) requireE2ENonce(ctx iris.Context) bool {
	if !s.e2eNonceValid(ctx) {
		ctx.StatusCode(http.StatusNotFound)
		ctx.StopExecution()
		return false
	}
	return true
}

func routeID(method, pathPattern, handler string) string {
	sum := sha256.Sum256([]byte(method + "\n" + pathPattern + "\n" + handler))
	return hex.EncodeToString(sum[:16])
}

func (s *Server) e2eRoutes(app e2eRouteSource) (e2eRoutesResponse, error) {
	if app == nil {
		return e2eRoutesResponse{}, fmt.Errorf("iris app is nil")
	}
	routes := make([]e2eRoute, 0)
	for _, route := range app.GetRoutesReadOnly() {
		if route == nil || !route.IsOnline() {
			continue
		}
		pathPattern := route.Path()
		if !strings.HasPrefix(pathPattern, "/api") {
			continue
		}
		method := strings.ToUpper(route.Method())
		id := routeID(method, pathPattern, route.MainHandlerName())
		routes = append(routes, e2eRoute{Method: method, PathPattern: pathPattern, RouteID: id})
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Method != routes[j].Method {
			return routes[i].Method < routes[j].Method
		}
		if routes[i].PathPattern != routes[j].PathPattern {
			return routes[i].PathPattern < routes[j].PathPattern
		}
		return routes[i].RouteID < routes[j].RouteID
	})
	payload, err := json.Marshal(routes)
	if err != nil {
		return e2eRoutesResponse{}, err
	}
	sum := sha256.Sum256(payload)
	return e2eRoutesResponse{
		ProtocolVersion: E2EProbeVersion,
		RouteSetHash:    hex.EncodeToString(sum[:]),
		Routes:          routes,
	}, nil
}

func (s *Server) handleE2ERoutes(ctx iris.Context) {
	if !s.requireE2ENonce(ctx) {
		return
	}
	resp, err := s.e2eRoutes(ctx.Application())
	if err != nil {
		ctx.StatusCode(http.StatusInternalServerError)
		return
	}
	ctx.JSON(resp)
}

func (s *Server) handleE2ERouteProbe(ctx iris.Context) {
	if !s.requireE2ENonce(ctx) {
		return
	}
	method := strings.ToUpper(strings.TrimSpace(ctx.URLParam("method")))
	path := strings.TrimSpace(ctx.URLParam("path"))
	if method == "" || path == "" || !strings.HasPrefix(path, "/api/") {
		ctx.StatusCode(http.StatusBadRequest)
		return
	}
	resp, err := s.probeE2ERoute(ctx.Application(), method, path)
	if err != nil {
		ctx.StatusCode(http.StatusNotFound)
		return
	}
	ctx.JSON(resp)
}

func (s *Server) probeE2ERoute(app e2eRouteSource, method, path string) (e2eRouteProbeResponse, error) {
	routes, err := s.e2eRoutes(app)
	if err != nil {
		return e2eRouteProbeResponse{}, err
	}
	matched, err := matchE2ERoute(routes.Routes, method, path)
	if err != nil {
		return e2eRouteProbeResponse{}, err
	}
	sigInput := fmt.Sprintf("%d\n%s\n%s\n%s\n%s", E2EProbeVersion, method, path, matched.MatchedPattern, matched.RouteID)
	sum := sha256.Sum256([]byte(sigInput))
	matched.ProbeSignature = hex.EncodeToString(sum[:])
	return matched, nil
}

func matchE2ERoute(routes []e2eRoute, method, path string) (e2eRouteProbeResponse, error) {
	for _, route := range routes {
		if !strings.EqualFold(route.Method, method) {
			continue
		}
		if e2ePathMatches(route.PathPattern, path) {
			return e2eRouteProbeResponse{
				ProtocolVersion: E2EProbeVersion,
				Method:          method,
				Path:            path,
				MatchedPattern:  route.PathPattern,
				RouteID:         route.RouteID,
			}, nil
		}
	}
	return e2eRouteProbeResponse{}, fmt.Errorf("no route matched")
}

// e2ePathMatches 只按 Iris 路径模板的常见形态做字面段与参数段匹配，不执行 handler。
func e2ePathMatches(pattern, path string) bool {
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	rSegs := strings.Split(strings.Trim(path, "/"), "/")
	if len(pSegs) != len(rSegs) {
		return false
	}
	for i, seg := range pSegs {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			if rSegs[i] == "" {
				return false
			}
			continue
		}
		if pSegs[i] != rSegs[i] {
			return false
		}
	}
	return true
}
