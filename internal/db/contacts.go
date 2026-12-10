package db

// 邮箱联系人（邮箱抄送）：平台里没有的邮箱也能被抄送，
// 落库成「禁用账户」——users 行（密码为空，无法登录）+ user_orgs.status='disabled'。
// 再次填写时从同组织目录快速选择（ListOrgUserOptions 带 Disabled 标记）；
// 启用 = 管理员补密码 + ActivateUserOrg 把关系翻成 active。

import (
	"context"
	"database/sql"
	"strings"
)

// emailLocalPart 邮箱 @ 前的部分（无 @ 时返回原串）
func emailLocalPart(email string) string {
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return email
}

// emailContactNameDefault 生成默认登录名：邮箱前缀；与现有 name 冲突时退化为完整邮箱。
func (d *DB) emailContactNameDefault(ctx context.Context, email string) (string, error) {
	base := emailLocalPart(email)
	var id int64
	if err := d.conn.QueryRowContext(ctx, `SELECT id FROM users WHERE name = ?`, base).Scan(&id); err == nil {
		return email, nil // 前缀被占用：直接用完整邮箱（邮箱本身唯一）
	} else if err != sql.ErrNoRows {
		return "", err
	}
	return base, nil
}

// CreateEmailContact 把邮箱落成同组织的禁用账户；已存在则幂等复用。
// nickname 为添加时录入的显示名（如 274305882@qq.com(Tony~郭) 里的 Tony~郭）：
// 缺省用邮箱占位；对已存在的禁用联系人可补/改，已激活成员的真实昵称不会被覆盖。
func (d *DB) CreateEmailContact(ctx context.Context, orgID int64, email, nickname string) (*UserOption, error) {
	email = NormalizeEmail(email)
	if _, err := CheckEmail(email); err != nil {
		return nil, err
	}
	nickname = strings.TrimSpace(nickname)

	var userID int64
	err := d.conn.QueryRowContext(ctx, `SELECT id FROM users WHERE lower(email) = ?`, email).Scan(&userID)
	if err == sql.ErrNoRows {
		name, nerr := d.emailContactNameDefault(ctx, email)
		if nerr != nil {
			return nil, nerr
		}
		nick := nickname
		if nick == "" {
			nick = emailLocalPart(email) // 占位昵称：取 @ 前内容，便于识别
		}
		res, ierr := d.conn.ExecContext(ctx,
			`INSERT INTO users (name, email, nickname, password_hash, is_platform_admin) VALUES (?, ?, ?, '', 0)`,
			name, email, nick)
		if ierr != nil {
			return nil, ierr
		}
		if userID, ierr = res.LastInsertId(); ierr != nil {
			return nil, ierr
		}
	} else if err != nil {
		return nil, err
	}

	// 关系：已有（active/disabled）保持不变；没有则建 disabled
	var status string
	err = d.conn.QueryRowContext(ctx,
		`SELECT status FROM user_orgs WHERE user_id = ? AND org_id = ?`, userID, orgID).Scan(&status)
	if err == sql.ErrNoRows {
		if _, ierr := d.conn.ExecContext(ctx,
			`INSERT INTO user_orgs (user_id, org_id, role, status) VALUES (?, ?, 'member', 'disabled')`,
			userID, orgID); ierr != nil {
			return nil, ierr
		}
		status = "disabled"
	} else if err != nil {
		return nil, err
	}

	// 已存在的禁用联系人：带昵称添加时更新显示名；激活账户不回写
	if status != "active" && nickname != "" {
		if _, uerr := d.conn.ExecContext(ctx,
			`UPDATE users SET nickname = ?, updated_at = datetime('now') WHERE id = ?`,
			nickname, userID); uerr != nil {
			return nil, uerr
		}
	}

	opt := UserOption{ID: userID, HasEmail: true, Email: email, Disabled: status != "active"}
	if err := d.conn.QueryRowContext(ctx,
		`SELECT name, COALESCE(nickname, '') FROM users WHERE id = ?`, userID).Scan(&opt.Name, &opt.Nickname); err != nil {
		return nil, err
	}
	return &opt, nil
}

// IsOrgMember 是否为该组织成员（不限状态）：抄送解析用——禁用账户也可被抄送。
// 注意：登录/鉴权路径仍用 GetUserOrgIdentity（只认 active）。
func (d *DB) IsOrgMember(ctx context.Context, userID, orgID int64) (bool, error) {
	var n int
	err := d.conn.QueryRowContext(ctx,
		`SELECT count(*) FROM user_orgs WHERE user_id = ? AND org_id = ?`, userID, orgID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ActivateUserOrg 启用禁用账户：关系翻成 active，并补齐默认功能开关。
func (d *DB) ActivateUserOrg(ctx context.Context, userID, orgID int64) error {
	if _, err := d.conn.ExecContext(ctx,
		`UPDATE user_orgs SET status = 'active' WHERE user_id = ? AND org_id = ?`, userID, orgID); err != nil {
		return err
	}
	return d.SeedUserOrgFeatures(ctx, userID, orgID)
}
