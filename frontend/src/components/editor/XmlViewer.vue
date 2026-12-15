<script setup lang="ts">
// XML 预览：默认行号代码视图（与 JSON / 其他文本一致），可切到树视图看标签层级。
// 行号面板复用 CodePreview（工具栏样式走 style.css 的 pv-* 公共类）。
import { ref, watch } from 'vue'
import { copyToClipboard, showToast } from '../../lib/common'
import { useEditorActionsHost } from '../../composables/useEditorActionsHost'
import XmlNode from './XmlNode.vue'
import CodePreview from './CodePreview.vue'
import Button from '../ui/Button.vue'

const props = defineProps<{ text: string }>()

const mode = ref<'code' | 'tree'>('code')

// 解析状态：解析后的单根节点（XML 文档只有一个根元素），或解析错误信息
const parseError = ref('')
const parsed = ref<ParsedNode | null>(null)

interface ParsedNode {
  tag: string
  attrs: Record<string, string>
  children: (ParsedNode | string)[]   // 混合子节点：标签或文本
  text: string                         // 原始文本
}

function parse() {
  parseError.value = ''
  parsed.value = null
  if (!props.text) return
  try {
    const doc = new DOMParser().parseFromString(props.text, 'application/xml')
    const err = doc.querySelector('parsererror')
    if (err) parseError.value = err.textContent || 'Invalid XML'
    else parsed.value = parseElement(doc.documentElement)
  } catch (e: any) {
    parseError.value = e.message || 'Invalid XML'
  }
}
watch(() => props.text, parse, { immediate: true })

function parseElement(el: Element): ParsedNode {
  const attrs: Record<string, string> = {}
  for (let i = 0; i < el.attributes.length; i++) {
    const a = el.attributes[i]
    attrs[a.name] = a.value
  }
  const children: (ParsedNode | string)[] = []
  for (let i = 0; i < el.childNodes.length; i++) {
    const n = el.childNodes[i]
    if (n.nodeType === 1) children.push(parseElement(n as Element))
    else if (n.nodeType === 3) {
      const t = (n.textContent || '').trim()
      if (t) children.push(t)
    }
  }
  return { tag: el.tagName, attrs, children, text: el.textContent || '' }
}

const expanded = ref(new Set<string>())

function toggle(key: string) { expanded.value.has(key) ? expanded.value.delete(key) : expanded.value.add(key) }
function isExpanded(key: string) { return expanded.value.has(key) }
function expandAll() {
  if (!parsed.value) return
  expanded.value.add('root')
  expandNodeKeys(parsed.value.children, 'root', true)
}
function collapseAll() { expanded.value = new Set() }
function expandNodeKeys(nodes: (ParsedNode | string)[], prefix: string, value: boolean) {
  nodes.forEach((node, i) => {
    const k = prefix + '-' + i
    if (typeof node === 'object') {
      if (value) expanded.value.add(k)
      if (node.children.length) expandNodeKeys(node.children, k, value)
    }
  })
}

function onCopyRaw() {
  if (!props.text) return
  copyToClipboard(props.text)
  showToast('Copied raw text')
}

const actionsHost = useEditorActionsHost()
</script>

<template>
  <div class="xml-viewer">
    <CodePreview v-if="mode === 'code'" :text="text" ext="xml">
      <template #actions>
        <span v-if="parseError" class="xml-invalid">Invalid XML</span>
        <Button size="sm" :disabled="!!parseError" @click="mode = 'tree'">Tree view</Button>
      </template>
    </CodePreview>

    <template v-else>
      <Teleport :to="actionsHost ?? '#editor-actions'" :disabled="!actionsHost">
        <div class="pv-actions">
          <Button size="sm" @click="expandAll">Expand all</Button>
          <Button size="sm" @click="collapseAll">Collapse all</Button>
          <Button size="sm" @click="onCopyRaw">Copy</Button>
          <Button size="sm" @click="mode = 'code'">Code view</Button>
        </div>
      </Teleport>

      <!-- Viewer 模式：递归渲染 XML 树（XML 文档只有单根） -->
      <div class="xml-tree">
        <div v-if="parseError" class="viewer-error">Invalid XML: {{ parseError }}</div>
        <XmlNode
          v-else-if="parsed"
          :node="parsed"
          :index="'root'"
          :expanded="isExpanded"
          :toggle="toggle"
        />
      </div>
    </template>
  </div>
</template>

<style scoped>
.xml-viewer { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.xml-tree { flex: 1; overflow: auto; padding: var(--sp-2) var(--sp-4); }
.viewer-error { padding: var(--sp-5); color: var(--c-err); }
.xml-invalid { color: var(--c-err); font-size: var(--fs-2); }
</style>
