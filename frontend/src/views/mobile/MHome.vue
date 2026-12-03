<script setup lang="ts">
// 移动端首页：问候 + AI Hero 卡 + 快捷入口 + 最近文件（数据全部来自现有接口，失败只降级为空态）
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { loggedIn, currentUser } from '../../stores/auth'
import { getTree } from '../../api/files'
import { getTasks } from '../../api/tasks'
import { getAIStatus } from '../../api/ai'
import { formatSize, showToast } from '../../lib/common'
import { fileTile } from './fileTile'

const router = useRouter()

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '夜深了'
  if (h < 12) return '早上好'
  if (h < 18) return '下午好'
  return '晚上好'
})

// ---- 数据：根目录文件 / 我的任务 / AI 状态（定时任务只在 PC 提供，不在移动端取数）----
const rootFiles = ref<{ name: string; size: number }[]>([])
const rootCount = ref(0)
const openTodoCount = ref(0)
const aiEnabled = ref(false)
const aiModel = ref('')

onMounted(async () => {
  const [tree, list, status] = await Promise.allSettled([
    getTree('/'),
    getTasks(),
    getAIStatus(),
  ])

  if (tree.status === 'fulfilled' && tree.value) {
    const dirs = Array.isArray(tree.value.dirs) ? tree.value.dirs : []
    const files = Array.isArray(tree.value.files) ? tree.value.files : []
    rootCount.value = dirs.length + files.length
    rootFiles.value = files.map((f: any) => ({ name: String(f.name || ''), size: Number(f.size) || 0 }))
  }

  if (list.status === 'fulfilled' && list.value) {
    const data: any = list.value
    const u = data?.orgs?.[String(currentUser.value?.orgId)]?.[String(currentUser.value?.userId)]
    const tasks = Array.isArray(u?.tasks) ? u.tasks : (Array.isArray(data?.tasks) ? data.tasks : [])
    openTodoCount.value = tasks.filter((t: any) => t.status !== 'done').length
  }

  if (status.status === 'fulfilled' && status.value) {
    aiEnabled.value = !!status.value.enabled
    aiModel.value = status.value.model || ''
  }
})

const heroTag = computed(() => {
  if (!aiEnabled.value) return 'AI 助手 · 未配置'
  return aiModel.value ? `AI 助手 · ${aiModel.value} 在线` : 'AI 助手 · 在线'
})

const entries = computed(() => [
  {
    to: '/m/files',
    title: '文件',
    desc: `${rootCount.value} 个文件`,
    tone: 'accent',
    icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
  },
  {
    to: '/m/todo',
    title: '待办',
    desc: `${openTodoCount.value} 项进行中`,
    tone: 'green',
    icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
  },
])

// 最近文件：根目录前 3 个文件
const recentFiles = computed(() => rootFiles.value.slice(0, 3))

function openFile(name: string) {
  router.push({ path: '/m/file', query: { path: '/' + name } })
}

function onBell() {
  showToast('暂无新通知')
}
</script>

<template>
<div class="m-home">
  <header class="m-home-head">
    <div class="m-head-grow">
      <h1>{{ loggedIn ? greeting + '，' + (currentUser?.userName || '') : '未登录' }}</h1>
      <p>{{ currentUser?.orgName || '登录后查看组织信息' }}</p>
    </div>
    <button class="m-icon-btn" title="通知" @click="onBell">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/></svg>
    </button>
  </header>

  <RouterLink to="/m/ai" class="m-ai-card">
    <span class="m-ai-tag"><i :class="{ off: !aiEnabled }"></i>{{ heroTag }}</span>
    <h2>让 AI 读你的代码</h2>
    <p>引用文件提问，或让它到点自动执行。</p>
    <div class="m-ai-actions">
      <span class="m-btn primary">开始对话</span>
      <span class="m-btn ghost">历史会话</span>
    </div>
  </RouterLink>

  <div class="m-group">
    <div class="m-group-title">快捷入口</div>
    <div class="m-card">
      <RouterLink v-for="e in entries" :key="e.to" :to="e.to" class="m-row">
        <span class="m-tile" :class="e.tone">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="e.icon"></svg>
        </span>
        <div class="m-row-main">
          <div class="m-row-name">{{ e.title }}</div>
          <div class="m-row-meta">{{ e.desc }}</div>
        </div>
        <svg class="m-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
      </RouterLink>
    </div>
  </div>

  <div class="m-group">
    <div class="m-group-title">最近打开</div>
    <div class="m-card">
      <div v-for="f in recentFiles" :key="f.name" class="m-row" @click="openFile(f.name)">
        <span class="m-tile">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/></svg>
        </span>
        <div class="m-row-main">
          <div class="m-row-name">{{ f.name }}</div>
          <div class="m-row-meta">根目录 · {{ formatSize(f.size) }}</div>
        </div>
        <span class="m-type">{{ fileTile(f.name).text }}</span>
      </div>
      <div v-if="!recentFiles.length" class="m-home-empty">根目录暂无文件</div>
    </div>
  </div>

  <div v-if="!loggedIn" class="m-login-hint">
    <RouterLink to="/login" class="m-login-link">登录后使用完整功能</RouterLink>
  </div>
