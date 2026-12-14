// 定时任务 API（/api/jobs）：任务定义 + 触发规则（cron/enabled 由后端映射）。
import { apiCall } from '../lib/common'

/** 抄送选人用的用户目录（同组织、排除自己） */
export interface UserOption {
  id: number
  name: string
  /** 显示昵称（空 = 未设置，展示回退 name） */
  nickname?: string
  hasEmail: boolean
  /** 邮箱地址（选人弹窗搜索与展示用） */
  email?: string
  /** 未激活的邮箱联系人（只能被抄送，不能登录） */
  disabled?: boolean
}

export async function getUserDirectory(): Promise<{ users: UserOption[] }> {
  return apiCall('/api/users/directory')
}

// 录入邮箱联系人（平台里没有的邮箱也能直接被抄送；落库为禁用账户，管理员可启用）
// nickname 可选：添加时一起录入的显示名，如 274305882@qq.com(Tony~郭) 里的 Tony~郭
export async function createUserContact(email: string, nickname?: string): Promise<UserOption> {
  return apiCall('/api/users/contacts', {
    method: 'POST',
    json: { email, nickname: nickname || '' },
  })
}

export type AIJobTargetType = 'ai' | 'tool' | 'interface' | 'pipeline'

/** 执行对象：ai 用 prompt，tool/interface/pipeline 用各自字段 */
export interface AIJobTarget {
  type: AIJobTargetType
  prompt?: string
  tool?: string
  params?: Record<string, unknown>
  method?: string
  path?: string
  query?: Record<string, unknown>
  body?: unknown
  definition?: Record<string, unknown>
}

export interface AIJob {
  id: number
  name: string
  cronExpr: string
  prompt: string
  enabled: boolean
  /** 全局公共任务（只读，所有有邮箱的用户各自执行投递） */
  isGlobal?: boolean
  targetType?: AIJobTargetType
  target?: AIJobTarget
  allowWrite?: string[]
  retry?: number
  /** 投递配置：email 开关 + 抄送用户 id */
  notify?: { email?: boolean; cc?: number[] }
  /** context_json：渲染 prompt 的变量 + policy（打扰预算） */
  context?: Record<string, unknown>
  lastRunAt?: string
  lastStatus?: string
  createdAt?: string
}

export interface AIJobBody {
  name: string
  cronExpr: string
  prompt?: string
  enabled: boolean
  target?: AIJobTarget
  allowWrite?: string[]
  context?: Record<string, unknown>
  notify?: Record<string, unknown>
  retry?: number
}

export async function listAIJobs(): Promise<{ jobs: AIJob[] }> {
  return apiCall('/api/jobs')
}

// warnings：保存成功但定义形态可疑（如同一封邮件拆成多个 send_email 步骤、
// prompt 里有执行期不会展开的 {{占位符}}），不阻断保存，由界面提示。
export async function createAIJob(body: AIJobBody): Promise<{ id: number; warnings?: string[] }> {
  return apiCall('/api/jobs', {
    method: 'POST',
    json: body,
  })
}

export async function updateAIJob(id: number, body: AIJobBody): Promise<{ warnings?: string[] }> {
  return apiCall(`/api/jobs/${id}`, {
    method: 'PUT',
    json: body,
  })
}

export async function deleteAIJob(id: number): Promise<void> {
  return apiCall(`/api/jobs/${id}`, { method: 'DELETE' })
}

// 手动触发一次任务：后端异步执行，结果写 job_runs
export async function runAIJob(id: number): Promise<void> {
  return apiCall(`/api/jobs/${id}/run`, { method: 'POST' })
}

// 执行历史
export interface AIJobRun {
  id: number
  jobId: number
  ranAt: string
  status: string
  output: string
  targetType?: AIJobTargetType
  pipelineRunId?: string
  stepsSummary?: string
  errMsg?: string
  durationMs?: number
  finishedAt?: string
}

export async function listAIJobRuns(id: number, limit = 20): Promise<{ runs: AIJobRun[] }> {
  return apiCall(`/api/jobs/${id}/runs?limit=${limit}`)
}
