// AI 意图执行器（纯 TS）：对意图再次做白名单校验，并通过窄接口交给宿主执行；
// 不直接修改 PetLayer 状态、不访问 DOM/Canvas/坐标。最终权限与状态校验由 PetLayer 完成。

import { isAllowedPetIntentAction, type PetIntent } from './PetIntent'

export type PetIntentRejectionReason = 'blocked_by_host' | 'host_rejected' | 'host_error'

export type PetIntentExecutionReason =
  | 'executed'
  | 'invalid_intent'
  | 'blocked_by_host'
  | 'host_rejected'
  | 'host_error'

export const PET_INTENT_REJECTION_COOLDOWN_MS: Readonly<Record<PetIntentRejectionReason, number>> = Object.freeze({
  blocked_by_host: 10 * 60_000,
  host_rejected: 10 * 60_000,
  host_error: 60_000,
})

export interface PetIntentExecutionResult {
  executed: boolean
  reason: PetIntentExecutionReason
}

/** PetLayer 实现此端口；所有 canExecute/execute 调用都必须再次检查当前状态与优先级。 */
export interface PetIntentHostPort {
  canExecutePetIntent(intent: PetIntent): boolean
  executePetIntent(intent: PetIntent): boolean
}

export function getPetIntentRejectionCooldownMs(reason: PetIntentRejectionReason): number {
  return PET_INTENT_REJECTION_COOLDOWN_MS[reason] || PET_INTENT_REJECTION_COOLDOWN_MS.host_error
}

export class PetIntentExecutor {
  constructor(private readonly host: PetIntentHostPort) {}

  execute(intent: PetIntent): PetIntentExecutionResult {
    if (!intent || !isAllowedPetIntentAction(intent.action)) {
      return { executed: false, reason: 'invalid_intent' }
    }
    try {
      if (!this.host.canExecutePetIntent(intent)) {
        return { executed: false, reason: 'blocked_by_host' }
      }
      const ok = this.host.executePetIntent(intent)
      return ok ? { executed: true, reason: 'executed' } : { executed: false, reason: 'host_rejected' }
    } catch {
      return { executed: false, reason: 'host_error' }
    }
  }
}
