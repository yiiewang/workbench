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
import IconButton from '../../components/ui/IconButton.vue'
import Segmented from '../../components/ui/Segmented.vue'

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
// 分段筛选：进行中 / 待办 / 已完成
const filter = ref<'progress' | 'todo' | 'done'>('progress')
const segments = computed(() => [
  { key: 'progress' as const, label: '进行中', count: counts.value.progress },
  { key: 'todo' as const, label: '待办', count: counts.value.todo },
  { key: 'done' as const, label: '已完成', count: counts.value.done },
])
const segOptions = computed(() => segments.value.map(s => ({ label: `${s.label} ${s.count}`, value: s.key })))
function onSegFilter(v: string | number) {
  filter.value = String(v) as 'progress' | 'todo' | 'done'
}
const visibleTasks = computed(() => tasks.value
  .filter(t => t.status === filter.value)
  .sort((a, b) => (a.due || '9999') < (b.due || '9999') ? -1 : 1))

const priorityLabel: Record<string, string> = { high: '高', medium: '中', low: '低' }
const priorityPill: Record<string, string> = { high: 'hot', medium: 'warm', low: '' }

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
    <span class="m-page-title">待办</span>
    <IconButton plain label="刷新" class="m-header-refresh" @click="load">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
    </IconButton>
  </header>

  <div class="mt-body">
    <div v-if="loading" class="m-page-empty">加载中…</div>
    <div v-else-if="loadError" class="m-page-empty is-error">{{ loadError }}</div>
    <div v-else-if="!tasks.length" class="m-page-empty">暂无任务，去 PC 端创建吧</div>

    <template v-else>
      <!-- 分段筛选 -->
      <div class="mt-seg-wrap">
        <Segmented block :model-value="filter" :options="segOptions" @update:model-value="onSegFilter" />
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
          <div class="mt-main">
            <div class="mt-name">{{ t.title }}</div>
            <div class="mt-meta">
              <span>{{ dueLabel(t) }}</span>
              <span class="mt-pill" :class="priorityPill[t.priority] || ''">{{ priorityLabel[t.priority] || t.priority }}</span>
              <span v-if="(t.files || []).length" class="mt-files">{{ (t.files || []).length }} 个文件</span>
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
        <IconButton label="关闭" @click="selected = null">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </IconButton>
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
.m-page-header { position: relative; display: flex; align-items: center; justify-content: center; padding: var(--sp-1) var(--sp-3) var(--sp-2); }
/* 标题绝对居中：右侧只有一个刷新按钮时，flex 居中会整体左偏 */
.m-page-title { flex: none; font-size: var(--fs-5); font-weight: var(--fw-semibold); letter-spacing: 0; }
.m-header-refresh { position: absolute; right: 12px; top: 50%; transform: translateY(-50%); }
.m-page-header :deep(.ui-icon-btn) { color: var(--c-accent); }
.m-page-header :deep(.ui-icon-btn svg) { width: 22px; height: 22px; }

.mt-body { flex: 1; min-height: 0; overflow-y: auto; padding: 0 0 var(--sp-5); }

/* 分段筛选（复用 Segmented） */
.mt-seg-wrap { margin: var(--sp-1) var(--sp-4) var(--sp-4); }

/* 任务列表：整块白卡 + 发丝线 */
.mt-list { margin: 0 var(--sp-4); background: var(--skin-glass); border-radius: var(--r-xl); overflow: hidden; }
.mt-task {
  display: flex; align-items: flex-start; gap: var(--sp-3); padding: var(--sp-3) var(--sp-4);
  position: relative; cursor: pointer;
}
.mt-task + .mt-task::before {
  content: ""; position: absolute; left: 48px; right: 0; top: 0; height: .5px; background: var(--c-border);
}
.mt-task:active { background: var(--c-bg-hover); }

.mt-check {
  width: 20px; height: 20px; margin-top: var(--sp-1); padding: 0; flex-shrink: 0;
  border-radius: 50%; border: 1.5px solid var(--c-border); background: none;
  display: flex; align-items: center; justify-content: center; color: var(--c-text-on-accent); cursor: pointer;
}
.mt-check.done { background: var(--c-ok); border-color: var(--c-ok); }
.mt-check svg { width: 11px; height: 11px; }

