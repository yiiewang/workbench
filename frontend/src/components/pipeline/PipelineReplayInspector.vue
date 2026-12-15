<script setup lang="ts">
// 运行回放检查器（按原型的分段卡片）：
//   - 选中步骤：状态 / 失败或跳过原因 / 状态字段 / 输入参数 with / 输出 / 日志；
//   - 未选中步骤：本次运行总览（状态、步数统计、可点击的步骤清单）。
// 只读：数据来自一次运行的归档快照（PipelineRun）。
import { computed } from 'vue'
import type { PipelineGraphStep, PipelineRun, PipelineStepResult } from '../../api/pipelines'
import { formatDuration, prettyJson } from '../../lib/common'
import { familyOfUses, kindIcon, metaForUses } from '../../lib/pipelineFieldSpec'
import { conditionVerdict } from '../../lib/pipelineView'

const props = defineProps<{
  run: PipelineRun | null
  stepId: string
  /** 嵌在外部右栏分组 Tab 里：去掉自身外框与头部（标题与返回概览由父级提供） */
  embedded?: boolean
}>()
const emit = defineEmits<{
  'select-step': [id: string]
  'close-step': []
}>()

const isSim = computed(() => !!(props.run as any)?.simulated)
const runStartText = computed(() => {
  if (!props.run) return '—'
  if (isSim.value) return '（本地模拟 · 未真实执行）'
  return props.run.startedAt || '—'
})

const parsedSteps = computed<PipelineGraphStep[]>(() => {
  const raw = props.run?.definition
  let obj: any = raw
  if (typeof raw === 'string') {
    try { obj = JSON.parse(raw) } catch { return [] }
  }
  if (!obj || !Array.isArray(obj.steps)) return []
  return obj.steps.map((s: any) => ({
    id: String(s?.id || ''),
    uses: String(s?.uses || ''),
    needs: Array.isArray(s?.needs) ? s.needs.map(String) : undefined,
    when: String(s?.when || ''),
    if: String(s?.if || ''),
    retry: Number(s?.retry) || 0,
    with: s?.with,
  }))
})

const resultOf = (id: string): PipelineStepResult | undefined =>
  (props.run?.steps || []).find(s => s.id === id)

const step = computed<PipelineGraphStep | null>(() => {
  if (!props.stepId) return null
  return parsedSteps.value.find(s => s.id === props.stepId) || null
})
const result = computed<PipelineStepResult | undefined>(() => (step.value ? resultOf(step.value.id) : undefined))
const meta = computed(() => (step.value ? metaForUses(step.value.uses) : null))
const family = computed(() => (step.value ? familyOfUses(step.value.uses) : 'other'))

const STATUS_WORDS: Record<string, string> = {
  ok: '成功', skipped: '跳过', failed: '失败', running: '运行中', pending: '等待',
}
const STATUS_CLASS: Record<string, string> = {
  ok: 'ok', skipped: 'muted', failed: 'bad', running: 'accent', pending: 'muted',
}
const statusWord = computed(() => STATUS_WORDS[result.value?.status || ''] || '未执行')
const statusClass = computed(() => STATUS_CLASS[result.value?.status || ''] || 'muted')
function runWord(s?: string) {
  return s === 'done' ? '成功' : s === 'failed' ? '失败' : s === 'running' ? '运行中' : (s || '—')
}
function runClass(s?: string) {
  return s === 'done' ? 'ok' : s === 'failed' ? 'bad' : s === 'running' ? 'accent' : 'muted'
}

const reason = computed(() => {
  const r = result.value
  if (!r) return ''
  if (r.status === 'failed') return r.error || '步骤执行失败'
  if (r.status === 'skipped') {
    if (r.skipReason) return r.skipReason
    const by = r.skippedBy || ''
    if (by === 'if') return 'if 条件为假'
    if (by === 'when') return '执行条件不满足（when）'
    if (by === 'upstream') return '上游步骤失败'
    return by || '被跳过'
  }
  return ''
})

const verdict = computed(() => {
  if (!step.value?.uses.startsWith('condition/')) return null
  return conditionVerdict(result.value?.output)
})

const needsText = computed(() => {
  const n = step.value?.needs
  if (n === undefined) return '默认：依赖前一步'
  if (!n.length) return '[]（无依赖，可并行）'
  return n.join('、')
})

const durationText = computed(() => {
  const ms = result.value?.durationMs
  if (ms === undefined || ms === null) return '—'
  return formatDuration(ms) || `${ms} ms`
})

const inputText = computed(() => {
  const w = step.value?.with
  if (w === undefined || w === null) return '（无参数）'
  if (typeof w === 'string') return w
  return prettyJson(w)
})

