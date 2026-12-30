// Package server 业务状态码与错误字典
package server

// 业务状态码：0 表示成功，非 0 表示错误。
// 编码规则：HTTP 状态码 * 100 + 序号，便于从码值反推 HTTP 类别。
const (
	CodeOK = 0

	// 4xx 客户端错误
	CodeInvalidJSON        = 40001 // 请求体 JSON 非法
	CodeInvalidParam       = 40002 // 参数缺失或非法（动态消息）
	CodeInvalidPath        = 40003 // 路径非法或越界
	CodeInvalidTasksJSON   = 40004 // /api/tasks 结构非法
	CodeUserNameExists     = 40005 // 用户名在组织内已存在
	CodeUnauthorized       = 40101 // 需要登录
	CodeMissingToken       = 40102 // 缺少 token
	CodeInvalidToken       = 40103 // token 无效或过期
	CodeInvalidPassword    = 40104 // 登录密码错误
	CodeInvalidOldPassword = 40105 // 修改密码时旧密码错误
	CodePasswordNotSet     = 40301 // 用户尚未设置密码
	CodeUserNotFound       = 40302 // 用户不存在
	CodeForbidden          = 40303 // 无权操作（如组织不匹配）
	CodePasswordRequired   = 40304 // 分享需要密码
	CodeInvalidSharePwd    = 40305 // 分享密码错误
	CodeShareNotEffective  = 40306 // 分享尚未生效
	CodeAdminRequired      = 40307 // 需要管理员权限
	CodeCannotDeleteSelf   = 40308 // 不能删除/降级自己
	CodeLastAdmin          = 40309 // 不能删除/降级最后一个 admin
	CodeNotFound           = 40401 // 资源不存在
	CodeShareExpired       = 41001 // 分享已过期
	CodeShareLimitReached  = 41002 // 分享访问次数已达上限
	CodeTooManyRequests    = 42901 // 请求过于频繁

	// 5xx 服务端错误
	CodeInternalError = 50000 // 内部错误

	// 502 上游/模型响应错误
	CodeAIUpstreamError = 50201 // 上游 AI 网关请求失败
	CodeAIInvalidOutput = 50202 // 上游 AI 返回不符合约定 JSON schema

	CodeBuilderUpstreamError = 50203 // AI Builder 生成时上游 AI 请求失败

	// 503 服务不可用
	CodeAINotConfigured = 50301 // AI 功能未配置（config.yaml ai 段缺失 api_key/base_url）

	// 504 上游超时
	CodeAIUpstreamTimeout = 50401 // 上游 AI 服务超时

	// 409 冲突
	CodeTaskConflict   = 40901 // 任务乐观锁冲突（baseRevision 落后于服务端 revision）
	CodeReindexRunning = 40902 // 全量重建已在进行中（防重复触发）

	CodeBuilderConflict = 40903 // AI Builder 定义重名或版本不可发布

	// 422 不可处理
	CodeBuilderInvalid = 42201 // AI Builder 模型多次输出不合法定义

	// 499 客户端关闭请求
	CodeBuilderClientClosed = 49901 // AI Builder 生成中客户端断开
)

// errMsgMap 错误字典：业务码 → 默认消息
var errMsgMap = map[int]string{
	CodeOK:                 "ok",
	CodeInvalidJSON:        "Invalid JSON",
	CodeInvalidParam:       "Invalid parameter",
	CodeInvalidPath:        "Invalid path",
	CodeInvalidTasksJSON:   "Invalid tasks JSON",
	CodeUserNameExists:     "User name already exists in this org",
	CodeUnauthorized:       "Authentication required",
	CodeMissingToken:       "Missing token",
	CodeInvalidToken:       "Invalid or expired token",
	CodeInvalidPassword:    "Invalid password",
	CodeInvalidOldPassword: "Invalid old password",
	CodePasswordNotSet:     "Password not set",
	CodeUserNotFound:       "User does not exist",
	CodeForbidden:          "Forbidden",
	CodePasswordRequired:   "Password required",
	CodeInvalidSharePwd:    "Invalid password",
	CodeShareNotEffective:  "Share not effective yet",
	CodeAdminRequired:      "Admin privilege required",
	CodeCannotDeleteSelf:   "Cannot operate on yourself",
	CodeLastAdmin:          "Cannot remove the last admin",
	CodeNotFound:           "Not found",
	CodeShareExpired:       "Share expired",
	CodeShareLimitReached:  "Access limit reached",
	CodeTooManyRequests:    "Too many failed attempts, try later",
	CodeInternalError:      "Internal server error",
	CodeAIUpstreamError:    "AI upstream error",
	CodeAIInvalidOutput:    "AI invalid response",
	CodeAINotConfigured:    "AI service not configured",
	CodeAIUpstreamTimeout:  "AI upstream timeout",
	CodeTaskConflict:       "Task conflict: outdated baseRevision, server copy returned",
	CodeReindexRunning:     "Reindex already running",

	CodeBuilderConflict:      "Definition name already exists or version conflict",
	CodeBuilderInvalid:       "Model did not produce a valid definition",
	CodeBuilderClientClosed:  "Client closed request",
	CodeBuilderUpstreamError: "AI upstream error",
}

// errMsg 返回业务码对应的默认消息，未注册时返回兜底消息
func errMsg(code int) string {
	if m, ok := errMsgMap[code]; ok {
		return m
	}
	return "Unknown error"
}
