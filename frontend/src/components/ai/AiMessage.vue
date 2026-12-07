<script setup lang="ts">
// 单条消息渲染：PC 浮动面板与移动端全屏页共用，消除两份重复模板。
// 会话状态与操作函数由父级 provide（aiChatKey），子组件不再调用 useAIChat——
// 否则会生成独立会话状态，审批/复制/重新生成会作用在错误的实例上。
import { computed, inject, reactive, ref, watch, nextTick, onMounted } from 'vue'
import type { ChatMessage } from '../../api/ai'
import { aiChatKey, type MsgSegment } from '../../composables/useAIChat'
import { renderMermaidIn } from '../../lib/mermaid'
import ToolCallList from './ToolCallList.vue'
import RagCitations from './RagCitations.vue'

const props = defineProps<{ message: ChatMessage; index: number }>()

const chat = inject(aiChatKey)!
const streaming = chat.streaming

const segments = computed(() => chat.messageSegments(props.message))
const isLast = computed(() => props.index === chat.visibleMessages.value.length - 1)

const streamingTail = computed(() => chat.isStreamingTail(props.index))

// mermaid 代码块（```mermaid）在 v-html 落地后由 CDN 懒加载渲染成图。
// 这条消息还在输出时不渲染：半截语法必然报错，且每个增量都重排一次图的代价太高；
// 输出结束（或历史消息首次挂载）后一次性渲染，已有图由 data-processed 跳过。
const root = ref<HTMLElement | null>(null)
async function renderMermaid() {
  if (streamingTail.value) return
  await nextTick()
  renderMermaidIn(root.value)
}
onMounted(renderMermaid)
watch(
  () => [segments.value.map(s => s.text || '').join('\n'), streamingTail.value] as const,
  renderMermaid,
  { flush: 'post' },
)
const usage = computed(() => chat.usageText(props.message))
const traceRows = computed(() => chat.traceRows(props.message))
// 末轮上下文构成：首轮含检索全文、后续轮为摘要，末轮最能反映"上下文被谁占着"
const traceLastCtx = computed(() => {
  const rows = traceRows.value
  return rows.length ? rows[rows.length - 1].ctxParts : ''
})
const cited = computed(() => chat.hasCitedRefs(props.message))

// .who 元信息行：思考耗时 + 读取文件数（原型 .ap-msg .who）
const whoText = computed(() => {
  const m = props.message
  if (m.role !== 'assistant') return ''
  const parts: string[] = ['AI']
  // 思考耗时：取 trace 首轮首字延迟（最接近"思考时间"的指标）
  const trace = m.trace || []
  if (trace.length) {
    const thinkMs = trace[0].ttftMs
    if (thinkMs > 0) {
      parts.push(thinkMs < 1000 ? `思考 ${thinkMs}ms` : `思考 ${(thinkMs / 1000).toFixed(0)}s`)
    }
  }
  // 读取文件数：RAG 命中数
  const fileCount = m.ragHits?.length || 0
  if (fileCount > 0) parts.push(`读取了 ${fileCount} 个文件`)
  return parts.join(' · ')
})

// 过程块折叠状态：组件对应单条消息，key 只需段 idx。
// 流式尾消息默认展开（看得见执行中），手动切换覆盖默认值。
const processManual = reactive(new Map<number, boolean>())

function processOpen(si: number): boolean {
  const manual = processManual.get(si)
  return manual !== undefined ? manual : streamingTail.value
}

function toggleProcess(si: number) {
  processManual.set(si, !processOpen(si))
}

function processRunning(si: number): boolean {
  return streamingTail.value && si === segments.value.length - 1 && segments.value[si]?.kind === 'process'
}

function processTitle(seg: MsgSegment, si: number): string {
  if (processRunning(si)) return '思考与工具调用中…'
  const tools = seg.steps.filter(s => s.kind === 'tool').length
  return tools > 0 ? `思考与工具调用（${tools} 步）` : '思考过程'
}
</script>

