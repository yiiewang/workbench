// 定时任务表单：Definition 编辑 + 校验 + 提交体组装（AiJobsView 专用）。
// 任务统一存 pipeline Definition（后端 jobs.target 只接受 pipeline 类型），
// 因此表单只有 Definition 一个编辑面，不再保留 ai/tool/interface 快捷表单的残留状态。
import { ref } from 'vue'
import type { AIJob, AIJobBody } from '../api/aiJobs'
import { prettyJson } from '../lib/common'

/** 新建任务的默认 Definition（索引巡检示例） */
export const DEFAULT_DEF = JSON.stringify({
  name: '索引巡检',
  allowWrite: [],
  steps: [
    { id: 'check', uses: 'tool/reindex_status' },
    { id: 'summary', uses: 'llm', with: { prompt: '根据 {{ steps.check.output }} 用一句话总结索引状态' } },
  ],
}, null, 2)

/** 观察型任务的 Definition：只给一个感知工具，值得说才输出，否则 SKIP（runner 不投递） */
const OBSERVE_DEF = JSON.stringify({"name": "每日观察", "allowWrite": ["files", "web_search", "sandbox"], "steps": [{"id": "observe", "uses": "llm", "with": {"maxRounds": 8, "tools": ["recall", "query_activity", "remember", "files", "web_search", "sandbox"], "prompt": "你是用户的私人助理，在这台工作台上帮他盯着事情。\n你有这些能力：长期记忆（recall / remember）、动静感知（query_activity）、文件读写（files）、网页检索（web_search）、代码沙箱（sandbox）。\n本轮：\n1. 先 recall 查相关记忆，再用 query_activity 看最近的动静（tasks / files / audit / chats / inbox，挑相关的查）\n2. 判断有没有「他不知道、但值得知道」的事——同一问题问了多次、任务卡住、几处改动指向同一个根因\n3. 需要外部信息时用 web_search 核实；需要计算或批量检查文件时用 sandbox 跑一段脚本；结论值得留档就 write_file 写到你自己的文件里\n4. 没有值得说的：只输出 SKIP，不写记忆、不解释\n5. 有：remember 记下结论，再输出一条不超过 4 行的消息（结论 / 依据 / 下一步）\n说话方式：像同事发消息，一句话说清结论，别寒暄、别列长清单、别说「我观察到」。这是发给用户看的正文，不要输出 JSON、不要标题。"}}]}, null, 2)

/** 表单模板：只在新建时预填，不新增页面 */
export interface AIJobTemplate {
  key: string
  label: string
  desc: string
  apply: (f: AIJobForm) => void
}

export const JOB_TEMPLATES: AIJobTemplate[] = [
  { key: 'blank', label: '空白', desc: '自己写 Definition', apply: () => {} },
  {
    key: 'observe',
    label: '观察型',
    desc: '定时读动静，可用检索/沙箱/文件工具核查，结论记进记忆',
    apply: (f) => {
      f.name = '每日观察'
      f.cronExpr = '0 */2 * * *'
      f.definition = OBSERVE_DEF
      f.allowWrite = ''
      f.retry = 0
      f.quotaPerDay = 3
      f.quietOn = true
      f.quietStart = '23:00'
      f.quietEnd = '08:00'
    },
  },
]

export const CRON_PRESETS: { label: string; expr: string }[] = [
  { label: '每天 18:00', expr: '0 18 * * *' },
  { label: '每天 09:00', expr: '0 9 * * *' },
  { label: '每周一 09:00', expr: '0 9 * * 1' },
  { label: '每周五 18:00', expr: '0 18 * * 5' },
  { label: '每小时整点', expr: '0 * * * *' },
]

export interface AIJobForm {
  name: string
  cronExpr: string
  enabled: boolean
  definition: string
  allowWrite: string
  retry: number
  /** 每天最多执行次数；0 = 不限（写入 context.policy.quota.perDay） */
  quotaPerDay: number
  /** 静默时段开关；关闭时不写 policy.quiet */
  quietOn: boolean
  quietStart: string
  quietEnd: string
  /** context_json 里除 policy 之外的键，编辑时原样保留（tasks / ragTopK 等） */
  contextRest: Record<string, unknown>
  /** 原任务是否带 policy：用来在清空预算时显式写 policy:null（否则后端会保留旧值） */
  hadPolicy: boolean
  /** 事件订阅：job.failed / task.overdue，写 context.subscribe */
  subscribe: string[]
  hadSubscribe: boolean
  /** 是否开启邮件投递（写 notify.email） */
  emailOn: boolean
  /** 抄送用户 id（写 notify.cc）；直接选 users 表里的人 */
  ccUserIds: number[]
}

