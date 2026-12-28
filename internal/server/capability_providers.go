package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"

	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/mcpclient"
	"github.com/yiiewang/workbench/internal/workspace"
)

// localFSProvider 复用 server 既有路径安全/读写/检索实现。
type localFSProvider struct {
	s *Server
}

func (p *localFSProvider) Name() string { return "local" }

func fsErr(code, message string) *capability.FSError {
	return &capability.FSError{Code: code, Message: message}
}

func (p *localFSProvider) List(ctx context.Context, scope capability.FSScope, path string) (capability.FSListResult, *capability.FSError) {
	if strings.TrimSpace(path) == "" {
		path = "/"
	}
	if scope.RootAbs == "" {
		return capability.FSListResult{}, fsErr("invalid_path", "invalid path")
	}
	fsPath, _, ok := p.s.resolvePathUnder(scope.RootAbs, path)
	if !ok {
		return capability.FSListResult{}, fsErr("invalid_path", "invalid path")
	}
	entries, err := os.ReadDir(fsPath)
	if err != nil {
		return capability.FSListResult{}, fsErr("read_dir_failed", "read dir failed: "+err.Error())
	}
	items := make([]capability.FSEntry, 0, len(entries))
	for _, e := range entries {
		if p.s.isHidden(e.Name()) {
			continue
		}
		entry := capability.FSEntry{Name: e.Name(), IsDir: e.IsDir()}
		if !e.IsDir() {
			if info, ierr := e.Info(); ierr == nil {
				entry.Size = info.Size()
			}
		}
		items = append(items, entry)
	}
	return capability.FSListResult{Path: path, Entries: items}, nil
}

