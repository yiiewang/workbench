// ============================================================
// 编排 Definition 的结构化编辑工具（可视化编辑器用）。
//
// 只改「结构」：步骤增删 / 改 id / 改 needs / 改 uses / 改 with。
// 顶层其它字段（name / allowWrite / 未来扩展）与步骤里不认识的字段原样保留，
// 保证手工在 JSON 里写的东西不会被可视化编辑吃掉。
// ============================================================

export interface RawStep {
  id?: string
  uses?: string
  needs?: unknown
  when?: string
  if?: string
  retry?: number
  with?: unknown
  /** 未来字段 / 手写字段：原样保留 */
  [key: string]: unknown
}

export interface RawDefinition {
  steps?: RawStep[]
  [key: string]: unknown
}

export const STEP_ID_RE = /^[A-Za-z0-9_-]{1,64}$/
/** 与服务端 internal/pipeline 的 ifLiteralRe / ifRefRe 保持一致 */
const IF_LITERAL_RE = /^(true|false|1|0)$/i
const IF_REF_RE = /^\{\{\s*steps\.([A-Za-z0-9_-]+)\.([A-Za-z0-9_]+)\s*\}\}$/

/** 解析 uses：返回 kind / name；空串或 "/开头、/结尾" 这类畸形写法返回 null */
export function parseUsesKind(uses: string): { kind: string; name: string } | null {
  const u = String(uses || '').trim()
  if (!u) return null
  const i = u.indexOf('/')
  if (i < 0) return { kind: u, name: '' }
  if (i === 0 || i === u.length - 1) return null
  return { kind: u.slice(0, i), name: u.slice(i + 1) }
}

/** 步骤的有效依赖：needs 缺省 = 依赖前一步（数组顺序），[] = 无依赖并行 */
export function depsOfStep(steps: RawStep[], i: number): string[] {
  const n = steps[i]?.needs
  if (Array.isArray(n)) return n.map(String)
  return i > 0 ? [String(steps[i - 1]?.id)] : []
}

/** 步骤 i 的 needs 传递闭包（祖先 id 集合）：if 只能引用这里面的步骤 */
export function needClosure(steps: RawStep[], i: number): Set<string> {
  const index = new Map(steps.map((s, k) => [String(s.id), k]))
  const seen = new Set<string>()
  const walk = (j: number) => {
    for (const dep of depsOfStep(steps, j)) {
      if (seen.has(dep)) continue
      seen.add(dep)
      const k = index.get(dep)
      if (k !== undefined) walk(k)
    }
  }
  walk(i)
  return seen
}

/** 解析 if 里的单个步骤引用；不是步骤引用返回 null */
export function parseIfRefId(expr: string): string | null {
  const m = IF_REF_RE.exec(String(expr || '').trim())
  return m ? m[1] : null
}

/** uses 常用取值（datalist 提示用；不做强制，站内工具可以直接手写 tool/<name>） */
export const USES_SUGGESTIONS = [
  'llm',
  'tool/read_file',
  'tool/write_file',
  'tool/search_files',
  'tool/list_dir',
  'tool/send_email',
  'tool/notify_user',
  'tool/create_task',
  'tool/list_tasks',
  'tool/reindex_files',
  'condition/eval',
  'condition/llm',
  'transform/map',
  'api/<站内路径>',
]

export function parseDefinition(text: string): RawDefinition | null {
  try {
    const obj = JSON.parse(text)
    if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return null
    return obj as RawDefinition
  } catch {
    return null
  }
}

export function serializeDefinition(def: RawDefinition): string {
  return JSON.stringify(def, null, 2)
}

export function stepsOf(def: RawDefinition | null): RawStep[] {
  return Array.isArray(def?.steps) ? def!.steps : []
}

export function cloneStep(step: RawStep): RawStep {
  return JSON.parse(JSON.stringify(step ?? {})) as RawStep
}

/** 新步骤：id 自动避让（step_1、step_2 …），默认接在末尾（needs 缺省 = 依赖前一步） */
export function emptyStep(existing: RawStep[], uses = 'llm'): RawStep {
  const ids = new Set(existing.map(s => s.id))
  let n = existing.length + 1
  while (ids.has(`step_${n}`)) n++
  const step: RawStep = { id: `step_${n}`, uses }
  if (uses === 'llm') step.with = { prompt: '' }
  return step
}

/**
 * 保存前校验单个步骤（与服务端 Definition.Validate 的结构规则对齐）；返回空串表示通过。
 * 候选步骤先合入 all 再检查依赖环 / if 闭包，避免「表单里选了会成环的上游」等到保存才被 400 打回。
 * 说明：condition/eval 的表达式语法解析器在后端（Go），这里只查必填；其余结构错误都在这里挡住。
 */
