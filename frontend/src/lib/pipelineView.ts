// 编排图（PipelineGraph）与运行视图（PipelineRunView）共用的只读解析：
// if 引用、文件步骤路径、condition/* 判定产出。只做展示，不改 Definition。
import type { PipelineGraphStep, PipelineStepResult } from '../api/pipelines'

export interface IfRef {
  id: string
  field: string
}

const IF_REF_RE = /^\{\{\s*steps\.([A-Za-z0-9_-]+)\.([A-Za-z0-9_]+)\s*\}\}$/

/** 取 if 里的步骤引用；布尔字面量（true/false/1/0）没有引用，返回 null */
export function parseIfRef(expr?: string): IfRef | null {
  const m = IF_REF_RE.exec((expr || '').trim())
  return m ? { id: m[1], field: m[2] } : null
}

/** 会落盘/读盘的工具：节点上额外显示路径 */
const FILE_TOOLS = new Set(['write_file', 'read_file', 'list_dir'])

export function fileToolName(uses?: string): string {
  if (!uses || !uses.startsWith('tool/')) return ''
  const name = uses.slice(5)
  return FILE_TOOLS.has(name) ? name : ''
}

/**
 * 文件步骤的路径：运行后取产出里的真实路径（run.* 已展开），
 * 未运行/未产出时回退 with.path 模板（仍带 {{ run.date }} 占位）。
 */
export function filePathOf(withObj: unknown, output: unknown): string {
  return pathField(output) || pathField(withObj)
}

function pathField(v: unknown): string {
  if (!v || typeof v !== 'object' || Array.isArray(v)) return ''
  const p = (v as Record<string, unknown>).path
  return typeof p === 'string' ? p : ''
}

/** condition/* 的产出固定是 {pass, reason}；其它步骤返回 null */
export function conditionVerdict(output: unknown): { pass: boolean; reason: string } | null {
  if (!output || typeof output !== 'object' || Array.isArray(output)) return null
  const m = output as Record<string, unknown>
  if (typeof m.pass !== 'boolean') return null
  return { pass: m.pass, reason: typeof m.reason === 'string' ? m.reason : '' }
}

/** 判定节点里那行状态：定义期给 uses，运行期给判定值/跳过/失败 */
export function conditionText(step: PipelineGraphStep, result?: PipelineStepResult): string {
  if (!result || result.status === 'pending') return step.uses
  if (result.status === 'running') return '判定中…'
  if (result.status === 'failed') return '判定失败'
  if (result.status === 'skipped') return '跳过'
  const v = conditionVerdict(result.output)
  return v ? `pass → ${v.pass ? 'true' : 'false'}` : step.uses
}

/** with 的任意字符串里是否引用了某步的 pass（数据驱动的分支取值） */
export function refsStepPass(withObj: unknown, id: string): boolean {
  const re = new RegExp(`\\{\\{\\s*steps\\.${id}\\.pass\\s*\\}\\}`)
  return hasStringMatch(withObj, re)
}

function hasStringMatch(v: unknown, re: RegExp): boolean {
  if (typeof v === 'string') return re.test(v)
  if (Array.isArray(v)) return v.some(x => hasStringMatch(x, re))
  if (v && typeof v === 'object') return Object.values(v as Record<string, unknown>).some(x => hasStringMatch(x, re))
  return false
}
