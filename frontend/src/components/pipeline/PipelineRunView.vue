<script setup lang="ts">
// 编排运行视图（证据面）：一次运行自足的读环境 —— 流程图 + 节点详情 + 运行日志。
// 数据全部来自 GET /api/pipeline/runs/{id}（definition / steps / status 都随运行行下发），
// 不依赖任务列表与任务表单：收件箱、审计、邮件里的深链都指向这里。
// 运行中改走 SSE 跟随；选中节点由父级（URL 的 node 参数）传入，保证可刷新、可分享。
import { computed, nextTick, onActivated, onBeforeUnmount, onDeactivated, ref, watch } from 'vue'
import {
  getPipelineRun, streamPipelineRun,
  type PipelineGraphStep, type PipelineRun, type PipelineRunMeta, type PipelineStepResult,
} from '../../api/pipelines'
import { copyToClipboard, formatDuration, formatElapsed, prettyJson, showToast } from '../../lib/common'
import { renderMarkdown } from '../../lib/markdownRenderer'
import { conditionVerdict, filePathOf, fileToolName } from '../../lib/pipelineView'
import { useNow } from '../../composables/useNow'
import PipelineBoard from './PipelineBoard.vue'
import Tag from '../ui/Tag.vue'
import Button from '../ui/Button.vue'

const props = defineProps<{
  runId: string
  /** 选中的节点 id（URL 的 node 参数） */
  node?: string
}>()
const emit = defineEmits<{
  'update:node': [id: string]
  meta: [meta: PipelineRunMeta]
}>()

const loading = ref(true)
const loadError = ref('')
const definition = ref('')
const runName = ref('')
const runStatus = ref<'' | 'running' | 'done' | 'failed'>('')
const runError = ref('')
const runSteps = ref<PipelineStepResult[]>([])
const startedAt = ref('')
const streaming = ref(false)
const jsonView = ref(false)

const totalSteps = computed(() => runSteps.value.length)
/** 真正跑完的步骤：跳过（if/when/上游失败）不算完成，单独由 skippedCount 展示 */
const doneSteps = computed(() =>
  runSteps.value.filter(s => s.status === 'ok' || s.status === 'failed').length)
const failedStep = computed(() => runSteps.value.find(s => s.status === 'failed'))
const failedCount = computed(() => runSteps.value.filter(s => s.status === 'failed').length)
/** 被 if / when / 上游失败关掉的步骤数：顶栏与总览都要能一眼看到分支被关掉 */
const skippedCount = computed(() => runSteps.value.filter(s => s.status === 'skipped').length)
/** 摘要用总耗时：每步耗时之和（步骤串并行不细分，够表达「这次跑了多久」） */
const runDurationMs = computed(() =>
  runSteps.value.reduce((sum, s) => sum + (s.durationMs || 0), 0))
const runStatusLabel = computed(() =>
  runStatus.value === 'running' ? '运行中' : runStatus.value === 'done' ? '已完成' : runStatus.value === 'failed' ? '失败' : '')

function pushMeta() {
  emit('meta', {
    name: runName.value,
    status: runStatus.value,
    error: runError.value,
    startedAt: startedAt.value,
    done: doneSteps.value,
    total: totalSteps.value,
  })
}

// ---------- 节点选中与详情 ----------

const parsedSteps = computed<PipelineGraphStep[]>(() => {
  try {
    const obj = JSON.parse(definition.value || '{}')
    if (!Array.isArray(obj?.steps)) return []
    return obj.steps.map((s: any) => ({
      id: String(s?.id || ''),
      uses: String(s?.uses || ''),
      needs: Array.isArray(s?.needs) ? s.needs.map(String) : undefined,
      when: String(s?.when || ''),
      if: String(s?.if || ''),
      retry: Number(s?.retry) || 0,
      with: s?.with,
    }))
  } catch { return [] }
})

const inspectedStep = computed<PipelineGraphStep | null>(() => {
  const id = props.node
  if (!id) return null
  return parsedSteps.value.find(s => s.id === id) || null
})
const inspected = computed(() => {
  const step = inspectedStep.value
  if (!step) return null
  return { step, result: runSteps.value.find(s => s.id === step.id) }
})
/** 未选中节点时的步骤清单：按定义里的步骤顺序对齐运行结果，定义缺失时退回运行步骤本身 */
const runStepRows = computed(() => {
  const base = parsedSteps.value.length
    ? parsedSteps.value.map(s => ({ id: s.id, uses: s.uses }))
    : runSteps.value.map(s => ({ id: s.id, uses: s.uses || '' }))
  return base.map((s) => {
    const r = runSteps.value.find(x => x.id === s.id)
    return { ...s, status: r?.status || 'pending', durationMs: r?.durationMs || 0 }
  })
})

