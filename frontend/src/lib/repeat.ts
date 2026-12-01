// 重复任务（视图展开语义）：任务只存规则（repeat_rule），日历视图在取数时展开虚拟实例，
// 不生成真实任务行——完成状态、编辑、提醒都作用在基础任务上。
// 与 iOS 日历的「重复事件」对应：虚拟实例点击后打开基础任务弹窗。

export interface RepeatRule {
  /** daily | weekdays | weekly | monthly | yearly */
  freq: string
  /** 间隔倍数，默认 1 */
  interval?: number
  /** 截止日期（含当天），空 = 不设上限 */
  until?: string
}

/** 编辑弹窗「重复」下拉选项（原型 11 屏的预设） */
export const REPEAT_OPTIONS = [
  { freq: '', label: '不重复' },
  { freq: 'daily', label: '每天' },
  { freq: 'weekdays', label: '每个工作日' },
  { freq: 'weekly', label: '每周' },
  { freq: 'monthly', label: '每月' },
  { freq: 'yearly', label: '每年' },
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

/** 从基础日期按规则推算第 i 个实例；monthly/yearly 遇到不存在的日期（如 31 号遇短月）返回 null */
function occurrenceAt(base: Date, rule: RepeatRule, i: number): Date | null {
  const interval = Math.max(1, rule.interval || 1)
  switch (rule.freq) {
    case 'daily':
      return new Date(base.getTime() + i * interval * DAY_MS)
    case 'weekdays':
      return new Date(base.getTime() + i * DAY_MS)
    case 'weekly':
      return new Date(base.getTime() + i * interval * 7 * DAY_MS)
    case 'monthly': {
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
