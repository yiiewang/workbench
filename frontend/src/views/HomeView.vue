<script setup lang="ts">
// 功能首页：聚合各功能入口（file/todo/jobs/admin），并与原型保持同一套
// Hero + 入口宫格 + 最近动态 的三段结构。
// 数据来自现有接口：根目录文件列表 + 我的任务；接口失败只降级为空态，不阻塞页面。
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { currentUser, canManageUsers, hasFeature, checkAuth } from '../stores/auth'
import { getTree } from '../api/files'
import { getTasks } from '../api/tasks'
import type { Task } from '../api/tasks'
import { fetchUserInfo, updateMyEmail, updateMyNickname } from '../api/auth'
import { showToast, errMsg } from '../lib/common'
import { useInboxCenter } from '../composables/useInboxCenter'
import QuickSearchModal from '../components/modal/QuickSearchModal.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import Button from '../components/ui/Button.vue'
import IconButton from '../components/ui/IconButton.vue'
import Input from '../components/ui/Input.vue'
import Tag from '../components/ui/Tag.vue'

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
// 站内信轮询挂载在下方「站内信」段（syncInbox）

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
    ? { tone: 'info' as const, label: '文档' }
    : ['yml', 'yaml', 'json', 'toml'].includes(ext)
      ? { tone: 'warn' as const, label: '配置' }
      : { tone: 'neutral' as const, label: '代码' }
  return { ...f, kindTone: kind.tone, kindLabel: kind.label }
}))

