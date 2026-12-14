// 站内信 API（/api/inbox）：定时任务结果默认投递渠道（docs/08 / docs/10）。
// 通知面（全局浮层）与收件箱面（/inbox）共用这一组接口，区别只在筛选口径。
import { apiCall } from '../lib/common'

export interface InboxMessage {
  id: number
  source?: string
  sourceId?: string
  subject: string
  body: string
  link?: string
  /** 执行结果：ok / failed / skipped；空 = 未知（历史消息） */
  status?: string
  /** 一句话结论，列表与提示条只读它；空则退回正文摘要 */
  summary?: string
  /** 证据指向：pipeline_run + pipeline_runs.id */
  entityType?: string
  entityId?: string
  /** 落地锚点（失败步骤 id），与 link 的 ?node= 一致 */
  anchor?: string
  readAt?: string
  /** 显式「处理完毕」的时刻；与 readAt 正交 */
  archivedAt?: string
  createdAt?: string
}

/** 收件箱各档计数（侧栏徽标 / 未读角标共用） */
export interface InboxCounts {
  unread: number
  failed: number
  archived: number
  total: number
}

export type InboxFilter = 'all' | 'unread' | 'failed' | 'archived'

export interface InboxListResult {
  messages: InboxMessage[]
  unread: number
  counts?: InboxCounts
}

/** 倒序分页；before 传上一页最后一条 id；f 为筛选口径（缺省 = 未归档的全部） */
export async function listInbox(limit = 30, before = 0, f: InboxFilter = 'all'): Promise<InboxListResult> {
  let path = `/api/inbox?limit=${limit}`
  if (before > 0) path += `&before=${before}`
  if (f !== 'all') path += `&f=${f}`
  return apiCall(path)
}

export async function markInboxRead(id: number): Promise<void> {
  return apiCall(`/api/inbox/${id}/read`, { method: 'POST' })
}

export interface InboxReply {
  id: number
  subject: string
  link?: string
  /** 预填进对话输入框的第一行（带上原消息时间与标题） */
  prefill: string
}

/** 「回复」：记录接话时刻（replied_at）并取回预填文本 */
export async function replyInbox(id: number): Promise<InboxReply> {
  return apiCall(`/api/inbox/${id}/reply`, { method: 'POST' })
}

export async function markAllInboxRead(): Promise<void> {
  return apiCall('/api/inbox/read-all', { method: 'POST' })
}

/** 归档：从默认列表收起，仍可在「已归档」里回看（幂等，同时补已读） */
export async function archiveInbox(id: number): Promise<void> {
  return apiCall(`/api/inbox/${id}/archive`, { method: 'POST' })
}

/** 取消归档：放回收件箱，已读状态保持 */
export async function unarchiveInbox(id: number): Promise<void> {
  return apiCall(`/api/inbox/${id}/unarchive`, { method: 'POST' })
}

/** 就地重跑：消息只带执行记录 id，后端反查任务后按手动执行跑一次 */
export async function rerunInbox(id: number): Promise<{ ok: boolean; jobId: number }> {
  return apiCall(`/api/inbox/${id}/rerun`, { method: 'POST' })
}
