package procdata

import "testing"

// 载荷子树按目录边界匹配：/workbenchish 不算，缺前导斜杠也能认
func TestInPayload(t *testing.T) {
	cases := map[string]bool{
		"/workbench/jobs/12/snapshot.json":      true,
		"/workbench/pipelines/run-1/steps.json": true,
		"/workbench/sessions/qa-1.md":           true,
		"/workbench/skills/demo/SKILL.md":       true,
		"/runs/_pipeline/run-1/steps.json":      true,
		"workbench/pipelines/run-1/steps.json":  true, // 无前导斜杠
		"/notes/force/2026-12-18/collect.md":    false,
		"/ai/2026-12-14-主题.md":                  false,
		"/workbenchish/a.md":                    false, // 不是同一目录边界
		"/workbench":                            false, // 根目录本身
	}
	for rel, want := range cases {
		if got := InPayload(rel); got != want {
			t.Errorf("InPayload(%q) = %v, want %v", rel, got, want)
		}
	}
}

// 载荷子树只留 memory.md：步骤 JSON / 日志 / 快照都不进索引，成品照常进
func TestIndexableRel(t *testing.T) {
	cases := map[string]bool{
		"/workbench/pipelines/run-1/steps.json":   false,
		"/workbench/pipelines/run-1/memory.md":    true,
		"/runs/_pipeline/run-1/steps.json":        false,
		"/runs/_pipeline/run-1/memory.md":         true,
		"/workbench/jobs/12/snapshot.json":        false,
		"/workbench/sessions/qa-1/summary.txt":    false,
		"/workbench/skills/demo/SKILL.md":         false, // 技能包也不进索引
		"/notes/force-2026/2026-12-18/collect.md": true,
		"/ai/2026-12-14-主题.md":                    true,
	}
	for rel, want := range cases {
		if got := IndexableRel(rel); got != want {
			t.Errorf("IndexableRel(%q) = %v, want %v", rel, got, want)
		}
	}
}

// 运行目录只清理这两类根
func TestRunRoots(t *testing.T) {
	roots := RunRoots()
	if len(roots) != 2 || roots[0] != Pipelines || roots[1] != RunDetails {
		t.Fatalf("RunRoots() = %v", roots)
	}
}