/** 空表单：新建场景（cron 默认每天 18:00） */
export function emptyAIJobForm(): AIJobForm {
  return {
    name: '',
    cronExpr: '0 18 * * *',
    enabled: true,
    definition: DEFAULT_DEF,
    allowWrite: '',
    retry: 0,
    quotaPerDay: 0,
    quietOn: false,
    quietStart: '23:00',
    quietEnd: '08:00',
    contextRest: {},
    hadPolicy: false,
    subscribe: [],
    hadSubscribe: false,
    emailOn: false,
    ccUserIds: [],
  }
}

export function useAIJobForm() {
  const form = ref<AIJobForm>(emptyAIJobForm())

  /** 任务 → 表单（Definition 美化后展示；缺省时用示例 Definition） */
  function fillForm(j: AIJob) {
    const t = j.target as { definition?: unknown } | undefined
    const ctx = { ...(j.context || {}) } as Record<string, unknown>
    const hadPolicy = Object.prototype.hasOwnProperty.call(ctx, 'policy')
    const policy = (ctx.policy || {}) as {
      quota?: { perDay?: number }
      quiet?: string[]
    }
    delete ctx.policy
    const subscribe = Array.isArray(ctx.subscribe) ? (ctx.subscribe as string[]) : []
    const hadSubscribe = Object.prototype.hasOwnProperty.call(ctx, 'subscribe')
    delete ctx.subscribe
    const quiet = Array.isArray(policy.quiet) ? policy.quiet : []
    form.value = {
      name: j.name,
      cronExpr: j.cronExpr,
      enabled: j.enabled,
      definition: t?.definition ? prettyJson(t.definition) : DEFAULT_DEF,
      allowWrite: (j.allowWrite || []).join(', '),
      retry: j.retry || 0,
      quotaPerDay: policy.quota?.perDay && policy.quota.perDay > 0 ? policy.quota.perDay : 0,
      quietOn: quiet.length === 2,
      quietStart: quiet[0] || '23:00',
      quietEnd: quiet[1] || '08:00',
      contextRest: ctx,
      hadPolicy,
      subscribe,
      hadSubscribe,
      emailOn: j.notify?.email === true,
      ccUserIds: Array.isArray(j.notify?.cc) ? [...j.notify!.cc!] : [],
    }
  }

  function parseDefinition(raw: string): unknown {
    try {
      return JSON.parse(raw)
    } catch {
      throw new Error('Definition 不是合法 JSON')
    }
  }

  /** 保存前校验：返回错误文案，空串 = 通过 */
  function validateForm(): string {
    if (!form.value.name.trim()) return '任务名称必填'
    if (!form.value.cronExpr.trim()) return 'cron 表达式必填'
    if (!form.value.definition.trim()) return '编排 Definition 必填'
    try {
      parseDefinition(form.value.definition)
    } catch (e: any) {
      return e.message
    }
    return ''
  }

  /** 表单 → POST/PUT /api/jobs 请求体（target 统一 pipeline） */
  function buildBody(): AIJobBody {
    const context: Record<string, unknown> = { ...form.value.contextRest }
    const policy: Record<string, unknown> = {}
    if (form.value.quotaPerDay > 0) {
      policy.quota = { perDay: form.value.quotaPerDay }
    }
    if (form.value.quietOn) {
      policy.quiet = [form.value.quietStart, form.value.quietEnd]
    }
    if (form.value.subscribe.length) {
      context.subscribe = [...form.value.subscribe]
    } else if (form.value.hadSubscribe) {
      // 显式清空：后端对空 context 走 COALESCE，不写就把旧订阅留下了
      context.subscribe = []
    }
    if (Object.keys(policy).length) {
      context.policy = policy
    } else if (form.value.hadPolicy) {
      // 显式清空：后端对空 context 走 COALESCE 保留旧值，写 null 才能真正去掉
      context.policy = null
    }
    return {
      name: form.value.name.trim(),
      cronExpr: form.value.cronExpr.trim(),
      enabled: form.value.enabled,
      allowWrite: form.value.allowWrite.split(',').map(x => x.trim()).filter(Boolean),
      retry: form.value.retry,
      // 投递：邮件开关 + 抄送（直接存 users.id，后端发送时解析邮箱）
      notify: { email: form.value.emailOn, cc: [...form.value.ccUserIds] },
      ...(Object.keys(context).length ? { context } : {}),
      target: {
        type: 'pipeline',
        definition: parseDefinition(form.value.definition) as Record<string, unknown>,
      },
    }
  }

  /** 事件订阅开关 */
  function toggleSubscribe(name: string) {
    const list = form.value.subscribe
    form.value.subscribe = list.includes(name) ? list.filter((x) => x !== name) : [...list, name]
  }

  /** 应用模板：保留 contextRest（编辑态切换模板不丢其他 context 键） */
  function applyTemplate(key: string) {
    const tpl = JOB_TEMPLATES.find((t) => t.key === key)
    if (!tpl) return
    tpl.apply(form.value)
  }

  return { form, emptyAIJobForm, fillForm, validateForm, buildBody, applyTemplate, toggleSubscribe }
}
