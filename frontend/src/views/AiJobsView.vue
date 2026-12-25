<script setup lang="ts">
// AI 定时任务主区域：未选中时是任务列表，?id= 进详情编辑 + 执行历史。
// 任务列表同样在侧栏（AiJobsSidebar），选中经 route query ?id= 同步。
// 表单校验/提交体、执行记录分别在 composables/useAIJobForm、useJobRuns；
// 运行视图是独立证据页 /runs/:id（components/pipeline/PipelineRunView），本文件只负责跳转。
import { ref, computed, watch, onMounted, onUnmounted, onBeforeUnmount, onActivated, onDeactivated, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { setPetFocus, clearPetFocusIfModule } from '../composables/usePetFocus'
import {
  listAIJobs, createAIJob, updateAIJob, deleteAIJob, runAIJob, listAIJobRuns,
  type AIJob, type AIJobRun,
} from '../api/aiJobs'
import CcTokenInput from '../components/ui/CcTokenInput.vue'
import { runPipeline, type PipelineStepResult } from '../api/pipelines'
import { showToast, errMsg, formatDuration } from '../lib/common'
import { cronNextLabel } from '../lib/cronNext'
import { JOB_TEMPLATES, useAIJobForm, emptyAIJobForm, CRON_PRESETS } from '../composables/useAIJobForm'
import { aiJobsQuery, aiJobsPreviewId } from '../composables/useAiJobsUi'
import { useJobRuns } from '../composables/useJobRuns'
import PipelineBoard from '../components/pipeline/PipelineBoard.vue'
import PipelineStepEditor from '../components/pipeline/PipelineStepEditor.vue'
import PipelineJsonDialog from '../components/pipeline/PipelineJsonDialog.vue'
import PipelineSimDialog from '../components/pipeline/PipelineSimDialog.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import Button from '../components/ui/Button.vue'
import Tag from '../components/ui/Tag.vue'
import Segmented from '../components/ui/Segmented.vue'
import {
  collectDefinitionIssues, moveStep, parseDefinition, removeStep,
  serializeDefinition, STEP_ID_RE, stepsOf, upsertStep, type RawStep,
} from '../lib/pipelineDefinition'
import {
  simulate, simLayers, simOutcomeToRun, addLocalSimRun, weekdayOf,
  type SimOutcome, type SimStepResult,
} from '../lib/pipelineSimulator'
import { confirmAction } from '../lib/confirm'

const route = useRoute()
const router = useRouter()

const jobs = ref<AIJob[]>([])
const saving = ref(false)
// 保存期提示（结构合法但形态可疑，不阻断保存）：随保存结果返回，切换任务时清空
const formWarnings = ref<string[]>([])
// 列表搜索：与侧栏筛选框共享（双向联动）
const jobQuery = aiJobsQuery

// 列表视图：当前预览选中的任务 id（与侧栏共享同一高亮）
const hoverJobId = computed<number | null>({
  get: () => aiJobsPreviewId.value,
  set: (v) => { aiJobsPreviewId.value = v },
})
const hoverRuns = ref<AIJobRun[]>([])

// 列表视图选中的任务对象 + 最近一次运行
const hoverJob = computed(() => jobs.value.find(j => j.id === hoverJobId.value) || jobs.value[0] || null)
const latestRun = computed(() => hoverRuns.value[0] || null)

// 最近一次运行的归档步骤：run-panel 的进度统计与 timeline 共用一份解析
const lastSteps = computed(() => {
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

// run-panel timeline：取最近一次运行
const timelineItems = computed(() => lastSteps.value.map(s => ({
  ...s,
  dot: s.status === 'failed' ? 'err' : s.status === 'running' ? 'run' : 'ok',
})))

// 加载某个任务的执行记录（用于 run-panel）
async function loadHoverRuns(id: number) {
  try {
    const data = await listAIJobRuns(id, 10)
    hoverRuns.value = data?.runs || []
  } catch { hoverRuns.value = [] }
}

// 列表行点击：高亮选中（不跳转详情）；运行记录由共享预览 id 的 watch 统一加载
function selectJobRow(j: AIJob) {
  hoverJobId.value = j.id
}
// 侧栏与主表共用同一预览 id：任何入口（行点击 / 侧栏点击）变化都重新加载执行记录
watch(aiJobsPreviewId, (id) => {
  if (selected.value === null && id != null) loadHoverRuns(id)
})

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

// 页面被 KeepAlive 缓存：仅在激活期间上报焦点；以路由 ?id=（详情权威）为准，失活时清空
const petFocusActive = ref(false)
function applyJobPetFocus(): void {
  // KeepAlive 失活 hook 在 post-flush 执行，watcher 先于它触发；同步校验当前路由确实在 /jobs
  if (!petFocusActive.value || route.path !== '/jobs') return
  const sel = selected.value
  if (typeof sel === 'number' && sel > 0) setPetFocus({ module: 'jobs', objectType: 'job', objectId: String(sel), mode: 'view' })
  else setPetFocus({ module: 'jobs', objectType: 'none', objectId: '', mode: 'view' })
}
watch(selected, applyJobPetFocus)
onActivated(() => { petFocusActive.value = true; applyJobPetFocus() })
onDeactivated(() => { petFocusActive.value = false; clearPetFocusIfModule('jobs') })
onUnmounted(() => { clearPetFocusIfModule('jobs') })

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

// 运行视图 = 一次运行的独立证据页（/runs/:id，见 docs/10）：本页只负责跳过去。
// 曾经把 DAG 状态、Inspector、日志副本都维护在这里，导致收件箱 / 审计 / 邮件
// 这些外部入口无法指向「同一次运行」——证据不可寻址，才会出现环境断层。
const running = ref(false)

/** 打开一次运行：常规新开；进入任务页自动跟随运行中的那次时改用 replace，避免返回时来回跳 */
function openRun(runId: string, replace = false) {
  const target = { path: `/runs/${runId}` }
  if (replace) router.replace(target)
  else router.push(target)
}

async function runNow() {
  // 已存任务：走 job_runs 记录的执行路径，触发后直接进入运行视图跟随
  if (typeof selected.value === 'number') {
    running.value = true
    try {
      await runAIJob(selected.value)
      showToast('已触发，正在跟随本次运行')
      await loadRuns(selected.value)
      // job_runs 已拿到 pipelineRunId：直接进运行页，运行中的那次由它自己订阅 SSE
      const live = runs.value.find(r => r.status === 'running' && r.pipelineRunId)
      if (live?.pipelineRunId) openRun(live.pipelineRunId)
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
    // 本次运行没有 job_runs 记录，按 runId 直接进运行页（未写入时由页面自己重试）
    openRun(data.runId)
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
    // 自动选中第一个任务（或原选中已不存在时回退），驱动右栏
    const cur = hoverJobId.value
    if (jobs.value.length && (cur == null || !jobs.value.some(j => j.id === cur))) {
      hoverJobId.value = jobs.value[0].id
      if (cur != null) loadHoverRuns(jobs.value[0].id) // cur==null 时由 watch(aiJobsPreviewId) 触发
    } else if (cur != null) {
      loadHoverRuns(cur)
    }
  } catch { /* 静默 */ }
}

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
  const def = parseDefinition(form.value.definition)
  if (!def) {
    showToast('Definition 不是合法 JSON')
    return
  }
  const di = collectDefinitionIssues(def, form.value.allowWrite)
  if (di.errors.length) {
    rightTab.value = 'inspector'
    issuesDialogOpen.value = true
    showToast('结构校验未通过：' + di.errors[0].message)
    return
  }
  saving.value = true
  try {
    const body = buildBody()
    if (selected.value === 'new') {
      const data = await createAIJob(body)
      formWarnings.value = data.warnings || []
      savedSnapshot.value = formSnapshot()
      showToast(formWarnings.value.length ? `已创建，${formWarnings.value.length} 条建议待检查` : '已创建，下一分钟生效')
      await loadJobs()
      router.replace({ query: { id: String(data.id) } })
    } else if (typeof selected.value === 'number') {
      const data = await updateAIJob(selected.value, body)
      formWarnings.value = data.warnings || []
      savedSnapshot.value = formSnapshot()
      showToast(formWarnings.value.length ? `已更新，${formWarnings.value.length} 条建议待检查` : '已更新')
      await loadJobs()
    }
    notifyChanged()
  } catch (e: any) {
    showToast('保存失败：' + (errMsg(e, '')))
  } finally {
    saving.value = false
  }
}

// 工作台里「停用 / 启用」改草稿（保存后生效），与启用任务开关一致
function toggle() {
  if (!selectedJob.value) return
  form.value.enabled = !form.value.enabled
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


function jobStatusText(j: AIJob): string {
  if (j.lastStatus === 'running') return '运行中'
  if (j.lastStatus === 'ok') return '✓ 成功'
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return '✕ 失败'
  return '未执行'
}
function jobStatusTone(j: AIJob): 'ok' | 'err' | 'neutral' {
  if (j.lastStatus === 'running') return 'ok'
  if (j.lastStatus === 'ok') return 'ok'
  if (j.lastStatus === 'failed' || j.lastStatus?.startsWith('error')) return 'err'
  return 'neutral'
}

const filteredJobs = computed(() => {
  const q = jobQuery.value.trim().toLowerCase()
  if (!q) return jobs.value
  return jobs.value.filter(j =>
    j.name.toLowerCase().includes(q)
    || (j.prompt || '').toLowerCase().includes(q)
    || j.cronExpr.toLowerCase().includes(q)
  )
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

/* ===================== 任务列表页（按最新原型 1:1） ===================== */
type ListFilter = 'all' | 'on' | 'off'
const listFilter = ref<ListFilter>('all')
const listRightTab = ref<'runs' | 'overview'>('runs')
const togglingId = ref<number | null>(null)

const listCounts = computed(() => {
  const all = jobs.value.length
  const on = jobs.value.filter(j => j.enabled).length
  return { all, allOn: on, off: all - on }
})
const listFilterOptions = computed(() => [
  { label: '全部', value: 'all', badge: listCounts.value.all },
  { label: '已启用', value: 'on', badge: listCounts.value.allOn },
  { label: '已停用', value: 'off', badge: listCounts.value.off },
])
function onListFilterSeg(v: string | number) {
  listFilter.value = String(v) as ListFilter
}
const listJobs = computed(() => filteredJobs.value.filter(j => {
  if (listFilter.value === 'on' && !j.enabled) return false
  if (listFilter.value === 'off' && j.enabled) return false
  return true
}))

function openNewJob() {
  router.push({ query: { id: 'new' } })
}
function stepStatusWord(status: string): string {
  if (status === 'ok') return '成功'
  if (status === 'skipped') return '跳过'
  if (status === 'failed') return '失败'
  if (status === 'running') return '运行中'
  return status || '—'
}
const listResultMark = computed(() => {
  const r = latestRun.value
  if (!r) return '—'
  if (r.status === 'ok') return '✓'
  if (r.status === 'running') return '—'
  return '✕'
})
// 概览里邮件投递标记：任务 notify.email 或流程里含 tool/send_email
const listHoverHasSendEmail = computed(() => {
  const j = hoverJob.value
  if (!j) return false
  const steps = (j.target as any)?.definition?.steps
  return Array.isArray(steps) && steps.some((st: any) => st?.uses === 'tool/send_email')
})

async function toggleJobEnabled(j: AIJob) {
  if (togglingId.value !== null) return
  togglingId.value = j.id
  const next = !j.enabled
  try {
    await updateAIJob(j.id, {
      name: j.name,
      cronExpr: j.cronExpr,
      prompt: j.prompt,
      enabled: next,
      target: j.target,
      allowWrite: j.allowWrite,
      retry: j.retry,
      notify: j.notify,
      context: j.context,
    })
    j.enabled = next
    showToast(next ? `已启用「${j.name}」` : `已停用「${j.name}」`)
    await loadJobs()
    notifyChanged()
  } catch (e: any) {
    showToast('操作失败：' + errMsg(e, ''))
  } finally {
    togglingId.value = null
  }
}
function openListRun(r: AIJobRun) {
  if (r.pipelineRunId) {
    router.push({ path: '/runs', query: { run: r.pipelineRunId } })
    return
  }
  if (hoverJob.value) openJobDetail(hoverJob.value.id)
}

/* ===================== 编排工作台（按最新原型 1:1） ===================== */
type RightTab = 'inspector' | 'task' | 'run'
const rightTab = ref<RightTab>('inspector')
const selectedStepId = ref('')
const selectedEdge = ref<{ from: string; to: string; gate: boolean } | null>(null)
const editorKey = ref(0)
const panelBody = ref<HTMLElement | null>(null)
const issuesDialogOpen = ref(false)
const jsonOpen = ref(false)
const simDialogOpen = ref(false)

const savedSnapshot = ref('')
const undoStack = ref<string[]>([])
let lastUndoAt = 0
let suppressUndo = false
function formSnapshot(): string { return JSON.stringify(form.value) }
const dirty = computed(() => formSnapshot() !== savedSnapshot.value)
const canUndo = computed(() => undoStack.value.length > 0)

const parsedDef = computed(() => parseDefinition(form.value.definition))
const stepList = computed<RawStep[]>(() => stepsOf(parsedDef.value))
const issues = computed(() => {
  const def = parsedDef.value
  if (!def) return { errors: [{ stepId: '', message: 'Definition 不是合法 JSON' }], warnings: [] as { stepId: string; message: string }[] }
  return collectDefinitionIssues(def, form.value.allowWrite)
})
const errorCount = computed(() => issues.value.errors.length)
const warnCount = computed(() => issues.value.warnings.length)
const allIssues = computed(() => [
  ...issues.value.errors.map(x => ({ ...x, kind: 'err' as const })),
  ...issues.value.warnings.map(x => ({ ...x, kind: 'warn' as const })),
])
const selectedStepData = computed<RawStep | null>(() => {
  if (!selectedStepId.value) return null
  return stepList.value.find(s => String(s.id) === selectedStepId.value) || null
})
const selectedIndex = computed(() => stepList.value.findIndex(s => String(s.id) === selectedStepId.value))
const edgeKey = computed(() => (selectedEdge.value ? `${selectedEdge.value.from}|${selectedEdge.value.to}` : ''))
const edgeTargetStep = computed<RawStep | null>(() => {
  const e = selectedEdge.value
  if (!e) return null
  return stepList.value.find(s => String(s.id) === e.to) || null
})
const edgeImplicit = computed(() => {
  const t = edgeTargetStep.value
  return !!t && !Array.isArray(t.needs)
})

// ---- 模拟运行 ----
interface SimState {
  date: string
  weekday: string
  order: number[]
  full: SimOutcome
  results: Record<string, SimStepResult>
  running: boolean
  token: number
}
const sim = ref<SimState | null>(null)
let simToken = 0
let unmounted = false
const sleep = (ms: number) => new Promise<void>(res => setTimeout(res, ms))

function stepResultOf(id: string, uses: string, r: SimStepResult): PipelineStepResult {
  const out: PipelineStepResult = { id, uses, status: r.status }
  if (r.status === 'failed') out.error = r.reason || '步骤执行失败'
  if (r.status === 'skipped') {
    out.skipReason = r.reason || ''
    out.skippedBy = /^when/i.test(r.reason || '') ? 'when' : (/^if/i.test(r.reason || '') ? 'if' : 'upstream')
  }
  out.output = r.output
  out.durationMs = r.ms
  if (r.log.length) out.log = r.log.join('\n')
  return out
}
const simResults = computed<PipelineStepResult[] | undefined>(() => {
  if (!sim.value) return undefined
  const out: PipelineStepResult[] = []
  for (const st of stepList.value) {
    const r = sim.value.results[String(st.id)]
    if (!r) continue
    out.push(stepResultOf(String(st.id), String(st.uses || ''), r))
  }
  return out
})
const simRunning = computed(() => !!sim.value?.running)
const simActive = computed(() => !!sim.value)
const simDone = computed(() => (sim.value ? Object.keys(sim.value.results).length : 0))
const simTotal = computed(() => sim.value?.order.length || 0)
const simCounts = computed(() => {
  const c = { ok: 0, skipped: 0, failed: 0 }
  for (const r of Object.values(sim.value?.results || {})) c[r.status]++
  return c
})
function exitSim() {
  sim.value = null
  simToken++
}
async function startSimulation(dateStr: string) {
  if (issues.value.errors.length) {
    simDialogOpen.value = false
    rightTab.value = 'inspector'
    issuesDialogOpen.value = true
    showToast('结构校验未通过，先修正错误再模拟')
    return
  }
  const def = parsedDef.value
  if (!def) return
  const full = simulate(def, dateStr, form.value.allowWrite)
  const token = ++simToken
  const layers = simLayers(stepList.value)
  sim.value = { date: dateStr, weekday: weekdayOf(dateStr), order: full.order, full, results: {}, running: true, token }
  simDialogOpen.value = false
  selectedEdge.value = null
  for (const layer of layers) {
    if (unmounted || !sim.value || sim.value.token !== token) return
    for (const id of layer) {
      if (unmounted || !sim.value || sim.value.token !== token) return
      const r = sim.value.full.results[id]
      if (r) sim.value.results[id] = r
      await sleep(120)
    }
    await sleep(200)
  }
  if (unmounted || !sim.value || sim.value.token !== token) return
  sim.value.running = false
  const c = simCounts.value
  showToast(`模拟完成（${dateStr} ${weekdayOf(dateStr)}）：成功 ${c.ok} · 跳过 ${c.skipped} · 失败 ${c.failed}`)
}
function simToReplay() {
  const s = sim.value
  if (!s || s.running) return
  const def = parsedDef.value
  if (!def) return
  const run = simOutcomeToRun(def, s.date, form.value.name || '模拟运行', form.value.allowWrite)
  addLocalSimRun(run)
  sim.value = null
  simToken++
  router.push({ path: '/runs', query: { run: run.id } })
}

// ---- 右侧面板 / 选择 ----
function scrollPanelTop() {
  nextTick(() => { if (panelBody.value) panelBody.value.scrollTop = 0 })
}
function setRightTab(t: RightTab) {
  rightTab.value = t
  scrollPanelTop()
}
function onGraphSelect(id: string) {
  const changed = id !== selectedStepId.value
  selectedStepId.value = id
  if (selectedEdge.value) selectedEdge.value = null
  rightTab.value = 'inspector'
  if (changed && id) editorKey.value++
  scrollPanelTop()
}
function onEdgeSelect(edge: { from: string; to: string; gate: boolean } | null) {
  if (!edge) { selectedEdge.value = null; return }
  const same = selectedEdge.value && selectedEdge.value.from === edge.from && selectedEdge.value.to === edge.to
  if (same) { selectedEdge.value = null; return }
  selectedEdge.value = edge
  selectedStepId.value = ''
  rightTab.value = 'inspector'
  scrollPanelTop()
}
function jumpToIssue(it: { stepId: string; message: string; kind: 'err' | 'warn' }) {
  issuesDialogOpen.value = false
  const target = it.stepId ? stepList.value.find(s => String(s.id) === it.stepId) : null
  if (target) {
    selectedEdge.value = null
    const changed = String(target.id) !== selectedStepId.value
    selectedStepId.value = String(target.id)
    rightTab.value = 'inspector'
    if (changed) editorKey.value++
    scrollPanelTop()
  } else {
    showToast(it.message)
  }
}

// ---- 步骤编辑（即时写回 Definition；改 ID 同步引用） ----
function onStepUpdate(step: RawStep) {
  const def = parsedDef.value
  if (!def || !selectedStepId.value) return
  const idx = stepList.value.findIndex(s => String(s.id) === selectedStepId.value)
  if (idx < 0) return
  const oldId = selectedStepId.value
  const newId = String(step.id || '').trim()
  const idValid = STEP_ID_RE.test(newId) && (newId === oldId || !stepList.value.some(s => String(s.id) === newId))
  const target = idValid ? step : { ...step, id: oldId }
  form.value.definition = serializeDefinition(upsertStep(def, idx, target))
  if (idValid && newId !== oldId) selectedStepId.value = newId
}
function onStepRemove() {
  const def = parsedDef.value
  if (!def || selectedIndex.value < 0) return
  const idx = selectedIndex.value
  const id = String(stepList.value[idx]?.id || '')
  form.value.definition = serializeDefinition(removeStep(def, idx))
  selectedEdge.value = null
  selectedStepId.value = ''
  showToast(`已删除步骤 ${id}，并清理其它步骤对它的 needs 引用`)
}
function onStepMove(delta: number) {
  const def = parsedDef.value
  if (!def || selectedIndex.value < 0) return
  const next = moveStep(def, selectedIndex.value, delta)
  if (next === def) return
  form.value.definition = serializeDefinition(next)
  editorKey.value++
}
function currentDeps(steps: RawStep[], idx: number): string[] {
  const n = steps[idx]?.needs
  if (Array.isArray(n)) return n.map(String)
  return idx > 0 ? [String(steps[idx - 1].id)] : []
}
function removeSelectedEdge() {
  const e = selectedEdge.value
  if (!e || e.gate) return
  const def = parsedDef.value
  if (!def) return
  const steps = stepsOf(def)
  const idx = steps.findIndex(s => String(s.id) === e.to)
  if (idx < 0) return
  const deps = currentDeps(steps, idx)
  if (!deps.includes(e.from)) return
  form.value.definition = serializeDefinition(upsertStep(def, idx, { ...steps[idx], needs: deps.filter(d => d !== e.from) }))
  selectedEdge.value = null
  showToast(`已移除依赖：${e.from} → ${e.to}`)
}

// ---- JSON 对话框 / 撤销 ----
async function applyJson(text: string) {
  form.value.definition = text
  jsonOpen.value = false
  selectedEdge.value = null
  editorKey.value++
  showToast('已应用到草稿')
}
async function undo() {
  const prev = undoStack.value.pop()
  if (prev === undefined) return
  suppressUndo = true
  form.value.definition = prev
  await nextTick()
  suppressUndo = false
  lastUndoAt = 0
  editorKey.value++
  showToast('已撤销上一步编辑')
}

// ---- 运行记录行 ----
function openReplay(runId: string) {
  router.push({ path: '/runs', query: { run: runId } })
}
function onRunRowClick(r: AIJobRun, i: number) {
  if (r.pipelineRunId) { openReplay(r.pipelineRunId); return }
  toggleRun(i)
}
function jobRunStatusWord(r: AIJobRun): string {
  if (r.status === 'ok') return '成功'
  if (r.status === 'running') return '运行中'
  // 调度器失败时 job_runs.status 是自由文本「error: ...」（旧版也按失败展示），不能直接塞进 pill
  return '失败'
}
function jobRunStatusTone(r: AIJobRun): 'ok' | 'info' | 'err' {
  if (r.status === 'ok') return 'ok'
  if (r.status === 'running') return 'info'
  return 'err'
}
function jobRunCounts(r: AIJobRun) {
  const c = { ok: 0, skipped: 0, failed: 0 }
  for (const s of runStepList(r)) {
    if (s.status === 'ok') c.ok++
    else if (s.status === 'skipped') c.skipped++
    else if (s.status === 'failed') c.failed++
  }
  return c
}
function jobRunSub(r: AIJobRun): string {
  const steps = runStepList(r)
  if (steps.length) {
    const c = jobRunCounts(r)
    return `成功 ${c.ok} · 跳过 ${c.skipped}${c.failed ? ` · 失败 ${c.failed}` : ''}${r.durationMs ? ' · ' + formatDuration(r.durationMs) : ''}`
  }
  const errText = r.errMsg
    || (r.status && r.status !== 'ok' && r.status !== 'running' && r.status !== 'failed' ? r.status : '')
  if (errText) return errText
  if (r.status === 'running') return '运行中…（点开跟随本次运行）'
  return r.durationMs ? formatDuration(r.durationMs) : (r.targetType || '运行')
}
function cronLabelText(expr: string): string {
  return CRON_PRESETS.find(p => p.expr === expr)?.label || expr || '未设置触发'
}

watch(() => form.value.definition, (nv, ov) => {
  if (!suppressUndo && ov !== undefined && nv !== ov) {
    const now = Date.now()
    if (now - lastUndoAt > 800) {
      undoStack.value.push(ov)
      if (undoStack.value.length > 30) undoStack.value.shift()
    }
    lastUndoAt = now
  }
  if (sim.value) { sim.value = null; simToken++ }
  const def = parsedDef.value
  if (!def) return
  if (selectedStepId.value && !stepsOf(def).some(s => String(s.id) === selectedStepId.value)) {
    selectedStepId.value = ''
  }
  const e = selectedEdge.value
  if (e) {
    const steps = stepsOf(def)
    const idx = steps.findIndex(s => String(s.id) === e.to)
    const target = idx >= 0 ? steps[idx] : null
    let valid = false
    if (target) {
      const deps = currentDeps(steps, idx)
      valid = deps.includes(e.from) || (e.gate && String(target.if || '').trim().includes(e.from))
    }
    if (!valid) selectedEdge.value = null
  }
})

// 选中变化：new → 空表单；数字 → 填表单 + 拉执行历史 + 自动跟随仍在运行的那次
watch(selected, async (sel) => {
  resetRuns()
  formWarnings.value = []
  rightTab.value = 'inspector'
  selectedStepId.value = ''
  selectedEdge.value = null
  editorKey.value++
  sim.value = null
  simToken++
  simDialogOpen.value = false
  jsonOpen.value = false
  issuesDialogOpen.value = false
  undoStack.value = []
  lastUndoAt = 0
  suppressUndo = true
  try {
    if (sel === 'new') {
      form.value = emptyAIJobForm()
      if (route.query.tpl === 'observe') applyTemplate('observe')
      savedSnapshot.value = formSnapshot()
      await nextTick()
      return
    }
    if (typeof sel === 'number') {
      if (!jobs.value.length) await loadJobs()
      const j = jobs.value.find(x => x.id === sel)
      if (j) {
        fillForm(j)
        savedSnapshot.value = formSnapshot()
        await nextTick()
        await loadRuns(sel)
        const live = runs.value.find(r => r.status === 'running' && r.pipelineRunId)
        if (live?.pipelineRunId) openRun(live.pipelineRunId, true)
      }
    }
  } finally {
    await nextTick()
    suppressUndo = false
  }
}, { immediate: true })

onBeforeUnmount(() => {
  unmounted = true
  simToken++
})

</script>

<template>
<div class="aijobs-page">
  <!-- 任务列表页（按最新原型：全屏高度 + 紧凑列表 + 右栏分组 Tab） -->
  <div v-if="selected === null" class="ajl-page">
    <div class="ajl-crumb"><span>AI 定时任务</span><span>/</span><span>任务列表</span></div>
    <div class="ajl-hero">
      <div class="ajl-hero-main">
        <h1>
          AI 定时任务
          <Tag tone="ok"><i class="ajl-pill-dot" />调度器正常</Tag>
          <Tag tone="info">{{ listCounts.all }} 个任务 · {{ listCounts.allOn }} 个启用</Tag>
        </h1>
        <div class="ajl-sub">到点自动执行 pipeline · 结果按配置投递站内信 / 邮件 · cron 按服务器时区（UTC+8）</div>
      </div>
      <div class="ajl-hero-actions">
        <label class="ajl-search">
          <svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="7" cy="7" r="4.5" /><path d="M10.5 10.5L14 14" /></svg>
          <input v-model="jobQuery" type="search" placeholder="搜索任务名称 / 指令…" aria-label="搜索任务">
        </label>
        <Button @click="router.push('/runs')">
          <svg class="ajl-btn-ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 3l9 5-9 5z" /></svg>运行记录
        </Button>
        <Button variant="primary" @click="openNewJob">
          <svg class="ajl-btn-ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>新建任务
        </Button>
      </div>
    </div>

    <div v-if="showObserverHint" class="ajl-observer">
      <span class="oh-icon">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3a6 6 0 0 0-6 6v4l-1.5 3h15L18 13V9a6 6 0 0 0-6-6Z" /><path d="M9.5 19a2.5 2.5 0 0 0 5 0" />
        </svg>
      </span>
      <div class="oh-text">
        <b>还没有观察任务</b>
        <span>每 2 小时看一遍最近的动静；需要时联网查、跑脚本核、读文件，结论记进长期记忆；只在有结论时发一条站内信，预算 3 条/天、夜间不打扰。</span>
      </div>
      <Button size="sm" @click="dismissObserverHint">暂时不用</Button>
      <Button variant="primary" size="sm" @click="createObserverJob">创建观察任务</Button>
    </div>

    <div class="ajl-work" :class="{ solo: !hoverJob }">
      <section class="ajl-card ajl-list-card">
        <div class="ajl-list-head">
          <span class="ajl-eyebrow">任务列表</span>
          <span class="ajl-list-count">{{ listJobs.length }} / {{ listCounts.all }}</span>
          <Segmented
            :model-value="listFilter"
            :options="listFilterOptions"
            aria-label="任务筛选"
            @update:model-value="onListFilterSeg"
          />
          <span class="ajl-sort">
            <svg class="ajl-btn-ic" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 2v12 M4 14l-2-2 M4 14l2-2 M12 14V2 M12 2l-2 2 M12 2l2 2" /></svg>
            按下次执行
          </span>
        </div>
        <div class="ajl-trow-cols">
          <span></span><span>任务</span><span>频率</span><span>下次执行</span><span>最近状态</span><span></span>
        </div>
        <div class="ajl-list-body">
          <div v-if="!listJobs.length" class="ajl-empty">
            <template v-if="!jobs.length">暂无定时任务，点击「新建任务」创建第一个</template>
            <template v-else-if="jobQuery.trim()">没有匹配「{{ jobQuery.trim() }}」的任务</template>
            <template v-else>这个筛选下暂无任务</template>
          </div>
          <div
            v-for="j in listJobs" :key="j.id"
            class="ajl-trow" :class="{ on: hoverJobId === j.id, dim: !j.enabled }"
            role="button" tabindex="0" :aria-pressed="hoverJobId === j.id"
            @click="selectJobRow(j)" @keydown.enter.prevent="selectJobRow(j)" @keydown.space.prevent="selectJobRow(j)"
          >
            <span class="ajl-ic" :class="{ spark: j.targetType !== 'pipeline' }">
              <svg v-if="j.targetType === 'pipeline'" viewBox="0 0 16 16" aria-hidden="true">
                <path d="M3 3h4v4H3z M9 9h4v4H9z M7 5h2.2A1.8 1.8 0 0111 6.8V9" />
              </svg>
              <svg v-else viewBox="0 0 16 16" aria-hidden="true">
                <path d="M8 2l1.4 3.6L13 7l-3.6 1.4L8 12l-1.4-3.6L3 7l3.6-1.4z" />
              </svg>
            </span>
            <span class="ajl-name">
              <b><span class="ajl-name-txt">{{ j.name }}</span><span v-if="j.isGlobal" class="ajl-pub">公共</span></b>
              <span class="ajl-prompt">{{ j.prompt || '（按编排流程执行）' }}</span>
            </span>
            <span class="ajl-freq">
              <b>{{ cronLabelText(j.cronExpr) }}</b>
              <code>{{ j.cronExpr }}</code>
            </span>
            <span class="ajl-next">
              <b>{{ j.enabled ? nextRunText(j) : '—' }}</b>
              <small>{{ nextRunNote(j) }}</small>
            </span>
            <span class="ajl-status">
              <Tag :tone="jobStatusTone(j)" :title="j.lastStatus?.startsWith('error') ? j.lastStatus : undefined">{{ jobStatusText(j) }}</Tag>
              <small>{{ j.lastRunAt ? '最近 ' + j.lastRunAt : '尚未执行' }}</small>
            </span>
            <button
              type="button" class="ajl-switch" :class="{ on: j.enabled, busy: togglingId === j.id }"
              :aria-pressed="j.enabled" :aria-label="`${j.enabled ? '停用' : '启用'} ${j.name}`"
              :disabled="togglingId === j.id" @click.stop="toggleJobEnabled(j)"
            >
              <span class="ajl-switch-track"><span class="ajl-switch-thumb" /></span>
            </button>
          </div>
        </div>
        <div class="ajl-list-foot">
          <span>共 <b>{{ listCounts.all }}</b> 个任务 · <b>{{ listCounts.allOn }}</b> 个启用</span>
          <span class="spacer" />
          <span>cron 表达式按服务器时区（UTC+8）</span>
        </div>
      </section>

      <aside v-if="hoverJob" class="ajl-card ajl-right">
        <div class="ajl-rp-head">
          <div class="ajl-rp-task">
            <span class="ajl-rp-ic" :class="{ spark: hoverJob.targetType !== 'pipeline' }">
              <svg v-if="hoverJob.targetType === 'pipeline'" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3h4v4H3z M9 9h4v4H9z M7 5h2.2A1.8 1.8 0 0111 6.8V9" /></svg>
              <svg v-else viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2l1.4 3.6L13 7l-3.6 1.4L8 12l-1.4-3.6L3 7l2.9-1.4z" /></svg>
            </span>
            <div class="ajl-rp-title">
              <b :title="hoverJob.name">{{ hoverJob.name }}</b>
              <div class="ajl-rp-meta">
                <Tag :tone="hoverJob.enabled ? 'ok' : 'neutral'">{{ hoverJob.enabled ? '已启用' : '已停用' }}</Tag>
                <Tag tone="info">target · {{ hoverJob.targetType || 'ai' }}</Tag>
                <code>{{ hoverJob.cronExpr }}</code>
              </div>
            </div>
          </div>
        </div>
        <div class="ajl-tabs" role="tablist" aria-label="任务信息">
          <button type="button" class="ajl-tab" :class="{ on: listRightTab === 'runs' }" role="tab" :aria-selected="listRightTab === 'runs'" @click="listRightTab = 'runs'">
            最近运行 <span class="cnt">{{ hoverRuns.length }}</span>
          </button>
          <button type="button" class="ajl-tab" :class="{ on: listRightTab === 'overview' }" role="tab" :aria-selected="listRightTab === 'overview'" @click="listRightTab = 'overview'">概览</button>
        </div>
        <div class="ajl-rp-body">
          <template v-if="listRightTab === 'runs'">
            <div v-if="!hoverRuns.length" class="ajl-rp-empty">还没有运行记录<br>任务启用后到点执行会出现在这里</div>
            <template v-else>
              <div class="ajl-sec">
                <div class="ajl-stats">
                  <div class="ajl-stat"><b>{{ latestRun?.durationMs ? formatDuration(latestRun.durationMs) : '—' }}</b><small>本次耗时</small></div>
                  <div class="ajl-stat"><b>{{ lastSteps.length }} 步</b><small>步骤进度</small></div>
                  <div class="ajl-stat"><b>{{ listResultMark }}</b><small>结果</small></div>
                </div>
              </div>
              <div class="ajl-sec">
                <h4>最近一次运行<span class="hint">{{ latestRun?.ranAt || '尚未执行' }}</span></h4>
                <div v-if="!timelineItems.length" class="ajl-rp-empty">暂无步骤记录</div>
                <div v-else class="ajl-tl">
                  <div v-for="(t, i) in timelineItems" :key="i" class="ajl-tl-item">
                    <i class="ajl-tl-dot" :class="t.dot" />
                    <span class="ajl-tl-main">
                      <b>{{ t.id }}</b>
                      <small>{{ t.uses }} · {{ stepStatusWord(t.status) }}</small>
                    </span>
                    <span class="ajl-tl-dur">{{ t.duration }}</span>
                  </div>
                </div>
              </div>
              <div class="ajl-sec">
                <div class="ajl-note">执行结果写入「执行记录」，可在工作台的运行 Tab 展开查看每步输出与日志；失败时自动重试 {{ hoverJob.retry ?? 0 }} 次（仅无写操作步骤生效）。</div>
              </div>
              <div class="ajl-sec">
                <h4>历史运行<span class="hint">共 {{ hoverRuns.length }} 次</span></h4>
                <div class="ajl-runlist">
                  <button
                    v-for="r in hoverRuns" :key="r.id" type="button" class="ajl-runitem"
                    :title="r.errMsg || jobRunSub(r)" @click="openListRun(r)"
                  >
                    <i class="ajl-ri-dot" :class="r.status === 'ok' ? '' : r.status === 'running' ? 'run' : 'fail'" />
                    <span class="ajl-ri-main"><b>{{ r.ranAt }}</b><small>{{ jobRunSub(r) }}</small></span>
                    <Tag :tone="jobRunStatusTone(r)">{{ jobRunStatusWord(r) }}</Tag>
                  </button>
                </div>
              </div>
            </template>
          </template>
          <template v-else>
            <div class="ajl-sec">
              <h4>任务指令<span class="hint">Prompt</span></h4>
              <div class="ajl-promptbox">{{ hoverJob.prompt || '（该任务按编排流程执行，无单独任务指令）' }}</div>
            </div>
            <div class="ajl-sec">
              <h4>调度</h4>
              <dl class="ajl-kv">
                <dt>频率</dt><dd>{{ cronLabelText(hoverJob.cronExpr) }} · <code>{{ hoverJob.cronExpr }}</code></dd>
                <dt>下次执行</dt><dd>{{ hoverJob.enabled ? nextRunText(hoverJob) : '—' }}（{{ nextRunNote(hoverJob) }}）</dd>
                <dt>失败重试</dt><dd>{{ hoverJob.retry ?? 0 }} 次（仅无写操作步骤生效）</dd>
                <dt>最近执行</dt><dd>{{ hoverJob.lastRunAt ? hoverJob.lastRunAt + ' · ' + jobStatusText(hoverJob) : '尚未执行' }}</dd>
              </dl>
            </div>
            <div class="ajl-sec">
              <h4>投递与预授权</h4>
              <div class="ajl-tags">
                <span class="ajl-tag">站内信</span>
                <span class="ajl-tag">邮件{{ (hoverJob.notify?.email === true || listHoverHasSendEmail) ? ' ✓' : '' }}</span>
                <span class="ajl-tag">target · {{ hoverJob.targetType || 'ai' }}</span>
                <span v-for="w in (hoverJob.allowWrite || [])" :key="w" class="ajl-tag">{{ w }}</span>
                <span v-if="!(hoverJob.allowWrite || []).length" class="ajl-tag muted">no-write</span>
              </div>
              <p class="ajl-rp-note">未列出的写操作步骤会失败；未授权的邮件收件人运行到该步整封拒绝。</p>
            </div>
            <div class="ajl-sec">
              <h4>说明</h4>
              <p class="ajl-rp-note">{{ hoverJob.isGlobal ? '公共任务：所有有邮箱的用户各自执行并投递，不可删除。' : '增删改下一分钟生效，无需重启；删除任务需二次确认。' }}</p>
            </div>
          </template>
        </div>
        <div class="ajl-rp-foot">
          <Button @click="openJobDetail(hoverJob.id)">编排工作台</Button>
          <Button variant="primary" :disabled="running" @click="runJobFromList(hoverJob.id)">{{ running ? '启动中…' : '立即执行' }}</Button>
          <Button class="ajl-open-link" title="打开任务工作台" aria-label="打开任务工作台" @click="openJobDetail(hoverJob.id)">↗</Button>
        </div>
      </aside>
    </div>
  </div>

  <template v-else>
    <div class="jw-page">
      <div class="jw-top">
        <div class="jw-crumb">
          <router-link to="/jobs">AI 定时任务</router-link>
          <span>/</span>
          <span>{{ form.name || (selected === 'new' ? '新建定时任务' : '任务详情') }}</span>
        </div>
        <div class="jw-hero">
          <div class="jw-hero-main">
            <h1>
              {{ form.name || (selected === 'new' ? '新建定时任务' : '未命名任务') }}
              <Tag tone="info">编排流程</Tag>
              <Tag v-if="selected !== 'new'" :tone="form.enabled ? 'ok' : 'neutral'">{{ form.enabled ? '已启用' : '已停用' }}</Tag>
              <Tag :tone="dirty ? 'warn' : 'ok'">{{ dirty ? '草稿 · 未保存' : '已保存' }}</Tag>
              <Tag v-if="selectedJob?.isGlobal" tone="info">公共 · 系统内置</Tag>
            </h1>
            <div class="jw-sub">
              {{ cronLabelText(form.cronExpr) }} · <code>{{ form.cronExpr || '—' }}</code> · 下一步：{{ nextRunLabel }} · 静态预授权 {{ writeChips.length }} 项
            </div>
          </div>
          <div class="jw-actions">
            <Button :disabled="!canUndo" @click="undo">撤销</Button>
            <Button :disabled="simRunning" @click="simDialogOpen = true">模拟运行</Button>
            <Button :disabled="running" @click="runNow">{{ running ? '启动中…' : '立即执行' }}</Button>
            <Button v-if="selected !== 'new' && !selectedJob?.isGlobal" @click="toggle">{{ form.enabled ? '停用' : '启用' }}</Button>
            <Button variant="primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</Button>
          </div>
        </div>
        <div v-if="formWarnings.length" class="jw-warnings">
          <div class="jw-warnings-head">
            <span>建议检查（已保存，不影响本次保存）</span>
            <button type="button" class="jw-x" @click="formWarnings = []">×</button>
          </div>
          <ul><li v-for="(w, i) in formWarnings" :key="i">{{ w }}</li></ul>
        </div>
      </div>

      <div class="jw-work">
        <div class="jw-canvas">
          <PipelineBoard
            v-model="form.definition"
            :steps="simResults"
            :locked="simActive"
            :selected="selectedStepId"
            :highlight-edge="edgeKey"
            :allow-write="form.allowWrite"
            external-json
            @update:selected="onGraphSelect"
            @edge-select="onEdgeSelect"
            @json="jsonOpen = true"
          >
            <template #banner>
              <div v-if="sim" class="jw-simbar" :class="{ running: sim.running }">
                <template v-if="sim.running">
                  <i class="jw-sdot warn" />
                  <b>正在模拟 {{ sim.date }} {{ sim.weekday }}</b>
                  <span class="jw-grow">{{ simDone }}/{{ simTotal }} 步已完成…</span>
                  <Button size="sm" @click="exitSim">取消</Button>
                </template>
                <template v-else>
                  <i class="jw-sdot" :class="simCounts.failed ? 'bad' : 'ok'" />
                  <b>模拟结果 · {{ sim.date }} {{ sim.weekday }}</b>
                  <span class="jw-grow">{{ simDone }}/{{ simTotal }} 步 · 成功 {{ simCounts.ok }} · 跳过 {{ simCounts.skipped }} · 失败 {{ simCounts.failed }}</span>
                  <Button size="sm" @click="simToReplay">在回放中查看</Button>
                  <Button size="sm" @click="exitSim">退出模拟</Button>
                </template>
              </div>
            </template>
          </PipelineBoard>
        </div>

        <aside class="jw-panel">
          <div class="jw-tabs" role="tablist" aria-label="右侧面板">
            <button type="button" class="jw-tab" :class="{ on: rightTab === 'inspector' }" role="tab" :aria-selected="rightTab === 'inspector'" @click="setRightTab('inspector')">检查器</button>
            <button type="button" class="jw-tab" :class="{ on: rightTab === 'task' }" role="tab" :aria-selected="rightTab === 'task'" @click="setRightTab('task')">任务设置</button>
            <button type="button" class="jw-tab" :class="{ on: rightTab === 'run' }" role="tab" :aria-selected="rightTab === 'run'" @click="setRightTab('run')">运行</button>
          </div>
          <div ref="panelBody" class="jw-panel-body">
            <!-- 检查器 -->
            <template v-if="rightTab === 'inspector'">
              <PipelineStepEditor
                v-if="selectedStepData"
                :key="editorKey" :step="selectedStepData" :index="selectedIndex" :all-steps="stepList"
                @update="onStepUpdate" @remove="onStepRemove" @move="onStepMove"
              />
              <div v-else-if="selectedEdge" class="jw-edge-panel">
                <div class="jw-edge-head">
                  <span class="jw-kind" :class="selectedEdge.gate ? 'k-decision' : 'k-map'">{{ selectedEdge.gate ? 'if 门控' : 'needs' }}</span>
                  <code>{{ selectedEdge.from }} → {{ selectedEdge.to }}</code>
                </div>
                <template v-if="selectedEdge.gate">
                  <p class="jw-callout warn">这条虚线来自目标步骤 <code>{{ selectedEdge.to }}</code> 的 <code>if</code> 条件引用，不是 needs 依赖，不能在依赖面板删除。要断开它，请修改该步骤的 if 条件，或把被引用步骤从它的 needs 上游移除。</p>
                  <p class="jw-kvline"><span>目标 if 条件</span><code>{{ edgeTargetStep?.if || '' }}</code></p>
                </template>
                <template v-else>
                  <p class="jw-callout ok">{{ selectedEdge.to }} 依赖 {{ selectedEdge.from }}：{{ selectedEdge.from }} 完成后，{{ selectedEdge.to }} 才会开始，并可读取它的输出。{{ edgeImplicit ? '这条是「needs 缺省 = 依赖前一步」的隐式依赖。' : '' }}</p>
                  <Button size="sm" variant="danger" @click="removeSelectedEdge">移除这条依赖</Button>
                  <p class="jw-hint">移除隐式依赖会写成显式 needs: []（该步与同层并行）。</p>
                </template>
                <Button size="sm" @click="onEdgeSelect(null)">取消选择</Button>
              </div>
              <div v-else class="jw-overview">
                <div class="jw-empty">点画布上的节点查看并编辑步骤，<br>或点组件库添加新步骤；点连线查看或移除依赖。</div>
                <div class="jw-sec">
                  <h4>当前定义</h4>
                  <dl class="jw-kv">
                    <dt>步骤数量</dt><dd>{{ stepList.length }}</dd>
                    <dt>结构校验</dt><dd>{{ errorCount ? `${errorCount} 个错误` : '通过' }}</dd>
                    <dt>提醒</dt><dd>{{ warnCount }}</dd>
                    <dt>静态预授权</dt><dd>{{ writeChips.length }} 项</dd>
                  </dl>
                  <p v-if="errorCount" class="jw-callout err">{{ issues.errors[0].message }}</p>
                  <p v-if="warnCount" class="jw-callout warn">{{ issues.warnings[0].message }}</p>
                  <Button size="sm" class="jw-over-btn" @click="issuesDialogOpen = true">查看校验详情</Button>
                </div>
              </div>
            </template>

            <!-- 任务设置 -->
            <div v-else-if="rightTab === 'task'" class="jw-task">
              <div class="jw-sec">
                <h4>基础</h4>
                <div class="jw-fields">
                  <label class="jw-fld">
                    <span>任务名称</span>
                    <input v-model="form.name" class="jw-input" placeholder="如：每日工作总结" maxlength="100" :readonly="selectedJob?.isGlobal">
                  </label>
                  <label class="jw-fld">
                    <span>执行频率（cron：分 时 日 月 周）</span>
                    <input v-model="form.cronExpr" class="jw-input mono" placeholder="0 18 * * *">
                  </label>
                  <div class="jw-chips">
                    <button v-for="p in CRON_PRESETS" :key="p.expr" type="button" class="jw-chip" :class="{ on: form.cronExpr === p.expr }" @click="form.cronExpr = p.expr">{{ p.label }}</button>
                  </div>
                  <div v-if="selected === 'new'" class="jw-fld">
                    <span>模板</span>
                    <div class="jw-chips">
                      <button v-for="t in JOB_TEMPLATES" :key="t.key" type="button" class="jw-chip" :title="t.desc" @click="applyTemplate(t.key)">{{ t.label }}</button>
                    </div>
                    <small>观察型：每 2 小时读一次动静，可用网页检索 / 代码沙箱 / 文件核实；结论用 remember 记进长期记忆，值得说才发站内信，预算 3 条/天、静默 23:00–08:00。</small>
                  </div>
                  <label class="jw-fld">
                    <span>静态预授权 allowWrite（逗号分隔）</span>
                    <input v-model="form.allowWrite" class="jw-input mono" placeholder="notify_user, api/tasks, email:owner@example.test">
                    <small>未列出的写操作步骤会失败；未授权的邮件收件人会在校验栏提醒，运行到该步整封拒绝。</small>
                  </label>
                </div>
              </div>
              <div class="jw-sec">
                <h4>编排选项</h4>
                <div class="jw-fields">
                  <div class="jw-row2">
                    <label class="jw-fld"><span>失败重试（0–3）</span><input v-model.number="form.retry" type="number" min="0" max="3" class="jw-input"><small>仅无写操作时生效</small></label>
                    <label class="jw-fld"><span>每天最多执行次数</span><input v-model.number="form.quotaPerDay" type="number" min="0" max="24" class="jw-input"><small>0 = 不限</small></label>
                  </div>
                  <div class="jw-fld">
                    <span>事件订阅（可选）</span>
                    <div class="jw-chips">
                      <button type="button" class="jw-chip" :class="{ on: form.subscribe.includes('job.failed') }" @click="toggleSubscribe('job.failed')">任务执行失败</button>
                      <button type="button" class="jw-chip" :class="{ on: form.subscribe.includes('task.overdue') }" @click="toggleSubscribe('task.overdue')">任务逾期</button>
                    </div>
                    <small>命中后与 cron 走同一条执行路径；逾期每天只唤醒一次，仍受打扰预算与静默时段约束。</small>
                  </div>
                  <div class="jw-fld">
                    <span>邮件抄送（可选，最多 10 人）</span>
                    <CcTokenInput v-model="form.ccUserIds" :max="10" />
                    <small>输入姓名 / 昵称 / 邮箱筛选，回车选中；目录里没有的邮箱可直接添加为「未激活」联系人（仅抄送）。抄送人同时会收到一条站内信，只有开启邮件投递时才发邮件。</small>
                  </div>
                </div>
              </div>
              <div class="jw-sec">
                <h4>静默时段与打扰预算</h4>
                <div class="jw-fields">
                  <div class="jw-row2">
                    <label class="jw-fld"><span>静默开始</span><input v-model="form.quietStart" :disabled="!form.quietOn" class="jw-input mono" placeholder="23:00"></label>
                    <label class="jw-fld"><span>静默结束</span><input v-model="form.quietEnd" :disabled="!form.quietOn" class="jw-input mono" placeholder="08:00"></label>
                  </div>
                  <label class="jw-check"><input v-model="form.quietOn" type="checkbox"><span>启用静默时段（支持跨天，如 23:00–08:00）</span></label>
                  <p class="jw-hint">支持跨天（如 23:00–08:00）；由 runner 强制，cron 触发命中就整轮跳过（手动执行不受限）。</p>
                </div>
              </div>
              <div class="jw-sec">
                <div class="jw-switch-row">
                  <div>
                    <b>启用任务</b>
                    <small>{{ form.enabled ? '增删改下一分钟生效，无需重启' : '停用后 cron 与事件订阅都不再唤醒' }}</small>
                  </div>
                  <label class="jw-switch">
                    <input v-model="form.enabled" type="checkbox">
                    <span class="jw-switch-track"><span class="jw-switch-thumb" /></span>
                  </label>
                </div>
              </div>
              <div class="jw-sec jw-actions-row">
                <Button size="sm" :disabled="running" @click="runNow">{{ running ? '启动中…' : '立即执行' }}</Button>
                <Button v-if="selected !== 'new' && !selectedJob?.isGlobal" size="sm" variant="danger" @click="remove">删除任务</Button>
              </div>
            </div>

            <!-- 运行 -->
            <div v-else class="jw-run">
              <div class="jw-side-card">
                <div class="jw-side-head">
                  <span class="jw-eyebrow">NEXT RUN</span>
                  <span class="spacer" />
                  <Tag :tone="form.enabled ? 'ok' : 'neutral'">{{ form.enabled ? '已启用' : '已停用' }}</Tag>
                </div>
                <div class="jw-next-time">{{ nextRunLabel }}</div>
                <div class="jw-side-sub"><code>{{ form.cronExpr || '—' }}</code> · {{ cronLabelText(form.cronExpr) }} · 最近 {{ selectedJob?.lastRunAt || runs[0]?.ranAt || '尚无执行' }}</div>
              </div>
              <div class="jw-side-card">
                <div class="jw-side-head">
                  <span class="jw-eyebrow">执行记录</span>
                  <span class="spacer" />
                  <button v-if="typeof selected === 'number'" type="button" class="jw-mini-link" @click="loadRuns(selected)">{{ runsLoading ? '刷新中…' : '刷新' }}</button>
                  <router-link class="jw-mini-link" to="/runs">全部运行记录 ↗</router-link>
                </div>
                <div v-if="selected === 'new'" class="jw-side-sub">保存后，每次执行会出现在这里。</div>
                <div v-else-if="!runs.length && !runsLoading" class="jw-side-sub">还没有执行记录<br>到点触发后这里会显示每次的运行结果</div>
                <div v-else class="jw-runlist">
                  <template v-for="(r, i) in visibleRuns" :key="r.id">
                    <button type="button" class="jw-runrow" :title="r.errMsg || (r.status && r.status !== 'ok' && r.status !== 'running' && r.status !== 'failed' ? r.status : jobRunSub(r))" @click="onRunRowClick(r, i)">
                      <i class="jw-rdot" :class="r.status === 'ok' ? 'ok' : r.status === 'running' ? 'accent' : 'bad'" />
                      <span class="jw-rmain">
                        <b>{{ r.ranAt || '—' }}</b>
                        <small>{{ jobRunSub(r) }}</small>
                      </span>
                      <Tag :tone="jobRunStatusTone(r)">{{ jobRunStatusWord(r) }}</Tag>
                    </button>
                    <div v-if="runsOpen.has(i) && !r.pipelineRunId" class="jw-run-extra">
                      <div v-if="r.errMsg" class="jw-callout err">{{ r.errMsg }}</div>
                      <pre class="jw-pre">{{ r.output || (r.status === 'running' ? '运行中…' : '（无输出）') }}</pre>
                    </div>
                  </template>
                  <button v-if="runs.length > RUNS_PREVIEW" type="button" class="jw-mini-link" @click="runsAll = !runsAll">{{ runsAll ? '收起' : '查看全部' }}</button>
                </div>
              </div>
              <div class="jw-side-card">
                <div class="jw-side-head"><span class="jw-eyebrow">结果投递</span></div>
                <div class="jw-delivery-tags">
                  <Tag tone="ok">站内信 ✓</Tag>
                  <Tag :tone="emailNotifyOn || hasSendEmailStep ? 'ok' : 'neutral'">邮件 {{ emailNotifyOn || hasSendEmailStep ? '✓' : '✗' }}</Tag>
                  <Tag tone="info">target: {{ selectedJob?.targetType || 'ai' }}</Tag>
                  <span v-for="w in writeChips" :key="w" class="jw-tag">{{ w }}</span>
                  <span v-if="!writeChips.length" class="jw-tag muted">no-write</span>
                </div>
                <div class="jw-side-sub" style="margin-top: var(--sp-2)">
                  <template v-if="hasSendEmailStep">流程含 <code>tool/send_email</code> 步骤；收件人须在静态预授权的 <code>email:</code> 名单内。</template>
                  <template v-else-if="emailNotifyOn">已开启邮件投递：执行结束后额外发一封邮件。</template>
                  <template v-else>默认只投站内信；需要邮件请开启，或在流程里加 <code>tool/send_email</code> 步骤。</template>
                </div>
                <div class="jw-side-sub">失败自动重试 {{ form.retry }} 次 · 仅无写操作步骤生效</div>
                <button v-if="typeof selected === 'number'" type="button" class="jw-mini-link" style="margin-top: var(--sp-2)" @click="toggleEmailNotify">
                  {{ emailNotifyOn ? '关闭邮件投递' : '开启邮件投递' }}
                </button>
              </div>
            </div>
          </div>
        </aside>
      </div>

      <PipelineJsonDialog
        v-if="jsonOpen" :definition="form.definition" :allow-write="form.allowWrite"
        @close="jsonOpen = false" @apply="applyJson"
      />
      <PipelineSimDialog
        v-if="simDialogOpen" :definition="form.definition" :allow-write="form.allowWrite"
        @close="simDialogOpen = false" @start="startSimulation"
      />
      <ModalShell v-if="issuesDialogOpen" title="校验结果" width="540px" @close="issuesDialogOpen = false">
        <div class="jw-issues-dialog">
          <p class="jw-hint">结构错误会阻止保存与模拟；提醒不阻止保存，但运行到该步会失败或需要留意。</p>
          <div v-if="!allIssues.length" class="jw-callout ok">没有发现问题。</div>
          <button v-for="(it, i) in allIssues" :key="i" type="button" class="jw-issue-row" :class="it.kind" @click="jumpToIssue(it)">
            <span class="jw-issue-k">{{ it.kind === 'err' ? '错误' : '提醒' }}</span>
            <span>{{ it.message }}<template v-if="it.stepId"> <code>（{{ it.stepId }}）</code></template></span>
          </button>
        </div>
        <template #actions>
          <Button @click="issuesDialogOpen = false">关闭</Button>
        </template>
      </ModalShell>
    </div>
  </template>
</div>
</template>

<style scoped>
/* 抄送选人：复用 cron 预设按钮的视觉，多一个「无邮箱」禁用态 */
.cc-picker { display: flex; flex-wrap: wrap; gap: var(--sp-2); }
.cc-picker .preset-btn.disabled { opacity: .45; cursor: not-allowed; text-decoration: line-through; }
/* 观察任务引导卡：只在「一个观察任务都没有」时出现，可忽略一次 */
.observer-hint {
  display: flex; align-items: center; gap: var(--sp-3);
  /* 与 .jobs-layout 的左右留白对齐；下方留白由 jobs-layout 的 padding-top 提供 */
  margin: var(--sp-3) var(--page-x) 0; padding: var(--sp-3) var(--sp-3);
  border: 1px solid color-mix(in srgb, var(--c-accent) 22%, transparent);
  border-radius: var(--r-xl);
  background: linear-gradient(120deg, color-mix(in srgb, var(--c-accent) 8%, transparent), color-mix(in srgb, var(--c-accent-alt) 6%, transparent));
}
.observer-hint .oh-icon {
  width: 30px; height: 30px; flex: none; border-radius: var(--r-lg);
  display: grid; place-items: center;
  background: color-mix(in srgb, var(--c-accent) 14%, transparent); color: var(--c-accent-text);
}
.observer-hint .oh-icon svg { width: 16px; height: 16px; }
.observer-hint .oh-text { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: var(--sp-1); }
.observer-hint .oh-text b { font-size: var(--fs-2); color: var(--c-text); }
.observer-hint .oh-text span { font-size: var(--fs-1); line-height: 1.6; color: var(--c-text-mute); }
@media (max-width: 900px) {
  .observer-hint { flex-wrap: wrap; margin: var(--sp-2) var(--sp-3) 0; }
  .observer-hint .oh-text { flex-basis: 100%; }
}

/* 主区域骨架（padding / flex 列）由 styles/desktop.css 的 .d-shell .aijobs-page 统一提供 */
/* 子项禁止收缩：flex 列默认 shrink=1 会把卡片压扁并裁掉内容，
   超出高度应由外层滚动，而不是压缩单个区块 */
.aijobs-scroll { flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column; gap: var(--sp-3); padding-bottom: var(--sp-6); }
.aijobs-scroll > * { flex-shrink: 0; }

/* 卡片容器 */
.aijobs-card {
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--c-bg-screen);
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}
.aijobs-card-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: var(--sp-2) var(--sp-4); border-bottom: 1px solid var(--c-border);
  background: var(--skin-code-bg);
}
.aijobs-card-title {
  font-size: var(--fs-1); font-weight: var(--fw-semibold); letter-spacing: .8px;
  color: var(--c-text-dim); text-transform: uppercase;
}
.aijobs-global-tag { font-size: var(--fs-code); color: var(--c-accent); }
.ach-left { display: flex; align-items: center; gap: var(--sp-2); min-width: 0; }
.ach-actions { display: flex; align-items: center; gap: var(--sp-1); }
.aijobs-card-refresh {
  border: none; background: none; color: var(--c-text-dim); font-size: var(--fs-1);
  cursor: pointer; padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm);
}
.aijobs-card-refresh:hover { color: var(--c-accent); }

/* 顶部操作组（标题/说明在 PageTopbar 里） */
.aijobs-head-actions { display: flex; gap: var(--sp-2); flex-shrink: 0; }
.aijobs-empty {
  padding: var(--sp-lg-3) var(--sp-5); text-align: center; color: var(--c-text-dim); font-size: var(--fs-4);
  border: 1px dashed var(--c-border); border-radius: var(--r-xl);
}
.aijobs-empty-icon { font-size: var(--fs-display-md); margin-bottom: var(--sp-3); }
.aijobs-empty-sub { font-size: var(--fs-2); color: var(--c-text-mute); }

/* 左栏表单 */
.aijob-form { padding: var(--sp-4); display: flex; flex-direction: column; gap: var(--sp-3); }
.form-row label { display: block; font-size: var(--fs-1); color: var(--c-text-dim); margin-bottom: var(--sp-1); font-weight: var(--fw-semibold); letter-spacing: .3px; }
/* .form-input 外观由 styles/desktop.css 的 .d-shell .form-input 统一提供，
   这里只保留本页特有的宽度约束与 Definition 编辑面高度 */
.aijob-form .form-input { width: 100%; }
.cron-presets { display: flex; flex-wrap: wrap; gap: var(--sp-2); margin-top: var(--sp-2); }
.preset-btn {
  border: 1px solid var(--c-border); background: none; border-radius: var(--r-md);
  font-size: var(--fs-1); color: var(--c-text-dim); padding: var(--sp-1) var(--sp-2); cursor: pointer;
}
.preset-btn.active, .preset-btn:hover { color: var(--c-accent); border-color: var(--c-accent); }
.form-hint { font-size: var(--fs-1); color: var(--c-text-mute); margin: var(--sp-2) 0 0; line-height: 1.5; }
/* 授权 / 重试两列并排（原型 14 屏 .fld-row） */
.form-row-cols { display: grid; grid-template-columns: minmax(0, 1fr) 200px; gap: var(--sp-4); align-items: start; }
.form-col { min-width: 0; }
/* 启用任务开关行（原型 14 屏 .switch-row） */
.switch-row {
  display: flex; align-items: center; justify-content: space-between; gap: var(--sp-4);
  padding-top: var(--sp-3); border-top: 1px solid var(--c-border);
}
.switch-name { font-size: var(--fs-3); font-weight: var(--fw-semibold); color: var(--c-text); }
.switch-sub { font-size: var(--fs-1); color: var(--c-text-mute); margin-top: var(--sp-1); }
.switch-ctl { position: relative; flex-shrink: 0; cursor: pointer; }
.switch-ctl input { position: absolute; opacity: 0; pointer-events: none; }
.switch-track {
  display: block; position: relative; width: 40px; height: 22px;
  border-radius: var(--r-pill); background: var(--c-border); transition: background .15s;
}
.switch-thumb {
  position: absolute; top: 2px; left: 2px; width: 18px; height: 18px; border-radius: 50%;
  background: var(--c-text-on-accent); box-shadow: var(--sh-thumb); transition: transform .15s;
}
.switch-ctl input:checked + .switch-track { background: var(--c-accent); }
.switch-ctl input:checked + .switch-track .switch-thumb { transform: translateX(18px); }
/* 结果投递：邮件开关（docs/08，默认只投站内信） */
.delivery-toggle {
  margin-top: var(--sp-2); width: 100%; padding: var(--sp-2) 0; border-radius: var(--r-md);
  border: 1px solid var(--c-border); background: none; color: var(--c-text-dim);
  font-size: var(--fs-1); cursor: pointer;
}
.delivery-toggle:hover { color: var(--c-accent); border-color: var(--c-accent); }

/* 执行记录 */
.aijobs-card-body { padding: var(--sp-3); }
.aijob-runs-empty {
  font-size: var(--fs-2); color: var(--c-text-dim); padding: var(--sp-8) 0; text-align: center; line-height: 1.8;
}
.aijob-runs-empty span { font-size: var(--fs-1); color: var(--c-text-mute); }
.aijob-run { border: 1px solid var(--c-border); border-radius: var(--r-md); margin-bottom: var(--sp-2); overflow: hidden; background: var(--c-bg-screen); }
.aijob-run.is-err { border-color: color-mix(in srgb, var(--c-err) 40%, transparent); }
.aijob-run-head {
  display: flex; align-items: center; gap: var(--sp-2); width: 100%; flex-wrap: wrap; row-gap: var(--sp-2);
  border: none; background: none; padding: var(--sp-2) var(--sp-3); cursor: pointer;
  font-size: var(--fs-2); color: var(--c-text);
}
.aijob-run-head:hover { background: var(--skin-code-bg); }
.aijob-run-status { width: 16px; height: 16px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: var(--fs-code); color: var(--c-text-on-accent); flex-shrink: 0; }
.aijob-run-status.ok { background: var(--c-ok); }
.aijob-run-status.err { background: var(--c-err); }
.aijob-run-time { font-family: var(--font-mono); flex: 0 0 auto; white-space: nowrap; margin-right: auto; text-align: left; }
.aijob-run-live { flex-shrink: 0; white-space: nowrap; font-size: var(--fs-1); font-weight: var(--fw-semibold); color: var(--c-ok); }
.aijob-run-toggle { color: var(--c-text-dim); font-size: var(--fs-1); flex-shrink: 0; }
/* 行上直出的运行入口（原型 14 屏）：不必展开记录即可跟随/查看运行 */
.aijob-run-open { color: var(--c-accent); font-size: var(--fs-1); flex-shrink: 0; cursor: pointer; }
.aijob-run-open:hover { text-decoration: underline; }
.aijob-run-output {
  margin: 0; padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border);
  font-family: var(--font-mono); font-size: var(--fs-2); line-height: 1.6;
  max-height: 260px; overflow: auto; white-space: pre-wrap; word-break: break-word;
  background: var(--skin-code-bg);
}
.target-inline { display: flex; gap: var(--sp-2); }
.target-inline .form-input { min-width: 0; }
.aijob-run-type {
  font-size: var(--fs-code); color: var(--c-text-mute); border: 1px solid var(--c-border);
  border-radius: var(--r-md); padding: 0 var(--sp-2); flex-shrink: 0;
}
.aijob-run-detail { border-top: 1px solid var(--c-border); }
.aijob-run-detail .aijob-run-output { border-top: none; }
.aijob-run-error { padding: var(--sp-2) var(--sp-3); font-size: var(--fs-2); color: var(--c-err); background: color-mix(in srgb, var(--c-err) 8%, transparent); border-bottom: 1px solid var(--c-border); white-space: pre-wrap; word-break: break-word; }
.aijob-run-steps { list-style: none; margin: 0; padding: var(--sp-2) var(--sp-3); border-bottom: 1px solid var(--c-border); display: flex; flex-direction: column; gap: var(--sp-1); }
.aijob-run-steps li { display: block; font-size: var(--fs-2); }
.aijob-run-steps .s-head { display: flex; gap: var(--sp-2); align-items: baseline; flex-wrap: wrap; }
.aijob-run-steps .s-id { font-weight: var(--fw-semibold); }
.aijob-run-steps .s-status { color: var(--c-ok); }
.aijob-run-steps li.is-fail .s-status { color: var(--c-err); }
.aijob-run-steps .s-uses, .aijob-run-steps .s-dur { color: var(--c-text-mute); }
.aijob-run-steps .s-err { color: var(--c-err); word-break: break-word; }
.aijob-run-steps .s-detail { margin-top: var(--sp-1); }
.aijob-run-steps .s-detail summary { cursor: pointer; color: var(--c-text-mute); }
.aijob-run-steps .s-detail pre { margin: var(--sp-1) 0 var(--sp-2); padding: var(--sp-2); background: var(--skin-code-bg); border-radius: var(--r-sm); white-space: pre-wrap; word-break: break-word; max-height: 320px; overflow: auto; }


/* ===================== 编排工作台（按最新原型 1:1） ===================== */
.jw-page {
  flex: 1; min-height: 0; display: flex; flex-direction: column; overflow: hidden;
  padding: var(--sp-3) var(--page-x) var(--sp-3); box-sizing: border-box;
}
.jw-top { flex: none; display: flex; flex-direction: column; gap: var(--sp-1); margin-bottom: var(--sp-2); }
.jw-crumb { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; font-size: var(--fs-code); color: var(--c-text-mute); }
.jw-crumb a { color: var(--c-text-mute); text-decoration: none; }
.jw-crumb a:hover { color: var(--c-accent); }
.jw-hero { display: flex; align-items: flex-start; gap: var(--sp-4); flex-wrap: wrap; }
.jw-hero-main { min-width: 0; flex: 1; }
.jw-hero h1 { margin: 0; font-size: var(--fs-7); line-height: 1.3; font-weight: var(--fw-semibold); display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; color: var(--c-text); }
.jw-sub { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-mute); line-height: 1.5; overflow-wrap: anywhere; }
.jw-sub code { font-family: var(--font-mono); }
.jw-actions { display: flex; gap: var(--sp-2); flex-wrap: wrap; }
.jw-page .ui-btn.ui-btn--sm { padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); height: var(--ctl-sm); }

