<script setup lang="ts">
// 模拟运行前置清单（按原型）：先选示例日期，列出将写入的文件 / 投递的邮件 / 站内写入与静态预授权，
// 不调用真实模型 / API / 文件 / 邮件服务；确认后才开始本地确定性模拟。
import { computed, ref } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import Button from '../ui/Button.vue'
import { collectDefinitionIssues, parseDefinition } from '../../lib/pipelineDefinition'
import { collectSimEffects, nextWeekday, weekdayOf } from '../../lib/pipelineSimulator'

const props = defineProps<{ definition: string; allowWrite?: string | string[] }>()
const emit = defineEmits<{ close: []; start: [date: string] }>()

const parsed = computed(() => parseDefinition(props.definition))
const issues = computed(() => {
  const def = parsed.value
  if (!def) return { errors: [{ stepId: '', message: 'Definition 不是合法 JSON' }], warnings: [] as { stepId: string; message: string }[] }
  return collectDefinitionIssues(def, props.allowWrite)
})
const errorCount = computed(() => issues.value.errors.length)
const warnCount = computed(() => issues.value.warnings.length)

const dateOpts = computed(() => {
  const set = new Set<string>([nextWeekday(3), nextWeekday(5)])
  return [...set].sort()
})
const simDate = ref(dateOpts.value.includes(nextWeekday(5)) ? nextWeekday(5) : dateOpts.value[0] || '')

const effects = computed(() => {
  if (!parsed.value) return { writes: [], mails: [], others: [], failed: [] }
  return collectSimEffects(parsed.value, simDate.value, props.allowWrite)
})

const allowTags = computed(() => {
  const out: string[] = []
  const push = (v: unknown) => {
    if (Array.isArray(v)) out.push(...v.map(String))
    else if (typeof v === 'string') out.push(...v.split(/[,，\n]/))
  }
  push(parsed.value?.allowWrite)
  push(props.allowWrite)
  return out.map(x => x.trim()).filter(Boolean)
})

function weekdayNote(d: string): string {
  const w = weekdayOf(d)
  if (w === '周五') return '周五：投递分支为真'
  if (w === '周三') return '非周五：投递分支被 if 关闭'
  return `用这天的 run.date / run.weekday 检验分支`
}
function start() {
  if (errorCount.value) return
  emit('start', simDate.value)
}
</script>

<template>
<ModalShell title="模拟运行 · 先看副作用" width="560px" @close="emit('close')">
  <div class="psd">
    <p class="psd-lead">本模拟不调用模型、API、文件或邮件服务，只按当前定义确定性地算出示例结果。先选示例日期来检验分支（条件判定读取 <code>run.date</code> / <code>run.weekday</code>）。</p>

    <div v-if="errorCount" class="psd-callout err">
      <b>结构校验未通过（{{ errorCount }}），先修正再模拟</b>
      <div v-for="(e, i) in issues.errors.slice(0, 4)" :key="i">{{ e.message }}<template v-if="e.stepId">（{{ e.stepId }}）</template></div>
    </div>

    <div class="psd-dateopts">
      <button
        v-for="d in dateOpts" :key="d" type="button" class="psd-date"
        :class="{ on: d === simDate }" @click="simDate = d"
      >
        <b>{{ d }} {{ weekdayOf(d) }}</b>
        <small>{{ weekdayNote(d) }}</small>
      </button>
    </div>

    <div class="psd-effect">
      <div class="psd-row">
        <span class="psd-k">将产生</span>
        <span class="psd-v">
          <span class="psd-line"><em>文件写入</em>
            <template v-if="effects.writes.length">
              <span v-for="w in effects.writes" :key="w.id" class="psd-li"><code>{{ w.id }}</code> → <code>{{ w.path }}</code></span>
            </template>
            <template v-else>无</template>
          </span>
          <span class="psd-line"><em>邮件投递</em>
            <template v-if="effects.mails.length">
              <span v-for="m in effects.mails" :key="m.id" class="psd-li"><code>{{ m.id }}</code> → to: {{ m.to.join(', ') || '（空）' }}{{ m.cc.length ? ' · cc: ' + m.cc.join(', ') : '' }}</span>
            </template>
            <template v-else>无</template>
          </span>
          <span class="psd-line"><em>站内写入</em>
            <template v-if="effects.others.length">
              <span v-for="o in effects.others" :key="o.id" class="psd-li"><code>{{ o.id }}</code>（{{ o.what }}）</span>
            </template>
            <template v-else>无</template>
          </span>
        </span>
      </div>
      <div class="psd-row">
        <span class="psd-k">静态预授权</span>
        <span class="psd-v psd-tags">
          <span v-for="a in allowTags" :key="a" class="psd-tag">{{ a }}</span>
          <span v-if="!allowTags.length" class="psd-muted">（未配置）</span>
        </span>
      </div>
    </div>

    <div v-if="effects.failed.length" class="psd-callout warn">
      <b>选中日期下会失败的步骤</b>
      <div v-for="f in effects.failed" :key="f.id"><code>{{ f.id }}</code>：{{ f.reason }}</div>
      <div class="psd-note">未授权地址按真实语义整步失败，不静默剔除。</div>
    </div>
    <div v-else-if="warnCount" class="psd-callout warn">
      <div v-for="(w, i) in issues.warnings.slice(0, 4)" :key="i">{{ w.message }}<template v-if="w.stepId">（{{ w.stepId }}）</template></div>
    </div>
  </div>
  <template #actions>
    <Button @click="emit('close')">取消</Button>
    <Button variant="primary" :disabled="errorCount > 0" @click="start">
      开始模拟（{{ simDate }} {{ weekdayOf(simDate) }}）
    </Button>
  </template>
