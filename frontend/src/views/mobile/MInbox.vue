<script setup lang="ts">
// 移动端收件箱：分段筛选 + 列表 + 底部详情弹层。
// 运行证据页（/runs/:id）只在桌面提供，这里给结论、状态与就地重跑；
// 想看完整流程图请到 PC（docs/10 §8 P3）。
import { computed, onMounted, ref } from 'vue'
import ModalShell from '../../components/ui/ModalShell.vue'
import { useInboxList } from '../../composables/useInboxList'
import { renderMarkdown } from '../../lib/markdownRenderer'
import type { InboxFilter, InboxMessage } from '../../api/inbox'

const {
  filter, messages, counts, loading, hasMore,
  load, setFilter, select, toggleArchive, reply, rerun, canRerun, summaryText,
} = useInboxList()

const detail = ref<InboxMessage | null>(null)

const tabs: { key: InboxFilter; label: string }[] = [
  { key: 'all', label: '全部' },
  { key: 'unread', label: '未读' },
  { key: 'failed', label: '失败' },
  { key: 'archived', label: '已归档' },
]

const subtitle = computed(() => `${counts.value.unread} 未读 · 共 ${counts.value.total - counts.value.archived} 条`)
/** 正文是 markdown（与邮件同源）：详情渲染，列表摘要仍是纯文本 */
const bodyHtml = computed(() => renderMarkdown(detail.value?.body || ''))

function statusOf(m: InboxMessage): '' | 'ok' | 'failed' {
  if (m.status === 'ok' || m.status === 'failed') return m.status
  return (m.subject || '').startsWith('失败') ? 'failed' : ''
}
function statusText(m: InboxMessage): string {
  const s = statusOf(m)
  return s === 'failed' ? '失败' : s === 'ok' ? '成功' : ''
}
function timeText(m: InboxMessage): string {
  const raw = (m.createdAt || '').trim()
  return raw.length >= 16 ? raw.slice(5, 16) : raw
}

async function pick(m: InboxMessage) {
  await select(m)
  detail.value = m
}

async function doRerun(m: InboxMessage) {
  await rerun(m)
  detail.value = null
}

async function doArchive(m: InboxMessage) {
  await toggleArchive(m)
  detail.value = null
}

onMounted(() => load(true))
</script>

<template>
<div class="m-page">
  <div class="m-page-header">
    <span class="m-page-title">收件箱</span>
    <span class="mi-count">{{ subtitle }}</span>
  </div>

  <div class="mi-seg">
    <button
      v-for="t in tabs" :key="t.key"
      class="mi-seg-item" :class="{ on: filter === t.key }"
      @click="setFilter(t.key)"
    >{{ t.label }}</button>
  </div>

  <div class="mi-body">
    <div v-if="!messages.length && !loading" class="mi-empty">
      {{ filter === 'archived' ? '还没有归档的消息' : filter === 'unread' ? '没有未读消息' : '收件箱是空的' }}
    </div>

    <div v-for="m in messages" :key="m.id" class="mi-row" :class="{ unread: !m.readAt }" @click="pick(m)">
      <div class="mi-l1">
        <span class="mi-subject">{{ m.subject }}</span>
        <span class="mi-time">{{ timeText(m) }}</span>
      </div>
      <div class="mi-sum">{{ summaryText(m) }}</div>
      <div class="mi-l3">
        <span v-if="statusText(m)" class="mi-tag" :class="statusOf(m)">{{ statusText(m) }}</span>
        <span v-if="m.archivedAt" class="mi-tag">已归档</span>
      </div>
    </div>

    <button v-if="hasMore" class="mi-more" :disabled="loading" @click="load(false)">
      {{ loading ? '加载中…' : '加载更多' }}
    </button>
  </div>

  <ModalShell v-if="detail" title="站内信" sheet @close="detail = null">
    <template #header>
      <div>
        <div class="md-title">{{ detail.subject }}</div>
        <div class="md-meta">
          <span v-if="statusText(detail)" class="mi-tag" :class="statusOf(detail)">{{ statusText(detail) }}</span>
          <span>{{ detail.createdAt }}</span>
        </div>
      </div>
    </template>

    <div v-if="bodyHtml" class="md-body ai-md" v-html="bodyHtml"></div>
    <div v-else class="md-body md-empty">（这条消息没有正文）</div>

    <template #actions>
      <button class="md-btn" @click="reply(detail!)">回复</button>
      <button v-if="canRerun(detail!)" class="md-btn" @click="doRerun(detail!)">重跑</button>
      <button class="md-btn" @click="doArchive(detail!)">{{ detail.archivedAt ? '放回收件箱' : '归档' }}</button>
      <button class="md-btn primary" @click="detail = null">关闭</button>
    </template>
  </ModalShell>
