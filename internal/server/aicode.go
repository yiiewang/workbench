package server

// run_code：把模型给出的脚本丢进一次性 docker 容器执行。
//
// 与其它内置工具的根本区别：其它工具"在用户目录里读写"，它"在一台一次性
// 机器上跑代码"。隔离全部交给容器——无网络、只读根文件系统、cap-drop ALL、
// pids/内存/CPU 上限；容器只挂载用户根目录（=/work）与只读的脚本目录。
//
// 注册是条件式的：ai.code.enabled=false、docker 缺失或镜像不存在时工具不进
// 工具表，模型看不见这个能力（不是运行时报错）。探测只在启动时做一次。

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/config"
)

const (
	// aiCodeMaxTimeout 单次执行超时上限（秒）
	aiCodeMaxTimeout = 600
	// aiCodeMaxScriptBytes 脚本正文上限
	aiCodeMaxScriptBytes = 256 * 1024
	// aiCodeMaxOutputBytes 输出硬上限：工具结果总上限 16KB，留出 JSON 包装余量
	// （与 aiReadFileMaxBytes 同口径），超出的部分让模型自己写文件
	aiCodeMaxOutputBytes = 12 * 1024
	// aiCodeProbeTimeout 启动探测 docker / 镜像的时限
	aiCodeProbeTimeout = 5 * time.Second
	// aiCodeKillTimeout 超时后 docker kill 的兜底时限
	aiCodeKillTimeout = 10 * time.Second
)

// aiCodeInterpreter 解释器白名单项：容器内可执行文件 + 脚本落盘文件名。
// 白名单写死而不是配置：一个镜像里就这两个运行时，多一层配置只会让模型猜。
type aiCodeInterpreter struct {
	bin  string
	file string
}

var aiCodeInterpreters = map[string]aiCodeInterpreter{
	"python3": {bin: "python3", file: "main.py"},
	"node":    {bin: "node", file: "main.mjs"},
}

// codeSandboxState 启动探测结果：不可用时 reason 进错误文案
type codeSandboxState struct {
	ready  bool
	reason string
}

// initCodeSandbox 启动探测：配置开启时检查 docker 命令与沙箱镜像。
// 任一缺失只 warn 并停用工具，不影响其它功能。
func (s *Server) initCodeSandbox() {
	cfg := s.cfg.AI.Code
	if !cfg.Ready() {
		s.codeSandbox.reason = "ai.code.enabled 未开启"
		return
	}
	if _, err := exec.LookPath("docker"); err != nil {
		s.codeSandbox.reason = "docker 命令不存在"
		slog.Warn("run_code disabled", "reason", s.codeSandbox.reason)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), aiCodeProbeTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", cfg.Image).CombinedOutput()
	if err != nil {
		s.codeSandbox.reason = fmt.Sprintf("沙箱镜像 %s 不可用（%s）", cfg.Image, firstLine(string(out)))
		slog.Warn("run_code disabled", "reason", s.codeSandbox.reason, "hint", "make sandbox-image")
		return
	}
	s.codeSandbox.ready = true
	slog.Info("run_code sandbox ready", "image", cfg.Image, "network", cfg.Network)
}

// codeTool run_code 工具定义；沙箱不可用时返回 nil（模型看不到该工具）。
// NeedApproval：执行任意代码等同于写权限，沿用写类工具的审批链路。
func (s *Server) codeTool() *aiTool {
	if !s.codeSandbox.ready {
		return nil
	}
	return &aiTool{
		Name: "run_code",
		Desc: "在 docker 沙箱里执行一段 Python 或 Node 脚本，用于枚举、搜索、数值验证这类需要真实计算的任务（不是估算）。" +
			"容器无网络、根文件系统只读，工作目录 /work 就是你的文件根目录（与 path 参数里的 / 是同一个地方）：" +
			"脚本用相对路径或 /work 写出的文件会直接出现在文件浏览器里。" +
			"标准输出与错误合计有字节上限（默认约 8KB，超出部分丢弃并标记 truncated），大结果请写进文件再用 read_file 分段读。执行前需要用户在界面上确认",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"interpreter": map[string]any{
					"type":        "string",
					"enum":        codeInterpreterIDs(),
					"description": "运行时：python3（数值计算推荐）或 node",
				},
				"code": map[string]any{
					"type":        "string",
					"description": "完整脚本正文（python3 存为 main.py，node 存为 main.mjs）",
				},
				"timeout_seconds": map[string]any{
					"type":        "integer",
					"description": "可选：超时秒数，默认 60，上限 600",
				},
			},
			"required": []string{"interpreter", "code"},
		},
		NeedApproval: true,
		Exec:         execRunCode,
	}
}