export function validateStep(step: RawStep, all: RawStep[], index: number | null): string {
  const id = (step.id || '').trim()
  if (!STEP_ID_RE.test(id)) return 'ID 需为 1–64 位字母、数字、下划线或短横线'
  if (all.some((s, i) => i !== index && s.id === id)) return `ID「${id}」已被其他步骤占用`

  const uses = (step.uses || '').trim()
  if (!uses) return 'uses 不能为空（如 llm、tool/write_file、condition/eval）'
  const parsed = parseUsesKind(uses)
  if (!parsed) return 'uses 写法非法：斜杠两侧都要有名字（tool/<工具名>、api/<站内路径>）'

  const when = String(step.when || '')
  if (!['', 'on_success', 'on_failure', 'always'].includes(when)) {
    return `when 非法：${when}（只支持 on_success / on_failure / always）`
  }

  const retry = Number(step.retry || 0)
  if (!Number.isInteger(retry) || retry < 0 || retry > 5) return 'retry 取值 0–5'

  if (Array.isArray(step.needs)) {
    for (const n of step.needs) {
      if (n === id) return 'needs 不能包含自己'
      if (!all.some((s, i) => i !== index && s.id === n)) return `needs 引用了不存在的步骤「${n}」`
    }
  }

  const w = step.with
  if (w !== undefined && w !== null && (typeof w !== 'object' || Array.isArray(w))) {
    return 'with 必须是对象（键值参数）'
  }
  const withObj = (w && typeof w === 'object' && !Array.isArray(w)) ? w as Record<string, unknown> : {}

  // condition / transform 的取值与必填（与服务端 validateCondition / validateTransform 一致）
  if (parsed.kind === 'condition') {
    if (parsed.name === 'eval') {
      if (!String(withObj.expr ?? '').trim()) return 'condition/eval 需要 with.expr 表达式'
    } else if (parsed.name === 'llm') {
      if (!String(withObj.prompt ?? '').trim()) return 'condition/llm 需要 with.prompt 判定指令'
    } else {
      return `condition 只支持 eval / llm，收到「${uses}」`
    }
  }
  if (parsed.kind === 'transform' && parsed.name !== 'map') {
    return `transform 只支持 map，收到「${uses}」`
  }

  // 合入候选后的完整步骤列表（依赖环 / if 闭包检查都基于它）
  const cand = all.map(s => ({ ...s }))
  const at = index == null ? cand.length : index
  if (index == null) cand.push(step)
  else cand[at] = step

  const ifExpr = String(step.if || '').trim()
  if (ifExpr && !IF_LITERAL_RE.test(ifExpr)) {
    const ref = parseIfRefId(ifExpr)
    if (!ref) return 'if 只能是 true/false，或单个 {{ steps.<id>.<字段> }} 引用'
    if (ref === id) return 'if 不能引用自己'
    if (!needClosure(cand, at).has(ref)) {
      return `if 引用了「${ref}」，但它不在本步的 needs 上游里（只能引用已完成的前置步骤）`
    }
  }

  // 依赖成环：候选步骤的祖先里出现自己（含间接）
  if (needClosure(cand, at).has(id)) return '依赖成环：needs 间接绕回了本步骤'

  return ''
}

// ---------------- 整份 Definition 校验（与 Go Definition.Validate 对齐） ----------------
// 只覆盖结构规则：steps 数量 / id / uses 形态 / when / retry / if / condition 必填 /
// transform 名称 / needs 未知 / 自依赖 / 成环。condition/eval 的表达式语法、工具白名单、
// allowWrite 等平台级规则仍由服务端保存时校验（前端拿不到工具注册表）。
export interface DefIssue {
  /** 相关步骤 ID；全局问题（如依赖成环 / steps 为空）为空串 */
  stepId: string
  message: string
}

export interface DefIssues {
  errors: DefIssue[]
  warnings: DefIssue[]
}

function allowWriteTokens(allowWrite: string | string[] | undefined, def: RawDefinition): string[] {
  const out: string[] = []
  const push = (v: unknown) => {
    if (Array.isArray(v)) out.push(...v.map(String))
    else if (typeof v === 'string') out.push(...v.split(/[,，\n]/))
  }
  push(allowWrite)
  push(def.allowWrite)
  return out.map(s => s.trim()).filter(Boolean)
}

/**
 * 整份 Definition 的结构校验 + 权限提醒（编辑工作台用）：
 * - errors：与服务端 Definition.Validate 对齐的结构规则，保存时服务端还会兜底；
 * - warnings：静态邮件收件人不在 allowWrite 的 email: 白名单内（不阻止保存，但运行到该步会整封拒绝）。
 * 传 allowWrite 时才计算提醒（任务表单的静态预授权是独立字段，和 Definition 合并判断）。
 */
