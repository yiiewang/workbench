package server

// 任务的「打扰预算」：由 runner 强制执行，不靠模型自觉。
//
// 配置藏在任务已有的 context_json 里（不新增列、不新增页面）：
//
//	{"policy": {"quota": {"perDay": 3}, "quiet": ["23:00", "08:00"]}}
//
//   - quota.perDay：今天最多跑几次；达到上限后 cron 触发的这一轮直接跳过（不写 run、不发信）
//   - quiet：静默时段，支持跨天（[23:00, 08:00]）；命中时 cron 触发跳过
//
// 手动「立即执行」不受这两条限制：那是人当下的要求，不是打扰。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/db"
)

// aiJobPolicy 任务策略（context_json.policy）
type aiJobPolicy struct {
	Quota *struct {
		PerDay int `json:"perDay"`
	} `json:"quota,omitempty"`
	Quiet []string `json:"quiet,omitempty"`
}

// jobPolicyFromContext 从 context_json 里取 policy；没有或格式不对返回 nil（不改变行为）
func jobPolicyFromContext(raw json.RawMessage) *aiJobPolicy {
	if len(raw) == 0 {
		return nil
	}
	var wrapper struct {
		Policy *aiJobPolicy `json:"policy"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil
	}
	return wrapper.Policy
}

// inQuiet 判断 now 是否落在静默时段；返回命中的区间用于日志
func (p *aiJobPolicy) inQuiet(now time.Time) (bool, string) {
	if p == nil || len(p.Quiet) != 2 {
		return false, ""
	}
	start, ok1 := parseHHMM(p.Quiet[0])
	end, ok2 := parseHHMM(p.Quiet[1])
	if !ok1 || !ok2 || start == end {
		return false, ""
	}
	cur := now.Hour()*60 + now.Minute()
	label := fmt.Sprintf("静默时段 %s–%s", p.Quiet[0], p.Quiet[1])
	if start < end {
		return cur >= start && cur < end, label
	}
	// 跨天：[23:00, 08:00) = [23:00, 24:00) ∪ [00:00, 08:00)
	return cur >= start || cur < end, label
}

// parseHHMM "23:00" → 分钟数
func parseHHMM(s string) (int, bool) {
	s = strings.TrimSpace(s)
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := atoiStrict(parts[0])
	m, err2 := atoiStrict(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// atoiStrict 只接受纯数字（拒绝空串与符号）
func atoiStrict(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

// jobPolicySkip 判定这一轮是否跳过；skip 不算失败，返回 nil 让调度器照常推进
func (s *Server) jobPolicySkip(ctx context.Context, job db.AIJobWithOwner, trigger string) (bool, string) {
	// manual 是用户当下的要求，不受预算限制；cron 与 event 都要过预算
	if trigger == "manual" {
		return false, ""
	}
	// 任务自己把状态改成 done / paused 后，cron 与事件都不再推进（手动仍可跑）
	if s.db != nil {
		if st, err := s.db.GetJobState(ctx, job.ID); err == nil && st != nil {
			switch st.Status {
			case db.JobStateDone:
				return true, "任务已标记完成"
			case db.JobStatePaused:
				return true, "任务已被暂停"
			}
		}
	}
	p := jobPolicyFromContext(job.Context)
	if p == nil {
		return false, ""
	}
	if hit, label := p.inQuiet(time.Now()); hit {
		return true, label
	}
	if p.Quota != nil && p.Quota.PerDay > 0 && s.db != nil {
		today := time.Now().Format("2006-01-02")
		n, err := s.db.CountJobRunsSince(ctx, job.ID, today)
		if err == nil && n >= p.Quota.PerDay {
			return true, fmt.Sprintf("今日已跑 %d 次，达到上限 %d", n, p.Quota.PerDay)
		}
	}
	return false, ""
}