const outputText = computed(() => {
  const r = result.value
  if (!r) return '（无运行结果）'
  if (r.status === 'pending') return '等待执行…'
  if (r.status === 'running') {
    const parts: string[] = []
    if (r.attempts && r.attempts > 1) parts.push(`第 ${r.attempt || 1}/${r.attempts} 次尝试`)
    parts.push('等待输出…')
    return parts.join(' · ')
  }
  if (r.status === 'failed' && r.error) return r.error
  if (r.output === undefined || r.output === null) return '（无输出）'
  return typeof r.output === 'string' ? r.output : prettyJson(r.output)
})

const logText = computed(() => result.value?.log || '（该步还没有日志）')

const counts = computed(() => {
  const c = { ok: 0, skipped: 0, failed: 0 }
  for (const r of props.run?.steps || []) {
    if (r.status === 'ok') c.ok++
    else if (r.status === 'skipped') c.skipped++
    else if (r.status === 'failed') c.failed++
  }
  return c
})
const totalMs = computed(() =>
  (props.run?.steps || []).reduce((sum, s) => sum + (s.durationMs || 0), 0))

const rows = computed(() => {
  const steps = parsedSteps.value.length
    ? parsedSteps.value
    : (props.run?.steps || []).map(s => ({ id: s.id, uses: s.uses, needs: undefined, when: '', if: '', retry: 0, with: undefined } as PipelineGraphStep))
  return steps.map(s => {
    const r = resultOf(s.id)
    return {
      id: s.id,
      uses: s.uses,
      status: r?.status || 'pending',
      word: STATUS_WORDS[r?.status || ''] || '未执行',
      cls: STATUS_CLASS[r?.status || ''] || 'muted',
      dur: r?.durationMs != null ? (formatDuration(r.durationMs) || `${r.durationMs} ms`) : '',
    }
  })
})
</script>

<template>
<aside class="rpi" :class="{ embedded: embedded }">
  <div v-if="!embedded" class="rpi-head">
    <span class="rpi-title">检查器 · {{ step ? '步骤详情' : '本次运行' }}</span>
    <span class="spacer" />
    <button v-if="step" type="button" class="rpi-back" @click="emit('close-step')">返回概览</button>
  </div>

  <template v-if="step">
    <div class="rpi-body">
      <div class="rpi-top">
        <span class="rpi-kind" :class="`k-${family}`" v-html="kindIcon(meta?.icon || 'file')" />
        <span class="rpi-kind-name">{{ meta?.label || step.uses }}</span>
        <code class="rpi-id">{{ step.id }}</code>
        <span class="spacer" />
        <span class="rpi-pill" :class="statusClass">{{ statusWord }}</span>
      </div>
      <div class="rpi-sub">uses: {{ step.uses }}<template v-if="step.if"> · if: {{ step.if }}</template><template v-if="step.when"> · when: {{ step.when }}</template></div>
      <p v-if="reason" class="rpi-callout" :class="result?.status === 'failed' ? 'err' : 'warn'">
        {{ result?.status === 'failed' ? '失败原因：' : '跳过原因：' }}{{ reason }}
      </p>

      <section class="rpi-sec">
        <h4>状态</h4>
        <dl class="rpi-kv">
          <dt>状态</dt><dd>{{ statusWord }}</dd>
          <dt>耗时</dt><dd>{{ durationText }}</dd>
          <dt>重试</dt><dd>{{ step.retry || 0 }}</dd>
          <dt>依赖</dt><dd>{{ needsText }}</dd>
          <dt>运行</dt><dd>{{ runStartText }}</dd>
        </dl>
        <dl v-if="verdict" class="rpi-kv" style="margin-top: var(--sp-2)">
          <dt>判定</dt><dd>pass = {{ verdict.pass ? 'true' : 'false' }}<template v-if="verdict.reason"> · {{ verdict.reason }}</template></dd>
        </dl>
      </section>

      <section class="rpi-sec">
        <h4>输入参数 with</h4>
        <pre class="rpi-pre">{{ inputText }}</pre>
      </section>

      <section class="rpi-sec">
        <h4>输出</h4>
        <pre class="rpi-pre" :class="{ err: result?.status === 'failed' }">{{ outputText }}</pre>
      </section>

      <section class="rpi-sec">
        <h4>日志</h4>
        <pre class="rpi-pre">{{ logText }}</pre>
      </section>
    </div>
  </template>

  <template v-else>
    <div v-if="run" class="rpi-body">
      <div class="rpi-top">
        <b class="rpi-run-name">{{ run.name || '编排运行' }}</b>
        <span v-if="isSim" class="rpi-pill accent">模拟</span>
        <span class="spacer" />
        <span class="rpi-pill" :class="runClass(run.status)">{{ runWord(run.status) }}</span>
      </div>
      <div class="rpi-sub">开始 {{ runStartText }} · run #{{ run.id.slice(0, 8) }} · 步骤耗时合计 {{ formatDuration(totalMs) || '0 ms' }}</div>
      <p v-if="run.error" class="rpi-callout err">失败原因：{{ run.error }}</p>

      <div class="rpi-stats">
        <div><b>{{ counts.ok }}</b><small>成功</small></div>
        <div><b>{{ counts.skipped }}</b><small>跳过</small></div>
        <div><b>{{ counts.failed }}</b><small>失败</small></div>
      </div>

      <section class="rpi-sec">
        <h4>步骤状态<span class="rpi-hint-inline">点一行查看输入 / 输出 / 日志</span></h4>
        <div class="rpi-steplist">
          <button
            v-for="row in rows" :key="row.id" type="button" class="rpi-steprow"
            :class="{ on: row.id === stepId }" @click="emit('select-step', row.id)"
          >
            <i class="rpi-sdot" :class="row.cls" />
            <code class="rpi-step-id">{{ row.id }}</code>
            <span class="rpi-step-uses">{{ row.uses }}</span>
            <span class="rpi-pill" :class="row.cls">{{ row.word }}</span>
            <span v-if="row.dur" class="rpi-dur">{{ row.dur }}</span>
          </button>
        </div>
      </section>

      <router-link class="rpi-open" :to="`/runs/${run.id}`">打开完整运行页 ↗</router-link>
    </div>
    <div v-else class="rpi-empty">从左侧选择一条运行记录查看回放。</div>
  </template>
