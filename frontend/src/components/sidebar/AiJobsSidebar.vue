<script setup lang="ts">
// 定时任务侧栏：任务列表（名称 + cron + 启用状态点），点击在主区域打开。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listAIJobs, type AIJob } from '../../api/aiJobs'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'

const route = useRoute()
const router = useRouter()

const jobs = ref<AIJob[]>([])
const loading = ref(false)

// 侧栏标题（AI JOBS）由 layout 统一渲染，这里只注入任务总数徽标
const header = injectSidebarHeader()
watch(jobs, (v) => { if (header) header.badge = v.length ? String(v.length) : '' }, { immediate: true })
onUnmounted(() => { if (header) header.badge = '' })

// 运行概览只用列表里已有的字段，不冒充原型示例里的「今日执行 / 成功率」
const enabledCount = computed(() => jobs.value.filter(j => j.enabled).length)
const okCount = computed(() => jobs.value.filter(j => j.lastStatus === 'ok').length)

const activeId = ref<number | 'new' | null>(null)
function syncFromRoute() {
  const q = route.query.id
  if (q === 'new') activeId.value = 'new'
  else if (q) activeId.value = Number(q)
  else activeId.value = null
}

function open(id: number | 'new') {
  router.push({ query: { id: id === 'new' ? 'new' : String(id) } })
}

// 主区域列表的选中行同步到侧栏高亮（列表是预览选择，不改路由）
function onSelectFromList(ev: Event) {
  const id = (ev as CustomEvent).detail?.id
  if (typeof id === 'number') activeId.value = id
}
window.addEventListener('aijobs:select', onSelectFromList)

async function load() {
  loading.value = true
  try {
    const data = await listAIJobs()
    jobs.value = data?.jobs || []
  } catch { /* 静默 */ } finally {
    loading.value = false
  }
}

// 主区域增删改后刷新列表
function onChanged() { load() }
window.addEventListener('aijobs:changed', onChanged)
// 运行视图的「本次运行」摘要：主区域 aijobs:run 事件带 runId/状态/步骤进度，关闭时 detail=null
interface LiveRun { runId: string; status: string | null; done: number; total: number }
const liveRun = ref<LiveRun | null>(null)
function onRunEvent(ev: Event) {
  liveRun.value = ((ev as CustomEvent).detail as LiveRun | null) ?? null
}
window.addEventListener('aijobs:run', onRunEvent)
// 路由 query 变化时同步高亮（点击列表项只改 query，不重新挂载组件）
watch(() => route.query.id, syncFromRoute, { immediate: true })
onMounted(load)
onUnmounted(() => {
  window.removeEventListener('aijobs:changed', onChanged)
  window.removeEventListener('aijobs:run', onRunEvent)
  window.removeEventListener('aijobs:select', onSelectFromList)
})
</script>

<template>
  <div class="aijobs-sidebar">
    <div v-if="loading && !jobs.length" class="aijobs-s-empty">加载中…</div>
    <div v-else-if="!jobs.length" class="aijobs-s-empty">暂无任务</div>
    <div
      v-for="j in jobs"
      :key="j.id"
      class="aijobs-s-item"
      :class="{ active: activeId === j.id, off: !j.enabled }"
      @click="open(j.id)"
    >
      <span class="aijobs-s-dot" :class="j.enabled ? 'on' : 'off'"></span>
      <div class="aijobs-s-main">
        <div class="aijobs-s-name">
          {{ j.name }}
          <span v-if="j.isGlobal" class="aijobs-s-tag">公共</span>
        </div>
        <code class="aijobs-s-cron">{{ j.cronExpr }}</code>
      </div>
      <span v-if="j.lastStatus === 'running'" class="aijobs-s-live">运行中</span>
    </div>

    <template v-if="liveRun">
      <div class="aijobs-s-section">本次运行</div>
      <div class="aijobs-s-note">
        run #{{ liveRun.runId.slice(0, 8) }} ·
        {{ liveRun.status === 'running' ? '运行中' : liveRun.status === 'done' ? '已完成' : liveRun.status === 'failed' ? '失败' : '—' }}<br />
        {{ liveRun.done }} / {{ liveRun.total }} 步 · 订阅 SSE 实时更新
      </div>
    </template>

    <div class="aijobs-s-section">运行概览</div>
    <div class="aijobs-s-stat">
      <div class="cell"><b>{{ enabledCount }}</b><span>启用任务</span></div>
      <div class="cell"><b>{{ okCount }}</b><span>最近成功</span></div>
    </div>

    <button class="aijobs-new aijobs-s-foot" @click="open('new')">＋ 新建任务</button>
  </div>
