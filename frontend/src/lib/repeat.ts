// 重复任务（视图展开语义）：任务只存规则（repeat_rule），日历视图在取数时展开虚拟实例，
// 不生成真实任务行——完成状态、编辑、提醒都作用在基础任务上。
// 与 iOS 日历的「重复事件」对应：虚拟实例点击后打开基础任务弹窗。

export interface RepeatByDay {
  /** 1=周一 … 7=周日（RFC 5545） */
  weekday: number
  /** 1=当月第一个，-1=最后一个；省略 = 第一个 */
  ordinal?: number
}

export interface RepeatRule {
  /** daily | weekdays | weekly | monthly | yearly */
  freq: string
  /** 间隔倍数，默认 1 */
  interval?: number
  /** 结束日期（含当天，等价 Calendar 的 endDate），空 = 不设上限 */
  until?: string
  /** 总次数（含首条），0/省略 = 不设上限 */
  count?: number
  /** monthly 下指定第 N 个星期 X，如每月第一个周五 = [{weekday:5, ordinal:1}] */
  byDay?: RepeatByDay[]
  /** 提前天数（0/缺省 = 准时）；锚点 = scheduled + leadDays */
  leadDays?: number
}

/**
 * 系列 id：自动生成的实例带 parentTaskId（指向系列首条），系列首条为自身 id。
 * 日历展开只从系列首条出发，已生成的真实实例按日期去重（真实任务优先）。
 */
export function seriesId(task: { id: string | number; parentTaskId?: string }): string {
  return String(task.parentTaskId || task.id)
}

/** 「每月第 N 个」序数选项：-1 = 当月最后一个 */
export const REPEAT_ORDINAL_OPTIONS = [
  { value: 1, label: '第一个' },
  { value: 2, label: '第二个' },
  { value: 3, label: '第三个' },
  { value: 4, label: '第四个' },
  { value: 5, label: '第五个' },
  { value: -1, label: '最后一个' },
]

/** 星期选项（RFC 5545：1=周一 … 7=周日，与 Date.getDay() 差一天） */
export const REPEAT_WEEKDAY_OPTIONS = [
  { value: 1, label: '周一' },
  { value: 2, label: '周二' },
  { value: 3, label: '周三' },
  { value: 4, label: '周四' },
  { value: 5, label: '周五' },
  { value: 6, label: '周六' },
  { value: 7, label: '周日' },
]

/** 频率单位（腾讯会议式「每 N [单位]」）；weekdays = 每 N 个工作日 */
export const REPEAT_UNIT_OPTIONS = [
  { freq: 'daily', label: '日' },
  { freq: 'weekly', label: '周' },
  { freq: 'monthly', label: '月' },
  { freq: 'yearly', label: '年' },
  { freq: 'weekdays', label: '工作日' },
]

/** 「发生于」星期选择：周日…周六（腾讯会议顺序），value 为 RFC 星期 */
export const WEEKDAY_PICKS = [
  { value: 7, short: '周日' },
  { value: 1, short: '周一' },
  { value: 2, short: '周二' },
  { value: 3, short: '周三' },
  { value: 4, short: '周四' },
  { value: 5, short: '周五' },
  { value: 6, short: '周六' },
]

const DAY_MS = 86400000

function parseDate(s: string): Date | null {
  if (!s) return null
  const d = new Date(s + 'T00:00:00')
  return isNaN(d.getTime()) ? null : d
}

