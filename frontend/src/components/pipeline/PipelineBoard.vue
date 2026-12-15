<script setup lang="ts">
// 编排画布卡片（纯画布，不再内置右侧检查器）：
//   - 编辑态：标题/步数层数/缩放/JSON、图例、悬浮组件库、画布、实时校验底栏 + 问题列表；
//   - 只读态（运行回放）：回放图例、画布、只读提示底栏；无组件库 / 无端口；
//   - 选中态（节点 / 依赖边 / 悬停边）全部由父级控制，本组件只转发事件与处理画布内编辑
//     （组件库加步骤、拖线加依赖）。
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { PipelineGraphStep, PipelineStepResult } from '../../api/pipelines'
import {
  collectDefinitionIssues, depsOfStep, parseDefinition, serializeDefinition, stepsOf, upsertStep, type RawStep,
} from '../../lib/pipelineDefinition'
import {
  PALETTE_GROUPS, PALETTE_USES, familyOfUses, kindIcon, metaForUses, newStepForUses,
} from '../../lib/pipelineFieldSpec'
import { showToast } from '../../lib/common'
import PipelineGraph from './PipelineGraph.vue'
import Textarea from '../ui/Textarea.vue'

const props = defineProps<{
  /** 运行结果（只读回放 / 模拟运行） */
  steps?: PipelineStepResult[]
  /** 只读（运行回放） */
  readonly?: boolean
  /** 模拟运行中：隐藏组件库、禁用连线编辑（画布仍显示模拟结果） */
  locked?: boolean
  /** 选中的步骤 id（受控） */
  selected?: string
  /** 高亮依赖边（from|to） */
  highlightEdge?: string
  /** 静态预授权，用于未授权收件人提醒 */
  allowWrite?: string | string[]
  /** 头部标题（默认：编辑态「编排画布」/ 只读态「回放画布」） */
  title?: string
  /** 隐藏步数·层数（回放头部用 tools 插槽自带统计） */
  hideCount?: boolean
  /** 隐藏 JSON 按钮（回放页不需要） */
  hideJson?: boolean
  /** JSON 按钮改为 emit('json')，由父级打开 JSON 对话框（不内联切换） */
  externalJson?: boolean
  /** 只读底栏提示文案 */
  readonlyHint?: string
}>()
const definition = defineModel<string>({ required: true })
const json = defineModel<boolean>('json', { default: false })
const emit = defineEmits<{
  select: [payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null]
  'update:selected': [id: string]
  'edge-select': [payload: { from: string; to: string; gate: boolean } | null]
  json: []
}>()

const JSON_HINT = 'uses 支持 tool/<工具名>、api/<站内路径>、llm、condition/eval、condition/llm、transform/map；needs 不填 = 依赖前一步，填 [] = 同层并行，填 id 列表 = DAG；when 可选 on_success / on_failure / always，if 为数据条件（true / false 或一个 {{ steps.<id>.<字段> }} 引用，须在上游 needs 内）；retry 为 0–5；写类工具与非 GET 的 api 步骤须列入静态预授权。'
const DEFAULT_RO_HINT = '只读回放：定义取自这次运行的历史快照（不随当前草稿变化），点节点查看输入、输出与跳过 / 失败原因。'

const paletteOpen = ref(false)
const paletteDragUses = ref('')
const dragOverCanvas = ref(false)
const zoomMode = ref<'fit' | 'manual'>('fit')
const zoomValue = ref(1)
const graphScale = ref(1)
const issuesOpen = ref(false)

const editable = computed(() => !props.readonly && !props.locked)
const parsedDef = computed(() => parseDefinition(definition.value))
const stepList = computed<RawStep[]>(() => stepsOf(parsedDef.value))
const issues = computed(() => {
  if (props.readonly) return { errors: [] as { stepId: string; message: string }[], warnings: [] as { stepId: string; message: string }[] }
  const def = parsedDef.value
  if (!def) return { errors: [{ stepId: '', message: 'Definition 不是合法 JSON' }], warnings: [] }
  return collectDefinitionIssues(def, props.allowWrite)
})
const errorCount = computed(() => issues.value.errors.length)
const warnCount = computed(() => issues.value.warnings.length)
const defIssue = computed(() => issues.value.errors[0]?.message || '')
const allIssues = computed(() => [
  ...issues.value.errors.map(x => ({ ...x, kind: 'err' as const })),
  ...issues.value.warnings.map(x => ({ ...x, kind: 'warn' as const })),
])
const issueTotal = computed(() => allIssues.value.length)

