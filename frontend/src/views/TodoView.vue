<script>
import { ref, computed, watch, nextTick, reactive, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { setupTodoApp } from '../composables/useTodoApp'
import { getTaskDetail } from '../api/tasks'
import { CAL_WEEKDAYS } from '../composables/todo/calendar'
import { createSignal } from '../stores/todoStore'
import MarkdownEditor from '../components/todo/MarkdownEditor.vue'
import FilePickerModal from '../components/modal/FilePickerModal.vue'
import TaskConflictCard from '../components/todo/TaskConflictCard.vue'
import PageTopbar from '../components/shell/PageTopbar.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import { collectTags, tagOfTask, tagsOfTask } from '../lib/todoTags'
import { REPEAT_OPTIONS } from '../lib/repeat'

// 进度档位：0/25/50/75/100 五档，对应业务状态
const progressOptions = [
  { value: 0 },
  { value: 25 },
  { value: 50 },
  { value: 75 },
  { value: 100 }
]
const progressLabelMap = { 0: '未开始', 25: '刚启动', 50: '进行中', 75: '接近完成', 100: '已完成' }
function progressLabel(p) {
  return progressLabelMap[p] || ''
}

export default {
  components: { MarkdownEditor, FilePickerModal, TaskConflictCard, PageTopbar, ModalShell },
  setup() {
    const todoApp = setupTodoApp()
    const route = useRoute()
    const router = useRouter()

    // 弹窗快捷键：ESC / 遮罩点击由 ModalShell 统一处理，这里只补 Ctrl/Cmd+S 保存
    function onDialogKeydown(e) {
      if (!todoApp.showModal.value) return
      if ((e.ctrlKey || e.metaKey) && e.key === 's') {
        e.preventDefault()
        if (todoApp.isCreating.value) todoApp.confirmCreate()
        else todoApp.quickSaveEdit()
      }
    }
    onMounted(() => window.addEventListener('keydown', onDialogKeydown))
    onUnmounted(() => window.removeEventListener('keydown', onDialogKeydown))

    // 任务定位：从文件浏览"关联任务"/AI 提炼记录跳转过来（/todo?task=xxx），
    // 等任务列表加载出目标后自动打开编辑弹窗，并清掉 query（防刷新重复弹）。
    // 注意：不能在成功后停掉 watcher——TodoView 被 KeepAlive 缓存，setup 不会重新执行，
    // 停掉后二次跳转（同一任务或另一任务）将无法再定位。
    let locatedBack = false // 本次弹窗是外部定位打开的：关闭后回跳来源页
    watch(
      () => [route.query.task, todoApp.tasks.value],
      ([qid, list]) => {
        if (!qid || !Array.isArray(list) || !list.length) return
        const target = list.find(t => String(t.id) === String(qid))
        if (!target) return
        todoApp.editTask(target)
        locatedBack = true
        router.replace({ query: { ...route.query, task: undefined } })
      },
      { immediate: true },
    )

    // 定位打开的编辑弹窗关闭后，自动回到来源页（文档浏览等）
    watch(() => todoApp.showModal.value, (show, prev) => {
      if (!show && prev && locatedBack) {
        locatedBack = false
        if (window.history.length > 1) router.back()
      }
    })

    // 侧栏「＋ 新建任务」：侧栏没有编辑器上下文，通过 store 计数触发
    watch(createSignal, () => { todoApp.createTask() })

    // ---- 原型顶栏 / 摘要 / 象限 的展示辅助 ----
    const viewTitle = computed(() => ({
      quadrant: 'Todo 四象限',
      board: 'Todo 看板',
      calendar: 'Todo 日历',
    }[todoApp.activeTab.value] || 'Todo'))

    // 日历视图的范围文案由日历域给出（周/月/列表各自取标题），其余视图显示任务总数
    const crumbText = computed(() => {
      if (todoApp.activeTab.value === 'calendar') return todoApp.calRangeTitle.value
      return `本周 · ${todoApp.tasks.value.length} 项任务`
    })

    // 环形进度：r=34 → 周长 213.6
    const ringOffset = computed(() => 213.6 * (1 - (todoApp.donePercent.value || 0) / 100))

    function priorityPill(p) {
      return p === 'high' ? 'hot' : ''
    }

    function dueText(task) {
      if (todoApp.isOverdue(task) && task.status !== 'done') return `逾期 ${todoApp.overdueDays(task)} 天`
      if (!task.due) return '未排期'
      const d = new Date()
      const pad = (n) => String(n).padStart(2, '0')
      const today = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
      if (task.due === today) return '今天'
      return todoApp.formatDateShort(task.due)
    }

    function assigneeInitial(task) {
      const name = todoApp.memberName(task.assignee)
      return name ? name.charAt(0).toUpperCase() : ''
    }

    // ---- 编辑弹窗（原型 .task-dialog）----
    const statusTextMap = { todo: '待办', progress: '进行中', done: '已完成' }
    function statusText(s) { return statusTextMap[s] || '待办' }
    const dlgSub = computed(() => {
      const count = (todoApp.editingTask.value.files || []).length
      const parts = [todoApp.isCreating.value ? '新建任务 · 自动保存草稿' : 'Markdown 描述 · 自动保存草稿']
      if (count) parts.push(`关联 ${count} 个文件`)
      return parts.join(' · ')
    })
    // 原型将计划/截止拆成两个日期框，仍复用编辑域的区间解析逻辑；
    // 日期必填，清空一侧时用另一侧补齐，避免保存校验失败。
    function onDatePart(index, value) {
      const range = [...(todoApp.editingDateRange.value || [])]
      while (range.length < 2) range.push(range[0] || '')
      range[index] = value || ''
      if (!range[0]) range[0] = range[1]
      if (!range[1]) range[1] = range[0]
      todoApp.editingDateRange.value = range
      todoApp.onEditingDateRangeChange(range)
    }

    // 象限内的 ＋：按象限预设优先级（重要=高）
    function createInQuadrant(key) {
      const priority = key === 'q1' || key === 'q2' ? 'high' : key === 'q3' ? 'medium' : 'low'
      todoApp.createTask('todo', priority)
    }

    // 看板列头 ＋：直接在对应状态列新建
    function createInStatus(status) {
      todoApp.createTask(status)
    }

    // ---- 日历视图切换（日/周/月/列表共用一套 ‹ › / 今天按钮）----
    const calTodayLabel = computed(() => ({
      day: '今天', week: '本周', month: '本月', list: '今天',
    }[todoApp.calView.value] || '今天'))
    function calPrev() {
      const v = todoApp.calView.value
      if (v === 'day') todoApp.changeDay(-1)
      else if (v === 'month') todoApp.changeMonth(-1)
      else todoApp.changeWeek(-1)
    }
    function calNext() {
      const v = todoApp.calView.value
      if (v === 'day') todoApp.changeDay(1)
      else if (v === 'month') todoApp.changeMonth(1)
      else todoApp.changeWeek(1)
    }
    function calToday() {
      const v = todoApp.calView.value
      if (v === 'day') todoApp.goToToday()
      else if (v === 'month') todoApp.goToThisMonth()
      else todoApp.goToThisWeek()
    }
    // ---- 日历滑动切换：横向拖拽 → 上/下一个（日/周/月；列表不参与）----
    const swipe = reactive({ active: false, x: 0, y: 0 })
    const swipeDx = ref(0)
    /** 拖动中的方向提示（类似浏览器侧滑返回的箭头） */
    const swipeHint = computed(() => {
      if (!swipe.active) return null
      const dx = swipeDx.value
      if (Math.abs(dx) < 12) return null
      return {
        dir: dx > 0 ? 'prev' : 'next',
        opacity: Math.min(1, Math.abs(dx) / 120),
      }
    })
    function onSwipeStart(e) {
      if (todoApp.calView.value === 'list') return
      if (e.pointerType === 'mouse' && e.button !== 0) return
      // 任务条/卡片/按钮上的拖拽不参与视图切换
      if (e.target.closest?.('[draggable="true"], .td-mbar, .td-mtask, .td-mmore, .td-dev, .g-bar, button, a')) return
      // 阻止按下时的默认行为：避免拖动过程中把文字/任务标题选中
      e.preventDefault?.()
      swipe.active = true
      swipe.x = e.clientX
      swipe.y = e.clientY
      swipeDx.value = 0
    }
    function onSwipeMove(e) {
      if (!swipe.active) return
      const dx = e.clientX - swipe.x
      const dy = e.clientY - swipe.y
      // 纵向意图更强时不做横向提示，交给滚动
      if (Math.abs(dy) > Math.abs(dx) * 1.2) return
      swipeDx.value = dx
    }
    function onSwipeEnd(e) {
      if (!swipe.active) return
      swipe.active = false
      const dx = e.clientX - swipe.x
      const dy = e.clientY - swipe.y
      swipeDx.value = 0
      // 阈值 60px，且必须是横向主导的手势，避免和纵向滚动/轻点冲突
      if (Math.abs(dx) < 60 || Math.abs(dx) < Math.abs(dy) * 1.5) return
      if (dx < 0) calNext()
      else calPrev()
    }
    function onSwipeCancel() {
      swipe.active = false
      swipeDx.value = 0
    }

    // 日视图时间轴默认滚到 07:00（24 行 × 34px）
    const dayScrollRef = ref(null)
    watch(() => todoApp.calView.value, (v) => {
      if (v === 'day') nextTick(() => { if (dayScrollRef.value) dayScrollRef.value.scrollTop = 7 * 34 })
    })

    // ---- 看板列：已完成默认只显示最新 4 条，底部虚线卡展开全部 ----
    const doneExpanded = ref(false)
    function boardColumnTasks(key) {
      const list = todoApp.getTasksByStatus(key)
      return key === 'done' && !doneExpanded.value ? list.slice(0, 4) : list
    }
    /** 卡片底栏右侧附加信息（原型 09 的 #标签/子项/逾期 位）：逾期 > 附件数 > 进度 */
    function boardMetaRight(task) {
      if (todoApp.isOverdue(task)) return `逾期 ${todoApp.overdueDays(task)} 天`
      const files = (task.files || []).length
      if (files) return `${files} 个附件`
      return task.progress ? `${task.progress}%` : ''
    }

    // ---- 标签（日历分类）：卡片 pill 与编辑弹窗共用 ----
    function taskTag(task) {
      return tagOfTask(task)
    }
    /** 编辑弹窗标签输入：单标签语义（任务数组首项），留空即清除 */
    const tagDraft = computed({
      get: () => (todoApp.editingTask.value.tags || [])[0] || '',
      set: (v) => {
        const name = String(v || '').trim()
        todoApp.editingTask.value.tags = name ? [name] : []
      },
    })
    /** 已有标签候选（datalist） */
    const tagOptions = computed(() => collectTags(todoApp.tasks.value).map(t => t.name))

    // 日视图长事件块的「备注全文」展开：列表只带 contentPreview，展开时按需拉详情
    const noteExpanded = reactive(new Set())
    const noteContent = reactive({})
    async function toggleNote(task) {
      const id = String(task.id)
      if (noteExpanded.has(id)) {
        noteExpanded.delete(id)
        return
      }
      noteExpanded.add(id)
      if (noteContent[id] == null) {
        noteContent[id] = ''
        try {
          const data = await getTaskDetail(task.id)
          noteContent[id] = data?.task?.content || ''
        } catch {
          noteContent[id] = '加载失败'
        }
      }
    }

    // ---- 多重提醒：相对计划开始时刻的提前量（0 = 准时）----
    const REMINDER_PRESETS = [
      { minutes: 0, label: '准时' },
      { minutes: 15, label: '提前 15 分钟' },
      { minutes: 60, label: '提前 1 小时' },
      { minutes: 1440, label: '提前 1 天' },
    ]
    function toggleReminder(minutes) {
      const cur = [...(todoApp.editingTask.value.reminders || [])]
      const i = cur.indexOf(minutes)
      if (i >= 0) cur.splice(i, 1)
      else cur.push(minutes)
      todoApp.editingTask.value.reminders = cur.sort((a, b) => a - b)
    }

    // ---- 重复规则：只存规则，日历按视图展开虚拟实例 ----
    const repeatFreq = computed({
      get: () => todoApp.editingTask.value.repeat?.freq || '',
      set: (freq) => {
        todoApp.editingTask.value.repeat = freq ? { freq, interval: 1 } : null
      },
    })

    // ---- 键盘左右键切换日历（日/周/月；列表不参与）----
    function onCalendarKeydown(e) {
      if (todoApp.activeTab.value !== 'calendar') return
      if (!route.path.startsWith('/todo')) return
      if (todoApp.showModal.value) return
      if (todoApp.calView.value === 'list') return
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
      const t = e.target
      if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
      e.preventDefault()
      if (e.key === 'ArrowLeft') calPrev()
      else calNext()
    }
    onMounted(() => window.addEventListener('keydown', onCalendarKeydown))
    onUnmounted(() => window.removeEventListener('keydown', onCalendarKeydown))

    // 月视图跨周条带：同一条任务在每周各是一段，悬浮时按 key 联动高亮所有段
    const hoverBarKey = ref('')

    // 月视图格子固定高度：直接量每格 chips 区的实际高度来算能放几个，
    // 不再用「行高 - 固定偏移」估算（换算偏差会让空的格子仍报 more、或显示数与实际不符）
    const monthWeeksRef = ref(null)
    /** 每周格子的 chip 容量（按行索引，同一周各格相同） */
    const weekCaps = ref([])
    let monthRO = null
    function refreshWeekCaps() {
      const el = monthWeeksRef.value
      if (!el) return
      const caps = []
      el.querySelectorAll('.td-mweek').forEach(row => {
        const box = row.querySelector('.td-mchips')
        // n 个 chip 需要 n*16 + (n-1)*3 的高度
        caps.push(box ? Math.max(0, Math.floor((box.clientHeight + 3) / 19)) : 0)
      })
      weekCaps.value = caps
    }
    onMounted(() => {
      nextTick(refreshWeekCaps)
      monthRO = new ResizeObserver(refreshWeekCaps)
      if (monthWeeksRef.value) monthRO.observe(monthWeeksRef.value)
    })
    onUnmounted(() => { if (monthRO) monthRO.disconnect() })
    watch(
      () => [todoApp.calView.value, todoApp.monthWeeks.value],
      () => nextTick(refreshWeekCaps),
    )

    function monthChipCap(wi) {
      const cap = weekCaps.value[wi]
      return cap == null ? 2 : cap
    }
    /** 折叠数 = 放不下的 chip + 被折叠条带覆盖该日的数量 */
    function monthMoreCount(wi, day) {
      return Math.max(0, day.chips.length - monthChipCap(wi)) + (day.hiddenBars || 0)
    }

    // 月视图「+N more」：点击展开当日全部任务（含被折叠的跨天条带）浮层
    const dayPopover = ref(null)
    function openDayPopover(e, week, day, idx) {
      const items = []
      for (const b of week.allBars) {
        if (b.startIdx <= idx && b.endIdx >= idx) items.push(b.task)
      }
      items.push(...day.chips)
      const rect = (e.currentTarget || e.target).getBoundingClientRect()
      dayPopover.value = {
        label: `${Number(day.dateStr.slice(5, 7))} 月 ${day.day} 日 · ${items.length} 项`,
        items,
        left: Math.max(8, Math.min(rect.left, window.innerWidth - 288)),
        top: Math.min(rect.bottom + 6, window.innerHeight - 340),
      }
    }
    function closeDayPopover() {
      dayPopover.value = null
    }

    return {
      ...todoApp, progressOptions, progressLabel, CAL_WEEKDAYS,
      viewTitle, crumbText, ringOffset, priorityPill, dueText, assigneeInitial,
      createInQuadrant, createInStatus, statusText, dlgSub, onDatePart,
      calTodayLabel, calPrev, calNext, calToday, dayScrollRef,
      taskTag, tagsOfTask, tagDraft, tagOptions,
      doneExpanded, boardColumnTasks, boardMetaRight,
      noteExpanded, noteContent, toggleNote,
      REMINDER_PRESETS, toggleReminder, REPEAT_OPTIONS, repeatFreq,
      dayPopover, openDayPopover, closeDayPopover,
      monthWeeksRef, monthChipCap, monthMoreCount, hoverBarKey,
      onSwipeStart, onSwipeMove, onSwipeEnd, onSwipeCancel, swipeHint,
    }
  }
}
</script>

<template>
    <div id="todo-app" v-cloak>
        <!-- Main Panel: topbar + summary + conflict + content -->
        <div class="main-panel">
            <!-- 顶栏（原型 topbar）：标题 / 范围 / 数据操作 / 视图分段 / 新建 -->
            <PageTopbar :title="viewTitle" :subtitle="crumbText">
                <template v-if="!viewingMember">
                    <button class="icon-btn" title="导入 JSON" @click="importJSON">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M12 16V4M7 9l5-5 5 5"/><path d="M4 20h16"/>
                        </svg>
                    </button>
                    <button class="icon-btn" title="清空我的任务" @click="clearAll">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M4 7h16M9 7V5h6v2M6 7l1 13h10l1-13"/><path d="M10 11v6M14 11v6"/>
                        </svg>
                    </button>
                    <button class="icon-btn" title="导出 / 保存" @click="saveToFile">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M12 3v12M7 10l5 5 5-5"/><path d="M5 21h14"/>
                        </svg>
                    </button>
                </template>
                <div class="td-seg">
                    <button type="button" :class="{ on: activeTab === 'quadrant' }" @click="switchTab('quadrant')">四象限</button>
                    <button type="button" :class="{ on: activeTab === 'board' }" @click="switchTab('board')">看板</button>
                    <button type="button" :class="{ on: activeTab === 'calendar' }" @click="switchTab('calendar')">日历</button>
                </div>
                <button class="btn btn-primary" :disabled="!!viewingMember" @click="createTask()">＋ 新建任务</button>
            </PageTopbar>

            <!-- 只读模式提示条 -->
            <div class="readonly-banner" v-if="viewingMember">
                <span class="lock-icon">🔒</span>
                <span>正在查看 <strong>{{ memberName(viewingMember) }}</strong> 的日程</span>
                <span class="readonly-tag">只读</span>
                <button class="btn-return" @click="viewingMember = null">✕ 返回</button>
            </div>

            <!-- 进度摘要（原型 summary）：环形完成率 + 状态计数 + 完成度条 -->
            <div class="td-summary" v-if="tasks.length > 0 && activeTab !== 'calendar'">
                <div class="ring">
                    <svg viewBox="0 0 84 84">
                        <defs>
                            <linearGradient id="tdRingGrad" x1="0" y1="0" x2="1" y2="1">
                                <stop offset="0%" stop-color="var(--dw-v)"/><stop offset="100%" stop-color="var(--dw-c)"/>
                            </linearGradient>
                        </defs>
                        <circle class="ring-bg" cx="42" cy="42" r="34" />
                        <circle class="ring-fg" cx="42" cy="42" r="34" :stroke-dashoffset="ringOffset" />
                    </svg>
                    <div class="num"><b>{{ donePercent }}%</b><span>DONE</span></div>
                </div>
                <div class="metrics">
                    <div class="metric"><span class="key" style="background:var(--dw-y)"></span>进行中 <b>{{ countByStatus('progress') }}</b></div>
                    <div class="metric"><span class="key" style="background:#8f93a8"></span>待办 <b>{{ countByStatus('todo') }}</b></div>
                    <div class="metric"><span class="key" style="background:var(--dw-ok)"></span>已完成 <b>{{ countByStatus('done') }}</b></div>
                    <div class="metric"><span class="key" style="background:var(--dw-p)"></span>逾期 <b>{{ overdueCount }}</b></div>
                </div>
                <div class="sum-progress">
                    <div class="lbl">
                        <span>完成 {{ countByStatus('done') }} / {{ tasks.length }}</span><b>{{ donePercent }}%</b>
                    </div>
                    <div class="track"><i :style="{ width: donePercent + '%' }"></i></div>
                </div>
            </div>

            <!-- Board Tab -->
            <div class="tab-content" v-show="activeTab === 'board'">
                <!-- 看板（原型 09）：三列泳道 + 卡片 + 拖拽改状态 -->
                <div class="td-board">
                    <div
                        class="td-col"
                        v-for="col in columns"
                        :key="col.key"
                        @dragover.prevent
                        @drop="onBoardDrop($event, col.key)"
                    >
                        <div class="col-head">
                            <span class="dot2" :class="'dot-' + col.key"></span>
                            <span class="t">{{ col.label }}</span>
                            <span class="count">{{ getTasksByStatus(col.key).length }}</span>
                            <span class="spacer"></span>
                            <button
                                class="q-add"
                                type="button"
                                title="新建任务"
                                :disabled="!!viewingMember"
                                @click="createInStatus(col.key)"
                            >＋</button>
                        </div>
                            <div class="col-body">
                                <div v-if="!getTasksByStatus(col.key).length" class="col-empty">暂无任务</div>
                                <div
                                    v-for="task in boardColumnTasks(col.key)"
                                    :key="task.id"
                                    class="td-card"
                                    :class="{
                                        running: task.status === 'progress',
                                        done: task.status === 'done',
                                        overdue: isOverdue(task) && task.status !== 'done',
                                    }"
                                    :draggable="!viewingMember"
                                    @dragstart="onDragStart($event, task)"
                                    @click="!viewingMember && editTask(task)"
                                >
                                    <div class="nm">{{ task.title }}</div>
                                    <!-- 元信息：已完成为「✓ 已完成 + 时间」，其余为「优先级 + 标签 + 时间」 -->
                                    <div class="meta">
                                        <template v-if="task.status === 'done'">
                                            <span class="pill ok">✓ 已完成</span>
                                        </template>
                                        <template v-else>
                                            <span class="pill" :class="priorityPill(task.priority)">{{ priorityLabel(task.priority) }}</span>
                                            <span v-if="taskTag(task)" class="pill cool"><span class="dot" :style="{ background: taskTag(task).color }"></span>{{ taskTag(task).name }}</span>
                                        </template>
                                        <span class="date">{{ dueText(task) }}</span>
                                    </div>
                                    <!-- 卡片底栏：责任人 + 右侧附加信息（附件数 / 逾期天数 / 进度） -->
                                    <div v-if="task.status !== 'done'" class="foot">
                                        <span v-if="assigneeInitial(task)" class="avatar sm">{{ assigneeInitial(task) }}</span>
                                        <span v-if="assigneeInitial(task)" class="tag">{{ memberName(task.assignee) }}</span>
                                        <span class="spacer"></span>
                                        <span class="tag">{{ boardMetaRight(task) }}</span>
                                    </div>
                                    <div v-if="task.status === 'progress' && task.progress" class="track">
                                        <i :style="{ width: (task.progress || 0) + '%' }"></i>
                                    </div>
                                </div>
                                <div v-if="col.key !== 'done' && !viewingMember" class="td-card ghost" @click="createInStatus(col.key)">＋ 添加任务</div>
                                <div v-else-if="col.key === 'done' && getTasksByStatus('done').length > 4"
                                    class="td-card ghost" @click="doneExpanded = !doneExpanded">
                                    {{ doneExpanded ? '收起' : '查看全部 ' + getTasksByStatus('done').length + ' 项 →' }}
                                </div>
                            </div>
                    </div>
                </div>
            </div>

            <!-- Quadrant Tab: 四象限视图（默认） -->
            <div class="tab-content" v-show="activeTab === 'quadrant'">
                <div class="td-quad">
                    <div v-for="q in quadrantTasks" :key="q.key" class="td-q-cell" :class="q.key">
                        <div class="q-head">
                            <span class="dot2" :class="'dot-' + q.key"></span>
                            <span class="t">{{ q.icon }} {{ q.label }}</span>
                            <span class="c">{{ q.items.length }}</span>
                            <span class="spacer"></span>
                            <button
                                class="q-add"
                                type="button"
                                title="新建任务"
                                :disabled="!!viewingMember"
                                @click="createInQuadrant(q.key)"
                            >＋</button>
                        </div>
                        <div class="q-body">
                            <div
                                v-for="task in q.items"
                                :key="task.id"
                                class="q-task"
                                @click="!viewingMember && editTask(task)"
                            >
                                <span
                                    class="cb"
                                    :class="{ done: task.status === 'done' }"
                                    @click.stop="!viewingMember && toggleTaskDone(task)"
                                ></span>
                                <div class="q-main">
                                    <div class="n">{{ task.title }}</div>
                                    <div class="m">
                                        <span class="pill" :class="priorityPill(task.priority)">{{ priorityLabel(task.priority) }}</span>
                                        <span v-if="taskTag(task)" class="pill"><span class="dot" :style="{ background: taskTag(task).color }"></span>{{ taskTag(task).name }}</span>
                                        <span>{{ dueText(task) }}</span>
                                        <template v-if="assigneeInitial(task)">
                                            <span>·</span>
                                            <span class="avatar sm">{{ assigneeInitial(task) }}</span>
                                        </template>
                                    </div>
                                </div>
                            </div>
                            <div v-if="!q.items.length" class="q-empty">拖动任务可调整优先级与象限</div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Calendar Tab：周甘特 / 月 / 列表（原型 10 / 10b / 10c） -->
            <div class="tab-content" v-show="activeTab === 'calendar'">
                <div class="calendar-header">
                    <div class="cal-title-wrap">
                        <h2>{{ calRangeTitle }}</h2>
                        <div class="sub" v-if="calView === 'day'">{{ dayTasks.length }} 项安排 · {{ dayAllDay.length }} 项全天 · 点击任务可编辑</div>
                        <div class="sub" v-else-if="calView === 'week'">本周 {{ ganttTaskCount }} 项任务 · {{ overdueCount }} 项逾期 · 拖拽任务条可调整日期</div>
                        <div class="sub" v-else-if="calView === 'month'">本月 {{ calVisibleCount }} 项 · 点击任务可编辑</div>
                        <div class="sub" v-else>未来 7 天 · {{ calVisibleCount }} 项安排 · 无安排日期自动略过</div>
                    </div>
                    <span class="spacer"></span>
                    <!-- 前后翻页与「今天/本周/本月」成组，统一放在视图分段前面 -->
                    <div class="cal-nav-container" v-if="calView !== 'list'">
                        <button class="cal-nav" title="上一个" @click="calPrev">‹</button>
                        <button class="cal-nav today" @click="calToday">{{ calTodayLabel }}</button>
                        <button class="cal-nav" title="下一个" @click="calNext">›</button>
                    </div>
                    <div class="td-seg td-cal-seg">
                        <button type="button" :class="{ on: calView === 'day' }" @click="setCalView('day')">日</button>
                        <button type="button" :class="{ on: calView === 'week' }" @click="setCalView('week')">周</button>
                        <button type="button" :class="{ on: calView === 'month' }" @click="setCalView('month')">月</button>
                        <button type="button" :class="{ on: calView === 'list' }" @click="setCalView('list')">列表</button>
                    </div>
                </div>
                <div class="calendar-scroll-wrapper"
                    @pointerdown="onSwipeStart" @pointermove="onSwipeMove"
                    @pointerup="onSwipeEnd" @pointercancel="onSwipeCancel">
                    <!-- 拖动方向提示（浏览器侧滑手势那种圆形箭头） -->
                    <div v-if="swipeHint" class="td-swipe-hint" :class="swipeHint.dir"
                        :style="{ opacity: swipeHint.opacity }">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 5l-7 7 7 7"/></svg>
                    </div>
                    <!-- 日视图（原型 10a）：全天区 + 24 小时时间轴 -->
                    <div class="td-dgrid" v-if="calView === 'day'">
                        <div class="td-allday">
                            <span class="lbl">全天</span>
                            <span v-for="t in dayAllDay" :key="t.id" class="td-achip"
                                :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done' }]"
                                :title="t.title"
                                @click="!viewingMember && editTask(t)">{{ t.title }}</span>
                            <span v-if="!dayAllDay.length" class="td-achip none">无全天任务</span>
                        </div>
                        <div class="td-dscroll" ref="dayScrollRef">
                            <div class="td-dbody">
                                <div v-for="h in dayHours" :key="h" class="td-drow">
                                    <span class="td-dtime">{{ h }}</span>
                                    <span class="td-dline"></span>
                                </div>
                                <div class="td-dev-layer">
                                    <div v-for="ev in dayTimed" :key="ev.task.id" class="td-dev"
                                        :class="[ev.task.status, { overdue: isOverdue(ev.task) && ev.task.status !== 'done', 'clip-top': ev.clippedTop, 'clip-bottom': ev.clippedBottom }]"
                                        :style="{ top: ev.top, height: ev.height, left: ev.left, width: ev.width, zIndex: ev.z }"
                                        :title="ev.task.title"
                                        @click="!viewingMember && editTask(ev.task)">
                                        <b>{{ ev.task.repeat ? '↻ ' : '' }}{{ ev.task.title }}</b>
                                        <span class="td-dev-time">
                                            <svg viewBox="0 0 12 12" width="9" height="9" fill="none" stroke="currentColor" stroke-width="1.1"><circle cx="6" cy="6" r="4.6"/><path d="M6 3.4V6l1.9 1.2"/></svg>
                                            {{ ev.label }}
                                        </span>
                                        <!-- 高块补充信息：状态 / 优先级 / 进度 / 负责人 / 标签 / 正文摘要 -->
                                        <template v-if="ev.tall">
                                            <div class="td-dev-meta">
                                                <span class="td-dev-chip">{{ statusText(ev.task.status) }}</span>
                                                <span class="td-dev-chip">{{ priorityLabel(ev.task.priority) }}</span>
                                                <span v-if="ev.task.progress" class="td-dev-chip">{{ ev.task.progress }}%</span>
                                                <span v-if="memberName(ev.task.assignee)" class="td-dev-chip">{{ memberName(ev.task.assignee) }}</span>
                                                <span v-if="ev.task.files && ev.task.files.length" class="td-dev-chip">附件 {{ ev.task.files.length }}</span>
                                                <span v-if="ev.task.createdAt" class="td-dev-chip">建 {{ ev.task.createdAt.slice(5, 10) }}</span>
                                            </div>
                                            <div v-if="ev.task.tags && ev.task.tags.length" class="td-dev-tags">
                                                <span v-for="tg in tagsOfTask(ev.task)" :key="tg.name" class="td-dev-tag">
                                                    <i :style="{ background: tg.color }"></i>{{ tg.name }}
                                                </span>
                                            </div>
                                            <!-- 备注：列表只有摘要，点击展开时按需拉全文 -->
                                            <div v-if="ev.task.contentPreview" class="td-dev-note" @click.stop="toggleNote(ev.task)">
                                                <div class="td-dev-desc" :class="{ open: noteExpanded.has(String(ev.task.id)) }">{{ noteExpanded.has(String(ev.task.id)) ? (noteContent[ev.task.id] || '…') : ev.task.contentPreview }}</div>
                                                <span class="td-dev-more">{{ noteExpanded.has(String(ev.task.id)) ? '收起备注' : '展开备注' }}</span>
                                            </div>
                                        </template>
                                    </div>
                                </div>
                                <div v-if="!dayTasks.length" class="gantt-empty">当天暂无安排，<a href="#" @click.prevent="switchTab('board')" class="gantt-empty-link">去看板添加</a></div>
                            </div>
                        </div>
                    </div>

                    <div class="gantt" v-else-if="calView === 'week'">
                        <!-- 日期头 -->
                        <div class="g-head">
                            <div v-for="(day, i) in weekDays" :key="'h'+i" class="g-day"
                                :class="{ today: day.isToday, weekend: day.isWeekend }">
                                <span>周{{ day.name }}</span>
                                <b>{{ day.date }}</b>
                            </div>
                        </div>
                        <!-- 任务行 -->
                        <div class="g-body" v-if="ganttTracks.length > 0">
                            <div v-for="(track, ti) in ganttTracks" :key="'track'+ti" class="g-row">
                                <span v-for="(day, i) in weekDays" :key="'c'+ti+i" class="g-cell"
                                    :class="{ today: day.isToday }"></span>
                                <div v-for="task in track" :key="task.id" class="g-bar"
                                    :class="[task.status, { overdue: isOverdue(task) && task.status !== 'done' }]"
                                    :style="ganttBarStyleV2(task)" :draggable="!viewingMember"
                                    @dragstart="!viewingMember && onDragStart($event, task)"
                                    @click="!viewingMember && editTask(task)">
                                    <span class="bar-title">{{ task.title }}</span>
                                    <span v-if="isOverdue(task)" class="pct">逾期</span>
                                    <span v-else-if="task.status === 'done'" class="pct">100%</span>
                                    <span v-else-if="task.progress" class="pct">{{ task.progress }}%</span>
                                    <span v-else-if="task.status === 'todo'" class="pct">待开始</span>
                                </div>
                            </div>
                        </div>
                        <!-- Empty state -->
                        <div v-else class="gantt-empty">
                            本周暂无任务，<a href="#" @click.prevent="switchTab('board')" class="gantt-empty-link">去看板添加</a>
                        </div>
                    </div>

                    <!-- 月视图（原型 10b）：按周分行，跨天任务为连续条带（跨周分段） -->
                    <div class="td-mgrid" v-else-if="calView === 'month'">
                        <div class="g-head">
                            <div v-for="w in CAL_WEEKDAYS" :key="w" class="g-day"><span>{{ w }}</span></div>
                        </div>
                        <div class="td-mweeks" ref="monthWeeksRef">
                            <div v-for="(week, wi) in monthWeeks" :key="wi" class="td-mweek"
                                :style="{ '--band': week.band + 'px' }">
                                <div v-for="(c, ci) in week.days" :key="ci" class="td-mcell"
                                    :class="{ dim: !c.inMonth, today: c.isToday && c.inMonth }">
                                    <span class="td-mday">{{ c.day }}</span>
                                    <div class="td-mchips">
                                        <span v-for="t in c.chips.slice(0, monthChipCap(wi))" :key="t.id" class="td-mtask"
                                            :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done' }]"
                                            :title="t.title"
                                            @click="!viewingMember && editTask(t)"><span class="txt">{{ t.repeat ? '↻ ' : '' }}{{ t.title }}</span></span>
                                    </div>
                                    <button v-if="monthMoreCount(wi, c) > 0" type="button" class="td-mmore"
                                        @click.stop="openDayPopover($event, week, c, ci)">+{{ monthMoreCount(wi, c) }} more</button>
                                </div>
                                <!-- 跨天任务条带：绝对定位在「日期数字行」下方，跨周只在实际首尾圆角 -->
                                <span v-for="b in week.bars" :key="b.key" class="td-mbar"
                                    :class="[b.task.status, { 'cont-left': b.contLeft, 'cont-right': b.contRight, 'is-hover': hoverBarKey === b.key, overdue: isOverdue(b.task) && b.task.status !== 'done' }]"
                                    :style="{ left: b.left, width: b.width, top: (22 + b.lane * 18) + 'px' }"
                                    :title="b.task.title"
                                    @pointerenter="hoverBarKey = b.key"
                                    @pointerleave="hoverBarKey = ''"
                                    @click.stop="!viewingMember && editTask(b.task)"><span class="txt">{{ b.task.repeat ? '↻ ' : '' }}{{ b.task.title }}</span></span>
                            </div>
                        </div>
                    </div>

                    <!-- 列表视图（原型 10c）：未来 7 天按日分组，无安排日期略过 -->
                    <div class="td-list" v-else>
                        <template v-for="g in listDays" :key="g.dateStr">
                            <div class="td-lday">
                                <span class="t">{{ g.label }} · {{ g.monthDay }}</span>
                                <span class="sub">{{ g.weekday }} · {{ g.items.length }} 项</span>
                                <span class="line"></span>
                            </div>
                            <div v-for="t in g.items" :key="t.id" class="td-litem" @click="!viewingMember && editTask(t)">
                                <span class="stripe" :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done' }]"></span>
                                <div class="lbody">
                                    <div class="nm">{{ t.repeat ? '↻ ' : '' }}{{ t.title }}</div>
                                    <div class="sub">{{ statusText(t.status) }} · {{ memberName(t.assignee) }}</div>
                                </div>
                                <span class="pill" :class="priorityPill(t.priority)">{{ priorityLabel(t.priority) }}</span>
                            </div>
                        </template>
                        <div v-if="!listDays.length" class="gantt-empty">未来 7 天暂无安排</div>
                    </div>
                </div>

                <!-- 当日任务浮层：+N more 点击展开（放在视图链之外，避免打断 v-if/v-else） -->
                <template v-if="dayPopover">
                    <div class="td-pop-mask" @click="closeDayPopover"></div>
                    <div class="td-daypop" :style="{ left: dayPopover.left + 'px', top: dayPopover.top + 'px' }" @click.stop>
                        <div class="td-daypop-hd">{{ dayPopover.label }}</div>
                        <div v-for="it in dayPopover.items" :key="it.id" class="td-daypop-item"
                            @click="!viewingMember && editTask(it); closeDayPopover()">
                            <span class="td-daypop-dot" :class="it.status"></span>
                            <span class="t">{{ it.repeat ? '↻ ' : '' }}{{ it.title }}</span>
                            <span class="m">{{ it.scheduledTime || it.dueTime || '' }}</span>
                        </div>
                    </div>
                </template>
            </div>

            <!-- Unified Task Modal (Create & Edit)：外壳统一用 ModalShell -->
            <ModalShell v-if="showModal" width="940px" @close="closeModal">
                <template #header>
                    <div class="tdlg-title">
                        <div class="t">{{ isCreating ? '创建任务' : '编辑任务' }}</div>
                        <div class="sub">{{ dlgSub }}</div>
                    </div>
                    <span class="spacer"></span>
                    <span v-if="!isCreating" class="pill cool">{{ statusText(editingTask.status) }}</span>
                    <button class="tdlg-close" title="关闭" @click="closeModal">×</button>
                </template>

                <!-- 左：表单栏；右：Markdown 编辑区 -->
                <div class="tdlg tdlg-body">
                    <div class="tdlg-side">
                            <div class="form-field">
                                <label>任务标题</label>
                                <input type="text" v-model="editingTask.title" placeholder="任务标题">
                            </div>
                            <div class="fld-row">
                                <div class="form-field">
                                    <label>状态</label>
                                    <select v-model="editingTask.status" @change="onStatusChange(editingTask, $event.target.value)">
                                        <option value="todo">待办</option>
                                        <option value="progress">进行中</option>
                                        <option value="done">已完成</option>
                                    </select>
                                </div>
                                <div class="form-field">
                                    <label>优先级</label>
                                    <select v-model="editingTask.priority">
                                        <option value="high">高</option>
                                        <option value="medium">中</option>
                                        <option value="low">低</option>
                                    </select>
                                </div>
                            </div>
                            <div class="form-field">
                                <label>进度</label>
                                <div class="progress-segmented">
                                    <div class="segmented-btns">
                                        <button v-for="opt in progressOptions" :key="opt.value" type="button"
                                            class="seg-btn"
                                            :class="{ active: (editingTask.progress || 0) === opt.value }"
                                            @click="setEditingProgress(opt.value)">
                                            {{ opt.value }}
                                        </button>
                                    </div>
                                    <div class="seg-bar">
                                        <div class="seg-bar-fill"
                                            :style="{ width: (editingTask.progress || 0) + '%' }"></div>
                                    </div>
                                </div>
                            </div>
                            <div class="fld-row">
                                <div class="form-field">
                                    <label>计划开始 <span class="required">*</span></label>
                                    <el-date-picker :model-value="editingDateRange[0] || ''" type="datetime"
                                        format="MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm"
                                        placeholder="计划开始" style="width: 100%"
                                        @update:model-value="v => onDatePart(0, v)"></el-date-picker>
                                </div>
                                <div class="form-field">
                                    <label>截止 <span class="required">*</span></label>
                                    <el-date-picker :model-value="editingDateRange[1] || ''" type="datetime"
                                        format="MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm"
                                        placeholder="截止" style="width: 100%"
                                        @update:model-value="v => onDatePart(1, v)"></el-date-picker>
                                </div>
                            </div>
                            <div class="form-field" v-if="!isCreating">
                                <label>责任人</label>
                                <select v-model="editingTask.assignee">
                                    <option value="" disabled>未分配</option>
                                    <option v-for="m in orgMembers" :key="m.id" :value="String(m.id)">{{ m.name }}</option>
                                </select>
                            </div>
                            <!-- 标签（对应 iOS 日历的「日历」归属）：单标签，可手填或选已有 -->
                            <div class="form-field">
                                <label>标签 · 日历</label>
                                <input v-model="tagDraft" list="td-tag-options" placeholder="如 pipeline / 移动端（留空 = 未分类）">
                                <datalist id="td-tag-options">
                                    <option v-for="name in tagOptions" :key="name" :value="name"></option>
                                </datalist>
                            </div>
                            <!-- 重复：只存规则，日历视图展开（不生成任务副本） -->
                            <div class="form-field">
                                <label>重复</label>
                                <select v-model="repeatFreq">
                                    <option v-for="opt in REPEAT_OPTIONS" :key="opt.freq" :value="opt.freq">{{ opt.label }}</option>
                                </select>
                                <div class="fld-hint">日历按规则展开实例（↻），完成状态记在基础任务上。</div>
                            </div>
                            <!-- 多重提醒：相对计划开始时刻提前 N 分钟，可与到点提醒并存 -->
                            <div class="form-field">
                                <label>提醒</label>
                                <div class="td-remind-chips">
                                    <button v-for="opt in REMINDER_PRESETS" :key="opt.minutes" type="button"
                                        class="td-remind-chip"
                                        :class="{ on: (editingTask.reminders || []).includes(opt.minutes) }"
                                        @click="toggleReminder(opt.minutes)">{{ opt.label }}</button>
                                </div>
                                <div class="fld-hint">相对计划开始时刻，无计划日期用截止时刻（无时刻按 09:00）。勾选后不再收系统默认的开始/截止/到期提醒。</div>
                            </div>
                            <!-- 关联文件（todo ↔ file 联动）：文件树选择 + chips -->
                            <div class="form-field">
                                <div class="task-files-label-row">
                                    <label>关联文件</label>
                                    <button type="button" class="task-files-link-btn" @click="openFilePicker">＋ 选择文件</button>
                                </div>
                                <div class="task-files-chips" v-if="(editingTask.files || []).length">
                                    <span v-for="(f, i) in editingTask.files" :key="f" class="task-file-chip">
                                        <svg class="chip-icon" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2">
                                            <path d="M3 1h6l5 5v9H3V1z"/><path d="M9 1v5h5"/>
                                        </svg>
                                        <span class="chip-name" :title="'点击打开：' + f"
                                            @click="openLinkedFile(f)">{{ f.split('/').pop() || f }}</span>
                                        <button type="button" class="chip-remove" title="移除关联"
                                            @click.stop="removeEditingFile(i)">&times;</button>
                                    </span>
                                </div>
                                <button type="button" v-else class="task-files-empty" @click="openFilePicker">
                                    点击选择要关联的文件
                                </button>
                                <div class="fld-hint">文件与任务双向关联，可在文件页反查任务。</div>
                            </div>
                            <!-- Postponed Info -->
                            <div class="postponed-info" v-if="!isCreating && editingTask.postponedCount > 0 && isOverdue(editingTask)"
                                style="margin-top:12px;padding:10px;border-radius:6px;font-size:12px;">
                                已延期 {{ editingTask.postponedCount }} 天<template v-if="editingTask.postponedFrom">，原计划: {{ editingTask.postponedFrom }}</template>
                            </div>
                        </div>

                        <!-- Right: Markdown Editor Area -->
                        <div class="md-area">
                            <markdown-editor v-model="editingTaskContent" initial-mode="edit" />
                            <div class="md-foot">
                                <span>Markdown</span>
                                <span>{{ (editingTaskContent || '').length }} 字符</span>
                                <span>⌘S 保存</span>
                                <span class="spacer"></span>
                                <span>自动保存草稿</span>
                            </div>
                        </div>
                    </div>

                <template #actions>
                    <button v-if="!isCreating" class="btn btn-danger" @click="deleteTask(editingTask.id)">删除</button>
                    <span class="spacer" style="flex: 1"></span>
                    <button class="btn btn-secondary" @click="closeModal">取消</button>
                    <button class="btn btn-primary" @click="isCreating ? confirmCreate() : saveEdit()">{{ isCreating ? '创建' : '保存' }}</button>
                </template>
            </ModalShell>

        </div><!-- /main-panel -->

        <!-- Conflict Resolution Modal -->
        <!-- 任务级冲突对比卡（乐观锁 409）：单弹窗解决，替代旧三层冲突链 -->
        <TaskConflictCard
            v-if="conflictCard"
            :card="conflictCard"
            @resolve="resolveConflictCard"
            @discard="discardConflictCard"
        />

        <!-- 文件树选择器（任务关联文件） -->
        <FilePickerModal
            v-if="showFilePicker"
            title="关联文件"
            :initial-selected="editingTask.files || []"
            @confirm="confirmPickFiles"
            @close="showFilePicker = false"
        />
    </div>
</template>

<!-- todo 样式已统一在 src/styles/todo.css（#todo-app 前缀全局样式） -->