.jw-warnings { margin-top: var(--sp-2); border: 1px solid color-mix(in srgb, var(--c-warn) 35%, transparent); background: color-mix(in srgb, var(--c-warn) 10%, transparent); border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); color: var(--c-warn); }
.jw-warnings-head { display: flex; align-items: center; justify-content: space-between; font-weight: var(--fw-semibold); }
.jw-warnings ul { margin: var(--sp-1) 0 0; padding-left: var(--sp-4); line-height: 1.5; }
.jw-x { border: 0; background: none; color: inherit; cursor: pointer; font-size: var(--fs-4); line-height: 1; padding: 0 var(--sp-1); }

.jw-work { flex: 1; min-height: 0; display: grid; grid-template-columns: minmax(0, 1fr) 338px; grid-template-rows: minmax(0, 1fr); gap: var(--sp-3); }
.jw-work > * { min-width: 0; min-height: 0; }
.jw-canvas { display: flex; flex-direction: column; min-height: 0; }
.jw-canvas > .pipe-board { flex: 1; height: 100%; }

/* 模拟运行条 */
.jw-simbar { flex: none; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; padding: var(--sp-2) var(--sp-2); border-top: 1px solid var(--c-border); background: color-mix(in srgb, var(--c-ok) 8%, transparent); font-size: var(--fs-1); }
.jw-simbar.running { background: color-mix(in srgb, var(--c-warn) 10%, transparent); }
.jw-simbar .jw-grow { flex: 1; min-width: 80px; color: var(--c-text-dim); }
.jw-sdot { width: 7px; height: 7px; border-radius: 50%; flex: none; background: var(--c-ok); }
.jw-sdot.warn { background: var(--c-warn); }
.jw-sdot.bad { background: var(--c-err); }