export function collectDefinitionIssues(def: RawDefinition, allowWrite?: string | string[]): DefIssues {
  const errors: DefIssue[] = []
  const warnings: DefIssue[] = []
  const steps = stepsOf(def)
  if (!steps.length) errors.push({ stepId: '', message: 'steps 不能为空（至少一个步骤）' })
  if (steps.length > 50) errors.push({ stepId: '', message: '步骤过多（上限 50）' })

  const seen = new Set<string>()
  const ids = new Set(steps.map(s => String(s.id ?? '')))
  steps.forEach((s, i) => {
    const id = String(s.id ?? '')
    const sid = id || `#${i + 1}`
    if (!STEP_ID_RE.test(id)) errors.push({ stepId: sid, message: `steps[${i}].id 非法：仅字母/数字/_/-，1–64 位` })
    else if (seen.has(id)) errors.push({ stepId: sid, message: `步骤 ID 重复：${id}` })
    else seen.add(id)

    const parsed = parseUsesKind(String(s.uses || ''))
    if (!parsed) errors.push({ stepId: sid, message: `steps[${i}].uses 非法：${s.uses ?? ''}` })

    const when = String(s.when || '')
    if (!['', 'on_success', 'on_failure', 'always'].includes(when)) {
      errors.push({ stepId: sid, message: `steps[${i}].when 非法：${when}` })
    }
    const retry = Number(s.retry || 0)
    if (!Number.isInteger(retry) || retry < 0 || retry > 5) {
      errors.push({ stepId: sid, message: `steps[${i}].retry 超出范围（0–5）` })
    }

    const cond = String(s.if || '').trim()
    if (cond && !IF_LITERAL_RE.test(cond)) {
      const ref = parseIfRefId(cond)
      if (!ref) errors.push({ stepId: sid, message: `steps[${i}].if 非法：${cond}（只支持 true/false 或单个 {{ steps.<id>.<字段> }}）` })
      else if (ref === id) errors.push({ stepId: sid, message: `步骤 ${sid} 的 if 不能引用自己` })
      else if (!needClosure(steps, i).has(ref)) errors.push({ stepId: sid, message: `步骤 ${sid} 的 if 引用了 ${ref}，但它不在 needs 上游里（只能读已完成的前置步骤）` })
    }

    if (Array.isArray(s.needs)) {
      for (const n of s.needs) {
        if (String(n) === id) errors.push({ stepId: sid, message: `步骤 ${sid} 不能依赖自己` })
        else if (!ids.has(String(n))) errors.push({ stepId: sid, message: `步骤 ${sid} 依赖了不存在的步骤 ${n}` })
      }
    }

    const w = s.with
    const withObj = (w && typeof w === 'object' && !Array.isArray(w)) ? w as Record<string, unknown> : {}
    if (parsed) {
      if (parsed.kind === 'condition') {
        if (parsed.name === 'eval') {
          if (!String(withObj.expr ?? '').trim()) errors.push({ stepId: sid, message: `steps[${i}].with.expr 必填（condition/eval）` })
        } else if (parsed.name === 'llm') {
          if (!String(withObj.prompt ?? '').trim()) errors.push({ stepId: sid, message: `steps[${i}].with.prompt 必填（condition/llm）` })
        } else {
          errors.push({ stepId: sid, message: `steps[${i}].uses 非法：${s.uses}（condition 只支持 eval / llm）` })
        }
      }
      if (parsed.kind === 'transform' && parsed.name !== 'map') {
        errors.push({ stepId: sid, message: `steps[${i}].uses 非法：${s.uses}（transform 只支持 map）` })
      }
    }
  })

  // 依赖图：未知引用 / 自依赖 / 环（Kahn）
  const index = new Map(steps.map((s, k) => [String(s.id), k]))
  const indeg = new Array(steps.length).fill(0)
  const children: number[][] = steps.map(() => [])
  let depGraphOk = true
  for (let i = 0; i < steps.length; i++) {
    for (const dep of depsOfStep(steps, i)) {
      const j = index.get(dep)
      if (j === undefined || j === i) { depGraphOk = false; continue }
      indeg[i]++
      children[j].push(i)
    }
  }
  if (depGraphOk && steps.length) {
    const queue = steps.map((_, i) => i).filter(i => indeg[i] === 0)
    let processed = 0
    while (queue.length) {
      const i = queue.shift() as number
      processed++
      for (const c of children[i]) {
        if (--indeg[c] === 0) queue.push(c)
      }
    }
    if (processed !== steps.length) errors.push({ stepId: '', message: '依赖存在环，无法运行' })
  }

  // 权限提醒：静态邮件收件人必须在 allowWrite 的 email: 白名单内
  if (allowWrite !== undefined || def.allowWrite !== undefined) {
    const tokens = allowWriteTokens(allowWrite, def)
    const emails = new Set(tokens.filter(x => /^email:/i.test(x)).map(x => x.slice(6).toLowerCase()))
    for (const s of steps) {
      if (String(s.uses) !== 'tool/send_email') continue
      const w = (s.with && typeof s.with === 'object' && !Array.isArray(s.with)) ? s.with as Record<string, unknown> : {}
      const addrs = new Set<string>()
      for (const k of ['to', 'cc']) {
        const val = w[k]
        if (Array.isArray(val)) {
          for (const v of val) if (typeof v === 'string') addrs.add(v.trim())
        } else if (typeof val === 'string' && !val.includes('{{')) {
          for (const v of val.split(/[,;，；\n]+/)) addrs.add(v.trim())
        }
      }
      for (const a of addrs) {
        if (a && !emails.has(a.toLowerCase())) {
          warnings.push({ stepId: String(s.id), message: `收件人 ${a} 不在静态预授权 email: 内，运行到该步会整封拒绝` })
        }
      }
    }
  }
  return { errors, warnings }
}

