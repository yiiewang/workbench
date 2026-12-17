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

export const CALICO_CAT_PERSONALITY: PetPersonality = {
  id: 'calico-cat',
  name: '三花小猫',
  summary: '安静、好奇、亲近人的 Q 版三花小猫；喜欢安静观察和轻量活动，不频繁打扰用户。',
  traits: {
    curiosity: 0.72,
    energy: 0.45,
    affection: 0.78,
    calmness: 0.65,
  },
  conspicuousActions: ['paw', 'jump'],
}

const PERSONALITIES = new Map<string, PetPersonality>([
  [CALICO_CAT_PERSONALITY.id, CALICO_CAT_PERSONALITY],
])

export function getPetPersonality(id?: string): PetPersonality {
  if (id && PERSONALITIES.has(id)) return PERSONALITIES.get(id) as PetPersonality
  return CALICO_CAT_PERSONALITY
}
