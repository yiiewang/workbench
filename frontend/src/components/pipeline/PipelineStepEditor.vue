<script setup lang="ts">
// 步骤检查器（内联表单，替代旧弹窗）：
//   - 基本信息（id / uses / when / retry / if）、依赖 needs（默认 / 并行 / 指定上游）、
//     参数 with（按 uses 出专用字段，其余进「其它参数」，可切「全部参数（键值）」）、输出契约；
//   - 每次编辑即时 emit('update', step)，父级直接把新步骤写回 Definition JSON（无保存/取消按钮）；
//   - 候选步骤的依赖环 / if 闭包 / 必填项用 validateStep 实时校验并就地报错。
import { computed, onMounted, ref, watch } from 'vue'
import {
  USES_SUGGESTIONS, cloneStep, needClosure, rowsToWith, validateStep, withRows,
  type RawStep,
} from '../../lib/pipelineDefinition'
import { familyOfUses, fieldsForUses, kindIcon, metaForUses, type FieldSpec } from '../../lib/pipelineFieldSpec'
import Input from '../ui/Input.vue'
import Select from '../ui/Select.vue'
import Textarea from '../ui/Textarea.vue'
import IconButton from '../ui/IconButton.vue'
import Segmented from '../ui/Segmented.vue'

const props = defineProps<{
  step: RawStep
  index: number
  allSteps: RawStep[]
}>()
const emit = defineEmits<{
  update: [step: RawStep]
  remove: []
  move: [delta: number]
}>()

// 提示文案里会出现 {{ ... }}，写在模板里会被当成插值，统一走变量渲染
const IF_PLACEHOLDER = 'true / false，或 {{ steps.gate.pass }}'
const WITH_VALUE_PLACEHOLDER = '值：普通文本，或 JSON（数组 / 对象 / true / 数字）'

const form = ref<RawStep>(cloneStep(props.step))
// select 的模型不能是 undefined：没有 when 时补空串，否则下拉框显示空白
if (form.value.when === undefined || form.value.when === null) form.value.when = ''
const rows = ref(withRows(props.step.with))
const needsMode = ref<'default' | 'none' | 'ids'>(
  Array.isArray(props.step.needs) ? (props.step.needs.length ? 'ids' : 'none') : 'default',
)
const NEEDS_MODE_OPTIONS = [
  { label: '默认前一步', value: 'default' },
  { label: '无依赖并行', value: 'none' },
  { label: '指定上游', value: 'ids' },
]
const needs = ref<string[]>(Array.isArray(props.step.needs) ? props.step.needs.map(String) : [])
const needsError = ref('')
const showAll = ref(false)

const others = computed(() => props.allSteps
  .map((s, i) => ({ step: s, index: i }))
  .filter(x => x.index !== props.index && x.step.id))

const meta = computed(() => metaForUses(String(form.value.uses || '')))
const family = computed(() => familyOfUses(String(form.value.uses || '')))
const spec = computed<FieldSpec[] | null>(() => fieldsForUses(String(form.value.uses || '')))
const structured = computed(() => spec.value !== null && spec.value.length > 0 && !showAll.value)
const specKeys = computed(() => new Set((spec.value || []).map(f => f.key)))
const extraRows = computed(() => rows.value.filter(r => !specKeys.value.has(r.key.trim())))

function valueRows(v: string): number {
  const lines = (v || '').split('\n').length
  return Math.min(8, Math.max(2, lines))
}

// ---- 本地状态 → RawStep（保留不认识的字段） ----
function build(): RawStep {
  const out: RawStep = { ...form.value }
  out.id = (out.id || '').trim()
  out.uses = (out.uses || '').trim()
  if (needsMode.value === 'default') delete out.needs
  else if (needsMode.value === 'none') out.needs = []
  else out.needs = needs.value.slice()
  if (!out.when) delete out.when
  if (!String(out.if || '').trim()) delete out.if
  const retry = Number(out.retry || 0)
  if (retry) out.retry = retry
  else delete out.retry
  const w = rowsToWith(rows.value)
  if (Object.keys(w).length) out.with = w
  else delete out.with
  return out
}

const error = computed(() => validateStep(build(), props.allSteps, props.index))

let ready = false
watch([form, rows, needsMode, needs], () => {
  if (ready) emit('update', build())
}, { deep: true })
onMounted(() => { ready = true })

