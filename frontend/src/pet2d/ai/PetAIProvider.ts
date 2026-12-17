// AI Provider 抽象（纯 TS）：控制器只依赖此接口，不接触 API Key / 真实模型服务。
// 真实行为接口（阶段 6-3 已实现，见 HttpPetAIProvider.ts + internal/server/aipet.go）：
//   POST /api/pet/think（鉴权）
//   req:  { context: PetContext, personality: { id, name, summary, traits } }
//   resp: { code: 0, msg: 'ok', data: { intent: unknown } }（仍由前端 PetIntent 严格校验）
// 真实接口复用现有 AI 网关、不启用工具/RAG/长期记忆、不写 ai_runs/审计/聊天/记忆/SQLite。
// HttpPetAIProvider：默认生产 Provider；MockPetAIProvider：DEV/测试注入；UnavailablePetAIProvider：离线占位/测试保留。

import type { PetContext } from './PetContext'
import type { PetPersonalityTraits } from './PetPersonality'

export interface PetAIPersonalityPrompt {
  id: string
  name: string
  summary: string
  traits: PetPersonalityTraits
}

export interface PetAIThinkRequest {
  context: PetContext
  personality: PetAIPersonalityPrompt
  signal: AbortSignal
}

export interface PetAIProvider {
  readonly id: string
  /** 返回原始模型输出（字符串或对象）；控制器负责严格解析、白名单校验与兜底。 */
  think(request: PetAIThinkRequest): Promise<unknown>
}

/** 生产环境在真实接口接入前的占位 Provider：总是失败 → 自动回退本地规则。 */
export class UnavailablePetAIProvider implements PetAIProvider {
  readonly id = 'unavailable'

  think(): Promise<never> {
    return Promise.reject(new Error('pet AI provider unavailable'))
  }
}
