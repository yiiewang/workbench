package pipeline

// FORCE 大会三日推送的端到端验收（引擎级）：真实 Definition 形态（llm 与工具用桩替身，
// 不调模型、不发信），覆盖 12/16、12/17 仅本人、12/18 收官抄送 6 人：
//   - condition/eval 判定日期，is_early_day / is_final_day 互斥，两个 send_email 步每次只跑一个
//   - skipped 分支带 skippedBy=if + skipReason，运行视图据此标 false 并灰化
//   - 文件步骤的 path 展开 run.date（12/16 与 12/18 各自落盘目录）

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

type forceSent struct {
	StepID  string
	Subject string
	Body    string
	CC      any
}

func forceDefinition(cc []any) Definition {
	return Definition{
		Name:       "FORCE 大会三日推送",
		AllowWrite: []string{"mcp_exa-websearch_web_search_exa", "write_file", "send_email"},
		Steps: []Step{
			{ID: "collect", Uses: "llm", With: map[string]any{
				"maxRounds": 5,
				"prompt":    "今天是 {{ run.date }}（{{ run.weekday }}），检索当日情报",
				"tools":     []any{"mcp_exa-websearch_web_search_exa"},
			}},
			{ID: "persist", Uses: "tool/write_file", Needs: []string{"collect"}, With: map[string]any{
				"path":    "/notes/force-2026/{{ run.date }}/collect.md",
				"content": "{{ steps.collect.output }}",
			}},
			{ID: "is_final_day", Uses: "condition/eval", Needs: []string{"persist"}, With: map[string]any{
				"expr": "{{ run.date }} eq '2026-12-18'",
			}},
			{ID: "is_early_day", Uses: "condition/eval", Needs: []string{"persist"}, With: map[string]any{
				"expr": "{{ run.date }} neq '2026-12-18'",
			}},
			{ID: "route", Uses: "transform/map", Needs: []string{"is_final_day"}, With: map[string]any{
				"pass":    "{{ steps.is_final_day.pass }}",
				"cc":      cc,
				"subject": "【FORCE大会】12/18 收官总结与三日复盘",
			}},
			{ID: "digest", Uses: "llm", Needs: []string{"route", "is_early_day"}, With: map[string]any{
				"prompt": "读取已落盘的过程稿并整合：{{ steps.persist.output }}",
				"tools":  []any{"read_file", "search_files"},
			}},
			{ID: "publish", Uses: "tool/write_file", Needs: []string{"digest"}, With: map[string]any{
				"path":    "/notes/force-2026/{{ run.date }}/push.md",
				"content": "{{ steps.digest.output }}",
			}},
			{ID: "send_early", Uses: "tool/send_email", Needs: []string{"publish", "is_early_day"},
				If: "{{ steps.is_early_day.pass }}", With: map[string]any{
					"subject": "【FORCE大会】{{ run.date }} 发布进度速报",
					"body":    "{{ steps.digest.output }}",
				}},
			{ID: "send_final", Uses: "tool/send_email", Needs: []string{"publish", "route"},
				If: "{{ steps.is_final_day.pass }}", With: map[string]any{
					"subject": "{{ steps.route.subject }}",
					"body":    "{{ steps.digest.output }}",
					"cc":      "{{ steps.route.cc }}",
				}},
		},
	}
}

