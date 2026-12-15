<script setup lang="ts">
// AI JOBS 侧栏（按新版原型紧凑设计）：
// 新建任务 → 任务/运行记录分段导航 → 侧栏筛选（与主区搜索联动）→ 紧凑任务列表（状态点/名称/公共标 + 频率与启停）
// → 底部启用进度条。列表页点任务为“预览选中”（联动主区与右栏），详情/运行页点任务跳转详情。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listAIJobs, type AIJob } from '../../api/aiJobs'
import { listPipelineRuns } from '../../api/pipelines'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'
import { aiJobsQuery, aiJobsPreviewId } from '../../composables/useAiJobsUi'

const route = useRoute()
const router = useRouter()

const jobs = ref<AIJob[]>([])
const loading = ref(false)
const runsCount = ref<number | null>(null)

// 侧栏标题（AI JOBS）由 layout 统一渲染，这里只注入任务总数徽标
const header = injectSidebarHeader()
watch(jobs, (v) => { if (header) header.badge = v.length ? String(v.length) : '' }, { immediate: true })
onUnmounted(() => { if (header) header.badge = '' })

const CRON_LABELS: Record<string, string> = {
  '0 18 * * *': '每天 18:00',
  '0 9 * * *': '每天 09:00',
  '0 9 * * 1': '每周一 09:00',
  '0 18 * * 5': '每周五 18:00',
  '0 * * * *': '每小时整点',
  '0 */2 * * *': '每 2 小时',
  '0 3 * * *': '每天 03:00',
  '0 0 * * *': '每天 00:00',
}
function freqText(expr: string): string {
  return CRON_LABELS[expr] || expr || '未设置触发'
}
function isErrStatus(s?: string): boolean {
  return s === 'failed' || !!s?.startsWith('error')
}

const isListMode = computed(() => route.path === '/jobs' && !route.query.id)
const isRunsMode = computed(() => route.path === '/runs' || route.path.startsWith('/runs/'))
const detailId = computed<number | 'new' | null>(() => {
  const q = route.query.id
  if (q === 'new') return 'new'
  const n = Number(q)
  return q && Number.isFinite(n) && n > 0 ? n : null
})
const activeJobId = computed<number | 'new' | null>(() => {
  if (isListMode.value) return aiJobsPreviewId.value
  if (isRunsMode.value) return null
  return detailId.value
})

const enabledCount = computed(() => jobs.value.filter(j => j.enabled).length)
const enabledPct = computed(() => jobs.value.length ? Math.round(enabledCount.value / jobs.value.length * 100) : 0)

const filteredJobs = computed(() => {
  const q = aiJobsQuery.value.trim().toLowerCase()
  if (!q) return jobs.value
  return jobs.value.filter(j =>
    j.name.toLowerCase().includes(q)
    || (j.prompt || '').toLowerCase().includes(q)
    || j.cronExpr.toLowerCase().includes(q)
  )
})

function open(id: number | 'new') {
  // 列表页：点侧栏任务 = 切换预览选中（不跳详情，与原型一致）
  if (isListMode.value && typeof id === 'number') {
    aiJobsPreviewId.value = id
    window.dispatchEvent(new CustomEvent('aijobs:select', { detail: { id } }))
    return
  }
  const query = { id: id === 'new' ? 'new' : String(id) }
  if (isRunsMode.value) router.push({ path: '/jobs', query })
  else router.push({ query })
}
function goTasks() {
  if (route.path !== '/jobs') router.push('/jobs')
}
function goRuns() {
  if (!isRunsMode.value) router.push('/runs')
}

async function load() {
  loading.value = true
  try {
    const data = await listAIJobs()
    jobs.value = data?.jobs || []
    if (isListMode.value && aiJobsPreviewId.value == null && jobs.value.length) {
      aiJobsPreviewId.value = jobs.value[0].id
    }
  } catch { /* 静默 */ } finally {
    loading.value = false
  }
}
async function loadRunsCount() {
  try {
    const list = await listPipelineRuns(50)
    runsCount.value = Array.isArray(list) ? list.length : null
  } catch { runsCount.value = null }
}

// 主区域增删改后刷新列表
function onChanged() { load() }

onMounted(() => {
  window.addEventListener('aijobs:changed', onChanged)
  load()
  loadRunsCount()
})
onUnmounted(() => {
  window.removeEventListener('aijobs:changed', onChanged)
})
</script>

