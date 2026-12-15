<script setup lang="ts">
// 编排流程图：定时任务内联 Definition 的主体视图。SVG 连线 + 卡片节点，无第三方图库。
// 分层规则复刻 internal/pipeline 的 needs 语义：
//   缺省 = 依赖数组前一步（顺序）、[] = 无依赖可并行、id 列表 = 菱形 DAG。
// steps 传入时叠加运行状态；点击节点 emit select，详情由父级 Inspector 展示。
// 分支语义：condition/* 画成菱形判定节点；if 门控的边标 true/false，
// 被 if 关掉的步骤灰化虚线；文件工具节点直接显示落盘/读取路径。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { PipelineGraphStep, PipelineStepResult } from '../../api/pipelines'
import { formatElapsed, formatDuration } from '../../lib/common'
import {
  conditionText, filePathOf, fileToolName, parseIfRef, refsStepPass,
} from '../../lib/pipelineView'
import { useNow } from '../../composables/useNow'

interface LayoutNode {
  step: PipelineGraphStep
  x: number
  y: number
  status: string
  result?: PipelineStepResult
  kind: string
  /** 判定节点坐标里那行说明（pass → true / 判定中 / 跳过） */
  condText: string
  /** 文件步骤的路径（运行后取产出，未运行取 with.path 模板） */
  filePath: string
}

interface Edge {
  d: string
  /** 依赖两端（编辑态连线 / 点线删边用） */
  from: string
  to: string
  /** 目标步骤运行中：连线做流动动效（表示数据正流进这一步） */
  flowing: boolean
  /** 上下游都已完成：连线着已完成色 */
  done: boolean
  /** 条件门控边（if 引用了上游，但 needs 里没直接连）：虚线 */
  gate: boolean
  /** 上下游有 skipped：整条灰化虚线，表示这条分支没走 */
  off: boolean
  /** 分支标注（true/false）或数据取值（pass） */
  label: string
  labelKind: 'branch' | 'data' | ''
  /** 标签锚点 = 贝塞尔曲线中点（本图的控制点让中点落在两端直线中点） */
  lx: number
  ly: number
}

interface Layout {
  nodes: LayoutNode[]
  edges: Edge[]
  width: number
  height: number
  error: string
}

const props = defineProps<{
  definition?: unknown
  steps?: PipelineStepResult[]
  /** 受控选中节点（运行视图用 URL 的 node 参数驱动）；不传则由组件自己维护 */
  selected?: string
  /** 编辑态：节点右侧出现拖拽端口（拖到目标节点加依赖），连线可点选查看 / 移除 */
  editable?: boolean
  /** 手动缩放比例（>0 时覆盖自动缩放；编辑工作台用） */
  zoom?: number
  /** 自动缩放是否允许缩小以放进画布（编辑工作台 fit；默认只在有富余时放大） */
  fit?: boolean
  /** 高亮某条依赖边（键：from|to），选中后在检查器里查看 / 移除 */
  highlightEdge?: string
}>()
const emit = defineEmits<{
  select: [payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null]
  'update:selected': [id: string]
  connect: [payload: { from: string; to: string }]
  disconnect: [payload: { from: string; to: string }]
  'edge-select': [payload: { from: string; to: string; gate: boolean } | null]
  'scale-change': [scale: number]
}>()

// 窄屏（≤900px，与全局断点一致）改用纵向步骤列表：横向 DAG 按 208px 节点 +
// 96px 间距铺开，4 层就是 1176px，塞进 300px 的板子里只能露出第一列，横向
// 纵向都得滚。列表保留同样的层序、状态徽标、依赖与选中联动，一屏读完。
const narrow = ref(false)
let mq: MediaQueryList | null = null
const syncNarrow = (e: { matches: boolean }) => { narrow.value = e.matches }
onMounted(() => {
  mq = window.matchMedia('(max-width: 900px)')
  syncNarrow(mq)
  mq.addEventListener('change', syncNarrow)
})
onBeforeUnmount(() => { mq?.removeEventListener('change', syncNarrow) })

const NODE_W = 172
const NODE_H = 76
const GAP_X = 36
const GAP_Y = 26
const PAD = 16
// 菱形四顶点：左右顶点落在节点矩形左右边中点，与 needs 连线的锚点完全重合
const diamondPoints = `${NODE_W / 2},1 ${NODE_W - 1},${NODE_H / 2} ${NODE_W / 2},${NODE_H - 1} 1,${NODE_H / 2}`
const arrowId = 'pg-arrow-' + Math.random().toString(36).slice(2, 9)
// 流动连线的箭头用 accent 色：marker 的 fill 不继承 path 的 stroke
const arrowActiveId = 'pg-arrow-a-' + Math.random().toString(36).slice(2, 9)
// 选中态：外部给了 selected 就跟着外部走（可深链定位），否则用内部 ref
const innerId = ref('')
const selectedId = computed(() => (props.selected === undefined ? innerId.value : props.selected))

function empty(error: string): Layout {
  return { nodes: [], edges: [], width: 0, height: 0, error }
}

