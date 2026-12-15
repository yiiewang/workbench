// ============================================================
// 编排步骤的「类型元数据 + 参数表单规格」（组件库 / 检查器 / 输出契约共用）。
// 按 uses 分型：读写文件看路径，判定看表达式，映射看字段，投递看收件人；
// 不认识的 uses 仍回退到通用键值行（fieldsForUses 返回 null）。
// ============================================================
import type { RawStep } from './pipelineDefinition'

export type FieldType = 'text' | 'textarea' | 'number' | 'select' | 'bool' | 'list'

export interface FieldSpec {
  key: string
  label: string
  type: FieldType
  options?: string[]
  placeholder?: string
  hint?: string
}

export type KindFamily = 'file' | 'api' | 'model' | 'decision' | 'map' | 'mail' | 'task' | 'other'

export interface UsesMeta {
  label: string
  group: '输入' | '处理' | '输出'
  family: KindFamily
  icon: string
  /** 输出契约：告诉用户下游能用 steps.<id>.* 读到什么 */
  out: string
}

export const USES_META: Record<string, UsesMeta> = {
  'tool/read_file': { label: '读取文件', group: '输入', family: 'file', icon: 'file', out: '文件内容分片（≤12KB/片，带 hasMore / nextOffset）' },
  'tool/list_dir': { label: '列目录', group: '输入', family: 'file', icon: 'file', out: '目录条目列表' },
  'tool/search_files': { label: '检索文件', group: '输入', family: 'file', icon: 'search', out: '匹配片段列表' },
  'llm': { label: '模型生成', group: '处理', family: 'model', icon: 'model', out: '生成的正文文本（prompt 可用 {{ steps.<id>.output }} 插值上游）' },
  'condition/eval': { label: '规则判定', group: '处理', family: 'decision', icon: 'gate', out: '{ pass: boolean, reason: string }，下游读 steps.<id>.pass' },
  'condition/llm': { label: '语义判定', group: '处理', family: 'decision', icon: 'gate', out: '{ pass: boolean, reason: string }（强制 schema，不合按步失败）' },
  'transform/map': { label: '字段映射', group: '处理', family: 'map', icon: 'map', out: '具名字段字典（pass 归一布尔、cc 归一地址列表）' },
  'tool/write_file': { label: '写入文件', group: '输出', family: 'file', icon: 'write', out: '写入结果与最终路径' },
  'tool/send_email': { label: '发送邮件', group: '输出', family: 'mail', icon: 'mail', out: '投递结果（收件人须在 allowWrite 的 email: 内）' },
  'tool/notify_user': { label: '站内通知', group: '输出', family: 'mail', icon: 'bell', out: '通知写入结果' },
  'tool/create_task': { label: '创建任务', group: '输出', family: 'task', icon: 'check', out: '新建任务 ID 与状态' },
  'tool/update_task': { label: '更新任务', group: '输出', family: 'task', icon: 'check', out: '更新后的任务' },
}

export const PALETTE_GROUPS: Array<UsesMeta['group']> = ['输入', '处理', '输出']

/** 组件库按组展示的 uses（顺序即展示顺序） */
export const PALETTE_USES: string[] = [
  'tool/read_file',
  'tool/list_dir',
  'tool/search_files',
  'llm',
  'condition/eval',
  'condition/llm',
  'transform/map',
  'tool/write_file',
  'tool/send_email',
  'tool/notify_user',
  'tool/create_task',
  'tool/update_task',
]

export function metaForUses(uses: string): UsesMeta | null {
  const m = USES_META[String(uses || '').trim()]
  if (m) return m
  if (String(uses || '').trim().startsWith('api/')) {
    return { label: '站内 API', group: '输入', family: 'api', icon: 'api', out: '站内接口返回的 JSON 对象' }
  }
  return null
}

export function familyOfUses(uses: string): KindFamily {
  return metaForUses(uses)?.family || 'other'
}

