<script setup lang="ts">
// 编排流程图：定时任务内联 Definition 的主体视图。SVG 连线 + 卡片节点，无第三方图库。
// 分层规则复刻 internal/pipeline 的 needs 语义：
//   缺省 = 依赖数组前一步（顺序）、[] = 无依赖可并行、id 列表 = 菱形 DAG。
// steps 传入时叠加运行状态；点击节点 emit select，详情由父级 Inspector 展示。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { PipelineGraphStep, PipelineStepResult } from '../../api/pipelines'
import { formatElapsed, formatDuration } from '../../lib/common'
import { useNow } from '../../composables/useNow'

interface LayoutNode {
  step: PipelineGraphStep
  x: number
  y: number
  status: string
  result?: PipelineStepResult
  kind: string
}

interface Edge {
  d: string
  /** 目标步骤运行中：连线做流动动效（表示数据正流进这一步） */
  flowing: boolean
  /** 上下游都已完成：连线着已完成色 */
  done: boolean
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
}>()
const emit = defineEmits<{
  select: [payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null]
  'update:selected': [id: string]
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

const NODE_W = 208
const NODE_H = 76
const GAP_X = 96
const GAP_Y = 26
const PAD = 28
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
  if (uses.startsWith('tool/')) return 'tool'
  if (uses.startsWith('api/')) return 'api'
  if (uses === 'llm') return 'llm'
  return 'other'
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
      })
    })
  })

  const byId = new Map(nodes.map(n => [n.step.id, n]))
  const edges: Edge[] = []
  steps.forEach((s, i) => {
    const target = byId.get(s.id)
    if (!target) return
    for (const dep of dependencies(i)) {
      const from = byId.get(dep)
      if (!from) continue
      const x1 = from.x + NODE_W
      const y1 = from.y + NODE_H / 2
      const x2 = target.x
      const y2 = target.y + NODE_H / 2
      const bend = Math.max(32, (x2 - x1) / 2)
      edges.push({
        d: `M ${x1} ${y1} C ${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`,
        flowing: target.status === 'running',
        done: from.status === 'ok' && (target.status === 'ok' || target.status === 'running'),
      })
    }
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
  const out = [n.kind]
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
  const next = selectedId.value === n.step.id ? '' : n.step.id
  innerId.value = next
  emit('update:selected', next)
  emit('select', next ? { step: n.step, result: n.result } : null)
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

/** 只在有富余时放大：取宽高两个方向的较小比例，按 0.05 步进避免抖动 */
const scale = computed(() => {
  const w = layout.value.width
  const h = layout.value.height
  if (!w || !h || !availW.value || !availH.value) return 1
  const k = Math.min(availW.value / w, availH.value / h)
  if (k < 1.05) return 1
  return Math.min(1.5, Math.floor(k * 20) / 20)
})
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
</script>

<template>
<div class="pg-wrap">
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
        <code class="pg-id">{{ n.step.id }}</code>
        <span class="pg-item-uses">{{ n.step.uses }}</span>
        <span v-if="n.status && n.status !== 'pending'" class="pg-badge" :class="n.status">{{ statusMark(n.status) }}</span>
      </span>
      <span class="pg-chips">
        <span class="pg-chip pg-chip-need">{{ needsText(n) }}</span>
        <span v-for="c in chips(n)" :key="c" class="pg-chip">{{ c }}</span>
      </span>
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
            <path d="M 0 0 L 9 4.5 L 0 9 z" fill="var(--border)" />
          </marker>
          <marker :id="arrowActiveId" markerWidth="9" markerHeight="9" refX="8" refY="4.5" orient="auto">
            <path d="M 0 0 L 9 4.5 L 0 9 z" fill="var(--accent)" />
          </marker>
        </defs>
        <path
          v-for="(e, i) in layout.edges"
          :key="i"
          :d="e.d"
          :class="{ done: e.done, flowing: e.flowing }"
          :marker-end="e.flowing ? `url(#${arrowActiveId})` : `url(#${arrowId})`"
        />
      </svg>
      <div
        v-for="n in layout.nodes"
        :key="n.step.id"
        class="pg-node"
        :class="[n.kind, n.status, { active: selectedId === n.step.id }]"
        :style="{ left: n.x + 'px', top: n.y + 'px', width: NODE_W + 'px', height: NODE_H + 'px' }"
        :title="n.step.uses"
        @click="toggle(n)"
      >
        <span class="pg-bar"></span>
        <div class="pg-top">
          <code class="pg-id">{{ n.step.id }}</code>
          <!-- pending 不占位：未执行步骤只靠虚线弱化，不显示空徽标 -->
          <span v-if="n.status && n.status !== 'pending'" class="pg-badge" :class="n.status">{{ statusMark(n.status) }}</span>
        </div>
        <div class="pg-uses">{{ n.step.uses }}</div>
        <div class="pg-chips">
          <span v-for="c in chips(n)" :key="c" class="pg-chip">{{ c }}</span>
        </div>
      </div>
    </div>
    </div>
  </div>
</div>
</template>

<style scoped>
.pg-wrap { min-width: 0; width: 100%; flex: 1; min-height: 0; display: flex; flex-direction: column; }
/* 窄屏纵向列表：按层序一条条读，不依赖画布横向/纵向滚动 */
.pg-list {
  flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column;
  gap: 8px; padding: 10px; background: var(--bg);
}
/* 步骤条不允许被压扁，超出由列表滚动 */
.pg-list > * { flex: 0 0 auto; }
.pg-item {
  position: relative; width: 100%; box-sizing: border-box; text-align: left;
  border: 1px solid var(--border); border-radius: 12px; background: var(--bg);
  padding: 9px 12px 8px 15px; display: flex; flex-direction: column; gap: 5px;
  cursor: pointer; font: inherit; color: inherit;
}
.pg-item.active { outline: 2px solid var(--accent); outline-offset: 2px; }
.pg-item.pending { opacity: .72; border-style: dashed; }
.pg-item.skipped { opacity: .45; }
.pg-item.running { border-color: var(--accent); }
.pg-item.failed { border-color: var(--dw-err); }
.pg-item-bar {
  position: absolute; left: 0; top: 10px; bottom: 10px; width: 4px;
  border-radius: 0 4px 4px 0; background: var(--accent);
}
.pg-item.tool .pg-item-bar { background: #3b82f6; }
.pg-item.api .pg-item-bar { background: #8b5cf6; }
.pg-item.llm .pg-item-bar { background: #10a37f; }
.pg-item.failed .pg-item-bar { background: var(--dw-err); }
.pg-item-top { display: flex; align-items: center; gap: 8px; min-width: 0; }
.pg-item-top .pg-id { min-width: 0; }
.pg-item-uses {
  min-width: 0; font-size: 11px; color: var(--text-dim); font-family: var(--mono, monospace);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
/* 列表里依赖与状态 chip 允许换行，不再按单行裁切 */
.pg-item .pg-chips { flex-wrap: wrap; overflow: visible; margin-top: 0; }
.pg-chip-need { color: var(--text-muted); }
.pg-error {
  font-size: 12px; color: var(--dw-err); background: var(--code-bg);
  border-radius: 10px; padding: 14px; line-height: 1.6;
}
/* 圆角统一由父级 .pipe-board（overflow:hidden）裁切：这里再自带 border+radius
   会叠成双层描边，左上角露缝。flex 撑满剩余高度；margin:auto 让画布在可用
   空间居中，内容超宽时仍可横向滚动且不裁掉左侧。 */
.pg-scroll {
  flex: 1; min-height: 0; overflow: auto; display: flex;
  background-color: var(--bg);
  background-image: radial-gradient(rgba(128, 128, 128, .22) 1px, transparent 1px);
  background-size: 20px 20px;
}
/* stage 只负责占位与居中（margin:auto 在内容超宽时自动归零，滚动仍可用） */
.pg-stage { flex-shrink: 0; margin: auto; }
.pg-canvas { position: relative; flex-shrink: 0; transform-origin: top left; }
.pg-edges { position: absolute; left: 0; top: 0; pointer-events: none; }
.pg-edges path { fill: none; stroke: var(--border); stroke-width: 1.5; opacity: .9; }
.pg-edges path.done { stroke: var(--text-muted); }
/* 目标步骤运行中：连线流动，表示数据正流进这一步 */
.pg-edges path.flowing {
  stroke: var(--accent); stroke-width: 2; opacity: 1;
  stroke-dasharray: 7 6;
  animation: pg-flow .9s linear infinite;
}
.pg-node {
  position: absolute; box-sizing: border-box; padding: 10px 12px 8px 15px;
  border: 1px solid var(--border); border-radius: 12px;
  background: var(--bg); box-shadow: 0 2px 10px rgba(0, 0, 0, .07);
  display: flex; flex-direction: column; gap: 5px; cursor: pointer;
  transition: transform .15s, box-shadow .15s;
}
.pg-node:hover { transform: translateY(-2px); box-shadow: 0 6px 18px rgba(0, 0, 0, .12); }
.pg-node.active { outline: 2px solid var(--accent); outline-offset: 2px; }
/* 未执行（pending）用虚线弱化，已跳过（skipped）整体淡出——两者不再混为一谈 */
.pg-node.pending { opacity: .72; border-style: dashed; }
.pg-node.skipped { opacity: .45; }
.pg-node.running { border-color: var(--accent); }
/* 运行中：外扩呼吸环 + 左侧色条脉冲，不依赖截图也能看出哪一步在跑 */
.pg-node.running::after {
  content: ''; position: absolute; inset: -4px; border-radius: 16px;
  border: 2px solid var(--accent); pointer-events: none;
  animation: pg-ping 1.6s ease-out infinite;
}
.pg-node.running .pg-bar { animation: pg-bar-pulse 1.1s ease-in-out infinite; }
.pg-node.failed { border-color: var(--dw-err); }
.pg-bar { position: absolute; left: 0; top: 10px; bottom: 10px; width: 4px; border-radius: 0 4px 4px 0; background: var(--accent); }
.pg-node.tool .pg-bar { background: #3b82f6; }
.pg-node.api .pg-bar { background: #8b5cf6; }
.pg-node.llm .pg-bar { background: #10a37f; }
/* 失败压过种类色：写在种类色之后，同权重才能生效 */
.pg-node.failed .pg-bar { background: var(--dw-err); }
.pg-top { display: flex; align-items: center; gap: 8px; min-width: 0; }
.pg-id { font-size: 13px; font-weight: 650; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pg-badge {
  margin-left: auto; width: 18px; height: 18px; border-radius: 50%; flex-shrink: 0;
  box-sizing: border-box;
  display: flex; align-items: center; justify-content: center; font-size: 11px; color: #fff;
}
.pg-badge.ok { background: var(--dw-ok); }
.pg-badge.failed { background: var(--dw-err); }
.pg-badge.skipped { background: #9e9e9e; }
/* 运行中：空圈 + 顶部缺口旋转，比静态省略号更能表示"正在跑" */
.pg-badge.running {
  background: transparent;
  border: 2px solid var(--border); border-top-color: var(--accent);
  animation: pg-spin .8s linear infinite;
}
.pg-uses {
  font-size: 11px; color: var(--text-dim); font-family: var(--mono, monospace);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.pg-chips { display: flex; gap: 4px; flex-wrap: nowrap; overflow: hidden; margin-top: auto; }
.pg-chip {
  font-size: 9px; line-height: 1.5; padding: 1px 6px; border-radius: 10px;
  border: 1px solid var(--border); color: var(--text-dim); white-space: nowrap;
}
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
  .pg-badge.running,
  .pg-edges path.flowing { animation: none; }
}
</style>