const parsed = computed<{ error: string; steps: PipelineGraphStep[] }>(() => {
  let obj: any = props.definition
  if (typeof obj === 'string') {
    try {
      obj = JSON.parse(obj)
    } catch {
      return { error: 'Definition 不是合法 JSON，无法渲染流程图', steps: [] }
    }
  }
  if (!obj || !Array.isArray(obj.steps) || !obj.steps.length) {
    return { error: '没有可渲染的步骤', steps: [] }
  }
  const steps: PipelineGraphStep[] = obj.steps.map((s: any) => ({
    id: String(s?.id || ''),
    uses: String(s?.uses || ''),
    // null / 缺省都归一到 undefined（=依赖前一步），只有数组是显式声明
    needs: Array.isArray(s?.needs) ? s.needs.map(String) : undefined,
    when: String(s?.when || ''),
    if: String(s?.if || ''),
    retry: Number(s?.retry) || 0,
    with: s?.with,
  }))
  return { error: '', steps }
})

const statusMap = computed(() => {
  const m = new Map<string, PipelineStepResult>()
  for (const s of props.steps || []) m.set(s.id, s)
  return m
})

function kindOf(uses: string): string {
  // 判定器单独成类：菱形节点 + 分支标注都靠这个 kind 区分
  if (uses.startsWith('condition/')) return 'condition'
  if (uses === 'transform/map') return 'transform'
  if (uses.startsWith('tool/')) return 'tool'
  if (uses.startsWith('api/')) return 'api'
  if (uses === 'llm') return 'llm'
  return 'other'
}

/** 分支标注：被 if 关掉的一侧写 false，其余（含定义期）写 true（「条件为真才走」） */
function branchLabel(target: LayoutNode): string {
  const r = target.result
  if (r?.status === 'skipped' && r.skippedBy === 'if') return 'false'
  return 'true'
}

const layout = computed<Layout>(() => {
  const steps = parsed.value.steps
  if (parsed.value.error) return empty(parsed.value.error)
  if (!steps.length) return empty('没有可渲染的步骤')

  const index = new Map<string, number>()
  steps.forEach((s, i) => index.set(s.id, i))
  const dependencies = (i: number): string[] => {
    const n = steps[i].needs
    if (n !== undefined) return n
    return i > 0 ? [steps[i - 1].id] : []
  }
  const indeg = new Array(steps.length).fill(0)
  const children: number[][] = steps.map(() => [])
  for (let i = 0; i < steps.length; i++) {
    for (const dep of dependencies(i)) {
      const j = index.get(dep)
      if (j === undefined) return empty(`步骤 ${steps[i].id} 依赖了不存在的 ${dep}`)
      if (j === i) return empty(`步骤 ${steps[i].id} 不能依赖自己`)
      indeg[i]++
      children[j].push(i)
    }
  }

  // Kahn 分层：同层可并行，层内按 Definition 顺序稳定排列
  const layers: number[][] = []
  let current = steps.map((_, i) => i).filter(i => indeg[i] === 0)
  let processed = 0
  while (current.length) {
    layers.push(current)
    processed += current.length
    const next: number[] = []
    for (const i of current) {
      for (const c of children[i]) {
        indeg[c]--
        if (indeg[c] === 0) next.push(c)
      }
    }
    next.sort((a, b) => a - b)
    current = next
  }
  if (processed !== steps.length) return empty('依赖存在环，无法渲染流程图')

  const maxRows = Math.max(...layers.map(l => l.length))
  const height = Math.max(PAD * 2 + NODE_H, maxRows * (NODE_H + GAP_Y) + PAD * 2)
  const width = layers.length * NODE_W + (layers.length - 1) * GAP_X + PAD * 2

  const nodes: LayoutNode[] = []
  layers.forEach((layer, li) => {
    const total = layer.length * NODE_H + (layer.length - 1) * GAP_Y
    const top = Math.max(PAD, (height - total) / 2)
    layer.forEach((idx, k) => {
      const result = statusMap.value.get(steps[idx].id)
      nodes.push({
        step: steps[idx],
        x: PAD + li * (NODE_W + GAP_X),
        y: top + k * (NODE_H + GAP_Y),
        status: result?.status || '',
        result,
        kind: kindOf(steps[idx].uses),
        condText: conditionText(steps[idx], result),
        filePath: fileToolName(steps[idx].uses) ? filePathOf(steps[idx].with, result?.output) : '',
      })
    })
  })

  const byId = new Map(nodes.map(n => [n.step.id, n]))
  const edges: Edge[] = []
  const linked = new Set<string>() // from->to，用于判断 if 门控边要不要单独补一条
  const pushEdge = (from: LayoutNode, target: LayoutNode, label: string, labelKind: Edge['labelKind'], gate: boolean) => {
    const x1 = from.x + NODE_W
    const y1 = from.y + NODE_H / 2
    const x2 = target.x
    const y2 = target.y + NODE_H / 2
    const bend = Math.max(32, (x2 - x1) / 2)
    const off = from.status === 'skipped' || target.status === 'skipped'
    edges.push({
      d: `M ${x1} ${y1} C ${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`,
      from: from.step.id,
      to: target.step.id,
      flowing: !off && target.status === 'running',
      done: !off && from.status === 'ok' && (target.status === 'ok' || target.status === 'running'),
      gate,
      off,
      label,
      labelKind,
      // 标签落在目标节点前的间隙里（跨多层时放中点会压在中间节点上）
      lx: x2 - 46,
      ly: y2 - 17,
    })
  }
  steps.forEach((s, i) => {
    const target = byId.get(s.id)
    if (!target) return
    const ref = parseIfRef(s.if)
    for (const dep of dependencies(i)) {
      const from = byId.get(dep)
      if (!from) continue
      const gate = ref?.id === dep
      const dataRef = !gate && refsStepPass(s.with, dep)
      pushEdge(from, target,
        gate ? branchLabel(target) : dataRef ? 'pass' : '',
        gate ? 'branch' : dataRef ? 'data' : '',
        false)
      linked.add(dep + '->' + s.id)
    }
  })
  // if 门控但 needs 里没有直连（如 send 的 needs 是 publish/route，if 引用 is_final_day）：
  // 补一条虚线门控边，否则菱形判定与 true/false 在图上没有落点。
  steps.forEach((s) => {
    const ref = parseIfRef(s.if)
    if (!ref) return
    const target = byId.get(s.id)
    const from = byId.get(ref.id)
    if (!target || !from || linked.has(ref.id + '->' + s.id)) return
    pushEdge(from, target, branchLabel(target), 'branch', true)
  })
  return { nodes, edges, width, height, error: '' }
})

