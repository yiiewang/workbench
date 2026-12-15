<script setup lang="ts">
// 运行记录页（按最新原型：画布 + 右栏分组 Tab）：
//   左主区 = 只读回放画布（PipelineBoard readonly，自动适应、状态徽标）；
//   右侧 338px = 分组 Tab「运行记录 / 回放详情」（带数量角标）；
//   回放详情复用 PipelineReplayInspector（状态 / 原因 / 输入 / 输出 / 日志，未选中为本次运行概览）。
// 回放只读历史归档快照，不重跑流程；正在运行的记录每 1.8s 轮询刷新到终态。
// 任务详情里的「模拟运行 → 在回放中查看」会把本地模拟运行写进 localSimRuns，也出现在这里。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PipelineBoard from '../components/pipeline/PipelineBoard.vue'
import Button from '../components/ui/Button.vue'
import Tag from '../components/ui/Tag.vue'
import PipelineReplayInspector from '../components/pipeline/PipelineReplayInspector.vue'
import { getPipelineRun, listPipelineRuns, type PipelineRun } from '../api/pipelines'
import { formatDuration } from '../lib/common'
import { getLocalSimRun, isSimulatedRun, localSimRuns, weekdayOf } from '../lib/pipelineSimulator'

const route = useRoute()
const router = useRouter()

const runs = ref<PipelineRun[]>([])
const runsLoading = ref(false)
const runsError = ref('')
const currentId = ref('')
const detail = ref<PipelineRun | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const stepId = ref('')
const tab = ref<'list' | 'detail'>('list')
const panelBody = ref<HTMLElement | null>(null)

let pollTimer: number | undefined
let pickedFor = ''
let disposed = false

const allRuns = computed<PipelineRun[]>(() => {
  const sim = localSimRuns.value.filter(s => !runs.value.some(r => r.id === s.id))
  return [...sim, ...runs.value]
})

function statusWord(s?: string): string {
  return s === 'done' ? '成功' : s === 'failed' ? '失败' : s === 'running' ? '运行中' : (s || '—')
}
function statusCls(s?: string): string {
  return s === 'done' ? 'ok' : s === 'failed' ? 'bad' : s === 'running' ? 'accent' : 'muted'
}
function runDate(run: PipelineRun): string {
  const simDate = (run as any).simDate as string | undefined
  if (simDate) return simDate
  const raw = run.startedAt || ''
  const m = /^(\d{4}-\d{2}-\d{2})/.exec(raw)
  if (m) return m[1]
  const d = new Date(raw)
  if (!Number.isNaN(d.getTime())) {
    const p = (n: number) => String(n).padStart(2, '0')
    return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
  }
  return '—'
}
function runWeekday(run: PipelineRun): string {
  const simW = (run as any).simWeekday as string | undefined
  if (simW) return simW
  const date = runDate(run)
  if (/^\d{4}-\d{2}-\d{2}$/.test(date)) return weekdayOf(date)
  return ''
}
function runDateLabel(run: PipelineRun | null): string {
  if (!run) return ''
  return `${runDate(run)} ${runWeekday(run)}`.trim()
}
function runCounts(run: PipelineRun | null) {
  const c = { ok: 0, skipped: 0, failed: 0 }
  for (const s of run?.steps || []) {
    if (s.status === 'ok') c.ok++
    else if (s.status === 'skipped') c.skipped++
    else if (s.status === 'failed') c.failed++
  }
  return c
}
function runTotalMs(run: PipelineRun | null): number {
  const simMs = (run as any)?.simTotalMs as number | undefined
  if (typeof simMs === 'number') return simMs
  return (run?.steps || []).reduce((sum, s) => sum + (s.durationMs || 0), 0)
}
function fmtDateTime(s?: string): string {
  if (!s) return '—'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}
function runStartText(run: PipelineRun | null): string {
  if (!run) return '—'
  if (isSimulatedRun(run)) return '（本地模拟 · 未真实执行）'
  return fmtDateTime(run.startedAt)
}

