// 编排 API（/api/pipeline/*）：Definition 直调与运行状态查询。
// 编排流程内联在定时任务里，不单独固化模板。
import { apiCall } from '../lib/common'
import { openSSE } from '../lib/sse'

/** 流程图节点与 Inspector 共用的步骤结构（needs 已归一化） */
export interface PipelineGraphStep {
  id: string
  uses: string
  needs?: string[]
  when?: string
  /** 步骤级数据条件：布尔字面量或单个 {{ steps.<id>.<字段> }} 引用 */
  if?: string
  retry?: number
  with?: unknown
}

export interface PipelineStepResult {
  id: string
  uses: string
  /** pending 只在运行中的快照出现（未执行）；最终结果里未执行的步骤是 skipped */
  status: 'pending' | 'running' | 'ok' | 'failed' | 'skipped'
  output?: unknown
  error?: string
  /** 谁关掉了这一步：if（数据条件为假）/ when（状态补偿不满足）/ upstream（上游失败即停） */
  skippedBy?: string
  /** 跳过原因，原型 `{{ steps.gate.pass }} → false` */
  skipReason?: string
  /** llm 步的思考过程（非流式 Agent 一轮或多轮拼接） */
  reasoning?: string
  durationMs?: number
  /** 当前/最后是第几次尝试；attempts 为允许的总次数（retry+1） */
  attempt?: number
  attempts?: number
  /** 本步开始时间（Unix 毫秒）：运行中前端据此本地走秒 */
  startedAt?: number
  /** 本步执行日志（CI 风格）：运行中走 SSE log 增量，终态随结果归档 */
  log?: string
}

/** 一条步骤日志增量（SSE log 事件） */
export interface PipelineLogEvent {
  step: string
  text: string
  /** true = 订阅时的历史回放（覆盖该步已有日志，而非追加） */
  reset?: boolean
}

export interface PipelineRun {
  id: string
  name: string
  /** 后端以 json.RawMessage 返回对象（不是字符串） */
  definition?: unknown
  status: 'running' | 'done' | 'failed'
  steps?: PipelineStepResult[]
  error?: string
  startedAt: string
  updatedAt: string
  /** 前端本地模拟产生的运行（不落库；仅运行记录页当次会话可见） */
  simulated?: boolean
  simDate?: string
  simWeekday?: string
  simTotalMs?: number
  simCounts?: { ok: number; skipped: number; failed: number }
}

/** 运行视图头部用的元信息（由 PipelineRunView 向上抛出，避免页面重复取数） */
export interface PipelineRunMeta {
  name: string
  status: '' | 'running' | 'done' | 'failed'
  error: string
  startedAt: string
  done: number
  total: number
}

/** 直接提交一份 Definition 执行（不落模板） */
export async function runPipeline(definition: unknown): Promise<{ runId: string; started: boolean }> {
  return apiCall('/api/pipeline/run', {
    method: 'POST',
    json: { definition },
  })
}

export async function getPipelineRun(id: string): Promise<PipelineRun> {
  return apiCall(`/api/pipeline/runs/${id}`)
}

/** 最近运行列表（不含 definition / steps；列表页选中后再按 id 查详情） */
export async function listPipelineRuns(limit = 50): Promise<PipelineRun[]> {
  const data = await apiCall(`/api/pipeline/runs?limit=${limit}`)
  return Array.isArray(data?.runs) ? data.runs as PipelineRun[] : []
}

/**
 * 实时订阅一次编排运行（SSE）：GET /api/pipeline/runs/{id}/stream。
 * 事件：progress → onProgress（整份运行快照，steps 随 DAG 层推进增长）；
 * log → onLog（步骤日志增量，服务端按 200ms 合批；订阅时先回放已产生的日志）；
 * end → 正常结束（resolve）；error → 抛 Error。服务端还会发 ": keep-alive"
 * 注释行（心跳），解析时忽略。断流（非 end 结束）以 resolve 收场，由调用方
 * 决定是否降级拉取最终详情。
 */
export async function streamPipelineRun(
  id: string,
  opts: {
    onProgress: (run: PipelineRun) => void
    onLog?: (ev: PipelineLogEvent) => void
    signal?: AbortSignal
  },
): Promise<void> {
  await openSSE(`/api/pipeline/runs/${id}/stream`, { signal: opts.signal }, {
    events: {
      progress: (run) => {
        opts.onProgress(run as PipelineRun)
      },
      log: (ev) => {
        opts.onLog?.(ev as PipelineLogEvent)
      },
      end: () => true, // 终态：服务端随后关闭连接
      error: (obj) => {
        throw new Error(obj?.msg || '订阅编排运行失败')
      },
    },
  })
}
