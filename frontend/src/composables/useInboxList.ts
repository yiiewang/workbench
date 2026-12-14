// 收件箱列表（/inbox）单例：视图与侧栏共用一份数据，换筛选不重复拉。
// 与 useInboxCenter（通知面）分开：那边只管「有没有新的」，这边管「有哪些、怎么处理」。
import { computed, ref } from 'vue'
import {
  archiveInbox, listInbox, markAllInboxRead, markInboxRead, replyInbox, rerunInbox, unarchiveInbox,
  type InboxCounts, type InboxFilter, type InboxMessage,
} from '../api/inbox'
import { showToast } from '../lib/common'
import { useInboxCenter } from './useInboxCenter'

const PAGE = 30

const filter = ref<InboxFilter>('all')
const messages = ref<InboxMessage[]>([])
const counts = ref<InboxCounts>({ unread: 0, failed: 0, archived: 0, total: 0 })
const loading = ref(false)
const hasMore = ref(false)
const selectedId = ref(0)

const selected = computed(() => messages.value.find(m => m.id === selectedId.value) || null)

/** 拉一页；reset=true 时回到最新一页 */
async function load(reset = true) {
  if (loading.value) return
  loading.value = true
  try {
    const before = reset ? 0 : (messages.value[messages.value.length - 1]?.id || 0)
    const data = await listInbox(PAGE, before, filter.value)
    const list = data?.messages || []
    messages.value = reset ? list : [...messages.value, ...list]
    hasMore.value = list.length === PAGE
    if (data?.counts) counts.value = data.counts
    else counts.value = { ...counts.value, unread: data?.unread || 0 }
    // 选中项被筛掉时清空选中，不再兜底落到第一条：详情是滑出抽屉，
    // 自动打开会打断浏览（只有深链 ?m=<id> 才应该打开它）
    if (reset && selectedId.value && !messages.value.some(m => m.id === selectedId.value)) {
      selectedId.value = 0
    }
  } catch {
    showToast('加载收件箱失败')
  } finally {
    loading.value = false
  }
}

async function setFilter(f: InboxFilter) {
  if (filter.value === f) return
  filter.value = f
  selectedId.value = 0
  await load(true)
}

/** 选中即已读：读与归档是两个独立状态（docs/10 §5.2） */
async function select(m: InboxMessage) {
  selectedId.value = m.id
  if (m.readAt) return
  m.readAt = new Date().toISOString()
  counts.value = { ...counts.value, unread: Math.max(0, counts.value.unread - 1) }
  try {
    await markInboxRead(m.id)
    useInboxCenter().sync()
  } catch {
    m.readAt = ''
    counts.value = { ...counts.value, unread: counts.value.unread + 1 }
  }
}

/** 深链定位（?m=<id>）：当前页找不到就往后翻，直到命中或没有更多 */
async function selectById(id: number) {
  if (!id) return
  const hit = messages.value.find(m => m.id === id)
  if (hit) { await select(hit); return }
  for (let i = 0; i < 5 && hasMore.value; i++) {
    await load(false)
    const m = messages.value.find(x => x.id === id)
    if (m) { await select(m); return }
  }
  showToast('这条消息不在当前列表里，换个筛选试试')
}

/** 归档 / 取消归档：本地摘掉 + 计数跟着走，不等下一次请求 */
async function toggleArchive(m: InboxMessage) {
  const archiving = !m.archivedAt
  try {
    await (archiving ? archiveInbox(m.id) : unarchiveInbox(m.id))
  } catch {
    showToast(archiving ? '归档失败' : '取消归档失败')
    return
  }
  if (!m.readAt && archiving) counts.value = { ...counts.value, unread: Math.max(0, counts.value.unread - 1) }
  counts.value = { ...counts.value, archived: Math.max(0, counts.value.archived + (archiving ? 1 : -1)) }
  if (archiving) m.archivedAt = new Date().toISOString()
  else m.archivedAt = ''
  if (!m.readAt) m.readAt = new Date().toISOString()
  // 归档件只在「已归档」里出现，取消归档同理：当前筛选下就不该继续留着
  const belongs = (filter.value === 'archived') === archiving
  if (!belongs) {
    const idx = messages.value.findIndex(x => x.id === m.id)
    if (idx >= 0) messages.value.splice(idx, 1)
    if (selectedId.value === m.id) selectedId.value = 0
  }
  useInboxCenter().sync()
  showToast(archiving ? '已归档' : '已放回收件箱')
}

/** 回复：写 replied_at 并预填进 AI 对话，不自动发送 */
async function reply(m: InboxMessage) {
  try {
    const res = await replyInbox(m.id)
    if (!m.readAt) m.readAt = new Date().toISOString()
    counts.value = { ...counts.value, unread: Math.max(0, counts.value.unread - 1) }
    window.dispatchEvent(new CustomEvent('workbench:ai-prefill', { detail: { text: res.prefill } }))
    useInboxCenter().sync()
  } catch {
    showToast('回复失败，请重试')
  }
}

/** 能不能就地重跑：只有任务执行产生的消息带执行记录 */
function canRerun(m: InboxMessage): boolean {
  return m.source === 'job_run' && !!m.sourceId
}

/** 就地重跑：新执行会另写一条消息，旧消息保持原样 */
async function rerun(m: InboxMessage) {
  try {
    await rerunInbox(m.id)
    showToast('已触发重跑，完成后会收到新的消息')
  } catch {
    showToast('重跑失败，请到任务页手动执行')
  }
}

/** 摘要：优先用后端给的结论，历史消息退回正文开头（去 markdown 符号） */
function summaryText(m: InboxMessage): string {
  const s = (m.summary || '').replace(/\s+/g, ' ').trim()
  if (s) return s
  return (m.body || '').replace(/[#*`>]/g, '').replace(/\s+/g, ' ').trim().slice(0, 140)
}

/** 全部已读：只清未读，不动归档与列表（读不是删除） */
async function readAll() {
  try {
    await markAllInboxRead()
    const now = new Date().toISOString()
    for (const m of messages.value) if (!m.readAt) m.readAt = now
    counts.value = { ...counts.value, unread: 0 }
    // 「未读」筛选下清空后列表会空，回到「全部」，否则看起来像消息丢了
    if (filter.value === 'unread') await setFilter('all')
    useInboxCenter().sync()
    showToast('已全部标为已读')
  } catch {
    showToast('标记已读失败')
  }
}

export function useInboxList() {
  return {
    filter, messages, counts, loading, hasMore, selectedId, selected,
    load, setFilter, select, selectById, toggleArchive, reply, readAll,
    rerun, canRerun, summaryText,
  }
}
