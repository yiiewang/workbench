<script setup lang="ts">
// Definition JSON 对话框（按原型 JSON 对话框）：
// 只有解析与结构校验都通过、且点「应用到草稿」才替换工作台里的定义。
import { computed, ref } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import Button from '../ui/Button.vue'
import {
  collectDefinitionIssues, parseDefinition, serializeDefinition,
} from '../../lib/pipelineDefinition'

const props = defineProps<{ definition: string; allowWrite?: string | string[] }>()
const emit = defineEmits<{ close: []; apply: [text: string] }>()

const JSON_HINT = 'uses 支持 tool/<工具名>、api/<站内路径>、llm、condition/eval、condition/llm、transform/map；needs 不填 = 依赖前一步，填 [] = 同层并行，填 id 列表 = DAG；when 可选 on_success / on_failure / always，if 为数据条件（true / false 或一个 {{ steps.<id>.<字段> }} 引用，须在上游 needs 内）；retry 为 0–5；写类工具与非 GET 的 api 步骤须列入静态预授权。'

const draft = ref(props.definition)

const parsed = computed(() => parseDefinition(draft.value))
const issues = computed(() => {
  const def = parsed.value
  if (!def) return { errors: [{ stepId: '', message: 'Definition 不是合法 JSON' }], warnings: [] as { stepId: string; message: string }[] }
  return collectDefinitionIssues(def, props.allowWrite)
})
const errorCount = computed(() => issues.value.errors.length)
const warnCount = computed(() => issues.value.warnings.length)
const valid = computed(() => errorCount.value === 0)

function apply() {
  if (!valid.value || !parsed.value) return
  emit('apply', serializeDefinition(parsed.value))
}
function format() {
  const def = parsed.value
  if (def) draft.value = serializeDefinition(def)
}
</script>

<template>
<ModalShell title="查看 / 编辑 Definition JSON" width="780px" @close="emit('close')">
  <div class="pjd">
    <p class="pjd-hint">直接编辑 Definition JSON；解析与结构校验都通过后，点「应用到草稿」才会替换画布里的定义。</p>
    <textarea v-model="draft" class="pjd-area mono" spellcheck="false" aria-label="Definition JSON"></textarea>
    <div v-if="errorCount" class="pjd-callout err">
      <b>校验未通过（{{ errorCount }}）</b>
      <div v-for="(e, i) in issues.errors" :key="i">{{ e.message }}<template v-if="e.stepId">（{{ e.stepId }}）</template></div>
    </div>
    <div v-else-if="warnCount" class="pjd-callout warn">
      <b>结构校验通过，{{ warnCount }} 条提醒</b>
      <div v-for="(w, i) in issues.warnings" :key="i">{{ w.message }}<template v-if="w.stepId">（{{ w.stepId }}）</template></div>
    </div>
    <div v-else class="pjd-callout ok">结构校验通过</div>
    <p class="pjd-json-hint">{{ JSON_HINT }}</p>
  </div>
  <template #actions>
    <Button @click="emit('close')">取消</Button>
    <Button :disabled="!parsed" @click="format">格式化</Button>
    <Button variant="primary" :disabled="!valid" title="解析与校验都通过才可应用" @click="apply">应用到草稿</Button>
  </template>
</ModalShell>
</template>

<style scoped>
.pjd { display: flex; flex-direction: column; gap: var(--sp-2); }
.pjd-hint { margin: 0; font-size: var(--fs-1); color: var(--c-text-mute); line-height: 1.55; }
.pjd-area {
  width: 100%; box-sizing: border-box; min-height: 320px; max-height: 52vh; resize: vertical;
  font-size: var(--fs-2); line-height: 1.55; padding: var(--sp-2) var(--sp-3); border: 1px solid var(--c-border);
  border-radius: var(--r-lg); background: var(--skin-code-bg); color: var(--c-text); font-family: var(--font-mono);
}
.pjd-callout { border-radius: var(--r-md); padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); line-height: 1.55; }
.pjd-callout b { display: block; margin-bottom: var(--sp-1); }
.pjd-callout.err { background: color-mix(in srgb, var(--c-err) 10%, transparent); color: var(--c-err); border: 1px solid color-mix(in srgb, var(--c-err) 25%, transparent); }
.pjd-callout.warn { background: color-mix(in srgb, var(--c-warn) 12%, transparent); color: var(--c-warn); border: 1px solid color-mix(in srgb, var(--c-warn) 30%, transparent); }
.pjd-callout.ok { background: color-mix(in srgb, var(--c-ok) 9%, transparent); color: var(--c-ok); border: 1px solid color-mix(in srgb, var(--c-ok) 22%, transparent); }
.pjd-json-hint { margin: 0; font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.55; }
</style>
