<script setup lang="ts">
// 消息与记录侧栏：收件箱页签给「读/归档」的语义说明与计数；审计 / 邮件页签复用审计侧栏。
// 筛选在页面工具条里（与审计、邮件记录同一套布局），侧栏只做解释。
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useInboxList } from '../../composables/useInboxList'
import AuditSidebar from './AuditSidebar.vue'

const route = useRoute()
const { counts } = useInboxList()

const onInboxTab = computed(() => {
  const t = route.query.tab
  return t !== 'logs' && t !== 'mail'
})
</script>

<template>
  <div class="inbox-sidebar">
    <template v-if="onInboxTab">
      <div class="inb-nums">
        <div class="n"><b>{{ counts.total - counts.archived }}</b><span>收件箱</span></div>
        <div class="n"><b>{{ counts.unread }}</b><span>未读</span></div>
        <div class="n"><b>{{ counts.failed }}</b><span>失败</span></div>
        <div class="n"><b>{{ counts.archived }}</b><span>已归档</span></div>
      </div>

      <div class="inb-section">收件箱</div>
      <ul class="inb-list">
        <li>点行即已读，归档才是「处理完」</li>
        <li>已读不会消失，可随时回看</li>
        <li>任务类消息可就地重跑</li>
        <li>正文与运行证据在右侧抽屉里</li>
        <li>未归档留 200 条，归档留 2000 条</li>
      </ul>
    </template>

    <AuditSidebar v-else />
  </div>
</template>

<style scoped>
.inbox-sidebar { padding: var(--sp-3); display: flex; flex-direction: column; gap: var(--sp-2); }
.inb-nums { display: grid; grid-template-columns: 1fr 1fr; gap: var(--sp-2); }
.inb-nums .n {
  display: flex; flex-direction: column; gap: var(--sp-1); padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-lg); background: var(--c-bg-hover); border: 1px solid var(--c-border);
}
.inb-nums b { font-size: var(--fs-4); font-weight: var(--fw-semibold); color: var(--c-text); font-family: var(--font-mono); }
.inb-nums span { font-size: var(--fs-code); color: var(--c-text-dim); }
.inb-section {
  margin-top: var(--sp-1); padding-top: var(--sp-2); border-top: 1px solid var(--c-border);
  font-size: var(--fs-code); letter-spacing: .1em; text-transform: uppercase; color: var(--c-text-dim);
}
.inb-list { margin: 0; padding-left: var(--sp-4); font-size: var(--fs-code); line-height: 1.9; color: var(--c-text-dim); }
</style>
