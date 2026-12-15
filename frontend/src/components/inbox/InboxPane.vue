<script setup lang="ts">
// 收件箱面板：与同页的「审计日志 / 邮件记录」用同一套骨架——工具条筛选 + 表格 + 详情抽屉。
// 表格只回答「哪一条、什么结果、什么时候」；正文与运行证据放抽屉里（正文按 markdown 渲染）。
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useInboxList } from '../../composables/useInboxList'
import { getPipelineRun, type PipelineRun } from '../../api/pipelines'
import { renderMarkdown } from '../../lib/markdownRenderer'
import DrawerShell from '../ui/DrawerShell.vue'
import Button from '../ui/Button.vue'
import Select from '../ui/Select.vue'
import DataTable from '../ui/DataTable.vue'
import type { InboxFilter, InboxMessage } from '../../api/inbox'

const route = useRoute()
const router = useRouter()
const {
  filter, messages, counts, loading, hasMore, selected, selectedId,
  load, setFilter, select, selectById, toggleArchive, reply,
  rerun, canRerun, summaryText,
} = useInboxList()

// ---------- 列表列 ----------

function isFail(m: InboxMessage): boolean {
  return (m.subject || '').startsWith('失败')
}
/** 状态：优先后端算好的 status，历史消息退回标题前缀 */
function statusOf(m: InboxMessage): '' | 'ok' | 'failed' {
  if (m.status === 'ok' || m.status === 'failed') return m.status
  return isFail(m) ? 'failed' : ''
}
function statusClass(m: InboxMessage): string {
  const s = statusOf(m)
  return s === 'failed' ? 'err' : s === 'ok' ? 'ok' : ''
}
function statusLabel(m: InboxMessage): string {
  const s = statusOf(m)
  return s === 'failed' ? '失败' : s === 'ok' ? '成功' : '—'
}
function srcName(m: InboxMessage): string {
  if (m.source === 'job_run') return '任务'
  if (m.source === 'notify_user') return '提醒'
  return '系统'
}

const filterOptions: { key: InboxFilter; label: string }[] = [
  { key: 'all', label: '全部' },
  { key: 'unread', label: '未读' },
  { key: 'failed', label: '失败' },
  { key: 'archived', label: '已归档' },
]
function onFilterChange(v: string | number) {
  setFilter(String(v) as InboxFilter)
}

// ---------- 详情抽屉 ----------

/** 证据片段：运行类消息就地拉一次运行详情，看断在哪一步 */
const runPreview = ref<PipelineRun | null>(null)
const runLoading = ref(false)
watch(() => selected.value?.id, async () => {
  const m = selected.value
  runPreview.value = null
  if (!m || m.entityType !== 'pipeline_run' || !m.entityId) return
  runLoading.value = true
  try {
    runPreview.value = await getPipelineRun(m.entityId)
  } catch {
    runPreview.value = null // 证据取不到不影响读消息本身
  } finally {
    runLoading.value = false
  }
}, { immediate: true })

const bodyHtml = computed(() => renderMarkdown(selected.value?.body || ''))

function stepStatusText(s: string): string {
  return s === 'ok' ? '成功' : s === 'failed' ? '失败' : s === 'skipped' ? '跳过' : s === 'running' ? '运行中' : '未执行'
}

/** 落地页：运行类给「查看运行」，旧消息（/jobs?id=）给「打开任务」 */
function linkLabel(m: InboxMessage): string {
  if (!m.link) return ''
  return m.link.startsWith('/runs/') ? '查看运行 ↗' : '打开任务 ↗'
}
/** 跳转带上来源身份，目标环境据此给「返回这条消息」 */
function openLink(m: InboxMessage) {
  if (!m.link) return
  const sep = m.link.includes('?') ? '&' : '?'
  router.push(`${m.link}${sep}from=msg&m=${m.id}`)
}

// ---------- 选中 / 深链 ----------

/** 点行：标记已读 + 打开抽屉，并把 ?m= 写回 URL（可分享、刷新还原） */
function pick(m: InboxMessage) {
  select(m)
  router.replace({ query: { ...route.query, m: String(m.id) } })
}
const inboxColumns = [
  { key: 'status', label: '状态', width: '72px' },
  { key: 'subject', label: '标题', width: '220px' },
  { key: 'summary', label: '摘要' },
  { key: 'source', label: '来源', width: '96px' },
  { key: 'createdAt', label: '时间', width: '132px' },
]
function onRowClick(row: Record<string, any>) {
  pick(row as InboxMessage)
}
function statusClassRow(row: Record<string, any>) {
  return statusClass(row as InboxMessage)
}
function statusLabelRow(row: Record<string, any>) {
  return statusLabel(row as InboxMessage)
}
function summaryRow(row: Record<string, any>) {
  return summaryText(row as InboxMessage)
}
function srcNameRow(row: Record<string, any>) {
  return srcName(row as InboxMessage)
}
function closeDetail() {
  selectedId.value = 0
  router.replace({ query: { ...route.query, m: undefined } })
}

