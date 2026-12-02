<script setup lang="ts">
// 功能首页：聚合各功能入口（file/todo/jobs/admin），并与原型保持同一套
// Hero + 入口宫格 + 最近动态 的三段结构。
// 数据来自现有接口：根目录文件列表 + 我的任务；接口失败只降级为空态，不阻塞页面。
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { currentUser, canManageUsers, hasFeature } from '../stores/auth'
import { showToast } from '../lib/common'
import { getTree } from '../api/files'
import { getTasks } from '../api/tasks'
import type { Task } from '../api/tasks'
import { listInbox, markInboxRead, markAllInboxRead, type InboxMessage } from '../api/inbox'
import QuickSearchModal from '../components/modal/QuickSearchModal.vue'

const router = useRouter()

// 全局 ⌘K 快速搜索：⌘K / Ctrl+K 或点搜索框打开
const quickSearchOpen = ref(false)

function onGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    quickSearchOpen.value = true
  }
}
onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onUnmounted(() => window.removeEventListener('keydown', onGlobalKeydown))
// 铃铛未读数：进首页拉一次（站内信是默认投递渠道，见 docs/08）
onMounted(refreshUnread)

// 按时段问候
const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return 'Good night'
  if (h < 12) return 'Good morning'
  if (h < 18) return 'Good afternoon'
  return 'Good evening'
})

const initial = computed(() => (currentUser.value?.userName || '?').charAt(0).toUpperCase())

// ---------- 数据 ----------
const rootFiles = ref<{ name: string; size: number }[]>([])
const rootCount = ref(0)
const tasks = ref<Task[]>([])

onMounted(async () => {
  const [tree, list] = await Promise.allSettled([getTree('/'), getTasks()])
  if (tree.status === 'fulfilled' && tree.value) {
    const dirs = Array.isArray(tree.value.dirs) ? tree.value.dirs : []
    const files = Array.isArray(tree.value.files) ? tree.value.files : []
    rootCount.value = dirs.length + files.length
    rootFiles.value = files.map((f: any) => ({ name: String(f.name || ''), size: Number(f.size) || 0 }))
  }
  if (list.status === 'fulfilled' && list.value) {
    tasks.value = Array.isArray(list.value.tasks) ? list.value.tasks : []
  }
})

const openTaskList = computed(() => tasks.value.filter(t => t.status !== 'done'))
const openCount = computed(() => openTaskList.value.length)
const totalCount = computed(() => tasks.value.length)
const doneCount = computed(() => tasks.value.filter(t => t.status === 'done').length)
const donePct = computed(() => totalCount.value ? Math.round(doneCount.value / totalCount.value * 100) : 0)