const layersCount = computed(() => {
  const steps = stepList.value
  if (!steps.length) return 0
  const idx = new Map(steps.map((s, i) => [String(s.id), i]))
  const layer = new Array(steps.length).fill(-1)
  const deps = steps.map((s, i) => depsOfStep(steps, i).filter(d => idx.has(d) && d !== String(s.id)))
  for (let i = 0; i < steps.length; i++) if (!deps[i].length) layer[i] = 0
  for (let guard = 0; guard < steps.length + 1; guard++) {
    let changed = false
    for (let i = 0; i < steps.length; i++) {
      if (layer[i] >= 0) continue
      if (deps[i].every(d => layer[idx.get(d) as number] >= 0)) {
        layer[i] = Math.max(...deps[i].map(d => layer[idx.get(d) as number])) + 1
        changed = true
      }
    }
    if (!changed) break
  }
  return Math.max(1, ...layer.map(l => (l < 0 ? 0 : l))) + 1
})

const paletteGroups = computed(() => PALETTE_GROUPS.map(g => ({
  group: g,
  items: PALETTE_USES.filter(u => metaForUses(u)?.group === g).map(u => ({ uses: u, meta: metaForUses(u) })),
})))

// ---- 选中 / 事件转发 ----
function jumpToIssue(it: { stepId: string; message: string; kind: 'err' | 'warn' }) {
  issuesOpen.value = false
  const target = it.stepId ? stepList.value.find(s => String(s.id) === it.stepId) : null
  if (target) {
    emit('update:selected', String(target.id))
    emit('select', null)
    emit('edge-select', null)
  } else {
    showToast(it.message)
  }
}
function onGraphSelected(id: string) {
  emit('update:selected', id)
}
function onGraphSelect(payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null) {
  emit('select', payload)
}
function onEdgeSelect(edge: { from: string; to: string; gate: boolean } | null) {
  emit('edge-select', edge)
}

function onScaleChange(v: number) {
  graphScale.value = v
}
function zoomBy(delta: number) {
  zoomMode.value = 'manual'
  zoomValue.value = Math.max(0.4, Math.min(1.6, Math.round((graphScale.value + delta) * 100) / 100))
}
function zoomFit() {
  zoomMode.value = 'fit'
}

// ---- 组件库（画布左侧悬浮框） ----
function onWorkClick(e: MouseEvent) {
  if (!paletteOpen.value) return
  const t = e.target as Element | null
  if (t?.closest?.('.pipe-palette-float') || t?.closest?.('.pipe-fab')) return
  paletteOpen.value = false
}
function onWindowKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && paletteOpen.value) paletteOpen.value = false
}
watch(() => props.readonly || props.locked || json.value, (v) => { if (v) paletteOpen.value = false })

