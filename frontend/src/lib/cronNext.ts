// 5 段 cron（分 时 日 月 周）的下一次触发计算，语义对照 internal/schedule/scheduler.go
// 的 CronSpec.Matches / Next：Vixie cron 语义（dom 与 dow 均受限时取并集、7 归一为周日）、
// 支持 * / 逗号列表 / 区间 / 步进 / 英文别名。求值时区固定为服务器时区 UTC+8
// （与任务列表页脚注「按服务器时区（UTC+8）」同一口径）。

const OFFSET_MIN = 8 * 60 // UTC+8

interface CronSets {
  min: Set<number>
  hour: Set<number>
  dom: Set<number>
  mon: Set<number>
  dow: Set<number>
}

const DOW_NAMES: Record<string, number> = { sun: 0, mon: 1, tue: 2, wed: 3, thu: 4, fri: 5, sat: 6 }
const MON_NAMES: Record<string, number> = {
  jan: 1, feb: 2, mar: 3, apr: 4, may: 5, jun: 6,
  jul: 7, aug: 8, sep: 9, oct: 10, nov: 11, dec: 12,
}

function value(s: string, names?: Record<string, number>): number {
  const n = names?.[s.toLowerCase()] ?? Number(s)
  return Number.isInteger(n) ? n : NaN
}

// 单字段解析：逗号分隔的多段，每段 * / 区间(a-b) / 单值，可带 /step（与后端 parseField 一致）
function parseField(s: string, lo: number, hi: number, names?: Record<string, number>): Set<number> | null {
  const out = new Set<number>()
  for (const part of s.trim().split(',')) {
    if (!part) return null
    const [rangePart, stepPart] = part.split('/')
    let blo: number, bhi: number
    if (rangePart === '*' || rangePart === '') {
      blo = lo
      bhi = hi
    } else if (rangePart.includes('-')) {
      const [a, b] = rangePart.split('-')
      blo = value(a, names)
      bhi = value(b, names)
    } else {
      blo = value(rangePart, names)
      bhi = stepPart ? hi : blo
    }
    if (!Number.isInteger(blo) || !Number.isInteger(bhi) || blo < lo || bhi > hi || blo > bhi) return null
    const step = stepPart ? Number(stepPart) : 1
    if (!Number.isInteger(step) || step <= 0) return null
    for (let v = blo; v <= bhi; v += step) out.add(v)
  }
  return out.size ? out : null
}

export function parseCron(expr: string): CronSets | null {
  const f = expr.trim().split(/\s+/)
  if (f.length !== 5) return null
  const min = parseField(f[0], 0, 59)
  const hour = parseField(f[1], 0, 23)
  const dom = parseField(f[2], 1, 31)
  const mon = parseField(f[3], 1, 12, MON_NAMES)
  const dow = parseField(f[4], 0, 7, DOW_NAMES)
  if (!min || !hour || !dom || !mon || !dow) return null
  if (dow.has(7)) dow.add(0) // 7 与 0 同为周日
  return { min, hour, dom, mon, dow }
}

export interface CronNext {
  at: Date // 真实触发时刻（可用于 Date 展示）
  day: number // UTC+8 挂钟的 epoch 天序号（0 = 1970-01-01 周四）
  hour: number
  minute: number
  dow: number // 0 = 周日
}

// 下一次触发时刻；4 年内无匹配（含表达式非法）返回 null（与后端 Next 的探测上限一致）
export function cronNext(expr: string, from: Date = new Date()): CronNext | null {
  const spec = parseCron(expr)
  if (!spec) return null
  const domStar = spec.dom.size === 31
  const dowStar = spec.dow.size === 7
  const start = Math.floor(from.getTime() / 60000) + OFFSET_MIN // UTC+8 挂钟分钟序号
  const limit = start + 4 * 366 * 24 * 60
  let curDay = -1
  let dom = 0
  let mon = 0
  let dow = 0
  for (let m = start + 1; m <= limit; m++) {
    const day = Math.floor(m / 1440)
    if (day !== curDay) {
      curDay = day
      const d = new Date(day * 86400000)
      dom = d.getUTCDate()
      mon = d.getUTCMonth() + 1
      dow = (day + 4) % 7
    }
    // 月先筛，再按天粒度筛（Vixie 并集语义），不命中直接跳到下一天，省去逐分钟循环
    if (!spec.mon.has(mon)) {
      m = (day + 1) * 1440
      continue
    }
    let dayHit: boolean
    if (domStar && dowStar) dayHit = true
    else if (domStar) dayHit = spec.dow.has(dow)
    else if (dowStar) dayHit = spec.dom.has(dom)
    else dayHit = spec.dom.has(dom) || spec.dow.has(dow)
    if (!dayHit) {
      m = (day + 1) * 1440
      continue
    }
    const minute = m % 60
    const hour = Math.floor(m / 60) % 24
    if (!spec.hour.has(hour) || !spec.min.has(minute)) continue
    return { at: new Date((m - OFFSET_MIN) * 60000), day, hour, minute, dow }
  }
  return null
}

// 下次执行的展示文案（UTC+8 口径）：今天/明天/周X HH:mm，超过一周显示 MM-DD HH:mm
export function cronNextLabel(expr: string, now: Date = new Date()): string {
  const next = cronNext(expr, now)
  if (!next) return '—'
  const hhmm = `${String(next.hour).padStart(2, '0')}:${String(next.minute).padStart(2, '0')}`
  const today = Math.floor((Math.floor(now.getTime() / 60000) + OFFSET_MIN) / 1440)
  const diff = next.day - today
  if (diff === 0) return `今天 ${hhmm}`
  if (diff === 1) return `明天 ${hhmm}`
  if (diff > 1 && diff < 7) return `${'周日周一周二周三周四周五周六'.slice(next.dow * 2, next.dow * 2 + 2)} ${hhmm}`
  const d = new Date(next.day * 86400000)
  return `${String(d.getUTCMonth() + 1).padStart(2, '0')}-${String(d.getUTCDate()).padStart(2, '0')} ${hhmm}`
}
