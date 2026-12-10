package server

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
)

// 沙箱不可用时工具不注册：模型看不到未启用的能力（不是运行时报错）
func TestCodeToolRegistration(t *testing.T) {
	s := &Server{}
	if s.codeTool() != nil {
		t.Fatal("run_code must not be registered when sandbox is not ready")
	}
	for _, tool := range s.allTools() {
		if tool.Name == "run_code" {
			t.Fatal("allTools must not include run_code while sandbox is not ready")
		}
	}

	s.codeSandbox = codeSandboxState{ready: true}
	tool := s.codeTool()
	if tool == nil || !tool.NeedApproval {
		t.Fatal("run_code must require approval once sandbox is ready")
	}
	props, _ := tool.Params["properties"].(map[string]any)
	interp, _ := props["interpreter"].(map[string]any)
	enum, _ := interp["enum"].([]string)
	if strings.Join(enum, ",") != "node,python3" {
		t.Fatalf("interpreter enum = %v, want [node python3]", enum)
	}
}

// 容器参数：隔离项一个都不能少（改动时先看这组断言）
func TestCodeDockerArgsIsolation(t *testing.T) {
	cfg := config.CodeConfig{Image: "cloaks/workbench-sandbox:latest", MemoryMB: 256, CPUs: 0.5}
	joined := strings.Join(codeDockerArgs(cfg, "wb-code-x", "/data/work", "/tmp/script", aiCodeInterpreters["python3"]), " ")
	for _, want := range []string{
		"--network none",
		"--read-only",
		"--tmpfs /tmp:rw,nosuid,nodev,size=64m",
		"--memory 256m",
		"--cpus 0.5",
		"--pids-limit 128",
		"--cap-drop ALL",
		"--security-opt no-new-privileges",
		"-v /data/work:/work",
		"-v /tmp/script:/sandbox:ro",
		"-w /work",
		"cloaks/workbench-sandbox:latest python3 /sandbox/main.py",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("docker args missing %q:\n%s", want, joined)
		}
	}

	cfg.Network = true
	joined = strings.Join(codeDockerArgs(cfg, "n", "/w", "/s", aiCodeInterpreters["node"]), " ")
	if !strings.Contains(joined, "--network bridge") || strings.Contains(joined, "--network none") {
		t.Fatalf("network=true must switch to bridge:\n%s", joined)
	}
	if !strings.Contains(joined, "node /sandbox/main.mjs") {
		t.Fatalf("node interpreter must run main.mjs:\n%s", joined)
	}
}

func TestCodeTimeout(t *testing.T) {
	cfg := config.CodeConfig{TimeoutSeconds: 30}
	cases := []struct {
		name string
		args map[string]any
		want time.Duration
	}{
		{"default from config", nil, 30 * time.Second},
		{"param wins", map[string]any{"timeout_seconds": float64(5)}, 5 * time.Second},
		{"string number", map[string]any{"timeout_seconds": "12"}, 12 * time.Second},
		{"clamped to hard limit", map[string]any{"timeout_seconds": float64(99999)}, aiCodeMaxTimeout * time.Second},
		{"zero falls back to config", map[string]any{"timeout_seconds": float64(0)}, 30 * time.Second},
	}
	for _, c := range cases {
		if got := codeTimeout(cfg, c.args); got != c.want {
			t.Fatalf("%s: codeTimeout = %s, want %s", c.name, got, c.want)
		}
	}
	// 配置缺省为 0 时退回 60 秒
	if got := codeTimeout(config.CodeConfig{}, nil); got != 60*time.Second {
		t.Fatalf("zero config timeout = %s, want 60s", got)
	}
}

func TestCodeOutputLimit(t *testing.T) {
	cases := map[int]int{0: 8 * 1024, 4096: 4096, 1 << 20: aiCodeMaxOutputBytes}
	for in, want := range cases {
		if got := codeOutputLimit(config.CodeConfig{MaxOutputBytes: in}); got != want {
			t.Fatalf("codeOutputLimit(%d) = %d, want %d", in, got, want)
		}
	}
}

// stdout 与 stderr 共享同一份预算，避免两路各占一份翻倍撑爆上下文
func TestCodeOutputSharedBudget(t *testing.T) {
	out := newCodeOutput(10)
	if _, err := out.writer(&out.stdout).Write([]byte("123456")); err != nil {
		t.Fatal(err)
	}
	if _, err := out.writer(&out.stderr).Write([]byte("abcdefgh")); err != nil {
		t.Fatal(err)
	}
	if got := out.stdout.String(); got != "123456" {
		t.Fatalf("stdout = %q", got)
	}
	if got := out.stderr.String(); got != "abcd" {
		t.Fatalf("stderr = %q, want first 4 bytes", got)
	}
	if !out.truncated || out.used != 10 {
		t.Fatalf("truncated = %v, used = %d, want true/10", out.truncated, out.used)
	}
}

// 超时回收：进程必须被杀掉且及时返回，不能等它自己跑完
func TestExecCodeProcessTimeout(t *testing.T) {
	out := newCodeOutput(1024)
	cmd := exec.Command("sh", "-c", "sleep 5")
	killed := false
	start := time.Now()
	timedOut, err := execCodeProcess(context.Background(), cmd, out, 200*time.Millisecond, func() {
		killed = true
		_ = cmd.Process.Kill()
	})
	if err != nil {
		t.Fatalf("execCodeProcess err = %v", err)
	}
	if !timedOut || !killed {
		t.Fatalf("timedOut = %v, killed = %v, want both true", timedOut, killed)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("timeout took %s, process was not reclaimed", elapsed)
	}
}

// 正常退出：输出进 stdout，非零退出码照常返回（脚本报错是正常产出）
func TestExecCodeProcessExitCode(t *testing.T) {
	out := newCodeOutput(1024)
	cmd := exec.Command("sh", "-c", "echo boom >&2; exit 3")
	timedOut, err := execCodeProcess(context.Background(), cmd, out, 5*time.Second, nil)
	if timedOut {
		t.Fatal("unexpected timeout")
	}
	if err == nil {
		t.Fatal("non-zero exit must surface as error from Wait")
	}
	if got := out.stderr.String(); !strings.Contains(got, "boom") {
		t.Fatalf("stderr = %q, want to contain boom", got)
	}
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 3 {
		t.Fatalf("exit code = %v, want 3", cmd.ProcessState)
	}
}

// 沙箱未启用时执行必须直接在参数校验阶段被拒绝（不触碰 docker）
func TestExecRunCodeRequiresSandbox(t *testing.T) {
	s := &Server{}
	got, ok := execRunCode(s, nil, map[string]any{"interpreter": "python3", "code": "print(1)"}).(map[string]any)
	if !ok {
		t.Fatal("run_code must return a map")
	}
	if msg, _ := got["error"].(string); !strings.Contains(msg, "不可用") {
		t.Fatalf("error = %q, want sandbox unavailable", msg)
	}
}