<template>
  <div class="aijobs-sidebar ajs-side">
    <div class="ajs-top">
      <button type="button" class="ajs-new" @click="open('new')">
        <svg class="ajs-ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>新建任务
      </button>
      <div class="ajs-nav" role="tablist" aria-label="侧栏导航">
        <button type="button" role="tab" :class="{ on: !isRunsMode }" :aria-selected="!isRunsMode" @click="goTasks">
          任务 <span class="cnt">{{ jobs.length }}</span>
        </button>
        <button type="button" role="tab" :class="{ on: isRunsMode }" :aria-selected="isRunsMode" @click="goRuns">
          运行 <span v-if="runsCount !== null" class="cnt">{{ runsCount }}</span>
        </button>
      </div>
      <label class="ajs-search">
        <svg class="ajs-ic" viewBox="0 0 16 16" aria-hidden="true"><circle cx="7" cy="7" r="4.5" /><path d="M10.5 10.5L14 14" /></svg>
        <input v-model="aiJobsQuery" type="search" placeholder="筛选任务…" aria-label="筛选任务">
      </label>
      <div class="ajs-sec"><span>任务列表</span><span>{{ filteredJobs.length }} / {{ jobs.length }}</span></div>
    </div>

    <div class="ajs-list">
      <div v-if="loading && !jobs.length" class="ajs-empty">加载中…</div>
      <div v-else-if="!jobs.length" class="ajs-empty">暂无任务</div>
      <div v-else-if="!filteredJobs.length" class="ajs-empty">没有匹配的任务</div>
      <button
        v-for="j in filteredJobs"
        :key="j.id"
        type="button"
        class="ajs-item"
        :class="{ on: activeJobId === j.id, dim: !j.enabled }"
        :title="`${j.name} · ${j.cronExpr}`"
        @click="open(j.id)"
      >
        <span class="ajs-l1">
          <i class="ajs-dot" :class="{ off: !j.enabled, err: isErrStatus(j.lastStatus) }" />
          <span class="ajs-name">{{ j.name }}</span>
          <span v-if="j.isGlobal" class="ajs-pub">公共</span>
          <span v-if="j.lastStatus === 'running'" class="ajs-live">运行中</span>
        </span>
        <span class="ajs-sub">{{ freqText(j.cronExpr) }} · {{ j.enabled ? '启用' : '停用' }}</span>
      </button>
    </div>

    <div class="ajs-foot">
      <div class="ajs-prog-top"><span>启用进度</span><b>{{ enabledCount }} / {{ jobs.length }} 启用</b></div>
      <div class="ajs-prog"><i :style="{ width: enabledPct + '%' }" /></div>
    </div>
  </div>
</template>

