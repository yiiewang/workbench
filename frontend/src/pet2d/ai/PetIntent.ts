// 桌宠 AI 行为意图：白名单动作、严格 JSON 解析与校验（纯 TS，无 Vue/DOM/Canvas 依赖）。
// 安全约束：AI 只能输出白名单动作；sleep/drag/thrown/touch/puff/pounce 等一律拒绝；
// 不允许坐标、目标点、DOM、HTML、脚本、工具调用、文件/聊天/身份信息。

export const PET_AI_ALLOWED_ACTIONS = [
  'idle',
  'look',
  'walk',
  'run',
  'sit',
  'groom',
  'stretch',
  'paw',
  'jump',
] as const

export type PetAIIntentAction = (typeof PET_AI_ALLOWED_ACTIONS)[number]

/** 明确禁止由 AI 输出的既有语义状态/动作（sleep 仅允许本地超时触发）。 */
export const PET_AI_FORBIDDEN_ACTIONS = [
  'drag',
  'thrown',
  'touch',
  'puff',
  'pounce',
  'sleep',
] as const

export type PetAIIntentPriority = 'low' | 'normal' | 'high'

export interface PetIntent {
  action: PetAIIntentAction
  /** 仅内部诊断，不展示为气泡、不执行 HTML */
  reason: string
  priority: PetAIIntentPriority
  duration: number
  interruptible: boolean
}

export const PET_INTENT_DEFAULTS = {
  maxResponseChars: 2048,
  maxReasonLength: 120,
  minDurationMs: 400,
  maxDurationMs: 10_000,
} as const

const ALLOWED_ACTION_SET: ReadonlySet<string> = new Set(PET_AI_ALLOWED_ACTIONS)
const FORBIDDEN_ACTION_SET: ReadonlySet<string> = new Set(PET_AI_FORBIDDEN_ACTIONS)
const ALLOWED_PRIORITIES: ReadonlySet<string> = new Set(['low', 'normal', 'high'])
const REQUIRED_KEYS = ['action', 'reason', 'priority', 'duration', 'interruptible'] as const

export type PetIntentRejectReason =
  | 'empty'
  | 'response_too_large'
  | 'invalid_json'
  | 'not_object'
  | 'missing_field'
  | 'unknown_field'
  | 'invalid_action'
  | 'forbidden_action'
  | 'invalid_reason'
  | 'invalid_priority'
  | 'invalid_duration'
  | 'invalid_interruptible'

export type PetIntentParseResult =
  | { ok: true; intent: PetIntent }
  | { ok: false; reason: PetIntentRejectReason; detail?: string }

export interface PetIntentParseOptions {
  maxResponseChars?: number
  maxReasonLength?: number
  minDurationMs?: number
  maxDurationMs?: number
}

export function isAllowedPetIntentAction(value: unknown): value is PetAIIntentAction {
  return typeof value === 'string' && ALLOWED_ACTION_SET.has(value)
}

export function isForbiddenPetIntentAction(value: unknown): boolean {
  return typeof value === 'string' && FORBIDDEN_ACTION_SET.has(value)
}

function reject(reason: PetIntentRejectReason, detail?: string): PetIntentParseResult {
  return detail ? { ok: false, reason, detail } : { ok: false, reason }
}

export function parseAndValidatePetIntent(
  raw: unknown,
  options: PetIntentParseOptions = {},
): PetIntentParseResult {
  const maxResponseChars = options.maxResponseChars ?? PET_INTENT_DEFAULTS.maxResponseChars
  const maxReasonLength = options.maxReasonLength ?? PET_INTENT_DEFAULTS.maxReasonLength
  const minDurationMs = options.minDurationMs ?? PET_INTENT_DEFAULTS.minDurationMs
  const maxDurationMs = options.maxDurationMs ?? PET_INTENT_DEFAULTS.maxDurationMs

  let value: unknown
  if (typeof raw === 'string') {
    if (raw.length > maxResponseChars) return reject('response_too_large', `length=${raw.length}`)
    const trimmed = raw.trim()
    if (!trimmed) return reject('empty')
    try {
      value = JSON.parse(trimmed) as unknown
    } catch {
      return reject('invalid_json')
    }
  } else if (raw && typeof raw === 'object') {
    // Mock/测试可直接给对象；仍按同一 JSON 大小限制与白名单校验。
    let serialized = ''
    try {
      serialized = JSON.stringify(raw)
    } catch {
      return reject('invalid_json')
    }
    if (serialized.length > maxResponseChars) {
      return reject('response_too_large', `length=${serialized.length}`)
    }
    value = raw
  } else {
    return reject('empty')
  }

  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    return reject('not_object')
  }
  const record = value as Record<string, unknown>
  for (const key of REQUIRED_KEYS) {
    if (!(key in record)) return reject('missing_field', key)
  }
  for (const key of Object.keys(record)) {
    if (!(REQUIRED_KEYS as readonly string[]).includes(key)) return reject('unknown_field', key)
  }

  const action = record.action
  if (typeof action !== 'string' || !action) return reject('invalid_action')
  if (FORBIDDEN_ACTION_SET.has(action)) return reject('forbidden_action', action)
  if (!ALLOWED_ACTION_SET.has(action)) return reject('invalid_action', action)

  const reasonRaw = record.reason
  if (typeof reasonRaw !== 'string') return reject('invalid_reason')
  const reason = reasonRaw.trim()
  if (!reason || reason.length > maxReasonLength) return reject('invalid_reason')

  const priority = record.priority
  if (typeof priority !== 'string' || !ALLOWED_PRIORITIES.has(priority)) {
    return reject('invalid_priority')
  }

  const duration = record.duration
  if (
    typeof duration !== 'number'
    || !Number.isFinite(duration)
    || duration < minDurationMs
    || duration > maxDurationMs
  ) {
    return reject('invalid_duration')
  }

  const interruptible = record.interruptible
  if (typeof interruptible !== 'boolean') return reject('invalid_interruptible')

  return {
    ok: true,
    intent: {
      action: action as PetAIIntentAction,
      reason,
      priority: priority as PetAIIntentPriority,
      duration: Math.round(duration),
      interruptible,
    },
  }
}
