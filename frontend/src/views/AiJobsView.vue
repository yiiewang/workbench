<script setup lang="ts">
// AI 定时任务主区域：选中任务（route query id）的详情编辑 + 执行历史。
// 任务列表在侧栏（AiJobsSidebar），选中经 route query ?id= 同步。
// 表单校验/提交体、执行记录分别在 composables/useAIJobForm、useJobRuns；
// 运行视图（DAG 状态 + 运行控制台日志）在本文件内维护。
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  listAIJobs, createAIJob, updateAIJob, deleteAIJob, runAIJob, listAIJobRuns,
  type AIJob, type AIJobRun,
} from '../api/aiJobs'
import CcTokenInput from '../components/ui/CcTokenInput.vue'
import {
  runPipeline, getPipelineRun, streamPipelineRun,
  type PipelineStepResult, type PipelineGraphStep,
} from '../api/pipelines'
import { showToast, errMsg, prettyJson, formatElapsed, formatDuration, copyToClipboard } from '../lib/common'
import { cronNextLabel } from '../lib/cronNext'
import { JOB_TEMPLATES, useAIJobForm, emptyAIJobForm, CRON_PRESETS } from '../composables/useAIJobForm'
import { useJobRuns } from '../composables/useJobRuns'
import { useNow } from '../composables/useNow'
import PageTopbar from '../components/shell/PageTopbar.vue'
import PipelineBoard from '../components/pipeline/PipelineBoard.vue'
import { confirmAction } from '../lib/confirm'

const route = useRoute()
const router = useRouter()

const jobs = ref<AIJob[]>([])
const saving = ref(false)
// 列表搜索（原型 13 topbar 搜索框）：按名称 / 指令文本真过滤
const jobQuery = ref('')

// 列表视图：当前悬停/选中的任务 id（驱动右侧 run-panel）
const hoverJobId = ref<number | null>(null)
const hoverRuns = ref<AIJobRun[]>([])

// 列表视图选中的任务对象 + 最近一次运行
const hoverJob = computed(() => jobs.value.find(j => j.id === hoverJobId.value) || jobs.value[0] || null)
const latestRun = computed(() => hoverRuns.value[0] || null)

// 列表页 LIVE 日志（原型 13 interact-note）：选中任务运行中时订阅其最近一次 run，
// 内联 console 与 run-panel timeline 实时跟随；切走 / 结束 / 进详情即停。
const listLiveRunId = ref<string | null>(null)
const listLiveSteps = ref<PipelineStepResult[] | null>(null)
let listStreamAbort: AbortController | null = null

function stopListStream() {
  listStreamAbort?.abort()
  listStreamAbort = null
  listLiveRunId.value = null
  listLiveSteps.value = null
}

function followListRun(runId: string) {
  stopListStream()
  listLiveRunId.value = runId
  const ac = new AbortController()
  listStreamAbort = ac
  streamPipelineRun(runId, {
    signal: ac.signal,
    onProgress: (r) => {
      if (listLiveRunId.value !== runId) return
      if (r.steps) listLiveSteps.value = r.steps
      // 跑完：停订阅并刷新列表与最近运行（状态/耗时回落到归档数据）
      if (r.status !== 'running') {
        stopListStream()
        if (hoverJobId.value !== null) loadHoverRuns(hoverJobId.value)
        loadJobs()
      }
    },
  })
    .catch(() => { /* 断流：保留已收到的快照，列表页不做重连兜底 */ })
    .finally(() => { if (listStreamAbort === ac) listStreamAbort = null })
}

// 选中任务或进出详情变化时：仅列表态且任务运行中才建立 LIVE 订阅（selected 声明见下方 computed）
function maybeFollowListRun() {
  const id = hoverJobId.value
  stopListStream()
  if (selected.value !== null || id === null) return
  const j = jobs.value.find(x => x.id === id)
  if (!j || j.lastStatus !== 'running') return
  listAIJobRuns(j.id, 1)
    .then((data) => {
      const live = (data?.runs || [])[0]
      if (live?.status === 'running' && live.pipelineRunId && selected.value === null) followListRun(live.pipelineRunId)
    })
    .catch(() => { /* 静默 */ })
}

// 列表内联 console：LIVE 跟随时取实时快照，否则回放最近运行的归档步骤
const consoleLines = computed(() => {
  if (listLiveSteps.value) {
    return listLiveSteps.value.map((s) => ({
      id: s.id,
      uses: s.uses || '',
      status: s.status || 'unknown',
      duration: s.durationMs ? formatDuration(s.durationMs) : '',
    }))
  }
  const r = latestRun.value
  if (!r || !r.stepsSummary) return []
  try {
    const steps = JSON.parse(r.stepsSummary)
    if (!Array.isArray(steps)) return []
    return steps.map((s: any) => ({
      id: s.id || '?',
      uses: s.uses || '',
      status: s.status || 'unknown',
      duration: s.durationMs ? formatDuration(s.durationMs) : '',
    }))
  } catch { return [] }
})

// run-panel timeline：LIVE 跟随优先，否则取最近一次运行
const timelineItems = computed(() => {
  if (listLiveSteps.value) {
    return listLiveSteps.value.map((s) => ({
      id: s.id,
      uses: s.uses || '',
      status: s.status || 'unknown',
      dot: s.status === 'failed' ? 'err' : s.status === 'running' ? 'run' : 'ok',
    }))
  }
  const r = latestRun.value
  if (!r || !r.stepsSummary) return []
  try {
    const steps = JSON.parse(r.stepsSummary)
    if (!Array.isArray(steps)) return []
    return steps.map((s: any) => ({
      id: s.id || '?',
      uses: s.uses || '',
      status: s.status || 'unknown',
      dot: s.status === 'failed' ? 'err' : s.status === 'running' ? 'run' : 'ok',
    }))
  } catch { return [] }
})

// 加载某个任务的执行记录（用于 run-panel）
async function loadHoverRuns(id: number) {
  try {
    const data = await listAIJobRuns(id, 5)
    hoverRuns.value = data?.runs || []
  } catch { hoverRuns.value = [] }
}

// 列表行点击：高亮选中 + 加载运行记录（不跳转详情）
function selectJobRow(j: AIJob) {
  hoverJobId.value = j.id
  loadHoverRuns(j.id)
}

/** 进入任务详情：运行时由 watch(selected) 自动跟随本次执行 */
function openJobDetail(id: number) {
  hoverJobId.value = id
  router.push({ query: { id: String(id) } })
}

/** 从列表右栏触发执行：跳详情页并自动跟随本次运行 */
async function runJobFromList(id: number) {
  running.value = true
  try {
    await runAIJob(id)
    showToast('已触发，正在跟随本次运行')
    await loadJobs()
    openJobDetail(id)
  } catch (e: any) {
    showToast('触发失败：' + (errMsg(e, '')))
  } finally {
    running.value = false
  }
}

// 当前选中：'new' = 新建 | 数字 = 编辑 | null = 未选择
const selected = computed<number | 'new' | null>(() => {
  const q = route.query.id
  if (q === 'new') return 'new'
  const n = Number(q)
  return q && Number.isFinite(n) && n > 0 ? n : null
})

const selectedJob = computed(() => (typeof selected.value === 'number' ? jobs.value.find(j => j.id === selected.value) : undefined))

// 观察任务（管家）引导：没有任何任务把 query_activity 作为工具时，铺一条创建入口
const observerHintDismissed = ref(localStorage.getItem('wb-observer-hint') === '1')
function jobUsesActivityTool(j: any): boolean {
  const steps = j?.target?.definition?.steps
  if (!Array.isArray(steps)) return false
  return steps.some((st: any) => Array.isArray(st?.with?.tools) && st.with.tools.includes('query_activity'))
}
const hasObserverJob = computed(() => jobs.value.some(jobUsesActivityTool))
const showObserverHint = computed(() => !observerHintDismissed.value && !hasObserverJob.value && !jobQuery.value.trim())
function dismissObserverHint() {
  observerHintDismissed.value = true
  localStorage.setItem('wb-observer-hint', '1')
}
function createObserverJob() {
  router.push({ query: { id: 'new', tpl: 'observe' } })
}

// 列表 LIVE 订阅的触发点：选中行变化或进出详情
watch([hoverJobId, selected], () => maybeFollowListRun())

// 列表选中行同步给左侧「AI JOBS」侧栏高亮（侧栏不参与路由，只订阅这个事件）
watch(hoverJobId, (id) => {
  if (id != null) {
    window.dispatchEvent(new CustomEvent('aijobs:select', { detail: { id } }))
  }
})

