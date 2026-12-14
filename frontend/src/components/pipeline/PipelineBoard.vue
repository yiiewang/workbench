<script setup lang="ts">
// 编排流程卡片：流程图 / JSON 两态切换，详情页与运行视图共用。
// 运行视图传 steps 叠加运行状态，头部状态徽标经 tools 插槽注入。
import type { PipelineGraphStep, PipelineStepResult } from '../../api/pipelines'
import PipelineGraph from './PipelineGraph.vue'

defineProps<{
  steps?: PipelineStepResult[]
  /** 只读（运行视图）：JSON 只给看，不给改 */
  readonly?: boolean
  /** 受控选中节点，见 PipelineGraph */
  selected?: string
}>()
const definition = defineModel<string>({ required: true })
const json = defineModel<boolean>('json', { default: false })
const emit = defineEmits<{
  select: [payload: { step: PipelineGraphStep; result?: PipelineStepResult } | null]
  'update:selected': [id: string]
}>()
</script>

<template>
  <section class="pipe-board">
    <div class="pipe-board-head">
      <span class="aijobs-card-title">流程图</span>
      <div class="pipe-board-tools">
        <slot name="tools" />
        <button type="button" class="pipe-tool" :class="{ 'pipe-tool-on': json }" @click="json = !json">
          {{ json ? '返回流程图' : (readonly ? '查看 JSON' : '查看 / 编辑 JSON') }}
        </button>
      </div>
    </div>
    <div v-if="json" class="pipe-json">
      <textarea v-model="definition" class="form-input mono" spellcheck="false" :readonly="readonly"></textarea>
      <p class="pipe-json-hint">
        uses 支持 tool/&lt;工具名&gt;、api/&lt;站内路径&gt;、llm；needs 不填 = 依赖前一步，
        填 [] = 同层并行，填 id 列表 = DAG；when 可选 on_success / on_failure / always，retry 为 0–5；
        写类工具与非 GET 的 api 步骤须列入静态预授权。
      </p>
    </div>
    <PipelineGraph
      v-else :definition="definition" :steps="steps" :selected="selected"
      @select="emit('select', $event)" @update:selected="emit('update:selected', $event)"
    />
  </section>
</template>

<style scoped>
.pipe-board {
  border: 1px solid var(--border); border-radius: 12px; background: var(--bg);
  display: flex; flex-direction: column; min-width: 0; height: 320px; overflow: hidden;
}
.pipe-board-head {
  display: flex; align-items: center; gap: 10px; padding: 10px 14px;
  border-bottom: 1px solid var(--border); background: var(--code-bg);
}
.aijobs-card-title {
  font-size: 11px; font-weight: 600; letter-spacing: .8px;
  color: var(--text-dim); text-transform: uppercase;
}
.pipe-board-tools { margin-left: auto; display: flex; gap: 6px; align-items: center; }
.pipe-tool {
  border: 1px solid var(--border); background: var(--bg); color: var(--text-dim);
  border-radius: 8px; padding: 3px 10px; font-size: 11px; cursor: pointer; white-space: nowrap;
}
.pipe-tool:hover, .pipe-tool-on { color: var(--accent); border-color: var(--accent); }
.pipe-json { flex: 1; min-height: 0; display: flex; flex-direction: column; padding: 14px; }
.pipe-json .form-input { width: 100%; flex: 1; min-height: 0; resize: none; font-size: 12px; }
.pipe-json-hint { font-size: 11px; color: var(--text-muted); margin: 6px 0 0; line-height: 1.5; }
</style>
