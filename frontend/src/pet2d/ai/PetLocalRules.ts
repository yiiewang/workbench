// 本地规则兜底（纯 TS）：严格保持原有 scheduleNext 自主行为概率与动作集合。
// 原逻辑：roll < 0.62 走动；< 0.78 坐下；< 0.89 伸懒腰；否则洗脸。
// 睡眠仍由 PetLayer 原有空闲超时逻辑控制，本模块不产生 sleep。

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