const defText = computed(() => {
  const d = detail.value?.definition
  if (!d) return ''
  return typeof d === 'string' ? d : JSON.stringify(d, null, 2)
})
const counts = computed(() => runCounts(detail.value))
const totalMs = computed(() => runTotalMs(detail.value))
const isSimDetail = computed(() => isSimulatedRun(detail.value))

function stopPoll() {
  if (pollTimer !== undefined) {
    window.clearTimeout(pollTimer)
    pollTimer = undefined
  }
}

function syncQuery() {
  const query: Record<string, string> = {}
  if (currentId.value) query.run = currentId.value
  if (stepId.value) query.node = stepId.value
  router.replace({ query }).catch(() => { /* 同值导航忽略 */ })
}

function pickDefaultStep(run: PipelineRun | null): string {
  const steps = run?.steps || []
  const target = steps.find(s => s.status === 'failed')
    || steps.find(s => s.status === 'skipped')
    || steps[0]
  return target ? target.id : ''
}

function stepIdsOf(run: PipelineRun): Set<string> {
  const out = new Set<string>()
  for (const s of run.steps || []) out.add(s.id)
  let obj: any = run.definition
  if (typeof obj === 'string') {
    try { obj = JSON.parse(obj) } catch { obj = null }
  }
  if (obj && Array.isArray(obj.steps)) for (const s of obj.steps) if (s?.id) out.add(String(s.id))
  return out
}

async function loadRuns() {
  runsLoading.value = true
  runsError.value = ''
  try {
    runs.value = await listPipelineRuns(50)
  } catch (e: any) {
    runsError.value = e?.message || '加载运行记录失败'
  } finally {
    runsLoading.value = false
  }
}

async function loadDetail(id: string, keepStep = false, silent = false) {
  if (!id) return
  stopPoll()
  if (!silent) {
    detailLoading.value = true
    detailError.value = ''
  }
  try {
    // 本地模拟运行：直接从内存取（不请求后端）
    const local = getLocalSimRun(id)
    if (local) {
      if (disposed || id !== currentId.value) return
      detail.value = local
      detailError.value = ''
      if (!keepStep) stepId.value = pickDefaultStep(local)
      else if (stepId.value && !stepIdsOf(local).has(stepId.value)) stepId.value = ''
      pickedFor = id
      syncQuery()
      return
    }
    const run = await getPipelineRun(id)
    if (disposed || id !== currentId.value) return
    detail.value = run
    detailError.value = ''
    const idx = runs.value.findIndex(r => r.id === id)
    if (idx >= 0) {
      runs.value[idx] = {
        ...runs.value[idx],
        name: run.name, status: run.status, error: run.error,
        startedAt: run.startedAt, updatedAt: run.updatedAt, steps: run.steps,
      }
    }
    if (keepStep) {
      if (stepId.value && !stepIdsOf(run).has(stepId.value)) stepId.value = ''
    } else {
      stepId.value = pickDefaultStep(run)
    }
    if (pickedFor !== id || !stepId.value) pickedFor = id
    syncQuery()
    if (run.status === 'running') {
      pollTimer = window.setTimeout(() => {
        if (!disposed && currentId.value === id) loadDetail(id, true, true)
      }, 1800)
    }
  } catch (e: any) {
    if (!silent && id === currentId.value) detailError.value = e?.message || '加载运行详情失败'
  } finally {
    if (!silent && id === currentId.value) detailLoading.value = false
  }
}

async function openRun(id: string, keepStep = false) {
  if (!id) return
  if (id !== currentId.value || !keepStep) {
    stopPoll()
    currentId.value = id
    detail.value = null
    detailError.value = ''
    if (!keepStep) stepId.value = ''
    syncQuery()
  }
  await loadDetail(id, keepStep)
}

function selectRun(id: string) {
  tab.value = 'detail'
  scrollPanelTop()
  openRun(id, false)
}
function setTab(t: 'list' | 'detail') {
  tab.value = t
  scrollPanelTop()
}
function scrollPanelTop() {
  requestAnimationFrame(() => { if (panelBody.value) panelBody.value.scrollTop = 0 })
}
function onNodeSelect(id: string) {
  stepId.value = id
  syncQuery()
}
function closeStep() {
  stepId.value = ''
  syncQuery()
}
async function refresh() {
  await loadRuns()
  if (currentId.value) await loadDetail(currentId.value, true, true)
  else if (allRuns.value.length) {
    tab.value = 'list'
    await openRun(allRuns.value[0].id, true)
  }
}
function back() {
  if (window.history.state?.back) router.back()
  else router.push('/jobs')
}

