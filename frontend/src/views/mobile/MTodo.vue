<script setup lang="ts">
// 移动端 Todo：概览卡 + 三态分段筛选 + 任务列表（轻编辑：勾选完成），
// 点击任务从底部弹出详情（状态三态切换 / 正文 / 计划 / 关联文件）。
// 四象限/甘特等复杂视图留在 PC。
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getTasks, getTaskDetail, updateTask, type Task } from '../../api/tasks'
import { currentUser } from '../../stores/auth'
import { showToast, errMsg } from '../../lib/common'
import { renderMarkdown } from '../../lib/markdownRenderer'
import ModalShell from '../../components/ui/ModalShell.vue'

const router = useRouter()
const tasks = ref<Task[]>([])
const loading = ref(true)
const loadError = ref('')
const selected = ref<Task | null>(null)
// 服务端权威版本号（乐观锁基准）：加载时从 getTasks 响应取，写入后更新
let lastRevision = 0

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const data: any = await getTasks()
    // 响应结构：orgs.{orgId}.{userId} = {revision, tasks}
    const orgKey = String(currentUser.value?.orgId)
    const userKey = String(currentUser.value?.userId)
    const u = data?.orgs?.[orgKey]?.[userKey]
    tasks.value = (u?.tasks || []) as Task[]
    lastRevision = Number(u?.revision) || 0
  } catch (e: any) {
    loadError.value = errMsg(e, '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)

// 概览计数 + 完成度
const counts = computed(() => {
  const c = { progress: 0, todo: 0, done: 0 }
  for (const t of tasks.value) {
    if (t.status === 'progress' || t.status === 'todo' || t.status === 'done') c[t.status]++
  }
  return c
})
const total = computed(() => tasks.value.length)
const donePct = computed(() => total.value ? Math.round((counts.value.done / total.value) * 100) : 0)
// 圆环 r=33，周长 2πr ≈ 207.3
const ringOffset = computed(() => (207.3 * (1 - donePct.value / 100)).toFixed(1))

// 分段筛选：进行中 / 待办 / 已完成
const filter = ref<'progress' | 'todo' | 'done'>('progress')
const segments = computed(() => [
  { key: 'progress' as const, label: '进行中', count: counts.value.progress },
  { key: 'todo' as const, label: '待办', count: counts.value.todo },
  { key: 'done' as const, label: '已完成', count: counts.value.done },
])
const visibleTasks = computed(() => tasks.value
  .filter(t => t.status === filter.value)
  .sort((a, b) => (a.due || '9999') < (b.due || '9999') ? -1 : 1))

const priorityLabel: Record<string, string> = { high: '高', medium: '中', low: '低' }
const priorityPill: Record<string, string> = { high: 'hot', medium: 'warm', low: '' }
const priorityBar: Record<string, string> = {
  high: 'linear-gradient(#a8774f, #8a6a74)',
  medium: 'linear-gradient(#5c7597, #4f7f78)',
  low: 'linear-gradient(#5a5f74, #2f3444)',
}

// 截止时间友好化：今天/明天/周X/日期
function dueLabel(t: Task): string {
  if (!t.due) return '未排期'
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const todayStr = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
  if (t.due === todayStr) return '今天' + (t.dueTime ? ' ' + t.dueTime : '')
  const d = new Date(t.due + 'T00:00:00')
  const diff = Math.round((d.getTime() - new Date(todayStr + 'T00:00:00').getTime()) / 86400000)
  if (diff === 1) return '明天'
  if (diff > 1 && diff < 7) return `周${'日一二三四五六'[d.getDay()]}`
  if (diff < 0) return `逾期 ${-diff} 天`
  return t.due.slice(5)
}

function initialOf(t: Task): string {
  return (t.assignee || currentUser.value?.userName || '?').charAt(0).toUpperCase()
}

// 轻编辑：状态切换（乐观锁 PATCH，失败回滚；409 冲突重拉后提示）
async function setStatus(t: Task, status: string) {
  if (t.status === status) return
  const prev = t.status
  t.status = status
  if (status === 'done') t.progress = 100
  try {
    const data: any = await updateTask({ ...t, status }, lastRevision)
    if (typeof data?.revision === 'number') lastRevision = data.revision
    showToast('已更新')
  } catch (e: any) {
    t.status = prev
    if (e?.code === 40901) {
      showToast('任务被其他设备修改，已刷新')
      load()
    } else {
      showToast('更新失败')
    }
  }
}

// 任务内容 markdown 渲染（共享渲染层；样式复用全局 ai-md 类，见 ai-chat.css）
function renderContent(text: string): string {
  return renderMarkdown(text)
}

function toggleDone(t: Task) {
  setStatus(t, t.status === 'done' ? 'todo' : 'done')
}

// 打开任务详情：列表已瘦身（无 content 全文），拉详情后再展示；
// 拉取失败降级用列表数据（正文区不显示，其余字段可看可改）
async function selectTask(t: Task) {
  try {
    const data = await getTaskDetail(t.id)
    selected.value = data?.task || t
  } catch {
    selected.value = t
  }
}

// 关联文件 → 移动端预览
function openFile(path: string) {
  selected.value = null
  router.push({ path: '/m/file', query: { path } })
}
</script>

<template>
<div class="m-page">
  <header class="m-page-header">
    <span class="m-page-title">待办任务</span>
    <button class="m-icon-btn" title="刷新" @click="load">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
    </button>
  </header>

  <div class="mt-body">
    <!-- 概览：完成度圆环 + 三状态计数 -->
    <div v-if="!loading && !loadError && tasks.length" class="mt-summary">
      <div class="mt-ring">
        <svg viewBox="0 0 82 82" width="82" height="82">
          <defs>
            <linearGradient id="mtRingGrad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#5c7597" />
              <stop offset="100%" stop-color="#4f7f78" />
            </linearGradient>
          </defs>
          <circle cx="41" cy="41" r="33" fill="none" stroke="rgba(22,25,34,.10)" stroke-width="8" />
          <circle
            cx="41" cy="41" r="33" fill="none" stroke="url(#mtRingGrad)" stroke-width="8"
            stroke-linecap="round" stroke-dasharray="207.3" :stroke-dashoffset="ringOffset"
          />
        </svg>
        <div class="mt-ring-num"><b>{{ donePct }}%</b><span>已完成</span></div>
      </div>
      <div class="mt-sum-meta">
        <div class="mt-sum-line"><i style="background:#a8774f"></i>进行中<b>{{ counts.progress }}</b></div>
        <div class="mt-sum-line"><i style="background:#8f93a8"></i>待办<b>{{ counts.todo }}</b></div>
        <div class="mt-sum-line"><i style="background:#4f7f78"></i>已完成<b>{{ counts.done }}</b></div>
      </div>
    </div>

    <div v-if="loading" class="m-page-empty">加载中…</div>
    <div v-else-if="loadError" class="m-page-empty is-error">{{ loadError }}</div>
    <div v-else-if="!tasks.length" class="m-page-empty">暂无任务，去 PC 端创建吧</div>

    <template v-else>
      <!-- 分段筛选 -->
      <div class="mt-seg">
        <button
          v-for="s in segments"
          :key="s.key"
          class="mt-seg-item"
          :class="{ on: filter === s.key }"
          @click="filter = s.key"
        >{{ s.label }} {{ s.count }}</button>
      </div>

      <!-- 任务列表 -->
      <div class="mt-list">
        <div v-if="!visibleTasks.length" class="m-page-empty">该状态下暂无任务</div>
        <div
          v-for="t in visibleTasks"
          :key="t.id"
          class="mt-task"
          :class="{ done: t.status === 'done' }"
          @click="selectTask(t)"
        >
          <button class="mt-check" :class="{ done: t.status === 'done' }" @click.stop="toggleDone(t)">
            <svg v-if="t.status === 'done'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6L9 17l-5-5"/></svg>
          </button>
          <span class="mt-bar" :style="{ background: priorityBar[t.priority] || priorityBar.medium }"></span>
          <div class="mt-main">
            <div class="mt-name">{{ t.title }}</div>
            <div class="mt-meta">
              <span class="mt-av">{{ initialOf(t) }}</span>
              <span>{{ dueLabel(t) }}</span>
              <span class="m-pill" :class="priorityPill[t.priority] || ''">{{ priorityLabel[t.priority] || t.priority }}</span>
              <span v-if="(t.files || []).length" class="mt-files">📎 {{ (t.files || []).length }}</span>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>

  <!-- 任务详情：移动端底部抽屉 -->
  <ModalShell v-if="selected" sheet @close="selected = null">
    <div class="mt-sheet">
      <div class="mt-sheet-handle"></div>
      <div class="mt-sheet-head">
        <div class="mt-sheet-title">{{ selected.title }}</div>
        <button class="m-icon-btn mt-sheet-close" title="关闭" @click="selected = null">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </button>
      </div>
      <div class="mt-sheet-body">
        <div class="mt-detail-status">
          <button
            v-for="s in ['todo', 'progress', 'done']"
            :key="s"
            class="mt-status-btn"
            :class="[s, { active: selected.status === s }]"
            @click="setStatus(selected, s)"
          >{{ s === 'todo' ? '待办' : s === 'progress' ? '进行中' : '已完成' }}</button>
        </div>
        <div v-if="selected.content" class="ai-md mt-detail-content" v-html="renderContent(selected.content)"></div>
        <div class="mt-detail-meta">
          <div class="mt-detail-row"><span>优先级</span><b>{{ priorityLabel[selected.priority] || selected.priority }}</b></div>
          <div class="mt-detail-row"><span>计划</span><b>{{ selected.scheduled || '—' }}</b></div>
          <div class="mt-detail-row"><span>截止</span><b>{{ selected.due || '—' }}</b></div>
        </div>
        <div v-if="(selected.files || []).length" class="mt-detail-files">
          <div class="mt-detail-files-title">关联文件</div>
          <span
            v-for="f in selected.files"
            :key="f"
            class="mt-file-chip"
            :title="f"
            @click="openFile(f)"
          >{{ f.split('/').pop() || f }}</span>
        </div>
      </div>
    </div>
  </ModalShell>
</div>
</template>
<style scoped>
.mt-body { flex: 1; min-height: 0; overflow-y: auto; padding: 4px 18px 20px; }

/* 概览卡：完成度圆环 + 三状态计数 */
.mt-summary {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 15px;
  margin-bottom: 12px;
  border-radius: 22px;
  background: var(--glass);
  border: 1px solid var(--border);
  box-shadow: 0 2px 10px rgba(22, 25, 34, .05);
}
.mt-ring { position: relative; width: 82px; height: 82px; flex-shrink: 0; }
.mt-ring svg { transform: rotate(-90deg); }
.mt-ring-num {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}
.mt-ring-num b { font-size: 19px; font-weight: 700; color: var(--text); }
.mt-ring-num span { font-size: 9px; color: var(--text-muted); }
.mt-sum-meta { flex: 1; display: flex; flex-direction: column; gap: 8px; }
.mt-sum-line {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11.5px;
  color: var(--text-dim);
}
.mt-sum-line i { width: 7px; height: 7px; border-radius: 50%; }
.mt-sum-line b { margin-left: auto; font-size: 12.5px; color: var(--text); font-weight: 600; }

/* 分段筛选 */
.mt-seg {
  display: flex;
  gap: 4px;
  padding: 4px;
  margin-bottom: 10px;
  border-radius: 14px;
  background: rgba(22, 25, 34, .04);
}
.mt-seg-item {
  flex: 1;
  padding: 7px 0;
  border: none;
  border-radius: 10px;
  background: none;
  color: var(--text-muted);
  font-size: 11px;
  cursor: pointer;
}
.mt-seg-item.on {
  color: var(--text);
  background: #ffffff;
  box-shadow: 0 1px 4px rgba(22, 25, 34, .14);
}

.mt-list { display: flex; flex-direction: column; gap: 8px; }
.mt-task {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  padding: 12px 14px;
  border: 1px solid rgba(22, 25, 34, .06);
  border-radius: 16px;
  background: var(--glass);
  cursor: pointer;
}
.mt-task:active { border-color: var(--accent); }

.mt-check {
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: 50%;
  border: 2px solid rgba(22, 25, 34, .20);
  background: none;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #fff;
  padding: 0;
}
.mt-check.done { background: var(--grad); border-color: transparent; }
.mt-check svg { width: 11px; height: 11px; }

.mt-bar { width: 3px; border-radius: 2px; align-self: stretch; flex-shrink: 0; }
.mt-main { flex: 1; min-width: 0; }
.mt-name {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text);
  line-height: 1.45;
  word-break: break-word;
}
.mt-task.done .mt-name { text-decoration: line-through; color: var(--text-muted); }
.mt-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  font-size: 10.5px;
  color: var(--text-muted);
}
.mt-av {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  font-size: 8px;
  font-weight: 700;
  color: #16181f;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(140deg, #dfe4ec, #b9c6c3);
  flex-shrink: 0;
}
.mt-files { margin-left: auto; }

