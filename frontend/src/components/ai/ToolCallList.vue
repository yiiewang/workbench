<script setup lang="ts">
// Agent 工具调用卡片列表：每次工具调用一张可折叠卡片（名称 + 参数摘要），
// 展开后显示执行结果 JSON。result 未到达 = 执行中（转圈态）。
// 写类工具（write_file / update_task）带审批确认：pending 态显示
// 「批准 / 拒绝」，可放行的工具再多一个「本会话内允许」；决定后正常显示结果/
// 拒绝原因。已按会话放行的工具，后续调用由后端直接执行，卡片标为已授权。
// 由 PC 面板（AiChat.vue）与移动端（MAI.vue）共用，样式在全局 ai-chat.css。
import { ref, watch } from 'vue'
import type { ToolCallView } from '../../api/ai'
import { prettyJson } from '../../lib/common'
import Button from '../ui/Button.vue'

const props = defineProps<{ calls: ToolCallView[] }>()
// 审批决定回调（useAIChat 注入）：allowSession = 本会话内允许该工具
const emit = defineEmits<{ approve: [id: string, approved: boolean, allowSession?: boolean] }>()

const open = ref(new Set<number>())

function toggle(i: number) {
  const s = new Set(open.value)
  if (s.has(i)) s.delete(i)
  else s.add(i)
  open.value = s
}

// 待确认（pending）的卡片预先展开：批准后结果到达时直接可见，
// 不必再手动点开折叠卡片（按钮由独立的 v-if 控制，与展开状态无关）
watch(() => props.calls.map(c => c.approval || '').join(','), () => {
  let changed = false
  const s = new Set(open.value)
  props.calls.forEach((c, i) => {
    if (c.approval === 'pending' && !s.has(i)) {
      s.add(i)
      changed = true
    }
  })
  if (changed) open.value = s
}, { immediate: true })

// 参数摘要：解析 JSON 后截断展示（模型参数一般很短）
function argSummary(args: string): string {
  let s = args
  try {
    const o = JSON.parse(args)
    s = Object.entries(o).map(([k, v]) => `${k}=${typeof v === 'string' ? v : JSON.stringify(v)}`).join(' ')
  } catch { /* 保留原文 */ }
  if (!s) s = '(无参数)'
  return s.length > 120 ? s.slice(0, 120) + '…' : s
}

// 参数完整 JSON：AI 真实传入的 arguments，展开后原样展示（不截断）
function argsText(args: string): string {
  if (!args) return '(无参数)'
  try {
    return prettyJson(JSON.parse(args))
  } catch {
    return args
  }
}

// 结果文本：对象美化缩进，超长截断
function resultText(r: unknown): string {
  let s: string
  if (typeof r === 'string') s = r
  else { try { s = JSON.stringify(r, null, 2) ?? '' } catch { s = String(r) } }
  return s.length > 2000 ? s.slice(0, 2000) + '\n…（已截断）' : s
}

const hasError = (r: unknown) => !!r && typeof r === 'object' && 'error' in (r as Record<string, unknown>)

// 审批状态徽标：会话放行的优先级最高（本次可能未弹确认）
function approvalBadge(c: ToolCallView): string {
  if (c.remembered) return '会话内已授权'
  switch (c.approval) {
    case 'pending': return '待确认'
    case 'approved': return '已批准'
    case 'declined': return '已拒绝'
    case 'timeout': return '已超时'
    default: return ''
  }
}
</script>

<template>
  <div class="ai-tools">
    <div v-for="(c, i) in props.calls" :key="c.id || i" class="ai-tool" :class="{ 'ai-tool-err': hasError(c.result) }">
      <button class="ai-tool-head" @click="toggle(i)">
        <svg class="ai-tool-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>
        </svg>
        <span class="ai-tool-name">{{ c.name || '未知工具' }}</span>
        <span class="ai-tool-args">{{ argSummary(c.arguments) }}</span>
        <!-- 审批徽标：写类工具的确认状态 -->
        <span v-if="c.approval" class="ai-tool-approval" :class="`is-${c.approval}`">{{ approvalBadge(c) }}</span>
        <span v-else-if="c.result === undefined" class="ai-tool-pending">执行中…</span>
        <svg class="ai-tool-chevron" :class="{ 'is-open': open.has(i) }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M6 9l6 6 6-6"/>
        </svg>
      </button>
      <!-- 待确认：批准 / 拒绝 / 本会话内允许 -->
      <div v-if="c.approval === 'pending'" class="ai-tool-confirm">
        <span class="ai-tool-confirm-tip">此操作将修改你的数据</span>
        <Button
          v-if="c.rememberable"
          size="sm"
          variant="secondary"
          title="本会话内不再询问该工具"
          @click="emit('approve', c.id, true, true)"
        >本会话内允许</Button>
        <Button size="sm" variant="primary" @click="emit('approve', c.id, true)">批准</Button>
        <Button size="sm" variant="danger-ghost" @click="emit('approve', c.id, false)">拒绝</Button>
      </div>
      <!-- 参数：AI 真实传入的完整 arguments，展开后原样展示 -->
      <pre v-show="open.has(i)" class="ai-tool-args-full">{{ argsText(c.arguments) }}</pre>
      <pre v-show="open.has(i) && c.result !== undefined" class="ai-tool-result">{{ resultText(c.result) }}</pre>
    </div>
  </div>
</template>