onMounted(async () => {
  const qRun = String(route.query.run || '')
  const qNode = String(route.query.node || '')
  if (qNode) stepId.value = qNode
  await loadRuns()
  const pick = qRun || allRuns.value[0]?.id || ''
  if (pick) {
    await openRun(pick, true)
    tab.value = qRun ? 'detail' : 'list'
  } else {
    tab.value = 'list'
  }
})
onBeforeUnmount(() => {
  disposed = true
  stopPoll()
})
</script>

<template>
<div class="runs-page">
  <div class="rw-top">
    <div class="rw-crumb">
      <router-link to="/jobs">AI 定时任务</router-link>
      <span>/</span>
      <span>运行记录</span>
      <template v-if="detail">
        <span>/</span>
        <span>{{ runDateLabel(detail) }}</span>
      </template>
    </div>
    <div class="rw-hero">
      <div class="rw-hero-main">
        <h1>
          <template v-if="detail">
            {{ runDateLabel(detail) }} 运行回放
            <Tag v-if="isSimDetail" tone="accent">模拟</Tag>
            <Tag :tone="detail.status === 'failed' ? 'err' : 'ok'">
              {{ statusWord(detail.status) }}
            </Tag>
          </template>
          <template v-else>运行记录</template>
        </h1>
        <div v-if="detail" class="rw-sub">
          {{ detail.name || '编排运行' }} · 开始 {{ runStartText(detail) }} · 共 {{ (detail.steps || []).length }} 步（成功 {{ counts.ok }} / 跳过 {{ counts.skipped }} / 失败 {{ counts.failed }}）· 步骤耗时合计 {{ formatDuration(totalMs) || '0 ms' }}
        </div>
        <div v-else class="rw-sub">选一次运行查看回放；回放只读，使用那次运行当时的历史定义快照</div>
      </div>
      <div class="rw-actions">
        <Button :disabled="runsLoading" @click="refresh">{{ runsLoading ? '刷新中…' : '刷新' }}</Button>
        <Button @click="back">返回任务详情</Button>
      </div>
    </div>
  </div>

  <div class="rw-work">
    <PipelineBoard
      v-if="detail" :model-value="defText" readonly :steps="detail.steps || []" :selected="stepId"
      hide-count hide-json title="回放画布"
      @update:selected="onNodeSelect"
    >
      <template #tools>
        <span class="rw-meta-date">{{ runDateLabel(detail) }}</span>
        <Tag :tone="detail.status === 'failed' ? 'err' : 'ok'">{{ statusWord(detail.status) }}</Tag>
        <span class="rw-counts">成功 {{ counts.ok }} · 跳过 {{ counts.skipped }} · 失败 {{ counts.failed }}</span>
      </template>
    </PipelineBoard>
    <div v-else class="rw-placeholder">
      <template v-if="detailError">
        {{ detailError }} <button type="button" class="mini-link" @click="loadDetail(currentId, true)">重试</button>
      </template>
      <template v-else>{{ detailLoading ? '加载运行详情中…' : '从右侧「运行记录」选择一条运行' }}</template>
    </div>

    <aside class="rw-panel">
      <div class="rw-tabs" role="tablist" aria-label="运行回放面板">
        <button
          type="button" class="ptab" :class="{ on: tab === 'list' }" role="tab"
          :aria-selected="tab === 'list'" @click="setTab('list')"
        >运行记录 <span class="ptab-cnt">{{ allRuns.length }}</span></button>
        <button
          type="button" class="ptab" :class="{ on: tab === 'detail' }" role="tab"
          :aria-selected="tab === 'detail'" @click="setTab('detail')"
        >回放详情</button>
      </div>
      <div ref="panelBody" class="rw-panel-body">
        <template v-if="tab === 'list'">
          <div v-if="runsError" class="rw-msg err">
            {{ runsError }} <button type="button" class="mini-link" @click="refresh">重试</button>
          </div>
          <div v-else-if="!allRuns.length && runsLoading" class="rw-msg">加载中…</div>
          <div v-else-if="!allRuns.length" class="rw-msg">
            还没有运行记录<br><span>任务触发或点「立即执行」后会出现在这里</span>
          </div>
          <template v-else>
            <div class="runlist">
              <button
                v-for="r in allRuns" :key="r.id" type="button" class="runitem"
                :class="{ on: r.id === currentId }" @click="selectRun(r.id)"
              >
                <div class="ri1">
                  <i class="ri-dot" :class="statusCls(r.status)" />
                  <span>{{ runDateLabel(r) }} {{ r.simulated ? '· 模拟' : '' }}</span>
                  <Tag :tone="statusCls(r.status) === 'bad' ? 'err' : 'ok'" style="margin-left:auto">{{ statusWord(r.status) }}</Tag>
                </div>
                <div class="ri-when">{{ r.name || '编排运行' }} · {{ runStartText(r) }}</div>
                <div class="ri2">
                  <template v-if="(r.steps || []).length || r.simulated">
                    <span>成功 {{ runCounts(r).ok }}</span>
                    <span>跳过 {{ runCounts(r).skipped }}</span>
                    <span>失败 {{ runCounts(r).failed }}</span>
                    <span>{{ formatDuration(runTotalMs(r)) || '0 ms' }}</span>
                  </template>
                  <template v-else>
                    <span>run #{{ r.id.slice(0, 8) }}</span>
                  </template>
                </div>
              </button>
            </div>
            <div class="run-foot">每次运行保存自己的定义快照与步骤结果；点一条切到「回放详情」，回放只读、不重新执行流程。</div>
          </template>
        </template>

        <template v-else>
          <template v-if="detail">
            <div class="run-ctx-row">
              <span>{{ runDateLabel(detail) }} · {{ detail.name || '编排运行' }}{{ isSimDetail ? ' · 本地模拟' : '' }}</span>
              <span class="spacer" />
              <button v-if="stepId" type="button" class="mini-link" @click="closeStep">返回概览</button>
              <button type="button" class="mini-link" @click="setTab('list')">切换运行</button>
            </div>
            <PipelineReplayInspector
              :run="detail" :step-id="stepId" embedded
              @select-step="onNodeSelect" @close-step="closeStep"
            />
          </template>
          <div v-else class="rw-msg">{{ detailLoading ? '加载运行详情中…' : '从「运行记录」选择一条运行' }}</div>
        </template>
      </div>
    </aside>
  </div>