function fmt(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** 某月第 ordinal 个 weekday（1=周一…7=周日）；该月没有（如第五个周五）返回 null */
function monthlyAnchor(year: number, month: number, entry: RepeatByDay): Date | null {
  const ordinal = entry.ordinal || 1
  const jsWeekday = entry.weekday % 7 // 7=周日 → 0，与 Date.getDay() 对齐
  if (ordinal > 0) {
    const first = new Date(year, month, 1)
    const delta = (jsWeekday - first.getDay() + 7) % 7
    const got = new Date(year, month, 1 + delta + (ordinal - 1) * 7)
    return got.getMonth() === month ? got : null
  }
  const last = new Date(year, month + 1, 0)
  const delta = (last.getDay() - jsWeekday + 7) % 7
  const got = new Date(year, month, last.getDate() - delta + (ordinal + 1) * 7)
  return got.getMonth() === month ? got : null
}

/**
 * 在 base 前后 3 个月内找最近的「第 N 个星期 X」锚点。
 * 取最近而非当月：这样「非农日提前一周」（base = 锚点 - 7 天）能落到正确月份。
 */
function nearestMonthlyAnchor(base: Date, byDay: RepeatByDay[]): { date: Date; entry: RepeatByDay } | null {
  let best: { date: Date; entry: RepeatByDay } | null = null
  let bestDiff = Infinity
  for (let m = -1; m <= 2; m++) {
    const month = new Date(base.getFullYear(), base.getMonth() + m, 1)
    for (const entry of byDay) {
      const a = monthlyAnchor(month.getFullYear(), month.getMonth(), entry)
      if (!a) continue
      const diff = Math.abs(Math.round((base.getTime() - a.getTime()) / DAY_MS))
      if (diff < bestDiff) { best = { date: a, entry }; bestDiff = diff }
    }
  }
  return best
}

/** 从基础日期按规则推算第 i 个实例；monthly/yearly 遇到不存在的日期（如 31 号遇短月）返回 null */
function occurrenceAt(base: Date, rule: RepeatRule, i: number): Date | null {
  const interval = Math.max(1, rule.interval || 1)
  switch (rule.freq) {
    case 'daily':
      return new Date(base.getTime() + i * interval * DAY_MS)
    case 'weekdays': {
      // 「每 N 个工作日」：逐日步进并跳过周末，与服务端一致
      const d = new Date(base.getTime())
      for (let stepped = 0; stepped < i * interval;) {
        d.setDate(d.getDate() + 1)
        if (d.getDay() !== 0 && d.getDay() !== 6) stepped++
      }
      return d
    }
    case 'weekly':
      return new Date(base.getTime() + i * interval * 7 * DAY_MS)
    case 'monthly': {
      // BYDAY：每月第 N 个星期 X，保留当前实例相对锚点的日差（与服务端生成逻辑一致）
      if (rule.byDay?.length) {
        if (i === 0) return new Date(base.getTime())
        const near = nearestMonthlyAnchor(base, rule.byDay)
        if (!near) return null
        const offsetDays = Math.round((base.getTime() - near.date.getTime()) / DAY_MS)
        let month = new Date(near.date.getFullYear(), near.date.getMonth(), 1)
        for (let cycle = 0; cycle < 12; cycle++) {
          month = new Date(month.getFullYear(), month.getMonth() + interval, 1)
          const a = monthlyAnchor(month.getFullYear(), month.getMonth(), near.entry)
          if (!a) continue
          return new Date(a.getFullYear(), a.getMonth(), a.getDate() + offsetDays)
        }
        return null
      }
      const d = new Date(base.getFullYear(), base.getMonth() + i * interval, base.getDate())
      return d.getDate() === base.getDate() ? d : null
    }
    case 'yearly': {
      const d = new Date(base.getFullYear() + i * interval, base.getMonth(), base.getDate())
      return d.getDate() === base.getDate() ? d : null
    }
    default:
      return null
  }
}

/** 任务是否带重复规则 */
export function isRepeatTask(task: { repeat?: RepeatRule | null } | null | undefined): boolean {
  return !!(task?.repeat && task.repeat.freq)
}

/**
 * 跨天任务（due 晚于 scheduled）的 repeat 是「持续期内重复提醒」，不是系列：
 * 任务本身已覆盖这几天，完成/跳过都不生成下一条实例。
 */
export function isSpanRepeat(
  task: { repeat?: RepeatRule | null; scheduled?: string; due?: string } | null | undefined,
): boolean {
  return isRepeatTask(task) && !!task!.scheduled && !!task!.due && task!.due > task!.scheduled
}

/**
 * 跨天重复任务写入前归一：repeat 只保留频率（提醒时刻取自计划开始），
 * 系列专属的 until/count/byDay/leadDays 与「提前量」reminders 一律清掉，
 * 避免隐藏字段继续生效（跨度本身已经决定了结束时间与提醒节奏）。
 */
export function normalizeSpanRepeatTask(task: {
  repeat?: RepeatRule | null
  scheduled?: string
  due?: string
  reminders?: number[]
}): void {
  if (!isSpanRepeat(task)) return
  const r = task.repeat!
  task.repeat = { freq: r.freq, interval: r.interval }
  task.reminders = []
}

function weekdayLabel(n?: number): string {
  return REPEAT_WEEKDAY_OPTIONS.find(o => o.value === n)?.label || ''
}

function ordinalLabel(n?: number): string {
  return REPEAT_ORDINAL_OPTIONS.find(o => o.value === (n || 1))?.label || '第一个'
}

/** 频率单位文案（规则摘要与保存校验共用一套，避免两处各写一份中文） */
export const REPEAT_FREQ_UNIT_CN: Record<string, string> = {
  daily: '日', weekdays: '工作日', weekly: '周', monthly: '月', yearly: '年',
}

/** 「每月第一个周五」锚点文案（弹窗的锚点提示与规则摘要共用）；没有 byDay 时退回「每月 N 日」 */
export function repeatMonthlyAnchor(rule: RepeatRule | null | undefined, scheduled = ''): string {
  if (rule?.byDay?.length) {
    return `每月${ordinalLabel(rule.byDay[0].ordinal)}${weekdayLabel(rule.byDay[0].weekday)}`
  }
  const d = parseDate(scheduled)
  return d ? `每月 ${d.getDate()} 日` : '每月'
}

/** 标题前的重复标记：系列首条（repeat）与已生成实例（parentTaskId）都算，返回空串表示普通任务 */
export function repeatMark(task: { repeat?: RepeatRule | null; parentTaskId?: string } | null | undefined): string {
  return isRepeatTask(task) || task?.parentTaskId ? '↻ ' : ''
}

/** 提前量压过周期间隔时返回最大提前天数（0 = 不冲突）：行内警告与保存前校验共用同一判定。
 *  多选档位时看最大档（最早的提醒），不是只看最小档 leadDays。 */
export function leadOverlapDays(
  rule: RepeatRule | null | undefined,
  scheduled = '',
  reminders: number[] = [],
): number {
  if (!rule) return 0
  const lead = effectiveLeadDays(rule, scheduled)
  const extra = reminders.length ? Math.max(...reminders) / 1440 : 0
  const max = lead + extra
  return max > 0 && max >= periodDays(rule) ? Math.ceil(max) : 0
}

/**
 * 规则一句话摘要（日历块 / 列表项 / 看板卡片共用，避免各处各写一套）：
 * 「每周五 · 20:00」「每月第一个周五 · 提前 7 天 · 20:00」「每 1 个工作日 · 09:30 · 跳过周末」。
 * monthly 按日期、yearly 需要具体日期，取自 opts.scheduled；opts.time 为提醒时刻。
 */
export function formatRepeatSummary(
  rule: RepeatRule | null | undefined,
  opts: { scheduled?: string; time?: string; reminders?: number[] } = {},
): string {
  if (!rule?.freq) return ''
  const interval = Math.max(1, rule.interval || 1)
  const sched = parseDate(opts.scheduled || '')
  const parts: string[] = []
  switch (rule.freq) {
    case 'daily':
      parts.push(interval === 1 ? '每天' : `每 ${interval} 天`)
      break
    case 'weekdays':
      parts.push(interval === 1 ? '每个工作日' : `每 ${interval} 个工作日`)
      break
    case 'weekly': {
      const wd = opts.scheduled ? weekdayOfDate(opts.scheduled) : 0
      if (interval === 1) parts.push(`每周${wd ? weekdayLabel(wd) : ''}`)
      else parts.push(`每 ${interval} 周`, wd ? weekdayLabel(wd) : '')
      break
    }
    case 'monthly':
      parts.push(repeatMonthlyAnchor(rule, opts.scheduled))
      break
    case 'yearly':
      parts.push(sched ? `每年 ${sched.getMonth() + 1} 月 ${sched.getDate()} 日` : '每年')
      break
    default:
      return ''
  }
  // 提前量可多选：天档由 leadDays 表达，其余档看在 reminders 里的偏移；
  // reminders 里最小档为 0，对应「提前 leadDays 天」（leadDays = 0 时才是「准时」）。
  const lead = rule.leadDays || 0
  const extras: string[] = []
  for (const off of opts.reminders || []) {
    if (off === 0) {
      if (lead > 0) extras.push(`提前 ${lead} 天`)
      continue
    }
    extras.push(off % 1440 === 0 ? `提前 ${lead + off / 1440} 天` : `提前 ${off} 分钟`)
  }
  if (extras.length) parts.push(extras.join(' + '))
  else if (lead > 0) parts.push(`提前 ${lead} 天`)
  if (rule.freq === 'weekdays') parts.push('跳过周末')
  if (rule.until) parts.push(`至 ${rule.until}`)
  if (rule.count) parts.push(`共 ${rule.count} 次`)
  if (opts.time) parts.push(opts.time)
  return parts.filter(Boolean).join(' · ')
}

/**
 * 展开 [from, to] 区间内的实例起始日期（含基础日期本身）。
 * weekdays 只保留周一至周五；until 之后不再产生实例；最多迭代 1000 次防止死循环。
 */
export function expandRepeatDates(
  task: { scheduled?: string; repeat?: RepeatRule | null },
  from: string,
  to: string,
): string[] {
  const rule = task.repeat
  const base = parseDate(task.scheduled || '')
  const fromD = parseDate(from)
  const toD = parseDate(to)
  if (!isRepeatTask(task) || !base || !fromD || !toD) return []
  const until = parseDate(rule!.until || '')
  const out: string[] = []
  for (let i = 0; i < 1000; i++) {
    if (rule!.count && i >= rule!.count) break // 总次数用尽
    const d = occurrenceAt(base, rule!, i)
    if (!d) continue // 不存在的日期（短月 31 号）跳过，继续下一个周期
    if (d > toD) break
    if (until && d > until) break
    if (rule!.freq === 'weekdays' && (d.getDay() === 0 || d.getDay() === 6)) continue
    if (d < fromD || d < base) continue
    out.push(fmt(d))
  }
  return out
}

/** 实例结束日期 = 实例起始 + 基础任务跨度天数（跨天任务） */
export function occurrenceEnd(startDate: string, spanDays: number): string {
  const d = parseDate(startDate)
  if (!d) return startDate
  d.setDate(d.getDate() + Math.max(0, spanDays))
  return fmt(d)
}

/** 日期平移（天数为负即前移），用于跨天实例的区间回看 */
export function shiftDate(date: string, days: number): string {
  const d = parseDate(date)
  if (!d) return date
  d.setDate(d.getDate() + days)
  return fmt(d)
}

/** 日期的星期（RFC 5545：1=周一 … 7=周日）；非法日期返回 0 */
export function weekdayOfDate(date: string): number {
  const d = parseDate(date)
  if (!d) return 0
  return d.getDay() === 0 ? 7 : d.getDay()
}

/** 同周（周一开头）内目标星期的日期，用于「发生于 周X」反推计划开始日 */
/** 日期的「日」（1-31）；非法日期返回 0 */
export function dayOfMonthOf(date: string): number {
  const d = parseDate(date)
  return d ? d.getDate() : 0
}

/** 日期所在月的天数（28-31） */
export function monthDaysOf(date: string): number {
  const d = parseDate(date)
  if (!d) return 31
  return new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()
}

/** 同月内改到第 day 天（超出月长夹到月末），用于「发生于 日期」网格 */
export function monthDayDateOf(date: string, day: number): string {
  const d = parseDate(date)
  if (!d) return date
  const last = new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()
  return fmt(new Date(d.getFullYear(), d.getMonth(), Math.min(Math.max(day, 1), last)))
}

/** 日期 + HH:mm 推后 N 分钟；返回新日期与时刻（00:00 归一为空串，与 00:00=全天 的约定一致） */
export function addMinutes(dateStr: string, hhmm: string, minutes: number): { date: string; time: string } {
  const d = parseDate(dateStr)
  if (!d) return { date: dateStr, time: hhmm }
  const [h, m] = (hhmm || '00:00').split(':').map(Number)
  d.setHours(h || 0, m || 0, 0, 0)
  d.setMinutes(d.getMinutes() + minutes)
  const time = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  return { date: fmt(d), time: time === '00:00' ? '' : time }
}

/** 从 from（含）起第一个指定星期的日期 */
export function nextWeekdayOnOrAfter(from: string, weekday: number): string {
  const wd = weekdayOfDate(from)
  if (!wd) return from
  return shiftDate(from, (weekday - wd + 7) % 7)
}

/** 从 from（含）起第一个「当月第 day 天」的日期；本月已过则下月（短月夹到月末） */
export function nextMonthDayOnOrAfter(from: string, day: number): string {
  const d = parseDate(from)
  if (!d) return from
  const candidate = monthDayDateOf(from, day)
  if (candidate >= from) return candidate
  const nextMonthFirst = fmt(new Date(d.getFullYear(), d.getMonth() + 1, 1))
  return monthDayDateOf(nextMonthFirst, day)
}

/**
 * 从 from（含）起第一个满足规则的日期。weekly 的星期、monthly「按日期」的日
 * 都取自 base（当前计划开始日）——模型里这两个模式没有独立字段。
 */
export function firstRepeatDate(rule: RepeatRule, base: string, from: string): string {
  const b = parseDate(base) || parseDate(from)
  const f = parseDate(from)
  if (!b || !f) return from
  switch (rule.freq) {
    case 'daily':
      return from
    case 'weekdays': {
      let d = from
      for (let i = 0; i < 7 && [0, 6].includes(new Date(d + 'T00:00:00').getDay()); i++) d = shiftDate(d, 1)
      return d
    }
    case 'weekly':
      return nextWeekdayOnOrAfter(from, weekdayOfDate(base) || weekdayOfDate(from))
    case 'monthly': {
      if (rule.byDay?.length) {
        for (let i = 0; i <= 24; i++) {
          const month = new Date(f.getFullYear(), f.getMonth() + i, 1)
          for (const entry of rule.byDay) {
            const a = monthlyAnchor(month.getFullYear(), month.getMonth(), entry)
            if (a && fmt(a) >= from) return fmt(a)
          }
        }
        return from
      }
      return nextMonthDayOnOrAfter(from, dayOfMonthOf(base) || dayOfMonthOf(from))
    }
    case 'yearly': {
      const month = b.getMonth()
      const day = b.getDate()
      const build = (year: number) => {
        const last = new Date(year, month + 1, 0).getDate()
        return fmt(new Date(year, month, Math.min(day, last)))
      }
      let year = f.getFullYear()
      let candidate = build(year)
      if (candidate < from) candidate = build(++year)
      return candidate
    }
    default:
      return from
  }
}

/** 一个重复周期的天数（用于校验提前量，避免与下一条重叠） */
export function periodDays(rule: RepeatRule): number {
  const interval = Math.max(1, rule.interval || 1)
  switch (rule.freq) {
    case 'daily': return interval
    case 'weekdays': return interval * 7
    case 'weekly': return 7 * interval
    case 'monthly': return 28 * interval
    case 'yearly': return 365 * interval
    default: return 1
  }
}

/**
 * 提前天数：显式 leadDays 优先；monthly+byDay 的老数据没有 leadDays，
 * 按「最近锚点 − 提醒日」反推，保证编辑旧任务时显示正确。
 */
export function effectiveLeadDays(rule: RepeatRule, scheduled: string): number {
  if (rule.leadDays && rule.leadDays > 0) return rule.leadDays
  if (!rule.byDay?.length || !scheduled) return 0
  const base = parseDate(scheduled)
  if (!base) return 0
  const near = nearestMonthlyAnchor(base, rule.byDay)
  if (!near) return 0
  const diff = Math.round((near.date.getTime() - base.getTime()) / DAY_MS)
  return diff > 0 ? diff : 0
}

/** 锚点日期 = 提醒日 + 提前天数 */
export function anchorOf(scheduled: string, leadDays: number): string {
  return shiftDate(scheduled, leadDays)
}

/**
 * 首个实例（创建时用）：返回锚点与提醒日。
 * 提醒日不早于今天；落在今天但时刻已过则顺延一个周期。
 */
export function firstRepeatInstance(
  rule: RepeatRule,
  base: string,
  from: string,
  timeStr: string,
  now = new Date(),
): { anchor: string; remind: string } {
  const lead = effectiveLeadDays(rule, base || from)
  const today = fmt(now)
  const nowHM = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`
  let anchor = firstRepeatDate(rule, shiftDate(base || from, lead), from)
  for (let i = 0; i < 60; i++) {
    const remind = shiftDate(anchor, -lead)
    if (remind > today || (remind === today && (!timeStr || timeStr > nowHM))) {
      return { anchor, remind }
    }
    const next = occurrenceAt(parseDate(anchor)!, rule, 1)
    if (!next) return { anchor, remind }
    anchor = fmt(next)
  }
  return { anchor, remind: shiftDate(anchor, -lead) }
}

/**
 * 创建周期性任务前归一化时间窗（编辑弹窗里开始/截止已隐藏）：
 * - 时刻缺省 09:00
 * - 首个实例 = 从今天起第一个匹配锚点 − 提前天数（今天但时刻已过则顺延）
 * - 截止 = 开始 + 1 小时（跨零点顺延到次日）
 */
export function normalizeRepeatTask(
  task: { repeat?: RepeatRule | null; scheduled?: string; due?: string; scheduledTime?: string; dueTime?: string },
  now = new Date(),
): void {
  const rule = task.repeat
  if (!rule) return
  const today = fmt(now)
  if (!task.scheduledTime) task.scheduledTime = '09:00'
  const inst = firstRepeatInstance(rule, task.scheduled || today, today, task.scheduledTime, now)
  task.scheduled = inst.remind
  const end = addMinutes(inst.remind, task.scheduledTime, 60)
  task.due = end.date
  task.dueTime = end.time
}