const inspectedRunning = computed(() => inspected.value?.result?.status === 'running')
const nowMs = useNow(() => inspectedRunning.value)
const needsText = computed(() => {
  const n = inspected.value?.step.needs
  if (n === undefined) return '默认：依赖前一步'
  if (!n.length) return '[]（无依赖，可并行）'
  return n.join('、')
})

// ---------- 分支与文件证据：Inspector 要能自解释「为什么跳过 / 落到哪 / 判定读什么」 ----------

/** condition/* 的 {pass, reason}：判定值 + 原因，直接展示，不用点开输出 JSON */
const inspectedVerdict = computed(() => {
  if (!inspected.value?.step.uses.startsWith('condition/')) return null
  return conditionVerdict(inspected.value.result?.output)
})
const inspectedSkip = computed(() => {
  const r = inspected.value?.result
  if (!r || r.status !== 'skipped') return null
  return { by: r.skippedBy || '', reason: r.skipReason || '' }
})
/** 文件步骤的落盘/读取路径：运行后是展开 run.* 的真实路径，未运行回退 with.path */
const inspectedPath = computed(() => {
  const step = inspected.value?.step
  if (!step || !fileToolName(step.uses)) return ''
  return filePathOf(step.with, inspected.value?.result?.output)
})

function selectNode(id: string) {
  emit('update:node', id || '')
  logFilter.value = id || ''
}

// ---------- 日志 ----------

interface LogChunk { step: string; text: string }
const runLog = ref<LogChunk[]>([])
const logFilter = ref('')
const consoleEl = ref<HTMLElement | null>(null)
const runLogPinned = ref(true)
const consoleCollapsed = ref(false)
const piTab = ref<'output' | 'log'>('output')
const logEl = ref<HTMLElement | null>(null)
const logPinned = ref(true)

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
const logsByStep = computed(() => {
  const out: Record<string, string> = {}
  for (const c of runLog.value) out[c.step] = (out[c.step] || '') + c.text
  return out
})
const inspectedLog = computed(() => {
  const id = inspected.value?.step.id
  return (id ? logsByStep.value[id] : '') || ''
})

function logsFromSteps(steps?: PipelineStepResult[]): LogChunk[] {
  return (steps || []).filter(s => s.log).map(s => ({ step: s.id, text: s.log as string }))
}

// ---------- 取数与订阅 ----------

let streamAbort: AbortController | null = null

function stopStream() {
  streamAbort?.abort()
  streamAbort = null
  streaming.value = false
}
onBeforeUnmount(stopStream)
// 页面被 KeepAlive 缓存：离开时断流（否则后台一直挂 SSE），回来时若仍在跑就重新跟上
onDeactivated(stopStream)
onActivated(() => {
  if (props.runId && runStatus.value === 'running' && !streaming.value) openStream(props.runId)
})

function applyRun(run: PipelineRun) {
  // SSE 运行中快照只有 status/steps（name / definition / startedAt / error 为空），
  // 不能整体覆盖——否则一进运行中，流程图拿到的定义被冲成 {}，直接「没有可渲染的步骤」。
  // 有值才覆盖；终态后端会推归档整行（带 definition 与 error）。
  runStatus.value = run.status
  if (run.name) runName.value = run.name
  if (run.error) runError.value = run.error
  if (run.startedAt) startedAt.value = run.startedAt
  runSteps.value = run.steps || []
  if (run.definition !== undefined && run.definition !== null) {
    const def = run.definition
    definition.value = typeof def === 'string' ? def : JSON.stringify(def ?? {}, null, 2)
  }
  pushMeta()
}

/**
 * 未指定节点时自动落到一个"有话可说"的步骤：优先失败步（跳进来就看哪里断了），
 * 否则最后一个已执行的步骤。空着不选会让右栏整列空白，等于白占 1/4 屏。
 */
function selectDefaultStep() {
  if (props.node) return
  const target = failedStep.value
    || [...runSteps.value].reverse().find(s => s.status !== 'pending')
  if (target) emit('update:node', target.id)
}

