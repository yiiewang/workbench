package server

// 任务抄送：tasks.cc 存同组织 user id 数组，与 job 的 notify_json.cc 同一套口径。
// 保存时校验（去重/排除本人/上限/同组织），投递时由 notify 包解析邮箱
// （任务提醒只有邮件渠道，站内信通道不涉及）。

import (
	"context"
	"fmt"
)

// taskCCMax 单任务抄送上限（与 job 一致：超过不能保存，而不是发送时静默截断）
const taskCCMax = 10

// validateTaskCC 保存时校验：去重、排除本人、数量上限、同组织。
// ids 先经 normalizeCCIDs 归一化再调用；返回 nil 表示通过。
func (s *Server) validateTaskCC(ctx context.Context, orgID, userID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if len(ids) > taskCCMax {
		return fmt.Errorf("抄送最多 %d 人", taskCCMax)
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
