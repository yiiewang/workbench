<script setup lang="ts">
// AI 定时任务主区域：未选中时是任务列表，?id= 进详情编辑 + 执行历史。
// 任务列表同样在侧栏（AiJobsSidebar），选中经 route query ?id= 同步。
// 表单校验/提交体、执行记录分别在 composables/useAIJobForm、useJobRuns；
// 运行视图是独立证据页 /runs/:id（components/pipeline/PipelineRunView），本文件只负责跳转。
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  listAIJobs, createAIJob, updateAIJob, deleteAIJob, runAIJob, listAIJobRuns,
  type AIJob, type AIJobRun,
} from '../api/aiJobs'
import CcTokenInput from '../components/ui/CcTokenInput.vue'
import { runPipeline } from '../api/pipelines'
import { showToast, errMsg, formatDuration } from '../lib/common'
import { cronNextLabel } from '../lib/cronNext'
import { JOB_TEMPLATES, useAIJobForm, emptyAIJobForm, CRON_PRESETS } from '../composables/useAIJobForm'
import { useJobRuns } from '../composables/useJobRuns'
import PageTopbar from '../components/shell/PageTopbar.vue'
import PipelineBoard from '../components/pipeline/PipelineBoard.vue'
import { confirmAction } from '../lib/confirm'

const route = useRoute()
const router = useRouter()

const jobs = ref<AIJob[]>([])
const saving = ref(false)
// 保存期提示（结构合法但形态可疑，不阻断保存）：随保存结果返回，切换任务时清空
const formWarnings = ref<string[]>([])
// 列表搜索（原型 13 topbar 搜索框）：按名称 / 指令文本真过滤
const jobQuery = ref('')

// 列表视图：当前悬停/选中的任务 id（驱动右侧 run-panel）
const hoverJobId = ref<number | null>(null)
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
  formWarnings.value = []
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
      // replace：这一次跳转是「进任务」的副作用，返回时不该再回到运行页
      const live = runs.value.find(r => r.status === 'running' && r.pipelineRunId)
      if (live?.pipelineRunId) openRun(live.pipelineRunId, true)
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
      formWarnings.value = data.warnings || []
      showToast(formWarnings.value.length ? `已创建，${formWarnings.value.length} 条建议待检查` : '已创建，下一分钟生效')
      await loadJobs()
      router.replace({ query: { id: String(data.id) } })
    } else if (typeof selected.value === 'number') {
      const data = await updateAIJob(selected.value, body)
      formWarnings.value = data.warnings || []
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

// 详情页头部标题/说明：新建、编辑两种形态共用一处（运行视图已独立成 /runs/:id）
const headTitle = computed(() =>
  selected.value === 'new' ? '新建定时任务' : (form.value.name || '定时任务'))
const headSubtitle = computed(() => {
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
            <!-- 图标按目标类型区分：pipeline = 流程图节点，ai = 星芒；配色仍由状态类切换 -->
            <span class="aj-icon" :class="[jobIconClass(j), j.targetType === 'pipeline' ? 'flow' : 'ai']">
              <svg v-if="j.targetType === 'pipeline'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="3" width="7" height="7" rx="1.8" />
                <rect x="14" y="14" width="7" height="7" rx="1.8" />
                <path d="M10 6.5h3.2A2.8 2.8 0 0 1 16 9.3V14" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
                <path d="M11 3.6l1.5 4.1 4.1 1.5-4.1 1.5L11 14.8 9.5 10.7 5.4 9.2l4.1-1.5z" />
                <path d="M17.4 14.6l.7 1.9 1.9.7-1.9.7-.7 1.9-.7-1.9-1.9-.7 1.9-.7z" />
              </svg>
            </span>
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
            <div class="cell"><b>{{ lastSteps.length }} 步</b><span>步骤进度</span></div>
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
      </div>
    </PageTopbar>

    <div class="aijobs-scroll">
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
          <!-- 保存期建议：结构合法但形态可疑（同一封邮件拆成多个步骤 / prompt 里的死占位符） -->
          <div v-if="formWarnings.length" class="aijob-warnings">
            <div class="aijob-warnings-head">
              <span>建议检查（已保存，不影响本次保存）</span>
              <button type="button" class="aijob-warnings-close" @click="formWarnings = []">×</button>
            </div>
            <ul>
              <li v-for="(w, i) in formWarnings" :key="i">{{ w }}</li>
            </ul>
          </div>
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
                  :title="r.status === 'running' ? '跟随本次运行' : '查看运行日志'"
                  @click.stop="openRun(r.pipelineRunId!)"
                >{{ r.status === 'running' ? '跟随本次运行 ↗' : '查看运行 ↗' }}</span>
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
  display: flex; align-items: center; gap: 10px; width: 100%; flex-wrap: wrap; row-gap: 6px;
  border: none; background: none; padding: 8px 12px; cursor: pointer;
  font-size: 12px; color: var(--text);
}
.aijob-run-head:hover { background: var(--code-bg); }
.aijob-run-status { width: 16px; height: 16px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 10px; color: #fff; flex-shrink: 0; }
.aijob-run-status.ok { background: var(--dw-ok); }
.aijob-run-status.err { background: var(--dw-err); }
.aijob-run-time { font-family: var(--mono, monospace); flex: 0 0 auto; white-space: nowrap; margin-right: auto; text-align: left; }
.aijob-run-live { flex-shrink: 0; white-space: nowrap; font-size: 11px; font-weight: 600; color: var(--dw-ok, #0b7a55); }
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

</style>