/* 右侧面板 */
.jw-panel { border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen); display: flex; flex-direction: column; min-height: 0; overflow: hidden; }
.jw-tabs { flex: none; display: flex; align-items: center; gap: var(--sp-1); padding: var(--sp-2) var(--sp-2); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); }
.jw-tab { border: 0; background: none; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); color: var(--c-text-mute); cursor: pointer; font-weight: var(--fw-semibold); }
.jw-tab:hover { color: var(--c-text); background: var(--c-bg-hover); }
.jw-tab.on { background: var(--c-bg-screen); color: var(--c-accent); box-shadow: var(--sh-card); }
.jw-panel-body { flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden; overscroll-behavior: contain; }
.jw-panel-body::-webkit-scrollbar { width: 8px; }
.jw-panel-body::-webkit-scrollbar-thumb { background: var(--c-border); border-radius: var(--r-md); }

.jw-sec { padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border); }
.jw-sec h4 { margin: 0 0 var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); color: var(--c-text-dim); letter-spacing: .03em; }
.jw-fields { display: flex; flex-direction: column; gap: var(--sp-2); }
.jw-fld { display: flex; flex-direction: column; gap: var(--sp-1); font-size: var(--fs-1); color: var(--c-text-dim); }
.jw-fld > span { font-weight: var(--fw-semibold); }
.jw-fld small { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.45; }
.jw-input {
  width: 100%; box-sizing: border-box; height: 30px; padding: var(--sp-1) var(--sp-2); border: 1px solid var(--c-border);
  border-radius: var(--r-md); background: var(--c-bg-screen); color: var(--c-text); font-size: var(--fs-1); font-family: inherit; outline: none;
}
.jw-input:focus { border-color: var(--c-accent); }
.jw-input:read-only { opacity: .75; }
.jw-input.mono { font-family: var(--font-mono); }
.jw-row2 { display: grid; grid-template-columns: 1fr 1fr; gap: var(--sp-2); }
.jw-chips { display: flex; flex-wrap: wrap; gap: var(--sp-1); }
.jw-chip { border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); color: var(--c-text-mute); cursor: pointer; }
.jw-chip.on, .jw-chip:hover { border-color: var(--c-accent); color: var(--c-accent); background: var(--c-bg-active); }
.jw-check { display: inline-flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-1); color: var(--c-text); cursor: pointer; }
.jw-hint { margin: 0; font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.55; }
.jw-switch-row { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-2); }
.jw-switch-row b { display: block; font-size: var(--fs-2); color: var(--c-text); }
.jw-switch-row small { display: block; margin-top: var(--sp-1); font-size: var(--fs-code); color: var(--c-text-mute); }
.jw-switch { position: relative; display: inline-flex; align-items: center; cursor: pointer; flex: none; }
.jw-switch input { position: absolute; opacity: 0; width: 0; height: 0; }
.jw-switch-track { width: 34px; height: 19px; border-radius: var(--r-pill); background: var(--c-border); position: relative; transition: background .15s; }
.jw-switch-thumb { position: absolute; left: 2px; top: 2px; width: 15px; height: 15px; border-radius: 50%; background: var(--c-text-on-accent); box-shadow: var(--sh-thumb); transition: transform .15s; }
.jw-switch input:checked + .jw-switch-track { background: var(--c-accent); }
.jw-switch input:checked + .jw-switch-track .jw-switch-thumb { transform: translateX(15px); }
.jw-actions-row { display: flex; gap: var(--sp-2); flex-wrap: wrap; }