// 任务条颜色 / 优先级标签与原型一致
const PRIORITY_PILL: Record<string, { tone: 'err' | 'neutral'; label: string }> = {
  high: { tone: 'err', label: '高' },
  medium: { tone: 'neutral', label: '中' },
  low: { tone: 'neutral', label: '低' },
}
const PRIORITY_BAR: Record<string, string> = {
  high: 'linear-gradient(var(--c-accent-warm), var(--c-accent-hot))',
  medium: 'linear-gradient(var(--c-accent), var(--c-accent-alt))',
  low: 'linear-gradient(var(--c-accent-alt), var(--c-ok))',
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
    tone: p.tone,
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

// ---------- 站内信（全局通知层：components/shell/NotificationCenter.vue） ----------
// 数据/轮询/处理逻辑在 useInboxCenter 单例里，任何页面都能收到通知；
// 首页这里只保留铃铛入口：未读 badge + 展开/收起全局通知层。
const { unread: inboxUnread, goInbox } = useInboxCenter()

// ---------- 个人资料（昵称 / 通知邮箱） ----------
// 昵称：显示名，留空回退登录名；登录名（name）不可在此修改，它仍是唯一键。
const profileVisible = ref(false)
const profileSaving = ref(false)
const profileForm = ref({ nickname: '', email: '' })
const profileLoginName = ref('')

async function openProfile() {
  profileVisible.value = true
  profileLoginName.value = currentUser.value?.userName || ''
  try {
    const data = await fetchUserInfo()
    profileForm.value = {
      nickname: data?.user?.nickname || '',
      email: data?.user?.email || '',
    }
    profileLoginName.value = data?.user?.userName || profileLoginName.value
  } catch { /* 静默：允许直接编辑后提交 */ }
}

async function saveProfile() {
  profileSaving.value = true
  try {
    await updateMyNickname(profileForm.value.nickname.trim())
    await updateMyEmail(profileForm.value.email.trim())
    // 刷新 userinfo：展示名（昵称 || 登录名）即时生效
    await checkAuth()
    profileVisible.value = false
    showToast('个人资料已保存')
  } catch (err: any) {
    showToast('保存失败：' + errMsg(err))
  } finally {
    profileSaving.value = false
  }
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
      <div class="inbox-wrap" @click.stop>
        <IconButton label="站内信" class="plain" @click="goInbox()">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 8-3 8h18s-3-1-3-8"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/></svg>
          <span v-if="inboxUnread" class="inbox-badge">{{ inboxUnread > 99 ? '99+' : inboxUnread }}</span>
        </IconButton>
      </div>
      <div class="avatar" title="个人资料" @click="openProfile">{{ initial }}</div>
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
          <!-- 显式安全几何标记：纯装饰节点，无文本/子节点/交互；变更内容或交互前必须重新评审 -->
          <div class="orb" data-living-pet-world-id="home-hero-orb" data-living-pet-role="surface"></div>
          <span class="float-pill a"><span class="dot"></span>{{ rootCount }} 个条目已索引</span>
          <span class="float-pill b"><span class="dot" style="background:var(--c-ok);box-shadow:0 0 8px var(--c-ok)"></span>{{ openCount }} 项任务进行中</span>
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
            <Tag :tone="f.kindTone">{{ f.kindLabel }}</Tag>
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
                <Tag :tone="t.tone">{{ t.priorityLabel }}</Tag>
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

    <!-- 个人资料：昵称（显示名）+ 通知邮箱 -->
    <ModalShell v-if="profileVisible" title="个人资料" width="400px" @close="profileVisible = false">
      <div class="profile-form">
        <div class="profile-row">
          <label>登录名</label>
          <div class="profile-static">{{ profileLoginName || '—' }}</div>
        </div>
        <div class="profile-row">
          <label>昵称</label>
          <Input v-model="profileForm.nickname" placeholder="显示用，留空则显示登录名" maxlength="24" />
        </div>
        <div class="profile-row">
          <label>通知邮箱</label>
          <Input v-model="profileForm.email" placeholder="任务到期提醒投递目标" />
        </div>
        <p class="profile-hint">昵称只影响展示；登录名不变（登录仍可用邮箱 / 手机号 / 登录名）。</p>
      </div>
      <template #actions>
        <Button @click="profileVisible = false">取消</Button>
        <Button variant="primary" :disabled="profileSaving" @click="saveProfile">保存</Button>
      </template>
    </ModalShell>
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
  color: var(--c-text);
  overflow: hidden;
}

/* ---------- 顶栏 ---------- */
.home-top {
  height: 60px;
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--sp-4);
  padding: 0 var(--page-x);
}
.home-top .spacer { flex: 1; }
.brand-mark {
  width: 30px; height: 30px; border-radius: var(--r-lg); flex: none;
  display: flex; align-items: center; justify-content: center;
  background: var(--skin-grad); color: var(--skin-avatar-fg);
  font-weight: var(--fw-bold); font-size: var(--fs-3);
  box-shadow: 0 6px 16px color-mix(in srgb, var(--c-accent) 35%, transparent);
}
.brand-name {
  font-size: var(--fs-3); font-weight: var(--fw-bold); letter-spacing: .16em; text-transform: uppercase;
}
.search {
  display: flex; align-items: center; gap: var(--sp-2); width: 250px; height: 34px; padding: 0 var(--sp-3);
  border-radius: var(--r-lg); background: color-mix(in srgb, var(--c-text) 4.5%, transparent);
  border: 1px solid var(--c-border); color: var(--c-text-mute); font-size: var(--fs-1);
  cursor: pointer;
}
.search svg { width: 14px; height: 14px; flex: none; }
.search span { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.search kbd {
  font-family: var(--font-mono); font-size: var(--fs-code); padding: var(--sp-1) var(--sp-1);
  border-radius: var(--r-sm); border: 1px solid var(--c-border); color: var(--c-text-mute);
}
.ui-icon-btn.plain { background: transparent; border-color: transparent; }
/* 站内信：铃铛未读 badge（通知堆叠在全局层 components/shell/NotificationCenter.vue） */
.inbox-wrap { position: relative; flex: none; }
.inbox-badge {
  position: absolute; top: -3px; right: -3px; min-width: 15px; height: 15px;
  padding: 0 var(--sp-1); border-radius: var(--r-md); background: var(--c-accent-hot); color: var(--c-text-on-accent);
  font-size: var(--fs-code); line-height: 15px; text-align: center; font-weight: var(--fw-semibold);
}

.avatar {
  width: 30px; height: 30px; border-radius: var(--r-lg); flex: none;
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  font-size: var(--fs-2); font-weight: var(--fw-bold); color: var(--skin-avatar-fg);
  background: var(--skin-avatar-grad);
}
.avatar.sm { width: 20px; height: 20px; border-radius: var(--r-md); font-size: var(--fs-code); }
.avatar.pink { background: linear-gradient(145deg, color-mix(in srgb, var(--c-accent-hot) 45%, var(--c-text-on-accent)), var(--c-accent-hot)); }
.avatar.amber { background: linear-gradient(145deg, color-mix(in srgb, var(--c-accent-warm) 45%, var(--c-text-on-accent)), var(--c-accent-warm)); }

/* 个人资料弹窗：登录名只读展示 + 两行可编辑字段 */
.profile-form { display: flex; flex-direction: column; gap: var(--sp-3); }
.profile-row { display: flex; align-items: center; gap: var(--sp-3); }
.profile-row label {
  flex: 0 0 68px; font-size: var(--fs-2); font-weight: var(--fw-semibold); color: var(--c-text-dim); text-align: right;
}
.profile-row .ui-input { flex: 1; min-width: 0; }
.profile-static {
  flex: 1; min-width: 0; padding: var(--sp-2) var(--sp-2); border-radius: var(--r-md);
  border: 1px dashed var(--c-border); font-size: var(--fs-2); color: var(--c-text-mute);
}
.profile-hint { margin: var(--sp-1) 0 0 var(--sp-lg-5); font-size: var(--fs-code); line-height: 1.7; color: var(--c-text-mute); }

/* ---------- 内容 ---------- */
.home-content {
  flex: 1; min-height: 0; padding: var(--page-y) var(--page-x);
  display: flex; flex-direction: column; gap: var(--sp-4);
}

.hero {
  position: relative; overflow: hidden; flex: none; height: 196px;
  border-radius: var(--r-xl); padding: var(--sp-6) var(--sp-7);
  display: flex; align-items: center; gap: var(--sp-6);
  background: var(--skin-hero);
  border: 1px solid var(--skin-hero-border);
  box-shadow: var(--skin-hero-shadow);
}
.hero::after {
  content: ""; position: absolute; width: 300px; height: 300px; right: 30px; top: -130px;
  border-radius: 50%;
  background: radial-gradient(circle, color-mix(in srgb, var(--c-accent-alt) 50%, transparent), transparent 66%);
  filter: blur(18px); opacity: .5;
}
.hero-left { position: relative; z-index: var(--z-local-1); flex: 1; min-width: 0; }
.hero .tag {
  display: inline-flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-code); color: var(--c-accent-text);
}
.dot {
  width: 6px; height: 6px; border-radius: 50%; display: block;
  background: var(--skin-grad); box-shadow: 0 0 8px color-mix(in srgb, var(--c-accent) 90%, transparent);
}
.hero h2 { font-size: var(--fs-display-sm); font-weight: var(--fw-bold); margin: var(--sp-3) 0 var(--sp-2); letter-spacing: .01em; color: var(--c-text); }
.hero p { font-size: var(--fs-2); color: var(--c-text-dim); line-height: 1.6; }
.prompt {
  margin-top: var(--sp-4); max-width: 620px; height: 46px; border-radius: var(--r-xl); padding: 0 var(--sp-2) 0 var(--sp-3);
  display: flex; align-items: center; gap: var(--sp-2); cursor: pointer;
  background: var(--skin-prompt);
  border: 1px solid color-mix(in srgb, var(--c-accent) 22%, transparent);
  -webkit-backdrop-filter: blur(14px); backdrop-filter: blur(14px);
}
.prompt .ph {
  flex: 1; font-size: var(--fs-2); color: var(--c-text-mute);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.prompt .chip {
  display: inline-flex; align-items: center; height: 24px; padding: 0 var(--sp-2); border-radius: var(--r-md);
  font-size: var(--fs-code); color: var(--c-code-text); background: color-mix(in srgb, var(--c-accent-alt) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--c-accent-alt) 25%, transparent); flex: none;
}
.prompt .send {
  width: 32px; height: 32px; border-radius: var(--r-lg); flex: none;
  display: flex; align-items: center; justify-content: center;
  background: var(--c-accent); color: var(--c-text-on-accent); box-shadow: 0 6px 16px color-mix(in srgb, var(--c-accent) 45%, transparent);
}
.prompt .send svg { width: 14px; height: 14px; }
.hero-right { position: relative; z-index: var(--z-local-1); flex: none; width: 240px; height: 100%; }
.orb {
  position: absolute; right: 54px; top: 18px; width: 126px; height: 126px; border-radius: 50%;
  background: radial-gradient(circle at 32% 28%, var(--c-text-on-accent), color-mix(in srgb, var(--c-accent) 45%, var(--c-text-on-accent)) 42%, var(--c-accent-alt) 100%);
  box-shadow: 0 0 44px color-mix(in srgb, var(--c-accent) 38%, transparent);
}
.orb::before, .orb::after { content: ""; position: absolute; border-radius: 50%; }
.orb::before { inset: -21px; border: 1px solid color-mix(in srgb, var(--c-accent) 18%, transparent); }
.orb::after { inset: -46px; border: 1px dashed color-mix(in srgb, var(--c-accent) 14%, transparent); }
.float-pill {
  position: absolute; display: flex; align-items: center; gap: var(--sp-2); height: 26px; padding: 0 var(--sp-2);
  border-radius: var(--r-xl); font-size: var(--fs-code); color: var(--c-text); white-space: nowrap;
  background: var(--skin-float);
  border: 1px solid var(--c-border);
  -webkit-backdrop-filter: blur(12px); backdrop-filter: blur(12px);
  box-shadow: 0 8px 20px color-mix(in srgb, var(--c-accent) 12%, transparent);
}
.float-pill.a { right: 12px; top: 12px; }
.float-pill.b { right: 118px; bottom: 8px; }