</aside>
</template>

<style scoped>
.rpi {
  border: 1px solid var(--c-border); border-radius: var(--r-xl); background: var(--c-bg-screen);
  display: flex; flex-direction: column; min-height: 0; min-width: 0; overflow: hidden;
}
.rpi.embedded { border: 0; border-radius: 0; background: transparent; height: 100%; }
.rpi.embedded .rpi-body { padding-bottom: var(--sp-3); }
.rpi-head {
  flex: none; display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-3);
  border-bottom: 1px solid var(--c-border); background: var(--skin-code-bg);
}
.rpi-title { font-size: var(--fs-code); font-weight: var(--fw-semibold); letter-spacing: .05em; color: var(--c-text-dim); }
.rpi-back {
  border: 1px solid var(--c-border); background: var(--c-bg-screen); color: var(--c-text-dim);
  border-radius: var(--r-sm); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); cursor: pointer;
}
.rpi-back:hover { color: var(--c-accent); border-color: var(--c-accent); }
.rpi-body { flex: 1; min-height: 0; overflow-y: auto; display: flex; flex-direction: column; padding-bottom: var(--sp-2); }
.rpi-top { display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-3) var(--sp-1); flex-wrap: wrap; }
.rpi-kind { display: inline-grid; place-items: center; width: 22px; height: 22px; border-radius: var(--r-sm); background: var(--tint, var(--pipe-kind-other-bg)); color: var(--tone, var(--pipe-kind-other-fg)); flex: none; }
.rpi-kind :deep(svg) { width: 13px; height: 13px; fill: none; stroke: currentColor; stroke-width: 1.4; stroke-linecap: round; stroke-linejoin: round; }
.k-file { --tone: var(--pipe-kind-file-fg); --tint: var(--pipe-kind-file-bg); }
.k-api { --tone: var(--pipe-kind-api-fg); --tint: var(--pipe-kind-api-bg); }
.k-model { --tone: var(--pipe-kind-model-fg); --tint: var(--pipe-kind-model-bg); }
.k-decision { --tone: var(--pipe-kind-decision-fg); --tint: var(--pipe-kind-decision-bg); }
.k-map { --tone: var(--pipe-kind-map-fg); --tint: var(--pipe-kind-map-bg); }
.k-mail { --tone: var(--pipe-kind-mail-fg); --tint: var(--pipe-kind-mail-bg); }
.k-task { --tone: var(--pipe-kind-task-fg); --tint: var(--pipe-kind-task-bg); }
.k-other { --tone: var(--pipe-kind-other-fg); --tint: var(--pipe-kind-other-bg); }
.rpi-kind-name { font-size: var(--fs-1); font-weight: var(--fw-semibold); color: var(--tone, var(--pipe-kind-other-fg)); }
.rpi-id { font: var(--fw-semibold) var(--fs-2) var(--font-mono); color: var(--c-text); }
.rpi-run-name { font-size: var(--fs-2); font-weight: var(--fw-semibold); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
.rpi-sub { padding: 0 var(--sp-3) var(--sp-2); font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.5; overflow-wrap: anywhere; }
.rpi-callout { margin: 0 var(--sp-3) var(--sp-2); border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); line-height: 1.5; }
.rpi-callout.err { background: color-mix(in srgb, var(--c-err) 10%, transparent); color: var(--c-err); border: 1px solid color-mix(in srgb, var(--c-err) 25%, transparent); }
.rpi-callout.warn { background: var(--c-warn-bg); color: var(--c-warn); border: 1px solid color-mix(in srgb, var(--c-warn) 30%, transparent); }
.rpi-stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--sp-2); padding: 0 var(--sp-3) var(--sp-2); }
.rpi-stats > div { border: 1px solid var(--c-border); border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); background: var(--skin-code-bg); }
.rpi-stats b { display: block; font-size: var(--fs-4); line-height: 1.3; }
.rpi-stats small { font-size: var(--fs-code); color: var(--c-text-mute); }
.rpi-sec { padding: var(--sp-2) var(--sp-3); border-top: 1px solid var(--c-border); }
.rpi-sec h4 { margin: 0 0 var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); color: var(--c-text-dim); letter-spacing: .03em; display: flex; align-items: center; gap: var(--sp-2); }
.rpi-hint-inline { margin-left: auto; font-weight: var(--fw-regular); font-size: var(--fs-code); color: var(--c-text-mute); }
.rpi-kv { display: grid; grid-template-columns: 54px minmax(0, 1fr); gap: var(--sp-1) var(--sp-2); margin: 0; font-size: var(--fs-1); }
.rpi-kv dt { color: var(--c-text-mute); }
.rpi-kv dd { margin: 0; color: var(--c-text); overflow-wrap: anywhere; }
.rpi-pre {
  margin: 0; background: var(--skin-code-bg); border: 1px solid var(--c-border); border-radius: var(--r-md);
  padding: var(--sp-2) var(--sp-2); font: var(--fs-1)/1.55 var(--font-mono); white-space: pre-wrap; overflow-wrap: anywhere;
  max-height: 220px; overflow: auto; color: var(--c-text);
}
.rpi-pre.err { color: var(--c-err); }
.rpi-steplist { display: flex; flex-direction: column; gap: var(--sp-1); }
.rpi-steprow {
  display: flex; align-items: center; gap: var(--sp-2); width: 100%; text-align: left;
  border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-md);
  padding: var(--sp-1) var(--sp-2); cursor: pointer; color: var(--c-text); font-size: var(--fs-1); min-width: 0;
}
.rpi-steprow:hover { border-color: var(--c-accent); background: var(--c-bg-hover); }
.rpi-steprow.on { border-color: var(--c-accent); background: var(--c-bg-active); }
.rpi-step-id { font: var(--fw-semibold) var(--fs-1) var(--font-mono); flex: none; max-width: 46%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rpi-step-uses { font-size: var(--fs-code); color: var(--c-text-mute); flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rpi-dur { font: var(--fs-code) var(--font-mono); color: var(--c-text-mute); flex: none; }
.rpi-sdot { width: 7px; height: 7px; border-radius: 50%; flex: none; background: var(--c-text-mute); }
.rpi-sdot.ok { background: var(--c-ok); }
.rpi-sdot.bad { background: var(--c-err); }
.rpi-sdot.accent { background: var(--c-accent); }
.rpi-sdot.muted { background: var(--c-text-mute); }
.rpi-pill { display: inline-flex; align-items: center; border-radius: var(--r-xl); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); font-weight: var(--fw-semibold); white-space: nowrap; flex: none; }
.rpi-pill.ok { background: var(--c-ok-bg); color: var(--c-ok); }
.rpi-pill.bad { background: var(--c-err-bg); color: var(--c-err); }
.rpi-pill.accent { background: var(--c-bg-active); color: var(--c-accent); }
.rpi-pill.muted { background: color-mix(in srgb, var(--c-text) 12%, transparent); color: var(--c-text-mute); }
.rpi-open {
  align-self: flex-start; margin: var(--sp-2) var(--sp-3) 0; border: 1px solid var(--c-border); background: var(--c-bg-screen);
  color: var(--c-text-dim); border-radius: var(--r-md); padding: var(--sp-1) var(--sp-2); font-size: var(--fs-code); text-decoration: none;
}
.rpi-open:hover { color: var(--c-accent); border-color: var(--c-accent); }
.rpi-empty { padding: var(--sp-5) var(--sp-3); color: var(--c-text-mute); font-size: var(--fs-2); text-align: center; }
.spacer { flex: 1; }
</style>