const { form, fillForm, validateForm, buildBody, applyTemplate, toggleSubscribe } = useAIJobForm()
const { runs, runsLoading, runsOpen, loadRuns, runStepList, toggleRun, resetRuns } = useJobRuns()
// 结果投递卡里的静态预授权 chips（原型 tagchip）；无授权时显示 no-write
const writeChips = computed(() => form.value.allowWrite.split(',').map(x => x.trim()).filter(Boolean))

// 执行记录预览条数（原型 14 屏右栏只列最近 5 条，「查看全部」展开已加载的全量）
const RUNS_PREVIEW = 5
const runsAll = ref(false)
const visibleRuns = computed(() => (runsAll.value ? runs.value : runs.value.slice(0, RUNS_PREVIEW)))

// 投递策略（docs/08）：站内信默认投；邮件只有任务显式开启或在流程里写了 tool/send_email 才发
const emailNotifyOn = computed(() => selectedJob.value?.notify?.email === true)
// 抄送：Outlook 式内联 token 选人（组件内自己拉目录 / 录入外部邮箱），表单只存 id 数组
const hasSendEmailStep = computed(() => {
  try {
    const def = JSON.parse(form.value.definition)
    return Array.isArray(def?.steps) && def.steps.some((s: any) => s?.uses === 'tool/send_email')
  } catch {
    return false
  }
})
async function toggleEmailNotify() {
  if (typeof selected.value !== 'number') return
  const next = !emailNotifyOn.value
  form.value.emailOn = next
  try {
    await updateAIJob(selected.value, buildBody())
    showToast(next ? '已开启邮件投递' : '已关闭邮件投递')
    await loadJobs()
  } catch (e: any) {
    form.value.emailOn = !next
    showToast('设置失败：' + (errMsg(e, '')))
  }
}

// 编排可视化：JSON / 流程图切换、节点 Inspector、运行视图。
// 运行视图 = 一次运行上下文：DAG 叠加状态 + 运行控制台合并日志，
// 由同一个 SSE 订阅驱动（运行中实时跟随，已结束则回放归档结果）。
const showJson = ref(false)
const activeRunId = ref<string | null>(null)
const runSteps = ref<PipelineStepResult[] | undefined>(undefined)
const runStatus = ref<'running' | 'done' | 'failed' | null>(null)
const running = ref(false)
// DAG 头部进度：已结束（ok/failed/skipped）的步骤 / 总步骤
const totalSteps = computed(() => runSteps.value?.length || 0)
const doneSteps = computed(() =>
  (runSteps.value || []).filter(s => s.status !== 'pending' && s.status !== 'running').length)
// 运行视图头部（原型 15 屏）：run 短 ID + 状态文案，topbar 与侧栏摘要共用
const shortRunId = computed(() => (activeRunId.value || '').slice(0, 8))
const runStatusLabel = computed(() =>
  runStatus.value === 'done' ? '已完成' : runStatus.value === 'failed' ? '失败' : '运行中')
// 侧栏「本次运行」摘要：AiJobsSidebar 订阅 aijobs:run 事件（与 aijobs:changed 同一套轻量事件约定）
watch([activeRunId, runStatus, doneSteps, totalSteps], () => {
  window.dispatchEvent(new CustomEvent('aijobs:run', {
    detail: activeRunId.value
      ? { runId: activeRunId.value, status: runStatus.value, done: doneSteps.value, total: totalSteps.value }
      : null,
  }))
})
// 重新订阅当前 run：断流或落后时手动跟上最新快照（原型「跟随最新」）
function followLatest() {
  if (activeRunId.value) openRunStream(activeRunId.value, runSteps.value)
}
// Inspector 只记录选中节点 id，运行结果按 id 从 runSteps 实时取：
// 订阅推来新快照时详情面板自动跟着更新，不依赖 select 事件穿透的那份旧快照
const inspectedStep = ref<PipelineGraphStep | null>(null)
const inspected = computed(() => {
  const step = inspectedStep.value
  if (!step) return null
  return { step, result: runSteps.value?.find(s => s.id === step.id) }
})
const inspectedRunning = computed(() => inspected.value?.result?.status === 'running')
const nowMs = useNow(() => inspectedRunning.value)

// 日志块：按到达顺序累积，一个块 = 一次 SSE 批次或一步的归档日志
interface LogChunk { step: string; text: string }
const runLog = ref<LogChunk[]>([])
const logFilter = ref('')
const consoleEl = ref<HTMLElement | null>(null)
const runLogPinned = ref(true)
const consoleCollapsed = ref(false)
const piTab = ref<'output' | 'log'>('output')
const logEl = ref<HTMLElement | null>(null)
// 用户手动上翻后不再自动跟到底部
const logPinned = ref(true)

// 控制台展示块：相邻同步骤合并，可按步骤过滤
const logBlocks = computed(() => {
  const out: LogChunk[] = []
  for (const c of runLog.value) {
    if (logFilter.value && c.step !== logFilter.value) continue
    const last = out[out.length - 1]
    if (last && last.step === c.step) last.text += c.text
    else out.push({ step: c.step, text: c.text })
  }
  return out
})
const logStepIds = computed(() => [...new Set(runLog.value.map(c => c.step))])
// Inspector 只关心当前节点：从同一份日志按步骤合并，不再单独维护副本
const logsByStep = computed(() => {
  const out: Record<string, string> = {}
  for (const c of runLog.value) out[c.step] = (out[c.step] || '') + c.text
  return out
})
const inspectedLog = computed(() => {
  const id = inspected.value?.step.id
  return (id ? logsByStep.value[id] : '') || ''
})
// 实时订阅：SSE 连接的 AbortController 与「运行中」指示
const runStreamAbort = ref<AbortController | null>(null)
const streaming = ref(false)

/** 停掉进行中的实时订阅（切换运行 / 关闭视图 / 离开页面） */
function stopRunStream() {
  runStreamAbort.value?.abort()
  runStreamAbort.value = null
  streaming.value = false
}

onBeforeUnmount(stopRunStream)

/** 步骤结果里的归档日志 → 日志块（按定义顺序，每步一块） */
function logsFromSteps(steps?: PipelineStepResult[]): LogChunk[] {
  return (steps || []).filter(s => s.log).map(s => ({ step: s.id, text: s.log as string }))
}

/** 关闭运行视图：停订阅、清状态与日志 */
function clearRun() {
  stopRunStream()
  activeRunId.value = null
  runSteps.value = undefined
  runStatus.value = null
  runLog.value = []
  logFilter.value = ''
  inspectedStep.value = null
}

/** 打开一次运行：运行中直接建立 SSE 跟随，已结束则回放归档结果与日志 */
async function viewRun(runId: string) {
  stopRunStream()
  try {
    const detail = await getPipelineRun(runId)
    if (detail.status === 'running') {
      openRunStream(runId, detail.steps)
      return
    }
    activeRunId.value = runId
    runSteps.value = detail.steps
    runStatus.value = detail.status
    logFilter.value = ''
    runLog.value = logsFromSteps(detail.steps)
    runLogPinned.value = true
    consoleCollapsed.value = false
  } catch {
    showToast('加载编排运行详情失败')
  }
}

/** 建立 SSE 订阅：一次连接同时驱动 DAG 快照与合并日志 */
function openRunStream(runId: string, initialSteps?: PipelineStepResult[]) {
  stopRunStream()
  activeRunId.value = runId
  runSteps.value = initialSteps ?? []
  runStatus.value = 'running'
  logFilter.value = ''
  runLog.value = [] // 订阅即回放已有日志，先清空避免与 GET 到的重复
  runLogPinned.value = true
  consoleCollapsed.value = false
  followRun(runId)
}

function onLogScroll() {
  const el = logEl.value
  if (el) logPinned.value = el.scrollHeight - el.scrollTop - el.clientHeight < 40
}

function onConsoleScroll() {
  const el = consoleEl.value
  if (el) runLogPinned.value = el.scrollHeight - el.scrollTop - el.clientHeight < 40
}

// 新日志到达后跟到底部（仅当用户没有上翻）
watch(inspectedLog, async () => {
  await nextTick()
  const el = logEl.value
  if (el && logPinned.value) el.scrollTop = el.scrollHeight
})
watch(logBlocks, async () => {
  await nextTick()
  const el = consoleEl.value
  if (el && runLogPinned.value) el.scrollTop = el.scrollHeight
})
// 折叠期间新到的日志在展开时补跟到底部
watch(consoleCollapsed, async (collapsed) => {
  if (collapsed) return
  await nextTick()
  const el = consoleEl.value
  if (el) el.scrollTop = el.scrollHeight
  runLogPinned.value = true
})

