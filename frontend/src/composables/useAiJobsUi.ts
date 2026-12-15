// AI JOBS 列表页 / 侧栏共享 UI 状态：
// - aiJobsQuery：主区搜索框与侧栏筛选框双向联动；
// - aiJobsPreviewId：列表页当前预览选中的任务（侧栏与主区共用同一高亮）。
import { ref } from 'vue'

export const aiJobsQuery = ref('')

export const aiJobsPreviewId = ref<number | null>(null)