// ---- 组件库添加（点击 / 拖拽到画布） ----
function addStepWith(uses: string, dependsOn = '') {
  if (!editable.value) return
  const def = parsedDef.value
  if (!def) {
    showToast('Definition 不是合法 JSON，先在 JSON 对话框修正')
    return
  }
  const step = newStepForUses(uses, stepList.value)
  const dep = dependsOn && stepList.value.some(s => String(s.id) === dependsOn) ? dependsOn : ''
  if (dep) step.needs = [dep]
  definition.value = serializeDefinition(upsertStep(def, null, step))
  emit('edge-select', null)
  emit('update:selected', String(step.id))
  emit('select', null)
  showToast(dep ? `已添加步骤 ${step.id}（依赖 ${dep}）` : `已添加步骤 ${step.id}（默认依赖前一步）`)
}
function onAddStep(uses: string) {
  addStepWith(uses)
}
function onPaletteDragStart(e: DragEvent, uses: string) {
  if (!editable.value) return
  paletteDragUses.value = uses
  dragOverCanvas.value = false
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'copy'
    try { e.dataTransfer.setData('text/plain', uses) } catch { /* 某些环境只读 */ }
  }
}
function onPaletteDragEnd() {
  paletteDragUses.value = ''
  dragOverCanvas.value = false
}
function onCanvasDragOver(e: DragEvent) {
  if (!editable.value) return
  if (!paletteDragUses.value && !(e.dataTransfer?.types || []).includes('text/plain')) return
  e.preventDefault()
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy'
  dragOverCanvas.value = true
}
function onCanvasDragLeave(e: DragEvent) {
  const box = e.currentTarget as HTMLElement | null
  const next = e.relatedTarget as Node | null
  if (!box || !next || !box.contains(next)) dragOverCanvas.value = false
}
function onCanvasDrop(e: DragEvent) {
  if (!editable.value) return
  e.preventDefault()
  const uses = paletteDragUses.value || (e.dataTransfer?.getData('text/plain') || '')
  dragOverCanvas.value = false
  paletteDragUses.value = ''
  if (!uses || !metaForUses(uses)) return
  // 落在节点上 = 新步骤依赖这个节点；落在空白处 = 默认追加到末尾
  const t = e.target as Element | null
  const node = t?.closest?.('.pg-node')
  const dep = node?.querySelector('.pg-id')?.textContent?.trim() || ''
  addStepWith(uses, dep)
}

// ---- 画布拖线加依赖 ----
function currentDeps(steps: RawStep[], idx: number): string[] {
  const n = steps[idx]?.needs
  if (Array.isArray(n)) return n.map(String)
  return idx > 0 ? [String(steps[idx - 1].id)] : []
}
function onConnect({ from, to }: { from: string; to: string }) {
  if (!editable.value) return
  const def = parsedDef.value
  if (!def) return
  const steps = stepsOf(def)
  const idx = steps.findIndex(s => s.id === to)
  if (idx < 0 || from === to || !steps.some(s => s.id === from)) return
  const deps = currentDeps(steps, idx)
  if (deps.includes(from)) return
  definition.value = serializeDefinition(upsertStep(def, idx, { ...steps[idx], needs: [...deps, from] }))
  emit('edge-select', null)
  showToast(`已添加依赖：${from} → ${to}`)
}

// 定义变化：选中的步骤 / 边失效时通知父级清理（只读回放时选中来自 URL，同样需要清理）
watch(() => definition.value, () => {
  const def = parsedDef.value
  if (!def) return
  if (props.selected) {
    const still = stepsOf(def).some(s => String(s.id) === props.selected)
    if (!still) {
      emit('update:selected', '')
      emit('select', null)
      emit('edge-select', null)
    }
  }
})

onMounted(() => {
  window.addEventListener('keydown', onWindowKeydown)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onWindowKeydown)
})
</script>

