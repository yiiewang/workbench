<script setup lang="ts">
import IconButton from '../../components/ui/IconButton.vue'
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
    <IconButton plain label="通知" @click="onBell">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/></svg>
    </IconButton>
  </header>

  <RouterLink to="/m/ai" class="m-ai-card">
    <span class="m-ai-tag"><i :class="{ off: !aiEnabled }"></i>{{ heroTag }}</span>
    <h2>让 AI 读你的代码</h2>
    <p>引用文件提问，或让它到点自动执行。</p>
    <div class="m-ai-actions">
      <span class="m-cta m-cta--primary">开始对话</span>
      <span class="m-cta m-cta--ghost">历史会话</span>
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
.m-home { padding: var(--sp-1) 0 var(--sp-6); }

/* 标题区 */
.m-home-head { display: flex; align-items: flex-start; gap: var(--sp-2); padding: var(--sp-1) var(--sp-5) var(--sp-3); }
.m-head-grow { flex: 1; min-width: 0; }
.m-home-head h1 { margin: 0; font-size: var(--fs-display-sm); font-weight: var(--fw-bold); letter-spacing: -.02em; color: var(--c-text); }
.m-home-head p { margin: var(--sp-1) 0 0; font-size: var(--fs-3); color: var(--c-text-mute); }
.m-home-head :deep(.ui-icon-btn) { color: var(--c-accent); }
.m-home-head :deep(.ui-icon-btn svg) { width: 22px; height: 22px; }

/* AI 卡 */
.m-ai-card {
  display: block; margin: 0 var(--sp-4) var(--sp-5); padding: var(--sp-4); border-radius: var(--r-xl);
  background: var(--skin-glass); border: 1px solid var(--c-border);
  color: var(--c-text); text-decoration: none;
}
.m-ai-tag { display: inline-flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-2); color: var(--c-text-dim); }
.m-ai-tag i { width: 6px; height: 6px; border-radius: 50%; background: var(--c-ok); }
.m-ai-tag i.off { background: var(--c-text-mute); }
.m-ai-card h2 { margin: var(--sp-2) 0 var(--sp-1); font-size: var(--fs-7); font-weight: var(--fw-bold); letter-spacing: -.01em; }
.m-ai-card p { margin: 0; font-size: var(--fs-3); line-height: 1.5; color: var(--c-text-dim); }
.m-ai-actions { display: flex; gap: var(--sp-2); margin-top: var(--sp-3); }
.m-cta { height: 36px; padding: 0 var(--sp-4); border-radius: var(--r-lg); font-size: var(--fs-4); font-weight: var(--fw-semibold); display: inline-flex; align-items: center; }
.m-cta--primary { background: var(--c-accent); color: var(--c-text-on-accent); }
.m-cta--ghost { background: var(--c-bg-screen); color: var(--c-text); }

/* 分组列表 */
.m-group { margin: 0 0 var(--sp-5); }
.m-group-title {
  padding: 0 var(--sp-5) var(--sp-2); font-size: var(--fs-2); font-weight: var(--fw-semibold); letter-spacing: .06em;
  color: var(--c-text-mute); text-transform: uppercase;
}
.m-card { margin: 0 var(--sp-4); background: var(--skin-glass); border-radius: var(--r-xl); overflow: hidden; }
.m-row {
  display: flex; align-items: center; gap: var(--sp-3); min-height: 50px; padding: var(--sp-2) var(--sp-4);
  position: relative; color: var(--c-text); text-decoration: none;
}
.m-row + .m-row::before {
  content: ""; position: absolute; left: 60px; right: 0; top: 0; height: .5px; background: var(--c-border);
}
.m-tile {
  flex: none; width: 32px; height: 32px; border-radius: var(--r-md); background: var(--c-bg-hover);
  display: flex; align-items: center; justify-content: center; color: var(--c-text-dim);
}
.m-tile svg { width: 18px; height: 18px; }
.m-tile.accent { background: color-mix(in srgb, var(--c-accent) 10%, transparent); color: var(--c-accent); }
.m-tile.green { background: color-mix(in srgb, var(--c-ok) 10%, transparent); color: var(--c-ok); }
.m-row-main { flex: 1; min-width: 0; }
.m-row-name { font-size: var(--fs-4); line-height: 1.3; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.m-row-meta { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-mute); }
.m-chev { flex: none; width: 16px; height: 16px; color: var(--c-text-mute); opacity: .6; }
.m-type { flex: none; font-size: var(--fs-1); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm); background: var(--c-bg-hover); color: var(--c-text-dim); }

.m-home-empty { padding: var(--sp-6) var(--sp-4); text-align: center; font-size: var(--fs-3); color: var(--c-text-mute); }
.m-login-hint { padding: var(--sp-4); text-align: center; font-size: var(--fs-3); }
.m-login-link { color: var(--c-accent); text-decoration: none; }
</style>
