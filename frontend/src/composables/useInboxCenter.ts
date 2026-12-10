// 全局站内信通知中心（单例）：轮询未读、常驻堆叠、逐条处理。
// 任何页面都能实时收到；首页铃铛与全局浮层（components/shell/NotificationCenter.vue）
// 共用这一份状态，轮询只起一份。
import { ref } from 'vue'
import router from '../router'
import { listInbox, markInboxRead, markAllInboxRead, replyInbox, type InboxMessage } from '../api/inbox'
import { showToast } from '../lib/common'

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
    const data = await listInbox(20)
    const unreadMsgs = (data?.messages || []).filter(m => !m.readAt)
    const maxId = unreadMsgs.reduce((mx, m) => Math.max(mx, m.id), 0)
    if (seenMaxId && maxId > seenMaxId) arriveId.value = maxId
    seenMaxId = Math.max(seenMaxId, maxId)
    msgs.value = unreadMsgs
    unread.value = data?.unread || 0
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

/** 打开：标记已读 + 跳转 link */
async function open(m: InboxMessage) {
  expanded.value = false
  try { await markInboxRead(m.id) } catch { /* 静默 */ }
  removeMsg(m.id)
  if (m.link) router.push(m.link)
}

/** 回复：写 replied_at + 打开对话面板预填引用（不自动发送） */
async function reply(m: InboxMessage) {
  try {
    const res = await replyInbox(m.id)
    expanded.value = false
    removeMsg(m.id)
    window.dispatchEvent(new CustomEvent('workbench:ai-prefill', { detail: { text: res.prefill } }))
  } catch {
    showToast('回复失败，请重试')
  }
}

/** ×：仅清除（标记已读，不跳转） */
async function clear(m: InboxMessage) {
  try { await markInboxRead(m.id) } catch { /* 静默 */ }
  removeMsg(m.id)
}

async function readAll() {
  try {
    await markAllInboxRead()
    msgs.value = []
    unread.value = 0
    expanded.value = false
  } catch {
    showToast('标记已读失败')
  }
}

/** 折叠态点卡片 = 展开堆叠；展开态点卡片 = 打开（iOS 语义） */
function cardClick(m: InboxMessage) {
  if (!expanded.value) { expanded.value = true; return }
  open(m)
}

function isFail(m: InboxMessage): boolean {
  return (m.subject || '').startsWith('失败')
}

function srcName(m: InboxMessage): string {
  if (m.source === 'job_run') return '任务'
  if (m.source === 'notify_user') return '提醒'
  return '系统'
}

/** 卡片正文摘要：去 Markdown 符号与空白，截断到两行足够 */
function bodyText(m: InboxMessage): string {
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
    start, stop, sync, toggle, open, reply, clear, readAll, cardClick,
    isFail, srcName, bodyText, timeText,
  }
}