<style scoped>
.aijobs-sidebar.ajs-side {
  padding: 0; height: 100%; display: flex; flex-direction: column; min-height: 0; overflow: hidden; gap: 0;
}
.ajs-ic { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; flex: none; }
.ajs-top { flex: none; display: flex; flex-direction: column; min-width: 0; }
.ajs-new {
  margin: var(--sp-2) var(--sp-2) var(--sp-2); height: 28px; border: 1px solid var(--c-accent); border-radius: var(--r-md);
  background: var(--c-accent); color: var(--c-text-on-accent); font-size: var(--fs-1); font-weight: var(--fw-semibold);
  display: flex; align-items: center; justify-content: center; gap: var(--sp-1); cursor: pointer;
}
.ajs-new:hover { filter: brightness(.94); }
.ajs-nav {
  display: grid; grid-template-columns: 1fr 1fr; gap: var(--sp-1); margin: 0 var(--sp-2) var(--sp-2); padding: var(--sp-1);
  background: var(--skin-code-bg); border: 1px solid var(--c-border); border-radius: var(--r-md);
}
.ajs-nav button {
  border: 0; background: transparent; border-radius: var(--r-sm); height: 24px; font-size: var(--fs-code);
  color: var(--c-text-dim); font-weight: var(--fw-semibold); display: inline-flex; align-items: center; justify-content: center; gap: var(--sp-1); padding: 0 var(--sp-1); cursor: pointer; min-width: 0;
}
.ajs-nav button:hover { color: var(--c-text); }
.ajs-nav button.on {
  background: var(--c-bg-screen); color: var(--c-accent);
  box-shadow: 0 1px 2px color-mix(in srgb, var(--c-text) 10%, transparent);
}
.ajs-nav .cnt { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); background: var(--c-border); border-radius: var(--r-sm); padding: 0 var(--sp-1); }
.ajs-nav button.on .cnt { background: var(--c-bg-active); color: var(--c-accent); }
.ajs-search { position: relative; display: flex; align-items: center; margin: 0 var(--sp-2) var(--sp-2); }
.ajs-search .ajs-ic { position: absolute; left: 7px; width: 12px; height: 12px; color: var(--c-text-mute); pointer-events: none; }
.ajs-search input {
  width: 100%; height: 26px; border: 1px solid var(--c-border); border-radius: var(--r-md); background: var(--c-bg-screen);
  padding: var(--sp-1) var(--sp-2) var(--sp-1) var(--sp-6); font-size: var(--fs-code); color: var(--c-text); outline: none;
}
.ajs-search input:focus { border-color: var(--c-accent); }
.ajs-sec {
  display: flex; align-items: center; justify-content: space-between; padding: var(--sp-1) var(--sp-3) var(--sp-1);
  font: var(--fw-bold) var(--fs-code) var(--font-mono); letter-spacing: .1em; color: var(--c-text-mute); text-transform: uppercase;
}
.ajs-list { flex: 1; min-height: 0; overflow-y: auto; padding: 0 var(--sp-2) var(--sp-2); display: flex; flex-direction: column; gap: var(--sp-1); }
.ajs-list::-webkit-scrollbar { width: 7px; }
.ajs-list::-webkit-scrollbar-thumb { background: var(--c-border); border-radius: var(--r-sm); }
.ajs-empty { font-size: var(--fs-1); color: var(--c-text-mute); text-align: center; padding: var(--sp-5) var(--sp-2); }
.ajs-item {
  display: flex; flex-direction: column; gap: var(--sp-1); width: 100%; border: 0; background: transparent;
  text-align: left; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2) var(--sp-1) var(--sp-2); color: var(--c-text); min-width: 0; position: relative; cursor: pointer;
}
.ajs-item:hover { background: var(--skin-code-bg); }
.ajs-item.on { background: var(--c-bg-active); }
.ajs-item.on::before { content: ""; position: absolute; left: 0; top: 6px; bottom: 6px; width: 2px; border-radius: var(--r-sm); background: var(--c-accent); }
.ajs-item.dim { opacity: .72; }
.ajs-item.dim .ajs-name { color: var(--c-text-dim); font-weight: var(--fw-semibold); }
.ajs-l1 { display: flex; align-items: center; gap: var(--sp-1); min-width: 0; }
.ajs-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--c-ok); flex: none; }
.ajs-dot.off { background: var(--c-border); }
.ajs-dot.err { background: var(--c-err); }
.ajs-name { font-size: var(--fs-1); font-weight: var(--fw-semibold); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; flex: 1; }
.ajs-pub { font: var(--fw-semibold) var(--fs-code) var(--font-mono); color: var(--c-accent); border: 1px solid var(--c-accent); border-radius: var(--r-sm); padding: 0 var(--sp-1); flex: none; opacity: .8; }
.ajs-live { font-size: var(--fs-code); color: var(--c-accent); border: 1px solid var(--c-accent); border-radius: var(--r-sm); padding: 0 var(--sp-1); flex: none; }
.ajs-sub { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; padding-left: var(--sp-3); }
.ajs-foot { flex: none; border-top: 1px solid var(--c-border); padding: var(--sp-2) var(--sp-3) var(--sp-3); display: flex; flex-direction: column; gap: var(--sp-2); }
.ajs-prog-top { display: flex; align-items: baseline; justify-content: space-between; font-size: var(--fs-code); color: var(--c-text-mute); }
.ajs-prog-top b { color: var(--c-text); font-weight: var(--fw-semibold); font-size: var(--fs-code); }
.ajs-prog { height: 4px; border-radius: var(--r-sm); background: var(--c-border); overflow: hidden; }
.ajs-prog i { display: block; height: 100%; border-radius: var(--r-sm); background: var(--c-accent); transition: width .2s; }
</style>