// ---- needs 模式 ----
function setMode(m: 'default' | 'none' | 'ids') {
  needsError.value = ''
  if (m === 'ids' && needsMode.value !== 'ids') {
    // 从「默认前一步」切到指定上游时，把当前的隐式依赖先展开保留
    const prev = props.index > 0 ? [String(props.allSteps[props.index - 1]?.id || '')].filter(Boolean) : []
    needs.value = needsMode.value === 'default' ? prev : []
  }
  needsMode.value = m
}

function onNeedsModeChange(v: string | number) {
  setMode(String(v) as 'default' | 'none' | 'ids')
}

function toggleNeed(depId: string) {
  needsError.value = ''
  const cur = needs.value.slice()
  const at = cur.indexOf(depId)
  if (at >= 0) cur.splice(at, 1)
  else {
    // 候选步骤合入后再判环：勾一个会上游绕回自己的依赖会被拒绝
    const id = String(form.value.id || '').trim()
    const cand = props.allSteps.map((s, i) => ({ ...s }))
    const base = build()
    cand[props.index] = { ...base, needs: [...cur, depId] }
    if (id && needClosure(cand, props.index).has(id)) {
      needsError.value = `不能依赖 ${depId}：会形成依赖环`
      return
    }
    cur.push(depId)
  }
  needs.value = cur
}

const needsHint = computed(() => {
  if (needsMode.value === 'default') return '未写 needs：按数组顺序依赖前一步。'
  if (needsMode.value === 'none') return 'needs: []：与同层步骤并行，不依赖任何上游。'
  return `needs 显式列出：${needs.value.length ? needs.value.join('、') : '（空）'}。改 id 会同步其它步骤的引用。`
})

// ---- 参数 with 行读写 ----
function addRow() {
  rows.value.push({ key: '', value: '' })
}

function delRow(row: { key: string; value: string }) {
  const i = rows.value.indexOf(row)
  if (i >= 0) rows.value.splice(i, 1)
}

function rowValue(key: string): string {
  const r = rows.value.find(x => x.key.trim() === key)
  return r ? r.value : ''
}

function setRowValue(key: string, value: string) {
  let r = rows.value.find(x => x.key.trim() === key)
  if (!r) {
    r = { key, value: '' }
    rows.value.push(r)
  }
  r.value = value
}

/** list 字段在 rows 里存 JSON 数组文本；输入框里显示逗号分隔 */
function listText(key: string): string {
  const v = rowValue(key).trim()
  if (!v) return ''
  try {
    const arr = JSON.parse(v)
    if (Array.isArray(arr)) return arr.join(', ')
  } catch { /* 非 JSON 按原文显示 */ }
  return v
}

function setListValue(key: string, text: string) {
  const items = text.split(/[,，;；\n]/).map(s => s.trim()).filter(Boolean)
  setRowValue(key, items.length ? JSON.stringify(items) : '')
}

function setBoolValue(key: string, checked: boolean) {
  setRowValue(key, checked ? 'true' : 'false')
}

const outContract = computed(() => {
  if (meta.value) return meta.value.out
  const u = String(form.value.uses || '').trim()
  return u ? '自定义能力，输出取决于实现（下游可用 {{ steps.<id>.output }} 引用）' : '尚未选择能力'
})
</script>