function statusMark(status: string): string {
  if (status === 'ok') return '✓'
  if (status === 'failed') return '✕'
  if (status === 'skipped') return '–'
  return ''
}

// 有节点在跑时本地每秒走一次，用于显示已用时长（服务端长步骤期间不会推新快照）
const nowMs = useNow(() => layout.value.nodes.some(n => n.status === 'running'))

function chips(n: LayoutNode): string[] {
  // 文件节点第二行已经让给路径，kind chip 改成具体工具名，信息不丢
  const out = [n.filePath ? n.step.uses : n.kind]
  if (n.step.when && n.step.when !== 'on_success') out.push(n.step.when)
  if (n.step.retry) out.push(`retry ${n.step.retry}`)
  if (n.result?.durationMs) out.push(formatDuration(n.result.durationMs))
  // 运行中：第几次尝试（仅重试步骤）+ 已用时长，重试期间也能看出跑到第几次
  if (n.status === 'running') {
    if (n.result?.attempts && n.result.attempts > 1) out.push(`第 ${n.result.attempt}/${n.result.attempts} 次`)
    if (n.result?.startedAt) out.push(formatElapsed(nowMs.value - n.result.startedAt))
  }
  return out
}

// 列表模式用文字表达连线语义：缺省 = 承接上一步、[] = 无依赖、id 列表 = 依赖
function needsText(n: LayoutNode): string {
  const nd = n.step.needs
  if (nd === undefined) return '承接上一步'
  if (!nd.length) return '无依赖'
  return '← ' + nd.join('、')
}

function toggle(n: LayoutNode) {
  if (linkingFrom.value) {
    const from = linkingFrom.value
    linkingFrom.value = ''
    if (from !== n.step.id && canConnect(from, n.step.id)) emit('connect', { from, to: n.step.id })
    return
  }
  const next = selectedId.value === n.step.id ? '' : n.step.id
  innerId.value = next
  emit('update:selected', next)
  emit('select', next ? { step: n.step, result: n.result } : null)
  emit('edge-select', null)
}

/** 点画布空白处：清空选中（编辑态用于取消节点 / 连线选中） */
function onCanvasClick(e: MouseEvent) {
  if (!props.editable) return
  const t = e.target as Element | null
  if (t?.closest?.('.pg-node') || t?.closest?.('.pg-edge-hit')) return
  if (linkingFrom.value) { linkingFrom.value = ''; return }
  innerId.value = ''
  emit('update:selected', '')
  emit('select', null)
  emit('edge-select', null)
}

// Definition JSON 或叠加的运行状态变化时，同步刷新 Inspector（或清空选中）
watch([() => props.definition, () => props.steps], () => {
  const n = layout.value.nodes.find(x => x.step.id === selectedId.value)
  if (!n) {
    if (props.selected === undefined) innerId.value = ''
    emit('select', null)
  } else {
    emit('select', { step: n.step, result: n.result })
  }
})

// 外部选中变化（URL 的 node 参数）：把对应节点推给 Inspector
watch(() => props.selected, (id) => {
  const n = id ? layout.value.nodes.find(x => x.step.id === id) : undefined
  emit('select', n ? { step: n.step, result: n.result } : null)
})

// ---------- 编辑态：拖拽连线（改 needs）+ 点线删边 ----------
// 预览线画在视口 fixed 层（坐标直接用 clientX/Y），不用换算画布 scale/scroll；
// 落点用 elementFromPoint 找 .pg-node，同样绕开缩放坐标换算。
interface LinkDrag { from: string; x1: number; y1: number; x: number; y: number; over: string; sx: number; sy: number; moved: boolean }
const dragging = ref<LinkDrag | null>(null)
/** 点击端口进入的「点选连线」模式：先点来源端口，再点目标节点 */
const linkingFrom = ref('')
function clearLinking() { linkingFrom.value = '' }
function onLinkKey(e: KeyboardEvent) { if (e.key === 'Escape') clearLinking() }

function depsOfId(id: string): string[] {
  const steps = parsed.value.steps
  const i = steps.findIndex(s => s.id === id)
  if (i < 0) return []
  const n = steps[i].needs
  if (n !== undefined) return n
  return i > 0 ? [steps[i - 1].id] : []
}

/** from 的全部上游：from→to 若 to 是上游会成环，禁止连 */
function ancestorsOf(id: string): Set<string> {
  const set = new Set<string>()
  const walk = (cur: string) => {
    for (const d of depsOfId(cur)) {
      if (!set.has(d)) {
        set.add(d)
        walk(d)
      }
    }
  }
  walk(id)
  return set
}

