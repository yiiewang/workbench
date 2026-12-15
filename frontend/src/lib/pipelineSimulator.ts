// 模拟运行引擎（纯本地、确定性示例计算，与 frontend/prototype/pipeline-studio-redesign.html 对齐）：
// 不调用模型 / API / 文件 / 邮件服务；按当前 Definition 与静态预授权算出逐步结果，
// 用来预检分支（run.date / run.weekday）、副作用（写文件 / 发邮件 / 站内写入）与未授权地址。
import { ref } from 'vue'
import { depsOfStep } from './pipelineDefinition'
import type { PipelineRun, PipelineStepResult } from '../api/pipelines'

export interface SimStepResult {
  status: 'ok' | 'skipped' | 'failed'
  reason?: string
  ms: number
  output: unknown
  log: string[]
  args: Record<string, unknown>
}

export interface SimOutcome {
  order: number[]
  results: Record<string, SimStepResult>
  counts: { ok: number; skipped: number; failed: number }
  totalMs: number
  date: string
  weekday: string
}

/** 本地模拟运行（追加到 /runs 列表顶部；刷新页面后消失） */
export const localSimRuns = ref<PipelineRun[]>([])

export function addLocalSimRun(run: PipelineRun) {
  localSimRuns.value = [run, ...localSimRuns.value]
}
export function getLocalSimRun(id: string): PipelineRun | null {
  return localSimRuns.value.find(r => r.id === id) || null
}
export function isSimulatedRun(run: PipelineRun | null | undefined): boolean {
  return !!run && (run as any).simulated === true
}

export function weekdayOf(dateStr: string): string {
  const d = new Date(dateStr + 'T12:00:00')
  return ['周日', '周一', '周二', '周三', '周四', '周五', '周六'][d.getDay()] || ''
}