/** 16×16 线性图标路径（组件库 / 检查器类型标记共用，避免引入图标库） */
export const KIND_ICONS: Record<string, string> = {
  file: 'M4 2h6l2 2v10H4z M10 2v3h3 M6.5 7h3 M6.5 9.5h3',
  write: 'M3 11l6.5-6.5 2 2L5 13H3z M9 5.5l1.5-1.5 2 2L11 7.5',
  search: 'M7 2a5 5 0 100 10A5 5 0 007 2zm4 9l3 3',
  api: 'M6 5l-3 3 3 3 M10 5l3 3-3 3 M9 3l-2 10',
  model: 'M8 1l1.6 4.4L14 7l-4.4 1.6L8 13l-1.6-4.4L2 7l4.4-1.6z',
  gate: 'M8 2l6 6-6 6-6-6z',
  map: 'M3 4h4v4H3z M9 2h4v4H9z M9 10h4v4H9z M5 8v4h4 M11 6v4',
  mail: 'M2 4h12v8H2z M2 5l6 4 6-4',
  bell: 'M8 2a4 4 0 00-4 4v3l-1 2h10l-1-2V6a4 4 0 00-4-4z M6.5 13a1.5 1.5 0 003 0',
  check: 'M3 8l3 3 7-7',
}

/** 生成 16×16 内联 SVG（stroke 走 currentColor） */
export function kindIcon(icon: string): string {
  const d = KIND_ICONS[icon] || KIND_ICONS.file
  return `<svg class="pse-svg" viewBox="0 0 16 16" aria-hidden="true"><path d="${d}"/></svg>`
}

// 常用 uses 的专用字段；不认识的 uses 仍走通用键值行
const SPEC: Record<string, FieldSpec[]> = {
  llm: [
    { key: 'prompt', label: 'prompt（用户提示词）', type: 'textarea', placeholder: '可用 {{ run.date }}、{{ steps.<id>.output }}' },
    { key: 'tools', label: 'tools（工具白名单，逗号分隔）', type: 'list', placeholder: 'read_file, search_files' },
    { key: 'maxRounds', label: 'maxRounds（工具轮次上限 0–20）', type: 'number' },
    { key: 'reasoning', label: 'reasoning（深度思考，无工具时先草稿再修订）', type: 'bool' },
  ],
  'condition/eval': [
    {
      key: 'expr', label: 'expr（判定表达式）', type: 'text',
      placeholder: "{{ run.date }} eq '2026-12-18'",
      hint: '比较符 eq / neq / in / gte / lte / contains / regex，逻辑 and / or / not（可加括号）；操作数取 {{ run.* }} 或 {{ steps.<id>.<字段> }}。',
    },
  ],
  'condition/llm': [
    { key: 'prompt', label: 'prompt（判定指令）', type: 'textarea', hint: '强制输出 {"pass": boolean, "reason": string}，不合 schema 按步失败。' },
  ],
  'tool/send_email': [
    { key: 'to', label: 'to（收件人）', type: 'text', placeholder: 'a@x.com, b@x.com' },
    { key: 'cc', label: 'cc（抄送，逗号分隔；支持插值）', type: 'text', placeholder: '{{ steps.route.cc }}' },
    { key: 'subject', label: 'subject（主题）', type: 'text' },
    { key: 'body', label: 'body（正文）', type: 'textarea', placeholder: '{{ steps.summary.output }}' },
  ],
  'tool/write_file': [
    { key: 'path', label: 'path（目标路径）', type: 'text', placeholder: '/notes/{{ run.date }}/out.md' },
    { key: 'content', label: 'content（文件内容）', type: 'textarea', placeholder: '{{ steps.summary.output }}' },
  ],
  'tool/read_file': [
    { key: 'path', label: 'path（文件路径）', type: 'text', placeholder: '/notes/a.md' },
  ],
  'tool/list_dir': [
    { key: 'path', label: 'path（目录）', type: 'text', placeholder: '/notes' },
  ],
  'tool/search_files': [
    { key: 'query', label: 'query（检索词）', type: 'text' },
    { key: 'topK', label: 'topK（返回条数 1–10）', type: 'number' },
  ],
  'tool/notify_user': [
    { key: 'subject', label: 'subject（主题）', type: 'text' },
    { key: 'body', label: 'body（正文）', type: 'textarea' },
  ],
  'tool/create_task': [
    { key: 'title', label: 'title（标题）', type: 'text' },
    { key: 'content', label: 'content（说明）', type: 'textarea' },
    { key: 'priority', label: 'priority（优先级）', type: 'select', options: ['high', 'medium', 'low'] },
    { key: 'status', label: 'status（状态）', type: 'select', options: ['todo', 'progress', 'done'] },
  ],
  'tool/update_task': [
    { key: 'taskId', label: 'taskId（任务 ID）', type: 'text' },
    { key: 'status', label: 'status（状态）', type: 'select', options: ['todo', 'progress', 'done'] },
    { key: 'priority', label: 'priority（优先级）', type: 'select', options: ['high', 'medium', 'low'] },
    { key: 'title', label: 'title（标题）', type: 'text' },
  ],
}