function formatSize(n: number): string {
  if (!n) return '0 B'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

function extOf(name: string): string {
  return (name.split('.').pop() || '').toLowerCase()
}

// 文件类型徽标：与原型同款短标签 + 配色
function ftileText(name: string): string {
  const ext = extOf(name)
  if (['go'].includes(ext)) return 'GO'
  if (['md', 'markdown'].includes(ext)) return 'MD'
  if (['yml', 'yaml'].includes(ext)) return 'CFG'
  if (['json'].includes(ext)) return 'JSON'
  if (['ts', 'tsx'].includes(ext)) return 'TS'
  if (['js', 'jsx'].includes(ext)) return 'JS'
  if (['py'].includes(ext)) return 'PY'
  if (['sh', 'bash'].includes(ext)) return 'SH'
  return (ext || 'FILE').slice(0, 3).toUpperCase()
}

function ftileClass(name: string): string {
  const ext = extOf(name)
  if (ext === 'go') return 'ft-go'
  if (['md', 'markdown'].includes(ext)) return 'ft-md'
  if (['yml', 'yaml', 'json', 'toml'].includes(ext)) return 'ft-yml'
  if (['html', 'htm'].includes(ext)) return 'ft-html'
  if (['png', 'jpg', 'jpeg', 'gif', 'svg', 'webp', 'ico', 'mp4', 'mov', 'mkv', 'mp3', 'wav'].includes(ext)) return 'ft-img'
  return 'ft-other'
}

const recentFiles = computed(() => rootFiles.value.slice(0, 5).map(f => {
  const ext = extOf(f.name)
  const kind = ext === 'md'
    ? { cls: 'cool', label: '文档' }
    : ['yml', 'yaml', 'json', 'toml'].includes(ext)
      ? { cls: 'warn', label: '配置' }
      : { cls: '', label: '代码' }
  return { ...f, kindCls: kind.cls, kindLabel: kind.label }
}))

// 任务条颜色 / 优先级标签与原型一致
const PRIORITY_PILL: Record<string, { cls: string; label: string }> = {
  high: { cls: 'hot', label: '高' },
  medium: { cls: '', label: '中' },
  low: { cls: '', label: '低' },
}
const PRIORITY_BAR: Record<string, string> = {
  high: 'linear-gradient(#ff9a3c, var(--dw-p))',
  medium: 'linear-gradient(var(--dw-v), var(--dw-c))',
  low: 'linear-gradient(var(--dw-c), #1fbf9a)',
}

function dueLabel(t: Task): string {
  if (!t.due) return '未排期'
  const today = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const todayStr = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`
  if (t.due === todayStr) return '今天' + (t.dueTime ? ' ' + t.dueTime : '')
  const d = new Date(t.due + 'T00:00:00')
  const diff = Math.round((d.getTime() - new Date(todayStr + 'T00:00:00').getTime()) / 86400000)
  if (diff === 1) return '明天'
  if (diff > 1 && diff < 7) return `周${'日一二三四五六'[d.getDay()]}`
  if (diff < 0) return `逾期 ${-diff} 天`
  return t.due.slice(5)
}

const openTasks = computed(() => openTaskList.value.slice(0, 4).map(t => {
  const p = PRIORITY_PILL[t.priority] || PRIORITY_PILL.medium
  return {
    id: t.id,
    title: t.title,
    bar: PRIORITY_BAR[t.priority] || PRIORITY_BAR.medium,
    dueLabel: dueLabel(t),
    pill: p.cls,
    priorityLabel: p.label,
    initial: (t.assignee || currentUser.value?.userName || '?').charAt(0).toUpperCase(),
    avatarTone: t.priority === 'high' ? 'pink' : t.priority === 'medium' ? 'amber' : '',
  }
}))

// ---------- 功能入口 ----------
interface FeatureCard {
  key: string
  title: string
  desc: string
  foot: string
  path: string
  tone: string
  icon: string
}

const cards = computed<FeatureCard[]>(() => {
  const list: FeatureCard[] = []
  if (hasFeature('file')) {
    list.push({
      key: 'file',
      title: '文件浏览器',
      desc: '浏览、预览与管理你的文件，右键即可分享',
      foot: `${rootCount.value} 个条目`,
      path: '/file',
      tone: 'c',
      icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
    })
  }
  if (hasFeature('todo')) {
    list.push({
      key: 'todo',
      title: 'Todo 看板',
      desc: '任务管理与进度跟踪，看板 / 日历双视图',
      foot: `${openCount.value} 项未完成`,
      path: '/todo',
      tone: 'v',
      icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
    })
    list.push({
      key: 'jobs',
      title: 'AI 定时任务',
      desc: '到点让 AI 自动执行，结果邮件送达',
      foot: '按 cron 自动执行',
      path: '/jobs',
      tone: 'y',
      icon: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 3"/>',
    })
  }
  if (canManageUsers.value) {
    list.push({
      key: 'admin',
      title: '用户管理',
      desc: '管理组织成员、角色与账号状态',
      foot: '成员与权限集中管理',
      path: '/admin',
      tone: 'p',
      icon: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>',
    })
  }
  return list
})

// ---------- 交互 ----------
function goFiles() { router.push('/file') }
function goTodo() { router.push('/todo') }

function openFile(name: string) {
  router.push({ path: '/file', hash: '#/' + encodeURIComponent(name) })
}

function openAi() {
  window.dispatchEvent(new CustomEvent('workbench:ai-open'))
}

// ---------- 站内信（原型顶栏铃铛） ----------
// 定时任务结果默认落到站内信（docs/08）：铃铛显示未读数，点开拉最近一页。
const inboxOpen = ref(false)
const inboxLoading = ref(false)
const inboxMessages = ref<InboxMessage[]>([])
const inboxUnread = ref(0)

async function refreshUnread() {
  try {
    const data = await listInbox(1)
    inboxUnread.value = data?.unread || 0
  } catch { /* 静默：未读数不影响首页 */ }
}

async function loadInbox() {
  inboxLoading.value = true
  try {
    const data = await listInbox(20)
    inboxMessages.value = data?.messages || []
    inboxUnread.value = data?.unread || 0
  } catch {
    inboxMessages.value = []
  } finally {
    inboxLoading.value = false
  }
}

function toggleInbox() {
  inboxOpen.value = !inboxOpen.value
  if (inboxOpen.value) loadInbox()
}

async function openMessage(m: InboxMessage) {
  inboxOpen.value = false
  if (!m.readAt) {
    try {
      await markInboxRead(m.id)
      m.readAt = 'now'
      inboxUnread.value = Math.max(0, inboxUnread.value - 1)
    } catch { /* 静默 */ }
  }
  if (m.link) router.push(m.link)
}

async function readAllInbox() {
  try {
    await markAllInboxRead()
    inboxMessages.value = inboxMessages.value.map(m => ({ ...m, readAt: m.readAt || 'now' }))
    inboxUnread.value = 0
  } catch {
    showToast('标记已读失败')
  }
}

function inboxTime(m: InboxMessage): string {
  return (m.createdAt || '').slice(5, 16)
}
</script>

<template>
  <div class="home">
    <div class="home-top">
      <div class="brand-mark">W</div>
      <div class="brand-name">Workbench</div>
      <span class="spacer"></span>
      <div class="search" title="全局搜索（⌘K）" @click="quickSearchOpen = true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/></svg>
        <span>搜索文件、任务…</span>
        <kbd>⌘K</kbd>
      </div>
      <div class="inbox-wrap">
        <button class="icon-btn plain" title="站内信" @click="toggleInbox">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 8-3 8h18s-3-1-3-8"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/></svg>
          <span v-if="inboxUnread" class="inbox-badge">{{ inboxUnread > 99 ? '99+' : inboxUnread }}</span>
        </button>
        <div v-if="inboxOpen" class="inbox-panel">
          <div class="inbox-head">
            <span>站内信</span>
            <span class="spacer"></span>
            <button v-if="inboxUnread" class="inbox-link" @click="readAllInbox">全部已读</button>
          </div>
          <div v-if="inboxLoading" class="inbox-empty">加载中…</div>
          <div v-else-if="!inboxMessages.length" class="inbox-empty">暂无站内信<br /><span>定时任务跑完会投递到这里</span></div>
          <div v-else class="inbox-list">
            <button
              v-for="m in inboxMessages" :key="m.id"
              class="inbox-item" :class="{ unread: !m.readAt }"
              @click="openMessage(m)"
            >
              <div class="inbox-item-top">
                <span class="inbox-dot" :class="{ on: !m.readAt }"></span>
                <span class="inbox-subject">{{ m.subject }}</span>
                <span class="inbox-time">{{ inboxTime(m) }}</span>
              </div>
              <div class="inbox-body">{{ (m.body || '').slice(0, 120) }}</div>
            </button>
          </div>
        </div>
      </div>
      <div class="avatar">{{ initial }}</div>
    </div>

    <div class="home-content">
      <!-- Hero：问候 + AI 输入入口 + 数据球 -->
      <div class="hero">
        <div class="hero-left">
          <span class="tag"><span class="dot"></span>{{ greeting }} · AI 助手在线</span>
          <h2>{{ greeting }}，{{ currentUser?.userName || 'Welcome' }}</h2>
          <p>
            <template v-if="currentUser?.orgName">当前组织 {{ currentUser.orgName }} · </template>
            文件、任务、定时执行与 AI 对话收敛在同一个工作台。
          </p>
          <div class="prompt" @click="openAi">
            <span class="ph">问点什么，或让 AI 改一段代码…</span>
            <span class="chip">@ 文件</span>
            <span class="send">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5M5 12l7-7 7 7"/></svg>
            </span>
          </div>
        </div>
        <div class="hero-right">
          <div class="orb"></div>
          <span class="float-pill a"><span class="dot"></span>{{ rootCount }} 个条目已索引</span>
          <span class="float-pill b"><span class="dot" style="background:var(--dw-ok);box-shadow:0 0 8px var(--dw-ok)"></span>{{ openCount }} 项任务进行中</span>
        </div>
      </div>

      <!-- 功能入口宫格 -->
      <div v-if="cards.length" class="feature-grid">
        <div
          v-for="c in cards"
          :key="c.key"
          class="feature"
          @click="router.push(c.path)"
        >
          <span class="f-icon" :class="c.tone">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="c.icon" />
          </span>
          <div class="f-title">{{ c.title }}</div>
          <div class="f-desc">{{ c.desc }}</div>
          <div class="f-foot"><span>{{ c.foot }}</span><span class="arrow">→</span></div>
        </div>
      </div>

      <div v-else class="home-empty">
        当前组织未启用任何功能，请联系管理员开通。
      </div>

      <!-- 最近文件 + 进行中任务 -->
      <div v-if="cards.length" class="home-bottom">
        <div class="card panel">
          <div class="panel-head">
            <span class="t">最近文件</span>
            <span class="spacer"></span>
            <span class="more" @click="goFiles">查看全部 {{ rootCount }} →</span>
          </div>
          <div
            v-for="f in recentFiles"
            :key="f.name"
            class="file-row"
            @click="openFile(f.name)"
          >
            <span class="ftile" :class="ftileClass(f.name)">{{ ftileText(f.name) }}</span>
            <div class="meta">
              <div class="nm">{{ f.name }}</div>
              <div class="sub">根目录 · {{ formatSize(f.size) }}</div>
            </div>
            <span class="pill" :class="f.kindCls">{{ f.kindLabel }}</span>
          </div>
          <div v-if="!recentFiles.length" class="panel-empty">根目录暂无文件</div>
        </div>

        <div class="card panel">
          <div class="panel-head">
            <span class="t">进行中任务</span>
            <span class="spacer"></span>
            <span class="more" @click="goTodo">看板 →</span>
          </div>
          <div v-for="t in openTasks" :key="t.id" class="todo-mini" @click="goTodo">
            <span class="bar" :style="{ background: t.bar }"></span>
            <div class="todo-mini-main">
              <div class="nm">{{ t.title }}</div>
              <div class="sub">
                <span class="avatar sm" :class="t.avatarTone">{{ t.initial }}</span>
                {{ t.dueLabel }} ·
                <span class="pill" :class="t.pill">{{ t.priorityLabel }}</span>
              </div>
            </div>
          </div>
          <div v-if="!openTasks.length" class="panel-empty">暂无进行中任务</div>
          <div class="mini-progress" style="margin-top:auto">
            <div class="lbl"><span>任务完成 {{ doneCount }} / {{ totalCount }}</span><span>{{ donePct }}%</span></div>
            <div class="track"><i :style="{ width: donePct + '%' }"></i></div>
          </div>
        </div>
      </div>
    </div>

    <!-- 全局 ⌘K 快速搜索 -->
    <QuickSearchModal v-if="quickSearchOpen" :tasks="tasks" :root-files="rootFiles" @close="quickSearchOpen = false" />
  </div>
</template>

<style scoped>
.home {
  flex: 1;
  min-width: 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  color: var(--dw-text);
  overflow: hidden;
}

/* ---------- 顶栏 ---------- */
.home-top {
  height: 60px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 0 var(--dw-page-x);
}
.home-top .spacer { flex: 1; }
.brand-mark {
  width: 30px; height: 30px; border-radius: 9px; flex: none;
  display: flex; align-items: center; justify-content: center;
  background: var(--dw-grad); color: #0b0c14;
  font-weight: 800; font-size: 13px;
  box-shadow: 0 6px 16px rgba(124, 92, 255, .35);
}
.brand-name {
  font-size: 13px; font-weight: 700; letter-spacing: .16em; text-transform: uppercase;
}
.search {
  display: flex; align-items: center; gap: 8px; width: 250px; height: 34px; padding: 0 12px;
  border-radius: 11px; background: rgba(var(--dw-w), .045);
  border: 1px solid var(--dw-line); color: var(--dw-mute); font-size: 11.5px;
  cursor: pointer;
}
.search svg { width: 14px; height: 14px; flex: none; }
.search span { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.search kbd {
  font-family: var(--dw-mono); font-size: 9px; padding: 1px 5px;
  border-radius: 4px; border: 1px solid var(--dw-line); color: var(--dw-mute);
}
.icon-btn {
  width: 32px; height: 32px; flex: none; border-radius: 10px;
  display: flex; align-items: center; justify-content: center;
  color: var(--dw-dim); background: rgba(var(--dw-w), .045); border: 1px solid var(--dw-line);
  cursor: pointer; padding: 0;
}
.icon-btn.plain { background: transparent; border-color: transparent; }
.icon-btn svg { width: 15px; height: 15px; }
.icon-btn:hover { color: var(--dw-text); background: rgba(var(--dw-w), .06); }
/* 站内信：铃铛未读 badge + 浮层列表 */
.inbox-wrap { position: relative; flex: none; }
.inbox-badge {
  position: absolute; top: -3px; right: -3px; min-width: 15px; height: 15px;
  padding: 0 4px; border-radius: 8px; background: var(--dw-p); color: #fff;
  font-size: 9px; line-height: 15px; text-align: center; font-weight: 600;
}
.inbox-panel {
  position: absolute; top: 38px; right: 0; width: 320px; max-height: 380px;
  display: flex; flex-direction: column; overflow: hidden; z-index: 30;
  border-radius: 12px; border: 1px solid var(--dw-line);
  background: var(--dw-card); box-shadow: 0 14px 40px rgba(0, 0, 0, .35);
}
.inbox-head {
  display: flex; align-items: center; gap: 8px; padding: 10px 12px;
  border-bottom: 1px solid var(--dw-line-soft); font-size: 11px; color: var(--dw-mute);
}
.inbox-head .spacer { flex: 1; }
.inbox-link { border: none; background: none; color: var(--dw-accent-text); font-size: 10.5px; cursor: pointer; padding: 0; }
.inbox-list { overflow-y: auto; }
.inbox-empty { padding: 26px 12px; text-align: center; font-size: 11px; color: var(--dw-mute); line-height: 1.9; }
.inbox-empty span { font-size: 10px; color: var(--dw-mute); opacity: .8; }
.inbox-item {
  display: block; width: 100%; text-align: left; border: none; background: none;
  padding: 9px 12px; border-bottom: 1px solid var(--dw-line-soft); cursor: pointer;
}
.inbox-item:hover { background: rgba(var(--dw-w), .04); }
.inbox-item-top { display: flex; align-items: center; gap: 6px; }
.inbox-dot { width: 6px; height: 6px; border-radius: 50%; background: transparent; flex: none; }
.inbox-dot.on { background: var(--dw-accent-text); box-shadow: 0 0 6px var(--dw-accent-text); }
.inbox-subject { flex: 1; min-width: 0; font-size: 11.5px; color: var(--dw-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inbox-item.unread .inbox-subject { font-weight: 600; }
.inbox-time { flex: none; font-size: 9.5px; color: var(--dw-mute); font-family: var(--dw-mono); }
.inbox-body {
  margin-top: 3px; padding-left: 12px; font-size: 10px; line-height: 1.6; color: var(--dw-mute);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.avatar {
  width: 30px; height: 30px; border-radius: 10px; flex: none;
  display: flex; align-items: center; justify-content: center;
  font-size: 12px; font-weight: 700; color: #0d0f18;
  background: linear-gradient(145deg, #c9bcff, var(--dw-c));
}
.avatar.sm { width: 20px; height: 20px; border-radius: 7px; font-size: 9px; }
.avatar.pink { background: linear-gradient(145deg, #ffd0e4, var(--dw-p)); }
.avatar.amber { background: linear-gradient(145deg, #ffe0ac, var(--dw-y)); }

/* ---------- 内容 ---------- */
.home-content {
  flex: 1; min-height: 0; padding: var(--dw-page-y) var(--dw-page-x);
  display: flex; flex-direction: column; gap: 18px;
}

.hero {
  position: relative; overflow: hidden; flex: none; height: 196px;
  border-radius: 24px; padding: 26px 32px;
  display: flex; align-items: center; gap: 24px;
  background: var(--dw-hero);
  border: 1px solid var(--dw-hero-border);
  box-shadow: var(--dw-hero-shadow);
}
.hero::after {
  content: ""; position: absolute; width: 300px; height: 300px; right: 30px; top: -130px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(34, 211, 238, .5), transparent 66%);
  filter: blur(18px); opacity: .5;
}
.hero-left { position: relative; z-index: 1; flex: 1; min-width: 0; }
.hero .tag {
  display: inline-flex; align-items: center; gap: 7px; font-size: 10.5px; color: var(--dw-accent-text);
}
.dot {
  width: 6px; height: 6px; border-radius: 50%; display: block;
  background: var(--dw-grad); box-shadow: 0 0 8px rgba(124, 92, 255, .9);
}
.hero h2 { font-size: 27px; font-weight: 700; margin: 11px 0 6px; letter-spacing: .01em; color: var(--dw-text); }
.hero p { font-size: 12.5px; color: var(--dw-dim); line-height: 1.6; }
.prompt {
  margin-top: 16px; max-width: 620px; height: 46px; border-radius: 14px; padding: 0 8px 0 12px;
  display: flex; align-items: center; gap: 9px; cursor: pointer;
  background: var(--dw-prompt);
  border: 1px solid rgba(124, 92, 255, .22);
  -webkit-backdrop-filter: blur(14px); backdrop-filter: blur(14px);
}
.prompt .ph {
  flex: 1; font-size: 12.5px; color: var(--dw-mute);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.prompt .chip {
  display: inline-flex; align-items: center; height: 24px; padding: 0 8px; border-radius: 8px;
  font-size: 10px; color: var(--dw-code); background: rgba(34, 211, 238, .12);
  border: 1px solid rgba(34, 211, 238, .25); flex: none;
}
.prompt .send {
  width: 32px; height: 32px; border-radius: 10px; flex: none;
  display: flex; align-items: center; justify-content: center;
  background: var(--dw-v); color: #fff; box-shadow: 0 6px 16px rgba(124, 92, 255, .45);
}
.prompt .send svg { width: 14px; height: 14px; }
.hero-right { position: relative; z-index: 1; flex: none; width: 240px; height: 100%; }
.orb {
  position: absolute; right: 54px; top: 18px; width: 126px; height: 126px; border-radius: 50%;
  background: radial-gradient(circle at 32% 28%, #fff, #a99bff 42%, var(--dw-c) 100%);
  box-shadow: 0 0 44px rgba(124, 92, 255, .38);
}
.orb::before, .orb::after { content: ""; position: absolute; border-radius: 50%; }
.orb::before { inset: -21px; border: 1px solid rgba(124, 92, 255, .18); }
.orb::after { inset: -46px; border: 1px dashed rgba(124, 92, 255, .14); }
.float-pill {
  position: absolute; display: flex; align-items: center; gap: 6px; height: 26px; padding: 0 10px;
  border-radius: 13px; font-size: 10px; color: var(--dw-text); white-space: nowrap;
  background: var(--dw-float);
  border: 1px solid var(--dw-line);
  -webkit-backdrop-filter: blur(12px); backdrop-filter: blur(12px);
  box-shadow: 0 8px 20px rgba(76, 52, 180, .12);
}
.float-pill.a { right: 12px; top: 12px; }
.float-pill.b { right: 118px; bottom: 8px; }

/* ---------- 功能宫格 ---------- */
.feature-grid { flex: none; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; }
.feature {
  position: relative; overflow: hidden; padding: 17px 18px 15px; border-radius: 18px;
  background: var(--dw-card); border: 1px solid var(--dw-line);
  box-shadow: var(--dw-shadow-card);
  display: flex; flex-direction: column; gap: 9px; min-height: 156px;
  cursor: pointer;
  transition: border-color .18s, transform .18s, background .18s;
}
.feature:hover {
  border-color: rgba(124, 92, 255, .28);
  background: rgba(124, 92, 255, .06);
  transform: translateY(-2px);
}
.f-icon {
  width: 38px; height: 38px; border-radius: 12px;
  display: flex; align-items: center; justify-content: center;
}
.f-icon svg { width: 18px; height: 18px; }
.f-icon.v { background: rgba(124, 92, 255, .2); color: var(--dw-accent-text); }
.f-icon.c { background: rgba(34, 211, 238, .18); color: var(--dw-code); }
.f-icon.y { background: rgba(255, 176, 32, .16); color: var(--dw-warn); }
.f-icon.p { background: rgba(255, 77, 157, .16); color: var(--dw-err); }
.f-title { font-size: 14px; font-weight: 650; color: var(--dw-text); }
.f-desc { font-size: 11px; color: var(--dw-mute); line-height: 1.55; flex: 1; }
.f-foot { display: flex; align-items: center; justify-content: space-between; font-size: 10.5px; color: var(--dw-dim); }
.f-foot .arrow { transition: transform .18s; }
.feature:hover .f-foot .arrow { transform: translateX(3px); color: var(--dw-accent-text); }

.home-empty {
  color: var(--dw-mute); font-size: 12px;
  border: 1px dashed var(--dw-line); border-radius: 16px; padding: 24px 28px;
}

/* ---------- 底部双面板 ---------- */
.home-bottom { flex: 1; min-height: 0; display: grid; grid-template-columns: 1.4fr 1fr; gap: 14px; }
.card {
  background: var(--dw-card); border: 1px solid var(--dw-line); border-radius: 18px;
  box-shadow: var(--dw-shadow-card);
  -webkit-backdrop-filter: blur(16px) saturate(140%); backdrop-filter: blur(16px) saturate(140%);
}
.panel { display: flex; flex-direction: column; min-height: 0; overflow: hidden; }
.panel-head { flex: none; display: flex; align-items: center; gap: 8px; padding: 15px 18px 12px; }
.panel-head .t { font-size: 12.5px; font-weight: 650; }
.panel-head .spacer { flex: 1; }
.panel-head .more { font-size: 10.5px; color: var(--dw-mute); cursor: pointer; }
.panel-head .more:hover { color: var(--dw-accent-text); }
.panel-empty { padding: 4px 18px 14px; font-size: 10.5px; color: var(--dw-mute); }

.file-row {
  display: flex; align-items: center; gap: 11px; padding: 11px 18px; cursor: pointer;
}
.file-row + .file-row { border-top: 1px solid var(--dw-line-soft); }
.file-row:hover { background: rgba(var(--dw-w), .03); }
.ftile {
  width: 30px; height: 30px; border-radius: 9px; flex: none;
  display: flex; align-items: center; justify-content: center;
  font-size: 8.5px; font-weight: 700; letter-spacing: .03em;
  background-size: 20px 20px;
}
/* 图标类只显示图形（桌面端全局规则在 desktop.css，这里补一条压过 scoped 字号） */
.ftile:is(.ft-go, .ft-md, .ft-yml, .ft-html, .ft-img, .ft-other) {
  font-size: 0; letter-spacing: 0; color: transparent;
  background-position: center; background-repeat: no-repeat;
}
.file-row .meta { flex: 1; min-width: 0; }
.file-row .nm { font-size: 12px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.file-row .sub { font-size: 10px; color: var(--dw-mute); margin-top: 3px; }
.pill {
  display: inline-flex; align-items: center; gap: 5px; height: 21px; padding: 0 9px;
  border-radius: 11px; font-size: 10px; color: var(--dw-dim);
  border: 1px solid var(--dw-line); background: rgba(var(--dw-w), .04); white-space: nowrap;
}
.pill.hot { color: var(--dw-err); border-color: rgba(255, 77, 157, .32); background: rgba(255, 77, 157, .12); }
.pill.cool { color: var(--dw-code); border-color: rgba(34, 211, 238, .3); background: rgba(34, 211, 238, .1); }
.pill.ok { color: var(--dw-ok); border-color: rgba(52, 211, 153, .3); background: rgba(52, 211, 153, .1); }
.pill.warn { color: var(--dw-warn); border-color: rgba(255, 176, 32, .3); background: rgba(255, 176, 32, .1); }

.todo-mini { display: flex; align-items: flex-start; gap: 10px; padding: 8px 18px; cursor: pointer; }
.todo-mini + .todo-mini { border-top: 1px solid var(--dw-line-soft); }
.todo-mini:hover { background: rgba(var(--dw-w), .03); }
.todo-mini .bar { width: 3px; border-radius: 2px; align-self: stretch; flex: none; }
.todo-mini-main { flex: 1; min-width: 0; }
.todo-mini .nm {
  font-size: 12px; font-weight: 500; line-height: 1.5;
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.todo-mini .sub { display: flex; align-items: center; gap: 6px; font-size: 10px; color: var(--dw-mute); margin-top: 5px; }
.mini-progress { margin: 4px 18px 14px; }
.mini-progress .lbl { display: flex; justify-content: space-between; font-size: 10px; color: var(--dw-mute); margin-bottom: 7px; }
.track { height: 5px; border-radius: 3px; background: rgba(var(--dw-w), .08); overflow: hidden; }
.track i { display: block; height: 100%; border-radius: 3px; background: var(--dw-grad); box-shadow: 0 0 10px rgba(124, 92, 255, .7); }
</style>
