// 审计查询 API（/api/audit）：定时任务执行与通知投递的只读记录（docs/08）。
import { apiCall, authFetch } from '../lib/common'

export interface AuditLog {
  id: number
  ts: string
  orgId?: number
  userId?: number
  /** 列表查询带出的用户名（后端 JOIN users），无对应用户时为空 */
  userName?: string
  category?: string
  action: string
  targetType?: string
  targetId?: string
  /** 目标当时的可读名快照（job 名 / 任务标题 / 会话标题 / 用户名），老记录为空 */
  targetLabel?: string
  trigger?: string
  status?: string
  durationMs?: number
  channels?: string
  ip?: string
  detail?: string
}

export interface AuditQuery {
  category?: string
  target?: string
  id?: string
  limit?: number
}

function toQuery(q: AuditQuery): string {
  const p = new URLSearchParams()
  if (q.category) p.set('category', q.category)
  if (q.target) p.set('target', q.target)
  if (q.id) p.set('id', q.id)
  p.set('limit', String(q.limit || 50))
  return p.toString()
}

export async function listAudit(q: AuditQuery): Promise<{ logs: AuditLog[] }> {
  return apiCall(`/api/audit?${toQuery(q)}`)
}

/** 导出 CSV（组织隔离同列表）；返回原始响应，由调用方下载 */
export async function exportAudit(q: AuditQuery): Promise<Response> {
  return authFetch(`/api/audit/export?${toQuery(q)}`)
}
