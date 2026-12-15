package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// 功能标识常量（与 user_org_feature.feature_code 取值对应）
const (
	FeatureFile      = "file"       // 文件浏览
	FeatureShare     = "share"      // 分享
	FeatureTodo      = "todo"       // 待办看板
	FeatureAdmin     = "admin"      // 用户管理（组织内成员管理）
	FeatureTaskEmail = "task_email" // 任务邮件提醒（定时任务结果 / 工具发信 / Todo 提醒）
)

// FeatureGroup 功能分组元数据（前端分组导航按 Order 排序渲染）
type FeatureGroup struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Order int    `json:"order"`
}

// FeatureDef 功能开关定义：前端的名称 / 描述 / 图标 / 分组 / 排序全部由后端元数据下发，
// 新增功能只在此登记（前端无需改动）。
type FeatureDef struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`  // 前端图标库 key；未知值回退默认图标
	Group       string `json:"group"` // 对应 FeatureGroups.Key；未声明的 group 前端自动成组
	Order       int    `json:"order"`
}

// FeatureGroups 功能分组定义（顺序即前端导航顺序）
var FeatureGroups = []FeatureGroup{
	{Key: "workspace", Label: "Workspace", Order: 1},
	{Key: "notify", Label: "Notifications", Order: 2},
	{Key: "admin", Label: "Administration", Order: 3},
}

// FeatureDefs 全部功能定义（按 Order 排列）
var FeatureDefs = []FeatureDef{
	{Code: FeatureFile, Label: "File Browser", Description: "Browse, preview and manage files", Icon: "file", Group: "workspace", Order: 1},
	{Code: FeatureShare, Label: "Share", Description: "Create public share links for files", Icon: "share", Group: "workspace", Order: 2},
	{Code: FeatureTodo, Label: "Todo Board", Description: "Task board with due dates and reminders", Icon: "todo", Group: "workspace", Order: 3},
	{Code: FeatureTaskEmail, Label: "Task Email Notify", Description: "Task results & reminders by email. Off = in-app inbox only.", Icon: "mail", Group: "notify", Order: 4},
	{Code: FeatureAdmin, Label: "User Management", Description: "Manage members inside the organization", Icon: "users", Group: "admin", Order: 5},
}

// AllFeatures 全部功能标识（由 FeatureDefs 派生，预置 user_org_feature 用）
var AllFeatures = func() []string {
	codes := make([]string, 0, len(FeatureDefs))
	for _, d := range FeatureDefs {
		codes = append(codes, d.Code)
	}
	return codes
}()

// UserOrgFeature 用户-组织功能映射（per-user-per-org）
type UserOrgFeature struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"userId"`
	OrgID       int64  `json:"orgId"`
	FeatureCode string `json:"featureCode"`
	Enabled     bool   `json:"enabled"`
}

// SeedUserOrgFeatures 为用户在某组织预置全部默认功能（幂等，已存在不覆盖 enabled）。
// 用户加入组织时（AddUserOrg / EnsureUserOrg）调用。
func (d *DB) SeedUserOrgFeatures(ctx context.Context, userID, orgID int64) error {
	const q = `INSERT OR IGNORE INTO user_org_feature (user_id, org_id, feature_code, enabled) VALUES (?, ?, ?, 1)`
	for _, code := range AllFeatures {
		if _, err := d.conn.ExecContext(ctx, q, userID, orgID, code); err != nil {
			return err
		}
	}
	return nil
}

// ListUserOrgFeatures 列出用户在某组织启用的功能标识（enabled=1），按 feature_code 排序。
// 关系状态非 active 一律不可用，返回空列表。
func (d *DB) ListUserOrgFeatures(ctx context.Context, userID, orgID int64) ([]string, error) {
	rows, err := d.conn.QueryContext(ctx, `
		SELECT f.feature_code FROM user_org_feature f
		JOIN user_orgs uo ON uo.user_id = f.user_id AND uo.org_id = f.org_id AND uo.status = 'active'
		WHERE f.user_id = ? AND f.org_id = ? AND f.enabled = 1 ORDER BY f.feature_code`, userID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	features := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		features = append(features, code)
	}
	return features, rows.Err()
}