function copyLog() {
  if (!inspectedLog.value) return
  copyToClipboard(inspectedLog.value)
  showToast('日志已复制')
}

function copyRunLog() {
  if (!logBlocks.value.length) return
  copyToClipboard(logBlocks.value.map(b => `===== ${b.step} =====\n${b.text}`).join('\n'))
  showToast('运行日志已复制')
}

function pretty(v: unknown): string {
  if (v === undefined || v === null) return '—'
  if (typeof v === 'string') return v
  return prettyJson(v)
}
// 输出与错误分开呈现：运行中显示尝试次数 + 本地走秒，失败才展示错误文本
const inspectedOutput = computed(() => {
  const r = inspected.value?.result
  if (!r) return '（无运行结果，点「查看运行日志」或先执行一次）'
  if (r.status === 'pending') return '等待执行…'
  if (r.status === 'running') {
    const parts: string[] = []
    if (r.attempts && r.attempts > 1) parts.push(`第 ${r.attempt}/${r.attempts} 次尝试`)
    if (r.startedAt) parts.push(`已运行 ${formatElapsed(nowMs.value - r.startedAt)}`)
    parts.push('等待输出…')
    return parts.join(' · ')
  }
  if (r.error) return r.error
  return pretty(r.output ?? '（无输出）')
})
const inspectedOutputLabel = computed(() => {
  const st = inspected.value?.result?.status
  if (st === 'pending' || st === 'running') return '运行进度'
  if (st === 'failed') return '错误'
  return '输出'
})

function onInspect(payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null) {
  inspectedStep.value = payload?.step ?? null
  // 点节点联动过滤控制台日志（原型 15「点节点可过滤」）：再次点同一节点或点空白清除
  const id = payload?.step.id
  logFilter.value = id ? (logFilter.value === id ? '' : id) : ''
}
const needsText = computed(() => {
  const n = inspected.value?.step.needs
  if (n === undefined) return '默认：依赖前一步'
  if (!n.length) return '[]（无依赖，可并行）'
  return n.join('、')
})

// 订阅一次编排运行的进度与步骤日志：连上先推快照 + 日志回放，之后增量推送
function followRun(runId: string) {
  const ac = new AbortController()
  runStreamAbort.value = ac
  streaming.value = true
  streamPipelineRun(runId, {
    signal: ac.signal,
    onProgress: (r) => {
      if (activeRunId.value !== runId) return // 已切换/关闭运行视图
      runSteps.value = r.steps
      runStatus.value = r.status
      // 终态快照带全量日志：用它替换增量累积，补齐可能被丢弃的块
      if (r.status !== 'running') runLog.value = logsFromSteps(r.steps)
    },
    onLog: (ev) => {
      if (activeRunId.value !== runId || !ev.step) return
      // reset = 订阅回放：该步已有日志整体替换，避免刷新后重复追加
      if (ev.reset) runLog.value = runLog.value.filter(c => c.step !== ev.step)
      runLog.value.push({ step: ev.step, text: ev.text })
    },
  })
    .catch(async () => {
      // 断流兜底：拉一次最终详情补齐（非 end 结束 = 连接异常中断）
      if (activeRunId.value !== runId) return
      try {
        const detail = await getPipelineRun(runId)
        runSteps.value = detail.steps
        runStatus.value = detail.status
        if (detail.status !== 'running') runLog.value = logsFromSteps(detail.steps)
      } catch { /* 静默：保留已有快照 */ }
    })
    .finally(() => {
      if (runStreamAbort.value === ac) {
        runStreamAbort.value = null
        streaming.value = false
      }
      if (activeRunId.value === runId && typeof selected.value === 'number') {
        loadRuns(selected.value)
      }
    })
}

async function runNow() {
  // 已存任务：走 job_runs 记录的执行路径，触发后直接进入运行视图跟随
  if (typeof selected.value === 'number') {
    running.value = true
    try {
      await runAIJob(selected.value)
      showToast('已触发，正在跟随本次运行')
      await loadRuns(selected.value)
      // 直接订阅：job_runs 已拿到 pipelineRunId，不必先 GET（避免新建 run 的读竞态）
      const live = runs.value.find(r => r.status === 'running' && r.pipelineRunId)
      if (live?.pipelineRunId) openRunStream(live.pipelineRunId)
    } catch (e: any) {
      showToast('触发失败：' + (errMsg(e, '')))
    } finally {
      running.value = false
    }
    return
  }
  // 新建任务：用当前表单 Definition 试跑（不写任务历史）
  let def: unknown
  try {
    def = JSON.parse(form.value.definition || '')
  } catch {
    showToast('Definition 不是合法 JSON')
    return
  }
  running.value = true
  try {
    const data = await runPipeline(def)
    showToast('已在后台启动，runId：' + data.runId)
    if (typeof selected.value === 'number') await loadRuns(selected.value)
    // 本次运行没有 job_runs 记录，直接按 runId 建立订阅
    openRunStream(data.runId)
  } catch (e: any) {
    showToast('触发失败：' + (errMsg(e, '')))
  } finally {
    running.value = false
  }
}

async function loadJobs() {
  try {
    const data = await listAIJobs()
    jobs.value = data?.jobs || []
    // 自动选中第一个任务，驱动右栏 run-panel
    if (jobs.value.length && hoverJobId.value === null) {
      hoverJobId.value = jobs.value[0].id
      loadHoverRuns(jobs.value[0].id)
    }
  } catch { /* 静默 */ }
}

// 选中变化：new → 空表单；数字 → 填表单 + 拉执行历史 + 自动跟随仍在运行的那次
watch(selected, async (sel) => {
  resetRuns()
  showJson.value = false
  clearRun()
  if (sel === 'new') {
    form.value = emptyAIJobForm()
    // 引导入口带 tpl=observe：直接套观察型模板，用户不用再点一次
    if (route.query.tpl === 'observe') applyTemplate('observe')
    return
  }
  if (typeof sel === 'number') {
    if (!jobs.value.length) await loadJobs()
    const j = jobs.value.find(x => x.id === sel)
    if (j) {
      fillForm(j)
      await loadRuns(sel)
      // 进详情页先跟上最近一次仍在运行的执行，不必再点「查看」。
      // 直接订阅而不 GET：刚触发的 run 落库与详情可读之间有短暂竞态（同 runNow）
      const live = runs.value.find(r => r.status === 'running' && r.pipelineRunId)
      if (live?.pipelineRunId) openRunStream(live.pipelineRunId)
    }
  }
}, { immediate: true })

onMounted(loadJobs)

function notifyChanged() {
  window.dispatchEvent(new Event('aijobs:changed'))
}

async function save() {
  const msg = validateForm()
  if (msg) {
    showToast(msg)
    return
  }
  saving.value = true
  try {
    const body = buildBody()
    if (selected.value === 'new') {
      const data = await createAIJob(body)
      showToast('已创建，下一分钟生效')
      await loadJobs()
      router.replace({ query: { id: String(data.id) } })
    } else if (typeof selected.value === 'number') {
      await updateAIJob(selected.value, body)
      showToast('已更新')
      await loadJobs()
    }
    notifyChanged()
  } catch (e: any) {
    showToast('保存失败：' + (errMsg(e, '')))
  } finally {
    saving.value = false
  }
}

async function toggle() {
  const j = selectedJob.value
  if (!j) return
  try {
    await updateAIJob(j.id, { name: j.name, cronExpr: j.cronExpr, prompt: j.prompt, enabled: !j.enabled, target: j.target, allowWrite: j.allowWrite })
    form.value.enabled = !j.enabled
    await loadJobs()
    notifyChanged()
  } catch (e: any) {
    showToast('操作失败：' + (errMsg(e, '')))
  }
}

async function remove() {
  const j = selectedJob.value
  if (!j || j.isGlobal) return
  const ok = await confirmAction({
    title: '删除定时任务',
    message: `删除定时任务「${j.name}」？此操作不可撤销。`,
    confirmText: '删除',
    danger: true,
  })
  if (!ok) return
  try {
    await deleteAIJob(j.id)
    showToast('已删除')
    notifyChanged()
    router.replace({ query: {} })
    await loadJobs()
  } catch (e: any) {
    showToast('删除失败：' + (errMsg(e, '')))
  }
}