func TestForceScenarioEndToEnd(t *testing.T) {
	cc := []any{
		"274305882@qq.com", "95654958@qq.com", "812869554@qq.com",
		"sue@haotianxb.com", "2649815470@qq.com", "1847778213@qq.com",
	}
	def := forceDefinition(cc)
	if err := def.Validate(); err != nil {
		t.Fatalf("FORCE definition invalid: %v", err)
	}

	for _, tc := range []struct {
		day      int
		wantSend string
		skipped  string
	}{
		{16, "send_early", "send_final"},
		{17, "send_early", "send_final"},
		{18, "send_final", "send_early"},
	} {
		date := fmt.Sprintf("2026-12-%02d", tc.day)
		var sent []forceSent
		paths := map[string]string{}
		runner := NewRunner(func(_ context.Context, stepID, kind, name string, args map[string]any, _ *RunContext) (any, error) {
			switch {
			case kind == "llm":
				if !strings.Contains(fmt.Sprint(args["prompt"]), date) {
					t.Errorf("12/%d prompt missing %s: %v", tc.day, date, args["prompt"])
				}
				return "当日情报正文", nil
			case kind == "tool" && name == "write_file":
				path, _ := args["path"].(string)
				paths[stepID] = path
				return map[string]any{"ok": true, "path": path}, nil
			case kind == "tool" && name == "send_email":
				subject, _ := args["subject"].(string)
				body, _ := args["body"].(string)
				sent = append(sent, forceSent{StepID: stepID, Subject: subject, Body: body, CC: args["cc"]})
				return map[string]any{"ok": true}, nil
			default:
				return map[string]any{"ok": true}, nil
			}
		}, nil)

		rctx := NewRunContext(1, 2)
		rctx.StartedAt = time.Date(2026, 12, tc.day, 14, 0, 0, 0, time.Local)
		results, err := runner.Run(context.Background(), def, rctx)
		if err != nil {
			t.Fatalf("12/%d run: %v", tc.day, err)
		}
		byID := make(map[string]StepResult, len(results))
		for _, r := range results {
			byID[r.ID] = r
		}

		// 落盘路径按 run.date 分目录：过程稿与成品各一份
		if got := paths["persist"]; got != "/notes/force-2026/"+date+"/collect.md" {
			t.Fatalf("12/%d persist path = %q", tc.day, got)
		}
		if got := paths["publish"]; got != "/notes/force-2026/"+date+"/push.md" {
			t.Fatalf("12/%d publish path = %q", tc.day, got)
		}

		// 每次运行只发一封邮件：没被 if 关掉的那一支执行，另一支 skipped 带原因
		if len(sent) != 1 || sent[0].StepID != tc.wantSend {
			t.Fatalf("12/%d sent = %+v, want exactly one from %s", tc.day, sent, tc.wantSend)
		}
		sk := byID[tc.skipped]
		if sk.Status != "skipped" || sk.SkippedBy != "if" || !strings.Contains(sk.SkipReason, "false") {
			t.Fatalf("12/%d %s = %+v, want skipped by if with false reason", tc.day, tc.skipped, sk)
		}
		if sk.SkipReason == "" || !strings.HasPrefix(sk.SkipReason, "{{ steps.") {
			t.Fatalf("12/%d skipReason = %q", tc.day, sk.SkipReason)
		}

		wantPassFinal := tc.day == 18
		final, _ := byID["is_final_day"].Output.(map[string]any)
		early, _ := byID["is_early_day"].Output.(map[string]any)
		if final["pass"] != wantPassFinal || early["pass"] != !wantPassFinal {
			t.Fatalf("12/%d verdicts: final=%v early=%v", tc.day, final["pass"], early["pass"])
		}
		if final["reason"] == "" {
			t.Fatalf("12/%d condition reason empty", tc.day)
		}

		if tc.day < 18 {
			// 前两天：只发本人，不带 cc，主题是当日速报
			if sent[0].CC != nil {
				t.Fatalf("12/%d cc = %v, want none", tc.day, sent[0].CC)
			}
			if want := "【FORCE大会】" + date + " 发布进度速报"; sent[0].Subject != want {
				t.Fatalf("12/%d subject = %q, want %q", tc.day, sent[0].Subject, want)
			}
		} else {
			// 12/18：三天收官，cc 为 route 产出的 6 位联系人
			raw, _ := sent[0].CC.(string)
			var got []string
			if err := json.Unmarshal([]byte(raw), &got); err != nil {
				t.Fatalf("12/18 cc = %v (%v), want JSON array text", sent[0].CC, err)
			}
			if len(got) != 6 {
				t.Fatalf("12/18 cc = %v, want 6 addresses", got)
			}
			for i, addr := range cc {
				if got[i] != addr {
					t.Fatalf("12/18 cc[%d] = %q, want %v", i, got[i], addr)
				}
			}
			if want := "【FORCE大会】12/18 收官总结与三日复盘"; sent[0].Subject != want {
				t.Fatalf("12/18 subject = %q, want %q", sent[0].Subject, want)
			}
		}
	}
}