/* 检查器：边 / 概览 */
.jw-edge-panel { padding: var(--sp-2) var(--sp-3); display: flex; flex-direction: column; gap: var(--sp-2); align-items: flex-start; }
.jw-edge-head { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; }
.jw-edge-head code { font: var(--fw-semibold) var(--fs-1) var(--font-mono); overflow-wrap: anywhere; }
.jw-kind { display: inline-flex; align-items: center; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); background: var(--tint, var(--pipe-kind-other-bg)); color: var(--tone, var(--pipe-kind-other-fg)); }
.jw-kind.k-decision { --tone: var(--c-warn); --tint: var(--pipe-kind-decision-bg); }
.jw-kind.k-map { --tone: var(--pipe-kind-map-fg); --tint: var(--pipe-kind-map-bg); }
.jw-callout { margin: 0; border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); line-height: 1.5; width: 100%; box-sizing: border-box; }
.jw-callout.err { background: color-mix(in srgb, var(--c-err) 10%, transparent); color: var(--c-err); border: 1px solid color-mix(in srgb, var(--c-err) 25%, transparent); }
.jw-callout.warn { background: color-mix(in srgb, var(--c-warn) 12%, transparent); color: var(--c-warn); border: 1px solid color-mix(in srgb, var(--c-warn) 30%, transparent); }
.jw-callout.ok { background: color-mix(in srgb, var(--c-ok) 9%, transparent); color: var(--c-ok); border: 1px solid color-mix(in srgb, var(--c-ok) 22%, transparent); }
.jw-kvline { margin: 0; display: flex; flex-direction: column; gap: var(--sp-1); font-size: var(--fs-1); color: var(--c-text-dim); }
.jw-kvline code { font: var(--fs-1) var(--font-mono); color: var(--c-text); overflow-wrap: anywhere; }
.jw-overview .jw-empty { padding: var(--sp-5) var(--sp-3); text-align: center; font-size: var(--fs-1); color: var(--c-text-mute); line-height: 1.75; }
.jw-overview .jw-sec { border-top: 1px solid var(--c-border); }
.jw-kv { display: grid; grid-template-columns: 78px minmax(0, 1fr); gap: var(--sp-1) var(--sp-2); margin: 0; font-size: var(--fs-1); }
.jw-kv dt { color: var(--c-text-mute); }
.jw-kv dd { margin: 0; color: var(--c-text); }
.jw-overview .jw-callout { margin-top: var(--sp-2); }
.jw-over-btn { margin-top: var(--sp-2); }

