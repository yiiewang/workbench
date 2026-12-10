// Todo 日历/甘特域：周导航、日期格任务、甘特轨道打包、日历拖放。
// 从 useTodoApp 抽出并类型化；共享状态经 context 注入。
import { ref, computed, type Ref } from 'vue'
import { getWeekStart, getWeekNumber, formatDate, newTaskId } from '../../lib/todoUtils'
import { isTaskVisible } from '../../lib/todoTags'
import { expandRepeatDates, isRepeatTask, occurrenceEnd, seriesId, shiftDate } from '../../lib/repeat'

/** 日历视图：日 / 周甘特 / 月 / 列表（原型 10a / 10 / 10b / 10c） */
/**
 * 任务在日历上的实际结束日。
 * 已完成的任务收窄到「完成当天」——哪怕原定截止在 5 天后，也不该继续铺到那天。
 * 完成时间缺失（老数据/未完成）时退回 due || scheduled。
 */
export function taskSpanEnd(t: any): string {
  const start = t.scheduled || ''
  const fallback = t.due || start
  if (t.status !== 'done' || !t.completedAt) return fallback
  const doneDay = String(t.completedAt).slice(0, 10)
  if (doneDay.length !== 10) return fallback
  // 有截止：取 due 与完成日的较早者；无截止：直接收到完成日
  const end = t.due ? (t.due < doneDay ? t.due : doneDay) : doneDay
  // 数据异常（完成日早于开始日）时不要把跨度拉成负的
  return start && end < start ? start : end
}

export type TodoCalView = 'day' | 'week' | 'month' | 'list'

/** 周视图日期表头（周一开头） */
export const CAL_WEEKDAYS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']

/** 周日开头（日/列表视图的「周X」标签与 Date.getDay() 对齐） */
const WEEKDAY_NAMES = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

export interface TodoCalendarContext {
  tasks: Ref<any[]>
  currentUser: Ref<any>
  viewingMember: Ref<string | null>
  /** 侧栏标签显隐筛选（被取消勾选的标签不参与视图取数） */
  hiddenTags: Ref<string[]>
  /** 看板域的拖拽中任务 id（跨域共享：日历 drop 复位） */
  draggingTaskId: Ref<string | number | null>
  showToast: (msg: string, type?: string) => void
  applyMutation: (method: 'PATCH' | 'POST' | 'DELETE', task: any, changedFields: string[]) => Promise<boolean>
}