function statusText(j: AIJob): string {
  if (!j.lastRunAt) return '未执行'
  if (j.lastStatus === 'ok') return `最近 ${j.lastRunAt} 成功`
  // 调度器失败状态是自由文本（error: 原因），头部只显示「失败」，完整错误悬停可见
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return `最近 ${j.lastRunAt} 失败`
  return `最近 ${j.lastRunAt} ${j.lastStatus || ''}`
}

function jobStatusText(j: AIJob): string {
  if (j.lastStatus === 'running') return '运行中'
  if (j.lastStatus === 'ok') return '✓ 成功'
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return '✕ 失败'
  return '未执行'
}
function jobStatusClass(j: AIJob): string {
  if (j.lastStatus === 'running') return 'ok'
  if (j.lastStatus === 'ok') return 'ok'
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return 'hot'
  return ''
}
function jobIconClass(j: AIJob): string {
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return 'err'
  if (j.lastStatus === 'ok') return 'ok'
  return 'dim'
}

const filteredJobs = computed(() => {
  const q = jobQuery.value.trim().toLowerCase()
  if (!q) return jobs.value
  return jobs.value.filter(j => j.name.toLowerCase().includes(q) || (j.prompt || '').toLowerCase().includes(q))
})

// 详情右栏 Next run：按 cron 真值算下一次触发（与列表「下次执行」同一实现）
const nextRunLabel = computed(() => {
  const expr = selectedJob.value?.cronExpr || form.value.cronExpr
  return form.value.enabled && expr ? cronNextLabel(expr) : '—'
})

// 下次执行列（真值）：按服务器时区 UTC+8 计算下一次 cron 触发（lib/cronNext，语义对照后端 CronSpec.Next）
function nextRunText(j: AIJob): string {
  return j.enabled ? cronNextLabel(j.cronExpr) : '—'
}
function nextRunNote(j: AIJob): string {
  if (!j.enabled) return '已停用'
  if (j.lastStatus === 'running') return '正在执行'
  return '已启用'
}

// 详情页头部标题/说明：运行视图、新建、编辑三种形态共用一处
const headTitle = computed(() =>
  activeRunId.value ? '编排运行'
    : selected.value === 'new' ? '新建定时任务'
      : (form.value.name || '定时任务'))
const headSubtitle = computed(() => {
  if (activeRunId.value) {
    return `${selectedJob.value?.name || form.value.name || '定时任务'} · run #${shortRunId.value} · ${runStatusLabel.value}`
  }
  if (running.value) return '正在执行…'
  if (!selectedJob.value) return ''
  return statusText(selectedJob.value) + (form.value.enabled ? ` · 下次 ${nextRunLabel.value}` : '')
})
</script>

<template>
<div class="aijobs-page">
  <!-- 未选择：任务列表 + 运行侧栏（原型 13 jobs-layout） -->
  <div v-if="selected === null" class="aj-list">
    <!-- 顶栏（原型 13 topbar）：标题 / 说明 / 搜索 / 新建 -->
    <PageTopbar title="AI 定时任务" subtitle="到点自动执行 · 结果邮件送达">
      <div class="aj-search">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/></svg>
        <input v-model="jobQuery" placeholder="搜索任务…" />
      </div>
      <button class="btn btn-primary" @click="router.push({ query: { id: 'new' } })">＋ 新建任务</button>
    </PageTopbar>
    <div v-if="showObserverHint" class="observer-hint">
      <span class="oh-icon">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3a6 6 0 0 0-6 6v4l-1.5 3h15L18 13V9a6 6 0 0 0-6-6Z"/><path d="M9.5 19a2.5 2.5 0 0 0 5 0"/>
        </svg>
      </span>
      <div class="oh-text">
        <b>还没有观察任务</b>
        <span>让我每 2 小时看一遍最近的动静（任务、文件、审计、提问）；需要时自己联网查、跑脚本核、读你的文件，结论记进长期记忆（和对话共享）；只在有结论时发一条站内信，预算 3 条/天、夜间不打扰。</span>
      </div>
      <button class="btn" @click="dismissObserverHint">暂时不用</button>
      <button class="btn btn-primary" @click="createObserverJob">创建观察任务</button>
    </div>

    <div class="jobs-layout">
      <!-- 左栏：任务列表 -->
      <div class="aj-list-card">
        <div class="aj-list-head">
          <div>
            <div class="t">全部任务</div>
            <div class="d">按 cron 调度执行 pipeline：拉数据 → LLM 生成 → 渲染邮件 → 投递</div>
          </div>
          <span class="spacer"></span>
          <span class="pill ok"><span class="dot"></span>调度器正常</span>
        </div>
        <div class="aj-row aj-row-header">
          <span>任务</span><span>频率</span><span>下次执行</span><span>最近状态</span><span></span>
        </div>
        <div v-for="j in filteredJobs" :key="j.id" class="aj-row" :class="{ active: hoverJobId === j.id }" @click="selectJobRow(j)">
          <div class="aj-main">
            <span class="aj-icon" :class="jobIconClass(j)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 17l6-6 4 4 8-8"/><path d="M21 3v6h-6"/></svg></span>
            <div style="min-width:0">
              <div class="nm">{{ j.name }}<span v-if="j.isGlobal" class="aj-tag">公共</span></div>
              <div class="sub">{{ j.prompt ? j.prompt.slice(0, 50) : '—' }}</div>
            </div>
          </div>
          <span class="aj-cron">{{ j.cronExpr }}</span>
          <span class="aj-next">{{ nextRunText(j) }}<small>{{ nextRunNote(j) }}</small></span>
          <span class="aj-status-cell">
            <button v-if="j.lastStatus === 'running'" class="pill aj-status-live" :class="jobStatusClass(j)"
              title="查看运行详情" @click.stop="openJobDetail(j.id)">{{ jobStatusText(j) }} ↗</button>
            <span v-else class="pill" :class="jobStatusClass(j)" :title="j.lastStatus?.startsWith('error') ? j.lastStatus : undefined">{{ jobStatusText(j) }}</span>
            <small v-if="j.lastRunAt" class="aj-last">最近 {{ j.lastRunAt }}</small>
          </span>
          <span class="aj-switch" :class="{ on: j.enabled }"></span>
        </div>
        <div v-if="!jobs.length" class="aj-list-empty">
          暂无定时任务，点击「新建任务」创建第一个
        </div>
        <div v-else-if="!filteredJobs.length" class="aj-list-empty">
          没有匹配「{{ jobQuery.trim() }}」的任务
        </div>
        <!-- 内联 console：LIVE 跟随选中任务的运行，否则回放最近运行的归档步骤 -->
        <div v-if="consoleLines.length || listLiveRunId" class="aj-console">
          <div class="aj-console-head">
            <span class="dot" style="width:5px;height:5px"></span>
            <span>运行日志 · {{ hoverJob?.name || '—' }}</span>
            <span class="spacer"></span>
            <span v-if="listLiveRunId" class="pill ok"><span class="dot"></span>LIVE</span>
            <span v-else-if="latestRun" class="pill" :class="latestRun.status === 'ok' ? 'ok' : latestRun.status.startsWith('error') ? 'hot' : ''">{{ latestRun.status.startsWith('error') ? '失败' : latestRun.status }}</span>
          </div>
          <pre><template v-for="(s, i) in consoleLines" :key="i"><span class="ln">{{ s.id }}</span> {{ s.uses }} <span :class="s.status === 'ok' ? 'ok' : s.status === 'failed' ? 'err' : 'warn'">{{ s.status }}</span>{{ s.duration ? ' · ' + s.duration : '' }}
