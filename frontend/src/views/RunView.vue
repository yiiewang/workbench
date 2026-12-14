<script setup lang="ts">
// 编排运行独立页（证据面）：证据必须可寻址。
// 收件箱、审计、邮件都指向 /runs/<pipelineRunId>，可选 node=<stepId> 定位到具体步骤。
// 页面只负责外壳（标题 / 状态 / 来源返回），取数与订阅在 components/pipeline/PipelineRunView。
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageTopbar from '../components/shell/PageTopbar.vue'
import PipelineRunView from '../components/pipeline/PipelineRunView.vue'
import type { PipelineRunMeta } from '../api/pipelines'

const route = useRoute()
const router = useRouter()

const runId = computed(() => String(route.params.id || ''))
const nodeId = computed(() => String(route.query.node || ''))
/** 从站内信跳进来：给一条来源条，随时能回到那条消息所处的环境 */
const fromMsg = computed(() => route.query.from === 'msg')
const meta = ref<PipelineRunMeta | null>(null)
const viewRef = ref<InstanceType<typeof PipelineRunView> | null>(null)

const statusLabel = computed(() => {
  const s = meta.value?.status
  return s === 'running' ? '运行中' : s === 'done' ? '已完成' : s === 'failed' ? '失败' : ''
})

const subtitle = computed(() => {
  const m = meta.value
  const parts: string[] = [m?.name || '编排运行']
  if (runId.value) parts.push('run #' + runId.value.slice(0, 8))
  if (statusLabel.value) parts.push(statusLabel.value)
  if (m?.total) parts.push(`${m.done} / ${m.total} 步`)
  if (m?.error && m.status === 'failed') parts.push(m.error)
  return parts.join(' · ')
})

/** 选中节点回写 URL：刷新 / 分享都还原到同一步 */
function setNode(id: string) {
  const query: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (typeof v === 'string' && k !== 'node') query[k] = v
  }
  if (id) query.node = id
  router.replace({ query })
}

/** 返回：有站内来源就退回那一页，直接打开（无 back 记录）时回任务列表 */
function back() {
  if (window.history.state?.back) router.back()
  else router.push('/jobs')
}
</script>

<template>
<div class="run-page">
  <PageTopbar title="编排运行" :subtitle="subtitle">
    <button v-if="fromMsg" class="rv-ghost" @click="back">← 返回站内信</button>
    <button class="btn" @click="viewRef?.followLatest()">跟随最新</button>
    <button class="btn" @click="back">返回</button>
  </PageTopbar>
  <div class="run-scroll">
    <PipelineRunView
      v-if="runId" ref="viewRef" :run-id="runId" :node="nodeId"
      @update:node="setNode" @meta="meta = $event"
    />
    <div v-else class="rv-missing">缺少运行 id</div>
  </div>
</div>
</template>

<style scoped>
.run-page { height: 100%; display: flex; flex-direction: column; min-height: 0; }
/* 纵向 flex 而不是裸高度：底部 padding 才算在容器内，运行视图不会被挤出 16px */
/* 顶部留 12px：页头自带的 padding-bottom 只是分隔，卡片直接贴上去会显得被切断 */
.run-scroll { flex: 1; min-height: 0; padding: 12px var(--dw-page-x) 16px; display: flex; flex-direction: column; }
.run-scroll > * { flex: 1; min-height: 0; }
.rv-ghost {
  border: 1px solid var(--border); background: none; color: var(--text-dim);
  border-radius: 8px; padding: 5px 10px; font-size: 12px; cursor: pointer;
}
.rv-ghost:hover { color: var(--accent); border-color: var(--accent); }
.rv-missing { font-size: 12px; color: var(--text-dim); padding: 24px 0; }

@media (max-width: 1100px) {
  .run-scroll { overflow-y: auto; gap: 12px; }
  .run-scroll > * { flex: none; }
}
</style>
