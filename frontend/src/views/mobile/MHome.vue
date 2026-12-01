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

const initial = computed(() => (currentUser.value?.userName || '?').charAt(0).toUpperCase())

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
    tone: 'c',
    icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
    wide: false,
  },
  {
    to: '/m/todo',
    title: '待办',
    desc: `${openTodoCount.value} 项进行中`,
    tone: 'v',
    icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
    wide: false,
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
  <!-- 问候 -->
  <div class="m-greet">
    <div class="m-avatar">{{ initial }}</div>
    <div class="m-greet-meta">
      <div class="m-hi">{{ loggedIn ? greeting + '，' + (currentUser?.userName || '') : '未登录' }}</div>
      <div class="m-org">{{ currentUser?.orgName || '登录后查看组织信息' }}</div>
    </div>
    <button class="m-bell" title="通知" @click="onBell">
      <i></i>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/></svg>
    </button>
  </div>

  <!-- AI Hero -->
  <RouterLink to="/m/ai" class="m-hero">
    <span class="m-hero-tag"><i class="m-dot" :class="{ off: !aiEnabled }"></i>{{ heroTag }}</span>
    <div class="m-hero-title">让 AI 读你的代码</div>
    <div class="m-hero-desc">对话、@ 引用文件、历史会话</div>
    <span class="m-hero-cta">开始对话
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
    </span>
    <span class="m-hero-orb"></span>
  </RouterLink>

  <!-- 快捷入口 -->
  <div class="m-sec"><span class="m-sec-t">快捷入口</span><span class="m-sec-n">{{ entries.length }}</span></div>
  <div class="m-grid">
    <RouterLink v-for="e in entries" :key="e.to" :to="e.to" class="m-entry" :class="{ wide: e.wide }">
      <span class="m-entry-icon" :class="e.tone">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="e.icon"></svg>
      </span>
      <div class="m-entry-main">
        <div class="m-entry-title">{{ e.title }}</div>
        <div class="m-entry-desc">{{ e.desc }}</div>
      </div>
      <svg v-if="e.wide" class="m-entry-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
    </RouterLink>
  </div>

  <!-- 最近文件 -->
  <div class="m-sec">
    <span class="m-sec-t">最近文件</span>
    <RouterLink to="/m/files" class="m-sec-more">全部 {{ rootCount }} →</RouterLink>
  </div>
  <div class="m-card-list">
    <div v-for="f in recentFiles" :key="f.name" class="m-row" @click="openFile(f.name)">
      <span class="m-tile" :class="fileTile(f.name).tone">{{ fileTile(f.name).text }}</span>
      <div class="m-row-meta">
        <div class="m-row-nm">{{ f.name }}</div>
        <div class="m-row-sub">根目录 · {{ formatSize(f.size) }}</div>
      </div>
      <svg class="m-row-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
    </div>
    <div v-if="!recentFiles.length" class="m-home-empty">根目录暂无文件</div>
  </div>

  <div v-if="!loggedIn" class="m-login-hint">
    <RouterLink to="/login" class="m-login-link">登录后使用完整功能</RouterLink>
  </div>
</div>
</template>

<style scoped>
.m-home {
  padding: 4px 18px 20px;
  max-width: 640px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

/* 问候 */
.m-greet { display: flex; align-items: center; gap: 12px; padding: 2px 2px 2px; }
.m-avatar {
  width: 46px;
  height: 46px;
  border-radius: 16px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(150deg, #5d6a80, #39424f);
  box-shadow: 0 6px 16px rgba(22, 25, 34, .22);
}
.m-greet-meta { min-width: 0; }
.m-hi { font-size: 17px; font-weight: 600; color: var(--text); }
.m-org { font-size: 11.5px; color: var(--text-dim); margin-top: 3px; }
.m-bell {
  position: relative;
  margin-left: auto;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  padding: 0;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--glass);
  border: 1px solid rgba(22, 25, 34, .06);
  color: var(--text-dim);
  cursor: pointer;
}
.m-bell i {
  position: absolute;
  top: 8px;
  right: 9px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #ad6579;
}
.m-bell svg { width: 17px; height: 17px; }

/* AI Hero 卡 */
.m-hero {
  position: relative;
  display: block;
  overflow: hidden;
  padding: 17px 18px 16px;
  border-radius: 24px;
  text-decoration: none;
  background: linear-gradient(160deg, rgba(120, 140, 175, .20), #ffffff 64%);
  border: 1px solid rgba(22, 25, 34, .07);
  box-shadow: 0 18px 40px rgba(22, 25, 34, .08);
}
.m-hero-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 10.5px;
  color: var(--text-dim);
}
.m-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #4f7f78;
}
.m-dot.off { background: var(--text-muted); }
.m-hero-title {
  font-size: 21px;
  font-weight: 700;
  color: var(--text);
  margin: 11px 0 6px;
  letter-spacing: .2px;
}
.m-hero-desc {
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--text-dim);
  max-width: 240px;
}
.m-hero-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 14px;
  height: 34px;
  padding: 0 15px;
  border-radius: 17px;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  background: #1b1f28;
  box-shadow: 0 8px 20px rgba(22, 25, 34, .18);
}
.m-hero-cta svg { width: 12px; height: 12px; }
.m-hero-orb {
  position: absolute;
  right: 16px;
  bottom: 14px;
  width: 62px;
  height: 62px;
  border-radius: 50%;
  background: radial-gradient(circle at 34% 30%, #ffffff, #d3dae5 52%, #93a1b6);
  box-shadow: 0 10px 26px rgba(22, 25, 34, .18);
}

/* 快捷入口 */
.m-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.m-entry {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 13px;
  border-radius: 18px;
  text-decoration: none;
  background: var(--glass);
  border: 1px solid rgba(22, 25, 34, .06);
}
.m-entry.wide { grid-column: span 2; flex-direction: row; align-items: center; gap: 12px; }
.m-entry:active { border-color: var(--accent); }
.m-entry-icon {
  width: 32px;
  height: 32px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #3f6b64;
  background: rgba(79, 127, 120, .12);
}
.m-entry-icon.v { color: #4f6785; background: rgba(92, 117, 151, .12); }
.m-entry-icon.y { color: #5d6473; background: rgba(22, 25, 34, .05); }
.m-entry-icon svg { width: 17px; height: 17px; }
.m-entry-main { min-width: 0; }
.m-entry-title { font-size: 13px; font-weight: 600; color: var(--text); }
.m-entry-desc {
  font-size: 10.5px;
  color: var(--text-muted);
  margin-top: 3px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.m-entry-arrow { width: 14px; height: 14px; color: var(--text-muted); flex-shrink: 0; margin-left: auto; }

.m-home-empty { padding: 26px 14px; text-align: center; font-size: 12px; color: var(--text-muted); }
.m-login-hint { text-align: center; font-size: 13px; }
.m-login-link { color: var(--accent); text-decoration: none; }
</style>