function nodeIdAt(x: number, y: number): string {
  const el = document.elementFromPoint(x, y) as Element | null
  const node = el?.closest?.('.pg-node')
  return node?.querySelector('.pg-id')?.textContent?.trim() || ''
}

function canConnect(from: string, to: string): boolean {
  if (!to || to === from) return false
  return !ancestorsOf(from).has(to)
}

function startLink(e: PointerEvent, from: string) {
  if (!props.editable) return
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  dragging.value = {
    from,
    x1: rect.left + rect.width / 2,
    y1: rect.top + rect.height / 2,
    x: e.clientX,
    y: e.clientY,
    over: '',
    sx: e.clientX,
    sy: e.clientY,
    moved: false,
  }
  window.addEventListener('pointermove', onLinkMove)
  window.addEventListener('pointerup', onLinkUp)
  window.addEventListener('pointercancel', cancelLink)
}

function onLinkMove(e: PointerEvent) {
  const d = dragging.value
  if (!d) return
  if (!d.moved && Math.hypot(e.clientX - d.sx, e.clientY - d.sy) < 5) return
  d.moved = true
  d.x = e.clientX
  d.y = e.clientY
  const to = nodeIdAt(e.clientX, e.clientY)
  d.over = canConnect(d.from, to) ? to : ''
}

function stopLinkListeners() {
  window.removeEventListener('pointermove', onLinkMove)
  window.removeEventListener('pointerup', onLinkUp)
  window.removeEventListener('pointercancel', cancelLink)
}

function cancelLink() {
  dragging.value = null
  stopLinkListeners()
}

function onLinkUp(e: PointerEvent) {
  const d = dragging.value
  if (!d) return
  dragging.value = null
  stopLinkListeners()
  if (!d.moved) {
    // 没拖动 = 点击端口：进入「先点端口、再点目标节点」的连线模式（触屏更稳）
    linkingFrom.value = linkingFrom.value === d.from ? '' : d.from
    return
  }
  const to = nodeIdAt(e.clientX, e.clientY)
  if (canConnect(d.from, to)) emit('connect', { from: d.from, to })
}

function onEdgeClick(edge: Edge) {
  if (!props.editable) return
  emit('edge-select', { from: edge.from, to: edge.to, gate: edge.gate })
}

const dragPath = computed(() => {
  const d = dragging.value
  if (!d) return ''
  const bend = Math.max(28, Math.abs(d.x - d.x1) / 2)
  return `M ${d.x1} ${d.y1} C ${d.x1 + bend} ${d.y1}, ${d.x - bend} ${d.y}, ${d.x} ${d.y}`
})

onBeforeUnmount(stopLinkListeners)
onMounted(() => window.addEventListener('keydown', onLinkKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onLinkKey))

// ---------- 画布自适应缩放 ----------
// 节点是绝对定位的 HTML 块（固定 208×76），画布给多大的空间都不会自己长大，
// 于是小流程（1–2 步）在大屏上只占中间一小块，四周全是空白。
// 这里按可用空间等比放大：放得下就放大（最多 1.5×），放不下仍走滚动、绝不缩小
// （缩小会让 11px 的步骤说明不可读）。缩放走 transform，连线与节点同一坐标系，不会错位。
const scrollEl = ref<HTMLElement | null>(null)
const availW = ref(0)
const availH = ref(0)
let ro: ResizeObserver | null = null

function measure() {
  const el = scrollEl.value
  if (!el) return
  // 减去一点内边距，避免放大后正好贴边
  availW.value = Math.max(0, el.clientWidth - 16)
  availH.value = Math.max(0, el.clientHeight - 16)
}

/**
 * 自动缩放：默认 100% 上限（与新版原型一致，不再自动放大超过 100%）。
 * - fit：有富余时不放大，放不下时按 5% 档缩小到最小 50%，保证整体入画；
 * - 手动缩放时组件不读 autoScale（由 zoom prop 直接决定）。
 */
const autoScale = computed(() => {
  const w = layout.value.width
  const h = layout.value.height
  if (!w || !h || !availW.value || !availH.value) return 1
  const k = Math.min(availW.value / w, availH.value / h)
  if (props.fit) return Math.max(0.5, Math.min(1, Math.floor(k * 20) / 20))
  return 1
})
const scale = computed(() => {
  const z = Number(props.zoom)
  if (z > 0) return Math.max(0.4, Math.min(1.6, z))
  return autoScale.value
})
watch(scale, (v) => emit('scale-change', v), { immediate: true })
/** 外层占位 = 缩放后的尺寸，保证 margin:auto 居中与滚动范围正确 */
const stageW = computed(() => Math.round(layout.value.width * scale.value))
const stageH = computed(() => Math.round(layout.value.height * scale.value))

function bindObserver() {
  ro?.disconnect()
  ro = null
  if (typeof ResizeObserver === 'undefined') return
  nextTick(() => {
    if (!scrollEl.value) return
    ro = new ResizeObserver(measure)
    ro.observe(scrollEl.value)
    measure()
  })
}

// 画布只在「非窄屏且没有解析错误」时渲染，ref 会随后才可用
watch([narrow, () => layout.value.error], bindObserver, { immediate: true })
onBeforeUnmount(() => { ro?.disconnect(); ro = null })

