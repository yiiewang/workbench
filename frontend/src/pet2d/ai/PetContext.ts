// 桌宠 AI 上下文：只包含桌宠自身状态与交互摘要，不含用户文件/聊天/身份/精确坐标。
// 纯 TS，无 Vue/DOM/Canvas 依赖；时间/页面可见性由宿主以快照形式传入。

export type PetAIEmotion = 'calm' | 'curious' | 'happy' | 'sleepy' | 'affectionate' | 'startled'
export type PetAIZone = 'left' | 'center' | 'right'
export type PetAITimeOfDay = 'morning' | 'afternoon' | 'evening' | 'night'

/** PetLayer 通过只读快照向 AI 层暴露的最小宿主状态（不暴露 DOM/内部 ref）。 */
export interface PetAIHostSnapshot {
  characterId: string
  characterLabel: string
  state: string
  mood: string
  enabled: boolean
  hostVisible: boolean
  documentHidden: boolean
  roam: boolean
  reducedMotion: boolean
  menuOpen: boolean
  dragging: boolean
  busy: boolean
  idleMs: number
  zone: PetAIZone
}

export interface PetContext {
  version: 1
  character: {
    id: string
    label: string
    personalityId: string
  }
  state: {
    behavior: string
    mood: string
    emotion: PetAIEmotion
    idleBucket: number
    zone: PetAIZone
  }
  environment: {
    timeOfDay: PetAITimeOfDay
    pageVisible: boolean
    roam: boolean
    reducedMotion: boolean
  }
  interaction: {
    lastEvent: string
    countBucket: number
  }
}

export interface BuildPetContextInput {
  snapshot: PetAIHostSnapshot
  emotion: PetAIEmotion
  lastUserEvent: string
  interactionCount: number
  now: number
  personalityId?: string
}

function cleanText(value: string, maxLength: number): string {
  return value.replace(/[\u0000-\u001f\u007f]/g, '').trim().slice(0, maxLength)
}

function toTimeOfDay(now: number): PetAITimeOfDay {
  const hour = new Date(now).getHours()
  if (hour >= 5 && hour < 12) return 'morning'
  if (hour >= 12 && hour < 18) return 'afternoon'
  if (hour >= 18 && hour < 23) return 'evening'
  return 'night'
}

function toZone(zone: PetAIZone): PetAIZone {
  return zone === 'left' || zone === 'right' ? zone : 'center'
}

export function buildPetContext(input: BuildPetContextInput): PetContext {
  const { snapshot } = input
  const idleBucket = Math.min(99, Math.max(0, Math.floor(Math.max(0, snapshot.idleMs) / 30_000)))
  const countBucket = Math.min(20, Math.max(0, Math.floor(Math.max(0, input.interactionCount) / 3)))
  return {
    version: 1,
    character: {
      id: cleanText(snapshot.characterId, 48),
      label: cleanText(snapshot.characterLabel, 48),
      personalityId: cleanText(input.personalityId ?? 'calico-cat', 48),
    },
    state: {
      behavior: cleanText(snapshot.state, 24),
      mood: cleanText(snapshot.mood, 24),
      emotion: input.emotion,
      idleBucket,
      zone: toZone(snapshot.zone),
    },
    environment: {
      timeOfDay: toTimeOfDay(input.now),
      pageVisible: snapshot.hostVisible && !snapshot.documentHidden,
      roam: snapshot.roam,
      reducedMotion: snapshot.reducedMotion,
    },
    interaction: {
      lastEvent: cleanText(input.lastUserEvent || 'none', 32),
      countBucket,
    },
  }
}

/**
 * 相同上下文缓存键：排除 behavior/busy/dragging 等瞬时状态，避免本地动作切换导致缓存失效；
 * 用户交互/环境/情绪/空闲阶段变化会产生新键。
 */
export function petContextKey(context: PetContext): string {
  return JSON.stringify([
    context.character.id,
    context.character.personalityId,
    context.state.mood,
    context.state.emotion,
    context.state.idleBucket,
    context.state.zone,
    context.environment.timeOfDay,
    context.environment.pageVisible,
    context.environment.roam,
    context.environment.reducedMotion,
    context.interaction.lastEvent,
    context.interaction.countBucket,
  ])
}

/** 宿主当前是否允许启动 AI 思考/执行自主意图（只读判断，最终执行仍由 PetLayer 再次校验）。 */
export function isHostEligibleForPetAI(snapshot: PetAIHostSnapshot): boolean {
  return snapshot.enabled
    && snapshot.hostVisible
    && !snapshot.documentHidden
    && snapshot.roam
    && !snapshot.reducedMotion
    && !snapshot.menuOpen
    && !snapshot.dragging
    && !snapshot.busy
    && snapshot.state === 'idle'
}