</ModalShell>
</template>

<style scoped>
.psd { display: flex; flex-direction: column; gap: var(--sp-2); }
.psd-lead { margin: 0; font-size: var(--fs-2); line-height: 1.65; color: var(--c-text-dim); }
.psd-lead code { font-family: var(--font-mono); }
.psd-callout { border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); line-height: 1.55; }
.psd-callout b { display: block; margin-bottom: var(--sp-1); }
.psd-callout.err { background: color-mix(in srgb, var(--c-err) 10%, transparent); color: var(--c-err); border: 1px solid color-mix(in srgb, var(--c-err) 25%, transparent); }
.psd-callout.warn { background: color-mix(in srgb, var(--c-warn) 12%, transparent); color: var(--c-warn); border: 1px solid color-mix(in srgb, var(--c-warn) 30%, transparent); }
.psd-note { margin-top: var(--sp-1); opacity: .85; }
.psd-dateopts { display: flex; gap: var(--sp-2); flex-wrap: wrap; }
.psd-date {
  flex: 1; min-width: 200px; text-align: left; border: 1px solid var(--c-border); background: var(--c-bg-screen);
  border-radius: var(--r-lg); padding: var(--sp-2) var(--sp-2); cursor: pointer; color: var(--c-text); display: flex; flex-direction: column; gap: var(--sp-1);
}
.psd-date b { font-size: var(--fs-2); font-weight: var(--fw-semibold); }
.psd-date small { font-size: var(--fs-code); color: var(--c-text-mute); }
.psd-date:hover { border-color: var(--c-accent); }
.psd-date.on { border-color: var(--c-accent); background: var(--c-bg-active); }
.psd-effect { border: 1px solid var(--c-border); border-radius: var(--r-lg); background: var(--skin-code-bg); padding: var(--sp-2) var(--sp-2); display: flex; flex-direction: column; gap: var(--sp-2); font-size: var(--fs-1); }
.psd-row { display: flex; gap: var(--sp-2); align-items: flex-start; }
.psd-k { width: 62px; flex: none; font-size: var(--fs-code); font-weight: var(--fw-semibold); color: var(--c-text-mute); padding-top: var(--sp-1); }
.psd-v { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: var(--sp-1); overflow-wrap: anywhere; }
.psd-line { display: flex; flex-wrap: wrap; gap: var(--sp-1) var(--sp-2); }
.psd-line em { font-style: normal; color: var(--c-text-mute); font-size: var(--fs-code); min-width: 48px; }
.psd-li { display: inline-flex; flex-wrap: wrap; gap: var(--sp-1); }
.psd-tags { flex-direction: row; flex-wrap: wrap; gap: var(--sp-1); }
.psd-tag { border: 1px solid var(--c-border); background: var(--c-bg-screen); border-radius: var(--r-pill); padding: var(--sp-1) var(--sp-2); font: var(--fs-code) var(--font-mono); }
.psd-muted { color: var(--c-text-mute); font-size: var(--fs-1); }
</style>