</div>
</template>

<style scoped>
.m-page { display: flex; flex-direction: column; min-height: 100%; }
.m-page-header {
  position: relative; display: flex; align-items: center; justify-content: space-between;
  padding: 4px 16px 8px;
}
.m-page-title { font-size: 17px; font-weight: 600; }
.mi-count { font-size: 11px; color: var(--text-muted); }

.mi-seg {
  display: flex; gap: 6px; margin: 0 16px 10px;
  padding: 3px; border-radius: 10px; background: var(--surface, rgba(120, 120, 140, .1));
}
.mi-seg-item {
  flex: 1; border: none; background: none; padding: 6px 0; border-radius: 8px;
  font-size: 12px; color: var(--text-muted); cursor: pointer;
}
.mi-seg-item.on { background: var(--card, #fff); color: var(--text); font-weight: 600; }

.mi-body { flex: 1; min-height: 0; overflow-y: auto; padding: 0 16px 20px; }
.mi-empty { padding: 48px 0; text-align: center; font-size: 13px; color: var(--text-muted); }

.mi-row { padding: 12px 0; border-bottom: 1px solid var(--border); }
.mi-row:active { background: var(--hover); }
.mi-l1 { display: flex; align-items: baseline; gap: 8px; }
.mi-subject { flex: 1; min-width: 0; font-size: 14px; color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mi-row.unread .mi-subject { color: var(--text); font-weight: 600; }
.mi-time { flex: none; font-size: 10.5px; color: var(--text-muted); font-family: var(--mono, monospace); }
.mi-sum {
  margin-top: 4px; font-size: 12px; line-height: 1.6; color: var(--text-dim, #666);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.mi-l3 { margin-top: 6px; display: flex; gap: 6px; }
.mi-tag { font-size: 10px; padding: 1px 7px; border-radius: 6px; background: var(--surface, rgba(120, 120, 140, .12)); color: var(--text-muted); }
.mi-tag.failed { color: #b3245c; background: rgba(255, 77, 157, .12); }
.mi-tag.ok { color: #1a7f37; background: rgba(26, 127, 55, .12); }

.mi-more {
  display: block; margin: 16px auto 0; border: 1px solid var(--border); background: none;
  color: var(--text-muted); border-radius: 999px; padding: 6px 18px; font-size: 12px;
}

.md-title { font-size: 15px; font-weight: 650; line-height: 1.45; }
.md-meta { margin-top: 6px; display: flex; gap: 6px; align-items: center; font-size: 10.5px; color: var(--text-muted); }
/* 正文排版交给全局 .ai-md，这里只管字号与颜色 */
.md-body { word-break: break-word; font-size: 13px; line-height: 1.75; color: var(--text-dim, #444); }
.md-empty { color: var(--text-muted); }
.md-btn {
  border: 1px solid var(--border); background: none; color: var(--text-dim, #444);
  border-radius: 8px; padding: 6px 12px; font-size: 12px;
}
.md-btn.primary { border-color: var(--accent); color: var(--accent); }
</style>