<template>
<section class="pipe-board">
  <div class="pipe-board-head">
    <span class="pipe-eyebrow">{{ title || (readonly ? '回放画布' : '编排画布') }}</span>
    <span v-if="!json && !hideCount" class="pipe-count">{{ stepList.length }} 步 · {{ layersCount }} 层</span>
    <div class="pipe-board-tools">
      <slot name="tools" />
      <div v-if="!readonly && !locked && !json" class="pipe-zoomctl">
        <button type="button" title="缩小" aria-label="缩小" @click="zoomBy(-0.1)">−</button>
        <span class="pipe-zoom-pct">{{ Math.round(graphScale * 100) }}%</span>
        <button type="button" title="放大" aria-label="放大" @click="zoomBy(0.1)">+</button>
        <button type="button" class="wide" title="适应画布" @click="zoomFit">适应</button>
      </div>
      <button
        v-if="!hideJson && !json" type="button" class="pipe-tool"
        @click="externalJson ? emit('json') : (json = true)"
      >JSON</button>
      <button
        v-else-if="!hideJson && json && !externalJson" type="button" class="pipe-tool pipe-tool-on"
        @click="json = false"
      >返回流程图</button>
    </div>
  </div>

  <!-- 内联 JSON 模式（运行回放页等老入口保留；任务详情页走 JSON 对话框） -->
  <div v-if="json && !externalJson" class="pipe-json">
    <Textarea v-model="definition" mono spellcheck="false" :readonly="readonly" />
    <p v-if="!readonly && defIssue" class="pipe-def-err">校验未通过：{{ defIssue }}</p>
    <p class="pipe-json-hint">{{ JSON_HINT }}</p>
  </div>

  <template v-else>
    <div class="pipe-legend" :class="{ ro: readonly }">
      <template v-if="readonly">
        <span><i class="pipe-lg-dot ok" />成功</span>
        <span><i class="pipe-lg-dot idle" />跳过（保留在 DAG）</span>
        <span><i class="pipe-lg-dot bad" />失败</span>
        <span><i class="pipe-lg-line dash" />if 门控边</span>
        <span class="spacer" />
        <span>只读</span>
      </template>
      <template v-else>
        <span><i class="pipe-lg-line" />依赖</span>
        <span><i class="pipe-lg-line dash" />if 门控</span>
        <span><i class="pipe-lg-dot" />菱形 = 判定</span>
        <span>拖端口 = 加依赖</span>
        <span>点连线 = 查看 / 移除</span>
      </template>
    </div>

    <div
      class="pipe-graph-wrap" :class="{ 'drag-over': dragOverCanvas, ro: readonly }"
      @click="onWorkClick"
      @dragover="onCanvasDragOver" @dragleave="onCanvasDragLeave" @drop="onCanvasDrop"
    >
      <!-- 组件库：左上角按钮 + 悬浮在画布左侧的浮层（不占列宽） -->
      <div v-if="editable" class="pipe-canvas-overlay">
        <button
          type="button" class="pipe-fab" :class="{ active: paletteOpen }"
          :aria-expanded="paletteOpen" aria-controls="pipe-palette-float"
          @click.stop="paletteOpen = !paletteOpen"
        >
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10 M3 8h10" /></svg>
          组件
        </button>
        <aside
          v-if="paletteOpen" id="pipe-palette-float" class="pipe-palette-float"
          aria-label="组件库" @click.stop
        >
          <div class="pipe-pal-head">
            <span class="pipe-pal-title">组件库</span>
            <button type="button" class="pipe-pal-close" title="收起组件库" aria-label="收起组件库" @click.stop="paletteOpen = false">×</button>
          </div>
          <div class="pipe-pal-groups">
            <div v-for="g in paletteGroups" :key="g.group" class="pipe-pal-group">
              <div class="pipe-pal-gtitle">{{ g.group }}</div>
              <div class="pipe-pal-items">
                <button
                  v-for="it in g.items" :key="it.uses" type="button"
                  class="pipe-pal-item" :class="`k-${familyOfUses(it.uses)}`"
                  :title="`点击添加，或拖到画布（落在节点上则依赖该节点）· ${it.uses}`"
                  draggable="true"
                  @dragstart="onPaletteDragStart($event, it.uses)"
                  @dragend="onPaletteDragEnd"
                  @click="onAddStep(it.uses)"
                >
                  <span class="pipe-pal-ic" v-html="kindIcon(it.meta?.icon || 'file')" />
                  <span class="pipe-pal-txt"><b>{{ it.meta?.label }}</b><small>{{ it.uses }}</small></span>
                </button>
              </div>
            </div>
          </div>
          <div class="pipe-pal-foot">点组分追加到末尾（默认依赖前一步）；点画布空白 / Esc 收起</div>
        </aside>
      </div>
      <PipelineGraph
        :definition="definition" :steps="steps" :selected="selected || ''" :editable="editable"
        :fit="readonly ? true : (zoomMode === 'fit')" :zoom="readonly ? 0 : (zoomMode === 'manual' ? zoomValue : 0)"
        :highlight-edge="highlightEdge"
        @select="onGraphSelect" @update:selected="onGraphSelected"
        @connect="onConnect" @edge-select="onEdgeSelect" @scale-change="onScaleChange"
      />
    </div>

    <slot name="banner" />

    <div v-if="!readonly" class="pipe-valwrap">
      <div class="pipe-valbar" :class="{ bad: errorCount > 0, warn: !errorCount && warnCount > 0 }">
        <button v-if="issueTotal" type="button" class="pipe-valbtn" @click="issuesOpen = !issuesOpen">
          <i class="pipe-vdot" />
          <span>{{ errorCount ? `校验未通过（${errorCount}）：${issues.errors[0].message}` : `结构校验通过，${warnCount} 条提醒：${issues.warnings[0].message}` }}</span>
          <em v-if="issueTotal > 1" class="pipe-valmore">{{ issuesOpen ? '收起' : `共 ${issueTotal} 项` }}</em>
        </button>
        <span v-else class="pipe-valok"><i class="pipe-vdot ok" />结构校验通过（{{ stepList.length }} 步）</span>
        <span class="spacer" />
      </div>
      <div v-if="issuesOpen && issueTotal" class="pipe-issues">
        <button
          v-for="(it, i) in allIssues" :key="i" type="button" class="pipe-issue" :class="it.kind"
          @click="jumpToIssue(it)"
        >
          <span class="pipe-issue-k">{{ it.kind === 'err' ? '错误' : '提醒' }}</span>
          <span>{{ it.message }}<template v-if="it.stepId">（<code>{{ it.stepId }}</code>）</template></span>
        </button>
      </div>
    </div>
    <div v-else class="pipe-valbar ro-hint">{{ readonlyHint || DEFAULT_RO_HINT }}</div>
  </template>