watch(() => route.query.m, (v) => {
  const id = Number(v)
  if (Number.isFinite(id) && id > 0) selectById(id)
})

onMounted(async () => {
  const f = route.query.f
  if (f === 'unread' || f === 'failed' || f === 'archived') filter.value = f as InboxFilter
  await load(true)
  const id = Number(route.query.m)
  if (Number.isFinite(id) && id > 0) selectById(id)
})
</script>

<template>
<div class="inbox-pane">
  <!-- 工具条：与审计 / 邮件记录同一套形状（筛选 + 计数） -->
  <div class="inb-filters">
    <Select class="inb-select" :model-value="filter" @update:model-value="onFilterChange">
      <option v-for="o in filterOptions" :key="o.key" :value="o.key">{{ o.label }}</option>
    </Select>
    <span class="inb-hint">点行看正文与运行证据，关掉抽屉消息仍在</span>
    <span class="spacer"></span>
    <span class="inb-count">
      {{ counts.unread ? counts.unread + ' 未读 · ' : '' }}{{ counts.total - counts.archived }} 条
    </span>
  </div>

  <DataTable
    :columns="inboxColumns"
    :rows="messages"
    row-key="id"
    clickable
    :loading="loading && !messages.length"
    :row-class="(row) => (!row.readAt ? 'unread' : '')"
    :empty-text="filter === 'archived' ? '还没有归档的消息' : filter === 'unread' ? '没有未读消息' : '收件箱是空的'"
    empty-hint="任务执行结果与提醒会写入这里"
    @row-click="onRowClick"
  >
    <template #cell-status="{ row }">
      <span class="inb-status" :class="statusClassRow(row)">{{ statusLabelRow(row) }}</span>
    </template>
    <template #cell-subject="{ row }">
      <span class="inb-subject" :title="row.subject">
        <span v-if="!row.readAt" class="inb-dot" aria-hidden="true"></span>{{ row.subject }}
      </span>
    </template>
    <template #cell-summary="{ row }">
      <span class="inb-sum" :title="summaryRow(row)">{{ summaryRow(row) || '—' }}</span>
    </template>
    <template #cell-source="{ row }">
      <span class="inb-cat">{{ srcNameRow(row) }}</span>
    </template>
    <template #cell-createdAt="{ row }">
      <span class="inb-time">{{ row.createdAt }}</span>
    </template>
  </DataTable>

  <div v-if="hasMore" class="inb-pager">
    <Button :disabled="loading" @click="load(false)">
      {{ loading ? '加载中…' : '加载更多' }}
    </Button>
  </div>

  <!-- 详情抽屉：正文 + 证据 + 动作，关掉不影响列表 -->
  <DrawerShell
    v-if="selected"
    :title="selected.subject"
    storage-key="wb-inbox-drawer-w"
    @close="closeDetail"
  >
    <div class="inb-meta">
      <span class="inb-status" :class="statusClass(selected)">{{ statusLabel(selected) }}</span>
      <span class="inb-cat">{{ srcName(selected) }}</span>
      <span>{{ selected.createdAt }}</span>
      <span v-if="selected.archivedAt" class="inb-cat arch">已归档</span>
    </div>

    <div v-if="runPreview" class="inb-evi">
      <div class="inb-evi-head">
        <span>运行证据 · #{{ runPreview.id.slice(0, 8) }}</span>
        <span class="inb-status" :class="runPreview.status === 'failed' ? 'err' : 'ok'">
          {{ runPreview.status === 'failed' ? '失败' : runPreview.status === 'running' ? '运行中' : '已完成' }}
        </span>
      </div>
      <ul class="inb-steps">
        <li v-for="s in runPreview.steps || []" :key="s.id" :class="s.status">
          <code>{{ s.id }}</code>
          <span class="st">{{ stepStatusText(s.status) }}</span>
          <span class="err">{{ s.error || '' }}</span>
        </li>
      </ul>
    </div>
    <div v-else-if="runLoading" class="inb-evi-loading">正在取运行证据…</div>

    <div v-if="bodyHtml" class="inb-body ai-md" v-html="bodyHtml"></div>
    <div v-else class="inb-body inb-body-empty">（这条消息没有正文）</div>

    <template #actions>
      <Button @click="reply(selected)">回复</Button>
      <Button v-if="canRerun(selected)" @click="rerun(selected)">重跑</Button>
      <Button v-if="selected.link" @click="openLink(selected)">{{ linkLabel(selected) }}</Button>
      <Button @click="toggleArchive(selected)">
        {{ selected.archivedAt ? '放回收件箱' : '归档' }}
      </Button>
    </template>
  </DrawerShell>
