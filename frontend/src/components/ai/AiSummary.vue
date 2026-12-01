<script setup lang="ts">
// 长会话压缩摘要：被摘要替代的旧消息仍在列表里，这里给出模型实际看到的替代内容，
// 避免"以为还记着"与"其实只记得摘要"之间的落差。默认收起。
// 摘要是模型按 markdown 写的（## 摘要 / **功能** / 列表 / 行内码），按消息同一套渲染层渲染。
import { inject } from 'vue'
import { aiChatKey } from '../../composables/useAIChat'
import { renderMarkdown } from '../../lib/markdownRenderer'

const chat = inject(aiChatKey)!
// 取出 ref：模板只对 setup 顶层绑定做自动解包，嵌套对象属性不会
const summary = chat.sessionSummary
const covered = chat.summaryCovered
</script>

<template>
  <details v-if="summary" class="ai-summary">
    <summary>上下文摘要 · 已替代 {{ covered }} 条旧消息</summary>
    <div class="ai-summary-body ai-md" v-html="renderMarkdown(summary)"></div>
  </details>
</template>