/* 详情抽屉 */
.mt-sheet { display: flex; flex-direction: column; }
.mt-sheet-handle {
  width: 38px;
  height: 4px;
  border-radius: 2px;
  background: rgba(22, 25, 34, .18);
  margin: 10px auto 2px;
  flex-shrink: 0;
}
.mt-sheet-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px 16px 12px;
  border-bottom: 1px solid rgba(22, 25, 34, .06);
  flex-shrink: 0;
}
.mt-sheet-title {
  flex: 1;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.45;
  color: var(--text);
}
.mt-sheet-close { width: 30px; height: 30px; border-radius: 10px; }
.mt-sheet-body {
  padding: 14px 16px 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.mt-detail-status { display: flex; gap: 8px; }
.mt-status-btn {
  flex: 1;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--glass);
  color: var(--text-dim);
  font-size: 12px;
  padding: 8px 0;
  cursor: pointer;
}
.mt-status-btn.active.todo { border-color: rgba(22, 25, 34, .22); color: var(--text); background: rgba(22, 25, 34, .05); }
.mt-status-btn.active.progress { border-color: rgba(150, 124, 86, .45); color: #75603f; background: rgba(150, 124, 86, .10); }
.mt-status-btn.active.done { border-color: rgba(79, 127, 120, .45); color: #3f6b64; background: rgba(79, 127, 120, .10); }

.mt-detail-content {
  font-size: 12px;
  color: var(--text-dim);
  line-height: 1.75;
  word-break: break-word;
}
.mt-detail-meta {
  border: 1px solid rgba(22, 25, 34, .06);
  border-radius: 14px;
  padding: 2px 12px;
  background: var(--glass);
}
.mt-detail-row {
  display: flex;
  justify-content: space-between;
  padding: 7px 0;
  font-size: 12px;
  color: var(--text-muted);
  border-bottom: 1px solid rgba(22, 25, 34, .06);
}
.mt-detail-row:last-child { border-bottom: none; }
.mt-detail-row b { color: var(--text); font-weight: 500; }

.mt-detail-files-title { font-size: 10.5px; color: var(--text-muted); margin-bottom: 6px; }
.mt-file-chip {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 9px;
  border: 1px solid rgba(92, 117, 151, .30);
  border-radius: 11px;
  background: rgba(92, 117, 151, .09);
  color: #3f6486;
  font-size: 10.5px;
  margin: 0 6px 6px 0;
  cursor: pointer;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