<template>
  <div ref="root" class="ai-msg" :class="message.role" :data-idx="index">
    <div class="ai-msg-col">
      <!-- AI 元信息行：思考耗时 + 读取文件数（原型 .who） -->
      <div v-if="whoText" class="ai-who"><span class="dot"></span>{{ whoText }}</div>

      <template v-if="message.role === 'assistant'">
        <template v-for="(seg, si) in segments" :key="si">
          <div v-if="seg.kind === 'process'" class="ai-process">
            <button class="ai-process-toggle" @click="toggleProcess(si)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <path d="M9.1 12a3 3 0 1 0 5.8 1c.6-1.8-1-2.4-1-4A3 3 0 0 0 12 6"/>
                <circle cx="12" cy="3" r=".8" fill="currentColor"/><circle cx="5" cy="12" r=".8" fill="currentColor"/><circle cx="19" cy="12" r=".8" fill="currentColor"/>
              </svg>
              <span :class="{ dim: processRunning(si) }">{{ processTitle(seg, si) }}</span>
              <svg class="ai-process-chevron" :class="{ open: processOpen(si) }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M6 9l6 6 6-6"/></svg>
            </button>
            <div v-show="processOpen(si)" class="ai-process-body">
              <template v-for="(s, ki) in seg.steps" :key="ki">
                <div v-if="s.kind === 'reasoning'" class="ai-process-reasoning">{{ s.text }}</div>
                <ToolCallList v-else-if="s.call" :calls="[s.call]" @approve="chat.approveToolCall" />
              </template>
            </div>
          </div>
          <div v-else-if="seg.text" class="ai-md" v-html="chat.renderTextMd(seg.text || '', message)"></div>
        </template>
        <span v-if="streamingTail" class="ai-cursor">▍</span>
      </template>

      <template v-else>
        <div class="ai-bubble user">
          {{ message.content }}
          <div v-if="message.files?.length" class="ai-msg-files">
            <span v-for="f in message.files" :key="f" class="ai-msg-file" :title="f">
              <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2">
                <path d="M3 1h6l5 5v9H3V1z"/><path d="M9 1v5h5"/>
              </svg>
              <span class="ai-msg-file-name">{{ f.split('/').pop() || f }}</span>
            </span>
          </div>
        </div>
      </template>

      <!-- 元信息行：操作 / 引用来源 / token 消耗统一为一条轻量行 -->
      <div class="ai-meta">
        <div class="ai-msg-actions">
          <button v-if="message.role === 'assistant' && !streaming && isLast && chat.hasReplyContent(message)" class="ai-act" title="重新生成" @click="chat.regenerate()">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
          </button>
          <button v-if="message.role === 'assistant' && !streaming && message.content" class="ai-act" title="保存为文件（/ai/）" @click="chat.saveReplyAsFile(message, index)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><path d="M17 21v-8H7v8M7 3v5h8"/></svg>
          </button>
          <button v-if="message.content" class="ai-act" title="复制" @click="chat.copyMessage(message)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
          </button>
        </div>
        <span v-if="usage" class="ai-usage">{{ usage }}</span>
      </div>

      <!-- 引用来源 chips：常显一行（原型 .rag-row），不再折叠 -->
      <RagCitations v-if="cited" :hits="message.ragHits" />

      <!-- 调用轨迹：原型 .ap-trace 单行摘要，点击可展开每轮明细 -->
      <details v-if="traceRows.length" class="ai-trace">
        <summary>▸ 调用轨迹 · {{ traceRows.length }} 轮 · 首字 {{ traceRows[0].ttft }}</summary>
        <table class="ai-trace-table">
          <thead>
            <tr><th>轮</th><th>首字</th><th>耗时</th><th>输入</th><th>输出</th><th>上下文</th><th>工具</th></tr>
          </thead>
          <tbody>
            <tr v-for="r in traceRows" :key="r.round">
              <td>{{ r.round }}</td>
              <td>{{ r.ttft }}</td>
              <td>{{ r.duration }}</td>
              <td>{{ r.input }}</td>
              <td>{{ r.output }}</td>
              <td :title="r.ctxParts">{{ r.ctx }}</td>
              <td class="ai-trace-tools">{{ r.tools }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="traceLastCtx" class="ai-trace-ctx">末轮上下文（估算）：{{ traceLastCtx }}</div>
      </details>
    </div>
  </div>
</template>
