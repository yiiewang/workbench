package db

// 同组织用户目录：给「抄送选人」等场景用（只回 id / 名字 / 是否有邮箱，不暴露联系方式）。

import "context"

// UserOption 选择器里的一行
type UserOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Nickname 显示昵称，空 = 回退 Name
	Nickname string `json:"nickname,omitempty"`
	HasEmail bool   `json:"hasEmail"`
	// Email 邮箱地址（选人弹窗搜索与展示用；无邮箱为空）
	Email string `json:"email,omitempty"`
	// Disabled 未激活的邮箱联系人（只能被抄送，不能登录）
	Disabled bool `json:"disabled,omitempty"`
}

// ListOrgUserOptions 同组织的其他用户（排除自己），按名字排序
func (d *DB) ListOrgUserOptions(ctx context.Context, orgID, excludeUserID int64) ([]UserOption, error) {
	rows, err := d.conn.QueryContext(ctx,
		`SELECT u.id, u.name, COALESCE(u.nickname,''), COALESCE(u.email,''), COALESCE(uo.status,'active')
		 FROM users u JOIN user_orgs uo ON uo.user_id = u.id
		 WHERE uo.org_id = ? AND u.id <> ?
		 ORDER BY (uo.status = 'active') DESC, u.name`, orgID, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]UserOption, 0, 16)
	for rows.Next() {
		var o UserOption
		var email, status string
		if err := rows.Scan(&o.ID, &o.Name, &o.Nickname, &email, &status); err != nil {
			return nil, err
		}
		o.HasEmail = email != ""
		o.Email = email
		o.Disabled = status != "" && status != "active"
		out = append(out, o)
	}
	return out, rows.Err()
}

// CountOrgUsers 校验一组用户是否都属于该组织；返回属于的个数
func (d *DB) CountOrgUsers(ctx context.Context, orgID int64, userIDs []int64) (int, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	query := `SELECT count(*) FROM user_orgs WHERE org_id = ? AND user_id IN (`
	args := make([]any, 0, len(userIDs)+1)
	args = append(args, orgID)
	for i, id := range userIDs {
		if i > 0 {
			query += ","
		}
		query += "?"
		args = append(args, id)
	}
	query += ")"
	var n int
	err := d.conn.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}