func (p *localFSProvider) Read(ctx context.Context, scope capability.FSScope, path string, offset int64, limit int) (capability.FSReadResult, *capability.FSError) {
	if strings.TrimSpace(path) == "" {
		return capability.FSReadResult{}, fsErr("path_required", "path is required")
	}
	if scope.RootAbs == "" {
		return capability.FSReadResult{}, fsErr("invalid_path", "invalid path")
	}
	fsPath, cleanRel, ok := p.s.resolvePathUnder(scope.RootAbs, path)
	if !ok {
		return capability.FSReadResult{}, fsErr("invalid_path", "invalid path")
	}
	info, err := os.Stat(fsPath)
	if err != nil {
		return capability.FSReadResult{}, fsErr("not_found", "file not found")
	}
	if info.IsDir() {
		return capability.FSReadResult{}, fsErr("is_dir", "path is a directory, use list_dir instead")
	}
	size := info.Size()
	if offset > size {
		return capability.FSReadResult{}, &capability.FSError{Code: "offset_beyond", Message: "offset beyond file size", Size: size}
	}
	if limit <= 0 || limit > aiReadFileMaxBytes {
		limit = aiReadFileMaxBytes
	}
	if remain := size - offset; remain < int64(limit) {
		limit = int(remain)
	}
	f, err := os.Open(fsPath)
	if err != nil {
		return capability.FSReadResult{}, fsErr("read_failed", "read file failed")
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := f.ReadAt(head, 0)
	for _, b := range head[:n] {
		if b == 0 {
			return capability.FSReadResult{}, fsErr("binary", "binary file not supported")
		}
	}
	content, end := readFileWindow(f, size, offset, limit)
	return capability.FSReadResult{
		Path: cleanRel, Size: size, Offset: offset, Content: content,
		HasMore: end < size, Next: end,
	}, nil
}

func (p *localFSProvider) Write(ctx context.Context, scope capability.FSScope, path, content string, maxBytes int) (capability.FSWriteResult, *capability.FSError) {
	result, err := p.s.fsWriteUnder(scope.RootAbs, path, content, maxBytes)
	if err != nil {
		msg := err.Error()
		code := "write_failed"
		switch msg {
		case "path is required":
			code = "path_required"
		case "invalid file name":
			code = "invalid_name"
		case "invalid path":
			code = "invalid_path"
		case "invalid root":
			code = "invalid_path"
		default:
			if strings.HasPrefix(msg, "content too large") {
				code = "too_large"
			}
		}
		return capability.FSWriteResult{}, fsErr(code, msg)
	}
	return capability.FSWriteResult{Path: result.Path, Bytes: result.Bytes, Overwritten: result.Overwritten}, nil
}

func (p *localFSProvider) Search(ctx context.Context, scope capability.FSScope, query string, topK int) (capability.FSSearchResult, *capability.FSError) {
	if p.s == nil || p.s.rag == nil {
		return capability.FSSearchResult{}, fsErr("rag_disabled", "RAG not enabled (ai.embedding not configured)")
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return capability.FSSearchResult{}, fsErr("query_required", "query is required")
	}
	if topK < 1 || topK > 10 {
		topK = 5
	}
	hits, err := p.s.rag.Search(ctx, scope.OrgID, scope.UserID, query, topK)
	if err != nil {
		return capability.FSSearchResult{}, fsErr("search_failed", "search failed: "+err.Error())
	}
	const quoteMax = 500
	out := make([]capability.FSHit, len(hits))
	for i, h := range hits {
		content := h.Content
		if len([]rune(content)) > quoteMax {
			content = string([]rune(content)[:quoteMax]) + "…"
		}
		out[i] = capability.FSHit{Path: h.Path, StartLine: h.StartLine, Content: content}
	}
	return capability.FSSearchResult{Hits: out}, nil
}

// openAICompatLLMProvider 承载原 aiChatRound 的上游请求与聚合。
type openAICompatLLMProvider struct {
	s *Server
}

func (p *openAICompatLLMProvider) Name() string { return "openai_compat" }

func (p *openAICompatLLMProvider) Round(ctx context.Context, req capability.LLMRequest, onDelta func(capability.Delta)) (capability.LLMResponse, error) {
	payload := make(map[string]any, len(req.Payload)+4)
	for k, v := range req.Payload {
		payload[k] = v
	}
	thinking := req.Thinking
	if req.Gateway.Thinking != nil {
		thinking = *req.Gateway.Thinking
	}
	if v, ok := payload["_thinking"]; ok {
		if b, ok := v.(bool); ok {
			thinking = b
		}
		delete(payload, "_thinking")
	}
	if thinking {
		payload["chat_template_kwargs"] = map[string]any{"thinking": true}
	}
	payload["model"] = req.Gateway.Model
	payload["stream"] = true
	payload["stream_options"] = map[string]any{"include_usage": true}
	body, err := json.Marshal(payload)
	if err != nil {
		return capability.LLMResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, normalizeAIEndpoint(req.Gateway.BaseURL), bytes.NewReader(body))
	if err != nil {
		return capability.LLMResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+req.Gateway.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("X-Model-Request-Id", uuid.NewString())
	resp, err := aiClient.Do(httpReq)
	if err != nil {
		return capability.LLMResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return capability.LLMResponse{}, fmt.Errorf("upstream %s: %s", resp.Status, truncateStr(string(raw), 200))
	}
	var sink func(kind, text string)
	if onDelta != nil {
		sink = func(kind, text string) { onDelta(capability.Delta{Kind: kind, Text: text}) }
	}
	res, _ := streamAIReader(bufio.NewReader(resp.Body), nil, sink)
	if res.FinishReason == "" && res.Content == "" && len(res.ToolCalls) == 0 {
		return capability.LLMResponse{}, fmt.Errorf("unexpected upstream response")
	}
	out := capability.LLMResponse{
		Content: res.Content, Reasoning: res.Reasoning, FinishReason: res.FinishReason,
	}
	for _, tc := range res.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, capability.LLMToolCall{
			Type: tc.Type, ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments,
		})
	}
	if res.Usage != nil {
		out.Usage = &capability.LLMUsage{
			PromptTokens: res.Usage.PromptTokens, CompletionTokens: res.Usage.CompletionTokens, TotalTokens: res.Usage.TotalTokens,
		}
	}
	return out, nil
}