const API_FIELDS: FieldSpec[] = [
  { key: 'method', label: 'method', type: 'select', options: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'] },
  { key: 'body', label: 'body（请求体，JSON 对象）', type: 'textarea', placeholder: '{"key": "value"}' },
]

/** 该 uses 的专用字段；未知能力返回 null（走通用键值行） */
export function fieldsForUses(uses: string): FieldSpec[] | null {
  const u = String(uses || '').trim()
  if (!u) return null
  if (u.startsWith('api/')) return API_FIELDS
  return SPEC[u] || null
}

// 新增步骤的起始模板与 ID 前缀（点组件库即追加一个「能直接改」的步骤）
const NEW_STEP_DEFAULTS: Record<string, () => Record<string, unknown>> = {
  'tool/read_file': () => ({ path: '/notes/input.md' }),
  'tool/list_dir': () => ({ path: '/notes' }),
  'tool/search_files': () => ({ query: '' }),
  'llm': () => ({ prompt: '', tools: [], maxRounds: 5 }),
  'condition/eval': () => ({ expr: "{{ run.weekday }} eq '周五'" }),
  'condition/llm': () => ({ prompt: '' }),
  'transform/map': () => ({ subject: '', cc: [] }),
  'tool/write_file': () => ({ path: '/notes/{{ run.date }}/out.md', content: '' }),
  'tool/send_email': () => ({ to: '', cc: '', subject: '', body: '' }),
  'tool/notify_user': () => ({ subject: '', body: '' }),
  'tool/create_task': () => ({ title: '' }),
  'tool/update_task': () => ({ taskId: '' }),
}

const NEW_STEP_BASE_ID: Record<string, string> = {
  'tool/read_file': 'read',
  'tool/list_dir': 'list',
  'tool/search_files': 'search',
  'llm': 'generate',
  'condition/eval': 'check',
  'condition/llm': 'judge',
  'transform/map': 'map',
  'tool/write_file': 'write',
  'tool/send_email': 'send',
  'tool/notify_user': 'notify',
  'tool/create_task': 'task',
  'tool/update_task': 'update_task',
}

/** 新增步骤：按 uses 生成起始参数，id 自动避让（默认接在末尾，needs 缺省 = 依赖前一步） */
export function newStepForUses(uses: string, existing: RawStep[]): RawStep {
  const u = String(uses || '').trim()
  const ids = new Set(existing.map(s => String(s.id)))
  const base = NEW_STEP_BASE_ID[u] || 'step'
  let id = base
  let n = 2
  while (ids.has(id)) id = `${base}_${n++}`
  const step: RawStep = { id, uses: u }
  const make = NEW_STEP_DEFAULTS[u]
  if (make) step.with = make()
  return step
}
