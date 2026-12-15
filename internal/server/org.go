// Package server 组织上下文接口：userinfo 聚合 / 组织切换 / 功能列表
package server

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// ============================================================
// GET /api/userinfo — 聚合接口，一次返回用户全部上下文
// ============================================================

// handleUserInfo 返回用户基本信息、绑定组织列表（各含角色/状态/功能）、
// 当前组织 id、当前用户在当前组织启用的功能列表。
func (s *Server) handleUserInfo(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)

	profile, err := s.db.GetUserProfile(rctx, userID)
	if err != nil {
		serverError(ctx, "get user profile failed", err, "user", userID)
		return
	}
	if profile == nil {
		writeFail(ctx, iris.StatusForbidden, CodeUserNotFound)
		return
	}

	orgs, err := s.db.GetUserOrgContexts(rctx, userID)
	if err != nil {
		serverError(ctx, "get user orgs failed", err, "user", userID)
		return
	}
	if orgs == nil {
		orgs = []db.UserOrgContext{}
	}

	features, err := s.db.ListUserOrgFeatures(rctx, userID, orgID)
	if err != nil {
		serverError(ctx, "list user org features failed", err, "user", userID, "org", orgID)
		return
	}
	if features == nil {
		features = []string{}
	}

	writeOK(ctx, userinfoData{
		User: userinfoUser{
			UserID:          profile.ID,
			UserName:        profile.Name,
			Nickname:        profile.Nickname,
			Mobile:          profile.Mobile,
			Email:           profile.Email,
			IsPlatformAdmin: profile.IsPlatformAdmin,
		},
		Orgs:         orgs,
		CurrentOrgID: orgID,
		Role:         currentRole(ctx),
		Features:     features,
	})
}

// ============================================================
// POST /api/profile/email — 修改自己的通知邮箱
// ============================================================

// handleProfileEmail 用户自助修改邮箱（任务到期提醒投递目标），
// 空串 = 清空（不再接收通知）。格式校验与 admin 侧一致（validEmail）。
func (s *Server) handleProfileEmail(ctx iris.Context) {
	var req struct {
		Email string `json:"email"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	email := strings.TrimSpace(req.Email)
	if email != "" && !validEmail(email) {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "invalid email")
		return
	}
	if err := s.db.UpdateUserEmailByID(ctx.Request().Context(), currentUserID(ctx), email); err != nil {
		serverError(ctx, "update email failed", err)
		return
	}
	slog.Info("profile email updated", "user", currentUserID(ctx))
	writeOK(ctx, map[string]any{"status": "ok", "email": email})
}

// ============================================================
// POST /api/profile/nickname — 修改自己的显示昵称
// ============================================================

// handleProfileNickname 用户自助修改显示昵称，空串 = 清除（展示回退登录名）。
// 登录名（users.name）不变：它仍是唯一键与目录层路径来源。
func (s *Server) handleProfileNickname(ctx iris.Context) {
	var req struct {
		Nickname string `json:"nickname"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	nick := strings.TrimSpace(req.Nickname)
	if utf8.RuneCountInString(nick) > 24 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "nickname too long (max 24)")
		return
	}
	if err := s.db.SetUserNickname(ctx.Request().Context(), currentUserID(ctx), nick); err != nil {
		serverError(ctx, "update nickname failed", err)
		return
	}
	slog.Info("profile nickname updated", "user", currentUserID(ctx))
	writeOK(ctx, map[string]any{"status": "ok", "nickname": nick})
}

// ============================================================
// POST /api/org/switch — 切换当前组织上下文
// ============================================================

// handleOrgSwitch 校验目标组织归属后返回其上下文（前端据此更新 X-Org-Id）。
func (s *Server) handleOrgSwitch(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)

	var req struct {
		OrgID int64 `json:"orgId"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	if req.OrgID <= 0 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "orgId is required")
		return
	}

	// 校验用户在该组织存在 active 关系
	uo, err := s.db.GetUserOrg(ctx, userID, req.OrgID)
	if err != nil {
		serverError(ctx, "get user org failed", err, "user", userID, "org", req.OrgID)
		return
	}
	if uo == nil || uo.Status != db.StatusActive {
		writeFailMsg(ctx, iris.StatusForbidden, CodeForbidden, "User is not a member of this org")
		return
	}

	features, err := s.db.ListUserOrgFeatures(rctx, userID, req.OrgID)
	if err != nil {
		serverError(ctx, "list user org features failed", err, "user", userID, "org", req.OrgID)
		return
	}
	if features == nil {
		features = []string{}
	}

	orgName, _ := s.db.FindOrgName(rctx, req.OrgID)

	writeOK(ctx, orgSwitchData{
		OrgID:    req.OrgID,
		OrgName:  orgName,
		Role:     externalRole(uo.Role, isPlatformAdmin(ctx)),
		Features: features,
	})
}

// ============================================================
// GET /api/org/features — 当前用户在当前组织启用的功能列表
// ============================================================

func (s *Server) handleOrgFeatures(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID := currentUserID(ctx)
	orgID := currentOrgID(ctx)

	features, err := s.db.ListUserOrgFeatures(rctx, userID, orgID)
	if err != nil {
		serverError(ctx, "list user org features failed", err, "user", userID, "org", orgID)
		return
	}
	if features == nil {
		features = []string{}
	}
	writeOK(ctx, userFeaturesData{Features: features})
}

// ============================================================
// 载荷结构
// ============================================================

// userinfoUser userinfo 聚合接口的用户基本信息
type userinfoUser struct {
	UserID          int64  `json:"userId"`
	UserName        string `json:"userName"`
	Nickname        string `json:"nickname"`
	Mobile          string `json:"mobile"`
	Email           string `json:"email"`
	IsPlatformAdmin bool   `json:"isPlatformAdmin"`
}

// userinfoData GET /api/userinfo 载荷
type userinfoData struct {
	User         userinfoUser        `json:"user"`
	Orgs         []db.UserOrgContext `json:"orgs"`
	CurrentOrgID int64               `json:"currentOrgId"`
	Role         string              `json:"role"`
	Features     []string            `json:"features"`
}

// orgSwitchData POST /api/org/switch 载荷
type orgSwitchData struct {
	OrgID    int64    `json:"orgId"`
	OrgName  string   `json:"orgName"`
	Role     string   `json:"role"`
	Features []string `json:"features"`
}

// userFeaturesData GET /api/org/features 载荷（当前用户在当前组织启用的功能标识列表）
type userFeaturesData struct {
	Features []string `json:"features"`
}

// userFeatureItem 功能项（后端定义元数据 + 当前启用状态），前端直接渲染
type userFeatureItem struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Group       string `json:"group"`
	Order       int    `json:"order"`
	Enabled     bool   `json:"enabled"`
}

// userFeaturesStateData GET /api/admin/users/{id}/features 载荷（分组 + 功能元数据 + 启用状态）
type userFeaturesStateData struct {
	Features []userFeatureItem `json:"features"`
	Groups   []db.FeatureGroup `json:"groups"`
}
