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
.rag-row { display: flex; flex-wrap: wrap; gap: var(--sp-2); margin-top: var(--sp-2); }
.rag-chip {
  display: inline-flex; align-items: center; gap: var(--sp-1);
  max-width: 100%; height: 23px; padding: 0 var(--sp-2);
  border-radius: var(--r-md); font-family: var(--font-mono); font-size: var(--fs-code);
  color: var(--c-accent); background: var(--skin-code-bg);
  border: 1px solid var(--c-border); cursor: pointer;
}
.rag-chip:hover { border-color: var(--c-accent); }
.rag-chip-no { flex: none; font-weight: var(--fw-semibold); color: var(--c-text-dim); }
.rag-chip-file { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rag-chip-line { flex: none; color: var(--c-text-dim); }
</style>