// 深链 ?node=<stepId> 定位：单层 208px 节点横向铺开后画布常比面板宽，
// 选中的节点若在视口外就滚过去（只滚到「露出来」为止，不打断用户自己滚动）。
watch([selectedId, scale, availW, () => layout.value.nodes.length], async () => {
  await nextTick()
  const el = scrollEl.value
  const n = layout.value.nodes.find(x => x.step.id === selectedId.value)
  if (!el || !n) return
  const k = scale.value
  const left = n.x * k
  const top = n.y * k
  const w = NODE_W * k
  const h = NODE_H * k
  const m = 20
  if (left < el.scrollLeft + m || left + w > el.scrollLeft + el.clientWidth - m) {
    el.scrollLeft = Math.max(0, left - Math.max(m, (el.clientWidth - w) / 2))
  }
  if (top < el.scrollTop + m || top + h > el.scrollTop + el.clientHeight - m) {
    el.scrollTop = Math.max(0, top - Math.max(m, (el.clientHeight - h) / 2))
  }
}, { immediate: true })
</script>

<template>
<div class="pg-wrap" :class="{ 'pg-linking-mode': !!linkingFrom }" @click="onCanvasClick">
  <div v-if="layout.error" class="pg-error">{{ layout.error }}</div>
  <div v-else-if="narrow" class="pg-list">
    <button
      v-for="n in layout.nodes"
      :key="n.step.id"
      type="button"
      class="pg-item"
      :class="[n.kind, n.status, { active: selectedId === n.step.id }]"
      @click="toggle(n)"
    >
      <span class="pg-item-bar"></span>
      <span class="pg-item-top">
        <span v-if="n.kind === 'condition'" class="pg-dia-mark">◇</span>
        <code class="pg-id">{{ n.step.id }}</code>
        <span class="pg-item-uses">{{ n.kind === 'condition' ? n.condText : n.step.uses }}</span>
        <span v-if="n.status && n.status !== 'pending'" class="pg-badge" :class="n.status">{{ statusMark(n.status) }}</span>
      </span>
      <span class="pg-chips">
        <span class="pg-chip pg-chip-need">{{ needsText(n) }}</span>
        <span v-if="n.step.if" class="pg-chip pg-chip-gate" :title="n.step.if">if</span>
        <span v-for="c in chips(n)" :key="c" class="pg-chip">{{ c }}</span>
      </span>
      <span v-if="n.filePath" class="pg-item-path" :title="n.filePath">{{ n.filePath }}</span>
      <span v-if="n.result?.skipReason" class="pg-item-skip">跳过：{{ n.result.skipReason }}</span>
    </button>
  </div>
  <div v-else ref="scrollEl" class="pg-scroll">
    <!-- stage 占缩放后的尺寸用于居中/滚动，canvas 里面保持原始坐标系 -->
    <div class="pg-stage" :style="{ width: stageW + 'px', height: stageH + 'px' }">
    <div
      class="pg-canvas"
      :style="{ width: layout.width + 'px', height: layout.height + 'px', transform: `scale(${scale})` }"
    >
      <svg class="pg-edges" :width="layout.width" :height="layout.height" aria-hidden="true">
        <defs>
          <marker :id="arrowId" markerWidth="9" markerHeight="9" refX="8" refY="4.5" orient="auto">
            <path d="M 0 0 L 9 4.5 L 0 9 z" fill="var(--c-border)" />
          </marker>
          <marker :id="arrowActiveId" markerWidth="9" markerHeight="9" refX="8" refY="4.5" orient="auto">
            <path d="M 0 0 L 9 4.5 L 0 9 z" fill="var(--c-accent)" />
          </marker>
        </defs>
        <template v-for="(e, i) in layout.edges" :key="i">
          <path
            :d="e.d"
            :class="{ done: e.done, flowing: e.flowing, gate: e.gate, off: e.off, 'edge-sel': highlightEdge === (e.from + '|' + e.to) }"
            :marker-end="e.flowing ? `url(#${arrowActiveId})` : `url(#${arrowId})`"
          />
          <!-- 编辑态：加宽的透明命中区，点连线 = 选中并在检查器里查看 / 移除依赖 -->
          <path
            v-if="editable"
            class="pg-edge-hit"
            :d="e.d"
            :data-edge="e.from + '|' + e.to"
            @click.stop="onEdgeClick(e)"
          ><title>{{ e.from }} → {{ e.to }}{{ e.gate ? '（if 门控）' : '（依赖）' }} · 点击查看</title></path>
        </template>
      </svg>
      <!-- 分支标注：true/false 贴着判定出来的那条边，off = 这次运行没走这条 -->
      <span
        v-for="(e, i) in layout.edges"
        v-show="e.label"
        :key="'l' + i"
        class="pg-edge-label"
        :class="[e.labelKind, { off: e.off }]"
        :style="{ left: e.lx + 'px', top: e.ly + 'px' }"
      >{{ e.label }}</span>
      <div
        v-for="n in layout.nodes"
        :key="n.step.id"
        class="pg-node"
        :class="[n.kind, n.status, { active: selectedId === n.step.id, decision: n.kind === 'condition', 'pg-drop': dragging?.over === n.step.id, 'pg-link-src': linkingFrom === n.step.id }]"
        :style="{ left: n.x + 'px', top: n.y + 'px', width: NODE_W + 'px', height: NODE_H + 'px' }"
        :title="n.step.uses"
        @click="toggle(n)"
      >
        <!-- 编辑态：右侧拖拽端口，拖到目标节点 = 把「本步 → 目标」加进目标的 needs -->
        <span
          v-if="editable"
          class="pg-port"
          title="拖到目标节点：加依赖（本步 → 目标）"
          @pointerdown.stop.prevent="startLink($event, n.step.id)"
        ></span>
        <!-- 判定节点：菱形，左右顶点就是连线锚点（x / x+NODE_W，y+NODE_H/2） -->
        <template v-if="n.kind === 'condition'">
          <svg class="pg-diamond" :viewBox="`0 0 ${NODE_W} ${NODE_H}`" preserveAspectRatio="none" aria-hidden="true">
            <polygon :points="diamondPoints" />
          </svg>
          <div class="pg-cond">
            <code class="pg-id">{{ n.step.id }}</code>
            <span class="pg-cond-val">{{ n.condText }}</span>
          </div>
        </template>
        <template v-else>
          <span class="pg-bar"></span>
          <div class="pg-top">
            <code class="pg-id">{{ n.step.id }}</code>
            <!-- pending 不占位：未执行步骤只靠虚线弱化，不显示空徽标 -->
            <span v-if="n.status && n.status !== 'pending'" class="pg-badge" :class="n.status">{{ statusMark(n.status) }}</span>
          </div>
          <div class="pg-uses" :class="{ 'pg-uses-path': n.filePath }" :title="n.filePath || n.step.uses">{{ n.filePath || n.step.uses }}</div>
          <div class="pg-chips">
            <span v-if="n.step.if" class="pg-chip pg-chip-gate" :title="n.step.if">if</span>
            <span v-for="c in chips(n)" :key="c" class="pg-chip">{{ c }}</span>
          </div>
        </template>
      </div>
    </div>
    </div>
  </div>
  <!-- 拖拽预览线：视口 fixed 层，坐标直接用指针 clientX/Y -->
  <svg v-if="dragging" class="pg-drag-layer" aria-hidden="true">
    <path :d="dragPath" />
  </svg>
