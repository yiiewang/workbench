// Todo 标签（对应 iOS 日历的「日历分类」）：任务存 tags: string[]（后端 tasks.tags），
// 卡片/列表取首个标签展示；颜色按名称确定性分配——预设三色取自原型 09，
// 自定义标签走调色板哈希，保证同名同色、侧栏与卡片同源。
// 已接入真实字段（原按 task.id 假造的占位实现已移除）。

export interface TodoTag {
  name: string
  color: string
}

/** 预设标签（原型 09 侧栏三色） */
export const TODO_TAGS: TodoTag[] = [
  { name: 'pipeline', color: '#7c5cff' },
  { name: '移动端', color: '#22d3ee' },
  { name: '内容', color: '#ff4d9d' },
]

/** 自定义标签调色板（按名称哈希取色） */
const TAG_PALETTE = ['#7c5cff', '#22d3ee', '#ff4d9d', '#ffb020', '#34d399', '#8f93a8']

export function tagColor(name: string): string {
  const preset = TODO_TAGS.find(t => t.name === name)
  if (preset) return preset.color
  let sum = 0
  for (let i = 0; i < name.length; i++) sum += name.charCodeAt(i)
  return TAG_PALETTE[sum % TAG_PALETTE.length]
}

/** 任务的首个标签（未打标签返回 null） */
export function tagOfTask(task: { tags?: string[] } | null | undefined): TodoTag | null {
  const name = task?.tags?.[0]
  return name ? { name, color: tagColor(name) } : null
}

/** 任务的全部标签（含颜色），未打标签返回空数组 */
export function tagsOfTask(task: { tags?: string[] } | null | undefined): TodoTag[] {
  return (task?.tags || []).filter(Boolean).map(name => ({ name, color: tagColor(name) }))
}

/** 汇总任务集合的标签与计数（侧栏「标签 · 日历」区），按计数降序 */
export function collectTags(tasks: { tags?: string[] }[]): (TodoTag & { count: number })[] {
  const map = new Map<string, number>()
  for (const t of tasks) {
    for (const name of t.tags || []) {
      if (!name) continue
      map.set(name, (map.get(name) || 0) + 1)
    }
  }
  return [...map.entries()]
    .map(([name, count]) => ({ name, color: tagColor(name), count }))
    .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name))
}

/**
 * 标签显隐筛选：任务的所有标签都被隐藏时该任务隐藏。
 * 多标签任务只要有一个可见标签就保留；无标签任务始终可见（不受筛选影响）。
 */
export function isTaskVisible(task: { tags?: string[] } | null | undefined, hidden: string[]): boolean {
  const tags = (task?.tags || []).filter(Boolean)
  if (!tags.length || !hidden.length) return true
  return tags.some(name => !hidden.includes(name))
}