<template>
<div class="pse">
  <div class="pse-head">
    <span class="pse-kind" :class="`k-${family}`" v-html="kindIcon(meta?.icon || 'file')" />
    <span class="pse-kind-name">{{ meta?.label || '步骤配置' }}</span>
    <code class="pse-id">{{ form.id || '（未填 ID）' }}</code>
    <span class="spacer" />
    <IconButton size="sm" label="删除步骤" @click="emit('remove')">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 4h10 M6 4V2h4v2 M5 5v8h6V5" /></svg>
    </IconButton>
  </div>
  <div class="pse-sub">uses: {{ form.uses || '（未设置能力）' }}</div>
  <p v-if="error" class="pse-callout err">{{ error }}</p>

  <section class="pse-sec">
    <h4>基本信息</h4>
    <div class="pse-fields">
      <div class="pse-row2">
        <label class="pse-fld">
          <span>步骤 ID</span>
          <Input v-model="form.id" mono placeholder="如 fetch_a（1–64 位字母/数字/_/-）" />
        </label>
        <label class="pse-fld">
          <span>执行条件 when</span>
          <Select v-model="form.when">
            <option value="">默认 on_success</option>
            <option value="on_failure">on_failure 失败补偿</option>
            <option value="always">always</option>
          </Select>
        </label>
      </div>
      <label class="pse-fld">
        <span>能力 uses</span>
        <Input v-model="form.uses" mono list="pse-uses" placeholder="llm / tool/<工具名> / api/<路径> / condition/eval" />
        <datalist id="pse-uses">
          <option v-for="u in USES_SUGGESTIONS" :key="u" :value="u" />
        </datalist>
        <small>换能力后参数区按新 uses 分型展示；已有参数保留在「其它参数」里。</small>
      </label>
      <div class="pse-row2">
        <label class="pse-fld">
          <span>失败重试 retry（0–5）</span>
          <Input :model-value="form.retry" type="number" min="0" max="5" @update:model-value="form.retry = Number($event) || 0" />
        </label>
        <label class="pse-fld">
          <span>数据条件 if（可选）</span>
          <Input v-model="form.if" mono :placeholder="IF_PLACEHOLDER" />
        </label>
      </div>
      <small class="pse-hint">if 为 false 时该步跳过（skipped），但保留在 DAG；只能引用 needs 上游的步骤。</small>
    </div>
  </section>

  <section class="pse-sec">
    <h4>依赖 needs</h4>
    <Segmented
      block
      size="sm"
      :model-value="needsMode"
      :options="NEEDS_MODE_OPTIONS"
      aria-label="needs 模式"
      @update:model-value="onNeedsModeChange"
    />
    <div v-if="needsMode === 'ids'" class="pse-chips">
      <button
        v-for="o in others" :key="o.step.id" type="button"
        class="pse-chip" :class="{ on: needs.includes(String(o.step.id)) }"
        @click="toggleNeed(String(o.step.id))"
      >{{ o.step.id }}</button>
      <span v-if="!others.length" class="pse-hint">还没有其它步骤可依赖</span>
    </div>
    <p v-if="needsError" class="pse-inlineerr">{{ needsError }}</p>
    <small class="pse-hint">{{ needsHint }}</small>
  </section>

  <section class="pse-sec">
    <h4>
      参数 with
      <button v-if="spec" type="button" class="pse-link" @click="showAll = !showAll">
        {{ showAll ? '返回常用字段' : '全部参数（键值）' }}
      </button>
    </h4>

    <!-- 常用字段：按 uses 展开好用的表单 -->
    <template v-if="structured">
      <div class="pse-kvs">
        <template v-for="f in spec" :key="f.key">
          <div v-if="f.type === 'bool'" class="pse-kv pse-kv-bool">
            <label class="pse-check">
              <input type="checkbox" :checked="rowValue(f.key) === 'true'" @change="setBoolValue(f.key, ($event.target as HTMLInputElement).checked)">
              <span>{{ f.label }}</span>
            </label>
            <span v-if="f.hint" class="pse-hint">{{ f.hint }}</span>
          </div>
          <label v-else class="pse-kv">
            <span class="pse-kname">{{ f.label }}</span>
            <Select
              v-if="f.type === 'select'"
              :model-value="rowValue(f.key)"
              @update:model-value="setRowValue(f.key, String($event))"
            >
              <option value="">（不设置）</option>
              <option v-for="o in f.options" :key="o" :value="o">{{ o }}</option>
            </Select>
            <Textarea
              v-else-if="f.type === 'textarea'" mono class="pse-karea"
              :rows="valueRows(rowValue(f.key))"
              :placeholder="f.placeholder"
              :model-value="rowValue(f.key)"
              @update:model-value="setRowValue(f.key, $event)"
            />
            <Input
              v-else-if="f.type === 'list'" mono
              :placeholder="f.placeholder"
              :model-value="listText(f.key)"
              @update:model-value="setListValue(f.key, $event)"
            />
            <Input
              v-else mono
              :type="f.type === 'number' ? 'number' : 'text'"
              :placeholder="f.placeholder"
              :model-value="rowValue(f.key)"
              @update:model-value="setRowValue(f.key, $event)"
            />
            <span v-if="f.hint" class="pse-hint">{{ f.hint }}</span>
          </label>
        </template>
      </div>

      <div class="pse-subhead">其它参数</div>
      <div class="pse-with">
        <div v-for="r in extraRows" :key="r.key + rows.indexOf(r)" class="pse-with-row">
          <Input v-model="r.key" mono class="pse-key" placeholder="参数名" />
          <Textarea v-model="r.value" mono class="pse-val" :rows="valueRows(r.value)" :placeholder="WITH_VALUE_PLACEHOLDER" />
          <button type="button" class="pse-del" title="删除该参数" aria-label="删除该参数" @click="delRow(r)">×</button>
        </div>
        <button type="button" class="pse-add" @click="addRow">+ 添加其它参数</button>
      </div>
    </template>

    <!-- 通用键值行（未知 uses 或用户切到「全部参数」） -->
    <template v-else>
      <div class="pse-with">
        <div v-for="(r, i) in rows" :key="i" class="pse-with-row">
          <Input v-model="r.key" mono class="pse-key" placeholder="参数名，如 prompt / path" />
          <Textarea
            v-model="r.value" mono class="pse-val" :rows="valueRows(r.value)"
            :placeholder="WITH_VALUE_PLACEHOLDER"
          />
          <button type="button" class="pse-del" title="删除该参数" aria-label="删除该参数" @click="delRow(r)">×</button>
        </div>
        <button type="button" class="pse-add" @click="addRow">+ 添加参数</button>
      </div>
    </template>
    <small class="pse-hint">值按 JSON 解析：数组 / 对象 / 布尔 / 数字照 JSON 写，其它按文本处理（多行原样保留）。</small>
  </section>

  <section class="pse-sec">
    <h4>输出契约</h4>
    <p class="pse-callout ok">{{ outContract }}</p>
  </section>

  <div class="pse-foot">
    <button type="button" class="pse-mini" :disabled="index <= 0" @click="emit('move', -1)">↑ 上移</button>
    <button type="button" class="pse-mini" :disabled="index >= allSteps.length - 1" @click="emit('move', 1)">↓ 下移</button>
    <span class="spacer" />
    <span class="pse-hint">数组顺序 = 缺省依赖前一步的顺序</span>
  </div>