/* 运行 Tab */
.jw-run { padding: var(--sp-2) 0 var(--sp-1); }
.jw-side-card { border: 1px solid var(--c-border); border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2); background: var(--skin-code-bg); margin: 0 var(--sp-3) var(--sp-2); }
.jw-side-head { display: flex; align-items: center; gap: var(--sp-2); margin-bottom: var(--sp-2); }
.jw-eyebrow { font: var(--fw-semibold) var(--fs-code) var(--font-mono); letter-spacing: .09em; color: var(--c-text-mute); }
.jw-next-time { font-size: var(--fs-5); font-weight: var(--fw-semibold); letter-spacing: -.01em; color: var(--c-text); }
.jw-side-sub { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.55; overflow-wrap: anywhere; }
.jw-side-sub code { font-family: var(--font-mono); }
.jw-mini-link { border: 0; background: none; color: var(--c-accent); font-size: var(--fs-code); cursor: pointer; padding: 0; text-decoration: none; }
.jw-mini-link:hover { text-decoration: underline; }
.jw-runlist { display: flex; flex-direction: column; gap: var(--sp-1); }
.jw-runrow { display: flex; align-items: center; gap: var(--sp-2); width: 100%; min-width: 0; overflow: hidden; text-align: left; border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); cursor: pointer; color: var(--c-text); }
.jw-runrow .ui-tag { flex: none; }
.jw-runrow:hover { border-color: var(--c-accent); }
.jw-rdot { width: 7px; height: 7px; border-radius: 50%; flex: none; background: var(--c-ok); }
.jw-rdot.bad { background: var(--c-err); }
.jw-rdot.accent { background: var(--c-accent); }
.jw-rmain { flex: 1; min-width: 0; display: flex; flex-direction: column; line-height: 1.35; }
.jw-rmain b { font-size: var(--fs-1); font-weight: var(--fw-semibold); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.jw-rmain small { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 100%; }
.jw-run-extra { margin: 0 0 var(--sp-1); }
.jw-pre { margin: var(--sp-1) 0 0; padding: var(--sp-2) var(--sp-2); background: var(--skin-code-bg); border: 1px solid var(--c-border); border-radius: var(--r-md); font: var(--fs-code)/1.5 var(--font-mono); white-space: pre-wrap; overflow-wrap: anywhere; max-height: 200px; overflow: auto; }
.jw-delivery-tags { display: flex; flex-wrap: wrap; gap: var(--sp-1); }
.jw-tag { border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-pill); padding: var(--sp-1) var(--sp-2); font: var(--fs-code) var(--font-mono); color: var(--c-text-dim); }
.jw-tag.muted { color: var(--c-text-mute); border-style: dashed; }

