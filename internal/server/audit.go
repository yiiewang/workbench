package server

// 全平台审计中间件（docs/08）：只记录有副作用的请求，AI 请求还会额外
// 记录工具调用与审批决定（见 aitools.go / ai.go）。
//
// 约束：
//   - GET 只留痕导出类（?export），列表/预览不记，避免一条浏览一条日志；
//   - 不存请求体原文，detail 只放路由模板、方法、状态码、耗时、脱敏 IP 与 JSON 顶层字段名；
//   - 审计自身的查询/标记已读不记，避免刷屏。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// auditBodyProbeMax 解析请求体字段名的上限（超过不解析，避免大请求开销）
const auditBodyProbeMax = 64 << 10

// auditRetentionDays 审计保留天数：启动与每日任务按此窗口清理
const auditRetentionDays = 180

// auditHTTPMiddleware 记录所有有副作用的 /api 请求。
func (s *Server) auditHTTPMiddleware() iris.Handler {
	return func(ctx iris.Context) {
		if s.db == nil {
			ctx.Next()
			return
		}
		method, path := ctx.Method(), ctx.Path()
		// E2E 初始化守卫启用时，CLOSED 之前禁止任何审计写入；set-password 门禁路径始终跳过审计。
		enabled, state, broken := s.e2eGuardSnapshot()
		if enabled && (broken || state != e2eInitGuardStateClosed) {
			ctx.Next()
			return
		}
		if s.hasE2EInitGuard() && path == "/api/set-password" {
			ctx.Next()
			return
		}
		if !shouldAuditHTTP(method, path) {
			ctx.Next()
			return
		}
		// 请求体必须在 handler 读取前探测并复位
		fields := jsonBodyKeys(ctx)
		start := time.Now()
		ctx.Next()
		s.writeHTTPAudit(ctx, method, path, fields, start)
	}
}

// shouldAuditHTTP 判定一个请求是否留痕
func shouldAuditHTTP(method, path string) bool {
	if !strings.HasPrefix(path, "/api/") {
		return false
	}
	switch path {
	case "/api/inbox", "/api/inbox/read-all", "/api/audit", "/api/ai/approval", "/api/ai/chat", "/api/pet/think", "/api/pet/attention", "/api/pet/reactions":
		return false // 已读标记 / 查询 / 审批 / 对话另有专门记录；/api/pet/think 按 V2.1 ADR-02 不写业务审计
	}
	if strings.HasPrefix(path, "/api/inbox/") && strings.HasSuffix(path, "/read") {
		return false
	}
	if method == httpGET {
		return strings.Contains(path, "/export")
	}
	return true
}

const httpGET = "GET"

// jsonBodyKeys 取 JSON 请求体的顶层字段名（只留键名，不留值）；非 JSON 或超限返回 nil。
func jsonBodyKeys(ctx iris.Context) []string {
	ct := ctx.Request().Header.Get("Content-Type")
	if !strings.Contains(ct, "json") || ctx.Request().Body == nil {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(ctx.Request().Body, auditBodyProbeMax+1))
	if err != nil || len(body) > auditBodyProbeMax {
		// 超过探测上限：把已读前缀接回剩余流再还回去。只 reset 成前缀会让
		// handler 拿到被截断的 64KB（大 JSON 一律 400 Invalid JSON）。
		ctx.Request().Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), ctx.Request().Body))
		return nil
	}
	ctx.Request().Body = io.NopCloser(bytes.NewReader(body))
	var m map[string]any
	if json.Unmarshal(body, &m) != nil {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	if len(keys) > 20 {
		keys = keys[:20]
	}
	return keys
}

// writeHTTPAudit 落一条 http.* 审计
func (s *Server) writeHTTPAudit(ctx iris.Context, method, path string, fields []string, start time.Time) {
	category, targetType := auditCategoryOf(path)
	targetID := auditTargetID(ctx)
	tmpl := path
	if r := ctx.GetCurrentRoute(); r != nil {
		if t := r.String(); t != "" {
			tmpl = t
		}
	}
	// Route.String() 自带方法前缀（"PUT /api/..."），只留模板路径，避免动作里出现两个方法名
	if _, rest, ok := strings.Cut(tmpl, " "); ok {
		tmpl = rest
	}
	// 目标名快照：写入时查一次，之后改名/删目标都不影响这条历史记录
	targetLabel := s.db.AuditTargetLabel(context.Background(), targetType, targetID)
	status := ctx.GetStatusCode()
	detail, _ := json.Marshal(map[string]any{
		"route": tmpl, "method": method, "status": status,
		"ms": time.Since(start).Milliseconds(), "fields": fields,
	})
	action := "http." + strings.ToLower(method) + " " + tmpl
	if err := s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: currentOrgID(ctx), UserID: currentUserID(ctx), Category: category,
		Action: action, TargetType: targetType, TargetID: targetID, TargetLabel: targetLabel,
		Trigger: "http",
		Status:  fmt.Sprint(status), DurationMs: time.Since(start).Milliseconds(),
		IP: maskClientIP(ctx), Detail: string(detail),
	}); err != nil {
		slog.Warn("audit http write failed", "path", path, "err", err)
	}
}

