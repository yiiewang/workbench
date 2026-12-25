import type { AttentionFocus } from '../living-pet/attention/AttentionObserver'

let current: AttentionFocus | null = null
let sink: ((focus: AttentionFocus | null) => void) | null = null

function valid(focus: AttentionFocus): boolean {
  if (focus.mode !== 'view' && focus.mode !== 'edit') return false
  if (!['home', 'file', 'todo', 'jobs', 'runs', 'inbox', 'ai-chat', 'other'].includes(focus.module)) return false
  if (focus.objectType === 'none') return focus.objectId === '' && focus.mode === 'view'
  if (!focus.objectId || focus.objectId.length > 200 || /[\u0000-\u001f\u007f]/.test(focus.objectId)) return false
  return ['file', 'task', 'job', 'run', 'inbox-message', 'ai-session'].includes(focus.objectType)
}

export function registerPetFocusSink(fn: ((focus: AttentionFocus | null) => void) | null): void {
  sink = fn
  // 挂载前已由视图适配器写入的初始焦点在注册 sink 时补发一次，避免首屏丢失
  if (fn && current) fn({ ...current })
}

export function setPetFocus(focus: AttentionFocus): void {
  if (!valid(focus)) return
  current = { ...focus }
  sink?.(current)
}

export function clearPetFocus(): void {
  current = null
  sink?.(null)
}

/** 仅当当前焦点属于指定模块时清空，避免其它视图卸载时误清当前焦点 */
export function clearPetFocusIfModule(module: AttentionFocus['module']): void {
  if (current && current.module === module) clearPetFocus()
}

export function getPetFocus(): AttentionFocus | null {
  return current
}
