package server

// create_task 时间窗默认值：未给开始取当前时刻、未给截止取开始 + 1 小时（跨零点顺延）。

import (
	"testing"
	"time"
)

func TestResolveTaskWindow(t *testing.T) {
	now := time.Date(2026, 12, 1, 17, 35, 0, 0, time.Local)

	ok := []struct {
		name                         string
		sched, sTime, due, dTime     string
		wantS, wantST, wantD, wantDT string
	}{
		{"全部省略：现在 → +1 小时", "", "", "", "", "2026-12-01", "17:35", "2026-12-01", "18:35"},
		{"只给日期：截止同日且无精确时刻", "2026-12-03", "", "", "", "2026-12-03", "", "2026-12-03", ""},
		{"跨零点：23:30 → 次日 00:30", "2026-12-01", "23:30", "", "", "2026-12-01", "23:30", "2026-12-02", "00:30"},
		{"显式截止不被默认值覆盖", "2026-12-01", "09:00", "2026-12-05", "12:00", "2026-12-01", "09:00", "2026-12-05", "12:00"},
		{"只给开始时刻：截止 = 开始 + 1h", "2026-12-02", "10:00", "", "", "2026-12-02", "10:00", "2026-12-02", "11:00"},
		{"00:00 归一为空串（无精确提醒）", "2026-12-04", "00:00", "2026-12-04", "00:00", "2026-12-04", "", "2026-12-04", ""},
	}
	for _, c := range ok {
		gotS, gotST, gotD, gotDT, err := resolveTaskWindow(c.sched, c.sTime, c.due, c.dTime, now)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", c.name, err)
		}
		if gotS != c.wantS || gotST != c.wantST || gotD != c.wantD || gotDT != c.wantDT {
			t.Fatalf("%s: got (%s,%q,%s,%q), want (%s,%q,%s,%q)",
				c.name, gotS, gotST, gotD, gotDT, c.wantS, c.wantST, c.wantD, c.wantDT)
		}
	}

	bad := []struct{ name, sched, sTime, due, dTime string }{
		{"日期格式非法", "2026/12/01", "", "", ""},
		{"时刻格式非法", "", "9点", "", ""},
		{"开始晚于截止", "2026-12-05", "", "2026-12-01", ""},
	}
	for _, c := range bad {
		if _, _, _, _, err := resolveTaskWindow(c.sched, c.sTime, c.due, c.dTime, now); err == nil {
			t.Fatalf("%s: expected error, got nil", c.name)
		}
	}
}