</section>
</template>

<style scoped>
.pipe-board {
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  display: flex; flex-direction: column; min-width: 0; min-height: 0; height: 100%; overflow: hidden;
}
.pipe-board-head {
  flex: none; display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-3);
  border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg); flex-wrap: wrap;
}
.pipe-eyebrow { font-size: var(--fs-code); font-weight: var(--fw-semibold); letter-spacing: .08em; color: var(--c-text-dim); text-transform: uppercase; }
.pipe-count { font-size: var(--fs-code); color: var(--c-text-mute); font-family: var(--font-mono); }
.pipe-board-tools { margin-left: auto; display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; justify-content: flex-end; }
.pipe-tool {
  font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md);
  border: 1px solid var(--c-border); background: var(--c-bg-screen); color: var(--c-text-dim); cursor: pointer;
}
.pipe-tool:hover { color: var(--c-accent); border-color: var(--c-accent); }
.pipe-tool-on { color: var(--c-accent); border-color: var(--c-accent); background: var(--c-bg-active); }
.pipe-zoomctl { display: inline-flex; align-items: center; gap: var(--sp-1); }
.pipe-zoomctl button {
  border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-sm);
  width: 22px; height: 22px; padding: 0; font-size: var(--fs-2); line-height: 1; color: var(--c-text-dim); cursor: pointer;
}
.pipe-zoomctl button.wide { width: auto; padding: 0 var(--sp-2); font-size: var(--fs-code); }
.pipe-zoomctl button:hover { color: var(--c-accent); border-color: var(--c-accent); }
.pipe-zoom-pct { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); min-width: 32px; text-align: center; }

/* JSON 内联视图 */
.pipe-json { flex: 1; min-height: 0; display: flex; flex-direction: column; padding: var(--sp-2) var(--sp-3) var(--sp-3); gap: var(--sp-2); }
.pipe-json textarea { flex: 1; min-height: 160px; resize: none; width: 100%; box-sizing: border-box; font-size: var(--fs-1); line-height: 1.55; border: 1px solid var(--c-border); border-radius: var(--r-md); background: var(--c-bg-screen); color: var(--c-text); padding: var(--sp-2) var(--sp-2); }
.pipe-json-hint { margin: 0; font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.5; }
.pipe-def-err { margin: 0; font-size: var(--fs-1); color: var(--c-err); }