.mt-main { flex: 1; min-width: 0; }
.mt-name { font-size: var(--fs-4); line-height: 1.35; color: var(--c-text); word-break: break-word; }
.mt-task.done .mt-name { text-decoration: line-through; color: var(--c-text-mute); }
.mt-meta {
  display: flex; align-items: center; gap: var(--sp-2); margin-top: var(--sp-1);
  font-size: var(--fs-2); color: var(--c-text-mute);
}
.mt-pill {
  font-size: var(--fs-1); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm);
  background: var(--c-bg-hover); color: var(--c-text-dim);
}
.mt-pill.hot { background: color-mix(in srgb, var(--c-warn) 10%, transparent); color: var(--c-warn); }
.mt-pill.warm { background: color-mix(in srgb, var(--c-warn) 8%, transparent); color: var(--c-warn); }
.mt-files { margin-left: auto; }

@media (prefers-color-scheme: dark) {
  .mt-check.done { background: var(--c-ok); border-color: var(--c-ok); }
  .mt-pill.hot { background: color-mix(in srgb, var(--c-warn) 16%, transparent); color: var(--c-warn); }
  .mt-pill.warm { background: color-mix(in srgb, var(--c-warn) 12%, transparent); color: var(--c-warn); }
}

/* 详情抽屉 */
.mt-sheet { display: flex; flex-direction: column; }
.mt-sheet-handle {
  width: 38px;
  height: 4px;
  border-radius: var(--r-sm);
  background: var(--c-bg-hover);
  margin: var(--sp-2) auto var(--sp-1);
  flex-shrink: 0;
}
.mt-sheet-head {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-4) var(--sp-3);
  border-bottom: 1px solid var(--c-border);
  flex-shrink: 0;
}
.mt-sheet-title {
  flex: 1;
  font-size: var(--fs-4);
  font-weight: var(--fw-bold);
  line-height: 1.45;
  color: var(--c-text);
}
.mt-sheet-body {
  padding: var(--sp-3) var(--sp-4) var(--sp-6);
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}

.mt-detail-status { display: flex; gap: var(--sp-2); }
.mt-status-btn {
  flex: 1;
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--skin-glass);
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  padding: var(--sp-2) 0;
  cursor: pointer;
}
.mt-status-btn.active.todo { border-color: var(--c-border); color: var(--c-text); background: var(--c-bg-hover); }
.mt-status-btn.active.progress { border-color: color-mix(in srgb, var(--c-warn) 45%, transparent); color: var(--c-warn); background: var(--c-warn-bg); }
.mt-status-btn.active.done { border-color: color-mix(in srgb, var(--c-ok) 45%, transparent); color: var(--c-ok); background: var(--c-ok-bg); }

.mt-detail-content {
  font-size: var(--fs-2);
  color: var(--c-text-dim);
  line-height: 1.75;
  word-break: break-word;
}
.mt-detail-meta {
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  padding: var(--sp-1) var(--sp-3);
  background: var(--skin-glass);
}
.mt-detail-row {
  display: flex;
  justify-content: space-between;
  padding: var(--sp-2) 0;
  font-size: var(--fs-2);
  color: var(--c-text-mute);
  border-bottom: 1px solid var(--c-border);
}
.mt-detail-row:last-child { border-bottom: none; }
.mt-detail-row b { color: var(--c-text); font-weight: var(--fw-medium); }

.mt-detail-files-title { font-size: var(--fs-code); color: var(--c-text-mute); margin-bottom: var(--sp-2); }
.mt-file-chip {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 var(--sp-2);
  border: 1px solid color-mix(in srgb, var(--c-accent) 30%, transparent);
  border-radius: var(--r-lg);
  background: color-mix(in srgb, var(--c-accent) 9%, transparent);
  color: var(--c-accent-text);
  font-size: var(--fs-code);
  margin: 0 var(--sp-2) var(--sp-2) 0;
  cursor: pointer;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