/* ---------- 功能宫格 ---------- */
.feature-grid { flex: none; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--sp-3); }
.feature {
  position: relative; overflow: hidden; padding: var(--sp-4) var(--sp-4) var(--sp-4); border-radius: var(--r-xl);
  background: var(--c-bg-raised); border: 1px solid var(--c-border);
  box-shadow: var(--sh-card);
  display: flex; flex-direction: column; gap: var(--sp-2); min-height: 156px;
  cursor: pointer;
  transition: border-color .18s, transform .18s, background .18s;
}
.feature:hover {
  border-color: color-mix(in srgb, var(--c-accent) 28%, transparent);
  background: color-mix(in srgb, var(--c-accent) 6%, transparent);
  transform: translateY(-2px);
}
.f-icon {
  width: 38px; height: 38px; border-radius: var(--r-xl);
  display: flex; align-items: center; justify-content: center;
}
.f-icon svg { width: 18px; height: 18px; }
.f-icon.v { background: color-mix(in srgb, var(--c-accent) 20%, transparent); color: var(--c-accent-text); }
.f-icon.c { background: color-mix(in srgb, var(--c-accent-alt) 18%, transparent); color: var(--c-code-text); }
.f-icon.y { background: color-mix(in srgb, var(--c-warn) 16%, transparent); color: var(--c-warn); }
.f-icon.p { background: color-mix(in srgb, var(--c-err) 16%, transparent); color: var(--c-err); }
.f-title { font-size: var(--fs-4); font-weight: var(--fw-semibold); color: var(--c-text); }
.f-desc { font-size: var(--fs-1); color: var(--c-text-mute); line-height: 1.55; flex: 1; }
.f-foot { display: flex; align-items: center; justify-content: space-between; font-size: var(--fs-code); color: var(--c-text-dim); }
.f-foot .arrow { transition: transform .18s; }
.feature:hover .f-foot .arrow { transform: translateX(3px); color: var(--c-accent-text); }

