<script setup lang="ts">
// 输入区上方的待确认条：当前会话有 pending 审批时固定在输入区之上，
// 避免确认卡片在长对话 / 已滚动视图里被错过（PC 面板与移动端共用）。
// 状态来自 useAIChat 的 pendingApproval，点击后走同一 approveToolCall 链路。
import { computed, inject } from 'vue'
import { aiChatKey } from '../../composables/useAIChat'
import Button from '../ui/Button.vue'

const chat = inject(aiChatKey)!
const call = computed(() => chat.pendingApproval.value)
</script>

<template>
  <div v-if="call" class="ai-approval-bar" role="alert">
    <span class="ai-approval-bar-dot" aria-hidden="true"></span>
    <span class="ai-approval-bar-text" :title="call.name">AI 等待确认：<b>{{ call.name }}</b></span>
    <Button
      v-if="call.rememberable"
      size="sm"
      variant="secondary"
      @click="chat.approveToolCall(call.id, true, true)"
    >本会话内允许</Button>
    <Button size="sm" variant="primary" @click="chat.approveToolCall(call.id, true)">批准</Button>
    <Button size="sm" variant="danger-ghost" @click="chat.approveToolCall(call.id, false)">拒绝</Button>
  </div>
</template>
