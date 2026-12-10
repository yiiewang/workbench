package server

// 任务抄送：直接从 users 表里选人（不引入独立关系表）。
//
// 配置落在 jobs.notify_json：
//
//	{"email": true, "cc": [12, 15]}
//
// 语义：
//   - cc 只放 user id，必须是同组织、非本人；保存时校验，最多 10 个
//   - 邮件投递时解析成邮箱，作为 Cc 头；同一人重复配置只发一次
//   - 抄送对象同时收到一条站内信（标题带「抄送」），保证可追溯
//   - 用户没配邮箱 → 跳过，不阻塞主收件人

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yiiewang/workbench/internal/db"
)

// jobCCMax 单任务抄送上限：超过就不能保存（而不是发送时静默截断）
const jobCCMax = 10

// jobCCConfig notify_json 里的抄送部分
type jobCCConfig struct {
	Email bool    `json:"email"`
	CC    []int64 `json:"cc"`
}

// parseJobCC 解析 notify_json；非法/空返回零值
func parseJobCC(raw json.RawMessage) jobCCConfig {
	if len(raw) == 0 {
		return jobCCConfig{}
	}
	var cfg jobCCConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return jobCCConfig{}
	}
	return cfg
}

// validateJobCC 保存时校验：去重、排除本人、数量上限、同组织
func (s *Server) validateJobCC(ctx context.Context, orgID, userID int64, raw json.RawMessage) error {
	cfg := parseJobCC(raw)
	ids := normalizeCCIDs(cfg.CC, userID)
	if len(ids) == 0 {
		return nil
	}
	if len(ids) > jobCCMax {
		return fmt.Errorf("抄送最多 %d 人", jobCCMax)
	}
	n, err := s.db.CountOrgUsers(ctx, orgID, ids)
	if err != nil {
		return fmt.Errorf("校验抄送对象失败：%w", err)
	}
	if n != len(ids) {
		return fmt.Errorf("抄送对象必须是本组织成员")
	}
	return nil
}

// normalizeCCIDs 去重并剔除本人
func normalizeCCIDs(ids []int64, selfID int64) []int64 {
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || id == selfID || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// jobCCUsers 解析出真正要抄送的人（同组织 + 有邮箱），并返回被跳过的人
func (s *Server) jobCCUsers(ctx context.Context, job db.AIJobWithOwner) (targets []db.UserOption, skipped []int64) {
	cfg := parseJobCC(job.Notify)
	ids := normalizeCCIDs(cfg.CC, job.UserID)
	if len(ids) == 0 || s.db == nil {
		return nil, nil
	}
	options, err := s.db.ListOrgUserOptions(ctx, job.OrgID, job.UserID)
	if err != nil {
		return nil, ids
	}
	byID := make(map[int64]db.UserOption, len(options))
	for _, o := range options {
		byID[o.ID] = o
	}
	for _, id := range ids {
		o, ok := byID[id]
		if !ok || !o.HasEmail {
			skipped = append(skipped, id)
			continue
		}
		targets = append(targets, o)
	}
	return targets, skipped
}

// jobCCEmails 只要邮箱（邮箱从 users 表实时查，宁可不发也不发错人）
func (s *Server) jobCCEmails(ctx context.Context, job db.AIJobWithOwner) []string {
	targets, _ := s.jobCCUsers(ctx, job)
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		if email, err := s.db.GetUserEmail(ctx, t.ID); err == nil && strings.TrimSpace(email) != "" {
			out = append(out, strings.TrimSpace(email))
		}
	}
	return out
}

// ccInboxSubject 抄送副本的标题：与本人那封区分开
func ccInboxSubject(subject string) string {
	return "抄送 · " + subject
}

// ccUserIDs 审计里只记 id，不记邮箱
func ccUserIDs(targets []db.UserOption) []int64 {
	out := make([]int64, 0, len(targets))
	for _, t := range targets {
		out = append(out, t.ID)
	}
	return out
}