// OpenStream 承接 chat 主循环与自省路径的原生流式上游建连；不改写已构造的 payload。
func (p *openAICompatLLMProvider) OpenStream(ctx context.Context, req capability.StreamRequest) (capability.StreamResponse, error) {
	body, err := json.Marshal(req.Payload)
	if err != nil {
		return capability.StreamResponse{}, &capability.StreamError{Kind: "build", Err: err}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, normalizeAIEndpoint(req.Gateway.BaseURL), bytes.NewReader(body))
	if err != nil {
		return capability.StreamResponse{}, &capability.StreamError{Kind: "build", Err: err}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+req.Gateway.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("X-Model-Request-Id", uuid.NewString())
	for _, key := range []string{"X-QA-Id", "X-Session-Id"} {
		if v := req.Headers[key]; v != "" {
			httpReq.Header.Set(key, v)
		}
	}
	resp, err := aiClient.Do(httpReq)
	if err != nil {
		return capability.StreamResponse{}, &capability.StreamError{Kind: "upstream", Err: err}
	}
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		return capability.StreamResponse{
			StatusCode: resp.StatusCode, StatusText: resp.Status,
			Snippet: strings.TrimSpace(string(raw)), ErrKind: "upstream",
		}, nil
	}
	return capability.StreamResponse{StatusCode: resp.StatusCode, StatusText: resp.Status, Body: resp.Body}, nil
}

// httpMCPProvider 基于 mcpclient 的 MCP Provider（启动时按配置构建客户端，顺序保持）。
type httpMCPProvider struct {
	servers []mcpServerEntry
}

type mcpServerEntry struct {
	name   string
	client *mcpclient.Client
}

func newHTTPMCPProvider(s *Server) *httpMCPProvider {
	p := &httpMCPProvider{}
	if s == nil || s.cfg == nil {
		return p
	}
	for _, cfg := range s.cfg.AI.MCP.Servers {
		if cfg.Name == "" || cfg.URL == "" {
			continue
		}
		p.servers = append(p.servers, mcpServerEntry{name: cfg.Name, client: mcpclient.New(cfg.Name, cfg.URL, cfg.Headers)})
	}
	return p
}

func (p *httpMCPProvider) Name() string { return "http" }

func (p *httpMCPProvider) find(server string) (*mcpServerEntry, error) {
	for i := range p.servers {
		if p.servers[i].name == server {
			return &p.servers[i], nil
		}
	}
	return nil, fmt.Errorf("unknown mcp server %q", server)
}

func (p *httpMCPProvider) ListTools(ctx context.Context, server string) ([]capability.MCPTool, error) {
	entry, err := p.find(server)
	if err != nil {
		return nil, err
	}
	tools, err := entry.client.ListTools(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]capability.MCPTool, 0, len(tools))
	for _, t := range tools {
		schema := t.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		out = append(out, capability.MCPTool{
			Name: t.Name, Description: t.Description, InputSchema: schema,
			Annotations: capability.MCPAnnotations{ReadOnlyHint: t.Annotations.ReadOnlyHint},
		})
	}
	return out, nil
}

func (p *httpMCPProvider) Call(ctx context.Context, server, tool string, args map[string]any) (string, error) {
	entry, err := p.find(server)
	if err != nil {
		return "", err
	}
	return entry.client.CallTool(ctx, tool, args)
}

// defaultNotifyProvider 包装 sendEmailFor（权限/审计/事件发布）。
type defaultNotifyProvider struct {
	s *Server
}

func (p *defaultNotifyProvider) Name() string { return "default" }

func (p *defaultNotifyProvider) Send(ctx context.Context, req capability.NotifyRequest) (capability.NotifyResult, error) {
	if p.s == nil {
		return capability.NotifyResult{}, errors.New("database not available")
	}
	recipient, ccSent, err := p.s.sendEmailFor(ctx, req.Scope, req.Subject, req.Body, req.To, req.CC, req.Source)
	if err != nil {
		return capability.NotifyResult{}, err
	}
	return capability.NotifyResult{Recipient: recipient, CCSent: ccSent}, nil
}

// workspaceStoreProvider 动态读取 s.workspaces（兼容测试后置替换与 disabled nil）。
type workspaceStoreProvider struct {
	s *Server
}

func (p *workspaceStoreProvider) Name() string { return "workspace" }