// codeInterpreterIDs 白名单解释器 id（排序后作 enum，顺序稳定）
func codeInterpreterIDs() []string {
	out := make([]string, 0, len(aiCodeInterpreters))
	for id := range aiCodeInterpreters {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// aiCodeResult 执行结果：正文即交付物，字段名对模型自解释
type aiCodeResult struct {
	ExitCode   int    `json:"exit_code"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"duration_ms"`
	TimedOut   bool   `json:"timed_out,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
}

// execRunCode 校验参数 → 落脚本 → 起容器 → 汇总输出。
// 任何环境级失败都以 {"error": ...} 回传模型（模型据此向用户解释），不中断对话。
func execRunCode(s *Server, ctx iris.Context, args map[string]any) any {
	if !s.codeSandbox.ready {
		return map[string]any{"error": "run_code 不可用：" + s.codeSandbox.reason}
	}
	id, _ := args["interpreter"].(string)
	id = strings.TrimSpace(id)
	interp, ok := aiCodeInterpreters[id]
	if !ok {
		return map[string]any{"error": "不支持的 interpreter " + strconv.Quote(id) + "（可选 python3 / node）"}
	}
	code, _ := args["code"].(string)
	if strings.TrimSpace(code) == "" {
		return map[string]any{"error": "code is required"}
	}
	if len(code) > aiCodeMaxScriptBytes {
		return map[string]any{"error": fmt.Sprintf("脚本过大（上限 %d 字节）", aiCodeMaxScriptBytes)}
	}
	workDir := s.userRoot(ctx)
	if workDir == "" {
		return map[string]any{"error": "无法定位用户文件根目录"}
	}

	scriptDir, err := os.MkdirTemp("", "wb-code-")
	if err != nil {
		return map[string]any{"error": "创建脚本临时目录失败：" + err.Error()}
	}
	defer os.RemoveAll(scriptDir)
	if err := os.WriteFile(filepath.Join(scriptDir, interp.file), []byte(code), 0644); err != nil {
		return map[string]any{"error": "写入脚本失败：" + err.Error()}
	}

	timeout := codeTimeout(s.cfg.AI.Code, args)
	res, err := s.runCodeSandbox(toolRunContext(ctx), s.cfg.AI.Code, workDir, scriptDir, interp, timeout)
	if err != nil {
		// 日志只记解释器与时长，不落脚本正文（可能很大且含用户数据）
		slog.Warn("run_code failed", "org", currentOrgID(ctx), "user", currentUserID(ctx),
			"interpreter", id, "err", err)
		return map[string]any{"error": err.Error()}
	}
	slog.Info("run_code executed", "org", currentOrgID(ctx), "user", currentUserID(ctx),
		"interpreter", id, "exit", res.ExitCode, "ms", res.DurationMs,
		"timedOut", res.TimedOut, "truncated", res.Truncated)
	return res
}

// toolRunContext 取工具执行上下文：合成 ctx（定时任务）没有真实请求时退回后台
func toolRunContext(ctx iris.Context) context.Context {
	if req := ctx.Request(); req != nil {
		if c := req.Context(); c != nil {
			return c
		}
	}
	return context.Background()
}

// codeTimeout 解析超时：参数优先，夹到配置默认值与硬上限之间
func codeTimeout(cfg config.CodeConfig, args map[string]any) time.Duration {
	seconds := cfg.TimeoutSeconds
	if seconds <= 0 {
		seconds = 60
	}
	if v, ok := args["timeout_seconds"]; ok && v != nil {
		if n, ok := argIntValue(v); ok && n > 0 {
			seconds = n // 允许下调与上调，硬上限统一在下面夹
		}
	}
	if seconds > aiCodeMaxTimeout {
		seconds = aiCodeMaxTimeout
	}
	return time.Duration(seconds) * time.Second
}

// argIntValue 模型给的数字可能是 JSON number 也可能是字符串
func argIntValue(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case string:
		if parsed, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

// codeOutputLimit 输出上限：配置值夹到硬上限
func codeOutputLimit(cfg config.CodeConfig) int {
	limit := cfg.MaxOutputBytes
	if limit <= 0 {
		limit = 8 * 1024
	}
	if limit > aiCodeMaxOutputBytes {
		limit = aiCodeMaxOutputBytes
	}
	return limit
}

// runCodeSandbox 起容器执行一次。
func (s *Server) runCodeSandbox(ctx context.Context, cfg config.CodeConfig, workDir, scriptDir string,
	interp aiCodeInterpreter, timeout time.Duration) (aiCodeResult, error) {
	name := "wb-code-" + uuid.NewString()
	out := newCodeOutput(codeOutputLimit(cfg))

	cmd := exec.Command("docker", codeDockerArgs(cfg, name, workDir, scriptDir, interp)...)
	start := time.Now()
	// 超时必须显式 docker kill：CLI 被杀不会带走容器，只杀 CLI 会漏一个还在跑的容器
	// （--rm 只在容器自己退出时生效）。
	//
	// 沙箱超时统一按"没跑完"报错，不给模型残留的半截结果。
	timedOut, err := execCodeProcess(ctx, cmd, out, timeout, func() { killCodeContainer(name) })
	// 进程起来了就算有结果：脚本非零退出（Python 异常、断言失败）是正常产出，
	// stdout/stderr 必须回给模型；只有压根没跑起来才是环境错误。
	if err != nil && cmd.ProcessState == nil {
		return aiCodeResult{}, fmt.Errorf("执行 docker 失败：%w", err)
	}

	res := aiCodeResult{
		Stdout:     out.stdout.String(),
		Stderr:     out.stderr.String(),
		DurationMs: time.Since(start).Milliseconds(),
		TimedOut:   timedOut,
		Truncated:  out.truncated,
	}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}
	return res, nil
}

// execCodeProcess 起进程、按超时回收、收集输出（stdout/stderr 写入 out）。
// 与 docker 解耦以便单测：测试用 sh 起进程验证超时与截断。
// onTimeout 在超时时调用（沙箱传 docker kill，把容器带走）。
func execCodeProcess(ctx context.Context, cmd *exec.Cmd, out *codeOutput, timeout time.Duration, onTimeout func()) (timedOut bool, err error) {
	cmd.Stdout = out.writer(&out.stdout)
	cmd.Stderr = out.writer(&out.stderr)
	// 独立进程组：兜底清理时连同派生子进程一起收掉
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return false, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case err := <-done:
		return false, err
	case <-runCtx.Done():
		if onTimeout != nil {
			onTimeout()
		}
		select {
		case <-done:
		case <-time.After(aiCodeKillTimeout):
			// 仍未退出：按进程组强制收尾，避免 goroutine 与句柄泄漏
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			<-done
		}
		return true, nil
	}
}

// killCodeContainer 超时后停机：独立后台 ctx，不受已超时的运行上下文影响
func killCodeContainer(name string) {
	ctx, cancel := context.WithTimeout(context.Background(), aiCodeKillTimeout)
	defer cancel()
	_ = exec.CommandContext(ctx, "docker", "kill", name).Run()
}

// codeDockerArgs 组装 docker run 参数：隔离项集中在此，便于一处审计。
func codeDockerArgs(cfg config.CodeConfig, name, workDir, scriptDir string, interp aiCodeInterpreter) []string {
	network := "none"
	if cfg.Network {
		network = "bridge"
	}
	mem := cfg.MemoryMB
	if mem <= 0 {
		mem = 512
	}
	cpus := cfg.CPUs
	if cpus <= 0 {
		cpus = 1
	}
	heapMB := mem * 3 / 4
	if heapMB < 64 {
		heapMB = 64
	}
	return []string{
		"run", "--rm",
		"--name", name,
		"--network", network,
		// 根文件系统只读 + 可写的 /tmp（解释器缓存、临时文件都落这里）
		"--read-only",
		"--tmpfs", "/tmp:rw,nosuid,nodev,size=64m",
		// 以宿主同 uid 运行：容器内写出的文件在宿主机上归属一致，不产生 root 孤儿文件
		"--user", codeRunUser(),
		"--memory", fmt.Sprintf("%dm", mem),
		"--memory-swap", fmt.Sprintf("%dm", mem),
		"--cpus", strconv.FormatFloat(cpus, 'f', -1, 64),
		"--pids-limit", "128",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--env", "HOME=/tmp",
		"--env", "PYTHONDONTWRITEBYTECODE=1",
		"--env", "NODE_OPTIONS=--max-old-space-size=" + strconv.Itoa(heapMB),
		// 用户根目录可写（产物直接进文件浏览器），脚本目录只读
		"-v", workDir + ":/work",
		"-v", scriptDir + ":/sandbox:ro",
		"-w", "/work",
		cfg.Image,
		interp.bin, "/sandbox/" + interp.file,
	}
}

// codeRunUser 容器内 uid:gid —— 与 workbench 进程一致，避免产物变成别人的文件
func codeRunUser() string {
	return fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
}

// codeOutput stdout+stderr 共享一个字节预算：两路各占一份会翻倍撑爆上下文
type codeOutput struct {
	mu        sync.Mutex
	limit     int
	used      int
	truncated bool
	stdout    bytes.Buffer
	stderr    bytes.Buffer
}

func newCodeOutput(limit int) *codeOutput {
	return &codeOutput{limit: limit}
}

func (o *codeOutput) writer(dst *bytes.Buffer) *codeStreamWriter {
	return &codeStreamWriter{out: o, dst: dst}
}

type codeStreamWriter struct {
	out *codeOutput
	dst *bytes.Buffer
}

// Write 按剩余预算写入；超出部分丢弃并置 truncated（不报错，脚本照常跑完）
func (w *codeStreamWriter) Write(p []byte) (int, error) {
	w.out.mu.Lock()
	defer w.out.mu.Unlock()
	remain := w.out.limit - w.out.used
	if remain <= 0 {
		w.out.truncated = true
		return len(p), nil
	}
	if len(p) > remain {
		w.dst.Write(p[:remain])
		w.out.used = w.out.limit
		w.out.truncated = true
		return len(p), nil
	}
	w.dst.Write(p)
	w.out.used += len(p)
	return len(p), nil
}

// firstLine 取命令输出的第一行非空文本（错误文案用）
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return truncateStr(line, 160)
		}
	}
	return "无输出"
}
