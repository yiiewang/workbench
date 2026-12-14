<script setup lang="ts">
// 消息与记录（/inbox）：同一页三个页签 —— 收件箱 / 审计日志 / 邮件记录。
// 三者是同一件事的三个面：消息是「需要你处置的」，审计是「发生过的所有事」，
// 邮件是「发出去的信」。合并成一页是因为骨架一样（筛选 + 列表 + 详情），
// 用户找「这次任务到底怎么了」时也不必再在两个页面之间切。
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageTopbar from '../components/shell/PageTopbar.vue'
import InboxPane from '../components/inbox/InboxPane.vue'
import AuditPane from '../components/audit/AuditPane.vue'
import { useInboxList } from '../composables/useInboxList'

type Tab = 'inbox' | 'logs' | 'mail'
const TABS: { key: Tab; label: string }[] = [
  { key: 'inbox', label: '收件箱' },
  { key: 'logs', label: '审计日志' },
  { key: 'mail', label: '邮件记录' },
]

const route = useRoute()
const router = useRouter()
const { counts, loading: inboxLoading, load, readAll } = useInboxList()
const auditRef = ref<InstanceType<typeof AuditPane> | null>(null)
const tab = ref<Tab>('inbox')
const exporting = ref(false)

function normalizeTab(v: unknown): Tab {
  return v === 'logs' || v === 'mail' ? v : 'inbox'
}
watch(() => route.query.tab, (v) => { tab.value = normalizeTab(v) }, { immediate: true })

function switchTab(t: Tab) {
  if (tab.value === t) return
  tab.value = t
  router.replace({ query: { ...route.query, tab: t === 'inbox' ? undefined : t } })
}

const subtitle = computed(() => {
  if (tab.value === 'inbox') {
    const unread = counts.value.unread ? `${counts.value.unread} 条未读 · ` : ''
    return `${unread}共 ${counts.value.total - counts.value.archived} 条 · 已归档 ${counts.value.archived}`
  }
  return '审计与邮件投递的只读记录 · 按组织隔离'
})

const busy = computed(() => (
  tab.value === 'inbox' ? inboxLoading.value : auditRef.value?.busy === true
))

function refresh() {
  if (tab.value === 'inbox') load(true)
  else auditRef.value?.reloadCurrent()
}

/** 导出只对审计 / 邮件有；导出期间按钮置灰，避免连点 */
async function exportCsv() {
  if (!auditRef.value) return
  exporting.value = true
  try {
    await auditRef.value.exportCsv()
  } finally {
    exporting.value = false
  }
}
</script>

<template>
<div class="rec-page">
  <PageTopbar title="收件箱" :subtitle="subtitle">
    <button class="btn" :disabled="busy" @click="refresh">{{ busy ? '加载中…' : '刷新' }}</button>
    <button v-if="tab === 'inbox'" class="btn" :disabled="!counts.unread" @click="readAll">全部已读</button>
    <button v-else class="btn btn-primary" :disabled="exporting" @click="exportCsv">
      {{ exporting ? '导出中…' : '导出 CSV' }}
    </button>
  </PageTopbar>

  <div class="rec-tabs">
    <button
      v-for="t in TABS" :key="t.key"
      class="rec-tab" :class="{ on: tab === t.key }"
      @click="switchTab(t.key)"
    >{{ t.label }}</button>
    <span class="rec-hint">站内信 · 审计 · 邮件是同一件事的三个面</span>
  </div>

  <div class="rec-body">
    <InboxPane v-if="tab === 'inbox'" />
    <AuditPane v-else ref="auditRef" :pane="tab === 'mail' ? 'mail' : 'audit'" />
  </div>
</div>
</template>

<style scoped>
.rec-page { height: 100%; display: flex; flex-direction: column; min-height: 0; }
.rec-tabs {
  flex: none; display: flex; align-items: center; gap: 4px;
  padding: 0 var(--dw-page-x); border-bottom: 1px solid var(--border);
}
.rec-tab {
  height: 34px; padding: 0 14px; border: none; background: transparent; cursor: pointer;
  font-size: 11.5px; color: var(--text-muted, #888);
  border-bottom: 2px solid transparent; margin-bottom: -1px;
}
.rec-tab:hover { color: var(--text); }
.rec-tab.on { color: var(--accent); border-bottom-color: var(--accent); font-weight: 600; }
.rec-hint { margin-left: auto; font-size: 10px; color: var(--text-muted, #888); }
.rec-body { flex: 1; min-height: 0; display: flex; flex-direction: column; }

@media (max-width: 1100px) {
  .rec-hint { display: none; }
}
</style>