</div>
</template>

<style scoped>
.runs-page {
  height: 100%; min-height: 0; display: flex; flex-direction: column; overflow: hidden;
  padding: var(--sp-3) var(--page-x) var(--sp-3); box-sizing: border-box;
}
.rw-top { flex: none; display: flex; flex-direction: column; gap: var(--sp-1); margin-bottom: var(--sp-2); }
.rw-crumb { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; font-size: var(--fs-code); color: var(--c-text-mute); }
.rw-crumb a { color: var(--c-text-mute); text-decoration: none; }
.rw-crumb a:hover { color: var(--c-accent); }

.rw-hero { display: flex; align-items: flex-start; gap: var(--sp-4); flex-wrap: wrap; }
.rw-hero-main { min-width: 0; flex: 1; }
.rw-hero h1 { margin: 0; font-size: var(--fs-7); line-height: 1.3; font-weight: var(--fw-semibold); display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; color: var(--c-text); }
.rw-sub { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-mute); line-height: 1.5; overflow-wrap: anywhere; }
.rw-actions { display: flex; gap: var(--sp-2); flex-wrap: wrap; }


.rw-work {
  flex: 1; min-height: 0; display: grid; gap: var(--sp-3);
  grid-template-columns: minmax(0, 1fr) 338px; grid-template-rows: minmax(0, 1fr);
}
.rw-work > * { min-width: 0; min-height: 0; }
.rw-placeholder {
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  display: flex; align-items: center; justify-content: center; gap: var(--sp-2);
  font-size: var(--fs-2); color: var(--c-text-mute); padding: var(--sp-5); text-align: center;
}
.rw-meta-date { font: var(--fw-semibold) var(--fs-1) var(--font-mono); color: var(--c-text); }
.rw-counts { font-size: var(--fs-code); color: var(--c-text-mute); }