</div>
</template>

<style scoped>
.pg-wrap { min-width: 0; width: 100%; flex: 1; min-height: 0; display: flex; flex-direction: column; }
/* 窄屏纵向列表：按层序一条条读，不依赖画布横向/纵向滚动 */
.pg-list {
  flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column;
  gap: var(--sp-2); padding: var(--sp-2); background: var(--c-bg-screen);
}
/* 步骤条不允许被压扁，超出由列表滚动 */
.pg-list > * { flex: 0 0 auto; }
.pg-item {
  position: relative; width: 100%; box-sizing: border-box; text-align: left;
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  padding: var(--sp-2) var(--sp-3) var(--sp-2) var(--sp-4); display: flex; flex-direction: column; gap: var(--sp-1);
  cursor: pointer; font: inherit; color: inherit;
}
.pg-item.active { outline: 2px solid var(--c-accent); outline-offset: 2px; }
.pg-item.pending { opacity: .72; border-style: dashed; }
.pg-item.skipped { opacity: .5; border-style: dashed; border-color: var(--c-text-mute); }
.pg-item.running { border-color: var(--c-accent); }
.pg-item.failed { border-color: var(--c-err); }
.pg-item-bar {
  position: absolute; left: 0; top: 10px; bottom: 10px; width: 4px;
  border-radius: 0 var(--r-sm) var(--r-sm) 0; background: var(--c-accent);
}
.pg-item.tool .pg-item-bar { background: var(--pipe-cat-tool); }
.pg-item.api .pg-item-bar { background: var(--pipe-cat-api); }
.pg-item.llm .pg-item-bar { background: var(--c-ok); }
.pg-item.transform .pg-item-bar { background: var(--c-warn); }
.pg-item.condition .pg-item-bar { background: var(--pipe-cat-condition); }
.pg-item.failed .pg-item-bar { background: var(--c-err); }
.pg-item.skipped .pg-item-bar { background: var(--pipe-cat-muted); }
.pg-item-top { display: flex; align-items: center; gap: var(--sp-2); min-width: 0; }
.pg-item-top .pg-id { min-width: 0; }
.pg-dia-mark { font-size: var(--fs-1); color: var(--pipe-cat-condition); flex: none; }
.pg-item-uses {
  min-width: 0; font-size: var(--fs-1); color: var(--c-text-dim); font-family: var(--font-mono);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
/* 列表里依赖与状态 chip 允许换行，不再按单行裁切 */
.pg-item .pg-chips { flex-wrap: wrap; overflow: visible; margin-top: 0; }
.pg-chip-need { color: var(--c-text-mute); }
.pg-chip-gate { color: var(--pipe-cat-condition); border-color: color-mix(in srgb, var(--pipe-cat-condition) 45%, transparent); }
.pg-item-path {
  min-width: 0; font-size: var(--fs-code); color: var(--c-text-dim); font-family: var(--font-mono);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.pg-item-skip { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.5; }
.pg-error {
  font-size: var(--fs-2); color: var(--c-err); background: var(--skin-code-bg);
  border-radius: var(--r-lg); padding: var(--sp-3); line-height: 1.6;
}
/* 圆角统一由父级 .pipe-board（overflow:hidden）裁切：这里再自带 border+radius
   会叠成双层描边，左上角露缝。flex 撑满剩余高度；margin:auto 让画布在可用
   空间居中，内容超宽时仍可横向滚动且不裁掉左侧。 */
.pg-scroll {
  flex: 1; min-height: 0; overflow: auto; display: flex;
  background-color: var(--c-bg-screen);
  background-image: radial-gradient(color-mix(in srgb, var(--c-text) 22%, transparent) 1px, transparent 1px);
  background-size: 20px 20px;
}
/* stage 只负责占位与居中（margin:auto 在内容超宽时自动归零，滚动仍可用） */
.pg-stage { flex-shrink: 0; margin: auto; }
.pg-canvas { position: relative; flex-shrink: 0; transform-origin: top left; }
.pg-edges { position: absolute; left: 0; top: 0; pointer-events: none; }
.pg-edges path { fill: none; stroke: var(--c-border); stroke-width: 1.5; opacity: .9; }
.pg-edges path.done { stroke: var(--c-text-mute); }
/* 目标步骤运行中：连线流动，表示数据正流进这一步 */
.pg-edges path.flowing {
  stroke: var(--c-accent); stroke-width: 2; opacity: 1;
  stroke-dasharray: 7 6;
  animation: pg-flow .9s linear infinite;
}
/* 条件门控边（if 引用但不在 needs 里）：虚线；off = 这次运行没走这条分支 */
.pg-edges path.gate { stroke: var(--pipe-cat-condition); stroke-dasharray: 5 4; opacity: .75; }
.pg-edges path.off { stroke: var(--pipe-cat-muted); stroke-dasharray: 3 4; opacity: .45; }
/* 分支标注：压在连线中点，off 的一侧跟着灰化 */
.pg-edge-label {
  position: absolute; transform: translate(-50%, -50%); z-index: var(--z-local-1);
  font-size: var(--fs-code); line-height: 1.5; padding: 0 var(--sp-2); border-radius: var(--r-md);
  color: var(--c-text-dim); background: var(--c-bg-screen); border: 1px solid var(--c-border);
  white-space: nowrap; pointer-events: none; font-family: var(--font-mono);
}
.pg-edge-label.branch { color: var(--c-text); }
.pg-edge-label.data { border-color: transparent; background: transparent; color: var(--c-text-mute); }
.pg-edge-label.off { color: var(--c-text-mute); border-style: dashed; }
.pg-node {
  position: absolute; z-index: var(--z-local-2); box-sizing: border-box; padding: var(--sp-2) var(--sp-3) var(--sp-2) var(--sp-4);
  border: 1px solid var(--c-border); border-radius: var(--r-xl);
  background: var(--c-bg-screen); box-shadow: var(--sh-card);
  display: flex; flex-direction: column; gap: var(--sp-1); cursor: pointer;
  transition: transform .15s, box-shadow .15s;
}
.pg-node:hover { transform: translateY(-2px); box-shadow: var(--sh-card); }
.pg-node.active { outline: 2px solid var(--c-accent); outline-offset: 2px; }
/* 未执行（pending）用虚线弱化，已跳过（skipped）灰化虚线——两者不再混为一谈 */
.pg-node.pending { opacity: .72; border-style: dashed; }
.pg-node.skipped { opacity: .5; border-style: dashed; border-color: var(--c-text-mute); }
.pg-node.running { border-color: var(--c-accent); }
/* 运行中：外扩呼吸环 + 左侧色条脉冲，不依赖截图也能看出哪一步在跑 */
.pg-node.running::after {
  content: ''; position: absolute; inset: -4px; border-radius: var(--r-xl);
  border: 2px solid var(--c-accent); pointer-events: none;
  animation: pg-ping 1.6s ease-out infinite;
}
.pg-node.running .pg-bar { animation: pg-bar-pulse 1.1s ease-in-out infinite; }
.pg-node.failed { border-color: var(--c-err); }
.pg-bar { position: absolute; left: 0; top: 10px; bottom: 10px; width: 4px; border-radius: 0 var(--r-sm) var(--r-sm) 0; background: var(--c-accent); }
.pg-node.tool .pg-bar { background: var(--pipe-cat-tool); }
.pg-node.api .pg-bar { background: var(--pipe-cat-api); }
.pg-node.llm .pg-bar { background: var(--c-ok); }
.pg-node.transform .pg-bar { background: var(--c-warn); }
/* 失败压过种类色：写在种类色之后，同权重才能生效 */
.pg-node.failed .pg-bar { background: var(--c-err); }
/* 判定节点：卡片壳让位给 SVG 菱形，文字压在菱形中间带（左右顶点仍是连线锚点） */
.pg-node.decision {
  background: transparent; border: none; box-shadow: none;
  padding: 0; display: block;
}
.pg-node.decision:hover { box-shadow: none; filter: drop-shadow(var(--sh-drop)); }
.pg-node.decision.active { outline: none; }
.pg-node.decision.active .pg-diamond { filter: drop-shadow(0 0 4px var(--c-accent)); }
.pg-node.decision.running::after { display: none; }
.pg-diamond { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
.pg-diamond polygon { fill: var(--c-bg-screen); stroke: var(--c-border); stroke-width: 1.5; }
.pg-node.decision.running .pg-diamond polygon { stroke: var(--c-accent); stroke-width: 2; animation: pg-ping 1.6s ease-out infinite; }
.pg-node.decision.failed .pg-diamond polygon { stroke: var(--c-err); stroke-width: 2; }
.pg-node.decision.skipped .pg-diamond polygon {
  fill: transparent; stroke: var(--c-text-mute); stroke-width: 1.5; stroke-dasharray: 5 4;
}
.pg-cond {
  position: absolute; inset: 0; display: flex; flex-direction: column;
  align-items: center; justify-content: center; gap: var(--sp-1); padding: 0 var(--sp-6);
  box-sizing: border-box; text-align: center;
}
.pg-cond .pg-id { max-width: 100%; font-size: var(--fs-2); }
.pg-cond-val {
  font-size: var(--fs-code); color: var(--c-text-dim); font-family: var(--font-mono);
  white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 100%;
}
.pg-node.decision.skipped .pg-cond-val { color: var(--c-text-mute); }
.pg-top { display: flex; align-items: center; gap: var(--sp-2); min-width: 0; }
.pg-id { font-size: var(--fs-3); font-weight: var(--fw-semibold); color: var(--c-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pg-badge {
  margin-left: auto; width: 18px; height: 18px; border-radius: 50%; flex-shrink: 0;
  box-sizing: border-box;
  display: flex; align-items: center; justify-content: center; font-size: var(--fs-1); color: var(--c-text-on-accent);
}
.pg-badge.ok { background: var(--c-ok); }
.pg-badge.failed { background: var(--c-err); }
.pg-badge.skipped { background: var(--pipe-cat-muted); }
/* 运行中：空圈 + 顶部缺口旋转，比静态省略号更能表示"正在跑" */
.pg-badge.running {
  background: transparent;
  border: 2px solid var(--c-border); border-top-color: var(--c-accent);
  animation: pg-spin .8s linear infinite;
}
.pg-uses {
  font-size: var(--fs-1); color: var(--c-text-dim); font-family: var(--font-mono);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.pg-chips { display: flex; gap: var(--sp-1); flex-wrap: nowrap; overflow: hidden; margin-top: auto; }
.pg-chip {
  font-size: var(--fs-code); line-height: 1.5; padding: var(--sp-1) var(--sp-2); border-radius: var(--r-lg);
  border: 1px solid var(--c-border); color: var(--c-text-dim); white-space: nowrap;
}
/* 文件节点：第二行显示落盘/读取路径（展开 run.date 后的真实路径），超长省略、悬停看全路径 */
.pg-uses-path { font-size: var(--fs-code); color: var(--c-text-mute); }
.pg-chip-gate { color: var(--pipe-cat-condition); border-color: color-mix(in srgb, var(--pipe-cat-condition) 45%, transparent); }
@keyframes pg-ping {
  0% { opacity: .5; transform: scale(1); }
  70% { opacity: 0; transform: scale(1.05); }
  100% { opacity: 0; transform: scale(1.05); }
}
@keyframes pg-bar-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: .3; }
}
@keyframes pg-spin {
  to { transform: rotate(360deg); }
}
@keyframes pg-flow {
  to { stroke-dashoffset: -13; }
}
/* 系统开启"减少动态效果"时保留颜色区分，去掉所有动画 */
@media (prefers-reduced-motion: reduce) {
  .pg-node.running,
  .pg-node.running::after,
  .pg-node.running .pg-bar,
  .pg-node.decision.running .pg-diamond polygon,
  .pg-badge.running,
  .pg-edges path.flowing { animation: none; }
}

/* ---------- 编辑态：拖拽连线 / 点线删边 ---------- */
/* 节点右侧端口：鼠标悬停或选中节点时浮现，拖到目标节点 = 加依赖 */
.pg-port {
  position: absolute; right: -7px; top: 50%; transform: translateY(-50%);
  width: 14px; height: 14px; border-radius: 50%;
  background: var(--c-bg-screen); border: 2px solid var(--c-accent);
  cursor: crosshair; touch-action: none; z-index: var(--z-local-4);
  opacity: 0; transition: opacity .12s, background .12s;
}
.pg-node:hover .pg-port, .pg-node.active .pg-port { opacity: 1; }
.pg-port:hover { background: var(--c-accent); }
/* 点击端口进入点选连线：来源节点虚线高亮，目标节点十字光标 */
.pg-wrap.pg-linking-mode .pg-node { cursor: crosshair; }
.pg-node.pg-link-src .pg-diamond polygon,
.pg-node.pg-link-src .pg-bar { box-shadow: 0 0 0 2px color-mix(in srgb, var(--c-accent) 35%, transparent); }
.pg-wrap.pg-linking-mode .pg-node:not(.pg-link-src):hover { outline: 2px dashed var(--c-accent); outline-offset: 3px; }
/* 拖拽落点高亮 */
.pg-node.pg-drop {
  outline: 2px solid var(--c-accent); outline-offset: 3px;
  background: var(--c-bg-active);
}
/* 连线点击区：svg 整体 pointer-events:none，命中区单独打开 */
.pg-edges path.edge-sel { stroke: var(--c-accent); stroke-width: 2.4; opacity: 1; }
.pg-edges path.pg-edge-hit {
  stroke: transparent; stroke-width: 12; pointer-events: stroke; cursor: pointer;
}
.pg-edges path.pg-edge-hit:hover { stroke: color-mix(in srgb, var(--c-accent) 16%, transparent); }
/* 拖拽预览层（fixed 视口坐标） */
.pg-drag-layer {
  position: fixed; left: 0; top: 0; width: 100vw; height: 100vh;
  pointer-events: none; z-index: var(--z-context-menu); overflow: visible;
}
.pg-drag-layer path { fill: none; stroke: var(--c-accent); stroke-width: 2; stroke-dasharray: 6 5; }
</style>