</template></pre>
        </div>
        <div class="aj-list-foot">
          <span>共 {{ jobs.length }} 个任务 · {{ jobs.filter(j => j.enabled).length }} 个启用</span>
          <span style="margin-left:auto">cron 表达式按服务器时区（UTC+8）</span>
        </div>
      </div>

      <!-- 右栏：run-panel -->
      <div v-if="hoverJob" class="aj-run-panel">
        <div class="rp-head">
          <div class="lbl">Run log</div>
          <div class="nm">{{ hoverJob.name }}</div>
          <div class="meta">
            <span class="pill cool">{{ hoverJob.cronExpr }}</span>
            <span class="pill">目标 · {{ hoverJob.targetType || 'ai' }}</span>
            <span class="pill" :class="jobStatusClass(hoverJob)">{{ jobStatusText(hoverJob) }}</span>
          </div>
        </div>
        <div class="rp-body">
          <!-- 统计 -->
          <div class="rp-stat">
            <div class="cell"><b>{{ latestRun ? (latestRun.durationMs ? formatDuration(latestRun.durationMs) : '—') : '—' }}</b><span>本次耗时</span></div>
            <div class="cell"><b>{{ consoleLines.length }} 步</b><span>步骤进度</span></div>
            <div class="cell"><b>{{ latestRun?.status === 'ok' ? '✓' : latestRun?.status === 'failed' ? '✕' : '—' }}</b><span>结果</span></div>
          </div>
          <!-- Timeline -->
          <div v-if="timelineItems.length" class="rp-timeline">
            <div v-for="(t, i) in timelineItems" :key="i" class="tl-item">
              <span class="tl-dot" :class="t.dot"></span>
              <div class="tl-main">
                <div class="line1"><b>{{ t.id }}</b> {{ t.uses }}</div>
                <div class="line2">{{ t.status }}</div>
              </div>
            </div>
          </div>
          <div v-else class="rp-empty">暂无运行记录</div>
          <!-- 结果说明（原型 .run-note）：投递去向与重试策略 -->
          <div v-if="hoverJob" class="rp-note">
            执行结果写入「执行记录」，可在详情页展开查看每步输出与日志；失败时自动重试
            {{ hoverJob.retry ?? 0 }} 次（仅无写操作步骤生效）。
          </div>
          <!-- Prompt -->
          <div v-if="hoverJob.prompt" class="rp-prompt">
            <div class="lbl">任务指令 · Prompt</div>
            <div class="txt">{{ hoverJob.prompt.slice(0, 200) }}{{ hoverJob.prompt.length > 200 ? '…' : '' }}</div>
            <div class="tags">
              <span class="pill">target: {{ hoverJob.targetType || 'ai' }}</span>
              <span class="pill">{{ hoverJob.allowWrite?.length ? 'allowWrite' : 'no-write' }}</span>
              <span class="pill cool">{{ hoverJob.targetType === 'pipeline' ? 'pipeline' : 'llm' }}</span>
            </div>
          </div>
          <!-- 操作 -->
          <div class="rp-actions">
            <button v-if="hoverJob.lastStatus === 'running'" class="btn rp-open" @click="openJobDetail(hoverJob.id)">
              跟进运行 · 查看运行详情
            </button>
            <button class="btn" @click="openJobDetail(hoverJob.id)">编辑任务</button>
            <button class="btn btn-primary" :disabled="running" @click="runJobFromList(hoverJob.id)">{{ running ? '执行中…' : '立即执行' }}</button>
          </div>
        </div>
      </div>
    </div>
  </div>

  <template v-else>
    <PageTopbar :title="headTitle" :subtitle="headSubtitle">
      <div class="aijobs-head-actions">
        <template v-if="activeRunId">
          <button class="btn" @click="clearRun">关闭运行视图</button>
          <button class="btn btn-primary" @click="followLatest">跟随最新</button>
        </template>
        <template v-else>
          <button class="btn" :disabled="running" @click="runNow">
            {{ running ? '启动中…' : '立即执行' }}
          </button>
          <button
            v-if="selected !== 'new' && !selectedJob?.isGlobal"
            class="btn" :class="form.enabled ? '' : 'btn-primary'"
            @click="toggle"
          >{{ form.enabled ? '停用' : '启用' }}</button>
          <button v-if="selected !== 'new' && !selectedJob?.isGlobal" class="btn btn-danger-ghost" @click="remove">删除</button>
          <button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
        </template>
      </div>
    </PageTopbar>

    <div class="aijobs-scroll" :class="{ 'run-view': !!activeRunId }">
      <!-- 任务详情卡片 -->
      <section class="aijobs-card detail-form">
        <div class="aijobs-card-head">
          <div class="ach-left">
            <span class="aijobs-card-title">任务详情</span>
            <span class="pill cool">编排流程</span>
            <span v-if="selectedJob" class="pill" :class="form.enabled ? 'ok' : ''">{{ form.enabled ? '已启用' : '已停用' }}</span>
          </div>
          <span v-if="selectedJob?.isGlobal" class="aijobs-global-tag">公共 · 系统内置</span>
        </div>
        <div class="aijob-form">
          <!-- 模板：只在新建时给预设，点一下把名称/cron/Definition/打扰预算一起填好 -->
          <div v-if="selected === 'new'" class="form-row">
            <label>模板</label>
            <div class="cron-presets" style="margin-top:0">
              <button v-for="t in JOB_TEMPLATES" :key="t.key" type="button"
                class="preset-btn" :title="t.desc" @click="applyTemplate(t.key)">{{ t.label }}</button>
            </div>
            <p class="form-hint">观察型：每 2 小时读一次动静（query_activity），可用网页检索（web_search）、代码沙箱（sandbox）、文件读写（files）核实；结论用 remember 记进长期记忆（与对话共享），值得说才发站内信，否则 SKIP。预算 3 条/天、静默 23:00–08:00。</p>
          </div>

          <div class="form-row">
            <label>任务名称</label>
            <input v-model="form.name" class="form-input" placeholder="如：每日工作总结" maxlength="100"
              :readonly="selectedJob?.isGlobal" />
          </div>
          <div class="form-row">
            <label>执行频率（cron：分 时 日 月 周）</label>
            <input v-model="form.cronExpr" class="form-input mono" placeholder="0 18 * * *" />
            <div class="cron-presets">
              <button v-for="p in CRON_PRESETS" :key="p.expr" type="button"
                class="preset-btn" :class="{ active: form.cronExpr === p.expr }"
                @click="form.cronExpr = p.expr">{{ p.label }}</button>
            </div>
          </div>
          <div class="form-row">
            <label>Definition（编排流程，由 AI 生成或手动编辑）</label>
            <PipelineBoard v-model="form.definition" />
            <p class="form-hint">运行后可在编排运行视图查看 DAG。</p>
          </div>

          <div class="form-row form-row-cols">
            <div class="form-col">
              <label>静态预授权</label>
              <input v-model="form.allowWrite" class="form-input mono" placeholder="notify_user, api/tasks" />
              <p class="form-hint">未列出的写操作步骤会失败。</p>
            </div>
            <div class="form-col form-col-narrow">
              <label>失败重试（0–3）</label>
              <input v-model.number="form.retry" type="number" min="0" max="3" class="form-input" />
              <p class="form-hint">仅无写操作时生效。</p>
            </div>
          </div>

          <!-- 事件订阅：命中后与 cron 走同一条执行路径，仍受打扰预算约束 -->
          <div class="form-row">
            <label>事件订阅（可选）</label>
            <div class="cron-presets" style="margin-top:0">
              <button type="button" class="preset-btn" :class="{ active: form.subscribe.includes('job.failed') }"
                @click="toggleSubscribe('job.failed')">任务执行失败</button>
              <button type="button" class="preset-btn" :class="{ active: form.subscribe.includes('task.overdue') }"
                @click="toggleSubscribe('task.overdue')">任务逾期</button>
            </div>
            <p class="form-hint">命中后与 cron 走同一条执行路径；逾期每天只唤醒一次，仍受打扰预算与静默时段约束。</p>
          </div>

          <!-- 邮件抄送：内联 token + 输入即下拉（Outlook 式），可录入外部邮箱联系人 -->
          <div class="form-row">
            <label>邮件抄送（可选，最多 10 人）</label>
            <CcTokenInput v-model="form.ccUserIds" :max="10" />
            <p class="form-hint">输入姓名 / 昵称 / 邮箱筛选，回车选中；目录里没有的邮箱可直接添加为「未激活」联系人（仅抄送，管理员可启用）。抄送人同时会收到一条站内信，只有开启邮件投递时才发邮件。</p>
          </div>

          <!-- 打扰预算：由 runner 强制，cron 触发时命中就整轮跳过（手动执行不受限） -->
          <div class="form-row form-row-cols">
            <div class="form-col">
              <label>静默时段</label>
              <div style="display:flex;align-items:center;gap:6px">
                <input v-model="form.quietStart" :disabled="!form.quietOn" class="form-input mono" style="width:76px" placeholder="23:00" />
                <span style="color:var(--text-muted)">–</span>
                <input v-model="form.quietEnd" :disabled="!form.quietOn" class="form-input mono" style="width:76px" placeholder="08:00" />
                <label class="switch-meta" style="cursor:pointer;display:flex;align-items:center;gap:5px;margin:0">
                  <input v-model="form.quietOn" type="checkbox" />
                  <span style="font-size:11px;color:var(--text-dim)">启用</span>
                </label>
              </div>
              <p class="form-hint">支持跨天（如 23:00–08:00）。</p>
            </div>
            <div class="form-col form-col-narrow">
              <label>每天最多执行次数</label>
              <input v-model.number="form.quotaPerDay" type="number" min="0" max="24" class="form-input" />
              <p class="form-hint">0 = 不限；到上限后当天剩余的 cron 直接跳过。</p>
            </div>
          </div>
          <div class="switch-row">
            <div class="switch-meta">
              <div class="switch-name">启用任务</div>
              <div class="switch-sub">增删改下一分钟生效，无需重启</div>
            </div>
            <label class="switch-ctl">
              <input type="checkbox" v-model="form.enabled" />
              <span class="switch-track"><span class="switch-thumb"></span></span>
            </label>
          </div>
        </div>
      </section>

      <!-- 编排流程图 + 节点 Inspector（运行视图；与详情页共用 PipelineBoard） -->
      <div v-if="activeRunId" class="pipe-main">
        <PipelineBoard v-model="form.definition" v-model:json="showJson" :steps="runSteps" @select="onInspect">
          <template #tools>
            <span v-if="streaming" class="pill cool"><span class="dot"></span>运行中</span>
            <span v-if="totalSteps" class="pill">{{ doneSteps }} / {{ totalSteps }} 步完成</span>
          </template>
        </PipelineBoard>

        <aside class="pipe-inspector">
          <div class="aijobs-card-title">节点详情</div>
          <template v-if="inspected">
            <div class="pi-head">
              <code>{{ inspected.step.id }}</code>
              <button class="pi-close" @click="onInspect(null)">×</button>
            </div>
            <div class="pi-row"><label>能力</label><code>{{ inspected.step.uses }}</code></div>
            <div class="pi-row"><label>依赖 needs</label><span>{{ needsText }}</span></div>
            <div class="pi-row"><label>条件 when</label><span>{{ inspected.step.when || 'on_success' }}</span></div>
            <div class="pi-row"><label>重试 retry</label><span>{{ inspected.step.retry || 0 }}</span></div>
            <div class="pi-row" v-if="inspected.result">
              <label>运行状态</label>
              <span class="pi-state" :class="inspected.result.status">{{ inspected.result.status }}</span>
            </div>
            <div class="pi-block">
              <label>参数 with</label>
              <pre>{{ pretty(inspected.step.with) }}</pre>
            </div>
            <div class="pi-block">
              <div class="pi-tabs">
                <button class="pi-tab" :class="{ on: piTab === 'output' }" @click="piTab = 'output'">
                  {{ inspectedOutputLabel }}
                </button>
                <button class="pi-tab" :class="{ on: piTab === 'log' }" @click="piTab = 'log'">
                  日志<span v-if="inspectedLog" class="pi-tab-mark"></span>
                </button>
                <button v-if="piTab === 'log' && inspectedLog" class="pi-copy" @click="copyLog">复制</button>
              </div>
              <pre v-if="piTab === 'output'">{{ inspectedOutput }}</pre>
              <pre v-else ref="logEl" class="pi-log" @scroll="onLogScroll">{{ inspectedLog || '（该步还没有日志）' }}</pre>
            </div>
          </template>
          <div v-else class="pi-empty">
            点击流程图中的节点查看定义与运行结果。
            <div class="pi-legend">
              <span><i class="lg tool"></i>AI 工具</span>
              <span><i class="lg api"></i>站内 API</span>
              <span><i class="lg llm"></i>LLM 生成</span>
            </div>
          </div>
        </aside>
      </div>

      <!-- 运行控制台：DAG 只管状态，日志按到达顺序合并展示（点节点可过滤，可折叠） -->
      <section v-if="activeRunId" class="pipe-console" :class="{ 'is-collapsed': consoleCollapsed }">
        <div class="pipe-console-head">
          <button class="pc-toggle" :title="consoleCollapsed ? '展开日志' : '收起日志'" @click="consoleCollapsed = !consoleCollapsed">
            {{ consoleCollapsed ? '▸' : '▾' }}
          </button>
          <button class="pc-title" @click="consoleCollapsed = !consoleCollapsed">运行日志</button>
          <span v-if="runStatus === 'running'" class="pc-status running">LIVE</span>
          <span v-else class="pc-status" :class="runStatus">{{ runStatus === 'done' ? '已完成' : runStatus === 'failed' ? '失败' : '' }}</span>
          <template v-if="!consoleCollapsed">
            <select v-if="logStepIds.length > 1" v-model="logFilter" class="pc-filter">
              <option value="">全部步骤</option>
              <option v-for="id in logStepIds" :key="id" :value="id">{{ id }}</option>
            </select>
            <button v-if="inspected" class="pc-btn" @click="logFilter = inspected.step.id">只看 {{ inspected.step.id }}</button>
          </template>
          <button class="pc-btn" :disabled="!logBlocks.length" @click="copyRunLog">复制</button>
        </div>
        <div v-show="!consoleCollapsed" ref="consoleEl" class="pipe-console-body" @scroll="onConsoleScroll">
          <div v-for="(b, i) in logBlocks" :key="`${b.step}-${i}`" class="pc-block">
            <div class="pc-step">{{ b.step }}</div>
            <pre>{{ b.text }}</pre>
          </div>
          <div v-if="!logBlocks.length" class="pc-empty">
            {{ runStatus === 'running' ? '等待日志…' : '（本次运行没有日志）' }}
          </div>
        </div>
      </section>

      <!-- 原型 14 右栏：Next run / 执行记录 / 结果投递 -->
      <aside class="job-side">
        <section class="aijobs-card next-card">
          <div class="aijobs-card-head"><span class="aijobs-card-title">Next run</span></div>
          <div class="next-body">
            <div class="next-time">{{ nextRunLabel }}</div>
            <div class="next-sub">{{ selectedJob?.cronExpr || form.cronExpr || '—' }} · {{ form.enabled ? '已启用 · 按 cron 调度' : '已停用' }} · 最近 {{ selectedJob?.lastRunAt || '尚无执行' }}</div>
          </div>
        </section>
        <section v-if="typeof selected === 'number'" class="aijobs-card runs-card">
          <div class="aijobs-card-head">
            <span class="aijobs-card-title">执行记录</span>
            <div class="ach-actions">
              <button v-if="runs.length > RUNS_PREVIEW" class="aijobs-card-refresh" @click="runsAll = !runsAll">{{ runsAll ? '收起' : '查看全部' }}</button>
              <button class="aijobs-card-refresh" @click="loadRuns(selected)">{{ runsLoading ? '刷新中…' : '刷新' }}</button>
            </div>
          </div>
          <div class="aijobs-card-body">
            <div v-if="!runs.length && !runsLoading" class="aijob-runs-empty">还没有执行记录<br /><span>到点触发后这里会显示每次的运行结果</span></div>
            <div v-for="(r, i) in visibleRuns" :key="r.id" class="aijob-run" :class="{ 'is-err': r.status !== 'ok' && r.status !== 'running' }">
              <button class="aijob-run-head" @click="toggleRun(i)">
                <span class="aijob-run-status" :class="r.status === 'ok' ? 'ok' : r.status === 'running' ? 'running' : 'err'">
                  {{ r.status === 'ok' ? '✓' : r.status === 'running' ? '…' : '✕' }}
                </span>
                <span class="aijob-run-time">{{ r.ranAt }}</span>
                <span v-if="r.status === 'running'" class="aijob-run-live">运行中</span>
                <span v-if="r.targetType" class="aijob-run-type">{{ r.targetType }}</span>
                <span
                  v-if="r.pipelineRunId"
                  class="aijob-run-open"
                  :title="activeRunId === r.pipelineRunId ? '关闭运行视图' : r.status === 'running' ? '跟随本次运行' : '查看运行日志'"
                  @click.stop="activeRunId === r.pipelineRunId ? clearRun() : viewRun(r.pipelineRunId!)"
                >{{ activeRunId === r.pipelineRunId ? '关闭运行视图' : r.status === 'running' ? '跟随本次运行 ↗' : '查看运行 ↗' }}</span>
                <span class="aijob-run-toggle">{{ runsOpen.has(i) ? '收起' : '查看输出' }}</span>
              </button>
              <div v-show="runsOpen.has(i)" class="aijob-run-detail">
                <div v-if="r.errMsg" class="aijob-run-error">{{ r.errMsg }}</div>
                <ul v-if="runStepList(r).length" class="aijob-run-steps">
                  <li v-for="s in runStepList(r)" :key="s.id" :class="{ 'is-fail': s.status === 'failed' }">
                    <span class="s-id">{{ s.id }}</span>
                    <span class="s-uses">{{ s.uses }}</span>
                    <span class="s-status">{{ s.status }}</span>
                    <span v-if="s.durationMs" class="s-dur">{{ formatDuration(s.durationMs) }}</span>
                    <span v-if="s.error" class="s-err">{{ s.error }}</span>
                  </li>
                </ul>
                <pre class="aijob-run-output">{{ r.output || (r.status === 'running' ? '运行中…（点行上的「跟随本次运行」看实时日志）' : '（无输出）') }}</pre>
              </div>
            </div>
          </div>
        </section>
        <section class="aijobs-card delivery-card">
          <div class="aijobs-card-head"><span class="aijobs-card-title">结果投递</span></div>
          <div class="delivery-body">
            <div class="delivery-tags">
              <span class="pill ok">站内信 ✓</span>
              <span class="pill" :class="emailNotifyOn || hasSendEmailStep ? 'ok' : ''">邮件 {{ emailNotifyOn || hasSendEmailStep ? '✓' : '✗' }}</span>
              <span class="pill cool">target: {{ selectedJob?.targetType || 'ai' }}</span>
              <span v-for="w in writeChips" :key="w" class="delivery-chip">{{ w }}</span>
              <span v-if="!writeChips.length" class="delivery-chip muted">no-write</span>
            </div>
            <div class="delivery-hint">
              <template v-if="hasSendEmailStep">流程已定义 <code>tool/send_email</code> 步骤，执行到该步时发邮件。</template>
              <template v-else-if="emailNotifyOn">已开启邮件投递：执行结束后额外发一封邮件。</template>
              <template v-else>默认只投站内信；需要邮件请开启，或在流程里加 <code>tool/send_email</code> 步骤。</template>
            </div>
            <div class="delivery-hint">失败自动重试 {{ form.retry }} 次 · 仅无写操作步骤生效</div>
            <button v-if="typeof selected === 'number'" class="delivery-toggle" @click="toggleEmailNotify">
              {{ emailNotifyOn ? '关闭邮件投递' : '开启邮件投递' }}
            </button>
          </div>
        </section>
      </aside>
    </div>
  </template>