.jw-span { flex: 1; }
.spacer { flex: 1; }
.jw-issues-dialog { display: flex; flex-direction: column; gap: var(--sp-2); }
.jw-issue-row { display: flex; align-items: flex-start; gap: var(--sp-2); text-align: left; border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); color: var(--c-text); cursor: pointer; line-height: 1.5; }
.jw-issue-row:hover { border-color: var(--c-accent); }
.jw-issue-k { flex: none; font-weight: var(--fw-semibold); }
.jw-issue-row.err .jw-issue-k { color: var(--c-err); }
.jw-issue-row.warn .jw-issue-k { color: var(--c-warn); }

@media (max-width: 1280px) {
  .jw-work { grid-template-columns: minmax(0, 1fr) 304px; }
}
@media (max-width: 980px) {
  .jw-page { overflow-y: auto; display: block; padding: var(--sp-2) var(--sp-3) var(--sp-4); }
  .jw-work { display: flex; flex-direction: column; height: auto; }
  .jw-canvas { height: 420px; flex: none; }
  .jw-panel { max-height: none; }
  .jw-panel-body { overflow: visible; }
}


/* ===================== 任务列表页（按最新原型 1:1） ===================== */
.ajl-page {
  flex: 1; min-height: 0; display: flex; flex-direction: column; overflow: hidden;
  padding: var(--sp-3) var(--page-x) var(--sp-3); box-sizing: border-box;
}
.ajl-crumb { flex: none; display: flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-code); color: var(--c-text-mute); margin-bottom: var(--sp-1); }
.ajl-hero { flex: none; display: flex; align-items: flex-start; gap: var(--sp-4); flex-wrap: wrap; margin-bottom: var(--sp-2); }
.ajl-hero-main { min-width: 0; flex: 1; }
.ajl-hero h1 { margin: 0; font-size: var(--fs-7); line-height: 1.3; font-weight: var(--fw-semibold); letter-spacing: -.01em; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; color: var(--c-text); }
.ajl-sub { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-mute); line-height: 1.5; }
.ajl-pill-dot { width: 5px; height: 5px; border-radius: 50%; background: currentColor; display: inline-block; }
.ajl-hero-actions { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; }
.ajl-page .ui-btn { height: 30px; padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); border-radius: var(--r-md); gap: var(--sp-1); }
.ajl-page .ui-btn--sm { height: 26px; padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); }
.ajl-btn-ic { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; flex: none; }
.ajl-page .ui-btn--primary:hover:not(:disabled) { filter: brightness(.94); }
.ajl-search { position: relative; display: flex; align-items: center; }
.ajl-search svg { position: absolute; left: 8px; width: 13px; height: 13px; color: var(--c-text-mute); pointer-events: none; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; }
.ajl-search input { width: 186px; height: 30px; border: 1px solid var(--c-border); border-radius: var(--r-md); background: var(--c-bg-screen); padding: var(--sp-1) var(--sp-2) var(--sp-1) var(--sp-6); font-size: var(--fs-1); color: var(--c-text); outline: none; }
.ajl-search input:focus { border-color: var(--c-accent); }