/** 兼容旧调用：返回第一条结构错误；空串表示通过 */
export function validateDefinition(def: RawDefinition): string {
  return collectDefinitionIssues(def).errors[0]?.message || ''
}

/**
 * 写入/替换一个步骤；改 id 时同步其它步骤对它的引用：
 * - needs 数组里的 id；
 * - if 条件与 with 字符串里的 {{ steps.<id>.* }} 插值（否则改完 id 引用全断，保存被 Validate 拒绝）。
 */
export function upsertStep(def: RawDefinition, index: number | null, step: RawStep): RawDefinition {
  const steps = stepsOf(def).map(s => ({ ...s }))
  const oldId = index != null ? steps[index]?.id : undefined
  const next = { ...step }
  if (index == null) steps.push(next)
  else steps[index] = next
  const from = oldId == null ? '' : String(oldId)
  const to = String(next.id ?? '')
  if (from && to && from !== to) {
    const escaped = from.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    // 负向断言避免把 steps.foo 误改到 steps.foobar：id 可用 - _ 字母数字
    const re = new RegExp(`(steps\\.)${escaped}(?![A-Za-z0-9_-])`, 'g')
    const fix = (v: unknown): unknown => (typeof v === 'string' ? v.replace(re, (_m, p1: string) => p1 + to) : v)
    for (const s of steps) {
      if (Array.isArray(s.needs)) s.needs = s.needs.map(n => (String(n) === from ? to : n))
      if (typeof s.if === 'string') s.if = fix(s.if) as string
      if (s.with && typeof s.with === 'object' && !Array.isArray(s.with)) {
        const w = { ...(s.with as Record<string, unknown>) }
        for (const k of Object.keys(w)) w[k] = fix(w[k])
        s.with = w
      }
    }
  }
  return { ...def, steps }
}

/** 删除步骤，并把它从其它步骤的 needs 里摘掉 */
export function removeStep(def: RawDefinition, index: number): RawDefinition {
  const steps = stepsOf(def).slice()
  const [gone] = steps.splice(index, 1)
  if (!gone) return def
  for (const s of steps) {
    if (Array.isArray(s.needs)) s.needs = s.needs.filter(n => n !== gone.id)
  }
  return { ...def, steps }
}

/** 上移/下移：数组顺序就是「needs 缺省 = 前一步」的语义，所以排序即改执行顺序 */
export function moveStep(def: RawDefinition, index: number, delta: number): RawDefinition {
  const steps = stepsOf(def).slice()
  const to = index + delta
  if (to < 0 || to >= steps.length) return def
  const [moved] = steps.splice(index, 1)
  steps.splice(to, 0, moved)
  return { ...def, steps }
}

/** with 行编辑：值先按 JSON 解析（数组/对象/布尔/数字），失败按普通字符串 */
export function parseWithValue(text: string): unknown {
  const t = text.trim()
  if (!t) return ''
  if (t.startsWith('{') || t.startsWith('[') || t === 'true' || t === 'false' || t === 'null' || /^-?\d+(\.\d+)?$/.test(t)) {
    try { return JSON.parse(t) } catch { /* 落到字符串 */ }
  }
  return text
}

/** with → 可编辑行；保存时再反向组装 */
export function withRows(withObj: unknown): { key: string; value: string }[] {
  if (!withObj || typeof withObj !== 'object' || Array.isArray(withObj)) return []
  return Object.entries(withObj as Record<string, unknown>).map(([key, value]) => ({
    key,
    value: typeof value === 'string' ? value : JSON.stringify(value),
  }))
}

export function rowsToWith(rows: { key: string; value: string }[]): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const r of rows) {
    const key = r.key.trim()
    if (!key) continue
    out[key] = parseWithValue(r.value)
  }
  return out
}