export function ymd(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/** 下一个星期 target（含今天），用于模拟日期选项 */
export function nextWeekday(target: number, from = new Date()): string {
  const d = new Date(from.getFullYear(), from.getMonth(), from.getDate(), 12)
  const diff = (target - d.getDay() + 7) % 7
  d.setDate(d.getDate() + diff)
  return ymd(d)
}

function topoOrder(steps: any[]): number[] {
  const idx = new Map(steps.map((s, i) => [String(s?.id ?? ''), i]))
  const indeg = new Array(steps.length).fill(0)
  const kids: number[][] = steps.map(() => [])
  for (let i = 0; i < steps.length; i++) {
    for (const d of depsOfStep(steps as any, i)) {
      const j = idx.get(String(d))
      if (j === undefined || j === i) continue
      indeg[i]++
      kids[j].push(i)
    }
  }
  const q: number[] = []
  for (let i = 0; i < steps.length; i++) if (indeg[i] === 0) q.push(i)
  const out: number[] = []
  while (q.length) {
    const i = q.shift() as number
    out.push(i)
    for (const c of kids[i]) if (--indeg[c] === 0) q.push(c)
  }
  for (let i = 0; i < steps.length; i++) if (!out.includes(i)) out.push(i)
  return out
}

function splitAddrs(v: unknown): string[] {
  if (Array.isArray(v)) return v.flatMap(x => splitAddrs(x))
  if (typeof v === 'string') return v.split(/[,;，；\n]+/).map(s => s.trim()).filter(Boolean)
  return []
}

const STEP_MS: Record<string, number> = {
  'tool/read_file': 392, 'api/tasks': 268, 'tool/search_files': 214, llm: 2140,
  'condition/eval': 6, 'condition/llm': 820, 'transform/map': 4, 'tool/write_file': 187,
  'tool/send_email': 634, 'tool/notify_user': 96, 'tool/create_task': 131,
}

function str(v: unknown): string {
  return v == null ? '' : String(v)
}
function isObj(v: unknown): v is Record<string, any> {
  return !!v && typeof v === 'object' && !Array.isArray(v)
}
const IF_LIT = /^(true|false)$/i
const IF_REF = /^\{\{\s*steps\.([A-Za-z0-9_-]+)\.([A-Za-z0-9_]+)\s*\}\}$/

function parseUses(uses: string): { kind: string; name: string } | null {
  const u = str(uses).trim()
  if (!u) return null
  if (u === 'llm') return { kind: 'llm', name: 'llm' }
  const i = u.indexOf('/')
  if (i <= 0 || i === u.length - 1) return null
  const kind = u.slice(0, i)
  const name = u.slice(i + 1)
  if (kind === 'condition' && name !== 'eval' && name !== 'llm') return null
  if (kind === 'transform' && name !== 'map') return null
  return { kind, name }
}

export function simulate(def: any, dateStr: string, extraAllowWrite?: string | string[]): SimOutcome {
  const steps: any[] = Array.isArray(def?.steps) ? def.steps : []
  const order = topoOrder(steps)
  const weekday = weekdayOf(dateStr)
  const allowTokens: string[] = []
  const pushAllow = (v: unknown) => {
    if (Array.isArray(v)) allowTokens.push(...v.map(String))
    else if (typeof v === 'string') allowTokens.push(...v.split(/[,，\n]/))
  }
  pushAllow(def?.allowWrite)
  pushAllow(extraAllowWrite)
  const allowEmails = new Set(
    allowTokens.map(x => x.trim()).filter(x => /^email:/i.test(x)).map(x => x.slice(6).toLowerCase()),
  )

  let failedAny = false
  let totalMs = 0
  const results: Record<string, SimStepResult> = {}
  const resolveStr = (s: string): string => String(s).replace(/\{\{\s*([^{}]+?)\s*\}\}/g, (m, exprRaw) => {
    const expr = String(exprRaw).trim()
    if (expr === 'run.date') return dateStr
    if (expr === 'run.weekday') return weekday
    const mm = /^steps\.([A-Za-z0-9_-]+)\.([A-Za-z0-9_]+)$/.exec(expr)
    if (!mm) return m
    const out = results[mm[1]]?.output as any
    if (out == null) return m
    if (mm[2] === 'output') return typeof out === 'string' ? out : (out.output !== undefined ? String(out.output) : JSON.stringify(out))
    if (typeof out === 'object' && mm[2] in out) {
      const v = out[mm[2]]
      return Array.isArray(v) ? v.join(', ') : String(v)
    }
    return m
  })
  const resolveDeep = (v: unknown): any => {
    if (typeof v === 'string') return resolveStr(v)
    if (Array.isArray(v)) return v.map(resolveDeep)
    if (isObj(v)) {
      const o: Record<string, unknown> = {}
      for (const [k, val] of Object.entries(v)) o[k] = resolveDeep(val)
      return o
    }
    return v
  }

  for (const idx of order) {
    const step = steps[idx]
    const id = String(step.id)
    const res: SimStepResult = { status: 'ok', ms: 0, output: null, log: [], args: {} }
    const args = resolveDeep(isObj(step.with) ? step.with : {}) as Record<string, unknown>
    res.args = args
    const when = str(step.when) || 'on_success'
    if (when === 'on_success' && failedAny) { res.status = 'skipped'; res.reason = 'when=on_success 但已有步骤失败' }
    else if (when === 'on_failure' && !failedAny) { res.status = 'skipped'; res.reason = 'when=on_failure 但流程未失败' }
    if (res.status === 'ok') {
      const cond = str(step.if).trim()
      if (cond) {
        if (IF_LIT.test(cond)) {
          const pass = /^(true|1)$/i.test(cond)
          if (!pass) { res.status = 'skipped'; res.reason = `if ${cond} → false` }
        } else {
          const m = IF_REF.exec(cond)
          if (m) {
            const out = results[m[1]]?.output as any
            const v = (out && typeof out === 'object') ? out[m[2]] : undefined
            const pass = v === true || v === 'true' || v === 1
            if (!pass) { res.status = 'skipped'; res.reason = `if ${cond} → ${v === undefined ? 'false' : String(v)}` }
          } else {
            res.status = 'failed'; res.reason = `if 写法无法求值：${cond}`
          }
        }
      }
    }
    if (res.status === 'ok') {
      const uses = str(step.uses)
      const pu = parseUses(uses)
      const ms = STEP_MS[uses] || (180 + idx * 11)
      res.ms = ms
      if (uses === 'condition/eval') {
        const ex = str(args.expr).trim()
        const m = /^(.*?)\s+(eq|neq)\s+(['"])(.*?)\3$/.exec(ex)
        if (m) {
          let lhs = m[1].trim()
          if (/^\{\{.*\}\}$/.test(lhs)) lhs = resolveStr(lhs)
          const pass = m[2] === 'eq' ? String(lhs) === String(m[4]) : String(lhs) !== String(m[4])
          res.output = { pass, reason: `${lhs} ${m[2]} ${m[4]} → ${pass}` }
          res.log = [`条件求值：${(res.output as any).reason}`]
        } else {
          res.status = 'failed'
          res.reason = '示例模拟暂不支持该表达式语法：' + ex
        }
      } else if (uses === 'condition/llm') {
        res.output = { pass: true, reason: '（示例）判定通过：简报包含可交付成果' }
        res.log = ['模型判定：pass=true · reason=包含可交付成果']
      } else if (uses === 'transform/map') {
        res.output = { ...args }
        res.log = [`字段映射：${Object.keys(args).join('、') || '（空）'}`]
      } else if (uses === 'tool/send_email') {
        const toList = splitAddrs(args.to)
        const ccList = splitAddrs(args.cc)
        const all = [...toList, ...ccList]
        const missing = [...new Set(all.filter(a => a && !allowEmails.has(a.toLowerCase())))]
        if (!all.length) { res.status = 'failed'; res.reason = '收件人为空' }
        else if (missing.length) {
          res.status = 'failed'
          res.reason = `收件人 ${missing.join('、')} 不在 email: 预授权内，整封拒绝（不静默丢弃）`
        } else {
          res.output = { sent: true, to: toList, cc: ccList }
          res.log = [`发送邮件 → to: ${toList.join(', ') || '（空）'}${ccList.length ? ' · cc: ' + ccList.join(', ') : ''}`]
        }
      } else if (uses === 'tool/write_file') {
        const path = str(args.path)
        if (!path || path.includes('..') || path.includes('://') || /\s/.test(path)) {
          res.status = 'failed'
          res.reason = `路径沙箱拒绝：${path || '（空）'}`
        } else {
          res.output = { ok: true, path }
          res.log = [`写入文件：${path}`]
        }
      } else if (uses === 'tool/read_file') {
        res.output = { output: '## 本周变更\n- 完成接口联调与验收\n- 修复明细导出\n- 补齐单元测试', path: str(args.path), hasMore: false }
        res.log = [`读取文件：${args.path || ''}`]
      } else if (uses.startsWith('api/')) {
        res.output = { output: '[{"id":"t-1","title":"补齐监控指标","status":"progress"},{"id":"t-2","title":"整理发布说明","status":"todo"}]', status: 200 }
        res.log = [`${str(args.method || 'GET').toUpperCase()} ${uses}`]
      } else if (uses === 'llm') {
        res.output = { output: '# 本周交付简报\n\n- 接口联调与验收已完成\n- 监控指标补齐中\n- 下周关注：发布说明与回滚预案' }
        res.log = ['模型生成 128 字（示例输出）']
      } else if (uses === 'tool/notify_user' || uses === 'tool/create_task' || uses === 'tool/update_task') {
        res.output = { ok: true }
        res.log = [`执行 ${uses}`]
      } else {
        res.output = { ok: true }
        res.log = [`执行 ${uses}`]
      }
      if (res.status === 'failed' && !res.reason) res.reason = '步骤执行失败'
      // pu 仅用于与真实能力分型保持一致；未知 uses 在示例模拟中按 ok 处理
      void pu
    }
    if (res.status === 'failed') failedAny = true
    res.ms = res.status === 'ok' ? res.ms : Math.max(1, Math.round(res.ms * 0.18))
    results[id] = res
    totalMs += res.ms
  }
  const counts = { ok: 0, skipped: 0, failed: 0 }
  for (const r of Object.values(results)) counts[r.status]++
  return { order, results, counts, totalMs, date: dateStr, weekday }
}

/** 模拟结果 → PipelineStepResult[]（按定义顺序；供画布状态 / 回放检查器复用） */
export function simOutcomeToStepResults(def: any, sim: SimOutcome): PipelineStepResult[] {
  const steps: any[] = Array.isArray(def?.steps) ? def.steps : []
  return steps.map((s) => {
    const id = String(s?.id ?? '')
    const r = sim.results[id]
    const out: PipelineStepResult = {
      id,
      uses: String(s?.uses || ''),
      status: r ? r.status : 'skipped',
    }
    if (r) {
      if (r.status === 'failed') out.error = r.reason || '步骤执行失败'
      if (r.status === 'skipped') {
        out.skipReason = r.reason || ''
        out.skippedBy = /^when/i.test(r.reason || '') ? 'when' : (/^if/i.test(r.reason || '') ? 'if' : 'upstream')
      }
      out.output = r.output
      out.durationMs = r.ms
      if (r.log.length) out.log = r.log.join('\n')
    }
    return out
  })
}

/** 模拟结果 → 本地回放 run（写入 localSimRuns；出现在运行记录列表顶部，带「模拟」标记） */
export function simOutcomeToRun(def: any, dateStr: string, name?: string, extraAllowWrite?: string | string[]): PipelineRun {
  const sim = simulate(def, dateStr, extraAllowWrite)
  const steps = simOutcomeToStepResults(def, sim)
  const failed = steps.find(s => s.status === 'failed')
  const failedCount = steps.filter(s => s.status === 'failed').length
  const id = 'sim-' + Date.now()
  const weekday = weekdayOf(dateStr)
  const run: PipelineRun = {
    id,
    name: name || '模拟运行',
    definition: JSON.parse(JSON.stringify(def)),
    status: failedCount ? 'failed' : 'done',
    steps,
    error: failed?.error || '',
    startedAt: dateStr + 'T12:00:00+08:00',
    updatedAt: new Date().toISOString(),
  }
  ;(run as any).simulated = true
  ;(run as any).simDate = dateStr
  ;(run as any).simWeekday = weekday
  ;(run as any).simTotalMs = sim.totalMs
  ;(run as any).simCounts = sim.counts
  return run
}

export interface SimEffects {
  writes: { id: string; path: string }[]
  mails: { id: string; to: string[]; cc: string[] }[]
  others: { id: string; what: string }[]
  failed: { id: string; reason: string }[]
}

/** 按依赖分层（模拟运行时逐层揭示结果用） */
export function simLayers(steps: any[]): string[][] {
  const n = steps.length
  if (!n) return []
  const idx = new Map(steps.map((s, i) => [String(s?.id ?? ''), i]))
  const layer = new Array(n).fill(-1)
  const deps = steps.map((_, i) => depsOfStep(steps as any, i).filter(d => idx.has(String(d)) && String(d) !== String(steps[i]?.id ?? '')).map(d => idx.get(String(d)) as number))
  for (let i = 0; i < n; i++) if (!deps[i].length) layer[i] = 0
  for (let guard = 0; guard < n + 1; guard++) {
    let changed = false
    for (let i = 0; i < n; i++) {
      if (layer[i] >= 0) continue
      if (deps[i].every(j => layer[j] >= 0)) {
        layer[i] = Math.max(...deps[i].map(j => layer[j])) + 1
        changed = true
      }
    }
    if (!changed) break
  }
  const max = Math.max(0, ...layer.map(l => (l < 0 ? 0 : l)))
  const out: string[][] = Array.from({ length: max + 1 }, () => [])
  for (let i = 0; i < n; i++) out[layer[i] < 0 ? max : layer[i]].push(String(steps[i]?.id ?? ''))
  return out
}

/** 列出定义在当前日期下会产生的副作用（模拟弹窗用） */
export function collectSimEffects(def: any, dateStr: string, extraAllowWrite?: string | string[]): SimEffects {
  const sim = simulate(def, dateStr, extraAllowWrite)
  const steps: any[] = Array.isArray(def?.steps) ? def.steps : []
  const writes: SimEffects['writes'] = []
  const mails: SimEffects['mails'] = []
  const others: SimEffects['others'] = []
  for (const s of steps) {
    const r = sim.results[String(s.id)]
    if (!r) continue
    const a = r.args || {}
    if (s.uses === 'tool/write_file') writes.push({ id: String(s.id), path: str(a.path) || '（空）' })
    else if (s.uses === 'tool/send_email') mails.push({ id: String(s.id), to: splitAddrs(a.to), cc: splitAddrs(a.cc) })
    else if (['tool/notify_user', 'tool/create_task', 'tool/update_task'].includes(String(s.uses))) {
      others.push({ id: String(s.id), what: String(s.uses) })
    }
  }
  const failed = Object.entries(sim.results)
    .filter(([, r]) => r.status === 'failed')
    .map(([id, r]) => ({ id, reason: r.reason || '步骤执行失败' }))
  return { writes, mails, others, failed }
}