.ajl-observer { flex: none; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; margin-bottom: var(--sp-2); padding: var(--sp-2) var(--sp-2); border: 1px solid var(--c-border); border-radius: var(--r-lg); background: var(--skin-code-bg); }
.ajl-observer .oh-icon { width: 26px; height: 26px; flex: none; border-radius: var(--r-md); display: grid; place-items: center; background: var(--c-bg-active, var(--skin-code-bg)); color: var(--c-accent); }
.ajl-observer .oh-icon svg { width: 15px; height: 15px; }
.ajl-observer .oh-text { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: var(--sp-1); }
.ajl-observer .oh-text b { font-size: var(--fs-1); color: var(--c-text); }
.ajl-observer .oh-text span { font-size: var(--fs-code); line-height: 1.5; color: var(--c-text-mute); }

.ajl-work { flex: 1; min-height: 0; display: grid; grid-template-columns: minmax(0, 1fr) 338px; grid-template-rows: minmax(0, 1fr); gap: var(--sp-3); }
.ajl-work > * { min-width: 0; min-height: 0; }
.ajl-work.solo { grid-template-columns: minmax(0, 1fr); }
.ajl-card { background: var(--c-bg-screen); border: 1px solid var(--c-border); border-radius: var(--r-xl); box-shadow: var(--sh-card); display: flex; flex-direction: column; min-height: 0; overflow: hidden; }