</div>
</template>

<style scoped>
/* 面板骨架与 .audit-body 对齐：工具条 + 可滚动表格卡片 + 分页行 */
.inbox-pane { flex: 1; min-height: 0; display: flex; flex-direction: column; gap: var(--sp-3); padding: var(--page-y) var(--page-x); }

.inb-filters { display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap; }
.inb-filters .spacer { flex: 1; }
.inb-select :deep(.ui-select) { height: 30px; padding: 0 var(--sp-6) 0 var(--sp-2); font-size: var(--fs-1); }
.inb-hint { font-size: var(--fs-code); color: var(--c-text-mute); }
.inb-count { font-size: var(--fs-code); color: var(--c-text-mute); }

/* 表格骨架走 DataTable，这里只补单元格内排版 */
.ui-data-row.unread .inb-subject { font-weight: var(--fw-semibold); }
.inb-subject { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inb-dot {
  display: inline-block; width: 5px; height: 5px; border-radius: 50%;
  background: var(--c-accent-text); margin-right: var(--sp-2); vertical-align: 2px;
}
.inb-sum { display: block; color: var(--c-text-dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inb-time { font-family: var(--font-mono); font-size: var(--fs-code); color: var(--c-text-dim); }

.inb-status {
  display: inline-block; padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md);
  border: 1px solid var(--c-border); font-size: var(--fs-code); color: var(--c-text-mute);
  white-space: nowrap;
}
.inb-status.ok { color: var(--c-ok); border-color: color-mix(in srgb, var(--c-ok) 35%, transparent); }
.inb-status.err { color: var(--c-err); border-color: color-mix(in srgb, var(--c-err) 35%, transparent); }
.inb-cat {
  display: inline-block; padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md); font-size: var(--fs-code);
  border: 1px solid color-mix(in srgb, var(--c-text) 14%, transparent); color: var(--c-text-dim);
  white-space: nowrap;
}
.inb-cat.arch { color: var(--c-text-mute); }

.inb-pager { flex: none; display: flex; justify-content: flex-end; }

/* ---- 抽屉内容 ---- */
.inb-meta {
  display: flex; align-items: center; gap: var(--sp-2); flex-wrap: wrap;
  font-size: var(--fs-code); color: var(--c-text-mute); padding-bottom: var(--sp-3);
  border-bottom: 1px solid var(--c-border-soft);
}
.inb-evi {
  margin-top: var(--sp-3); padding: var(--sp-2) var(--sp-3); border-radius: var(--r-lg);
  background: color-mix(in srgb, var(--c-text) 3%, transparent); border: 1px solid var(--c-border);
  max-height: 32vh; overflow-y: auto;
}
.inb-evi-head {
  display: flex; align-items: center; gap: var(--sp-2);
  font: var(--fs-code)/1.6 var(--font-mono); color: var(--c-text-mute);
}
.inb-evi-head .inb-status { margin-left: auto; }
.inb-steps { margin: var(--sp-2) 0 0; padding: 0; list-style: none; }
.inb-steps li {
  display: grid; grid-template-columns: 78px 46px minmax(0, 1fr); gap: var(--sp-2);
  padding: var(--sp-1) 0; font-size: var(--fs-1); color: var(--c-text-dim);
}
.inb-steps li + li { border-top: 1px dashed var(--c-border-soft); }
.inb-steps code { font-family: var(--font-mono); color: var(--c-text); }
.inb-steps .st { color: var(--c-text-mute); }
.inb-steps li.ok .st { color: var(--c-ok); }
.inb-steps li.failed .st { color: var(--c-accent-hot); }
.inb-steps .err { color: var(--c-accent-hot); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inb-evi-loading { margin-top: var(--sp-3); font-size: var(--fs-code); color: var(--c-text-mute); }
.inb-body { margin-top: var(--sp-4); font-size: var(--fs-2); line-height: 1.85; color: var(--c-text-dim); word-break: break-word; }
.inb-body :deep(ul), .inb-body :deep(ol) { margin: var(--sp-2) 0; padding-left: var(--sp-5); }
.inb-body :deep(li) { margin: var(--sp-1) 0; }
.inb-body :deep(p) { margin: 0 0 var(--sp-2); }
.inb-body :deep(p:last-child) { margin-bottom: 0; }
.inb-body :deep(a) { color: var(--c-accent-alt); word-break: break-all; }
.inb-body-empty { color: var(--c-text-mute); }
</style>