async function load(runId: string, retry = 0) {
  stopStream()
  if (retry === 0) {
    // 切到另一次运行：先清掉上一次的名称 / 定义 / 错误，避免残留在界面上
    runName.value = ''
    definition.value = ''
    runStatus.value = ''
    runError.value = ''
    startedAt.value = ''
    runSteps.value = []
    runLog.value = []
  }
  loading.value = true
  loadError.value = ''
  try {
    const run = await getPipelineRun(runId)
    if (runId !== props.runId) return
    applyRun(run)
    runLog.value = logsFromSteps(run.steps)
    if (run.status === 'running') {
      openStream(runId, run.steps)
    } else {
      selectDefaultStep()
    }
  } catch (e: any) {
    // 刚触发的运行在 job_runs 落库与 pipeline_runs 可读之间有短暂竞态：重试几次再报错
    if (retry < 3) {
      await new Promise(r => setTimeout(r, 400))
      if (runId === props.runId) return load(runId, retry + 1)
      return
    }
    if (runId === props.runId) loadError.value = e?.message || '加载运行详情失败'
  } finally {
    if (runId === props.runId) loading.value = false
  }
}

/** 建立 SSE 订阅：一次连接同时驱动 DAG 快照与合并日志 */
function openStream(runId: string, initialSteps?: PipelineStepResult[]) {
  stopStream()
  const ac = new AbortController()
  streamAbort = ac
  streaming.value = true
  if (initialSteps) runSteps.value = initialSteps
  streamPipelineRun(runId, {
    signal: ac.signal,
    onProgress: (r) => {
      if (props.runId !== runId) return
      applyRun(r)
      // 终态快照带全量日志：用它替换增量累积，补齐可能被丢弃的块
      if (r.status !== 'running') {
        runLog.value = logsFromSteps(r.steps)
        selectDefaultStep()
      }
    },
    onLog: (ev) => {
      if (props.runId !== runId || !ev.step) return
      // reset = 订阅回放：该步已有日志整体替换，避免刷新后重复追加
      if (ev.reset) runLog.value = runLog.value.filter(c => c.step !== ev.step)
      runLog.value.push({ step: ev.step, text: ev.text })
    },
  })
    .catch(async () => {
      // 断流兜底：拉一次最终详情补齐（非 end 结束 = 连接异常中断）
      if (props.runId !== runId) return
      try {
        const detail = await getPipelineRun(runId)
        applyRun(detail)
        if (detail.status !== 'running') runLog.value = logsFromSteps(detail.steps)
      } catch { /* 静默：保留已有快照 */ }
    })
    .finally(() => {
      if (streamAbort === ac) {
        streamAbort = null
        streaming.value = false
      }
    })
}

/** 跟随最新：断流或落后时手动重连（重连即回放当前快照与日志） */
function followLatest() {
  if (props.runId) openStream(props.runId)
}
defineExpose({ followLatest })

watch(() => props.runId, (id) => { if (id) load(id) }, { immediate: true })
// 注：不要把 load 直接交给 watch——第二个参数是旧值，会被当成重试次数

// ---------- 滚动与复制 ----------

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

