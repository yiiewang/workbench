// 本地规则兜底（纯 TS）：严格保持原有 scheduleNext 自主行为概率与动作集合。
// 原逻辑：roll < 0.62 走动；< 0.78 坐下；< 0.89 伸懒腰；否则洗脸。
// 睡眠仍由 PetLayer 空闲超时逻辑控制，本模块不产生 sleep。
// 阶段 10.3：提供粗粒度时段与性格权重，只影响本地候选选择，不扩大 AI 白名单。

import type { PetPersonalityTraits } from './PetPersonality'

export const PET_LOCAL_RULE_THRESHOLDS = {
  walkBelow: 0.62,
  sitBelow: 0.78,
  stretchBelow: 0.89,
} as const

export type PetLocalDecision =
  | { type: 'walk' }
  | { type: 'action'; action: 'sit' | 'stretch' | 'groom' }

/** 输入 [0,1) 随机数，返回与原 scheduleNext() 完全一致的本地自主行为决策。 */
export function choosePetLocalDecision(roll: number = Math.random()): PetLocalDecision {
  const value = Number.isFinite(roll) ? Math.min(Math.max(roll, 0), 0.999_999_999) : 0
  if (value < PET_LOCAL_RULE_THRESHOLDS.walkBelow) return { type: 'walk' }
  if (value < PET_LOCAL_RULE_THRESHOLDS.sitBelow) return { type: 'action', action: 'sit' }
  if (value < PET_LOCAL_RULE_THRESHOLDS.stretchBelow) return { type: 'action', action: 'stretch' }
  return { type: 'action', action: 'groom' }
}

/** 时段只取四个粗粒度本地时钟桶；不读取业务事件、页面文本或时区细节。 */
export type PetDaypart = 'morning' | 'afternoon' | 'evening' | 'night'

export function toPetDaypart(hour: unknown): PetDaypart {
  if (typeof hour !== 'number' || !Number.isFinite(hour)) return 'night'
  const normalized = ((Math.floor(hour) % 24) + 24) % 24
  if (normalized >= 5 && normalized < 12) return 'morning'
  if (normalized >= 12 && normalized < 18) return 'afternoon'
  if (normalized >= 18 && normalized < 22) return 'evening'
  return 'night'
}

/** 10.3 本地自主行为权重；动作仍属于本地规则既有集合。 */
export interface PetNaturalLocalWeights {
  readonly walk: number
  readonly sit: number
  readonly stretch: number
  readonly groom: number
}

const BASE_WEIGHTS: Readonly<Record<PetDaypart, PetNaturalLocalWeights>> = Object.freeze({
  morning: { walk: 0.62, sit: 0.16, stretch: 0.16, groom: 0.06 },
  afternoon: { walk: 0.58, sit: 0.16, stretch: 0.18, groom: 0.08 },
  evening: { walk: 0.52, sit: 0.22, stretch: 0.16, groom: 0.10 },
  night: { walk: 0.42, sit: 0.33, stretch: 0.15, groom: 0.10 },
})

function clampTrait(value: unknown, fallback: number): number {
  return typeof value === 'number' && Number.isFinite(value)
    ? Math.min(Math.max(value, 0), 1)
    : fallback
}

/** 性格只做小幅、可回滚的权重偏移；参数不写入存储，也不改变 AI 动作白名单。 */
export function getNaturalLocalWeights(
  daypart: PetDaypart,
  traits: Partial<PetPersonalityTraits> | null | undefined = null,
): PetNaturalLocalWeights {
  const base = BASE_WEIGHTS[daypart] ?? BASE_WEIGHTS.night
  const energy = clampTrait(traits?.energy, 0.45)
  const calmness = clampTrait(traits?.calmness, 0.65)
  const curiosity = clampTrait(traits?.curiosity, 0.72)
  const affection = clampTrait(traits?.affection, 0.78)
  const activityBias = (energy - 0.45) * 0.10 - (calmness - 0.65) * 0.06
  const stretchBias = (curiosity - 0.72) * 0.05
  const groomBias = (affection - 0.78) * 0.04
  const sitBias = -activityBias - stretchBias - groomBias
  const raw = {
    walk: base.walk + activityBias,
    sit: base.sit + sitBias,
    stretch: base.stretch + stretchBias,
    groom: base.groom + groomBias,
  }
  const safe = {
    walk: Math.max(0.05, raw.walk),
    sit: Math.max(0.05, raw.sit),
    stretch: Math.max(0.05, raw.stretch),
    groom: Math.max(0.05, raw.groom),
  }
  const total = safe.walk + safe.sit + safe.stretch + safe.groom
  return {
    walk: safe.walk / total,
    sit: safe.sit / total,
    stretch: safe.stretch / total,
    groom: safe.groom / total,
  }
}

/** 按给定权重选择本地动作；非法随机数按 0 处理，结果始终落在既有本地规则动作集合。 */
export function chooseWeightedLocalDecision(
  weights: PetNaturalLocalWeights,
  roll: number = Math.random(),
): PetLocalDecision {
  const value = Number.isFinite(roll) ? Math.min(Math.max(roll, 0), 0.999_999_999) : 0
  const ranges = getNaturalLocalWeightRanges(weights)
  if (value < ranges.walkBelow) return { type: 'walk' }
  if (value < ranges.sitBelow) return { type: 'action', action: 'sit' }
  if (value < ranges.stretchBelow) return { type: 'action', action: 'stretch' }
  return { type: 'action', action: 'groom' }
}

/** 测试与边界断言使用的只读累积阈值。 */
export function getNaturalLocalWeightRanges(weights: PetNaturalLocalWeights): {
  readonly walkBelow: number
  readonly sitBelow: number
  readonly stretchBelow: number
} {
  const total = weights.walk + weights.sit + weights.stretch + weights.groom
  const safeTotal = Number.isFinite(total) && total > 0 ? total : 1
  const walk = Math.max(0, weights.walk) / safeTotal
  const sit = Math.max(0, weights.sit) / safeTotal
  const stretch = Math.max(0, weights.stretch) / safeTotal
  return {
    walkBelow: walk,
    sitBelow: walk + sit,
    stretchBelow: walk + sit + stretch,
  }
}