</div>
</template>

<style scoped>
/* 抄送选人：复用 cron 预设按钮的视觉，多一个「无邮箱」禁用态 */
.cc-picker { display: flex; flex-wrap: wrap; gap: 6px; }
.cc-picker .preset-btn.disabled { opacity: .45; cursor: not-allowed; text-decoration: line-through; }
/* 观察任务引导卡：只在「一个观察任务都没有」时出现，可忽略一次 */
.observer-hint {
  display: flex; align-items: center; gap: 12px;
  /* 与 .jobs-layout 的左右留白对齐；下方留白由 jobs-layout 的 padding-top 提供 */
  margin: 14px var(--dw-page-x) 0; padding: 12px 14px;
  border: 1px solid rgba(124, 92, 255, .22);
  border-radius: 12px;
  background: linear-gradient(120deg, rgba(124, 92, 255, .08), rgba(34, 211, 238, .06));
}
.observer-hint .oh-icon {
  width: 30px; height: 30px; flex: none; border-radius: 9px;
  display: grid; place-items: center;
  background: rgba(124, 92, 255, .14); color: var(--dw-accent-text);
}
.observer-hint .oh-icon svg { width: 16px; height: 16px; }
.observer-hint .oh-text { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: 2px; }
.observer-hint .oh-text b { font-size: 12px; color: var(--dw-text); }
.observer-hint .oh-text span { font-size: 11px; line-height: 1.6; color: var(--dw-mute); }
@media (max-width: 900px) {
  .observer-hint { flex-wrap: wrap; margin: 10px 12px 0; }
  .observer-hint .oh-text { flex-basis: 100%; }
}

