package server

// 编排执行装配：把 internal/pipeline 引擎接到平台已有能力上。
//   tool/<name> → 复用 AI 工具注册表（合成 iris.Context，工具层零改动）
//   api/<path>  → 站内 /api/* 自请求（自签 token 带当前用户身份）
//   llm         → 一次生成（上游按流读取、后台汇总）；带 with.tools 时走 Agent 工具循环
// 运行中进度与步骤日志留在内存（pipeline_live.go），终态才写 pipeline_runs；
// 查询接口形态照 ai_runs。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// captureWriter 内部调用用的最小 ResponseWriter（不走网络）
type captureWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{header: make(http.Header), status: http.StatusOK}
}

func (w *captureWriter) Header() http.Header         { return w.header }
func (w *captureWriter) Write(p []byte) (int, error) { return w.body.Write(p) }
func (w *captureWriter) WriteHeader(code int)        { w.status = code }
func (w *captureWriter) Flush()                      {}

// withToolContext 从 app 的 ContextPool 造一个不与真实请求绑定的 ctx，预置身份
// Values；Request().Context() 直接用后台 run ctx，天然衔接 aiToolRunCtx。
func (s *Server) withToolContext(ctx context.Context, orgID, userID int64, fn func(iris.Context) any) any {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://pipeline.internal/", nil)
	if err != nil {
		return map[string]any{"error": "build tool context failed: " + err.Error()}
	}
	ictx := s.app.ContextPool.Acquire(newCaptureWriter(), req)
	defer s.app.ContextPool.Release(ictx)
	ictx.Values().Set("userID", userID)
	ictx.Values().Set("orgID", orgID)
	if grant, ok := toolGrantFromContext(ctx); ok {
		ictx.Values().Set(irisKeyToolGrant, grant)
	}
	// 任务作用域同样要落到工具侧：update_state / remember 按 jobID 判定归属，
	// 只在 RunContext 上标了任务、这里不补会出现「工具可见但一调就报无作用域」。
	if jobID := jobIDFrom(ctx); jobID > 0 {
		ictx.Values().Set("jobID", jobID)
	}
	// 真实请求的 userName/orgName 由 auth 中间件写入，工具层依赖它们拼
	// 用户目录（userRoot）；定时任务没有中间件，这里按 id 反查补齐，
	// 否则 userRoot 返回空串（表现为 reindex_files 扫空目录"成功"结束）
	if s.db != nil {
		if orgName, userName, err := s.db.GetUserNames(ctx, orgID, userID); err == nil {
			ictx.Values().Set("userName", userName)
			ictx.Values().Set("orgName", orgName)
		}
	}
	return fn(ictx)
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// pipelineFileTools 走用户工作区的文件工具：path 可能来自 with.path 插值。
var pipelineFileTools = map[string]bool{"list_dir": true, "read_file": true, "write_file": true}

// validateFileStepPath 校验插值后的 with.path：形态规则与 api 路径沙箱一致
// （`..`、`://`、空白字符一律拒绝）。真正的沙箱（用户根、符号链接、逐级目录）
// 仍由工具自身的 resolveUserPathSafe / fsWriteUnder 负责，身份由工具上下文绑定。
func validateFileStepPath(args map[string]any) error {
	raw, ok := args["path"]
	if !ok || raw == nil {
		return nil // 缺参交给工具自己的参数校验报错
	}
	p, ok := raw.(string)
	if !ok {
		return fmt.Errorf("path must be a string")
	}
	if strings.Contains(p, "..") || strings.Contains(p, "://") || strings.ContainsAny(p, " \t\r\n") {
		return fmt.Errorf("invalid file path %q (no \"..\", \"://\" or whitespace)", p)
	}
	return nil
}

// execPipelineTool 执行一次 AI 工具：授权按当前上下文 grant（12-0b 作用域/嵌套交集）判定
func (s *Server) execPipelineTool(ctx context.Context, name string, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	tool := s.aiToolByName(name)
	if tool == nil {
		return nil, fmt.Errorf("unknown tool %q", name)
	}
	grant, hasGrant := toolGrantFromContext(ctx)
	if !hasGrant {
		allowTools, allowEntries := s.splitAllowWrite(def.AllowWrite)
		grant = toolGrant{AllowTools: allowTools, AllowEntries: allowEntries}
	}
	if decision, reason := s.authorizeTool(*tool, grant); decision != toolAuthAllow {
		if reason == "" {
			reason = fmt.Sprintf("write tool %q must be listed in allowWrite", tool.Name)
		}
		return nil, fmt.Errorf("%s", reason)
	}
	if pipelineFileTools[name] {
		if err := validateFileStepPath(args); err != nil {
			return nil, err
		}
	}
	argsJSON, _ := json.Marshal(args)
	call := aiToolCall{
		ID:       "pipe-" + uuid.NewString(),
		Type:     "function",
		Function: aiToolCallFunction{Name: name, Arguments: string(argsJSON)},
	}
	result := s.withToolContext(ctx, rctx.OrgID, rctx.UserID, func(ictx iris.Context) any {
		// 参数级预授权：把当前有效 grant 的工具与条目带进工具上下文，
		// send_email 用它校验「发往本人以外地址」是否有 email:<地址> 授权。
		if hasGrant {
			ictx.Values().Set("jobAllowWrite", grantAllowList(grant))
		} else {
			ictx.Values().Set("jobAllowWrite", def.AllowWrite)
		}
		return s.execAITool(ictx, call)
	})
	if m, ok := result.(map[string]any); ok {
		if e, ok := m["error"].(string); ok && e != "" {
			return nil, fmt.Errorf("%s", e)
		}
	}
	return result, nil
}

func (s *Server) execPipelineLLM(stepID string, ctx context.Context, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	prompt, _ := args["prompt"].(string)
	if strings.TrimSpace(prompt) == "" {
		return nil, fmt.Errorf("llm step requires prompt")
	}
	// 由 ai 类型归一化来的 llm 步：执行时重新渲染任务数据与 RAG，避免把当天数据写死。
	if r, ok := args["render"].(map[string]any); ok {
		name, _ := r["name"].(string)
		contextJSON, _ := r["context"].(string)
		rendered, rerr := s.renderTaskContext(ctx, rctx.OrgID, rctx.UserID, name, json.RawMessage(contextJSON), prompt, false)
		if rerr != nil {
			return nil, rerr
		}
		prompt = rendered
	}
	names, err := stepToolNames(args)
	if err != nil {
		return nil, err
	}
	// 能力别名展开（files / web_search / sandbox）：模型看到的与白名单校验用的同一份
	names = s.expandToolAliases(names)
	// 轮次与自省都由底座参数驱动：llm 步只负责透传，能力本身两边共用
	maxRounds := argInt(args, "maxRounds")
	rctx.Logf(stepID, "prompt %d 字%s", len([]rune(prompt)), formatToolNames(names))
	if len(names) == 0 {
		if on, _ := args["reasoning"].(bool); on {
			rctx.Logf(stepID, "自省模式：最多 %d 轮（初稿 + 修订）", normalizeRefineRounds(maxRounds))
			return s.aiChatRefine(ctx, prompt, maxRounds, func(format string, a ...any) {
				rctx.Logf(stepID, format, a...)
			})
		}
		start := time.Now()
		var firstAt time.Duration
		generated, next := 0, 2000
		content, err := s.aiChatOnce(ctx, prompt, func(kind, text string) {
			if firstAt == 0 {
				firstAt = time.Since(start)
				rctx.Logf(stepID, "上游首字 %s", formatLogDuration(firstAt))
			}
			if kind != "content" {
				return
			}
			// 逐块记日志太吵：每累计 2000 字记一条，看得到推进即可
			generated += len([]rune(text))
			if generated >= next {
				rctx.Logf(stepID, "已生成 %d 字", generated)
				next = generated + 2000
			}
		})
		if err != nil {
			return nil, err
		}
		rctx.Logf(stepID, "生成 %d 字", len([]rune(content)))
		return content, nil
	}
	var grantPtr *toolGrant
	if g, ok := toolGrantFromContext(ctx); ok {
		gc := cloneToolGrant(g)
		grantPtr = &gc
	}
	content, reasoning, err := s.aiChatAgentWith(agentOptions{
		StepID:     stepID,
		Prompt:     prompt,
		ToolNames:  names,
		AllowWrite: def.AllowWrite,
		MaxRounds:  maxRounds,
		Grant:      grantPtr,
	}, ctx, rctx)
	rctx.SetReasoning(stepID, reasoning)
	return content, err
}

// formatLogDuration 日志里的时长：820ms / 2.4s / 2m28s / 1h05m
func formatLogDuration(d time.Duration) string {
	ms := d.Milliseconds()
	switch {
	case ms < 1000:
		return strconv.FormatInt(ms, 10) + "ms"
	case ms < 10_000:
		return strconv.FormatFloat(float64(ms)/1000, 'f', 1, 64) + "s"
	case ms < 60_000:
		return strconv.FormatInt(ms/1000, 10) + "s"
	case ms < 3_600_000:
		return fmt.Sprintf("%dm%02ds", ms/60_000, ms%60_000/1000)
	default:
		return fmt.Sprintf("%dh%02dm", ms/3_600_000, ms%3_600_000/60_000)
	}
}

// formatFirstByte 首字延迟：一轮没有任何增量时记"无增量"（0 不是真实耗时）
func formatFirstByte(d time.Duration) string {
	if d <= 0 {
		return "无增量"
	}
	return formatLogDuration(d)
}

// formatToolNames 日志里的工具清单（空清单不输出）
func formatToolNames(names []string) string {
	if len(names) == 0 {
		return "，无工具"
	}
	return "，工具 [" + strings.Join(names, ",") + "]"
}

// execPipelineAPI 调用站内 /api/*：自签 token 携带当前用户身份，
// 非 GET 方法需在 allowWrite 里按 "api/<path>" 显式授权。
func (s *Server) execPipelineAPI(ctx context.Context, name string, args map[string]any, def pipeline.Definition, rctx *pipeline.RunContext) (any, error) {
	effectiveDef := def
	if g, ok := toolGrantFromContext(ctx); ok {
		effectiveDef = pipeline.Definition{AllowWrite: grantAllowEntryList(g)}
	}
	path, method, err := resolveAPIRequest(name, args, effectiveDef)
	if err != nil {
		return nil, err
	}
	target := path
	if q, ok := args["query"].(map[string]any); ok && len(q) > 0 {
		values := url.Values{}
		for k, v := range q {
			values.Set(k, fmt.Sprint(v))
		}
		target += "?" + values.Encode()
	}
	var body io.Reader
	if args["body"] != nil {
		b, err := json.Marshal(args["body"])
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://pipeline.internal"+target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+GenerateToken(rctx.UserID, s.tokenSecret, 1))
	req.Header.Set("X-Org-Id", strconv.FormatInt(rctx.OrgID, 10))
	req.Header.Set("Accept-Encoding", "identity")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := newCaptureWriter()
	s.app.ServeHTTP(w, req)

	var env Response
	if err := json.Unmarshal(w.body.Bytes(), &env); err != nil {
		return nil, fmt.Errorf("api %s returned non-JSON (status %d)", path, w.status)
	}
	if w.status < 200 || w.status >= 300 || env.Code != CodeOK {
		return nil, fmt.Errorf("api %s: status %d code %d msg %s", path, w.status, env.Code, env.Msg)
	}
	return env.Data, nil
}

// argInt 读步骤参数里的整数（JSON 反序列化后是 float64，内部构造可能是 int）。
func argInt(args map[string]any, key string) int {
	switch n := args[key].(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return 0
}

// runPipeline 编排执行核心：与 HTTP 上下文解耦，AI 工具 / HTTP 直调 /
// 定时任务触发共用。运行中进度进内存 hub，终态落一次库，返回步骤结果与最终错误。
func (s *Server) runPipeline(ctx context.Context, orgID, userID int64, runID string, def pipeline.Definition) ([]pipeline.StepResult, error) {
	defJSON, _ := json.Marshal(def)
	inputJSON, _ := json.Marshal(map[string]any{"name": def.Name, "steps": len(def.Steps)})
	source, trigger := executionSourceFromContext(ctx)
	parentExecID := executionIDFromContext(ctx)
	rec := s.startExecution(ctx, events.Execution{
		OrgID: orgID, UserID: userID, Kind: events.ExecutionKindWorkflow, Source: source, Trigger: trigger,
		RunID: runID, ParentExecutionID: parentExecID, InputJSON: inputJSON,
	})
	var results []pipeline.StepResult
	var runErr error
	defer func() {
		if rec == nil {
			return
		}
		summary := summarizePipelineResults(results)
		if runErr != nil {
			finishExecution(rec, events.StatusFailed, map[string]any{"steps": summary}, runErr.Error())
		} else {
			finishExecution(rec, events.StatusDone, map[string]any{"steps": summary}, "")
		}
	}()
	if err := s.db.CreatePipelineRun(ctx, orgID, userID, runID, def.Name, string(defJSON)); err != nil {
		runErr = err
		return nil, fmt.Errorf("create pipeline run: %w", err)
	}
	if rec != nil {
		ctx = withExecutionRecorder(ctx, rec)
	}
	tracker := newExecutionStepTracker(rec)
	save := func(status, errMsg string, results []pipeline.StepResult) {
		stepsJSON, _ := json.Marshal(results)
		if err := s.db.SavePipelineRun(context.Background(), orgID, userID, db.PipelineRun{
			ID: runID, Status: status, Steps: stepsJSON, Error: errMsg,
		}); err != nil {
			slog.Warn("pipeline run flush failed", "run", runID, "err", err)
		}
		// 外置一份可读明细：/runs/_pipeline/<runId>/steps.json（失败不影响运行）
		s.writeRunDetail(orgID, userID, runID, status, errMsg, results)
	}

	rctx := pipeline.NewRunContext(orgID, userID)
	// run.* 字段字典的取值来源：id 由调用方生成，jobId 来自任务作用域（0 = 非任务）
	rctx.RunID = runID
	rctx.JobID = jobIDFrom(ctx)
	// 步骤日志：执行器写 RunContext，运行中直推 SSE（pipelineLive.log），
	// 终态随 attachLogs 归档进 StepResult.Log
	rctx.SetLogHook(func(stepID, text string) { s.pipelineLive.log(runID, stepID, text) })
	state, okState := pipelineExecStateFromContext(ctx)
	if !okState {
		fp := definitionFingerprint(def)
		state = pipelineExecState{rootDef: true, stack: []string{"pipeline:" + fp}, depth: 0, profile: "pipeline", agentPrefix: "pipeline:" + fp}
	}
	exec := func(stepCtx context.Context, stepID, kind, name string, stepArgs map[string]any, rctx *pipeline.RunContext) (any, error) {
		stepCtx = withExecutionStep(stepCtx, stepID)
		start := time.Now()
		rctx.Logf(stepID, "开始 %s：%s", kind, name)
		grantCtx, grantErr := s.pipelineStepContext(stepCtx, stepID, kind, stepArgs, def, state)
		if grantErr != nil {
			rctx.Logf(stepID, "失败（%s）：%v", formatLogDuration(time.Since(start)), grantErr)
			return nil, grantErr
		}
		stepCtx = grantCtx
		var (
			out any
			err error
		)
		switch kind {
		case "tool":
			out, err = s.execPipelineTool(stepCtx, name, stepArgs, def, rctx)
		case "llm":
			out, err = s.execPipelineLLM(stepID, stepCtx, stepArgs, def, rctx)
		case "api":
			out, err = s.execPipelineAPI(stepCtx, name, stepArgs, def, rctx)
		case "condition":
			// condition/eval 由 Runner 内置执行，只有 condition/llm 会到达这里
			out, err = s.execPipelineCondition(stepID, stepCtx, name, stepArgs, rctx)
		default:
			err = fmt.Errorf("unknown step kind %q", kind)
		}
		if err != nil {
			rctx.Logf(stepID, "失败（%s）：%v", formatLogDuration(time.Since(start)), err)
		} else {
			rctx.Logf(stepID, "完成（%s）", formatLogDuration(time.Since(start)))
		}
		return out, err
	}
	// 运行中的进度只进内存 hub（订阅方由 SSE 直推），库里只写终态：
	// 状态迁移次数是「步骤数 × 尝试次数」，逐次落库会重复序列化已完成的
	// 大输出，且让 pipeline_runs 变成消息总线（见 pipeline_live.go）。
	s.pipelineLive.start(runID)
	runner := pipeline.NewRunner(exec, func(snapshot []pipeline.StepResult) {
		s.pipelineLive.update(runID, snapshot)
		tracker.observe(snapshot)
	})
	results, runErr = runner.Run(ctx, def, rctx)
	tracker.reconcile(results)
	status, errMsg := "done", ""
	if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	// 先把内存里累积的步骤日志并进结果，再归档终态、摘内存态：
	// 读取方任一时刻看到的都是「内存里 running」或「库里终态（含日志）」
	s.pipelineLive.attachLogs(runID, results)
	save(status, errMsg, results)
	s.pipelineLive.finish(runID, status, results)
	return results, runErr
}

// pipelineStepContext 为单个步骤计算不可变 grant（不改 RunContext）：
//   - 根模式：tool/api 步骤只用 def.AllowWrite（toolStepGrant）；llm 步只在该步叠加 with.tools（llmStepGrant）；
//   - 嵌套模式：定义作用域再与父 ceiling 取交集；llm 步带 tools 时进入 agent 复合身份（循环/深度检查）。
func (s *Server) pipelineStepContext(ctx context.Context, stepID, kind string, args map[string]any, def pipeline.Definition, state pipelineExecState) (context.Context, error) {
	var scope toolGrant
	var stepTools []string
	if kind == "llm" {
		names, err := stepToolNames(args)
		if err != nil {
			return ctx, err
		}
		names = s.expandToolAliases(names)
		stepTools = names
		scope = s.llmStepGrant(def, names)
	} else {
		scope = s.toolStepGrant(def)
	}
	if !state.rootDef && state.ceiling != nil {
		scope = s.restrictGrant(*state.ceiling, scope)
	}
	scope.Profile = state.profile
	scope.Stack = append([]string(nil), state.stack...)
	scope.Depth = state.depth
	scope.AllowApproval = false
	if kind == "llm" && len(stepTools) > 0 {
		id := fmt.Sprintf("agent:%s:%s", state.agentPrefix, stepID)
		entered, err := s.enterComposite(scope, id)
		if err != nil {
			return ctx, err
		}
		scope = entered
	}
	return withToolGrant(ctx, scope), nil
}

// aiJobIDFromArgs 解析 run_pipeline 的可选 jobId（JSON number/string 都可能）。
func aiJobIDFromArgs(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	}
	return 0
}

// pipelineEntryState 决定一次 run_pipeline 调用的执行模式与复合身份：
//   - chat 审批后的顶层调用（root 标记）：该定义根模式执行，但仍从 chat 根压入 pipeline 身份并检查深度；
//   - agent 内的嵌套调用（当前上下文有 grant）：子 grant 与父 ceiling 取交集，压栈并检查循环/深度；
//   - 无上下文（直接调用/测试）：按根模式、以 pipeline:<fp> 为根。
func (s *Server) pipelineEntryState(ctx iris.Context, def pipeline.Definition) (pipelineExecState, error) {
	fp := definitionFingerprint(def)
	id := "pipeline:" + fp
	rootState := pipelineExecState{rootDef: true, stack: []string{id}, depth: 0, profile: "pipeline", agentPrefix: id}
	if ctx == nil {
		return rootState, nil
	}
	if isRootCompositeFromIris(ctx) {
		parent := toolGrant{Profile: "chat", AllowApproval: true, Stack: []string{"agent:chat"}, Depth: 0}
		if g, ok := currentToolGrantFromIris(ctx); ok {
			parent = g
		}
		entered, err := s.enterComposite(parent, id)
		if err != nil {
			return pipelineExecState{}, err
		}
		return pipelineExecState{rootDef: true, stack: entered.Stack, depth: entered.Depth, profile: "pipeline", agentPrefix: id}, nil
	}
	if parent, ok := currentToolGrantFromIris(ctx); ok {
		entered, err := s.enterComposite(parent, id)
		if err != nil {
			return pipelineExecState{}, err
		}
		ceiling := cloneToolGrant(parent)
		return pipelineExecState{rootDef: false, ceiling: &ceiling, stack: entered.Stack, depth: entered.Depth, profile: parent.Profile, agentPrefix: id}, nil
	}
	return rootState, nil
}

// jobEntryState 决定一次 run_job 工具调用的执行模式与复合身份（job:<id> 压栈/循环/深度检查）。
func (s *Server) jobEntryState(ctx iris.Context, jobID int64) (pipelineExecState, error) {
	id := fmt.Sprintf("job:%d", jobID)
	rootState := pipelineExecState{rootDef: true, stack: []string{id}, depth: 0, profile: "scheduled", agentPrefix: id}
	if ctx == nil {
		return rootState, nil
	}
	if isRootCompositeFromIris(ctx) {
		parent := toolGrant{Profile: "chat", AllowApproval: true, Stack: []string{"agent:chat"}, Depth: 0}
		if g, ok := currentToolGrantFromIris(ctx); ok {
			parent = g
		}
		entered, err := s.enterComposite(parent, id)
		if err != nil {
			return pipelineExecState{}, err
		}
		return pipelineExecState{rootDef: true, stack: entered.Stack, depth: entered.Depth, profile: "scheduled", agentPrefix: id}, nil
	}
	if parent, ok := currentToolGrantFromIris(ctx); ok {
		entered, err := s.enterComposite(parent, id)
		if err != nil {
			return pipelineExecState{}, err
		}
		ceiling := cloneToolGrant(parent)
		return pipelineExecState{rootDef: false, ceiling: &ceiling, stack: entered.Stack, depth: entered.Depth, profile: parent.Profile, agentPrefix: id}, nil
	}
	return rootState, nil
}

// execRunPipeline AI 工具入口：整条流程一次审批，按序执行（运行态在内存、
// 终态归档，步骤日志随结果落库）。结果回传步骤摘要 + 指定步骤的产出：
// 编排对调用方的价值是「取数 → 处理 → 拿回结果」，只回状态等于触发即忘。
// 完整输出与日志仍可经 GET /api/pipeline/runs/{id} 查询。
func execRunPipeline(s *Server, ctx iris.Context, args map[string]any) any {
	raw, err := json.Marshal(args)
	if err != nil {
		return map[string]any{"error": "invalid pipeline arguments"}
	}
	var def pipeline.Definition
	if err := json.Unmarshal(raw, &def); err != nil {
		return map[string]any{"error": "invalid pipeline definition: " + err.Error()}
	}
	if err := def.Validate(); err != nil {
		return map[string]any{"error": "invalid pipeline definition: " + err.Error()}
	}
	returnStep, _ := args["returnStep"].(string)
	if returnStep != "" && !definitionHasStep(def, returnStep) {
		return map[string]any{"error": fmt.Sprintf("returnStep %q is not a step id in this pipeline", returnStep)}
	}

	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	// 可选关联任务：只补一条 job_runs 历史，不读取/覆盖任务本身的 Definition
	var linkedJob *db.AIJob
	if jobID := aiJobIDFromArgs(args["jobId"]); jobID > 0 {
		job, err := s.db.GetAIJob(ctx.Request().Context(), orgID, userID, jobID)
		if err != nil {
			return map[string]any{"error": "load job failed: " + err.Error()}
		}
		if job == nil {
			return map[string]any{"error": fmt.Sprintf("job %d not found or not owned by current user", jobID)}
		}
		linkedJob = job
	}

	start := time.Now()
	runID := uuid.NewString()
	execState, stateErr := s.pipelineEntryState(ctx, def)
	if stateErr != nil {
		return map[string]any{"error": stateErr.Error()}
	}
	baseCtx := aiToolRunCtx(ctx)
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	results, runErr := s.runPipeline(withExecutionSource(withPipelineExecState(baseCtx, execState), events.SourceTool, "tool"), orgID, userID, runID, def)
	status, errMsg := "done", ""
	if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	if linkedJob != nil {
		stepsSummary := summarizeAIJobResults(results, runErr)
		dbStatus := "ok"
		if runErr != nil {
			dbStatus = "error: " + runErr.Error()
		}
		// 用独立 ctx：runCtx 可能已因超时/断连取消；不重复发通知（对话里已有回复）
		_ = s.db.MarkAIJobRunDetail(context.Background(), linkedJob.ID, db.AIJobRun{
			Status: dbStatus, Output: "[AI 对话触发] " + stepsSummary,
			TargetType: linkedJob.TargetType, PipelineRunID: runID,
			StepsSummary: stepsSummary, ErrMsg: errMsg,
			DurationMs: time.Since(start).Milliseconds(),
			FinishedAt: time.Now().Format("2006-01-02 15:04:05"),
		})
	}

	brief := make([]map[string]any, 0, len(results))
	for _, r := range results {
		brief = append(brief, map[string]any{
			"id": r.ID, "uses": r.Uses, "status": r.Status,
			"error": r.Error, "durationMs": r.DurationMs,
		})
	}
	out := map[string]any{
		"runId":  runID,
		"name":   def.Name,
		"status": status,
		"error":  errMsg,
		"steps":  brief,
		"note":   "其余步骤的完整输出与日志可用 GET /api/pipeline/runs/{id} 查询；断连后状态仍会落库",
	}
	// 默认回传最后一个成功步骤的产出（通常就是最终报告），returnStep 取中间步骤
	if picked := pickPipelineStep(results, returnStep); picked != nil {
		out["outputStep"] = picked.ID
		if picked.Output != nil {
			value, size, clipped := clipPipelineOutput(picked.Output)
			out["output"] = value
			out["outputBytes"] = size
			if clipped {
				out["outputTruncated"] = true
				out["note"] = fmt.Sprintf("产出超过 %d 字节，已截断；完整内容用 GET /api/pipeline/runs/{id} 查询或让该步输出更短", pipelineOutputBudget)
			}
		}
	}
	if linkedJob != nil {
		out["jobId"] = linkedJob.ID
		out["jobRunRecorded"] = true
	}
	return out
}

// pipelineOutputBudget 回传给模型的步骤产出上限：留出 runId/steps 摘要与
// JSON 包装的余量，使整条工具结果仍在 aiToolMaxResult 之内（超限会被降级，
// 反而把产出整个换掉）。
const pipelineOutputBudget = aiToolMaxResult - 1024

// definitionHasStep 判断 returnStep 是否为已声明步骤（执行前校验，避免白跑一遍）。
func definitionHasStep(def pipeline.Definition, stepID string) bool {
	for _, step := range def.Steps {
		if step.ID == stepID {
			return true
		}
	}
	return false
}

// pickPipelineStep 选出要回传产出的步骤：指定 id 时用它，否则取最后一个
// 成功且有产出的步骤（并行/分支流程里末尾可能是被跳过的步骤）。
func pickPipelineStep(results []pipeline.StepResult, stepID string) *pipeline.StepResult {
	if stepID != "" {
		for i := range results {
			if results[i].ID == stepID {
				return &results[i]
			}
		}
		return nil
	}
	for i := len(results) - 1; i >= 0; i-- {
		if results[i].Status == "ok" && results[i].Output != nil {
			return &results[i]
		}
	}
	return nil
}

// clipPipelineOutput 把产出压进预算：字符串按 rune 边界截断，其余类型先
// 序列化再判断（小对象原样返回，保留结构给模型直接引用字段）。
// 返回 (回传值, 原始字节数, 是否截断)。
func clipPipelineOutput(v any) (any, int, bool) {
	s, isText := v.(string)
	if !isText {
		b, err := json.Marshal(v)
		if err != nil || len(b) <= pipelineOutputBudget {
			return v, len(b), false
		}
		s = string(b)
	} else if len(s) <= pipelineOutputBudget {
		return v, len(s), false
	}
	return s[:clipRuneBoundary(s, pipelineOutputBudget)], len(s), true
}

// clipRuneBoundary 返回不超过 limit 字节的最大 rune 边界（避免切断多字节字符）。
func clipRuneBoundary(s string, limit int) int {
	cut := 0
	for i := range s {
		if i > limit {
			break
		}
		cut = i
	}
	return cut
}

// ============================================================
// 编排运行状态查询（客户端断开后仍可查到每步结果）
// ============================================================

func (s *Server) handlePipelineRunsList(ctx iris.Context) {
	limit := queryLimit(ctx)
	runs, err := s.db.ListPipelineRuns(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), limit)
	if err != nil {
		serverError(ctx, "list pipeline runs failed", err)
		return
	}
	writeOK(ctx, map[string]any{"runs": runs})
}

func (s *Server) handlePipelineRunGet(ctx iris.Context) {
	runID := ctx.Params().Get("id")
	run, ok, err := s.db.GetPipelineRun(ctx.Request().Context(), currentOrgID(ctx), currentUserID(ctx), runID)
	if err != nil {
		serverError(ctx, "get pipeline run failed", err)
		return
	}
	if !ok {
		writeFail(ctx, iris.StatusNotFound, CodeNotFound)
		return
	}
	// 运行中的步骤结果只在内存里（终态才归档），查详情时覆盖上去，
	// 让「立即执行」后的轮询与刷新也能看到当前进度与已产生的日志
	if snap, live := s.pipelineLive.snapshotWithLogs(runID); live {
		run.Status = snap.Status
		run.Steps = pipelineStepsJSON(snap.Steps)
	}
	writeOK(ctx, run)
}