</div>
</template>

<style scoped>
.pse { display: flex; flex-direction: column; min-height: 0; }
.pse-head { display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-3) var(--sp-1); flex-wrap: wrap; }
.pse-kind { display: inline-grid; place-items: center; width: 22px; height: 22px; border-radius: var(--r-sm); background: var(--tint, var(--pipe-kind-other-bg)); color: var(--tone, var(--pipe-kind-other-fg)); flex: none; }
.pse-kind :deep(.pse-svg) { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.4; stroke-linecap: round; stroke-linejoin: round; }
.k-file { --tone: var(--pipe-kind-file-fg); --tint: var(--pipe-kind-file-bg); }
.k-api { --tone: var(--pipe-kind-api-fg); --tint: var(--pipe-kind-api-bg); }
.k-model { --tone: var(--pipe-kind-model-fg); --tint: var(--pipe-kind-model-bg); }
.k-decision { --tone: var(--c-warn); --tint: var(--pipe-kind-decision-bg); }
.k-map { --tone: var(--pipe-kind-map-fg); --tint: var(--pipe-kind-map-bg); }
.k-mail { --tone: var(--pipe-kind-mail-fg); --tint: var(--pipe-kind-mail-bg); }
.k-task { --tone: var(--pipe-kind-task-fg); --tint: var(--pipe-kind-task-bg); }
.k-other { --tone: var(--pipe-kind-other-fg); --tint: var(--pipe-kind-other-bg); }
.pse-kind-name { font-size: var(--fs-1); font-weight: var(--fw-semibold); color: var(--tone, var(--pipe-kind-other-fg)); }
.pse-id { font-family: var(--font-mono); font-size: var(--fs-2); font-weight: var(--fw-semibold); color: var(--c-text); }
.pse-sub { padding: 0 var(--sp-3) var(--sp-2); font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); overflow-wrap: anywhere; }
.pse-callout { margin: 0 var(--sp-3) var(--sp-2); border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); line-height: 1.5; }
.pse-callout.err { background: color-mix(in srgb, var(--c-err) 10%, transparent); color: var(--c-err); border: 1px solid color-mix(in srgb, var(--c-err) 25%, transparent); }
.pse-callout.ok { background: color-mix(in srgb, var(--c-ok) 9%, transparent); color: var(--c-ok); border: 1px solid color-mix(in srgb, var(--c-ok) 22%, transparent); }
.pse-sec { padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border); }
.pse-sec:first-of-type { border-top: 0; }
.pse-sec h4 { margin: 0 0 var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); color: var(--c-text-dim); letter-spacing: .03em; display: flex; align-items: center; gap: var(--sp-2); }
.pse-link { margin-left: auto; border: 1px solid var(--c-border); background: none; color: var(--c-text-dim); font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm); cursor: pointer; }
.pse-link:hover { color: var(--c-accent); border-color: var(--c-accent); }
.pse-fields { display: flex; flex-direction: column; gap: var(--sp-2); }
.pse-row2 { display: grid; grid-template-columns: 1fr 1fr; gap: var(--sp-2); }
.pse-fld { display: flex; flex-direction: column; gap: var(--sp-1); font-size: var(--fs-1); color: var(--c-text-dim); }
.pse-fld > span { font-weight: var(--fw-semibold); color: var(--c-text-dim); }
.pse-fld .ui-input, .pse-fld .ui-textarea { width: 100%; box-sizing: border-box; height: 30px; font-size: var(--fs-1); }
.pse-fld .ui-textarea { height: auto; }
.pse-fld .ui-select-wrap { width: 100%; }
.pse-fld :deep(.ui-select) { width: 100%; height: 30px; padding: 0 var(--sp-6) 0 var(--sp-2); font-size: var(--fs-1); }
.pse-fld small { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.45; }
.pse-hint { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.5; display: block; margin-top: var(--sp-1); }
.pse-inlineerr { margin: var(--sp-1) 0 0; font-size: var(--fs-1); color: var(--c-err); }
.pse-chips { display: flex; flex-wrap: wrap; gap: var(--sp-1); margin-top: var(--sp-2); }
.pse-chip { border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font: var(--fs-1) var(--font-mono); color: var(--c-text-dim); cursor: pointer; }
.pse-chip.on { border-color: var(--c-accent); color: var(--c-accent); background: var(--c-bg-active); font-weight: var(--fw-semibold); }
.pse-kvs { display: flex; flex-direction: column; gap: var(--sp-2); }
.pse-kv { display: flex; flex-direction: column; gap: var(--sp-1); font-size: var(--fs-1); color: var(--c-text-dim); }
.pse-kname { font-size: var(--fs-1); color: var(--c-text-dim); font-weight: var(--fw-semibold); }
.pse-kv .ui-input, .pse-kv .ui-textarea { width: 100%; box-sizing: border-box; height: 30px; font-size: var(--fs-1); }
.pse-kv .ui-select-wrap { width: 100%; }
.pse-kv :deep(.ui-select) { width: 100%; height: 30px; padding: 0 var(--sp-6) 0 var(--sp-2); font-size: var(--fs-1); }
.pse-fld .ui-textarea.pse-karea,
.pse-kv .ui-textarea.pse-karea { height: auto; resize: vertical; line-height: 1.5; }
.pse-kv-bool { gap: var(--sp-1); }
.pse-check { display: inline-flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-1); color: var(--c-text); cursor: pointer; }
.pse-subhead { margin: var(--sp-2) 0 var(--sp-1); font-size: var(--fs-code); color: var(--c-text-mute); font-weight: var(--fw-semibold); }
.pse-with { display: flex; flex-direction: column; gap: var(--sp-1); }
.pse-with-row { display: grid; grid-template-columns: 112px minmax(0, 1fr) 22px; gap: var(--sp-1); align-items: start; }
.pse-key { height: 28px; font-size: var(--fs-1); }
.pse-val { resize: vertical; line-height: 1.45; font-size: var(--fs-1); min-height: 28px; }
.pse-del { border: none; background: none; color: var(--c-text-mute); font-size: var(--fs-4); line-height: 1; cursor: pointer; border-radius: var(--r-sm); height: 28px; padding: 0; }
.pse-del:hover { background: color-mix(in srgb, var(--c-err) 12%, transparent); color: var(--c-err); }
.pse-add { align-self: flex-start; border: 1px dashed var(--c-border); border-radius: var(--r-md); background: none; color: var(--c-text-dim); font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); cursor: pointer; }
.pse-add:hover { color: var(--c-accent); border-color: var(--c-accent); }
.pse-foot { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; padding: var(--sp-2) var(--sp-3) var(--sp-2); border-top: 1px solid var(--c-border); margin-top: auto; }
.pse-mini { border: 1px solid var(--c-border); background: var(--c-bg-screen); color: var(--c-text-dim); border-radius: var(--r-sm); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); cursor: pointer; }
.pse-mini:hover:not(:disabled) { color: var(--c-accent); border-color: var(--c-accent); }
.pse-mini:disabled { opacity: .4; cursor: not-allowed; }
.spacer { flex: 1; }
@media (max-width: 900px) {
  .pse-row2 { grid-template-columns: 1fr; }
  .pse-with-row { grid-template-columns: 96px minmax(0, 1fr) 22px; }
}
</style>
