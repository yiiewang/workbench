// 桌宠性格配置（纯 TS）。仅用于 AI 提示词与显眼主动动作判定；不改变本地规则动作概率。

import type { PetAIIntentAction } from './PetIntent'

export interface PetPersonalityTraits {
  curiosity: number
  energy: number
  affection: number
  calmness: number
}

export interface PetPersonality {
  id: string
  name: string
  summary: string
  traits: PetPersonalityTraits
  /** 计入“显眼主动动作”预算（每 5 分钟最多一次）的动作；需与 PetAIController 配置一致。 */
  conspicuousActions: readonly PetAIIntentAction[]
}

export const DEFAULT_PET_PERSONALITY: PetPersonality = {
  id: 'guga',
  name: '咕嘎',
  summary: '圆润可爱、亲近人的 Q 版企鹅连帽女孩；喜欢安静观察和轻量活动，不频繁打扰用户。',
  traits: {
    curiosity: 0.72,
    energy: 0.45,
    affection: 0.78,
    calmness: 0.65,
  },
  conspicuousActions: ['paw', 'jump'],
}

const PERSONALITIES = new Map<string, PetPersonality>([
  [DEFAULT_PET_PERSONALITY.id, DEFAULT_PET_PERSONALITY],
])

export function getPetPersonality(id?: string): PetPersonality {
  if (id && PERSONALITIES.has(id)) return PERSONALITIES.get(id) as PetPersonality
  return DEFAULT_PET_PERSONALITY
}
