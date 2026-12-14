<script setup lang="ts">
// JSON 预览：默认与代码预览一致（行号 + 语法高亮 + 折叠），可切到树视图逐层展开。
// 行号面板复用 CodePreview（工具栏样式走 style.css 的 pv-* 公共类）。
import { ref, watch } from 'vue'
import { copyToClipboard, showToast } from '../../lib/common'
import { useEditorActionsHost } from '../../composables/useEditorActionsHost'
import JsonNode from './JsonNode.vue'
import CodePreview from './CodePreview.vue'

const props = defineProps<{ text: string }>()

const mode = ref<'code' | 'tree'>('code')
const parsed = ref<any>(null)
const parseError = ref('')

// text 变化时重新解析（FileViewer 的 jsonText 是异步赋值的，setup 时 props.text 可能还是空）
function reparse() {
  if (!props.text) {
    parsed.value = null
    parseError.value = ''
    return
  }
  try {
    parsed.value = JSON.parse(props.text)
    parseError.value = ''
  } catch (e: any) {
    parsed.value = null
    parseError.value = e.message
  }
}
watch(() => props.text, reparse, { immediate: true })

const actionsHost = useEditorActionsHost()

function onCopy() {
  if (props.text) { copyToClipboard(props.text); showToast('JSON copied to clipboard') }
}
</script>

<template>
  <div class="json-container">
    <CodePreview v-if="mode === 'code'" :text="text" ext="json">
      <template #actions>
        <span v-if="parseError" class="json-invalid">Invalid JSON</span>
        <button class="pv-btn" :disabled="!!parseError" @click="mode = 'tree'">Tree view</button>
      </template>
    </CodePreview>

    <template v-else>
      <Teleport :to="actionsHost ?? '#editor-actions'" :disabled="!actionsHost">
        <div class="pv-actions">
          <button class="pv-btn" @click="onCopy">Copy</button>
          <button class="pv-btn" @click="mode = 'code'">Code view</button>
        </div>
      </Teleport>
      <div class="json-content">
        <div v-if="parseError" class="viewer-error">Invalid JSON: {{ parseError }}</div>
        <div v-else class="json-viewer">
          <JsonNode :value="parsed" :key-name="'$'" :depth="0" />
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.json-container { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.json-content { flex: 1; overflow: auto; }
.json-viewer { padding: 8px 0; }
.viewer-error { padding: 20px; color: var(--dw-err); }
.json-invalid { color: var(--dw-err); font-size: 12px; }
</style>