func (p *workspaceStoreProvider) svc() *workspace.Service {
	if p.s == nil {
		return nil
	}
	return p.s.workspaces
}

func (p *workspaceStoreProvider) RecordWrite(ctx context.Context, req capability.StoreWriteRequest) error {
	svc := p.svc()
	if svc == nil {
		return nil
	}
	return svc.RecordWrite(ctx, workspace.WriteObservation{
		OrgID: req.OrgID, UserID: req.UserID, RootAbs: req.RootAbs, Path: req.Path,
		ProducedBy: req.ProducedBy, ExecutionID: req.ExecutionID, StepID: req.StepID,
	})
}

func (p *workspaceStoreProvider) MovePath(ctx context.Context, orgID, userID int64, oldPath, newPath string) error {
	svc := p.svc()
	if svc == nil {
		return nil
	}
	return svc.MovePath(ctx, orgID, userID, oldPath, newPath)
}

func (p *workspaceStoreProvider) DeletePath(ctx context.Context, orgID, userID int64, path string) error {
	svc := p.svc()
	if svc == nil {
		return nil
	}
	return svc.DeletePath(ctx, orgID, userID, path)
}

func (p *workspaceStoreProvider) RenameTaskRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error) {
	svc := p.svc()
	if svc == nil {
		return 0, nil
	}
	return svc.RenameTaskRefs(ctx, orgID, userID, oldPath, newPath)
}

func (p *workspaceStoreProvider) ListByTask(ctx context.Context, orgID, userID int64, taskID string) ([]capability.StoreArtifact, error) {
	svc := p.svc()
	if svc == nil {
		return nil, nil
	}
	list, err := svc.ListByTask(ctx, orgID, userID, taskID)
	if err != nil {
		if errors.Is(err, workspace.ErrDisabled) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]capability.StoreArtifact, 0, len(list))
	for _, a := range list {
		out = append(out, capability.StoreArtifact{
			ID: a.ID, WorkspaceID: a.WorkspaceID, Path: a.Path, Kind: a.Kind, SHA256: a.SHA256,
			ProducedBy: a.ProducedBy, ExecutionID: a.ExecutionID, StepID: a.StepID,
			OrgID: a.OrgID, UserID: a.UserID, SizeBytes: a.SizeBytes, Version: a.Version,
			CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		})
	}
	return out, nil
}

// convertStoreArtifacts 将 capability.StoreArtifact 转回 workspace.Artifact（供既有 helper 返回类型）。
func convertStoreArtifacts(list []capability.StoreArtifact) []workspace.Artifact {
	if len(list) == 0 {
		return nil
	}
	out := make([]workspace.Artifact, 0, len(list))
	for _, a := range list {
		out = append(out, workspace.Artifact{
			ID: a.ID, WorkspaceID: a.WorkspaceID, Path: a.Path, Kind: a.Kind, SHA256: a.SHA256,
			ProducedBy: a.ProducedBy, ExecutionID: a.ExecutionID, StepID: a.StepID,
			OrgID: a.OrgID, UserID: a.UserID, SizeBytes: a.SizeBytes, Version: a.Version,
			CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		})
	}
	return out
}

// sendEmailViaCapability 经 Notify Provider 发送邮件（保持 sendEmail 的请求参数与错误语义）。
func (s *Server) sendEmailViaCapability(ctx iris.Context, subject, body, to string, cc []string, source string) (string, []string, error) {
	notify := s.capabilities().Notify()
	if notify == nil {
		return "", nil, errors.New("notify capability not available")
	}
	var allowWrite []string
	if v, ok := ctx.Values().Get("jobAllowWrite").([]string); ok {
		allowWrite = v
	}
	req := capability.NotifyRequest{
		Scope: capability.NotifyScope{
			OrgID: currentOrgID(ctx), UserID: currentUserID(ctx),
			UserName: currentUserName(ctx), AllowWrite: allowWrite,
		},
		Subject: subject, Body: body, To: to, CC: cc, Source: source,
	}
	res, err := notify.Send(ctx, req)
	if err != nil {
		return "", nil, err
	}
	return res.Recipient, res.CCSent, nil
}