</template>

<style scoped>
.aijobs-sidebar { padding: 12px; display: flex; flex-direction: column; gap: 4px; }
.aijobs-new {
  border: 1px dashed var(--border); background: none; color: var(--accent);
  border-radius: 8px; padding: 8px; font-size: 12px; cursor: pointer; margin-bottom: 6px;
}
.aijobs-new:hover { border-color: var(--accent); }
/* 底部 CTA：内容不足一屏时推到底（原型 side-foot） */
.aijobs-s-foot { margin-top: auto; }
.aijobs-s-live {
  flex-shrink: 0; margin-top: 3px; font-size: 9px; color: var(--accent);
  border: 1px solid var(--accent); border-radius: 8px; padding: 0 5px;
}
.aijobs-s-section {
  margin-top: 8px; padding: 12px 4px 6px; border-top: 1px solid var(--border);
  font-size: 9px; letter-spacing: .1em; text-transform: uppercase; color: var(--text-dim);
}
/* 本次运行摘要（原型 15 屏 side-note）：run 短 ID / 状态 / 步骤进度 */
.aijobs-s-note {
  padding: 0 4px; font-size: 10px; line-height: 1.8; color: var(--text-dim);
  font-family: var(--mono, monospace); word-break: break-word;
}
.aijobs-s-stat { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; padding: 0 2px; }
.aijobs-s-stat .cell {
  padding: 8px; border: 1px solid var(--border); border-radius: 9px; background: var(--code-bg);
}
.aijobs-s-stat b { display: block; font-size: 14px; font-weight: 650; color: var(--text); }
.aijobs-s-stat span { font-size: 9px; color: var(--text-dim); }
.aijobs-s-empty { font-size: 12px; color: var(--text-dim); text-align: center; padding: 20px 0; }
.aijobs-s-item {
  display: flex; align-items: flex-start; gap: 8px; padding: 8px;
  border-radius: 8px; cursor: pointer;
  transition: background .15s, box-shadow .15s;
}
.aijobs-s-item:hover { background: var(--code-bg); }
/* 选中态与 AI 会话列表（.ai-session-item.current）保持一致：
   浅底 + 1px accent 描边；用 inset 阴影画描边，避免加 border 造成尺寸抖动 */
.aijobs-s-item.active { background: var(--active, #e4e6f1); box-shadow: inset 0 0 0 1px var(--accent); }
.aijobs-s-item.off { opacity: .5; }
.aijobs-s-dot { width: 8px; height: 8px; border-radius: 50%; margin-top: 5px; flex-shrink: 0; }
.aijobs-s-dot.on { background: var(--dw-ok); }
.aijobs-s-dot.off { background: var(--border); }
.aijobs-s-main { min-width: 0; flex: 1; }
.aijobs-s-name {
  font-size: 13px; color: var(--text); font-weight: 500;
  white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
  display: flex; align-items: center; gap: 4px;
}
.aijobs-s-tag {
  font-size: 9px; color: var(--accent); border: 1px solid var(--accent);
  border-radius: 6px; padding: 0 4px; flex-shrink: 0;
}
.aijobs-s-cron { font-size: 10px; color: var(--text-dim); font-family: var(--mono, monospace); }
</style>