/* 主区域骨架（padding / flex 列）由 styles/desktop.css 的 .d-shell .aijobs-page 统一提供 */
/* 子项禁止收缩：flex 列默认 shrink=1 会把卡片压扁并裁掉内容，
   超出高度应由外层滚动，而不是压缩单个区块 */
.aijobs-scroll { flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column; gap: 14px; padding-bottom: 24px; }
.aijobs-scroll > * { flex-shrink: 0; }

/* 卡片容器 */
.aijobs-card {
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--bg);
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}
.aijobs-card-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 10px 16px; border-bottom: 1px solid var(--border);
  background: var(--code-bg);
}
.aijobs-card-title {
  font-size: 11px; font-weight: 600; letter-spacing: .8px;
  color: var(--text-dim); text-transform: uppercase;
}
.aijobs-global-tag { font-size: 10px; color: var(--accent); }
.ach-left { display: flex; align-items: center; gap: 8px; min-width: 0; }
.ach-actions { display: flex; align-items: center; gap: 2px; }
.aijobs-card-refresh {
  border: none; background: none; color: var(--text-dim); font-size: 11px;
  cursor: pointer; padding: 2px 6px; border-radius: 4px;
}
.aijobs-card-refresh:hover { color: var(--accent); }

/* 顶部操作组（标题/说明在 PageTopbar 里） */
.aijobs-head-actions { display: flex; gap: 6px; flex-shrink: 0; }
.aijobs-empty {
  padding: 60px 20px; text-align: center; color: var(--text-dim); font-size: 14px;
  border: 1px dashed var(--border); border-radius: 12px;
}
.aijobs-empty-icon { font-size: 32px; margin-bottom: 12px; }
.aijobs-empty-sub { font-size: 12px; color: var(--text-muted); }

/* 左栏表单 */
.aijob-form { padding: 16px; display: flex; flex-direction: column; gap: 14px; }
.form-row label { display: block; font-size: 11px; color: var(--text-dim); margin-bottom: 5px; font-weight: 600; letter-spacing: .3px; }
/* .form-input 外观由 styles/desktop.css 的 .d-shell .form-input 统一提供，
   这里只保留本页特有的宽度约束与 Definition 编辑面高度 */
.aijob-form .form-input { width: 100%; }
.cron-presets { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; }
.preset-btn {
  border: 1px solid var(--border); background: none; border-radius: 8px;
  font-size: 11px; color: var(--text-dim); padding: 3px 10px; cursor: pointer;
}
.preset-btn.active, .preset-btn:hover { color: var(--accent); border-color: var(--accent); }
.form-hint { font-size: 11px; color: var(--text-muted); margin: 6px 0 0; line-height: 1.5; }
/* 授权 / 重试两列并排（原型 14 屏 .fld-row） */
.form-row-cols { display: grid; grid-template-columns: minmax(0, 1fr) 200px; gap: 16px; align-items: start; }
.form-col { min-width: 0; }
/* 启用任务开关行（原型 14 屏 .switch-row） */
.switch-row {
  display: flex; align-items: center; justify-content: space-between; gap: 16px;
  padding-top: 12px; border-top: 1px solid var(--border);
}
.switch-name { font-size: 13px; font-weight: 600; color: var(--text); }
.switch-sub { font-size: 11px; color: var(--text-muted); margin-top: 3px; }
.switch-ctl { position: relative; flex-shrink: 0; cursor: pointer; }
.switch-ctl input { position: absolute; opacity: 0; pointer-events: none; }
.switch-track {
  display: block; position: relative; width: 40px; height: 22px;
  border-radius: 999px; background: var(--border); transition: background .15s;
}
.switch-thumb {
  position: absolute; top: 2px; left: 2px; width: 18px; height: 18px; border-radius: 50%;
  background: #fff; box-shadow: 0 1px 2px rgba(0, 0, 0, .25); transition: transform .15s;
}
.switch-ctl input:checked + .switch-track { background: var(--accent); }
.switch-ctl input:checked + .switch-track .switch-thumb { transform: translateX(18px); }
/* 结果投递：邮件开关（docs/08，默认只投站内信） */
.delivery-toggle {
  margin-top: 10px; width: 100%; padding: 6px 0; border-radius: 8px;
  border: 1px solid var(--border); background: none; color: var(--text-dim);
  font-size: 11px; cursor: pointer;
}
.delivery-toggle:hover { color: var(--accent); border-color: var(--accent); }