</div>
</template>

<style scoped>
.m-home { padding: 4px 0 24px; }

/* 标题区 */
.m-home-head { display: flex; align-items: flex-start; gap: 8px; padding: 4px 20px 14px; }
.m-head-grow { flex: 1; min-width: 0; }
.m-home-head h1 { margin: 0; font-size: 28px; font-weight: 700; letter-spacing: -.02em; color: var(--text); }
.m-home-head p { margin: 4px 0 0; font-size: 13px; color: var(--text-muted); }
.m-icon-btn {
  width: 32px; height: 32px; padding: 0; border: 0; background: none; border-radius: 50%;
  display: flex; align-items: center; justify-content: center; color: var(--accent);
}
.m-icon-btn svg { width: 22px; height: 22px; }

/* AI 卡 */
.m-ai-card {
  display: block; margin: 0 16px 20px; padding: 16px; border-radius: 14px;
  background: var(--glass); border: 1px solid var(--border);
  color: var(--text); text-decoration: none;
}
.m-ai-tag { display: inline-flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-dim); }
.m-ai-tag i { width: 6px; height: 6px; border-radius: 50%; background: #30d158; }
.m-ai-tag i.off { background: var(--text-muted); }
.m-ai-card h2 { margin: 8px 0 4px; font-size: 20px; font-weight: 700; letter-spacing: -.01em; }
.m-ai-card p { margin: 0; font-size: 13px; line-height: 1.5; color: var(--text-dim); }
.m-ai-actions { display: flex; gap: 10px; margin-top: 14px; }
.m-btn { height: 36px; padding: 0 16px; border-radius: 10px; font-size: 14px; font-weight: 600; display: inline-flex; align-items: center; }
.m-btn.primary { background: var(--accent); color: #fff; }
.m-btn.ghost { background: var(--bg); color: var(--text); }

/* 分组列表 */
.m-group { margin: 0 0 20px; }
.m-group-title {
  padding: 0 20px 7px; font-size: 12px; font-weight: 600; letter-spacing: .06em;
  color: var(--text-muted); text-transform: uppercase;
}
.m-card { margin: 0 16px; background: var(--glass); border-radius: 14px; overflow: hidden; }
.m-row {
  display: flex; align-items: center; gap: 12px; min-height: 50px; padding: 9px 16px;
  position: relative; color: var(--text); text-decoration: none;
}
.m-row + .m-row::before {
  content: ""; position: absolute; left: 60px; right: 0; top: 0; height: .5px; background: var(--border);
}
.m-tile {
  flex: none; width: 32px; height: 32px; border-radius: 8px; background: var(--hover);
  display: flex; align-items: center; justify-content: center; color: var(--text-dim);
}
.m-tile svg { width: 18px; height: 18px; }
.m-tile.accent { background: rgba(88, 86, 214, .1); color: var(--accent); }
.m-tile.green { background: rgba(36, 138, 61, .1); color: #248a3d; }
.m-row-main { flex: 1; min-width: 0; }
.m-row-name { font-size: 15px; line-height: 1.3; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.m-row-meta { margin-top: 2px; font-size: 12px; color: var(--text-muted); }
.m-chev { flex: none; width: 16px; height: 16px; color: var(--text-muted); opacity: .6; }
.m-type { flex: none; font-size: 11px; padding: 2px 7px; border-radius: 6px; background: var(--hover); color: var(--text-dim); }

.m-home-empty { padding: 24px 16px; text-align: center; font-size: 13px; color: var(--text-muted); }
.m-login-hint { padding: 16px; text-align: center; font-size: 13px; }
.m-login-link { color: var(--accent); text-decoration: none; }
</style>
