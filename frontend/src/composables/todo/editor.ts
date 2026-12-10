// Todo 编辑弹窗域：创建/编辑/删除、日期区间、进度联动、关联文件、
// 快捷键与快速保存。从 useTodoApp 抽出并类型化；共享状态经 context 注入。
import { ref, computed, type Ref } from 'vue'
import { useRouter } from 'vue-router'
import { formatDate, newTaskId } from '../../lib/todoUtils'
import { baseName, extFromPath } from '../../lib/common'
import { openTabFn } from '../../stores/indexStore'
import { getTaskDetail } from '../../api/tasks'
import { confirmAction } from '../../lib/confirm'
import {
  REPEAT_FREQ_UNIT_CN, isSpanRepeat, leadOverlapDays, normalizeRepeatTask, normalizeSpanRepeatTask,
} from '../../lib/repeat'

export interface TodoEditorContext {
  tasks: Ref<any[]>
  currentUser: Ref<any>
  viewingMember: Ref<string | null>
  showModal: Ref<boolean>
  isCreating: Ref<boolean>
  editingTask: Ref<Record<string, any>>
  editingDateRange: Ref<string[]>
  activeTaskId: Ref<string | number | null>
  showToast: (msg: string, type?: string) => void
  applyMutation: (method: 'PATCH' | 'POST' | 'DELETE', task: any, changedFields: string[]) => Promise<boolean>
  /** 跳过本次重复任务：返回下一条实例 id（空串 = 规则已结束），失败返回 null */
  skipTask: (id: string | number) => Promise<string | null>
  /** 按范围删除（one / after / series）：返回删除条数，失败/冲突返回 null */
  deleteScopedTask: (id: string | number, scope: 'one' | 'after' | 'series') => Promise<number | null>
}

/** 编辑保存时的同步字段集（冲突对比卡按此全量展示） */
const EDIT_FIELDS = ['title', 'content', 'status', 'priority', 'scheduled', 'due',
  'scheduledTime', 'dueTime', 'progress', 'assignee', 'postponedCount', 'autoPostponed',
  'sortOrder', 'files', 'tags', 'reminders', 'cc', 'repeat']

/** Date → HH:mm（本地时区）；00:00 归一为空串，与 onEditingDateRangeChange 的约定一致 */
function timeOfDay(d: Date): string {
  const t = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  return t === '00:00' ? '' : t
}