/* 图例 */
.pipe-legend {
  flex: none; display: flex; align-items: center; flex-wrap: wrap; gap: var(--sp-1) var(--sp-3);
  padding: var(--sp-1) var(--sp-2); border-bottom: 1px solid var(--c-border);
  font-size: var(--fs-code); color: var(--c-text-mute); background: var(--skin-code-bg);
}
.pipe-legend span { display: inline-flex; align-items: center; gap: var(--sp-1); white-space: nowrap; }
.pipe-lg-line { display: inline-block; width: 16px; height: 0; border-top: 1.6px solid var(--c-text-mute); }
.pipe-lg-line.dash { border-top-style: dashed; }
.pipe-lg-dot { display: inline-block; width: 7px; height: 7px; border-radius: 50%; background: var(--c-ok); }
.pipe-lg-dot.ok { background: var(--c-ok); }
.pipe-lg-dot.idle { background: var(--c-text-mute); }
.pipe-lg-dot.bad { background: var(--c-err); }

/* 画布 */
.pipe-graph-wrap { flex: 1; min-height: 0; display: flex; flex-direction: column; position: relative; }
.pipe-graph-wrap.drag-over { outline: 2px dashed var(--c-accent); outline-offset: -4px; background: color-mix(in srgb, var(--c-accent) 5%, transparent); }
.pipe-canvas-overlay {
  position: absolute; top: 8px; left: 8px; bottom: 8px; z-index: var(--z-local-8);
  display: flex; flex-direction: column; align-items: flex-start; gap: var(--sp-2); pointer-events: none;
}
.pipe-fab {
  pointer-events: auto; display: inline-flex; align-items: center; gap: var(--sp-1);
  border: 1px solid var(--c-border); background: var(--c-bg-screen); color: var(--c-text-dim);
  border-radius: var(--r-lg); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-1); font-weight: var(--fw-semibold); cursor: pointer;
  box-shadow: var(--sh-card);
}
.pipe-fab svg { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.6; stroke-linecap: round; }
.pipe-fab:hover, .pipe-fab.active { color: var(--c-accent); border-color: var(--c-accent); }
.pipe-palette-float {
  pointer-events: auto; display: flex; flex-direction: column; width: 200px;
  max-height: calc(100% - 38px); min-height: 0; overflow: hidden;
  border: 1px solid var(--c-border); border-radius: var(--r-xl);
  background: var(--c-bg-screen); box-shadow: var(--sh-modal);
}
.pipe-pal-head {
  flex: none; display: flex; align-items: center; justify-content: space-between;
  padding: var(--sp-2) var(--sp-2) var(--sp-2) var(--sp-2); border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg);
}
.pipe-pal-title { font-size: var(--fs-code); font-weight: var(--fw-semibold); letter-spacing: .05em; color: var(--c-text-dim); }
.pipe-pal-close { border: 0; background: none; color: var(--c-text-mute); font-size: var(--fs-4); line-height: 1; cursor: pointer; padding: var(--sp-1) var(--sp-1); border-radius: var(--r-sm); }
.pipe-pal-close:hover { color: var(--c-text); background: var(--c-bg-hover); }
.pipe-pal-groups { flex: 1; min-height: 0; overflow-y: auto; padding: var(--sp-2) var(--sp-2); display: flex; flex-direction: column; gap: var(--sp-1); }
.pipe-pal-group { display: flex; flex-direction: column; gap: var(--sp-1); }
.pipe-pal-gtitle { font-size: var(--fs-code); font-weight: var(--fw-semibold); color: var(--c-text-mute); letter-spacing: .05em; padding: var(--sp-1) var(--sp-1) var(--sp-1); }
.pipe-pal-items { display: flex; flex-direction: column; gap: var(--sp-1); }
.pipe-pal-item {
  display: flex; align-items: center; gap: var(--sp-2); width: 100%; text-align: left;
  border: 1px solid transparent; background: none; border-radius: var(--r-md); padding: var(--sp-1) var(--sp-1); cursor: pointer; color: var(--c-text);
}
.pipe-pal-item:hover { background: var(--c-bg-hover); border-color: var(--c-border); }
.pipe-pal-ic { width: 22px; height: 22px; border-radius: var(--r-sm); display: inline-grid; place-items: center; flex: none; background: var(--tint, var(--pipe-kind-other-bg)); color: var(--tone, var(--pipe-kind-other-fg)); }
.pipe-pal-ic :deep(.pse-svg) { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.4; stroke-linecap: round; stroke-linejoin: round; }
.pipe-pal-txt { min-width: 0; display: flex; flex-direction: column; line-height: 1.25; }
.pipe-pal-txt b { font-size: var(--fs-1); font-weight: var(--fw-semibold); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.pipe-pal-txt small { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.pipe-pal-foot { flex: none; margin: var(--sp-1) var(--sp-2) var(--sp-2); padding: var(--sp-2) var(--sp-2); border-radius: var(--r-md); background: var(--skin-code-bg); border: 1px dashed var(--c-border); font-size: var(--fs-code); line-height: 1.5; color: var(--c-text-mute); }

/* 校验底栏 + 问题列表 */
.pipe-valwrap { position: relative; flex: none; border-top: 1px solid var(--c-border); background: var(--skin-code-bg); }
.pipe-valbar { display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); min-height: 30px; }
.pipe-valbar.ro-hint { color: var(--c-text-mute); line-height: 1.5; }
.pipe-valbtn {
  display: inline-flex; align-items: center; gap: var(--sp-2); background: none; border: 0; padding: 0;
  text-align: left; color: var(--c-text-mute); font-size: var(--fs-code); cursor: pointer; min-width: 0;
}
.pipe-valbtn:hover { color: var(--c-text); }
.pipe-valbtn > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pipe-valmore { font-style: normal; border: 1px solid var(--c-border); border-radius: var(--r-sm); padding: 0 var(--sp-1); color: var(--c-accent); flex: none; }
.pipe-valok { display: inline-flex; align-items: center; gap: var(--sp-2); color: var(--c-text-mute); }
.pipe-vdot { width: 7px; height: 7px; border-radius: 50%; flex: none; background: var(--c-err); }
.pipe-vdot.ok { background: var(--c-ok); }
.pipe-valbar.bad .pipe-valbtn { color: var(--c-err); }
.pipe-valbar.bad .pipe-vdot { background: var(--c-err); }
.pipe-valbar.warn .pipe-valbtn { color: var(--c-warn); }
.pipe-valbar.warn .pipe-vdot { background: var(--c-warn); }
.pipe-issues {
  position: absolute; left: 0; right: 0; bottom: 100%; max-height: 168px; overflow: auto; z-index: var(--z-local-6);
  background: var(--c-bg-screen); border-top: 1px solid var(--c-border);
  box-shadow: var(--sh-modal); display: flex; flex-direction: column;
}
.pipe-issue {
  display: flex; align-items: flex-start; gap: var(--sp-2); text-align: left; border: 0; border-bottom: 1px solid var(--c-border);
  background: none; padding: var(--sp-2) var(--sp-2); font-size: var(--fs-code); color: var(--c-text); cursor: pointer; line-height: 1.45;
}
.pipe-issue:hover { background: var(--c-bg-hover); }
.pipe-issue-k { flex: none; font-weight: var(--fw-semibold); }
.pipe-issue.err .pipe-issue-k { color: var(--c-err); }
.pipe-issue.warn .pipe-issue-k { color: var(--c-warn); }
.pipe-issue code { font-family: var(--font-mono); }
.spacer { flex: 1; }

/* 语义色（组件库） */
.k-file { --tone: var(--pipe-kind-file-fg); --tint: var(--pipe-kind-file-bg); }
.k-api { --tone: var(--pipe-kind-api-fg); --tint: var(--pipe-kind-api-bg); }
.k-model { --tone: var(--pipe-kind-model-fg); --tint: var(--pipe-kind-model-bg); }
.k-decision { --tone: var(--c-warn); --tint: var(--pipe-kind-decision-bg); }
.k-map { --tone: var(--pipe-kind-map-fg); --tint: var(--pipe-kind-map-bg); }
.k-mail { --tone: var(--pipe-kind-mail-fg); --tint: var(--pipe-kind-mail-bg); }
.k-task { --tone: var(--pipe-kind-task-fg); --tint: var(--pipe-kind-task-bg); }
.k-other { --tone: var(--pipe-kind-other-fg); --tint: var(--pipe-kind-other-bg); }

@media (max-width: 640px) {
  .pipe-palette-float { width: min(200px, calc(100vw - 60px)); }
}
</style>
