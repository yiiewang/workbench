// Shared reactive state for TodoApp — allows TodoSidebar and TodoView to share a single data source.
// useTodoApp imports from here instead of declaring local refs; TodoSidebar imports directly.
import { ref } from 'vue'
import type { Member } from '../api/tasks'

// ============================================================
// Core Task Data
// ============================================================
export const tasks = ref<any[]>([])
export const orgTasks = ref<any[]>([])

// Sidebar ↔ Main selection sync
export const activeTaskId = ref<string | null>(null)

// 当前视图（四象限 / 看板 / 日历）：顶栏分段控件与侧栏「视图」共用同一状态
export const todoView = ref<'quadrant' | 'board' | 'calendar'>('quadrant')

// 侧栏「标签 · 日历」显隐筛选：被取消勾选的标签，其任务在四象限/看板/日历中隐藏
// （任务含多个标签时，只要仍有一个可见标签就保留；无标签任务始终可见）
export const hiddenTags = ref<string[]>([])

// 新建任务请求：侧栏 CTA（没有编辑器上下文）递增，TodoView 监听后打开创建弹窗
export const createSignal = ref(0)

// ============================================================
// Member Switching
// ============================================================
export const viewingMember = ref<string | null>(null)
export const orgMembers = ref<Member[]>([])

// ============================================================
// Sync Status
// ============================================================
export const syncStatus = ref<'idle' | 'syncing' | 'error'>('idle')
export const lastSyncError = ref('')

// ============================================================
// Task Edit Modal
// ============================================================
export const showModal = ref(false)
export const isCreating = ref(false)
export const editingTask = ref<Record<string, any>>({})
export const editingDateRange = ref<string[]>([])

// ============================================================
// Task Conflict Card（409 任务级冲突：本地 vs 服务端对比）
// ============================================================
export const conflictCard = ref<any>(null)
