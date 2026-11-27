// 定时任务执行记录：加载与展开（AiJobsView 专用）。
// 运行中的实时状态由「运行控制台」的 SSE 订阅负责（一次订阅同时驱动 DAG 与日志），
// 这里不再轮询 pipeline_runs——两套实时机制并存时状态会打架。
import { ref } from 'vue'
import { listAIJobRuns, type AIJobRun } from '../api/aiJobs'
import type { PipelineStepResult } from '../api/pipelines'

export function useJobRuns() {
  const runs = ref<AIJobRun[]>([])
  const runsLoading = ref(false)
  const runsOpen = ref(new Set<number>())

  function parseRunSteps(raw?: string): PipelineStepResult[] {
    if (!raw) return []
    try {
      const v = JSON.parse(raw)
      return Array.isArray(v) ? (v as PipelineStepResult[]) : []
    } catch {
      return []
    }
  }

  /** 执行记录里的步骤摘要（运行中的实时步骤在运行控制台查看） */
  function runStepList(r: AIJobRun): PipelineStepResult[] {
    return parseRunSteps(r.stepsSummary)
  }

  async function loadRuns(id: number) {
    runsLoading.value = true
    try {
      const data = await listAIJobRuns(id)
      runs.value = data?.runs || []
    } catch {
      runs.value = []
    } finally {
      runsLoading.value = false
    }
  }

  /** 展开/收起某条执行记录 */
  function toggleRun(i: number) {
    const s = new Set(runsOpen.value)
    if (s.has(i)) s.delete(i)
    else s.add(i)
    runsOpen.value = s
  }

  /** 切换选中任务时清空列表与展开态 */
  function resetRuns() {
    runs.value = []
    runsOpen.value = new Set()
  }

  return { runs, runsLoading, runsOpen, loadRuns, runStepList, toggleRun, resetRuns }
}
