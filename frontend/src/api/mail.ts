// 邮件记录 API（/api/mail）：每封真实投递的收件人/抄送/正文与投递结果。
// 数据源是 mail_logs（notify.EmailNotifier 投递前写入），隔离规则同审计。
import { apiCall, authFetch } from '../lib/common'

export interface MailLog {
  id: number
  ts: string
  orgId?: number
  userId?: number
  userName?: string
  /** task.due | task.reminder | job.run | tool.send_email | tool.notify_user */
  source: string
  /** 收件地址 */
  to: string
  /** 抄送地址（已解析成邮箱） */
  cc?: string[]
  subject: string
  /** 列表查询不带正文，只有 bodyPreview */
  body?: string
  bodyPreview?: string
  /** queued | sent | failed */
  status: string
  error?: string
  sentAt?: string
  relatedType?: string
  relatedId?: string
  relatedLabel?: string
}

export interface MailQuery {
  source?: string
  status?: string
  q?: string
  from?: string
  to?: string
  limit?: number
  offset?: number
}

export interface MailListResult {
  mails: MailLog[]
  total: number
  returned: number
  offset: number
  hasMore: boolean
}

function toQuery(q: MailQuery): string {
  const p = new URLSearchParams()
  if (q.source) p.set('source', q.source)
  if (q.status) p.set('status', q.status)
  if (q.q) p.set('q', q.q)
  if (q.from) p.set('from', q.from)
  if (q.to) p.set('to', q.to)
  p.set('limit', String(q.limit || 50))
  p.set('offset', String(q.offset || 0))
  return p.toString()
}

export async function listMail(q: MailQuery): Promise<MailListResult> {
  return apiCall(`/api/mail?${toQuery(q)}`)
}

export async function getMail(id: number): Promise<{ mail: MailLog }> {
  return apiCall(`/api/mail/${id}`)
}

/** 导出 CSV（隔离同列表）；返回原始响应，由调用方下载 */
export async function exportMail(q: MailQuery): Promise<Response> {
  return authFetch(`/api/mail/export?${toQuery(q)}`)
}
