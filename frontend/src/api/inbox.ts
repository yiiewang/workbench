// 站内信 API（/api/inbox）：定时任务结果默认投递渠道（docs/08）。
import { apiCall } from '../lib/common'

export interface InboxMessage {
  id: number
  source?: string
  sourceId?: string
  subject: string
  body: string
  link?: string
  readAt?: string
  createdAt?: string
}

/** 倒序分页；before 传上一页最后一条 id */
export async function listInbox(limit = 20, before = 0): Promise<{ messages: InboxMessage[]; unread: number }> {
  let path = `/api/inbox?limit=${limit}`
  if (before > 0) path += `&before=${before}`
  return apiCall(path)
}

export async function markInboxRead(id: number): Promise<void> {
  return apiCall(`/api/inbox/${id}/read`, { method: 'POST' })
}

export async function markAllInboxRead(): Promise<void> {
  return apiCall('/api/inbox/read-all', { method: 'POST' })
}