// ListUserOrgFeaturesWithState 列出用户在某组织的全部功能及启用状态（含未启用的）。
// 返回 AllFeatures 中的每个功能，未在 user_org_feature 表出现的功能按 enabled=false 补齐；
// 关系状态非 active 一律不可用，全部返回 enabled=false。
func (d *DB) ListUserOrgFeaturesWithState(ctx context.Context, userID, orgID int64) ([]UserOrgFeature, error) {
	active := false
	var one int
	err := d.conn.QueryRowContext(ctx,
		`SELECT 1 FROM user_orgs WHERE user_id = ? AND org_id = ? AND status = 'active'`, userID, orgID).Scan(&one)
	if err == nil {
		active = true
	} else if err != sql.ErrNoRows {
		return nil, err
	}
	if !active {
		disabled := make([]UserOrgFeature, 0, len(AllFeatures))
		for _, code := range AllFeatures {
			disabled = append(disabled, UserOrgFeature{
				UserID:      userID,
				OrgID:       orgID,
				FeatureCode: code,
				Enabled:     false,
			})
		}
		return disabled, nil
	}

	rows, err := d.conn.QueryContext(ctx,
		`SELECT feature_code, enabled FROM user_org_feature WHERE user_id = ? AND org_id = ? ORDER BY feature_code`, userID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	state := make(map[string]bool, len(AllFeatures))
	for rows.Next() {
		var code string
		var enabled int
		if err := rows.Scan(&code, &enabled); err != nil {
			return nil, err
		}
		state[code] = enabled == 1
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 按 AllFeatures 定义顺序补齐，保证输出稳定且覆盖全部功能
	result := make([]UserOrgFeature, 0, len(AllFeatures))
	for _, code := range AllFeatures {
		result = append(result, UserOrgFeature{
			UserID:      userID,
			OrgID:       orgID,
			FeatureCode: code,
			Enabled:     state[code],
		})
	}
	return result, nil
}

// UpsertUserOrgFeature 设置用户在某组织某功能的启用状态（幂等：已存在则更新 enabled）
func (d *DB) UpsertUserOrgFeature(ctx context.Context, userID, orgID int64, featureCode string, enabled bool) error {
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	const q = `INSERT INTO user_org_feature (user_id, org_id, feature_code, enabled) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, org_id, feature_code) DO UPDATE SET enabled = excluded.enabled, updated_at = datetime('now')`
	if _, err := d.conn.ExecContext(ctx, q, userID, orgID, featureCode, enabledInt); err != nil {
		return err
	}
	return nil
}

// UserHasFeature 判断用户在某组织是否启用某功能：
// 关系非 active 一律不可用（false）；开关行缺失按不可用处理（默认功能由 Seed / 迁移写入 enabled=1）。
func (d *DB) UserHasFeature(ctx context.Context, userID, orgID int64, featureCode string) (bool, error) {
	var enabled int
	err := d.conn.QueryRowContext(ctx, `
		SELECT f.enabled FROM user_org_feature f
		JOIN user_orgs uo ON uo.user_id = f.user_id AND uo.org_id = f.org_id AND uo.status = 'active'
		WHERE f.user_id = ? AND f.org_id = ? AND f.feature_code = ?`, userID, orgID, featureCode).Scan(&enabled)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return enabled == 1, nil
}

// featuresForUserOrgs 批量查询某用户在多个组织启用的功能（enabled=1），
// 返回 org_id → feature_code 列表映射。供 userinfo 聚合接口一次查出所有组织功能，避免 N+1 查询。
// 关系状态非 active 的组织不返回功能。
func (d *DB) featuresForUserOrgs(ctx context.Context, userID int64, orgIDs []int64) (map[int64][]string, error) {
	result := make(map[int64][]string, len(orgIDs))
	if len(orgIDs) == 0 {
		return result, nil
	}

	placeholders := strings.Repeat("?,", len(orgIDs))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, len(orgIDs)+1)
	args = append(args, userID)
	for _, id := range orgIDs {
		args = append(args, id)
	}

	q := fmt.Sprintf(
		`SELECT f.org_id, f.feature_code FROM user_org_feature f
			JOIN user_orgs uo ON uo.user_id = f.user_id AND uo.org_id = f.org_id AND uo.status = 'active'
			WHERE f.user_id = ? AND f.enabled = 1 AND f.org_id IN (%s) ORDER BY f.org_id, f.feature_code`,
		placeholders)
	rows, err := d.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var orgID int64
		var code string
		if err := rows.Scan(&orgID, &code); err != nil {
			return nil, err
		}
		result[orgID] = append(result[orgID], code)
	}
	return result, rows.Err()
}