function pretty(v: unknown): string {
  if (v === undefined || v === null) return '—'
  if (typeof v === 'string') return v
  return prettyJson(v)
}
// 输出与错误分开呈现：运行中显示尝试次数 + 本地走秒，失败才展示错误文本
const inspectedOutput = computed(() => {
  const r = inspected.value?.result
  if (!r) return '（无运行结果）'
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

// ---------- 输出：markdown 与纯文本分流 ----------
// 模型输出本身就是 markdown（标题/列表/代码块/链接），按渲染结果展示；
// 错误、运行进度、非字符串输出（JSON/数组）仍走等宽 pre——这些渲染成 md 反而更难读。
const outputMode = computed<'md' | 'plain' | 'error'>(() => {
  const r = inspected.value?.result
  if (!r) return 'plain'
  if (r.status === 'pending' || r.status === 'running') return 'plain'
  if (r.status === 'failed' || r.error) return 'error'
  if (typeof r.output !== 'string') return 'plain'
  return 'md'
})
const outputHtml = computed(() => renderMarkdown(inspectedOutput.value))

// ---------- 参数 with：默认折叠 ----------
// 长 prompt 常驻展开能占掉半屏，把输出区压到只剩一百多像素；折叠后只留一行摘要。
const withOpen = ref(false)
const withSummary = computed(() => {
  const w = inspected.value?.step.with
  if (w === undefined || w === null) return '（无参数）'
  if (typeof w === 'string') return `${w.length} 字`
  if (Array.isArray(w)) return `${w.length} 项`
  if (typeof w === 'object') {
    const keys = Object.keys(w as Record<string, unknown>)
    return keys.length ? keys.slice(0, 3).join(' · ') + (keys.length > 3 ? ' …' : '') : '（空对象）'
  }
  return String(w)
})
watch(() => inspected.value?.step.id, () => { withOpen.value = false })

// ---------- 右栏宽度：默认 6:4，拖过之后按像素记住 ----------
// inspW = 0 表示没拖过，交给 CSS 的 6fr : 4fr 按比例分配；
// 一旦拖过就改成固定像素，窗口变化不再跳回比例（用户明确要了这个宽度）。
// 键名带 v2：上一版默认是 380px，若本地存过旧值会盖掉新的 6:4 比例
const INSP_W_KEY = 'wb-run-insp-w2'
const inspW = ref(Number(localStorage.getItem(INSP_W_KEY)) || 0)
const inspEl = ref<HTMLElement | null>(null)

function startResizeInsp(e: MouseEvent) {
  const startX = e.clientX
  // 首次拖拽时先量当前比例宽度，避免从 0 起跳
  const startW = inspW.value || inspEl.value?.clientWidth || 380
  const root = (e.currentTarget as HTMLElement | null)?.closest('.run-view') as HTMLElement | null
  // 上界：不超过 60% 宽，也不把画布挤到 420px 以下
  const maxW = root ? Math.max(320, Math.min(root.clientWidth * 0.6, root.clientWidth - 420)) : 560
  const move = (ev: MouseEvent) => {
    // 右栏贴右，向左拖 = 变宽
    inspW.value = Math.min(maxW, Math.max(320, startW + (startX - ev.clientX)))
  }
  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
    try { localStorage.setItem(INSP_W_KEY, String(inspW.value)) } catch { /* 隐私模式忽略 */ }
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}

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

// ---------- 日志区高度：可拖拽，记住上一次 ----------
const LOG_H_KEY = 'wb-run-log-h'
const logH = ref(Number(localStorage.getItem(LOG_H_KEY)) || 226)

function startResize(e: MouseEvent) {
  const startY = e.clientY
  const startH = logH.value
  const root = (e.currentTarget as HTMLElement | null)?.closest('.run-view') as HTMLElement | null
  // 上界留出画布最小高度，避免把流程图拖没
  const maxH = root ? Math.max(160, root.clientHeight - 220) : 600
  const move = (ev: MouseEvent) => {
    logH.value = Math.min(maxH, Math.max(120, startH - (ev.clientY - startY)))
  }
  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
    try { localStorage.setItem(LOG_H_KEY, String(logH.value)) } catch { /* 隐私模式忽略 */ }
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}
</script>

<template>
<div class="run-view" :style="{ '--log-h': logH + 'px', '--insp-w': inspW ? inspW + 'px' : undefined }">
  <div v-if="loadError" class="rv-error">
    {{ loadError }}
  </div>
  <template v-else>
    <div class="pipe-main">
      <PipelineBoard
        v-model="definition" v-model:json="jsonView" :steps="runSteps"
        :selected="node || ''" readonly @update:selected="selectNode"
      >
        <template #tools>
          <Tag v-if="streaming" tone="info" dot>运行中</Tag>
          <Tag v-if="totalSteps">{{ doneSteps }} / {{ totalSteps }} 步完成</Tag>
          <Tag v-if="skippedCount" :title="`${skippedCount} 个步骤被 if / when / 上游失败关掉`">跳过 {{ skippedCount }} 步</Tag>
          <Tag v-if="runStatusLabel" :tone="runStatus === 'failed' ? 'err' : 'neutral'">{{ runStatusLabel }}</Tag>
        </template>
      </PipelineBoard>

      <aside ref="inspEl" class="pipe-inspector">
        <!-- 右栏默认占 4/10 宽（6:4），左边缘可拖；拖过之后按像素记住 -->
        <div class="pi-resize" title="拖动调整右栏宽度" @mousedown.prevent="startResizeInsp"></div>
        <div class="aijobs-card-title">{{ inspected ? '节点详情' : '本次运行' }}</div>
        <template v-if="inspected">
          <div class="pi-head">
            <code>{{ inspected.step.id }}</code>
            <button class="pi-close" @click="selectNode('')">×</button>
          </div>
          <div class="pi-body">
            <!-- 两列网格：5 个字段压成 3 行，省下的高度给输出 -->
            <dl class="pi-kv">
              <dt>能力</dt>
              <dd>{{ inspected.step.uses }}</dd>
              <dt>状态</dt>
              <dd>
                <span v-if="inspected.result" class="pi-state" :class="inspected.result.status">{{ inspected.result.status }}</span>
                <span v-else class="pi-dash">—</span>
              </dd>
              <dt>条件</dt>
              <dd>{{ inspected.step.when || 'on_success' }}</dd>
              <dt>重试</dt>
              <dd>{{ inspected.step.retry || 0 }}</dd>
              <dt>依赖</dt>
              <dd class="span3">{{ needsText }}</dd>
              <template v-if="inspected.step.if">
                <dt>数据 if</dt>
                <dd class="span3">{{ inspected.step.if }}</dd>
              </template>
              <template v-if="inspectedVerdict">
                <dt>判定</dt>
                <dd class="span3">
                  pass = {{ inspectedVerdict.pass ? 'true' : 'false' }}
                  <span v-if="inspectedVerdict.reason" class="pi-dim">· {{ inspectedVerdict.reason }}</span>
                </dd>
              </template>
              <template v-if="inspectedSkip">
                <dt>跳过</dt>
                <dd class="span3">
                  <span class="pi-dim">{{ inspectedSkip.by || 'skipped' }}</span>
                  <span v-if="inspectedSkip.reason"> · {{ inspectedSkip.reason }}</span>
                </dd>
              </template>
              <template v-if="inspectedPath">
                <dt>文件</dt>
                <dd class="span3 pi-path" :title="inspectedPath">{{ inspectedPath }}</dd>
              </template>
            </dl>

            <!-- 参数默认折叠：长 prompt 展开会吃掉半屏 -->
            <div class="pi-acc">
              <button class="pi-acc-head" type="button" @click="withOpen = !withOpen">
                <span>参数 with</span>
                <span class="pi-acc-sum">{{ withSummary }}</span>
                <span class="pi-chev" :class="{ open: withOpen }">▸</span>
              </button>
              <pre v-if="withOpen" class="pi-acc-body">{{ pretty(inspected.step.with) }}</pre>
            </div>

            <div class="pi-out">
              <div class="pi-tabs">
                <button class="pi-tab" :class="{ on: piTab === 'output' }" @click="piTab = 'output'">
                  {{ inspectedOutputLabel }}
                </button>
                <button class="pi-tab" :class="{ on: piTab === 'log' }" @click="piTab = 'log'">
                  日志<span v-if="inspectedLog" class="pi-tab-mark"></span>
                </button>
                <button v-if="piTab === 'log' && inspectedLog" class="pi-copy" @click="copyLog">复制</button>
              </div>
              <!-- 输出：模型输出按 markdown 渲染；错误 / 进度 / 非字符串仍是等宽 pre -->
              <div v-show="piTab === 'output'" class="pi-out-scroll" :class="{ 'is-error': outputMode === 'error' }">
                <pre v-if="outputMode !== 'md'" class="pi-plain" :class="{ err: outputMode === 'error' }">{{ inspectedOutput }}</pre>
                <div v-else class="pi-md ai-md" v-html="outputHtml"></div>
              </div>
              <div v-show="piTab === 'log'" class="pi-out-scroll">
                <pre ref="logEl" class="pi-log" @scroll="onLogScroll">{{ inspectedLog || '（该步还没有日志）' }}</pre>
              </div>
            </div>
          </div>
        </template>
        <!-- 未选中节点：右栏当本次运行的总览用（一行 meta + 可点的步骤清单），
             提示语与配色图例是原型占位，状态/步数顶栏已有，不再重复 -->
        <div v-else class="pi-empty">
          <div class="pi-run-meta">
            <Tag :tone="runStatus === 'failed' ? 'err' : runStatus === 'done' ? 'ok' : 'neutral'">{{ runStatusLabel || '—' }}</Tag>
            <span>{{ doneSteps }} / {{ totalSteps }} 步</span>
            <span v-if="skippedCount" class="pi-dim">{{ skippedCount }} 步跳过</span>
            <span v-if="failedCount" class="err">{{ failedCount }} 步失败</span>
            <span v-if="runDurationMs">{{ formatDuration(runDurationMs) }}</span>
          </div>
          <div class="pi-step-list">
            <button v-for="s in runStepRows" :key="s.id" type="button" class="pi-step" @click="selectNode(s.id)">
              <span class="pi-step-dot" :class="s.status"></span>
              <code>{{ s.id }}</code>
              <span class="pi-step-uses">{{ s.uses }}</span>
              <span class="pi-step-dur">{{ s.durationMs ? formatDuration(s.durationMs) : '' }}</span>
            </button>
          </div>
          <div v-if="!runStepRows.length" class="pi-empty-note">这次运行没有步骤</div>
        </div>
      </aside>
    </div>

    <!-- 日志高度可拖拽：固定 226px 只够 8 行，长日志读不完 -->
    <div class="rv-split" title="拖动调整日志高度" @mousedown.prevent="startResize"></div>

    <!-- 运行控制台：DAG 只管状态，日志按到达顺序合并展示（点节点可过滤，可折叠） -->
    <section class="pipe-console" :class="{ 'is-collapsed': consoleCollapsed }">
      <div class="pipe-console-head">
        <button class="pc-toggle" :title="consoleCollapsed ? '展开日志' : '收起日志'" @click="consoleCollapsed = !consoleCollapsed">
          {{ consoleCollapsed ? '▸' : '▾' }}
        </button>
        <button class="pc-title" @click="consoleCollapsed = !consoleCollapsed">运行日志</button>
        <span v-if="runStatus === 'running'" class="pc-status running">LIVE</span>
        <span v-else class="pc-status" :class="runStatus">{{ runStatusLabel }}</span>
        <template v-if="!consoleCollapsed">
          <select v-if="logStepIds.length > 1" v-model="logFilter" class="pc-filter">
            <option value="">全部步骤</option>
            <option v-for="id in logStepIds" :key="id" :value="id">{{ id }}</option>
          </select>
          <Button v-if="inspected" size="sm" variant="secondary" @click="logFilter = inspected.step.id">只看 {{ inspected.step.id }}</Button>
        </template>
        <Button size="sm" variant="secondary" :disabled="!logBlocks.length" @click="copyRunLog">复制</Button>
      </div>
      <div v-show="!consoleCollapsed" ref="consoleEl" class="pipe-console-body" @scroll="onConsoleScroll">
        <div v-for="(b, i) in logBlocks" :key="`${b.step}-${i}`" class="pc-block">
          <div class="pc-step">{{ b.step }}</div>
          <pre>{{ b.text }}</pre>
        </div>
        <div v-if="!logBlocks.length" class="pc-empty">
          {{ runStatus === 'running' ? '等待日志…' : (loading ? '加载中…' : '（本次运行没有日志）') }}
        </div>
      </div>
    </section>
  </template>
</div>
</template>

<style scoped>
/* 三块合一：流程图 / 节点详情 / 运行日志。桌面三区网格，窄屏纵向堆叠（页面负责滚动） */
.run-view {
  height: 100%; min-height: 0;
  display: grid;
  /* 左右 6:4；拖过右栏后 --insp-w 变成像素值，接管比例 */
  grid-template-columns: minmax(0, 6fr) minmax(0, var(--insp-w, 4fr));
  /* 中间 12px 是拖拽条，占掉原来的行间距 */
  grid-template-rows: minmax(0, 1fr) 12px var(--log-h, 226px);
  grid-template-areas: "flow insp" "split insp" "log insp";
  column-gap: var(--sp-3);
}
/* 拖拽条：整行可抓，中线做视觉提示 */
.rv-split {
  grid-area: split;
  cursor: row-resize;
  position: relative;
  touch-action: none;
}
.rv-split::after {
  content: "";
  position: absolute; left: 0; right: 0; top: 50%; height: 1px;
  background: var(--c-border);
  transition: background .15s ease;
}
.rv-split:hover::after { background: var(--c-accent); box-shadow: 0 0 0 2px var(--c-accent-bg); }
.rv-error {
  padding: var(--sp-3); border: 1px solid var(--c-border); border-radius: var(--r-xl);
  background: var(--skin-code-bg); color: var(--c-err); font-size: var(--fs-2);
}

/* 拆掉中间层：board / inspector / console 直接成为上面网格的项目 */
.pipe-main { display: contents; }
.run-view .pipe-board { grid-area: flow; height: 100%; min-height: 0; }
.run-view .pipe-inspector { grid-area: insp; min-height: 0; }
.run-view .pipe-console { grid-area: log; min-height: 0; display: flex; flex-direction: column; }
.run-view .pipe-console-body { flex: 1; min-height: 0; height: auto; }

@media (max-width: 1100px) {
  .run-view { height: auto; display: flex; flex-direction: column; gap: var(--sp-3); }
  .run-view .pipe-board { height: 320px; }
  .run-view .pipe-console-body { height: 240px; flex: none; }
  /* 窄屏纵向堆叠，没有可拖的边界 */
  .rv-split, .pi-resize { display: none; }
}

/* 运行控制台：与流程图同宽，日志按步骤分块、按到达顺序排列 */
.pipe-console {
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  display: flex; flex-direction: column; overflow: hidden;
}
.pipe-console-head {
  display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-3);
  border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg);
}
.pc-toggle {
  border: none; background: none; color: var(--c-text-dim); font-size: var(--fs-1);
  cursor: pointer; padding: 0 var(--sp-1); line-height: 1;
}
.pc-title {
  border: none; background: none; padding: 0; cursor: pointer;
  font-size: var(--fs-1); font-weight: var(--fw-semibold); letter-spacing: .8px;
  color: var(--c-text-dim); text-transform: uppercase;
}
.pc-toggle:hover, .pc-title:hover { color: var(--c-accent); }
.pipe-console.is-collapsed .pipe-console-head { border-bottom: none; }
.pc-status {
  margin-right: auto; font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md);
  border: 1px solid var(--c-border); color: var(--c-text-dim);
}
.pc-status.running { color: var(--c-accent); border-color: var(--c-accent); }
.pc-status.done { color: var(--c-ok); }
.pc-status.failed { color: var(--c-err); }
.pc-filter {
  font-size: var(--fs-1); border: 1px solid var(--c-border); border-radius: var(--r-md);
  background: var(--c-bg-screen); color: var(--c-text); padding: var(--sp-1) var(--sp-2);
}
.pipe-console-body { height: 240px; overflow: auto; background: var(--skin-code-bg); padding: var(--sp-2) var(--sp-3); }
.pc-block + .pc-block { margin-top: var(--sp-2); }
.pc-step { font-family: var(--font-mono); font-size: var(--fs-code); color: var(--c-text-dim); margin-bottom: var(--sp-1); }
.pc-block pre {
  margin: 0; font-family: var(--font-mono); font-size: var(--fs-1); line-height: 1.55;
  white-space: pre-wrap; word-break: break-word; color: var(--c-text);
}
.pc-empty { font-size: var(--fs-1); color: var(--c-text-dim); padding: var(--sp-2) 0; }