export function createTodoCalendar(ctx: TodoCalendarContext) {
  // --- 日历状态 ---
  const currentWeekStart = ref<Date>(getWeekStart(new Date()))
  const calView = ref<TodoCalView>('week')
  const currentMonthStart = ref<Date>(toMonthStart(new Date()))
  const currentDate = ref<Date>(toDayStart(new Date()))
  const calendarDragOverDate = ref<string | null>(null)
  /** 日历格内联快速添加的标题输入（按日期索引） */
  const newTaskForDate = ref<Record<string, string>>({})

  function toMonthStart(d: Date): Date {
    return new Date(d.getFullYear(), d.getMonth(), 1)
  }

  function toDayStart(d: Date): Date {
    const c = new Date(d)
    c.setHours(0, 0, 0, 0)
    return c
  }

  function setCalView(v: TodoCalView) {
    calView.value = v
  }

  // ========== computed ==========
  const calTitle = computed(() => {
    const ws = currentWeekStart.value
    return `${ws.getFullYear()}年 第${getWeekNumber(ws)}周`
  })

  const weekDays = computed(() => {
    const result: { name: string; month: number; date: number; dateStr: string; isToday: boolean; isWeekend: boolean }[] = []
    const weekdayNames = ['一', '二', '三', '四', '五', '六', '日']
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    for (let i = 0; i < 7; i++) {
      const d = new Date(currentWeekStart.value)
      d.setDate(d.getDate() + i)
      result.push({
        name: weekdayNames[i],
        month: d.getMonth() + 1,
        date: d.getDate(),
        dateStr: formatDate(d),
        isToday: formatDate(d) === formatDate(today),
        isWeekend: d.getDay() === 0 || d.getDay() === 6,
      })
    }
    return result
  })

  /** 当前周内可见的甘特任务：真实任务 + 重复系列在本周展开的预览实例。
   *  预览实例 id 加 `@日期` 后缀保证轨内 key 唯一；已生成实例按日期去重；首条自身那天仍按真实条渲染。 */
  const ganttTasks = computed(() => {
    const ws = currentWeekStart.value
    const we = new Date(ws)
    we.setDate(we.getDate() + 6)
    const wsStr = formatDate(ws)
    const weStr = formatDate(we)
    const out: any[] = []
    for (const t of ctx.tasks.value) {
      if (!isTaskVisible(t, ctx.hiddenTags.value)) continue
      if (!t.scheduled) continue
      const end = taskSpanEnd(t)
      // 跨天任务的 repeat 是「跨度内重复提醒」，不产生新实例：按普通跨天任务画一条即可
      if (isRepeatTask(t) && !t.parentTaskId && end === t.scheduled) {
        const span = 0
        const real = realInstanceDates.value.get(seriesId(t))
        // 跨天实例可能开始于上周：从 ws 前推 span 天起算，避免漏掉延续到本周的那一段
        const from = span ? shiftDate(wsStr, -span) : wsStr
        for (const occ of expandRepeatDates(t, from, weStr)) {
          if (real?.has(occ)) continue
          const occEnd = occurrenceEnd(occ, span)
          if (occ > weStr || occEnd < wsStr) continue
          if (occ === t.scheduled) { out.push(t); continue }
          out.push({
            ...t,
            id: `${t.id}@${occ}`,
            rootId: String(t.id),
            scheduled: occ,
            due: occEnd,
            occDate: occ,
            isOccurrence: true,
          })
        }
        continue
      }
      if (t.scheduled <= weStr && end >= wsStr) out.push(t)
    }
    return out
  })

  const ganttTaskCount = computed(() => ganttTasks.value.length)

  /** 甘特图行打包：时间不重叠的任务贪心分配到同一轨道 */
  const ganttTracks = computed(() => {
    const list = ganttTasks.value
    if (!list.length) return []
    const sorted = [...list].sort((a, b) => {
      const aStart = a.scheduled || ''
      const bStart = b.scheduled || ''
      if (aStart !== bStart) return aStart.localeCompare(bStart)
      return taskSpanEnd(a).localeCompare(taskSpanEnd(b))
    })
    const tracks: { tasks: any[]; lastEnd: string }[] = []
    for (const task of sorted) {
      const taskStart = task.scheduled || ''
      const taskEnd = taskSpanEnd(task)
      let placed = false
      for (const track of tracks) {
        if (track.lastEnd < taskStart) {
          track.tasks.push(task)
          track.lastEnd = taskEnd
          placed = true
          break
        }
      }
      if (!placed) {
        tracks.push({ tasks: [task], lastEnd: taskEnd })
      }
    }
    return tracks.map(t => t.tasks)
  })

  // ========== getters ==========
  /** 指定日期格的任务（未完成且 scheduled..due 覆盖该日） */
  function getTasksForDate(dateStr: string): any[] {
    return ctx.tasks.value.filter(t => {
      if (!isTaskVisible(t, ctx.hiddenTags.value)) return false
      if (t.status === 'done') return false
      if (!t.scheduled) return false
      const end = taskSpanEnd(t)
      return dateStr >= t.scheduled && dateStr <= end
    })
  }

  /** 甘特条定位样式：在 7 列日期区域内按百分比定位 */
  function ganttBarStyleV2(task: any): { left: string; width: string; maxWidth: string } {
    const ws = currentWeekStart.value
    const we = new Date(ws)
    we.setDate(we.getDate() + 6)
    const start = new Date(task.scheduled + 'T00:00:00')
    // 已完成的条只画到完成当天：结束日统一走 taskSpanEnd
    const spanEnd = taskSpanEnd(task) || task.scheduled
    const end = new Date(spanEnd + 'T00:00:00')
    const visStart = start < ws ? ws : start
    const visEnd = end > we ? we : end
    const startDay = Math.round((visStart.getTime() - ws.getTime()) / 86400000)
    const endDay = Math.round((visEnd.getTime() - ws.getTime()) / 86400000)
    // CSS % 相对父容器总宽度统一除以 7；bar 两侧留 gap 使相邻任务有视觉间隔
    const GAP_PCT = 0.4
    const leftPct = (startDay / 7) * 100 + GAP_PCT
    const daySpan = Math.min(endDay, 6) - startDay + 1
    const widthPct = Math.max((daySpan / 7) * 100 - GAP_PCT * 2, 2)
    return {
      left: leftPct.toFixed(1) + '%',
      width: widthPct.toFixed(1) + '%',
      maxWidth: (100 - leftPct).toFixed(1) + '%',
    }
  }

  // ========== 周导航 ==========
  function changeWeek(delta: number) {
    const d = new Date(currentWeekStart.value)
    d.setDate(d.getDate() + delta * 7)
    currentWeekStart.value = d
  }

  function goToThisWeek() {
    currentWeekStart.value = getWeekStart(new Date())
  }

  // ========== 月视图（原型 10b） ==========
  const monthTitle = computed(() => {
    const d = currentMonthStart.value
    return `${d.getFullYear()} 年 ${d.getMonth() + 1} 月`
  })

  /**
   * 已生成实例的日期索引：seriesId → Set<YYYY-MM-DD>。
   * 重复任务完成/跳过时服务端会插入下一条真实任务（parentTaskId 指向系列首条），
   * 日历展开时同系列同日期以真实任务为准，避免「虚拟预览 + 真实实例」重复显示。
   */
  const realInstanceDates = computed(() => {
    const m = new Map<string, Set<string>>()
    for (const t of ctx.tasks.value) {
      if (!t.parentTaskId) continue
      const key = seriesId(t)
      if (!m.has(key)) m.set(key, new Set())
      m.get(key)!.add(t.scheduled || '')
    }
    return m
  })

  /** 系列序号表（实例 id → 第几条，首条不登记）：一次分组排序，避免每个 chip 各排一遍 */
  const seriesSeqMap = computed(() => {
    const map = new Map<string, number>()
    const groups = new Map<string, any[]>()
    for (const t of ctx.tasks.value) {
      if (!t.parentTaskId) continue
      const root = String(t.parentTaskId)
      const list = groups.get(root) || []
      list.push(t)
      groups.set(root, list)
    }
    for (const [root, list] of groups) {
      const rootTask = ctx.tasks.value.find(t => String(t.id) === root)
      const series = (rootTask ? [rootTask, ...list] : list)
        .sort((a, b) => (a.scheduled || '').localeCompare(b.scheduled || ''))
      series.forEach((t, i) => {
        if (String(t.id) !== root) map.set(String(t.id), i + 1)
      })
    }
    return map
  })

  /** 重复实例在系列内的序号（按计划日升序，1-based）；系列首条/一次性任务返回 0 */
  function seriesSeq(task: any): number {
    if (!task?.parentTaskId) return 0
    return seriesSeqMap.value.get(String(task.id)) || 0
  }

  /** 覆盖指定日期的任务（含重复任务的展开实例；实例复用基础任务 id，点击即编辑基础任务） */
  function getTasksCoveringDate(dateStr: string): any[] {
    const out: any[] = []
    for (const t of ctx.tasks.value) {
      if (!isTaskVisible(t, ctx.hiddenTags.value)) continue
      if (!t.scheduled) continue
      const end = taskSpanEnd(t)
      // 跨天任务的 repeat 只表示「跨度内重复提醒」，不展开实例：走下面按跨度覆盖的通用分支
      if (isRepeatTask(t) && !t.parentTaskId && end === t.scheduled) {
        const real = realInstanceDates.value.get(seriesId(t))
        for (const occ of expandRepeatDates(t, dateStr, dateStr)) {
          if (real?.has(occ)) continue
          if (dateStr === occ) {
            out.push({ ...t, scheduled: occ, due: occ, occDate: occ, isOccurrence: occ !== t.scheduled })
          }
        }
        continue
      }
      if (dateStr >= t.scheduled && dateStr <= end) out.push(t)
    }
    return out.sort((a, b) => (a.status === 'done' ? 1 : 0) - (b.status === 'done' ? 1 : 0))
  }

  /** 月视图 6×7 网格（周一开头），补位日期 inMonth=false */
  const monthCells = computed(() => {
    const first = currentMonthStart.value
    const gridStart = getWeekStart(first)
    const todayStr = formatDate(new Date())
    const cells: {
      dateStr: string; day: number; inMonth: boolean; isToday: boolean; isWeekend: boolean; tasks: any[]
    }[] = []
    for (let i = 0; i < 42; i++) {
      const d = new Date(gridStart)
      d.setDate(d.getDate() + i)
      const dateStr = formatDate(d)
      cells.push({
        dateStr,
        day: d.getDate(),
        inMonth: d.getMonth() === first.getMonth(),
        isToday: dateStr === todayStr,
        isWeekend: d.getDay() === 0 || d.getDay() === 6,
        tasks: getTasksCoveringDate(dateStr),
      })
    }
    return cells
  })

  function changeMonth(delta: number) {
    const d = currentMonthStart.value
    currentMonthStart.value = toMonthStart(new Date(d.getFullYear(), d.getMonth() + delta, 1))
  }

  /** 月视图按周分行的布局数据（对齐 frontend/prototype/todo-month.html）：
   *  跨天任务画成横向连续条带，跨周按周切段；同周最多 3 道，超出部分计入当日 `hiddenBars`，
   *  单元格固定高度，chip 按实测可用高度决定展示几个，其余折叠为「+N more」（点击看当日全部任务）。 */
  const MAX_MONTH_LANES = 3
  const MONTH_LANE_H = 18

  const monthWeeks = computed(() => {
    const cells = monthCells.value
    const weeks: {
      days: { dateStr: string; day: number; inMonth: boolean; isToday: boolean; isWeekend: boolean; chips: any[]; hiddenBars: number }[]
      bars: { key: string; task: any; lane: number; left: string; width: string; contLeft: boolean; contRight: boolean }[]
      allBars: { key: string; task: any; lane: number; startIdx: number; endIdx: number }[]
      /** 条带层高度（px），单元格据此留顶部内边距 */
      band: number
    }[] = []
    for (let w = 0; w < 6; w++) {
      const slice = cells.slice(w * 7, w * 7 + 7)
      if (!slice.length) continue
      const weekStart = slice[0].dateStr
      const weekEnd = slice[6].dateStr
      const days = slice.map(c => ({
        dateStr: c.dateStr, day: c.day, inMonth: c.inMonth,
        isToday: c.isToday, isWeekend: c.isWeekend, chips: [] as any[], hiddenBars: 0,
      }))
      const barMap = new Map<string, any>()
      slice.forEach((c, idx) => {
        for (const t of c.tasks) {
          if (!(t.due && t.scheduled && t.due > t.scheduled)) {
            days[idx].chips.push(t)
            continue
          }
          const key = `${t.id}@${t.scheduled}`
          const bar = barMap.get(key)
          if (bar) bar.endIdx = idx
          else barMap.set(key, {
            key, task: t, startIdx: idx, endIdx: idx, lane: 0,
            contLeft: t.scheduled < weekStart, contRight: t.due > weekEnd,
          })
        }
      })
      // 渲染优先级：跨度长的排前面（5 天 → 4 天 → …），同跨度按开始位置；
      // 这样长任务永远占最上面几道，短的才落到 +N more 里
      const sorted = [...barMap.values()]
        .sort((a, b) => (b.endIdx - b.startIdx) - (a.endIdx - a.startIdx) || a.startIdx - b.startIdx)
      // 贪心分道：同周内不重叠的条带共道，重叠的往下叠一层
      const laneEnds: number[] = []
      for (const b of sorted) {
        let lane = laneEnds.findIndex(end => end < b.startIdx)
        if (lane === -1) {
          lane = laneEnds.length
          laneEnds.push(-1)
        }
        laneEnds[lane] = b.endIdx
        b.lane = lane
      }
      const shown = sorted.filter(b => b.lane < MAX_MONTH_LANES)
      const bars = shown.map(b => {
        const span = b.endIdx - b.startIdx + 1
        // 与单日 chip 共用单元格左右各 6px 内边距，避免条带贴边、视觉不齐
        return {
          ...b,
          left: `calc(${((b.startIdx / 7) * 100).toFixed(3)}% + 6px)`,
          width: `calc(${((span / 7) * 100).toFixed(3)}% - 12px)`,
        }
      })
      // 被折叠的条带按「覆盖到的日期」逐日计数；chip 的折叠数由视图层按实测行高计算
      days.forEach((d, idx) => {
        d.hiddenBars = sorted.filter(b => b.lane >= MAX_MONTH_LANES && b.startIdx <= idx && b.endIdx >= idx).length
      })
      const laneCount = Math.min(laneEnds.length, MAX_MONTH_LANES)
      weeks.push({
        days,
        bars,
        allBars: sorted,
        band: laneCount ? laneCount * MONTH_LANE_H + 2 : 0,
      })
    }
    return weeks
  })

  function goToThisMonth() {
    currentMonthStart.value = toMonthStart(new Date())
  }

  // ========== 列表视图（原型 10c） ==========
  /** 未来 7 天按日分组（无安排日期略过）；多日任务归到 scheduled 当天 */
  const listDays = computed(() => {
    const start = new Date()
    start.setHours(0, 0, 0, 0)
    const groups: { dateStr: string; label: string; weekday: string; monthDay: string; items: any[] }[] = []
    for (let i = 0; i < 7; i++) {
      const d = new Date(start)
      d.setDate(d.getDate() + i)
      const dateStr = formatDate(d)
      const items: any[] = []
      for (const t of ctx.tasks.value) {
        if (!isTaskVisible(t, ctx.hiddenTags.value)) continue
        // 跨天任务的 repeat 只表示「跨度内重复提醒」，按普通多日任务归到计划开始那天
        if (isRepeatTask(t) && !t.parentTaskId && (!t.due || t.due === t.scheduled)) {
          const real = realInstanceDates.value.get(seriesId(t))
          if (t.scheduled && expandRepeatDates(t, dateStr, dateStr).length && !real?.has(dateStr)) {
            items.push({ ...t, isOccurrence: dateStr !== t.scheduled })
          }
          continue
        }
        if ((t.scheduled || t.due) === dateStr) items.push(t)
      }
      items.sort((a, b) => (a.status === 'done' ? 1 : 0) - (b.status === 'done' ? 1 : 0))
      if (!items.length) continue
      groups.push({
        dateStr,
        label: i === 0 ? '今天' : i === 1 ? '明天' : WEEKDAY_NAMES[d.getDay()],
        weekday: WEEKDAY_NAMES[d.getDay()],
        monthDay: `${d.getMonth() + 1} 月 ${d.getDate()} 日`,
        items,
      })
    }
    return groups
  })

  const listTitle = computed(() => {
    const start = new Date()
    start.setHours(0, 0, 0, 0)
    const end = new Date(start)
    end.setDate(end.getDate() + 6)
    return `${start.getMonth() + 1} 月 ${start.getDate()} 日 — ${end.getMonth() + 1} 月 ${end.getDate()} 日`
  })

  // ========== 日视图（原型 10a） ==========
  const dayTitle = computed(() => {
    const d = currentDate.value
    return `${d.getMonth() + 1} 月 ${d.getDate()} 日 · ${WEEKDAY_NAMES[d.getDay()]}`
  })

  function changeDay(delta: number) {
    const d = new Date(currentDate.value)
    d.setDate(d.getDate() + delta)
    currentDate.value = toDayStart(d)
  }

  function goToToday() {
    currentDate.value = toDayStart(new Date())
  }

  /** "HH:mm" → 当日分钟数；空/非法返回 null（00:00 已在编辑域归一为空串） */
  function timeToMinutes(t?: string): number | null {
    if (!t) return null
    const [h, m] = t.split(':').map(Number)
    if (Number.isNaN(h) || Number.isNaN(m)) return null
    return h * 60 + m
  }

  const dayTasks = computed(() => getTasksCoveringDate(formatDate(currentDate.value)))

  /** 全天区：该日任务中没有任何精确时刻 */
  const dayAllDay = computed(() => dayTasks.value.filter(t => !t.scheduledTime && !t.dueTime))

  /** 时间轴事件：34px/小时网格内按分钟百分比定位。
   *  跨天任务按「当天」裁剪——开始日到当天 24:00、中间日整天、结束日从 00:00 起，
   *  并标记 clippedTop/clippedBottom，模板用虚线边提示「还在延续」。
   *  重叠排布参考 iOS 日历：横跨整个重叠簇的事件占满整宽沉在底层，
   *  其余事件在其右侧区域等分排布、叠在上层（不做「按条数均分全部宽度」）。 */
  const dayTimed = computed(() => {
    const dayStr = formatDate(currentDate.value)
    const seen = new Set<string>()
    const out: {
      task: any; startMin: number; endMin: number; top: string; height: string
      label: string; clippedTop: boolean; clippedBottom: boolean
      /** 块足够高（≥ 90 分钟）时展示状态/优先级/标签/负责人/摘要等补充信息 */
      tall: boolean
      left: string; width: string; z: number
    }[] = []
    for (const t of dayTasks.value) {
      const s = timeToMinutes(t.scheduledTime)
      if (seen.has(String(t.id))) continue
      seen.add(String(t.id))
      const e = timeToMinutes(t.dueTime)
      if (s == null && e == null) continue
      const endDate = taskSpanEnd(t)
      const clippedTop = t.scheduled < dayStr
      const clippedBottom = endDate > dayStr
      let startMin = s ?? Math.max((e ?? 60) - 60, 0)
      let endMin = e != null && e > startMin ? e : startMin + 60
      if (clippedTop) startMin = 0
      if (clippedBottom) endMin = 1440
      if (endMin <= startMin) endMin = Math.min(startMin + 60, 1440)
      const startLabel = clippedTop
        ? `${t.scheduled.slice(5)} ${t.scheduledTime || ''}`.trim()
        : (t.scheduledTime || '')
      const endLabel = clippedBottom
        ? `至 ${endDate.slice(5)} ${t.dueTime || ''}`.trim()
        : (t.dueTime || '')
      out.push({
        task: t,
        startMin,
        endMin,
        top: ((startMin / 1440) * 100).toFixed(2) + '%',
        height: Math.max(((endMin - startMin) / 1440) * 100, 100 / 1440).toFixed(2) + '%',
        label: [startLabel, endLabel].filter(Boolean).join(' – '),
        clippedTop,
        clippedBottom,
        tall: endMin - startMin >= 90,
        left: '0%',
        width: '100%',
        z: 2,
      })
    }
    out.sort((a, b) => a.startMin - b.startMin || b.endMin - a.endMin)

    // 重叠簇内一律按泳道等分（互不重叠、标题都能读）：iOS 参考图里「长事件沉底」的
    // 做法依赖长短事件在竖直方向错开，本应用大量是整天裁剪的跨天任务（跨度完全相同），
    // 沉底会导致标题压字，因此不采用。
    let cluster: typeof out = []
    let clusterEnd = 0
    const layoutCluster = () => {
      if (!cluster.length) return
      const laneEnds: number[] = []
      const laneOf = new Map<any, number>()
      for (const ev of cluster) {
        let lane = laneEnds.findIndex(end => end <= ev.startMin)
        if (lane === -1) {
          lane = laneEnds.length
          laneEnds.push(0)
        }
        laneEnds[lane] = ev.endMin
        laneOf.set(ev, lane)
      }
      const laneCount = laneEnds.length
      const laneWidth = 100 / laneCount
      for (const ev of cluster) {
        const lane = laneOf.get(ev)!
        ev.left = (lane * laneWidth).toFixed(2) + '%'
        ev.width = laneWidth.toFixed(2) + '%'
        ev.z = 2
      }
      cluster = []
    }
    for (const ev of out) {
      if (cluster.length && ev.startMin >= clusterEnd) layoutCluster()
      cluster.push(ev)
      clusterEnd = cluster.length === 1 ? ev.endMin : Math.max(clusterEnd, ev.endMin)
    }
    layoutCluster()
    return out
  })

  /** 时间轴刻度（模板循环用） */
  const dayHours = Array.from({ length: 24 }, (_, h) => String(h).padStart(2, '0') + ':00')

  /** 顶栏范围文案（日/月/列表各取本视图标题） */
  const calRangeTitle = computed(() => {
    if (calView.value === 'day') return dayTitle.value
    if (calView.value === 'month') return monthTitle.value
    if (calView.value === 'list') return listTitle.value
    return calTitle.value
  })

  /** 当前视图可见任务数 */
  const calVisibleCount = computed(() => {
    if (calView.value === 'day') return dayTasks.value.length
    if (calView.value === 'month') {
      return monthCells.value.reduce((sum, c) => sum + (c.inMonth ? c.tasks.length : 0), 0)
    }
    if (calView.value === 'list') return listDays.value.reduce((sum, g) => sum + g.items.length, 0)
    return ganttTaskCount.value
  })

  // ========== 日历拖放 ==========
  function onCalendarDragOver(dateStr: string) {
    if (ctx.viewingMember.value) return
    calendarDragOverDate.value = dateStr
  }

  function onCalendarDragLeave() {
    if (ctx.viewingMember.value) return
    calendarDragOverDate.value = null
  }

  function onCalendarDrop(e: DragEvent, dateStr: string) {
    e.preventDefault()
    const bail = () => {
      calendarDragOverDate.value = null
      ctx.draggingTaskId.value = null
    }
    if (ctx.viewingMember.value) {
      ctx.showToast('查看他人日程时不可编辑', 'warning')
      bail()
      return
    }
    const today = formatDate(new Date())
    if (dateStr < today) {
      ctx.showToast('无法将任务安排到过往日期', 'error')
      bail()
      return
    }
    const taskId = e.dataTransfer!.getData('taskId')
    if (!taskId) return
    const task = ctx.tasks.value.find(t => String(t.id) === taskId)
    if (task) {
      task.scheduled = dateStr
      task.postponedFrom = null
      task.postponedCount = 0
      task.confirmedDate = null
      task.autoPostponed = false
      ctx.applyMutation('PATCH', task, ['scheduled', 'due', 'postponedFrom', 'postponedCount', 'confirmedDate', 'autoPostponed'])
      ctx.showToast(`已安排到 ${dateStr}`, 'success')
    }
    bail()
  }

  /** 日历格内联快速添加（当日在格内输入标题） */
  function addTaskToCalendar(dateStr: string) {
    if (!ctx.currentUser.value) {
      ctx.showToast('请先填写用户信息', 'error')
      return
    }
    const title = (newTaskForDate.value[dateStr] || '').trim()
    if (!title) return
    const task = {
      id: newTaskId(),
      title,
      status: 'progress',
      priority: 'medium',
      progress: 0,
      assignee: String(ctx.currentUser.value.userId),
      due: dateStr,
      scheduled: dateStr,
      createdAt: formatDate(new Date()),
      confirmedDate: null,
      postponedFrom: null,
      postponedCount: 0,
      autoPostponed: false,
    }
    ctx.tasks.value.push(task)
    newTaskForDate.value[dateStr] = ''
    ctx.applyMutation('POST', task, [])
    ctx.showToast('任务已添加到日历', 'success')
  }

  return {
    // state
    currentWeekStart, calendarDragOverDate, newTaskForDate, calView, currentMonthStart, currentDate,
    // computed
    calTitle, weekDays, ganttTasks, ganttTaskCount, ganttTracks,
    monthTitle, monthCells, monthWeeks, listDays, listTitle, calRangeTitle, calVisibleCount,
    dayTitle, dayTasks, dayAllDay, dayTimed, dayHours,
    // getters & actions
    getTasksForDate, ganttBarStyleV2, changeWeek, goToThisWeek,
    setCalView, changeMonth, goToThisMonth, getTasksCoveringDate, seriesSeq,
    changeDay, goToToday,
    onCalendarDragOver, onCalendarDragLeave, onCalendarDrop, addTaskToCalendar,
  }
}
