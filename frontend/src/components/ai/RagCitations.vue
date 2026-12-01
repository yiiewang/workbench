<script setup lang="ts">
// RAG 引用 chips：AI 回答底部常显的编号来源（原型 .rag-row / .rag-chip）。
// 只列文件（编号 + 路径 + 行号，可点击跳转定位）；原文片段详情在正文
// [n] 编号的悬浮预览（RagRefTooltip）里看。
import { useRoute, useRouter } from 'vue-router'
import { openRagFile } from '../../lib/ragNav'
import type { RagHit } from '../../api/ai'

defineProps<{ hits?: RagHit[] }>()

const route = useRoute()
const router = useRouter()

function openHit(h: RagHit) {
  openRagFile(router, route, h.path, h.startLine)
}
</script>

<template>
  <div v-if="hits?.length" class="rag-row">
    <button v-for="(h, i) in hits" :key="i" class="rag-chip" @click="openHit(h)" :title="'打开 ' + h.path">
      <span class="rag-chip-no">[{{ i + 1 }}]</span>
      <span class="rag-chip-file">{{ h.path }}</span>
      <span v-if="h.startLine > 0" class="rag-chip-line">#L{{ h.startLine }}</span>
    </button>
  </div>
</template>

<style scoped>
.rag-row { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 9px; }
.rag-chip {
  display: inline-flex; align-items: center; gap: 5px;
  max-width: 100%; height: 23px; padding: 0 8px;
  border-radius: 7px; font-family: var(--font-mono, monospace); font-size: 10px;
  color: var(--accent); background: var(--code-bg);
  border: 1px solid var(--border); cursor: pointer;
}
.rag-chip:hover { border-color: var(--accent); }
.rag-chip-no { flex: none; font-weight: 600; color: var(--text-dim); }
.rag-chip-file { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rag-chip-line { flex: none; color: var(--text-dim); }
</style>