.home-empty {
  color: var(--c-text-mute); font-size: var(--fs-2);
  border: 1px dashed var(--c-border); border-radius: var(--r-xl); padding: var(--sp-6) var(--sp-6);
}

/* ---------- 底部双面板 ---------- */
.home-bottom { flex: 1; min-height: 0; display: grid; grid-template-columns: 1.4fr 1fr; gap: var(--sp-3); }
.card {
  background: var(--c-bg-raised); border: 1px solid var(--c-border); border-radius: var(--r-xl);
  box-shadow: var(--sh-card);
  -webkit-backdrop-filter: blur(16px) saturate(140%); backdrop-filter: blur(16px) saturate(140%);
}
.panel { display: flex; flex-direction: column; min-height: 0; overflow: hidden; }
.panel-head { flex: none; display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-4) var(--sp-4) var(--sp-3); }
.panel-head .t { font-size: var(--fs-2); font-weight: var(--fw-semibold); }
.panel-head .spacer { flex: 1; }
.panel-head .more { font-size: var(--fs-code); color: var(--c-text-mute); cursor: pointer; }
.panel-head .more:hover { color: var(--c-accent-text); }
.panel-empty { padding: var(--sp-1) var(--sp-4) var(--sp-3); font-size: var(--fs-code); color: var(--c-text-mute); }

