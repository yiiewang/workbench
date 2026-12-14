package server

import (
	"errors"
	"strings"
	"testing"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/pipeline"
)

// 站内信落地页必须是「那一次运行」的可寻址证据页：带 run id，失败时带步骤锚点。
// 退回任务详情（/jobs?id=）只应发生在没有运行行的时候。
func TestInboxRunLink(t *testing.T) {
	cases := []struct {
		name string
		res  aiJobRunResult
		want string
	}{
		{
			name: "带运行行成功",
			res:  aiJobRunResult{PipelineRunID: "run-abc", Steps: []pipeline.StepResult{{ID: "a", Status: "ok"}}},
			want: "/runs/run-abc",
		},
		{
			name: "带运行行失败落首个失败步骤",
			res: aiJobRunResult{PipelineRunID: "run-abc", Steps: []pipeline.StepResult{
				{ID: "fetch", Status: "ok"},
				{ID: "observe", Status: "failed"},
				{ID: "notify", Status: "skipped"},
			}},
			want: "/runs/run-abc?node=observe",
		},
		{
			name: "无运行行退回任务详情",
			res:  aiJobRunResult{},
			want: "/jobs?id=9",
		},
	}
	for _, c := range cases {
		if got := inboxRunLink(9, c.res); got != c.want {
			t.Errorf("%s: inboxRunLink = %q, want %q", c.name, got, c.want)
		}
	}
}

// 摘要取「结论段」而不是开头：模型输出常是「过程 → 结论」，截开头只会拿到第一项。
func TestInboxSummary(t *testing.T) {
	cases := []struct {
		name   string
		output string
		err    error
		want   string
	}{
		{
			name:   "结论段优先于开头",
			output: "- 处理了 3 个文件\n- 检查了依赖\n\n结论：今天没有需要处理的新变更",
			want:   "结论：今天没有需要处理的新变更",
		},
		{
			name:   "无结论段取最后一段",
			output: "第一步完成\n\n第二步完成\n\n全部处理完毕",
			want:   "全部处理完毕",
		},
		{
			name:   "代码围栏与标题符号被清掉",
			output: "## 概览\n\n```\ncmd output\n```\n\n结果：2 条待办已同步",
			want:   "结果：2 条待办已同步",
		},
		{
			name:   "失败取错误文本",
			output: "",
			err:    errors.New("model timeout"),
			want:   "model timeout",
		},
		{
			name:   "空输出返回空摘要",
			output: "   ",
			want:   "",
		},
	}
	for _, c := range cases {
		if got := inboxSummary(c.output, c.err); got != c.want {
			t.Errorf("%s: inboxSummary = %q, want %q", c.name, got, c.want)
		}
	}
}

// 摘要超长按 rune 截断并加省略号
func TestInboxSummaryTruncate(t *testing.T) {
	got := inboxSummary(strings.Repeat("长", inboxSummaryMax+10), nil)
	if r := []rune(got); len(r) != inboxSummaryMax+1 || !strings.HasSuffix(got, "…") {
		t.Fatalf("truncate length = %d, tail = %q", len(r), got)
	}
}

// SPA 深链前缀键："/runs/*" 命中 /runs 与 /runs/x，且不影响其它精确键。
func TestMatchRoutePrefix(t *testing.T) {
	s := &Server{cfg: &config.Config{Routes: map[string]string{
		"/jobs":    "__spa__",
		"/runs/*":  "__spa__",
		"/file":    "__spa__",
		"/index":   "__listdir__",
		"/oldpage": "/newpage",
	}}}

	cases := []struct {
		path   string
		want   string
		wantOK bool
	}{
		{"/jobs", "__spa__", true},
		{"/runs/abc123", "__spa__", true},
		// 前缀键只覆盖子路径：裸 /runs 没有对应页面，保持原样（404 比空白页好排查）
		{"/runs", "", false},
		{"/files", "", false},
		{"/file", "__spa__", true},
		{"/oldpage", "/newpage", true},
		{"/unknown", "", false},
	}
	for _, c := range cases {
		got, ok := s.matchRoute(c.path)
		if ok != c.wantOK || got != c.want {
			t.Errorf("matchRoute(%q) = (%q, %v), want (%q, %v)", c.path, got, ok, c.want, c.wantOK)
		}
	}
}
