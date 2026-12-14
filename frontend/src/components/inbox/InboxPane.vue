<script setup lang="ts">
// 收件箱面板：与同页的「审计日志 / 邮件记录」用同一套骨架——工具条筛选 + 表格 + 详情抽屉。
// 表格只回答「哪一条、什么结果、什么时候」；正文与运行证据放抽屉里（正文按 markdown 渲染）。
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useInboxList } from '../../composables/useInboxList'
import { getPipelineRun, type PipelineRun } from '../../api/pipelines'
import { renderMarkdown } from '../../lib/markdownRenderer'
import DrawerShell from '../ui/DrawerShell.vue'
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
function onFilterChange(e: Event) {
  const v = (e.target as HTMLSelectElement).value as InboxFilter
  setFilter(v)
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
    <select class="form-input inb-select" :value="filter" @change="onFilterChange">
      <option v-for="o in filterOptions" :key="o.key" :value="o.key">{{ o.label }}</option>
    </select>
    <span class="inb-hint">点行看正文与运行证据，关掉抽屉消息仍在</span>
    <span class="spacer"></span>
    <span class="inb-count">
      {{ counts.unread ? counts.unread + ' 未读 · ' : '' }}{{ counts.total - counts.archived }} 条
    </span>
  </div>

  <div class="data-card">
    <table class="data-table">
      <thead>
        <tr>
          <th class="c-state">状态</th>
          <th class="c-subject">标题</th>
          <th>摘要</th>
          <th class="c-src">来源</th>
          <th class="c-time">时间</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="m in messages" :key="m.id"
          class="data-row" :class="{ unread: !m.readAt }"
          @click="pick(m)"
        >
          <td>
            <span class="inb-status" :class="statusClass(m)">{{ statusLabel(m) }}</span>
          </td>
          <td class="c-subject" :title="m.subject">
            <span v-if="!m.readAt" class="inb-dot" aria-hidden="true"></span>{{ m.subject }}
          </td>
          <td class="inb-sum" :title="summaryText(m)">{{ summaryText(m) || '—' }}</td>
          <td><span class="inb-cat">{{ srcName(m) }}</span></td>
          <td class="inb-time">{{ m.createdAt }}</td>
        </tr>
        <tr v-if="!messages.length && !loading">
          <td colspan="5" class="data-empty">
            {{ filter === 'archived' ? '还没有归档的消息' : filter === 'unread' ? '没有未读消息' : '收件箱是空的' }}
            <br /><span>任务执行结果与提醒会写入这里</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <div v-if="hasMore" class="inb-pager">
    <button class="btn" type="button" :disabled="loading" @click="load(false)">
      {{ loading ? '加载中…' : '加载更多' }}
    </button>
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
      <button class="btn" @click="reply(selected)">回复</button>
      <button v-if="canRerun(selected)" class="btn" @click="rerun(selected)">重跑</button>
      <button v-if="selected.link" class="btn" @click="openLink(selected)">{{ linkLabel(selected) }}</button>
      <button class="btn" @click="toggleArchive(selected)">
        {{ selected.archivedAt ? '放回收件箱' : '归档' }}
      </button>
    </template>
  </DrawerShell>
</div>
</template>

<style scoped>
/* 面板骨架与 .audit-body 对齐：工具条 + 可滚动表格卡片 + 分页行 */
.inbox-pane { flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 14px; padding: var(--dw-page-y) var(--dw-page-x); }

.inb-filters { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.inb-filters .spacer { flex: 1; }
.inb-select { height: 30px; padding: 0 9px; font-size: 11px; }
.inb-hint { font-size: 10.5px; color: var(--dw-mute); }
.inb-count { font-size: 10px; color: var(--dw-mute); }

/* 骨架（卡片 / 表头 / 行 hover）走全局 .data-card / .data-table，这里只定列宽 */
.data-table .c-state { width: 72px; }
.data-table .c-subject { width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.data-table .c-src { width: 96px; }
.data-table .c-time { width: 132px; }
.data-row.unread .c-subject { font-weight: 650; }
.inb-dot {
  display: inline-block; width: 5px; height: 5px; border-radius: 50%;
  background: var(--dw-accent-text, #7c5cff); margin-right: 6px; vertical-align: 2px;
}
.inb-sum { color: var(--dw-dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inb-time { font-family: var(--dw-mono); font-size: 10px; color: var(--dw-dim); }

.inb-status {
  display: inline-block; padding: 1px 7px; border-radius: 8px;
  border: 1px solid var(--dw-line); font-size: 9.5px; color: var(--dw-mute);
  white-space: nowrap;
}
.inb-status.ok { color: var(--dw-ok); border-color: rgba(52, 211, 153, .35); }
.inb-status.err { color: var(--dw-p); border-color: rgba(255, 77, 157, .35); }
.inb-cat {
  display: inline-block; padding: 1px 7px; border-radius: 8px; font-size: 9.5px;
  border: 1px solid rgba(var(--dw-w), .14); color: var(--dw-dim);
  white-space: nowrap;
}
.inb-cat.arch { color: var(--dw-mute); }

.inb-pager { flex: none; display: flex; justify-content: flex-end; }

/* ---- 抽屉内容 ---- */
.inb-meta {
  display: flex; align-items: center; gap: 8px; flex-wrap: wrap;
  font-size: 10.5px; color: var(--dw-mute); padding-bottom: 12px;
  border-bottom: 1px solid var(--dw-line-soft);
}
.inb-evi {
  margin-top: 14px; padding: 10px 12px; border-radius: 10px;
  background: rgba(var(--dw-w), .03); border: 1px solid var(--dw-line);
  max-height: 32vh; overflow-y: auto;
}
.inb-evi-head {
  display: flex; align-items: center; gap: 8px;
  font: 10.5px/1.6 var(--dw-mono); color: var(--dw-mute);
}
.inb-evi-head .inb-status { margin-left: auto; }
.inb-steps { margin: 8px 0 0; padding: 0; list-style: none; }
.inb-steps li {
  display: grid; grid-template-columns: 78px 46px minmax(0, 1fr); gap: 10px;
  padding: 5px 0; font-size: 11px; color: var(--dw-dim);
}
.inb-steps li + li { border-top: 1px dashed var(--dw-line-soft); }
.inb-steps code { font-family: var(--dw-mono); color: var(--dw-text); }
.inb-steps .st { color: var(--dw-mute); }
.inb-steps li.ok .st { color: var(--dw-ok); }
.inb-steps li.failed .st { color: var(--dw-p); }
.inb-steps .err { color: var(--dw-p); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.inb-evi-loading { margin-top: 14px; font-size: 10.5px; color: var(--dw-mute); }
.inb-body { margin-top: 16px; font-size: 12.5px; line-height: 1.85; color: var(--dw-dim); word-break: break-word; }
.inb-body :deep(ul), .inb-body :deep(ol) { margin: 6px 0; padding-left: 20px; }
.inb-body :deep(li) { margin: 3px 0; }
.inb-body :deep(p) { margin: 0 0 8px; }
.inb-body :deep(p:last-child) { margin-bottom: 0; }
.inb-body :deep(a) { color: var(--dw-c, #7c5cff); word-break: break-all; }
.inb-body-empty { color: var(--dw-mute); }
</style>
