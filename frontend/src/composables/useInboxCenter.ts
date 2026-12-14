// 站内信「通知面」单例：轮询未读、常驻提示条（components/shell/NotificationCenter.vue）。
// 只负责一件事——告诉你来了一条新的；回顾与处置在收件箱页 /inbox（docs/10）。
// 活动栏未读角标与首页铃铛共用这里的 unread，轮询只起一份。
import { ref } from 'vue'
import router from '../router'
import { listInbox, markInboxRead, type InboxMessage } from '../api/inbox'

const msgs = ref<InboxMessage[]>([])
const unread = ref(0)
const expanded = ref(false)
/** 本轮新到达的消息 id：只给它播放入场动画（首次拉取不播） */
const arriveId = ref(0)

let timer: number | undefined
let seenMaxId = 0

/** 站内信轮询：未读进堆；新出现的滑入置顶 */
async function sync() {
  try {
    const data = await listInbox(20, 0, 'unread')
    const unreadMsgs = (data?.messages || []).filter(m => !m.readAt && !m.archivedAt)
    const maxId = unreadMsgs.reduce((mx, m) => Math.max(mx, m.id), 0)
    if (seenMaxId && maxId > seenMaxId) arriveId.value = maxId
    seenMaxId = Math.max(seenMaxId, maxId)
    msgs.value = unreadMsgs
    unread.value = data?.counts?.unread ?? data?.unread ?? 0
  } catch { /* 静默：通知失败不影响页面 */ }
}

/** 标签页重新可见时立即补一次，挂后台回来不用等下一轮 */
function onVisible() {
  if (document.visibilityState === 'visible') sync()
}

/** 启动轮询（幂等；App 级组件挂载时调用） */
function start() {
  if (timer !== undefined) return
  sync()
  timer = window.setInterval(sync, 30_000)
  document.addEventListener('visibilitychange', onVisible)
}

function stop() {
  if (timer !== undefined) {
    window.clearInterval(timer)
    timer = undefined
  }
  document.removeEventListener('visibilitychange', onVisible)
}

/** 本地移除一条已处理消息，避免等下一轮轮询 */
function removeMsg(id: number) {
  msgs.value = msgs.value.filter(m => m.id !== id)
  unread.value = Math.max(0, unread.value - 1)
  if (!msgs.value.length) expanded.value = false
}

function toggle() {
  expanded.value = !expanded.value
}

/**
 * 去收件箱：可选定位到某条（?m=<id>）。
 * 提示条不做「已读 + 跳转」的二合一——读与走分开，读不花钱、走才留痕（docs/10 §4.3）。
 */
function goInbox(m?: InboxMessage) {
  expanded.value = false
  if (m) router.push({ path: '/inbox', query: { m: String(m.id) } })
  else router.push('/inbox')
}

/** ×：这条不想再看到——标记已读并本地移除，不跳转 */
async function dismiss(m: InboxMessage) {
  try { await markInboxRead(m.id) } catch { /* 静默 */ }
  removeMsg(m.id)
}

/** 失败判定：优先用后端给的结果状态，历史消息退回标题前缀 */
function isFail(m: InboxMessage): boolean {
  if (m.status) return m.status === 'failed'
  return (m.subject || '').startsWith('失败')
}

function srcName(m: InboxMessage): string {
  if (m.source === 'job_run') return '任务'
  if (m.source === 'notify_user') return '提醒'
  return '系统'
}

/** 卡片摘要：优先用后端给的结论（summary），历史消息才退回正文开头 */
function bodyText(m: InboxMessage): string {
  const s = (m.summary || '').replace(/\s+/g, ' ').trim()
  if (s) return s.slice(0, 140)
  return (m.body || '').replace(/[#*`>]/g, '').replace(/\s+/g, ' ').trim().slice(0, 140)
}

/** 相对时间：刚刚 / N 分钟前 / N 小时前 / 昨天 HH:mm / MM-DD HH:mm */
function timeText(m: InboxMessage): string {
  const raw = (m.createdAt || '').trim()
  if (!raw) return ''
  const t = new Date(raw.replace(' ', 'T')).getTime()
  if (Number.isNaN(t)) return raw.slice(5, 16)
  const min = Math.floor((Date.now() - t) / 60_000)
  if (min < 1) return '刚刚'
  if (min < 60) return `${min} 分钟前`
  const d = new Date(t)
  const hhmm = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  const dayStart = new Date(new Date().toDateString()).getTime()
  if (t >= dayStart) return `${Math.floor(min / 60)} 小时前`
  if (t >= dayStart - 86_400_000) return `昨天 ${hhmm}`
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${hhmm}`
}

export function useInboxCenter() {
  return {
    msgs, unread, expanded, arriveId,
    start, stop, sync, toggle, goInbox, dismiss,
    isFail, srcName, bodyText, timeText,
  }
}
