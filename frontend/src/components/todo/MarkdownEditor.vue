<script setup>
// MarkdownEditor SFC — 从 todo-app.ts 内联组件迁移，自包含（props modelValue + emit）
import { ref, nextTick } from 'vue'
import MarkdownPreview from '../markdown/MarkdownPreview.vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '支持 Markdown 语法...' },
  showToolbar: { type: Boolean, default: true },
  initialMode: { type: String, default: 'split' },
})
const emit = defineEmits(['update:modelValue'])

// 视图模式：split 分屏 / edit 仅编辑 / preview 仅预览
const VIEW_MODES = [
  { value: 'split', label: '分屏', title: '分屏预览（点击切换：仅编辑 → 仅预览）' },
  { value: 'edit', label: '仅编辑', title: '仅编辑（点击切换：仅预览）' },
  { value: 'preview', label: '仅预览', title: '仅预览（点击切换：分屏）' },
]
const viewModeIndex = ref(Math.max(0, VIEW_MODES.findIndex(m => m.value === props.initialMode)))
function cycleViewMode() {
  viewModeIndex.value = (viewModeIndex.value + 1) % VIEW_MODES.length
}

const mdEditor = ref(null)
// MarkdownPreview 组件实例；组件 expose 了根元素 el 用于滚动同步
const mdPreviewRef = ref(null)

let isSyncing = false
function onEditorScroll(e) {
  if (isSyncing) return
  const el = e.target
  const preview = mdPreviewRef.value?.el
  if (!preview || !el.scrollHeight) return
  isSyncing = true
  const ratio = el.scrollTop / (el.scrollHeight - el.clientHeight)
  preview.scrollTop = ratio * (preview.scrollHeight - preview.clientHeight)
  requestAnimationFrame(() => { isSyncing = false })
}

function insertSyntax(type) {
  const el = mdEditor.value
  if (!el) return
  const start = el.selectionStart
  const end = el.selectionEnd
  const text = props.modelValue || ''
  const before = text.substring(0, start)
  const selected = text.substring(start, end)
  let insert = ''
  let cursorOffset = 0
  switch (type) {
    case 'bold':
      insert = `**${selected || '粗体文本'}**`
      cursorOffset = selected ? 2 : 2
      break
    case 'italic':
      insert = `*${selected || '斜体文本'}*`
      cursorOffset = selected ? 1 : 1
      break
    case 'heading':
      insert = `\n## ${selected || '标题'}\n`
      cursorOffset = 4
      break
    case 'link':
      insert = `[${selected || '链接文本'}](url)`
      cursorOffset = 1
      break
    case 'code':
      if (selected) {
        insert = `\n\`\`\`\n${selected}\n\`\`\`\n`
        cursorOffset = 5
      } else {
        insert = '`代码`'
        cursorOffset = 1
      }
      break
    case 'list':
      insert = `\n- ${selected || '列表项'}`
      cursorOffset = 3
      break
    case 'quote':
      insert = `\n> ${selected || '引用文本'}\n`
      cursorOffset = 3
      break
    case 'hr':
      insert = '\n---\n'
      cursorOffset = 4
      break
    case 'todolist':
      insert = `\n- [ ] ${selected || '待办事项'}`
      cursorOffset = 7
      break
  }
  const newText = before + insert + text.substring(end)
  emit('update:modelValue', newText)
  nextTick(() => {
    el.focus()
    const newPos = start + cursorOffset
    const selLen = selected ? selected.length : 0
    el.setSelectionRange(newPos, newPos + selLen)
  })
}
</script>

<template>
  <div class="md-editor-wrapper">
    <div v-if="showToolbar" class="md-toolbar">
      <button @click="insertSyntax('bold')" title="粗体"><b>B</b></button>
      <button @click="insertSyntax('italic')" title="斜体"><i>I</i></button>
      <button @click="insertSyntax('heading')" title="标题">H</button>
      <button @click="insertSyntax('link')" title="链接"><svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6.5 8.5a3.5 3.5 0 005 0l2-2a3.5 3.5 0 00-5-5l-1 1"/><path d="M9.5 7.5a3.5 3.5 0 00-5 0l-2 2a3.5 3.5 0 005 5l1-1"/></svg></button>
      <button @click="insertSyntax('code')" title="代码">&lt;/&gt;</button>
      <button @click="insertSyntax('list')" title="列表">&bull;</button>
      <button @click="insertSyntax('quote')" title="引用">&#x201D;</button>
      <button @click="insertSyntax('todolist')" title="待办列表">&#x2611;</button>
      <button @click="insertSyntax('hr')" title="分隔线">&mdash;</button>
      <button class="md-view-toggle" @click="cycleViewMode" :title="VIEW_MODES[viewModeIndex].title">{{ VIEW_MODES[viewModeIndex].label }}</button>
    </div>
    <div class="md-split">
      <div v-show="VIEW_MODES[viewModeIndex].value !== 'preview'" class="md-editor">
        <textarea :value="modelValue" @input="$emit('update:modelValue', $event.target.value)"
          :placeholder="placeholder"
          @scroll="onEditorScroll" ref="mdEditor"></textarea>
      </div>
      <div v-show="VIEW_MODES[viewModeIndex].value !== 'edit'" class="md-preview">
        <!-- mermaid 与文件预览一致渲染；防抖在 MarkdownPreview 内部，避免每个按键都重绘 -->
        <MarkdownPreview ref="mdPreviewRef" :content="modelValue" compact />
      </div>
    </div>
  </div>
</template>