.pipe-inspector {
  position: relative;
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  padding: var(--sp-3) var(--sp-3);
  display: flex; flex-direction: column; min-height: 0; overflow: hidden;
}
/* 右栏左边缘拖拽条：贴在内边距里（aside 有 overflow:hidden，放到盒子外会被裁掉） */
.pi-resize { position: absolute; left: 0; top: 0; bottom: 0; width: 7px; cursor: col-resize; z-index: var(--z-local-2); }
.pi-resize::after {
  content: ""; position: absolute; left: 2px; top: 50%; transform: translateY(-50%);
  width: 1px; height: 36px; border-radius: var(--r-sm); background: var(--c-border); transition: background .15s ease;
}
.pi-resize:hover::after { background: var(--c-accent); }

.aijobs-card-title {
  flex: none;
  font-size: var(--fs-1); font-weight: var(--fw-semibold); letter-spacing: .8px;
  color: var(--c-text-dim); text-transform: uppercase;
}
.pi-head { flex: none; display: flex; align-items: center; gap: var(--sp-2); margin: var(--sp-2) 0 var(--sp-3); }
.pi-head code { font-size: var(--fs-4); font-weight: var(--fw-semibold); color: var(--c-text); }
.pi-close { margin-left: auto; border: none; background: none; color: var(--c-text-dim); font-size: var(--fs-6); cursor: pointer; line-height: 1; }