export function createTodoEditor(ctx: TodoEditorContext) {
  const router = useRouter()

  // --- 编辑器状态 ---
  /** 各状态列顶部快速添加输入（按 status 索引） */
  const newTaskTitle = ref<Record<string, string>>({ todo: '', progress: '', done: '' })
  /** markdown-editor v-model（get/set editingTask.content） */
  const editingTaskContent = computed({
    get: () => ctx.editingTask.value.content || '',
    set: (val: string) => { ctx.editingTask.value = { ...ctx.editingTask.value, content: val } },
  })
  const showFilePicker = ref(false)

  const editingMaxDate = computed(() => formatDate(new Date()))

  // ========== 打开/关闭 ==========
  /** 新建任务：顶栏 / 侧栏 CTA / 象限加号共用，打开空表单（confirmCreate 落库）
   *  默认时间窗 = 当前时刻 → 一小时后（跨零点时截止日顺延到次日） */
  function createTask(status = 'todo', priority = 'medium'): boolean {
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return false
    }
    const now = new Date()
    const endAt = new Date(now.getTime() + 60 * 60 * 1000)
    const startDate = formatDate(now)
    const endDate = formatDate(endAt)
    const startTime = timeOfDay(now)
    const endTime = timeOfDay(endAt)
    ctx.isCreating.value = true
    ctx.editingTask.value = {
      id: null, // 创建时 id 为 null，confirmCreate 中分配
      title: '',
      content: '',
      status,
      priority,
      progress: 0,
      scheduled: startDate,
      due: endDate,
      scheduledTime: startTime,
      dueTime: endTime,
      assignee: String(ctx.currentUser.value.userId),
      postponedCount: 0,
      autoPostponed: false,
      tags: [],
      reminders: [],
      repeat: null,
    }
    ctx.editingDateRange.value = [
      `${startDate} ${startTime || '00:00'}`,
      `${endDate} ${endTime || '00:00'}`,
    ]
    ctx.showModal.value = true
    return true
  }

  /** 从状态列输入框创建：预填标题后打开弹窗 */
  function addTask(status: string) {
    const title = (newTaskTitle.value[status] || '').trim()
    if (!title) return
    if (!createTask(status)) return
    ctx.editingTask.value = { ...ctx.editingTask.value, title }
  }

  /** 编辑已有任务：先拉详情（content 不随列表下发），成功后再弹窗；
   *  失败不弹窗，避免无正文的任务对象进入保存链路 */
  async function editTask(task: any) {
    if (ctx.viewingMember.value) return
    let full = task
    try {
      const data = await getTaskDetail(task.id)
      if (data?.task) full = data.task
    } catch {
      ctx.showToast('加载任务详情失败，请重试', 'error')
      return
    }
    ctx.isCreating.value = false
    ctx.editingTask.value = { ...full }
    // 初始化日期时间区间选择器（datetimerange：YYYY-MM-DD HH:mm）并保证 scheduled <= due；
    // 无精确时间的任务回填 00:00 占位（提交时 00:00 归一为空 = 无精确提醒）
    if (full.scheduled && full.due) {
      const start = full.scheduled <= full.due ? full.scheduled : full.due
      const end = full.scheduled <= full.due ? full.due : full.scheduled
      const startT = start === full.scheduled ? (full.scheduledTime || '00:00') : (full.dueTime || '00:00')
      const endT = start === full.scheduled ? (full.dueTime || '00:00') : (full.scheduledTime || '00:00')
      ctx.editingDateRange.value = [start + ' ' + startT, end + ' ' + endT]
      ctx.editingTask.value.scheduled = start
      ctx.editingTask.value.due = end
    } else {
      ctx.editingDateRange.value = []
    }
    ctx.showModal.value = true
  }

  /** 关闭弹窗：清除 showModal + activeTaskId（否则再次点击同一任务 watch 不触发） */
  function closeModal() {
    ctx.showModal.value = false
    ctx.activeTaskId.value = null
  }

  // ========== 日期区间与进度联动 ==========
  // datetimerange（YYYY-MM-DD HH:mm）→ 日期 + 时刻字段拆分。
  // 约定：时刻 00:00 视为未指定精确提醒（存空串），避免无时间任务
  // 回填 00:00 后整点触发无意义的提醒风暴。
  function onEditingDateRangeChange(dates: string[] | null) {
    const split = (dt: string) => ({
      date: dt.slice(0, 10),
      time: dt.length > 10 && dt.slice(11, 16) !== '00:00' ? dt.slice(11, 16) : '',
    })
    if (dates && dates.length === 2) {
      const s = split(dates[0])
      const e = split(dates[1])
      ctx.editingTask.value.scheduled = s.date
      ctx.editingTask.value.due = e.date
      ctx.editingTask.value.scheduledTime = s.time
      ctx.editingTask.value.dueTime = e.time
    } else {
      ctx.editingTask.value.scheduled = null
      ctx.editingTask.value.due = null
      ctx.editingTask.value.scheduledTime = ''
      ctx.editingTask.value.dueTime = ''
    }
  }

  /** 全天任务：两个时刻都为空（与日历「全天」区的判定一致）。
   *  没有独立的 allDay 字段，全靠时刻是否为空表达，所以开关只操作时刻。 */
  const editingAllDay = computed(() => {
    const t = ctx.editingTask.value
    return !!t && !t.scheduledTime && !t.dueTime
  })

  /** 按当前任务重拼选择器绑定值：全天用纯日期串，否则带 HH:mm。 */
  function syncEditingDateRange() {
    const t = ctx.editingTask.value
    if (!t || !t.scheduled || !t.due) {
      ctx.editingDateRange.value = []
      return
    }
    ctx.editingDateRange.value = editingAllDay.value
      ? [t.scheduled, t.due]
      : [`${t.scheduled} ${t.scheduledTime || '00:00'}`, `${t.due} ${t.dueTime || '00:00'}`]
  }

  /** 全天开关：勾上清空两个时刻；取消时补默认时刻——否则选择器回填 00:00 归一后
   *  仍然是全天，用户会以为开关失效。 */
  function setEditingAllDay(on: boolean) {
    const t = ctx.editingTask.value
    if (!t) return
    if (on) {
      t.scheduledTime = ''
      t.dueTime = ''
    } else {
      if (!t.scheduledTime) t.scheduledTime = '09:00'
      if (!t.dueTime) t.dueTime = '18:00'
    }
    syncEditingDateRange()
  }

  /** 进度改 100 → 状态置已完成；从 100 调低且状态已完成 → 回退进行中 */  function setEditingProgress(p: number) {
    ctx.editingTask.value.progress = p
    if (p === 100) {
      ctx.editingTask.value.status = 'done'
    } else if (ctx.editingTask.value.status === 'done') {
      ctx.editingTask.value.status = 'progress'
    }
  }

  // ========== 保存/创建/删除 ==========
  /** 周期规则校验：提醒时间必填、次数/结束日期不与首个提醒矛盾、提前量不得压过周期。
   *  原型要求「保存前阻断并解释」，所以这里返回可读文案而不是静默截断。 */
  function validateRepeat(t: Record<string, any>): string {
    const rule = t.repeat
    if (!rule) return ''
    // 跨天任务：repeat 只管「持续期内重复提醒」，提醒时刻来自计划开始，次数/结束日期/提前量都不适用
    if (isSpanRepeat(t)) {
      return t.scheduledTime ? '' : '跨天任务的重复提醒需要具体时刻，请把「计划开始」改成带 HH:mm 的时间'
    }
    if (!t.scheduledTime) return '周期任务必须有提醒时间（默认 09:00）'
    if (rule.count === 1) return '次数为 1 等于不重复，请改为「不重复」或把次数调到 2 以上'
    if (rule.until && t.scheduled && rule.until < t.scheduled) return '结束日期不能早于首个提醒，请调整'
    const over = leadOverlapDays(rule, t.scheduled || '', t.reminders || [])
    if (over) {
      const unit = REPEAT_FREQ_UNIT_CN[rule.freq] || '周期'
      return `提前 ${over} 天与「每 ${rule.interval || 1} ${unit}」的周期重叠，请缩短提前量或拉长周期`
    }
    return ''
  }

  /** 创建/保存校验（返回错误提示，空串通过） */
  function validateEditing(): string {
    const t = ctx.editingTask.value
    if (!t.scheduled) return '请选择计划日期'
    if (!t.due) return '请选择截止日期'
    if (t.scheduled > t.due) return '计划日期不能晚于截止日期'
    return validateRepeat(t)
  }

  function confirmCreate() {
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return
    }
    // 单日周期任务：开始/截止由规则推出首个实例；跨天任务保留用户填的跨度，只留频率
    if (isSpanRepeat(ctx.editingTask.value)) normalizeSpanRepeatTask(ctx.editingTask.value)
    else normalizeRepeatTask(ctx.editingTask.value)
    const err = validateEditing()
    if (err) { ctx.showToast(err, 'error'); return }
    const task = {
      id: newTaskId(),
      title: ctx.editingTask.value.title,
      content: ctx.editingTask.value.content || '',
      status: ctx.editingTask.value.status,
      priority: ctx.editingTask.value.priority || 'medium',
      progress: ctx.editingTask.value.progress || 0,
      assignee: ctx.editingTask.value.assignee || String(ctx.currentUser.value.userId),
      due: ctx.editingTask.value.due,
      scheduled: ctx.editingTask.value.scheduled,
      // 精确时刻/标签/多重提醒必须随创建一起下发，否则新建任务会丢失表单里填的值
      scheduledTime: ctx.editingTask.value.scheduledTime || '',
      dueTime: ctx.editingTask.value.dueTime || '',
      tags: ctx.editingTask.value.tags || [],
      reminders: ctx.editingTask.value.reminders || [],
      // 抄送必须随创建一起下发，否则新建任务会丢失选中的抄送人
      cc: ctx.editingTask.value.cc || [],
      repeat: ctx.editingTask.value.repeat || null,
      createdAt: formatDate(new Date()),
      confirmedDate: null,
      postponedFrom: null,
      postponedCount: 0,
      autoPostponed: false,
      files: ctx.editingTask.value.files || [],
    }
    ctx.tasks.value.push(task)
    newTaskTitle.value[ctx.editingTask.value.status] = ''
    ctx.showModal.value = false
    ctx.applyMutation('POST', task, [])
    ctx.showToast('任务已创建', 'success')
  }

  async function saveEdit() {
    if (ctx.viewingMember.value) return
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return
    }
    const err = validateEditing()
    if (err) { ctx.showToast(err, 'error'); return }
    // 跨天重复任务：清掉隐藏的系列字段（until/count/byDay/提前量），只留频率
    normalizeSpanRepeatTask(ctx.editingTask.value)
    const updatedTask = { ...ctx.editingTask.value }
    if (updatedTask.status === 'done') {
      updatedTask.confirmedDate = formatDate(new Date())
    }
    const idx = ctx.tasks.value.findIndex(t => t.id === updatedTask.id)
    if (idx !== -1) {
      const prev = ctx.tasks.value[idx]
      // 已生成实例改规则：影响本条及之后，先确认（规则没变则静默保存）
      const ruleChanged = JSON.stringify(prev?.repeat ?? null) !== JSON.stringify(updatedTask.repeat ?? null)
      if (prev?.parentTaskId && ruleChanged) {
        const ok = await confirmAction({
          title: '修改周期规则',
          message: '只影响本条及之后，已完成的前几条不变。',
          confirmText: '继续保存',
        })
        if (!ok) return
      }
      ctx.tasks.value.splice(idx, 1, updatedTask)
      ctx.applyMutation('PATCH', updatedTask, EDIT_FIELDS)
      ctx.showToast('任务已更新', 'success')
    }
    closeModal()
  }

  /** 快速保存（Ctrl+S）：保存但不关闭弹窗 */
  function quickSaveEdit() {
    if (ctx.viewingMember.value) return
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return
    }
    const err = validateEditing()
    if (err) { ctx.showToast(err, 'error'); return }
    normalizeSpanRepeatTask(ctx.editingTask.value)
    const updatedTask = { ...ctx.editingTask.value }
    if (updatedTask.status === 'done') {
      updatedTask.confirmedDate = formatDate(new Date())
    }
    const idx = ctx.tasks.value.findIndex(t => t.id === updatedTask.id)
    if (idx !== -1) {
      ctx.tasks.value.splice(idx, 1, updatedTask)
      ctx.applyMutation('PATCH', updatedTask, EDIT_FIELDS)
      ctx.showToast('任务已保存', 'success')
    }
  }

  /** 删除任务：周期任务按范围删（one / after / series），先二次确认并说清影响面 */
  async function deleteTask(id: string | number, scope: 'one' | 'after' | 'series' = 'one') {
    if (ctx.viewingMember.value) return
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return
    }
    const target = ctx.tasks.value.find(t => String(t.id) === String(id))
    if (target && (target.repeat || target.parentTaskId)) {
      const root = target.parentTaskId || String(target.id)
      const series = ctx.tasks.value.filter(t => String(t.id) === String(root) || String(t.parentTaskId) === String(root))
      // 「本条及以后」按计划日比较（与后端一致）：本条 + 同系列里不早于它的
      const affected = scope === 'one'
        ? [target]
        : series.filter(t => String(t.id) === String(id) || (t.scheduled || '') >= (target.scheduled || ''))
      const count = affected.length
      const doneCount = affected.filter(t => t.status === 'done').length
      const ok = await confirmAction({
        title: scope === 'one' ? '删除周期任务' : scope === 'after' ? '删除本条及以后' : '删除整个系列',
        message: scope === 'one'
          ? '只删除这一条，后续实例不受影响。'
          : scope === 'after'
            ? `将删除本条及之后的 ${count} 条${doneCount ? `（含已完成 ${doneCount} 条）` : ''}，更早的实例保留。`
            : `将删除整个系列共 ${count} 条${doneCount ? `（含已完成 ${doneCount} 条）` : ''}。`,
        confirmText: '删除',
        danger: true,
      })
      if (!ok) return
    }
    // 删首条会提升新首条、批量删除会改多行 → 一律由服务端处理并整体重拉
    const deleted = await ctx.deleteScopedTask(id, scope)
    if (deleted === null) return
    closeModal()
    ctx.showToast(scope === 'one' ? '任务已删除' : `已删除 ${deleted} 条`, 'warning')
  }

  /** 跳过本次（仅重复任务）：服务端生成下一条并删除当前实例，本地整体重拉 */
  async function skipEditingTask() {
    if (ctx.viewingMember.value) return
    const id = ctx.editingTask.value.id
    const t = ctx.editingTask.value
    if (id == null || (!t.repeat && !t.parentTaskId)) return
    closeModal()
    const nextID = await ctx.skipTask(id)
    if (nextID === null) return
    if (!nextID) {
      ctx.showToast('已跳过本次（重复已结束）', 'success')
      return
    }
    // 下一条的提醒时间对用户是「我下次什么时候被提醒」，从重拉后的列表里取（原型要求带时间）
    const next = ctx.tasks.value.find(x => String(x.id) === String(nextID))
    const when = next ? `${next.scheduled || ''}${next.scheduledTime ? ' ' + next.scheduledTime : ''}` : ''
    ctx.showToast(`已跳过本次，已生成下一条${when ? ' ' + when : ''}`, 'success')
  }

  // ========== 关联文件（todo ↔ file 联动） ==========
  function removeEditingFile(i: number) {
    (ctx.editingTask.value.files || []).splice(i, 1)
  }

  /** 关联文件 chip 点击 → 文件浏览页新 tab 打开（openTabFn 由 useIndexApp 注册） */
  function openLinkedFile(path: string) {
    const name = baseName(path)
    if (openTabFn) openTabFn(path, name, extFromPath(name), 0)
    router.push('/file')
  }

  function openFilePicker() {
    showFilePicker.value = true
  }

  /** FilePickerModal 确认：批量追加（去重、上限 20） */
  function confirmPickFiles(paths: string[]) {
    const files = ctx.editingTask.value.files || (ctx.editingTask.value.files = [])
    let added = 0
    for (const p of paths || []) {
      if (files.includes(p)) continue
      if (files.length >= 20) { ctx.showToast('关联文件最多 20 个', 'error'); break }
      files.push(p)
      added++
    }
    showFilePicker.value = false
    if (added) ctx.showToast(`已添加 ${added} 个关联文件`)
  }

  return {
    // state
    newTaskTitle, showFilePicker,
    // computed
    editingTaskContent, editingMaxDate,
    // 打开/关闭
    addTask, createTask, editTask, closeModal,
    // 日期与进度联动
    onEditingDateRangeChange, setEditingProgress,
    // 全天开关
    editingAllDay, setEditingAllDay, syncEditingDateRange,
    // 保存
    confirmCreate, saveEdit, quickSaveEdit, deleteTask, skipEditingTask,
    // 关联文件
    removeEditingFile, openLinkedFile, openFilePicker, confirmPickFiles,
  }
}
