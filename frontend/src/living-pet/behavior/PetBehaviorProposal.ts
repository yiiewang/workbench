// 阶段 7.3：事件驱动的受限行为建议类型（纯类型/常量，无 Vue/DOM/AI/PetLayer 依赖）。
// V1 只允许低显露动作 look，不接受坐标、DOM、自由文本、业务详情或工具调用。

export const PET_BEHAVIOR_ACTIONS = ['look'] as const

export type PetBehaviorAction = (typeof PET_BEHAVIOR_ACTIONS)[number]

export type PetBehaviorReasonCode = 'user-returned' | 'ai-panel-opened' | 'job-run-succeeded' | 'natural-sequence' | 'daypart-transition'

export type PetBehaviorPriority = 'event-suggestion' | 'natural-sequence'

export type PetBehaviorSourceEventType = 'user:returned' | 'business:ui-signal' | 'business:action-succeeded' | 'natural:sequence'

export type PetBehaviorSourceKind = 'activity' | 'businessEvents'

/** 短生命周期行为建议；过期、脏数据或宿主强约束不允许时必须被直接丢弃。 */
export interface PetBehaviorProposal {
  readonly proposalId: string
  readonly action: PetBehaviorAction
  readonly reasonCode: PetBehaviorReasonCode
  readonly priority: PetBehaviorPriority
  readonly durationMs: number
  readonly interruptible: true
  readonly createdAt: number
  readonly expiresAt: number
  readonly sourceEventType: PetBehaviorSourceEventType
}

/** PetLayer 在唯一调度器自然空闲窗口提供的只读宿主快照（不含坐标/ref/DOM/AI 内部状态）。 */
export interface PetBehaviorHostSnapshot {
  readonly enabled: boolean
  readonly hostVisible: boolean
  readonly documentHidden: boolean
  readonly roam: boolean
  readonly reducedMotion: boolean
  readonly menuOpen: boolean
  readonly dragging: boolean
  readonly busy: boolean
  readonly state: string
  readonly hasTarget: boolean
  readonly now: number
}

/** 行为策略可注入配置；默认值按阶段 7.3 审核通过的保守参数。 */
export interface PetBehaviorConfig {
  readonly pendingTtlMs: number
  readonly globalCooldownMs: number
  readonly sameActionCooldownMs: number
  readonly lookCooldownMs: number
  readonly businessReminderCooldownMs: number
  readonly maxProposalsPer10Min: number
  readonly proposalFrequencyWindowMs: number
  readonly lookDurationMs: number
  readonly sequenceLookBiasMs: number
  readonly sequenceActionBiasMs: number
}

export const DEFAULT_PET_BEHAVIOR_CONFIG: PetBehaviorConfig = Object.freeze({
  pendingTtlMs: 15_000,
  globalCooldownMs: 20_000,
  sameActionCooldownMs: 120_000,
  lookCooldownMs: 60_000,
  businessReminderCooldownMs: 120_000,
  maxProposalsPer10Min: 3,
  proposalFrequencyWindowMs: 600_000,
  lookDurationMs: 1_600,
  sequenceLookBiasMs: 1_200,
  sequenceActionBiasMs: 2_000,
})

/** 规范化配置：非法/缺失字段回退保守默认值。 */
export function normalizePetBehaviorConfig(partial?: Partial<PetBehaviorConfig>): PetBehaviorConfig {
  const pickPositive = (value: unknown, fallback: number): number => {
    return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : fallback
  }
  const maxPerWindow = partial?.maxProposalsPer10Min
  const maxProposals = typeof maxPerWindow === 'number' && Number.isFinite(maxPerWindow) && maxPerWindow >= 1
    ? Math.floor(maxPerWindow)
    : DEFAULT_PET_BEHAVIOR_CONFIG.maxProposalsPer10Min
  return {
    pendingTtlMs: pickPositive(partial?.pendingTtlMs, DEFAULT_PET_BEHAVIOR_CONFIG.pendingTtlMs),
    globalCooldownMs: pickPositive(partial?.globalCooldownMs, DEFAULT_PET_BEHAVIOR_CONFIG.globalCooldownMs),
    sameActionCooldownMs: pickPositive(partial?.sameActionCooldownMs, DEFAULT_PET_BEHAVIOR_CONFIG.sameActionCooldownMs),
    lookCooldownMs: pickPositive(partial?.lookCooldownMs, DEFAULT_PET_BEHAVIOR_CONFIG.lookCooldownMs),
    businessReminderCooldownMs: pickPositive(
      partial?.businessReminderCooldownMs,
      DEFAULT_PET_BEHAVIOR_CONFIG.businessReminderCooldownMs,
    ),
    maxProposalsPer10Min: maxProposals,
    proposalFrequencyWindowMs: pickPositive(
      partial?.proposalFrequencyWindowMs,
      DEFAULT_PET_BEHAVIOR_CONFIG.proposalFrequencyWindowMs,
    ),
    lookDurationMs: pickPositive(partial?.lookDurationMs, DEFAULT_PET_BEHAVIOR_CONFIG.lookDurationMs),
    sequenceLookBiasMs: pickPositive(
      partial?.sequenceLookBiasMs,
      DEFAULT_PET_BEHAVIOR_CONFIG.sequenceLookBiasMs,
    ),
    sequenceActionBiasMs: pickPositive(
      partial?.sequenceActionBiasMs,
      DEFAULT_PET_BEHAVIOR_CONFIG.sequenceActionBiasMs,
    ),
  }
}
