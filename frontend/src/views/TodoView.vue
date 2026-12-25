<script>
import { ref, computed, watch, nextTick, reactive, onMounted, onUnmounted, onActivated, onDeactivated } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { setPetFocus, clearPetFocusIfModule } from '../composables/usePetFocus'
import { setupTodoApp } from '../composables/useTodoApp'
import { getTaskDetail } from '../api/tasks'
import { CAL_WEEKDAYS } from '../composables/todo/calendar'
import { createSignal } from '../stores/todoStore'
import MarkdownEditor from '../components/todo/MarkdownEditor.vue'
import FilePickerModal from '../components/modal/FilePickerModal.vue'
import TaskConflictCard from '../components/todo/TaskConflictCard.vue'
import PageTopbar from '../components/shell/PageTopbar.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import CcTokenInput from '../components/ui/CcTokenInput.vue'
import Button from '../components/ui/Button.vue'
import IconButton from '../components/ui/IconButton.vue'
import Tag from '../components/ui/Tag.vue'
import DatePicker from '../components/ui/DatePicker.vue'
import Segmented from '../components/ui/Segmented.vue'
import { collectTags, tagOfTask, tagsOfTask } from '../lib/todoTags'
import { formatDate } from '../lib/todoUtils'
import { copyToClipboard, showToast } from '../lib/common'
import {
  REPEAT_ORDINAL_OPTIONS, REPEAT_UNIT_OPTIONS, REPEAT_WEEKDAY_OPTIONS, WEEKDAY_PICKS,
  addMinutes, anchorOf, dayOfMonthOf, effectiveLeadDays, firstRepeatDate, firstRepeatInstance,
  formatRepeatSummary, leadOverlapDays, monthDaysOf, nextMonthDayOnOrAfter, nextWeekdayOnOrAfter,
  repeatMark, repeatMonthlyAnchor, shiftDate, weekdayOfDate,
} from '../lib/repeat'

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
  components: { MarkdownEditor, FilePickerModal, TaskConflictCard, PageTopbar, ModalShell, CcTokenInput, Button, IconButton, Tag, DatePicker, Segmented },
  setup() {
    const todoApp = setupTodoApp()
    const route = useRoute()
// 页面被 KeepAlive 缓存：仅在激活期间上报焦点，失活时清空，避免缓存页响应全局路由变化而串台
const petFocusActive = ref(false)
function applyTodoPetFocus() {
  // KeepAlive 失活 hook 在 post-flush 执行，watcher 先于它触发；同步校验当前路由确实在 /todo
  if (!petFocusActive.value || route.path !== '/todo') return
  const task = route.query.task
  const id = typeof task === 'string' ? task.trim() : ''
  if (id) setPetFocus({ module: 'todo', objectType: 'task', objectId: id, mode: 'view' })
  else setPetFocus({ module: 'todo', objectType: 'none', objectId: '', mode: 'view' })
}
watch(() => route.query.task, applyTodoPetFocus)
onActivated(() => { petFocusActive.value = true; applyTodoPetFocus() })
onDeactivated(() => { petFocusActive.value = false; clearPetFocusIfModule('todo') })
onUnmounted(() => { clearPetFocusIfModule('todo') })
    const router = useRouter()

    const TAB_SEG_OPTIONS = [
      { label: '四象限', value: 'quadrant' },
      { label: '看板', value: 'board' },
      { label: '日历', value: 'calendar' },
    ]
    const CAL_SEG_OPTIONS = [
      { label: '日', value: 'day' },
      { label: '周', value: 'week' },
      { label: '月', value: 'month' },
      { label: '列表', value: 'list' },
    ]
    function onTabSeg(v) {
      todoApp.switchTab(String(v))
    }
    function onCalSeg(v) {
      todoApp.setCalView(String(v))
    }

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

    function priorityTone(p) {
      return p === 'high' ? 'err' : 'neutral'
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
    /** 弹窗头部状态徽章配色与列表/看板对齐：待办中性、进行中青、已完成绿（此前一律写死 cool，已完成也是青色） */
    function statusTone(s) { return s === 'done' ? 'ok' : s === 'progress' ? 'info' : 'neutral' }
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

    // ---- 邮件抄送：Outlook 式内联 token 选人（组件内自己拉目录 / 录入外部邮箱），任务上只存 id 数组 ----

    // ---- 重复规则（参考腾讯会议）：每 N 单位 / 发生于 / 结束于 ----
    // 后端语义不变：weekly 的星期由「计划开始」决定，monthly 的「日期」同样取开始日的日。
    /** 重复：不重复 / 自定义（自定义后展开频率、发生于、结束于） */
    /** 任务跨度天数：due 晚于 scheduled 即跨天任务，此时 repeat 只表示「持续期内重复提醒」 */
    const repeatSpanDays = computed(() => {
      const t = todoApp.editingTask.value
      if (!t?.scheduled || !t?.due) return 0
      return Math.max(0, todoApp.dayOffset(t.scheduled, t.due))
    })
    const repeatSpan = computed(() => repeatSpanDays.value > 0)

    const repeatCustom = computed({
      get: () => (todoApp.editingTask.value.repeat ? 'custom' : ''),
      set: (v) => {
        if (!v) {
          todoApp.editingTask.value.repeat = null
          return
        }
        if (!todoApp.editingTask.value.repeat) {
          const t = todoApp.editingTask.value
          if (!t.scheduledTime) t.scheduledTime = '09:00'
          // 跨天任务默认每天提醒（持续期内），单日任务沿用「每周」（系列）
          todoApp.editingTask.value.repeat = { freq: repeatSpan.value ? 'daily' : 'weekly', interval: 1 }
          // 已经填了跨度（due 晚于 scheduled）就保留：跨天任务的 repeat 只表示「持续期内重复提醒」；
          // 单日任务才把截止收到「开始 + 1 小时」
          if (t.scheduled && !repeatSpan.value) {
            const end = addMinutes(t.scheduled, t.scheduledTime, 60)
            t.due = end.date
            t.dueTime = end.time
          }
          todoApp.syncEditingDateRange()
        }
      },
    })

    /** 间隔上限按频率给，避免「每 30 个工作日」这类无意义组合：
     *  天 30、工作日 5（一周最多 5 天）、周 8、月 12、年 5 */
    const REPEAT_INTERVAL_MAX = { daily: 30, weekdays: 5, weekly: 8, monthly: 12, yearly: 5 }

    /** 频率单位：日 / 周 / 月 / 年 / 工作日（切换保留间隔与结束条件） */
    const repeatFreq = computed({
      get: () => todoApp.editingTask.value.repeat?.freq || 'weekly',
      set: (freq) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        const next = { ...r, freq }
        // 换单位后原来的间隔可能超出新单位上限（30 天 → 每 30 周），夹回上限
        const max = REPEAT_INTERVAL_MAX[freq] || 30
        if ((next.interval || 1) > max) next.interval = max
        // 频率切走后「发生于」不再适用：显式提示规则已重置，避免用户以为还留着
        if (freq !== 'monthly' && next.byDay?.length) {
          next.byDay = undefined
          todoApp.showToast('已切换频率，原「发生于」规则已重置', 'warning')
        }
        todoApp.editingTask.value.repeat = next
      },
    })

    /** 间隔：每 N 个单位 */
    const repeatInterval = computed({
      get: () => todoApp.editingTask.value.repeat?.interval || 1,
      set: (n) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        const max = REPEAT_INTERVAL_MAX[r.freq] || 30
        const interval = Math.min(Math.max(Math.floor(Number(n) || 1), 1), max)
        todoApp.editingTask.value.repeat = { ...r, interval }
      },
    })

    /** 间隔下拉的选项数：老数据可能超出当前频率的上限（如每周 30），取较大值以免当前值不在选项里 */
    const repeatIntervalMax = computed(() =>
      Math.max(REPEAT_INTERVAL_MAX[repeatFreq.value] || 30, repeatInterval.value || 1))

    /** 计划日期对应的星期（RFC 5545：1=周一 … 7=周日） */
    function scheduledWeekday() {
      return weekdayOfDate(todoApp.editingTask.value.scheduled || '') || 1
    }

    /** 改计划开始日期并保留 scheduled→due 跨度，同步日期选择器绑定值 */
    function shiftScheduleDate(date) {
      if (!date) return
      const t = todoApp.editingTask.value
      const span = t.scheduled && t.due ? Math.max(0, todoApp.dayOffset(t.scheduled, t.due)) : 0
      t.scheduled = date
      if (t.due) t.due = shiftDate(date, span)
      todoApp.syncEditingDateRange()
    }

    /** 当前提前天数（旧数据按锚点反推） */
    function currentLeadDays() {
      const t = todoApp.editingTask.value
      return t.repeat ? effectiveLeadDays(t.repeat, t.scheduled || '') : 0
    }

    /** 发生于的起算锚点：不早于今天（创建）也不早于现有锚点（编辑），避免点选出过去的日期 */
    function repeatAnchorFrom() {
      const t = todoApp.editingTask.value
      const today = formatDate(new Date())
      const anchor = anchorOf(t.scheduled || today, currentLeadDays())
      return anchor > today ? anchor : today
    }

    /** 发生于（周）：点选星期 → 锚点移到最近的那个星期几，提醒日 = 锚点 − 提前量 */
    function setRepeatWeekdayDate(weekday) {
      const lead = currentLeadDays()
      shiftScheduleDate(shiftDate(nextWeekdayOnOrAfter(repeatAnchorFrom(), weekday), -lead))
    }

    /** 发生于（月）：日期（按开始日的日）/ 星期（第 N 个周 X） */
    const monthlyMode = computed({
      get: () => (todoApp.editingTask.value.repeat?.byDay?.length ? 'weekday' : 'date'),
      set: (mode) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        if (mode === 'weekday') {
          todoApp.editingTask.value.repeat = { ...r, byDay: [{ weekday: scheduledWeekday(), ordinal: 1 }] }
        } else {
          todoApp.editingTask.value.repeat = { ...r, byDay: undefined }
        }
      },
    })

    /** 日期网格：当前选中日 / 当月天数（超出月长的格子置灰不可点） */
    const repeatMonthDay = computed(() => dayOfMonthOf(todoApp.editingTask.value.scheduled || ''))
    const repeatMonthDays = computed(() => monthDaysOf(todoApp.editingTask.value.scheduled || ''))
    const MONTH_DAY_CELLS = Array.from({ length: 31 }, (_, i) => i + 1)
    function setRepeatMonthDay(day) {
      const lead = currentLeadDays()
      shiftScheduleDate(shiftDate(nextMonthDayOnOrAfter(repeatAnchorFrom(), day), -lead))
    }

    /** 每月第 N 个 */
    const repeatOrdinal = computed({
      get: () => todoApp.editingTask.value.repeat?.byDay?.[0]?.ordinal || 1,
      set: (ordinal) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        const weekday = r.byDay?.[0]?.weekday || scheduledWeekday()
        todoApp.editingTask.value.repeat = { ...r, byDay: [{ weekday, ordinal }] }
      },
    })

    /** 星期 X（配合序数构成「每月第一个周五」） */
    const repeatWeekday = computed({
      get: () => todoApp.editingTask.value.repeat?.byDay?.[0]?.weekday || scheduledWeekday(),
      set: (weekday) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        const ordinal = r.byDay?.[0]?.ordinal || 1
        todoApp.editingTask.value.repeat = { ...r, byDay: [{ weekday, ordinal }] }
      },
    })

    /** 结束于：永不 / 某天 / 次数 */
    const repeatEndMode = computed({
      get: () => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return 'never'
        if (r.count) return 'count'
        if (r.until) return 'until'
        return 'never'
      },
      set: (mode) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        if (mode === 'never') {
          todoApp.editingTask.value.repeat = { ...r, count: undefined, until: undefined }
        } else if (mode === 'until') {
          const fallback = shiftDate(todoApp.editingTask.value.scheduled || '', 90)
          todoApp.editingTask.value.repeat = { ...r, count: undefined, until: r.until || fallback }
        } else {
          todoApp.editingTask.value.repeat = { ...r, until: undefined, count: r.count || 10 }
        }
      },
    })

    /** 结束条件：总次数（含首条，0/空 = 不限） */
    const repeatCount = computed({
      get: () => todoApp.editingTask.value.repeat?.count || 0,
      set: (n) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        const count = Math.floor(Number(n) || 0)
        todoApp.editingTask.value.repeat = { ...r, count: count > 0 ? count : undefined }
      },
    })

    /** 结束条件：结束日期（含当天，空 = 不限） */
    const repeatUntil = computed({
      get: () => todoApp.editingTask.value.repeat?.until || '',
      set: (v) => {
        const r = todoApp.editingTask.value.repeat
        if (!r) return
        todoApp.editingTask.value.repeat = { ...r, until: v || undefined }
      },
    })

    /** 周期性任务的提醒时刻（开始/截止隐藏，截止始终 = 时刻 + 1 小时） */
    const repeatTime = computed({
      get: () => todoApp.editingTask.value.scheduledTime || '',
      set: (v) => {
        const t = todoApp.editingTask.value
        t.scheduledTime = v || ''
        // 跨天任务：时刻就是提醒时刻，改它不能把截止收回来
        if (t.scheduled && !repeatSpan.value) {
          if (v) {
            const end = addMinutes(t.scheduled, v, 60)
            t.due = end.date
            t.dueTime = end.time
          } else {
            t.due = t.scheduled
            t.dueTime = ''
          }
        }
        todoApp.syncEditingDateRange()
      },
    })

    /** 提前量档位（可多选）：分钟档与天档都映射到 reminders（相对提醒日的分钟偏移）。
     *  天档里最小的那个决定 scheduled（提醒日 = 锚点 − 最小天档），其余天档用正偏移表达。 */
    const REPEAT_LEAD_OPTIONS = [
      { key: '0d', label: '准时', days: 0, minutes: 0 },
      { key: '5m', label: '提前 5 分钟', days: 0, minutes: 5 },
      { key: '15m', label: '提前 15 分钟', days: 0, minutes: 15 },
      { key: '30m', label: '提前 30 分钟', days: 0, minutes: 30 },
      { key: '1d', label: '提前 1 天', days: 1, minutes: 0 },
      { key: '3d', label: '提前 3 天', days: 3, minutes: 0 },
      { key: '7d', label: '提前 7 天', days: 7, minutes: 0 },
    ]

    /** 当前提前天数（只读，供预览/警告/文案使用） */
    const repeatLead = computed(() => {
      const t = todoApp.editingTask.value
      return t.repeat ? effectiveLeadDays(t.repeat, t.scheduled || '') : 0
    })

    /** 已选档位：reminders 里 1440 的整数倍换算回天档，5/15/30 是分钟档；老数据只看 leadDays */
    const repeatLeadSelection = computed(() => {
      const t = todoApp.editingTask.value
      const r = t.repeat
      if (!r) return []
      const lead = effectiveLeadDays(r, t.scheduled || '')
      const offsets = (t.reminders || []).slice().sort((a, b) => a - b)
      const picked = []
      for (const off of offsets) {
        if (off === 0) picked.push(`${lead}d`)
        else if (off % 1440 === 0) picked.push(`${lead + off / 1440}d`)
        else if ([5, 15, 30].includes(off)) picked.push(`${off}m`)
      }
      if (!picked.length) picked.push(`${lead}d`)
      return picked
    })

    /** 不在预设里的天档（老数据 leadDays = 2/5…）：渲染可取消的 chip，避免看起来没选中 */
    const repeatLeadLegacyKey = computed(() =>
      repeatLeadSelection.value.find(k => k.endsWith('d') && !REPEAT_LEAD_OPTIONS.some(o => o.key === k)) || '')
    const repeatLeadLegacy = computed(() =>
      repeatLeadLegacyKey.value ? `提前 ${Number(repeatLeadLegacyKey.value.replace('d', ''))} 天` : '')

    /** 点选 / 取消一个档位（至少保留一个，全部取消时回到「准时」） */
    function toggleRepeatLead(key) {
      const next = new Set(repeatLeadSelection.value)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      if (!next.size) next.add('0d')
      applyLeadSelection(next)
    }

    /** 写回任务：scheduled = 锚点 − 最小天档；reminders = 各档相对提醒日的分钟偏移（升序去重） */
    function applyLeadSelection(keys) {
      const t = todoApp.editingTask.value
      const r = t.repeat
      if (!r) return
      const days = []
      const mins = []
      for (const k of keys) {
        if (k.endsWith('d')) days.push(Number(k.slice(0, -1)))
        else if (k.endsWith('m')) mins.push(Number(k.slice(0, -1)))
      }
      const lead = days.length ? Math.min(...days) : 0
      const offsets = days.map(d => (d - lead) * 1440).concat(mins)
      const anchor = anchorOf(t.scheduled || formatDate(new Date()), currentLeadDays())
      t.repeat = { ...r, leadDays: lead || undefined }
      t.scheduled = shiftDate(anchor, -lead)
      t.reminders = Array.from(new Set(offsets)).sort((a, b) => a - b)
      if (t.scheduledTime) {
        const end = addMinutes(t.scheduled, t.scheduledTime, 60)
        t.due = end.date
        t.dueTime = end.time
      } else {
        t.due = t.scheduled
        t.dueTime = ''
      }
      todoApp.syncEditingDateRange()
    }

    /** 提前量是否压过周期间隔（行内警告色；保存校验用同一个判定） */
    const repeatLeadOverlap = computed(() => {
      const t = todoApp.editingTask.value
      return leadOverlapDays(t.repeat, t.scheduled || '', t.reminders || []) > 0
    })

    /** 预览：锚点 + 首个提醒（新建按规则从今天算，编辑用现有实例） */
    const repeatPreview = computed(() => {
      const t = todoApp.editingTask.value
      if (!t.repeat) return null
      const now = new Date()
      const today = formatDate(now)
      const time = t.scheduledTime || '09:00'
      if (todoApp.isCreating.value) {
        const inst = firstRepeatInstance(t.repeat, t.scheduled || today, today, time, now)
        return { anchor: inst.anchor, remind: inst.remind, time }
      }
      const lead = effectiveLeadDays(t.repeat, t.scheduled || '')
      return { anchor: anchorOf(t.scheduled || today, lead), remind: t.scheduled || '', time }
    })

    /** 创建态：规则本来落在今天但时刻已过 → 说明首个提醒被顺延（避免用户以为丢了一次） */
    const repeatTodayPassed = computed(() => {
      const t = todoApp.editingTask.value
      const r = t.repeat
      if (!r || !todoApp.isCreating.value) return null
      const now = new Date()
      const today = formatDate(now)
      const time = t.scheduledTime || '09:00'
      const lead = effectiveLeadDays(r, t.scheduled || '')
      const first = firstRepeatDate(r, shiftDate(t.scheduled || today, lead), today)
      if (first !== today) return null
      const nowHM = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`
      if (time > nowHM) return null
      const inst = firstRepeatInstance(r, t.scheduled || today, today, time, now)
      return { time, remind: inst.remind }
    })

    /** 弹窗里的每月锚点文案（「每月第一个周五」），与规则摘要共用同一拼装函数 */
    const repeatAnchorLabel = computed(() => {
      const t = todoApp.editingTask.value
      return t.repeat?.byDay?.length ? repeatMonthlyAnchor(t.repeat, t.scheduled) : ''
    })

    /** 删除范围（周期任务）：one / after / series；每次打开弹窗重置为「仅删本条」 */
    const deleteScope = ref('one')
    const deleteButtonText = computed(() => (
      deleteScope.value === 'after' ? '删除及以后'
        : deleteScope.value === 'series' ? '删除整个系列' : '删除'))
    watch(() => todoApp.showModal.value, (open) => { if (open) deleteScope.value = 'one' })

    /** 重复规则一句话摘要（日历块 / 列表项共用同一拼装函数） */
    function repeatSummary(task) {
      return formatRepeatSummary(task?.repeat, {
        scheduled: task?.scheduled,
        time: task?.scheduledTime || '',
        reminders: task?.reminders || [],
      })
    }

    /** 查看系列：打开系列首条（模板）任务的编辑弹窗 */
    function openSeriesRoot() {
      const root = todoApp.tasks.value.find(x => String(x.id) === String(todoApp.editingTask.value.parentTaskId))
      if (root) todoApp.editTask(root)
      else todoApp.showToast('系列首条任务已不存在', 'warning')
    }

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

    // ---- 任务引用：复制标题+链接 / 复制 ID（详情头部的小菜单）----
    // 任务在系统里没有外部工单号，靠 `/todo?task=<id>` 定位；复制出去的文本
    // 能直接贴进对话或提交信息，省去手抄 id。
    const copyMenuOpen = ref(false)
    // editingTask 来自 todoApp（未展开到 setup 作用域），这里必须走 todoApp.
    const taskPermalink = computed(() => {
      const id = todoApp.editingTask.value?.id
      if (!id) return ''
      return `${window.location.origin}/todo?task=${encodeURIComponent(String(id))}`
    })
    function toggleCopyMenu() { copyMenuOpen.value = !copyMenuOpen.value }
    function copyTaskTitleLink() {
      const t = todoApp.editingTask.value
      if (!t?.id) return
      copyToClipboard(`${t.title || '（未命名任务）'} ${taskPermalink.value}`)
      copyMenuOpen.value = false
      showToast('已复制标题和链接')
    }
    function copyTaskId() {
      const id = todoApp.editingTask.value?.id
      if (!id) return
      copyToClipboard(String(id))
      copyMenuOpen.value = false
      showToast('已复制任务 ID')
    }
    // 点菜单以外的地方收起（modal 内部点击不应穿透到关闭弹窗逻辑）
    function onCopyMenuOutside(e) {
      if (!copyMenuOpen.value) return
      const el = e.target
      if (el && el.closest && el.closest('.tdlg-id-wrap')) return
      copyMenuOpen.value = false
    }
    onMounted(() => document.addEventListener('click', onCopyMenuOutside))
    onUnmounted(() => document.removeEventListener('click', onCopyMenuOutside))

    return {
      ...todoApp, progressOptions, progressLabel, CAL_WEEKDAYS,
      viewTitle, crumbText, ringOffset, priorityTone, dueText, assigneeInitial,
      TAB_SEG_OPTIONS, CAL_SEG_OPTIONS, onTabSeg, onCalSeg,
      createInQuadrant, createInStatus, statusText, statusTone, dlgSub, onDatePart,
      calTodayLabel, calPrev, calNext, calToday, dayScrollRef,
      taskTag, tagsOfTask, tagDraft, tagOptions,
      doneExpanded, boardColumnTasks, boardMetaRight,
      noteExpanded, noteContent, toggleNote,
      REMINDER_PRESETS, toggleReminder,

      // skipEditingTask 由上方 ...todoApp 展开，勿在此裸引用（setup 作用域内不存在）
      repeatCustom, repeatFreq, repeatInterval, REPEAT_UNIT_OPTIONS, repeatSpan, repeatSpanDays,
      WEEKDAY_PICKS, scheduledWeekday, setRepeatWeekdayDate, setRepeatMonthDay,
      monthlyMode, repeatMonthDay, repeatMonthDays, MONTH_DAY_CELLS,
      REPEAT_ORDINAL_OPTIONS, REPEAT_WEEKDAY_OPTIONS, repeatOrdinal, repeatWeekday,
      repeatEndMode, repeatCount, repeatUntil, repeatTime, repeatPreview, repeatLead,
      repeatIntervalMax, repeatLeadOverlap, repeatLeadSelection, repeatLeadLegacy, repeatLeadLegacyKey, toggleRepeatLead,
      REPEAT_LEAD_OPTIONS, repeatAnchorLabel, repeatMark, openSeriesRoot,
      repeatTodayPassed, repeatSummary, deleteScope, deleteButtonText,
      dayPopover, openDayPopover, closeDayPopover,
      copyMenuOpen, taskPermalink, toggleCopyMenu, copyTaskTitleLink, copyTaskId,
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
                    <IconButton label="导入 JSON" @click="importJSON">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M12 16V4M7 9l5-5 5 5"/><path d="M4 20h16"/>
                        </svg>
                    </IconButton>
                    <IconButton label="清空我的任务" @click="clearAll">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M4 7h16M9 7V5h6v2M6 7l1 13h10l1-13"/><path d="M10 11v6M14 11v6"/>
                        </svg>
                    </IconButton>
                    <IconButton label="导出 / 保存" @click="saveToFile">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                            <path d="M12 3v12M7 10l5 5 5-5"/><path d="M5 21h14"/>
                        </svg>
                    </IconButton>
                </template>
                <Segmented
                    :model-value="activeTab"
                    :options="TAB_SEG_OPTIONS"
                    @update:model-value="onTabSeg"
                />
                <Button variant="primary" :disabled="!!viewingMember" @click="createTask()">＋ 新建任务</Button>
            </PageTopbar>

            <!-- 只读模式提示条 -->
            <div class="readonly-banner" v-if="viewingMember">
                <span class="lock-icon">🔒</span>
                <span>正在查看 <strong>{{ memberName(viewingMember) }}</strong> 的日程</span>
                <span class="readonly-tag">只读</span>
                <Button size="sm" variant="ghost" style="margin-left: auto" @click="viewingMember = null">✕ 返回</Button>
            </div>

            <!-- 进度摘要（原型 summary）：环形完成率 + 状态计数 + 完成度条 -->
            <div class="td-summary" v-if="tasks.length > 0 && activeTab !== 'calendar'">
                <div class="ring">
                    <svg viewBox="0 0 84 84">
                        <defs>
                            <linearGradient id="tdRingGrad" x1="0" y1="0" x2="1" y2="1">
                                <stop offset="0%" stop-color="var(--c-accent)"/><stop offset="100%" stop-color="var(--c-accent-alt)"/>
                            </linearGradient>
                        </defs>
                        <circle class="ring-bg" cx="42" cy="42" r="34" />
                        <circle class="ring-fg" cx="42" cy="42" r="34" :stroke-dashoffset="ringOffset" />
                    </svg>
                    <div class="num"><b>{{ donePercent }}%</b><span>DONE</span></div>
                </div>
                <div class="metrics">
                    <div class="metric"><span class="key" style="background:var(--c-accent-warm)"></span>进行中 <b>{{ countByStatus('progress') }}</b></div>
                    <div class="metric"><span class="key" style="background:var(--c-text-mute)"></span>待办 <b>{{ countByStatus('todo') }}</b></div>
                    <div class="metric"><span class="key" style="background:var(--c-ok)"></span>已完成 <b>{{ countByStatus('done') }}</b></div>
                    <div class="metric"><span class="key" style="background:var(--c-accent-hot)"></span>逾期 <b>{{ overdueCount }}</b></div>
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
                                            <Tag tone="ok">✓ 已完成</Tag>
                                        </template>
                                        <template v-else>
                                            <Tag :tone="priorityTone(task.priority)">{{ priorityLabel(task.priority) }}</Tag>
                                            <Tag v-if="taskTag(task)" tone="info" dot :style="{ '--tag-dot-color': taskTag(task).color }">{{ taskTag(task).name }}</Tag>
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
                            </div>
                            <!-- 列表尾卡固定在列底：卡片再多也不用滚到底才能新建 -->
                            <div v-if="col.key !== 'done' && !viewingMember" class="td-card ghost col-foot" @click="createInStatus(col.key)">＋ 添加任务</div>
                            <div v-else-if="col.key === 'done' && getTasksByStatus('done').length > 4"
                                class="td-card ghost col-foot" @click="doneExpanded = !doneExpanded">
                                {{ doneExpanded ? '收起' : '查看全部 ' + getTasksByStatus('done').length + ' 项 →' }}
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
                                        <Tag :tone="priorityTone(task.priority)">{{ priorityLabel(task.priority) }}</Tag>
                                        <Tag v-if="taskTag(task)" dot :style="{ '--tag-dot-color': taskTag(task).color }">{{ taskTag(task).name }}</Tag>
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
                    <Segmented
                        size="sm"
                        :model-value="calView"
                        :options="CAL_SEG_OPTIONS"
                        @update:model-value="onCalSeg"
                    />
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
                                :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done', preview: t.isOccurrence }]"
                                :title="repeatMark(t) ? repeatSummary(t) : t.title"
                                @click="!viewingMember && editTask(t)">{{ repeatMark(t) }}{{ t.title }}</span>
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
                                        :class="[ev.task.status, { overdue: isOverdue(ev.task) && ev.task.status !== 'done', preview: ev.task.isOccurrence, 'clip-top': ev.clippedTop, 'clip-bottom': ev.clippedBottom }]"
                                        :style="{ top: ev.top, height: ev.height, left: ev.left, width: ev.width, zIndex: ev.z }"
                                        :title="repeatMark(ev.task) ? `${ev.task.title} · ${repeatSummary(ev.task)}` : ev.task.title"
                                        @click="!viewingMember && editTask(ev.task)">
                                        <b>{{ repeatMark(ev.task) }}{{ ev.task.title }}</b>
                                        <!-- 规则摘要只在高块（≥ 90 分钟）显示：1 小时块挤三行会互相压字，短块看 title -->
                                        <span v-if="ev.tall && repeatMark(ev.task)" class="td-dev-rep">{{ repeatSummary(ev.task) }}</span>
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
                                    :class="[task.status, { overdue: isOverdue(task) && task.status !== 'done', preview: task.isOccurrence }]"
                                    :style="ganttBarStyleV2(task)" :draggable="!viewingMember && !task.isOccurrence"
                                    @dragstart="!viewingMember && !task.isOccurrence && onDragStart($event, task)"
                                    @click="!viewingMember && editTask(task.rootId ? { id: task.rootId } : task)">
                                    <span class="bar-title">{{ repeatMark(task) }}{{ task.title }}</span>
                                    <span v-if="isOverdue(task)" class="pct">逾期</span>
                                    <span v-else-if="task.status === 'done'" class="pct">100%</span>
                                    <span v-else-if="task.isOccurrence" class="pct">预览</span>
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
                                            :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done', preview: t.isOccurrence }]"
                                            :title="repeatMark(t) ? repeatSummary(t) : t.title"
                                            @click="!viewingMember && editTask(t)"><span class="txt">{{ repeatMark(t) }}{{ t.title }}</span><i v-if="seriesSeq(t)" class="td-mseq">{{ seriesSeq(t) }}</i></span>
                                    </div>
                                    <button v-if="monthMoreCount(wi, c) > 0" type="button" class="td-mmore"
                                        @click.stop="openDayPopover($event, week, c, ci)">+{{ monthMoreCount(wi, c) }} more</button>
                                </div>
                                <!-- 跨天任务条带：绝对定位在「日期数字行」下方，跨周只在实际首尾圆角 -->
                                <span v-for="b in week.bars" :key="b.key" class="td-mbar"
                                    :class="[b.task.status, { 'cont-left': b.contLeft, 'cont-right': b.contRight, 'is-hover': hoverBarKey === b.key, overdue: isOverdue(b.task) && b.task.status !== 'done', preview: b.task.isOccurrence }]"
                                    :style="{ left: b.left, width: b.width, top: (22 + b.lane * 18) + 'px' }"
                                    :title="b.task.title"
                                    @pointerenter="hoverBarKey = b.key"
                                    @pointerleave="hoverBarKey = ''"
                                    @click.stop="!viewingMember && editTask(b.task)"><span class="txt">{{ repeatMark(b.task) }}{{ b.task.title }}</span></span>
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
                            <div v-for="t in g.items" :key="t.id" class="td-litem"
                                :class="{ preview: t.isOccurrence }" @click="!viewingMember && editTask(t)">
                                <span class="stripe" :class="[t.status, { overdue: isOverdue(t) && t.status !== 'done' }]"></span>
                                <div class="lbody">
                                    <div class="nm">{{ repeatMark(t) }}{{ t.title }}</div>
                                    <div class="sub">
                                        {{ statusText(t.status) }} · {{ memberName(t.assignee) }}<template v-if="seriesSeq(t)"> · 第 {{ seriesSeq(t) }} 条</template>
                                    </div>
                                    <span v-if="repeatMark(t)" class="lrep">{{ repeatSummary(t) }}</span>
                                </div>
                                <Tag :tone="priorityTone(t.priority)">{{ priorityLabel(t.priority) }}</Tag>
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
                            <span class="t">{{ repeatMark(it) }}{{ it.title }}</span>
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
                    <!-- 任务引用：点开可复制「标题+链接」或「ID」 -->
                    <div v-if="!isCreating && editingTask.id" class="tdlg-id-wrap">
                        <button type="button" class="tdlg-id" title="复制任务引用" @click.stop="toggleCopyMenu">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                                <path d="M10 13a5 5 0 0 0 7.07 0l2.83-2.83a5 5 0 0 0-7.07-7.07L11 4.93" />
                                <path d="M14 11a5 5 0 0 0-7.07 0L4.1 13.83a5 5 0 0 0 7.07 7.07L13 19.07" />
                            </svg>
                            <span>ID: {{ editingTask.id }}</span>
                        </button>
                        <div v-if="copyMenuOpen" class="tdlg-copy-menu" @click.stop>
                            <button type="button" @click="copyTaskTitleLink">
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                                    <path d="M10 13a5 5 0 0 0 7.07 0l2.83-2.83a5 5 0 0 0-7.07-7.07L11 4.93" />
                                    <path d="M14 11a5 5 0 0 0-7.07 0L4.1 13.83a5 5 0 0 0 7.07 7.07L13 19.07" />
                                </svg>
                                复制标题和链接
                            </button>
                            <button type="button" @click="copyTaskId">
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                                    <rect x="3" y="5" width="18" height="14" rx="2" />
                                    <path d="M8 10h.01M12 10h.01M16 10h.01M8 14h8" />
                                </svg>
                                复制 ID
                            </button>
                        </div>
                    </div>
                    <Tag v-if="!isCreating" :tone="statusTone(editingTask.status)">{{ statusText(editingTask.status) }}</Tag>
                    <button class="tdlg-close" title="关闭" @click="closeModal">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
                            <path d="M6 6l12 12M18 6L6 18" />
                        </svg>
                    </button>
                </template>

                <!-- 左：表单栏；右：Markdown 编辑区 -->
                <div class="tdlg tdlg-body">
                    <div class="tdlg-side">
                            <!-- 已生成的重复实例：标明系列归属，可回到系列首条 -->
                            <div class="td-series-chip" v-if="!isCreating && editingTask.parentTaskId">
                                <span>↻ 周期任务 · 第 {{ seriesSeq(editingTask) }} 条</span>
                                <button type="button" class="link" @click="openSeriesRoot">查看系列</button>
                            </div>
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
                            </div>
                            <!-- 时间 · 重复（参考腾讯会议）：整组浅底。不重复时放全天 + 计划开始/截止，
                                 自定义时换成每 N 单位 / 发生于 / 结束于 —— 同一块设置不再拆成上下两处 -->
                            <section class="td-repeat-card">
                                <div class="td-repeat-card-head"><span class="dot"></span>时间 · 重复</div>
                                <!-- 全天：控制下面两个日期字段的粒度（勾选 = 只选日期，时刻留空）；周期性任务不显示 -->
                                <div class="allday-row" v-if="!repeatCustom">
                                    <label class="allday-toggle">
                                        <input type="checkbox" :checked="editingAllDay"
                                            @change="e => setEditingAllDay(e.target.checked)" />
                                        <span class="track"><span class="knob"></span></span>
                                        <span class="txt">全天</span>
                                    </label>
                                    <span class="fld-hint-inline">只选日期，不设具体时刻</span>
                                </div>
                                <!-- 跨天任务（选了重复但已有跨度）也需要能看见/修改起止，故一并保留 -->
                                <div class="fld-row" v-if="!repeatCustom || repeatSpan">
                                    <div class="form-field">
                                        <label>计划开始 <span class="required">*</span></label>
                                        <DatePicker :model-value="editingDateRange[0] || ''"
                                            :type="editingAllDay ? 'date' : 'datetime'"
                                            :format="editingAllDay ? 'MM-DD' : 'MM-DD HH:mm'"
                                            :value-format="editingAllDay ? 'YYYY-MM-DD' : 'YYYY-MM-DD HH:mm'"
                                            placeholder="计划开始" style="width: 100%"
                                            @update:model-value="v => onDatePart(0, v)" />
                                    </div>
                                    <div class="form-field">
                                        <label>截止 <span class="required">*</span></label>
                                        <DatePicker :model-value="editingDateRange[1] || ''"
                                            :type="editingAllDay ? 'date' : 'datetime'"
                                            :format="editingAllDay ? 'MM-DD' : 'MM-DD HH:mm'"
                                            :value-format="editingAllDay ? 'YYYY-MM-DD' : 'YYYY-MM-DD HH:mm'"
                                            placeholder="截止" style="width: 100%"
                                            @update:model-value="v => onDatePart(1, v)" />
                                    </div>
                                </div>
                                <div class="form-field">
                                    <label>重复</label>
                                    <select v-model="repeatCustom">
                                        <option value="">不重复</option>
                                        <option value="custom">自定义</option>
                                    </select>
                                </div>
                                <template v-if="repeatCustom">
                                <div class="form-field">
                                    <label>频率</label>
                                    <div class="td-repeat-row">
                                        <span class="td-repeat-prefix">每</span>
                                        <select v-model.number="repeatInterval" class="td-repeat-interval">
                                            <option v-for="n in repeatIntervalMax" :key="n" :value="n">{{ n }}</option>
                                        </select>
                                        <select v-model="repeatFreq" class="td-repeat-unit">
                                            <option v-for="opt in REPEAT_UNIT_OPTIONS" :key="opt.freq" :value="opt.freq">{{ opt.label }}</option>
                                        </select>
                                    </div>
                                    <div class="fld-hint" v-if="repeatFreq === 'daily'">从首个提醒起，每 {{ repeatInterval }} 天一条。</div>
                                    <div class="fld-hint warn" v-if="repeatFreq === 'weekdays'">周六/周日不提醒；周五之后直接跳到下周一。</div>
                                </div>
                                <div class="form-field" v-if="repeatFreq === 'weekly' && !repeatSpan">
                                    <label>发生于</label>
                                    <div class="td-weekday-picks">
                                        <button v-for="opt in WEEKDAY_PICKS" :key="opt.value" type="button"
                                            class="td-weekday-pick" :class="{ on: scheduledWeekday() === opt.value }"
                                            @click="setRepeatWeekdayDate(opt.value)">{{ opt.short }}</button>
                                    </div>
                                    <div class="fld-hint">点选后按今天起最近的该星期重算首个提醒（不会落到过去）。</div>
                                </div>
                                <div class="form-field" v-if="repeatFreq === 'monthly' && !repeatSpan">
                                    <label>发生于</label>
                                    <div class="td-repeat-row">
                                        <select v-model="monthlyMode" class="td-repeat-mode">
                                            <option value="date">日期</option>
                                            <option value="weekday">星期</option>
                                        </select>
                                        <template v-if="monthlyMode === 'weekday'">
                                            <select v-model.number="repeatOrdinal">
                                                <option v-for="opt in REPEAT_ORDINAL_OPTIONS" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
                                            </select>
                                            <select v-model.number="repeatWeekday">
                                                <option v-for="opt in REPEAT_WEEKDAY_OPTIONS" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
                                            </select>
                                        </template>
                                    </div>
                                    <div class="td-month-grid" v-if="monthlyMode === 'date'">
                                        <button v-for="d in MONTH_DAY_CELLS" :key="d" type="button"
                                            class="td-month-cell"
                                            :class="{ on: repeatMonthDay === d, out: d > repeatMonthDays }"
                                            :disabled="d > repeatMonthDays"
                                            @click="setRepeatMonthDay(d)">{{ d }}</button>
                                    </div>
                                    <div class="fld-hint" v-if="monthlyMode === 'date'">日期取自「计划开始」的日，点选会调整开始日；短月自动夹到月末。</div>
                                    <div class="fld-hint" v-else>
                                        锚点：{{ repeatAnchorLabel }}（{{ repeatPreview ? repeatPreview.anchor : '—' }}）· 保留当前实例相对锚点的提前/延后量
                                    </div>
                                </div>
                                <div class="form-field" v-if="!repeatSpan">
                                    <label>结束于</label>
                                    <div class="td-repeat-row">
                                        <select v-model="repeatEndMode" class="td-repeat-mode">
                                            <option value="never">永不</option>
                                            <option value="until">某天</option>
                                            <option value="count">次数</option>
                                        </select>
                                        <DatePicker v-if="repeatEndMode === 'until'" :model-value="repeatUntil"
                                            type="date" format="YYYY-MM-DD" value-format="YYYY-MM-DD" placeholder="结束日期"
                                            clearable style="flex: 2; min-width: 0"
                                            @update:model-value="v => (repeatUntil = v || '')" />
                                        <input v-else-if="repeatEndMode === 'count'" v-model.number="repeatCount"
                                            type="number" min="1" max="999" placeholder="总次数">
                                    </div>
                                    <div class="fld-hint" v-if="repeatEndMode === 'count'">含本条共 {{ repeatCount || 0 }} 条；填 1 等于不重复。</div>
                                    <div class="fld-hint" v-else-if="repeatEndMode === 'until'">最后一条不晚于 {{ repeatUntil || '—' }}，之后不再生成。</div>
                                    <div class="fld-hint warn" v-else>
                                        系列会一直生成，不随本条截止日（{{ editingTask.due || '—' }}）结束；要结束请选「某天」或「次数」。
                                    </div>
                                </div>
                                <div class="form-field" v-if="!repeatSpan">
                                    <label>提醒时间</label>
                                    <input type="time" v-model="repeatTime" class="td-repeat-time">
                                    <!-- 多选：可同时选「准时 + 提前 1 天」这类组合，再次点击取消 -->
                                    <div class="td-lead-chips">
                                        <button v-for="opt in REPEAT_LEAD_OPTIONS" :key="opt.key" type="button"
                                            class="td-lead-chip" :class="{ on: repeatLeadSelection.includes(opt.key) }"
                                            @click="toggleRepeatLead(opt.key)">{{ opt.label }}</button>
                                        <button v-if="repeatLeadLegacy" type="button" class="td-lead-chip on"
                                            @click="toggleRepeatLead(repeatLeadLegacyKey)">{{ repeatLeadLegacy }}</button>
                                    </div>
                                    <div class="fld-hint" v-if="repeatTodayPassed">
                                        今天 {{ repeatTodayPassed.time }} 已过，首个提醒顺延到 {{ repeatTodayPassed.remind }} {{ repeatTodayPassed.time }}
                                    </div>
                                    <div class="fld-hint">
                                        锚点 {{ repeatPreview ? repeatPreview.anchor : '—' }} · 首个提醒 {{ repeatPreview ? repeatPreview.remind + ' ' + repeatPreview.time : '—' }}（截止 +1 小时）· 提前量可多选
                                    </div>
                                    <div class="fld-hint warn" v-if="repeatLeadOverlap">
                                        提前 {{ repeatLead }} 天与周期间隔重叠，保存前请缩短提前量或拉长周期。
                                    </div>
                                </div>
                                <!-- 跨天任务：repeat 只决定提醒节奏，提醒时刻取「计划开始」的时刻 -->
                                <template v-else>
                                    <div class="fld-hint">
                                        任务持续 {{ repeatSpanDays }} 天（{{ editingTask.scheduled }} → {{ editingTask.due }}）：
                                        期内按上面的频率在 {{ editingTask.scheduledTime || '—' }} 提醒，时刻取自「计划开始」，不会生成新任务。
                                    </div>
                                    <div class="fld-hint warn" v-if="!editingTask.scheduledTime">
                                        持续期提醒需要具体时刻，请把「计划开始」改成带 HH:mm 的时间。
                                    </div>
                                </template>
                                <div class="fld-hint" v-if="!repeatSpan">完成或「跳过本次」后自动生成下一条实例（独立任务）。</div>
                            </template>
                            </section>
                            <!-- 多重提醒：相对计划开始时刻提前 N 分钟，可与到点提醒并存；周期性任务由「提前」承担 -->
                            <div class="form-field" v-if="!repeatCustom">
                                <label>提醒</label>
                                <div class="td-remind-chips">
                                    <button v-for="opt in REMINDER_PRESETS" :key="opt.minutes" type="button"
                                        class="td-remind-chip"
                                        :class="{ on: (editingTask.reminders || []).includes(opt.minutes) }"
                                        @click="toggleReminder(opt.minutes)">{{ opt.label }}</button>
                                </div>
                                <div class="fld-hint">相对计划开始时刻，无计划日期用截止时刻（无时刻按 09:00）。勾选后不再收系统默认的开始/截止/到期提醒。</div>
                            </div>
                            <!-- 邮件抄送：内联 token + 输入即下拉（Outlook 式），可录入外部邮箱联系人 -->
                            <div class="form-field">
                                <label>邮件抄送</label>
                                <CcTokenInput :model-value="editingTask.cc || []" :max="10"
                                    @update:model-value="editingTask.cc = $event" />
                                <div class="fld-hint">输入姓名 / 昵称 / 邮箱筛选，回车选中；目录里没有的邮箱可直接添加为「未激活」联系人（仅抄送，管理员可启用）。最多 10 人。</div>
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
                                style="margin-top: var(--sp-3);padding: var(--sp-2);border-radius: var(--r-sm);font-size: var(--fs-2);">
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
                    <!-- 删除范围：仅本条 / 本条及以后 / 整个系列（单日周期任务才显示；
                         跨天重复任务没有实例，范围无意义，「跳过本次」同理） -->
                    <select v-if="!isCreating && !repeatSpan && (editingTask.repeat || editingTask.parentTaskId)"
                        v-model="deleteScope" class="td-del-scope" title="删除范围">
                        <option value="one">仅删本条</option>
                        <option value="after">本条及以后</option>
                        <option value="series">整个系列</option>
                    </select>
                    <Button v-if="!isCreating" variant="danger"
                        @click="deleteTask(editingTask.id, deleteScope)">{{ deleteButtonText }}</Button>
                    <Button v-if="!isCreating && !repeatSpan && (editingTask.repeat || editingTask.parentTaskId)"
                        variant="secondary" title="跳过本次，直接生成下一条实例"
                        @click="skipEditingTask">跳过本次</Button>
                    <span class="spacer" style="flex: 1"></span>
                    <Button variant="secondary" @click="closeModal">取消</Button>
                    <Button variant="primary" @click="isCreating ? confirmCreate() : saveEdit()">{{ isCreating ? '创建' : '保存' }}</Button>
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