.file-row {
  display: flex; align-items: center; gap: var(--sp-3); padding: var(--sp-3) var(--sp-4); cursor: pointer;
}
.file-row + .file-row { border-top: 1px solid var(--c-border-soft); }
.file-row:hover { background: color-mix(in srgb, var(--c-text) 3%, transparent); }
.ftile {
  width: 30px; height: 30px; border-radius: var(--r-lg); flex: none;
  display: flex; align-items: center; justify-content: center;
  font-size: var(--fs-code); font-weight: var(--fw-bold); letter-spacing: .03em;
  background-size: 20px 20px;
}
/* 图标类只显示图形（桌面端全局规则在 desktop.css，这里补一条压过 scoped 字号） */
.ftile:is(.ft-go, .ft-md, .ft-yml, .ft-html, .ft-img, .ft-other) {
  font-size: 0; letter-spacing: 0; color: transparent;
  background-position: center; background-repeat: no-repeat;
}
.file-row .meta { flex: 1; min-width: 0; }
.file-row .nm { font-size: var(--fs-2); font-weight: var(--fw-medium); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.file-row .sub { font-size: var(--fs-code); color: var(--c-text-mute); margin-top: var(--sp-1); }

.todo-mini { display: flex; align-items: flex-start; gap: var(--sp-2); padding: var(--sp-2) var(--sp-4); cursor: pointer; }
.todo-mini + .todo-mini { border-top: 1px solid var(--c-border-soft); }
.todo-mini:hover { background: color-mix(in srgb, var(--c-text) 3%, transparent); }
.todo-mini .bar { width: 3px; border-radius: var(--r-sm); align-self: stretch; flex: none; }
.todo-mini-main { flex: 1; min-width: 0; }
.todo-mini .nm {
  font-size: var(--fs-2); font-weight: var(--fw-medium); line-height: 1.5;
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.todo-mini .sub { display: flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-code); color: var(--c-text-mute); margin-top: var(--sp-1); }
.mini-progress { margin: var(--sp-1) var(--sp-4) var(--sp-3); }
.mini-progress .lbl { display: flex; justify-content: space-between; font-size: var(--fs-code); color: var(--c-text-mute); margin-bottom: var(--sp-2); }
.track { height: 5px; border-radius: var(--r-sm); background: color-mix(in srgb, var(--c-text) 8%, transparent); overflow: hidden; }
.track i { display: block; height: 100%; border-radius: var(--r-sm); background: var(--skin-grad); box-shadow: 0 0 10px color-mix(in srgb, var(--c-accent) 70%, transparent); }
</style>
