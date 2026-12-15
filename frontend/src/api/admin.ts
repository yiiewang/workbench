// 用户管理（admin）相关 API
import { apiCall } from '../lib/common'

// 用户完整信息（对应后端 db.UserInfo）
export interface AdminUser {
  id: number
  orgId: number
  orgName: string
  name: string
  /** 显示昵称（空 = 未设置，展示回退 name） */
  nickname?: string
  /** 未激活的邮箱联系人（只能被抄送；管理员可启用） */
  disabled?: boolean
  mobile: string
  email: string
  roleId: number
  role: string
  createdAt: string
}

// 角色（对应后端 db.Role）
export interface Role {
  id: number
  name: string
  description: string
}

// 用户看板统计（对应后端 db.UserDashboard）
export interface UserDashboard {
  totalTasks: number
  doneTasks: number
  shareCount: number
}

// 列出用户（GET /api/admin/users），orgId 可选（超级 admin 过滤某 org）
export async function listUsers(orgId?: number): Promise<{ users: AdminUser[] }> {
  const q = orgId ? `?orgId=${orgId}` : ''
  return apiCall('/api/admin/users' + q)
}

// 列出所有角色（GET /api/admin/roles）
export async function listRoles(): Promise<{ roles: Role[] }> {
  return apiCall('/api/admin/roles')
}

// 创建用户（POST /api/admin/users）
export async function createUser(body: {
  org: string
  name: string
  nickname?: string
  password: string
  roleId: number
  mobile?: string
  email?: string
}): Promise<AdminUser> {
  return apiCall('/api/admin/users', {
    method: 'POST',
    json: body,
  })
}

// 更新用户（PATCH /api/admin/users/{id}），可选字段传哪个改哪个
export async function updateUser(
  id: number,
  body: { name?: string; nickname?: string; mobile?: string; email?: string; password?: string; roleId?: number },
): Promise<AdminUser> {
  return apiCall(`/api/admin/users/${id}`, {
    method: 'PATCH',
    json: body,
  })
}

// 启用禁用账户（邮箱联系人）：补密码 + 关系翻 active（POST /api/admin/users/{id}/activate）
export async function activateUser(id: number, body: { password: string; name?: string }): Promise<AdminUser> {
  return apiCall(`/api/admin/users/${id}/activate`, {
    method: 'POST',
    json: body,
  })
}

// 删除用户（DELETE /api/admin/users/{id}）
export async function deleteUser(id: number): Promise<{ deleted: number }> {
  return apiCall(`/api/admin/users/${id}`, { method: 'DELETE' })
}

// 用户看板统计（GET /api/admin/users/{id}/dashboard）
export async function getUserDashboard(id: number): Promise<UserDashboard> {
  return apiCall(`/api/admin/users/${id}/dashboard`)
}

// ============================================================
// 成员功能配置（user_org_feature，per-user-per-org）
// ============================================================

// 功能分组元数据（对应后端 db.FeatureGroup）
export interface FeatureGroup {
  key: string
  label: string
  order: number
}

// 功能项（后端下发定义元数据 + 启用状态；前端只按元数据渲染）
export interface UserFeature {
  code: string
  label: string
  description: string
  icon: string
  group: string
  order: number
  enabled: boolean
}

export interface UserFeaturesResponse {
  features: UserFeature[]
  groups: FeatureGroup[]
}

// 列出某成员在当前组织的全部分组、功能元数据及启用状态（GET /api/admin/users/{id}/features）
export async function listUserFeatures(userId: number): Promise<UserFeaturesResponse> {
  return apiCall(`/api/admin/users/${userId}/features`)
}

// 更新某成员在当前组织的某功能启用状态（PATCH /api/admin/users/{id}/features/{code}）
export async function updateUserFeature(userId: number, code: string, enabled: boolean) {
  return apiCall(`/api/admin/users/${userId}/features/${code}`, {
    method: 'PATCH',
    json: { enabled },
  })
}