.rw-panel {
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  display: flex; flex-direction: column; min-height: 0; overflow: hidden;
}
.rw-tabs { flex: none; display: flex; align-items: center; gap: var(--sp-1); padding: var(--sp-2) var(--sp-2); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); }
.ptab { border: 0; background: none; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); color: var(--c-text-mute); cursor: pointer; font-weight: var(--fw-semibold); display: inline-flex; align-items: center; }
.ptab:hover { color: var(--c-text); background: var(--c-bg-hover); }
.ptab.on { background: var(--c-bg-screen); color: var(--c-accent); box-shadow: var(--sh-card); }
.ptab-cnt { font: var(--fs-code) var(--font-mono); background: color-mix(in srgb, var(--c-text) 14%, transparent); color: var(--c-text-mute); border-radius: var(--r-md); padding: 0 var(--sp-1); margin-left: var(--sp-1); }
.ptab.on .ptab-cnt { background: var(--c-bg-screen); color: var(--c-accent); }
.rw-panel-body { flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden; overscroll-behavior: contain; }
.rw-panel-body::-webkit-scrollbar { width: 8px; }
.rw-panel-body::-webkit-scrollbar-thumb { background: var(--c-border); border-radius: var(--r-md); }

.runlist { padding: var(--sp-2) var(--sp-2) var(--sp-1); display: flex; flex-direction: column; gap: var(--sp-1); }
.runitem {
  border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2);
  text-align: left; width: 100%; cursor: pointer; color: var(--c-text); display: flex; flex-direction: column; gap: var(--sp-1);
}
.runitem:hover { border-color: var(--c-accent); }
.runitem.on { border-color: var(--c-accent); background: var(--c-bg-active); }
.ri1 { display: flex; align-items: center; gap: var(--sp-2); font-weight: var(--fw-semibold); font-size: var(--fs-2); }
.ri-dot { width: 7px; height: 7px; border-radius: 50%; flex: none; background: var(--c-text-mute); }
.ri-dot.ok { background: var(--c-ok); }
.ri-dot.bad { background: var(--c-err); }
.ri-dot.accent { background: var(--c-accent); }
.ri-when { font-size: var(--fs-code); color: var(--c-text-mute); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ri2 { display: flex; gap: var(--sp-2); flex-wrap: wrap; font-size: var(--fs-code); color: var(--c-text-mute); }
.run-foot { margin: var(--sp-1) var(--sp-2) var(--sp-2); padding: var(--sp-2) var(--sp-2); border-radius: var(--r-md); background: var(--skin-code-bg); border: 1px dashed var(--c-border); font-size: var(--fs-code); line-height: 1.55; color: var(--c-text-mute); }

.run-ctx-row { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; padding: var(--sp-2) var(--sp-3) var(--sp-1); font-size: var(--fs-code); color: var(--c-text-mute); }
.mini-link { border: 0; background: none; color: var(--c-accent); font-size: var(--fs-code); cursor: pointer; padding: 0; }
.mini-link:hover { text-decoration: underline; }
.rw-msg { padding: var(--sp-5) var(--sp-3); color: var(--c-text-mute); font-size: var(--fs-2); text-align: center; line-height: 1.7; }
.rw-msg span { font-size: var(--fs-1); }
.rw-msg.err { color: var(--c-err); }
.spacer { flex: 1; }

@media (max-width: 1280px) {
  .rw-work { grid-template-columns: minmax(0, 1fr) 304px; }
}
@media (max-width: 980px) {
  .runs-page { overflow-y: auto; padding: var(--sp-2) var(--sp-3) var(--sp-4); }
  .rw-work { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto auto; }
  .rw-work > .pipe-board { height: 420px; }
  .rw-panel { min-height: 360px; max-height: 70vh; }
}
</style>