/* 执行记录 */
.aijobs-card-body { padding: 12px; }
.aijob-runs-empty {
  font-size: 12px; color: var(--text-dim); padding: 40px 0; text-align: center; line-height: 1.8;
}
.aijob-runs-empty span { font-size: 11px; color: var(--text-muted); }
.aijob-run { border: 1px solid var(--border); border-radius: 8px; margin-bottom: 6px; overflow: hidden; background: var(--bg); }
.aijob-run.is-err { border-color: rgba(220, 80, 80, .4); }
.aijob-run-head {
  display: flex; align-items: center; gap: 10px; width: 100%;
  border: none; background: none; padding: 8px 12px; cursor: pointer;
  font-size: 12px; color: var(--text);
}
.aijob-run-head:hover { background: var(--code-bg); }
.aijob-run-status { width: 16px; height: 16px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 10px; color: #fff; flex-shrink: 0; }
.aijob-run-status.ok { background: var(--dw-ok); }
.aijob-run-status.err { background: var(--dw-err); }
.aijob-run-time { font-family: var(--mono, monospace); flex: 1; text-align: left; }
.aijob-run-toggle { color: var(--text-dim); font-size: 11px; flex-shrink: 0; }
/* 行上直出的运行入口（原型 14 屏）：不必展开记录即可跟随/查看运行 */
.aijob-run-open { color: var(--accent); font-size: 11px; flex-shrink: 0; cursor: pointer; }
.aijob-run-open:hover { text-decoration: underline; }
.aijob-run-output {
  margin: 0; padding: 10px 12px; border-top: 1px solid var(--border);
  font-family: var(--mono, monospace); font-size: 12px; line-height: 1.6;
  max-height: 260px; overflow: auto; white-space: pre-wrap; word-break: break-word;
  background: var(--code-bg);
}
.target-inline { display: flex; gap: 8px; }
.target-inline .form-input { min-width: 0; }
.aijob-run-type {
  font-size: 10px; color: var(--text-muted); border: 1px solid var(--border);
  border-radius: 8px; padding: 0 6px; flex-shrink: 0;
}
.aijob-run-detail { border-top: 1px solid var(--border); }
.aijob-run-detail .aijob-run-output { border-top: none; }
.aijob-run-error { padding: 8px 12px; font-size: 12px; color: var(--dw-err); background: rgba(255, 77, 157, .08); border-bottom: 1px solid var(--border); white-space: pre-wrap; word-break: break-word; }
.aijob-run-steps { list-style: none; margin: 0; padding: 8px 12px; border-bottom: 1px solid var(--border); display: flex; flex-direction: column; gap: 4px; }
.aijob-run-steps li { display: block; font-size: 12px; }
.aijob-run-steps .s-head { display: flex; gap: 8px; align-items: baseline; flex-wrap: wrap; }
.aijob-run-steps .s-id { font-weight: 600; }
.aijob-run-steps .s-status { color: var(--dw-ok); }
.aijob-run-steps li.is-fail .s-status { color: var(--dw-err); }
.aijob-run-steps .s-uses, .aijob-run-steps .s-dur { color: var(--text-muted, #888); }
.aijob-run-steps .s-err { color: var(--dw-err); word-break: break-word; }
.aijob-run-steps .s-detail { margin-top: 4px; }
.aijob-run-steps .s-detail summary { cursor: pointer; color: var(--text-muted, #888); }
.aijob-run-steps .s-detail pre { margin: 4px 0 8px; padding: 8px; background: var(--bg-soft, #f6f8fa); border-radius: 4px; white-space: pre-wrap; word-break: break-word; max-height: 320px; overflow: auto; }

/* 流程图 + Inspector：默认上下堆叠，只有足够宽的主区域才并排。
   侧栏 + activity bar 会吃掉 ~290px，视口宽度不能代表这里可用宽度。 */
.pipe-main { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; }
@media (min-width: 1700px) { .pipe-main { grid-template-columns: minmax(0, 1fr) 280px; } }

/* 运行控制台：与流程图同宽，日志按步骤分块、按到达顺序排列 */
.pipe-console {
  border: 1px solid var(--border); border-radius: 12px; background: var(--bg);
  display: flex; flex-direction: column; overflow: hidden;
}
.pipe-console-head {
  display: flex; align-items: center; gap: 8px; padding: 8px 12px;
  border-bottom: 1px solid var(--border); background: var(--code-bg);
}
.pc-toggle {
  border: none; background: none; color: var(--text-dim); font-size: 11px;
  cursor: pointer; padding: 0 2px; line-height: 1;
}
.pc-title {
  border: none; background: none; padding: 0; cursor: pointer;
  font-size: 11px; font-weight: 600; letter-spacing: .8px;
  color: var(--text-dim); text-transform: uppercase;
}
.pc-toggle:hover, .pc-title:hover { color: var(--accent); }
.pipe-console.is-collapsed .pipe-console-head { border-bottom: none; }
.pc-status {
  margin-right: auto; font-size: 10px; padding: 1px 7px; border-radius: 8px;
  border: 1px solid var(--border); color: var(--text-dim);
}
.pc-status.running { color: var(--accent); border-color: var(--accent); }
.pc-status.done { color: var(--dw-ok); }
.pc-status.failed { color: var(--dw-err); }
.pc-filter {
  font-size: 11px; border: 1px solid var(--border); border-radius: 8px;
  background: var(--bg); color: var(--text); padding: 2px 6px;
}
.pc-btn {
  border: 1px solid var(--border); background: var(--bg); color: var(--text-dim);
  border-radius: 8px; padding: 2px 8px; font-size: 11px; cursor: pointer; white-space: nowrap;
}
.pc-btn:hover:not(:disabled) { color: var(--accent); border-color: var(--accent); }
.pc-btn:disabled { opacity: 0.5; cursor: default; }
.pipe-console-body { height: 240px; overflow: auto; background: var(--code-bg); padding: 8px 12px; }
.pc-block + .pc-block { margin-top: 6px; }
.pc-step { font-family: var(--mono, monospace); font-size: 10px; color: var(--text-dim); margin-bottom: 2px; }
.pc-block pre {
  margin: 0; font-family: var(--mono, monospace); font-size: 11px; line-height: 1.55;
  white-space: pre-wrap; word-break: break-word; color: var(--text);
}
.pc-empty { font-size: 11px; color: var(--text-dim); padding: 6px 0; }

.pipe-inspector {
  border: 1px solid var(--border); border-radius: 12px; background: var(--bg);
  padding: 12px 14px;
}
.pi-head { display: flex; align-items: center; gap: 8px; margin: 10px 0 12px; }
.pi-head code { font-size: 14px; font-weight: 650; color: var(--text); }
.pi-close { margin-left: auto; border: none; background: none; color: var(--text-dim); font-size: 18px; cursor: pointer; line-height: 1; }
.pi-row { display: flex; align-items: baseline; gap: 8px; margin-bottom: 8px; font-size: 12px; }
.pi-row label, .pi-block label { color: var(--text-dim); font-size: 10px; min-width: 66px; }
.pi-row code, .pi-row span { color: var(--text); word-break: break-all; }
.pi-state { font-size: 10px; padding: 1px 7px; border-radius: 8px; border: 1px solid var(--border); }
.pi-state.ok { color: var(--dw-ok); }
.pi-state.failed { color: var(--dw-err); }
.pi-block { margin-top: 10px; }
.pi-block label { display: block; margin-bottom: 4px; }
.pi-block pre {
  margin: 0; padding: 8px; border-radius: 8px; background: var(--code-bg);
  font-size: 10px; white-space: pre-wrap; word-break: break-all; max-height: 160px; overflow: auto;
}
/* 输出 / 日志切换：标签贴在代码块顶部，日志块单独给墨色等宽样式 */
.pi-tabs { display: flex; align-items: center; gap: 4px; margin-bottom: 6px; }
.pi-tab {
  border: 1px solid var(--border); background: none; color: var(--text-dim);
  font-size: 10px; padding: 2px 8px; border-radius: 8px; cursor: pointer;
}
.pi-tab.on { color: var(--text); border-color: var(--text-dim); }
.pi-tab-mark { display: inline-block; width: 4px; height: 4px; margin-left: 4px; border-radius: 50%; background: #10a37f; vertical-align: middle; }
.pi-copy { margin-left: auto; border: none; background: none; color: var(--text-dim); font-size: 10px; cursor: pointer; }
.pi-copy:hover { color: var(--text); }
.pi-block pre.pi-log { max-height: 240px; font-size: 10px; line-height: 1.6; white-space: pre-wrap; }
.pi-empty { font-size: 12px; color: var(--text-dim); line-height: 1.8; margin-top: 16px; }
.pi-legend { display: flex; flex-direction: column; gap: 6px; margin-top: 16px; font-size: 11px; }
.pi-legend span { display: flex; align-items: center; gap: 6px; }
.lg { width: 4px; height: 12px; border-radius: 2px; display: inline-block; }
.lg.tool { background: #3b82f6; }
.lg.api { background: #8b5cf6; }
.lg.llm { background: #10a37f; }
</style>