// auditCategoryOf 按路径首段归类：auth/user/file/task/share/ai/job/system
func auditCategoryOf(path string) (category, targetType string) {
	seg := strings.Split(strings.TrimPrefix(path, "/api/"), "/")
	first := seg[0]
	switch first {
	case "login", "set-password":
		return "auth", "user"
	case "me", "userinfo", "profile", "org", "orgs", "org-members", "userinfo/email":
		return "user", "user"
	case "tasks":
		return "task", "task"
	case "share", "shares":
		return "share", "share"
	case "ai":
		return "ai", "ai"
	case "jobs":
		return "job", "job"
	case "admin":
		return "user", "user"
	case "audit":
		return "system", "audit"
	default:
		if strings.HasPrefix(first, "file") || first == "upload" || first == "media" || first == "tree" {
			return "file", "file"
		}
		return "system", ""
	}
}

// auditTargetID 从路径参数取目标 id（id > token）
func auditTargetID(ctx iris.Context) string {
	if v := ctx.Params().Get("id"); v != "" {
		return v
	}
	return ctx.Params().Get("token")
}

// auditAIChat 对话请求留痕：模型网关、消息条数、run id（不含对话内容）
func (s *Server) auditAIChat(ctx iris.Context, runID, gateway string, messages int) {
	if s.db == nil {
		return
	}
	detail, _ := json.Marshal(map[string]any{"runId": runID, "gateway": gateway, "messages": messages})
	if err := s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: currentOrgID(ctx), UserID: currentUserID(ctx), Category: "ai",
		Action: "ai.chat", TargetType: "ai_run", TargetID: runID, Trigger: "ai",
		Status: "ok", IP: maskClientIP(ctx), Detail: string(detail),
	}); err != nil {
		slog.Warn("audit ai chat failed", "run", runID, "err", err)
	}
}

// auditRunFinish 后台 run 结束（done / failed）留痕；running 快照不记
func (s *Server) auditRunFinish(r *aiRunState, status, errMsg string) {
	if s.db == nil || r == nil || status == "running" {
		return
	}
	detail, _ := json.Marshal(map[string]any{
		"runId": r.id, "bytes": r.content.Len(), "error": truncateStr(errMsg, 200),
	})
	if err := s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: r.orgID, UserID: r.userID, Category: "ai",
		Action: "ai.run.finish", TargetType: "ai_run", TargetID: r.id, Trigger: "ai",
		Status: status, Detail: string(detail),
	}); err != nil {
		slog.Warn("audit ai run finish failed", "run", r.id, "err", err)
	}
}

// auditToolCall AI 工具调用留痕（category=ai）：工具名、参数键、结果大小与错误。
// 交互对话与定时编排都会走到这里，定时场景没有来源 IP（合成 ctx）。
func (s *Server) auditToolCall(ctx iris.Context, name string, args map[string]any, result any, start time.Time) {
	if s.db == nil {
		return
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	if len(keys) > 20 {
		keys = keys[:20]
	}
	status, errText := "ok", ""
	if m, ok := result.(map[string]any); ok {
		if e, ok := m["error"].(string); ok && e != "" {
			status, errText = "error", truncateStr(e, 200)
		}
	}
	raw, _ := json.Marshal(result)
	detail, _ := json.Marshal(map[string]any{"args": keys, "bytes": len(raw), "error": errText})
	if err := s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: currentOrgID(ctx), UserID: currentUserID(ctx), Category: "ai",
		Action: "tool." + name, TargetType: "tool", TargetID: name, Trigger: "ai",
		Status: status, DurationMs: time.Since(start).Milliseconds(),
		IP: maskClientIP(ctx), Detail: string(detail),
	}); err != nil {
		slog.Warn("audit tool call failed", "tool", name, "err", err)
	}
}

// auditApproval 写类工具的审批决定（approve / allow-session / deny）
func (s *Server) auditApproval(ctx iris.Context, approvalID string, approved, allowSession, remembered bool) {
	if s.db == nil {
		return
	}
	status := "deny"
	if approved {
		status = "allow"
		if allowSession {
			status = "allow-session"
		}
	}
	detail, _ := json.Marshal(map[string]any{"approvalId": approvalID, "remembered": remembered})
	if err := s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: currentOrgID(ctx), UserID: currentUserID(ctx), Category: "ai",
		Action: "ai.approval", TargetType: "approval", TargetID: approvalID, Trigger: "ai",
		Status: status, IP: maskClientIP(ctx), Detail: string(detail),
	}); err != nil {
		slog.Warn("audit approval failed", "id", approvalID, "err", err)
	}
}

// purgeAuditLogs 启动时按保留窗口清理一次（调度器关闭时也有兜底）
func (s *Server) purgeAuditLogs(days int) {
	if s.db == nil || days <= 0 {
		return
	}
	before := time.Now().AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
	n, err := s.db.PurgeAuditLogs(context.Background(), before)
	if err != nil {
		slog.Warn("audit startup purge failed", "err", err)
	} else if n > 0 {
		slog.Info("audit startup purge", "before", before, "rows", n)
	}
	if m, merr := s.db.PurgeMailLogs(context.Background(), before); merr != nil {
		slog.Warn("mail startup purge failed", "err", merr)
	} else if m > 0 {
		slog.Info("mail startup purge", "before", before, "rows", m)
	}
}

// maskClientIP 只保留脱敏网段：IPv4 → /24，IPv6 → /48
func maskClientIP(ctx iris.Context) string {
	remote := ctx.RemoteAddr()
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return ""
	}
	if v4 := ip.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.%d.0/24", v4[0], v4[1], v4[2])
	}
	if v6 := ip.To16(); v6 != nil {
		return ip.Mask(net.CIDRMask(48, 128)).String() + "/48"
	}
	return ""
}
