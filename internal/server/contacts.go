package server

// 邮箱联系人：平台里没有的邮箱，允许在抄送选人处直接录入。
// 落库为「禁用账户」（users 行 + user_orgs.status='disabled'）：只能被抄送、不能登录；
// 管理员启用（补密码 + 激活关系）后才是正常账户。

import (
	"strings"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

// POST /api/users/contacts — 录入邮箱联系人（幂等，返回目录项便于前端直接选中）
func (s *Server) handleUserContactCreate(ctx iris.Context) {
	var req struct {
		Email string `json:"email"`
		// Nickname 可选：添加时一起录入的显示名（如 274305882@qq.com(Tony~郭)）
		Nickname string `json:"nickname"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	email, err := db.CheckEmail(strings.TrimSpace(req.Email))
	if err != nil {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "valid email is required")
		return
	}
	nick := strings.TrimSpace(req.Nickname)
	if utf8.RuneCountInString(nick) > 24 {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "nickname too long (max 24)")
		return
	}
	opt, err := s.db.CreateEmailContact(ctx.Request().Context(), currentOrgID(ctx), email, nick)
	if err != nil {
		serverError(ctx, "create email contact failed", err, "email", email)
		return
	}
	writeOK(ctx, opt)
}

// POST /api/admin/users/{id}/activate — 启用禁用账户（邮箱联系人）
// 要求：同组织（org_admin 限本组织）+ 必须设置密码（否则启用后也无法登录）。
func (s *Server) handleAdminActivateUser(ctx iris.Context) {
	rctx := ctx.Request().Context()
	userID, ok := pathID(ctx)
	if !ok {
		return
	}
	target, err := s.db.GetUserByID(rctx, userID)
	if err != nil {
		serverError(ctx, "get user failed", err, "user", userID)
		return
	}
	if target == nil {
		writeFail(ctx, iris.StatusForbidden, CodeUserNotFound)
		return
	}
	if !s.requireSameOrg(ctx, userID) {
		writeFailMsg(ctx, iris.StatusForbidden, CodeForbidden, "org_admin can only manage users in own org")
		return
	}

	var req struct {
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := readJSON(ctx, &req); err != nil {
		writeFail(ctx, iris.StatusBadRequest, CodeInvalidJSON)
		return
	}
	if strings.TrimSpace(req.Password) == "" {
		writeFailMsg(ctx, iris.StatusBadRequest, CodeInvalidParam, "password is required to activate")
		return
	}

	// 姓名可选：默认保留原值（邮箱前缀），显式传入则按全局唯一校验
	if name := strings.TrimSpace(req.Name); name != "" && name != target.Name {
		if existing, eerr := s.db.FindUserIDByName(rctx, name); eerr != nil {
			serverError(ctx, "check user exists failed", err, "user", name)
			return
		} else if existing != 0 && existing != userID {
			writeFail(ctx, iris.StatusBadRequest, CodeUserNameExists)
			return
		}
		if err := s.db.UpdateUserNameByID(rctx, userID, name); err != nil {
			if isUniqueViolation(err) {
				writeFail(ctx, iris.StatusBadRequest, CodeUserNameExists)
				return
			}
			serverError(ctx, "update user name failed", err, "user", userID)
			return
		}
		// 录入时昵称是占位邮箱，显式改名即真实账户：清掉占位昵称
		if err := s.db.SetUserNickname(rctx, userID, ""); err != nil {
			serverError(ctx, "clear placeholder nickname failed", err, "user", userID)
			return
		}
	}

	hash, herr := HashPassword(req.Password)
	if herr != nil {
		serverError(ctx, "hash password failed", herr)
		return
	}
	if err := s.db.UpdateUserPasswordByID(rctx, userID, hash); err != nil {
		serverError(ctx, "set password failed", err, "user", userID)
		return
	}

	// 组织关系：super admin 用主组织，org_admin 用当前组织（与编辑用户的口径一致）
	targetOrgID := target.OrgID
	if !isSuperAdmin(ctx) {
		targetOrgID = currentOrgID(ctx)
	}
	if err := s.db.ActivateUserOrg(rctx, userID, targetOrgID); err != nil {
		serverError(ctx, "activate user org failed", err, "user", userID)
		return
	}

	user, err := s.db.GetUserByID(rctx, userID)
	if err != nil {
		serverError(ctx, "get activated user failed", err)
		return
	}
	writeOK(ctx, user)
}
