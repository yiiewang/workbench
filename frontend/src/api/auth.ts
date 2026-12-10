// 认证相关 API
import { apiCall } from '../lib/common'

// 登录（POST /api/login）
// account 可以是邮箱 / 手机号 / 用户名（三者都是唯一键），不再需要组织
export async function login(account: string, password: string) {
  return apiCall('/api/login', {
    method: 'POST',
    json: { account, password },
  })
}

// 设置密码（POST /api/set-password）
// 注意：后端 handleSetPassword 字段名为 newPassword（非 password），此前写错导致永远 400
// ============================================================
// 组织上下文（RBAC 阶段 C）
// ============================================================

// 组织信息（与后端 db.UserOrgContext 对应，内部角色 owner/admin/member）
export interface OrgInfo {
  orgId: number
  orgName: string
  role: string
  status: string
  features: string[]
}

// userinfo 聚合接口载荷（与后端 userinfoData 对应）
export interface UserInfo {
  user: {
    userId: number
    userName: string
    /** 显示昵称（空 = 未设置，展示回退 userName） */
    nickname: string
    mobile: string
    email: string
    isPlatformAdmin: boolean
  }
  orgs: OrgInfo[]
  currentOrgId: number
  role: string
  features: string[]
}

// 聚合接口：一次返回用户全部上下文（GET /api/userinfo）
// 聚合接口：用户信息 + 组织 + 功能（GET /api/userinfo）
export async function fetchUserInfo(): Promise<UserInfo> {
  return apiCall('/api/userinfo')
}

// 修改自己的显示昵称（POST /api/profile/nickname，空串 = 清除回退登录名）
export async function updateMyNickname(nickname: string): Promise<void> {
  return apiCall('/api/profile/nickname', {
    method: 'POST',
    json: { nickname },
  })
}

// 修改自己的通知邮箱（POST /api/profile/email，空串 = 清空不再接收提醒）
export async function updateMyEmail(email: string): Promise<void> {
  return apiCall('/api/profile/email', {
    method: 'POST',
    json: { email },
  })
}

// 组织切换（POST /api/org/switch）
export async function switchOrg(orgId: number) {
  return apiCall('/api/org/switch', {
    method: 'POST',
    json: { orgId },
  })
}

// 当前组织功能列表（GET /api/org/features）
export async function fetchFeatures(): Promise<{ features: string[] }> {
  return apiCall('/api/org/features')
}
