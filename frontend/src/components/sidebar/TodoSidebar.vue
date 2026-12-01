<script setup>
// Todo 侧栏（原型 08/09/10）：视图切换 + 成员日程 + 提醒 + 新建任务 CTA
import { computed, watch, onUnmounted } from 'vue'
import { tasks, todoView, viewingMember, orgMembers, syncStatus, createSignal, hiddenTags } from '../../stores/todoStore'
import { currentUser } from '../../stores/auth'
import { isOverdue } from '../../lib/todoUtils'
import { collectTags } from '../../lib/todoTags'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'

// 向 layout 的 sidebar-header 注入徽标：同步异常优先，否则显示任务总数
const header = injectSidebarHeader()
const badge = computed(() => {
  if (syncStatus.value === 'syncing') return '⏳'
  if (syncStatus.value === 'error') return '⚠️'
  return tasks.value.length ? String(tasks.value.length) : ''
})
watch(badge, (v) => { if (header) header.badge = v }, { immediate: true })
onUnmounted(() => { if (header) header.badge = '' })

const todoCount = computed(() => tasks.value.filter(t => t.status === 'todo').length)
const progressCount = computed(() => tasks.value.filter(t => t.status === 'progress').length)
const doneCount = computed(() => tasks.value.filter(t => t.status === 'done').length)
const overdueCount = computed(() => tasks.value.filter(t => t.status !== 'done' && isOverdue(t)).length)

// 标签分区（对应 iOS 日历的多日历）：按任务真实 tags 汇总，颜色与卡片 pill 同源
const tagCounts = computed(() => collectTags(tasks.value))
const filtering = computed(() => hiddenTags.value.length > 0)

/** 勾选/取消标签：取消勾选即隐藏该分类的任务（视图取数统一走 isTaskVisible） */
function toggleTag(name) {
  hiddenTags.value = hiddenTags.value.includes(name)
    ? hiddenTags.value.filter(n => n !== name)
    : [...hiddenTags.value, name]
}

function showAllTags() {
  hiddenTags.value = []
}

// 今天到期：due 恰为今天且未完成
const todayDueCount = computed(() => {
  const d = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  const today = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
  return tasks.value.filter(t => t.status !== 'done' && t.due === today).length
})

// 成员：当前用户在前，其余按成员列表；任务数只有当前账号的准确值
const members = computed(() => {
  const self = currentUser.value
  const list = orgMembers.value.map((m, i) => ({
    id: String(m.id),
    name: m.name || String(m.id),
    initial: (m.name || '?').charAt(0).toUpperCase(),
    tone: ['', 'amber', 'pink'][i % 3],
    isSelf: self ? String(m.id) === String(self.userId) : false,
  }))
  return list.sort((a, b) => Number(b.isSelf) - Number(a.isSelf))
})

function pickMember(m) {
  if (m.isSelf) {
    viewingMember.value = null
    return
  }
  viewingMember.value = viewingMember.value === m.id ? null : m.id
}

function setView(v) {
  todoView.value = v
}

function requestCreate() {
  createSignal.value++
}
</script>

<template>
  <div class="td-side">
    <div class="side-label"><span>视图</span></div>
    <div class="td-side-nav">
      <button class="td-nav-item" :class="{ active: todoView === 'quadrant' }" type="button" @click="setView('quadrant')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/>
          <rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>
        </svg>
        四象限<span class="n">{{ tasks.length }}</span>
      </button>
      <button class="td-nav-item" :class="{ active: todoView === 'board' }" type="button" @click="setView('board')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="4" width="18" height="16" rx="3"/><path d="M3 10h18M9 10v10"/>
        </svg>
        看板<span class="n">{{ tasks.length }}</span>
      </button>
      <button class="td-nav-item" :class="{ active: todoView === 'calendar' }" type="button" @click="setView('calendar')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="5" width="18" height="16" rx="2"/><path d="M8 3v4M16 3v4M3 11h18"/>
        </svg>
        日历<span class="n">{{ tasks.length }}</span>
      </button>
    </div>

    <div class="side-label"><span>成员</span><span>{{ members.length }}</span></div>
    <div class="td-side-nav">
      <button
        v-for="m in members"
        :key="m.id"
        class="td-nav-item"
        :class="{ active: m.isSelf ? !viewingMember : viewingMember === m.id }"
        type="button"
        @click="pickMember(m)"
      >
        <span class="avatar sm" :class="m.tone">{{ m.initial }}</span>
        {{ m.name }}
        <span class="n">{{ m.isSelf ? tasks.length : '只读' }}</span>
      </button>
      <div v-if="!members.length" class="td-nav-empty">仅本人</div>
    </div>

    <div class="side-label"><span>提醒</span></div>
    <div class="td-side-nav">
      <div class="td-nav-item">
        <span class="key pink"></span>今天到期<span class="n" :class="{ hot: todayDueCount > 0 }">{{ todayDueCount }}</span>
      </div>
      <div class="td-nav-item">
        <span class="key amber"></span>逾期<span class="n" :class="{ hot: overdueCount > 0 }">{{ overdueCount }}</span>
      </div>
    </div>

    <div class="side-label"><span>状态</span></div>
    <div class="td-side-nav">
      <div class="td-nav-item"><span class="key mute"></span>待办<span class="n">{{ todoCount }}</span></div>
      <div class="td-nav-item"><span class="key violet"></span>进行中<span class="n">{{ progressCount }}</span></div>
      <div class="td-nav-item"><span class="key ok"></span>已完成<span class="n">{{ doneCount }}</span></div>
    </div>

    <div class="side-label"><span>标签 · 日历</span><span v-if="filtering">{{ hiddenTags.length }} 隐藏</span></div>
    <div class="td-side-nav">
      <button v-for="t in tagCounts" :key="t.name" class="td-nav-item td-tag-item"
        :class="{ muted: hiddenTags.includes(t.name) }" type="button"
        :title="hiddenTags.includes(t.name) ? '点击显示该分类' : '点击隐藏该分类'"
        @click="toggleTag(t.name)">
        <span class="cal-check" :style="hiddenTags.includes(t.name) ? {} : { background: t.color, borderColor: t.color, boxShadow: '0 0 8px ' + t.color }"></span>{{ t.name }}<span class="n">{{ t.count }}</span>
      </button>
      <div v-if="!tagCounts.length" class="td-nav-empty">暂无标签</div>
      <button v-if="filtering" class="td-nav-item" type="button" @click="showAllTags">显示全部</button>
    </div>
  </div>
  <div class="side-foot">
    <button class="side-cta" type="button" :disabled="!!viewingMember" @click="requestCreate">＋ 新建任务</button>
  </div>
</template>