/* 列表卡 */
.ajl-list-head { flex: none; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; padding: var(--sp-2) var(--sp-3); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); }
.ajl-eyebrow { font: var(--fw-semibold) var(--fs-code) var(--font-mono); letter-spacing: .09em; color: var(--c-text-mute); text-transform: uppercase; }
.ajl-list-count { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); }
.ajl-sort { font-size: var(--fs-code); color: var(--c-text-mute); margin-left: auto; display: inline-flex; align-items: center; gap: var(--sp-1); }
.ajl-trow-cols {
  flex: none; display: grid; grid-template-columns: 26px minmax(0, 1fr) 116px 104px 106px 32px; gap: var(--sp-2); align-items: center;
  padding: var(--sp-1) var(--sp-3); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg);
  font: var(--fw-semibold) var(--fs-code) var(--font-mono); letter-spacing: .05em; color: var(--c-text-mute);
}
.ajl-list-body { flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden; }
.ajl-list-body::-webkit-scrollbar { width: 8px; }
.ajl-list-body::-webkit-scrollbar-thumb { background: var(--c-border); border-radius: var(--r-md); }
.ajl-empty { padding: var(--sp-7) var(--sp-4); text-align: center; color: var(--c-text-mute); font-size: var(--fs-2); line-height: 1.8; }
.ajl-trow {
  display: grid; grid-template-columns: 26px minmax(0, 1fr) 116px 104px 106px 32px; gap: var(--sp-2); align-items: center;
  padding: var(--sp-2) var(--sp-3); border-bottom: 1px solid var(--c-border); cursor: pointer; position: relative;
}
.ajl-trow:hover { background: var(--skin-code-bg); }
.ajl-trow.on { background: var(--c-bg-active, var(--skin-code-bg)); }
.ajl-trow.on::before { content: ""; position: absolute; left: 0; top: 8px; bottom: 8px; width: 2px; border-radius: var(--r-sm); background: var(--c-accent); }
.ajl-trow.dim { opacity: .64; }
.ajl-ic { width: 26px; height: 26px; border-radius: var(--r-md); display: grid; place-items: center; background: var(--skin-code-bg); color: var(--c-accent); }
.ajl-ic svg, .ajl-rp-ic svg { width: 14px; height: 14px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
.ajl-ic.spark, .ajl-rp-ic.spark { background: var(--c-bg-active, var(--skin-code-bg)); color: var(--c-accent); }
.ajl-name { min-width: 0; display: flex; flex-direction: column; gap: var(--sp-1); }
.ajl-name b { font-size: var(--fs-2); font-weight: var(--fw-semibold); display: flex; align-items: center; gap: var(--sp-1); min-width: 0; }
.ajl-name-txt { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-pub { font: var(--fw-semibold) var(--fs-code) var(--font-mono); color: var(--c-accent); border: 1px solid var(--c-accent); border-radius: var(--r-sm); padding: 0 var(--sp-1); flex: none; opacity: .8; }
.ajl-prompt { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-freq, .ajl-next, .ajl-status { min-width: 0; display: flex; flex-direction: column; gap: var(--sp-1); }
.ajl-freq b, .ajl-next b { font-size: var(--fs-code); font-weight: var(--fw-semibold); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text); }
.ajl-freq code { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-next small, .ajl-status small { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-status { align-items: flex-start; }
.ajl-trow .ui-tag { font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); }
.ajl-trow .ajl-switch { justify-self: center; }
.ajl-switch { border: 0; background: transparent; padding: 0; display: inline-flex; align-items: center; cursor: pointer; }
.ajl-switch:disabled { opacity: .55; cursor: wait; }
.ajl-switch-track { width: 30px; height: 17px; border-radius: var(--r-pill); background: var(--c-border); position: relative; transition: background .15s; display: block; }
.ajl-switch-thumb { position: absolute; left: 2px; top: 2px; width: 13px; height: 13px; border-radius: 50%; background: var(--c-text-on-accent); box-shadow: var(--sh-thumb); transition: transform .15s; display: block; }
.ajl-switch.on .ajl-switch-track { background: var(--c-accent); }
.ajl-switch.on .ajl-switch-thumb { transform: translateX(13px); }
.ajl-list-foot { flex: none; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border); background: var(--skin-code-bg); font-size: var(--fs-code); color: var(--c-text-mute); }
.ajl-list-foot b { color: var(--c-text); font-weight: var(--fw-semibold); }

/* 右栏 */
.ajl-right { display: flex; flex-direction: column; min-height: 0; overflow: hidden; }
.ajl-rp-head { flex: none; padding: var(--sp-2) var(--sp-3) var(--sp-2); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); }
.ajl-rp-task { display: flex; align-items: flex-start; gap: var(--sp-2); }
.ajl-rp-ic { width: 28px; height: 28px; border-radius: var(--r-md); display: grid; place-items: center; background: var(--skin-code-bg); color: var(--c-accent); flex: none; }
.ajl-rp-title { min-width: 0; flex: 1; }
.ajl-rp-title b { display: block; font-size: var(--fs-2); font-weight: var(--fw-semibold); line-height: 1.35; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text); }
.ajl-rp-meta { display: flex; align-items: center; gap: var(--sp-1); flex-wrap: wrap; margin-top: var(--sp-1); }
.ajl-rp-meta .ui-tag { font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); }
.ajl-rp-meta code { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); background: var(--c-bg-screen); border: 1px solid var(--c-border); border-radius: var(--r-sm); padding: var(--sp-1) var(--sp-1); }
.ajl-tabs { flex: none; display: flex; align-items: center; gap: var(--sp-1); padding: var(--sp-1) var(--sp-2); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); }
.ajl-tab { border: 0; background: none; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); color: var(--c-text-mute); font-weight: var(--fw-semibold); display: inline-flex; align-items: center; gap: var(--sp-1); cursor: pointer; }
.ajl-tab:hover { color: var(--c-text); }
.ajl-tab.on { background: var(--c-bg-screen); color: var(--c-accent); box-shadow: var(--sh-card); }
.ajl-tab .cnt { font: var(--fs-code) var(--font-mono); background: var(--c-border); color: var(--c-text-mute); border-radius: var(--r-md); padding: 0 var(--sp-1); }
.ajl-tab.on .cnt { background: var(--c-bg-active, var(--skin-code-bg)); color: var(--c-accent); }
.ajl-rp-body { flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden; overscroll-behavior: contain; }
.ajl-rp-body::-webkit-scrollbar { width: 8px; }
.ajl-rp-body::-webkit-scrollbar-thumb { background: var(--c-border); border-radius: var(--r-md); }
.ajl-rp-empty { padding: var(--sp-6) var(--sp-3); text-align: center; color: var(--c-text-mute); font-size: var(--fs-1); line-height: 1.8; }
.ajl-sec { padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border); }
.ajl-sec:first-child { border-top: 0; }
.ajl-sec h4 { margin: 0 0 var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); letter-spacing: .03em; color: var(--c-text-mute); display: flex; align-items: center; gap: var(--sp-2); }
.ajl-sec h4 .hint { font: var(--fw-regular) var(--fs-code) var(--c-text-mute); letter-spacing: 0; margin-left: auto; }
.ajl-stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--sp-2); }
.ajl-stat { border: 1px solid var(--c-border); background: var(--skin-code-bg); border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2); min-width: 0; }
.ajl-stat b { display: block; font-size: var(--fs-4); font-weight: var(--fw-semibold); line-height: 1.25; white-space: nowrap; color: var(--c-text); }
.ajl-stat small { display: block; font-size: var(--fs-code); color: var(--c-text-mute); margin-top: var(--sp-1); }
.ajl-tl { display: flex; flex-direction: column; gap: var(--sp-1); }
.ajl-tl-item { display: flex; align-items: flex-start; gap: var(--sp-2); border: 1px solid var(--c-border); background: var(--skin-code-bg); border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); }
.ajl-tl-dot { width: 7px; height: 7px; border-radius: 50%; margin-top: var(--sp-1); flex: none; background: var(--c-ok); }
.ajl-tl-dot.skip { background: var(--c-border); }
.ajl-tl-dot.err { background: var(--c-err); }
.ajl-tl-dot.run { background: var(--c-accent); }
.ajl-tl-main { min-width: 0; flex: 1; display: flex; flex-direction: column; line-height: 1.35; }
.ajl-tl-main b { font: var(--fw-semibold) var(--fs-1) var(--font-mono); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text); }
.ajl-tl-main small { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-tl-dur { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); flex: none; margin-top: var(--sp-1); }
.ajl-note { border-radius: var(--r-lg); background: var(--skin-code-bg); border: 1px solid var(--c-border); color: var(--c-text-dim); font-size: var(--fs-code); line-height: 1.55; padding: var(--sp-2) var(--sp-2); }
.ajl-runlist { display: flex; flex-direction: column; gap: var(--sp-1); }
.ajl-runitem { display: flex; align-items: center; gap: var(--sp-2); width: 100%; text-align: left; border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); cursor: pointer; min-width: 0; overflow: hidden; }
.ajl-runitem:hover { border-color: var(--c-accent); }
.ajl-ri-dot { width: 6px; height: 6px; border-radius: 50%; flex: none; background: var(--c-ok); }
.ajl-ri-dot.fail { background: var(--c-err); }
.ajl-ri-dot.run { background: var(--c-accent); }
.ajl-ri-main { min-width: 0; flex: 1; display: flex; flex-direction: column; line-height: 1.35; }
.ajl-ri-main b { font-size: var(--fs-code); font-weight: var(--fw-semibold); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--c-text); }
.ajl-ri-main small { font-size: var(--fs-code); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ajl-runitem .ui-tag { font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); flex: none; }
.ajl-promptbox { border: 1px solid var(--c-border); background: var(--skin-code-bg); border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-code); line-height: 1.65; color: var(--c-text-dim); white-space: pre-wrap; max-height: 180px; overflow: auto; }
.ajl-kv { display: grid; grid-template-columns: 66px minmax(0, 1fr); gap: var(--sp-1) var(--sp-2); margin: 0; font-size: var(--fs-code); }
.ajl-kv dt { color: var(--c-text-mute); }
.ajl-kv dd { margin: 0; color: var(--c-text); overflow-wrap: anywhere; }
.ajl-kv code { font-family: var(--font-mono); }
.ajl-tags { display: flex; flex-wrap: wrap; gap: var(--sp-1); }
.ajl-tag { border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-pill); padding: var(--sp-1) var(--sp-2); font: var(--fs-code) var(--font-mono); color: var(--c-text-dim); }
.ajl-tag.muted { border-style: dashed; color: var(--c-text-mute); }
.ajl-rp-note { margin: var(--sp-2) 0 0; font-size: var(--fs-code); line-height: 1.55; color: var(--c-text-mute); }
.ajl-rp-foot { flex: none; display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-2); border-top: 1px solid var(--c-border); background: var(--skin-code-bg); }
.ajl-rp-foot .ui-btn { height: 30px; }
.ajl-rp-foot .ui-btn:not(.ajl-open-link) { flex: 1; }
.ajl-rp-foot .ajl-open-link { width: 30px; padding: 0; flex: none; }

@media (max-width: 1280px) {
  .ajl-work { grid-template-columns: minmax(0, 1fr) 304px; }
  .ajl-trow-cols, .ajl-trow { grid-template-columns: 26px minmax(0, 1fr) 106px 96px 96px 32px; }
}
@media (max-width: 1180px) {
  .ajl-page { overflow-y: auto; display: block; padding: var(--sp-3) var(--sp-4) var(--sp-4); }
  .ajl-work { display: flex; flex-direction: column; height: auto; }
  .ajl-list-body { overflow: visible; }
  .ajl-right { min-height: 420px; }
}
@media (max-width: 720px) {
  .ajl-page { padding: var(--sp-2) var(--sp-3) var(--sp-4); }
  .ajl-trow-cols { display: none; }
  .ajl-trow { grid-template-columns: 26px minmax(0, 1fr) 88px 32px; row-gap: var(--sp-1); padding: var(--sp-2) var(--sp-2); }
  .ajl-freq, .ajl-next { display: none; }
  .ajl-status { align-items: flex-end; }
  .ajl-hero h1 { font-size: var(--fs-6); }
  .ajl-search input { width: 132px; }
}
@media (max-width: 640px) {
  .ajl-trow { grid-template-columns: 24px minmax(0, 1fr) auto 30px; }
  .ajl-status small { display: none; }
}

</style>