/* 详情主体：字段与参数定高，输出区吃掉剩余高度 */
.pi-body { flex: 1; min-height: 0; overflow: auto; display: flex; flex-direction: column; gap: var(--sp-3); }
/* 两列网格：能力|状态 / 条件|重试 / 依赖（跨列）。压行不等于压呼吸感：
   行距 9px、字号回到 11/11.5，比原来 5 行的 8px 间距还松一点 */
.pi-kv {
  display: grid; grid-template-columns: 48px minmax(0, 1fr) 48px minmax(0, 1fr);
  gap: var(--sp-2) var(--sp-2); margin: 0; flex: none; align-items: baseline;
}
.pi-kv dt { color: var(--c-text-dim); font-size: var(--fs-code); }
.pi-kv dd { margin: 0; color: var(--c-text); word-break: break-word; font-family: var(--font-mono); font-size: var(--fs-1); line-height: 1.5; }
.pi-kv .span3 { grid-column: 2 / -1; }
.pi-dash { color: var(--c-text-dim); }
.pi-dim { color: var(--c-text-mute); }
.pi-path { font-family: var(--font-mono); word-break: break-all; }

/* 参数 with：默认折叠成一行 */
.pi-acc { flex: none; border: 1px solid var(--c-border); border-radius: var(--r-lg); overflow: hidden; }
.pi-acc-head {
  display: flex; align-items: center; gap: var(--sp-2); width: 100%;
  padding: var(--sp-2) var(--sp-2); border: none; background: color-mix(in srgb, var(--c-text) 2%, transparent);
  font: inherit; font-size: var(--fs-1); color: var(--c-text-dim); cursor: pointer; text-align: left;
}
.pi-acc-sum {
  margin-left: auto; font-size: var(--fs-code); color: var(--c-text-mute);
  max-width: 55%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.pi-chev { font-size: var(--fs-code); color: var(--c-text-mute); transition: transform .15s ease; }
.pi-chev.open { transform: rotate(90deg); }
.pi-acc-body {
  margin: 0; padding: var(--sp-2) var(--sp-2); border-top: 1px dashed var(--c-border);
  font-size: var(--fs-code); line-height: 1.6; white-space: pre-wrap; word-break: break-word;
  max-height: 240px; overflow: auto; color: var(--c-text-dim);
}

/* 输出 / 日志：占满剩余高度，内容各自滚动 */
.pi-out { flex: 1; min-height: 180px; display: flex; flex-direction: column; min-width: 0; }
.pi-tabs { flex: none; display: flex; align-items: center; gap: var(--sp-1); margin-bottom: var(--sp-2); }
.pi-tab {
  border: 1px solid var(--c-border); background: none; color: var(--c-text-dim);
  font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md); cursor: pointer;
}
.pi-tab.on { color: var(--c-text); border-color: var(--c-text-dim); }
.pi-tab-mark { display: inline-block; width: 4px; height: 4px; margin-left: var(--sp-1); border-radius: 50%; background: var(--c-ok); vertical-align: middle; }
.pi-copy { margin-left: auto; border: none; background: none; color: var(--c-text-dim); font-size: var(--fs-code); cursor: pointer; }
.pi-copy:hover { color: var(--c-text); }
/* 输出框：与「参数 with」同一种带边框的卡片，输出与日志两个页签共用一套外框 */
.pi-out-scroll {
  flex: 1; min-height: 0; overflow: auto;
  border: 1px solid var(--c-border); border-radius: var(--r-lg); background: var(--c-bg-screen);
  padding: var(--sp-2) var(--sp-3);
}
.pi-out-scroll.is-error { border-color: color-mix(in srgb, var(--c-err) 35%, transparent); background: color-mix(in srgb, var(--c-err) 4%, transparent); }
.pi-plain {
  margin: 0;
  font-size: var(--fs-code); line-height: 1.7; white-space: pre-wrap; word-break: break-word;
}
.pi-plain.err { color: var(--c-err); }
/* 模型输出按 markdown 排版（全局 .ai-md 提供标题/列表/代码块样式），这里只收紧字号 */
.pi-md { font-size: var(--fs-1); line-height: 1.8; color: var(--c-text); padding: var(--sp-1); }
.pi-md :deep(h1), .pi-md :deep(h2), .pi-md :deep(h3), .pi-md :deep(h4) { font-size: var(--fs-2); }
.pi-md :deep(p) { margin: 0 0 var(--sp-2); }
.pi-md :deep(ul), .pi-md :deep(ol) { padding-left: var(--sp-4); }
.pi-md :deep(a) { color: var(--c-accent); word-break: break-all; }
.pi-log { margin: 0; font-size: var(--fs-code); line-height: 1.6; white-space: pre-wrap; word-break: break-word; }
.pi-empty {
  flex: 1; min-height: 0; overflow: auto;
  display: flex; flex-direction: column; gap: var(--sp-2); margin-top: var(--sp-2);
}
/* 本次运行总览：一行 meta（状态 / 进度 / 失败 / 耗时）压在清单上方 */
.pi-run-meta {
  display: flex; align-items: center; flex-wrap: wrap; gap: var(--sp-2);
  font-size: var(--fs-1); color: var(--c-text-mute);
}
.pi-run-meta .err { color: var(--c-err); }
.pi-empty-note { font-size: var(--fs-1); color: var(--c-text-dim); padding: var(--sp-2) 0; }
/* 步骤清单：点一行等于选中该节点（同时过滤下方日志） */
.pi-step-list { display: flex; flex-direction: column; gap: var(--sp-1); }
.pi-step {
  display: flex; align-items: center; gap: var(--sp-2); width: 100%;
  padding: var(--sp-2) var(--sp-2); border: none; border-radius: var(--r-md); background: none;
  font-size: var(--fs-1); color: var(--c-text); cursor: pointer; text-align: left;
}
.pi-step:hover { background: var(--skin-code-bg); }
.pi-step code { font-family: var(--font-mono); }
.pi-step-dot { width: 6px; height: 6px; border-radius: 50%; flex: none; background: var(--c-border); }
.pi-step-dot.ok { background: var(--c-ok); }
.pi-step-dot.failed { background: var(--c-err); }
.pi-step-dot.running { background: var(--c-accent); }
.pi-step-dot.skipped { background: var(--c-text-mute); }
.pi-step-uses { flex: 1; min-width: 0; color: var(--c-text-dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pi-step-dur { color: var(--c-text-mute); font-family: var(--font-mono); }
</style>
