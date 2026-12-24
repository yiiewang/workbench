// AI 行为决策编排（纯 TS，无 Vue/DOM/Canvas 依赖）。
// 不创建第二套动作调度器：由 PetLayer 既有 scheduleNext() 在空闲窗口调用 nextAutonomousIntent()；
// 本控制器只管理 AI 请求频率、单请求锁、超时、缓存、退避、上下文失效与结果校验。
// 所有动作最终仍由 PetLayer 的权限/状态门卫校验后执行。

import { buildPetContext, isHostEligibleForPetAI, petContextKey } from './PetContext'
import type { PetAIEmotion, PetAIHostSnapshot, PetContext } from './PetContext'
import {
  isAllowedPetIntentAction,
  parseAndValidatePetIntent,
  PET_INTENT_DEFAULTS,
  type PetAIIntentAction,
  type PetIntent,
} from './PetIntent'
import { getPetIntentRejectionCooldownMs, type PetIntentRejectionReason } from './PetIntentExecutor'
import type { PetAIProvider } from './PetAIProvider'
import { DEFAULT_PET_PERSONALITY, type PetPersonality } from './PetPersonality'

export interface PetAIConfig {
  regularIntervalMinMs: number
  regularIntervalMaxMs: number
  minRequestIntervalMs: number
  interactionDebounceMs: number
  requestTimeoutMs: number
  cacheTtlMs: number
  proactiveCooldownMs: number
  failureBackoffMs: readonly number[]
  maxResponseChars: number
  maxReasonLength: number
  minDurationMs: number
  maxDurationMs: number
}

/** 已批准的默认参数（Stage 6-2 Mock 阶段）。测试可注入短参数覆盖。 */
export const DEFAULT_PET_AI_CONFIG: Readonly<PetAIConfig> = {
  regularIntervalMinMs: 3 * 60_000,
  regularIntervalMaxMs: 5 * 60_000,
  minRequestIntervalMs: 60_000,
  interactionDebounceMs: 3_000,
  requestTimeoutMs: 4_000,
  cacheTtlMs: 2 * 60_000,
  proactiveCooldownMs: 5 * 60_000,
  failureBackoffMs: [30_000, 60_000, 120_000, 300_000],
  maxResponseChars: PET_INTENT_DEFAULTS.maxResponseChars,
  maxReasonLength: PET_INTENT_DEFAULTS.maxReasonLength,
  minDurationMs: PET_INTENT_DEFAULTS.minDurationMs,
  maxDurationMs: PET_INTENT_DEFAULTS.maxDurationMs,
}

export interface PetAIControllerOptions {
  provider: PetAIProvider
  personality?: PetPersonality
  config?: Partial<PetAIConfig>
  now?: () => number
  random?: () => number
}

export interface PetAIStats {
  requests: number
  validResponses: number
  invalidResponses: number
  timeouts: number
  networkErrors: number
  cancelled: number
  stale: number
  suppressedProactive: number
  consumed: number
  executed: number
  failures: number
  rejections: number
  rejectionCooldownActive: number
  inFlightPeak: number
}

export interface PetAIRuntimeSnapshot {
  enabled: boolean
  suspended: boolean
  disposed: boolean
  inFlight: boolean
  contextVersion: number
  emotion: PetAIEmotion
  lastUserEvent: string
  interactionCount: number
  failureCount: number
  backoffUntil: number
  nextRegularAt: number
  eventThinkDueAt: number | null
  lastRequestAt: number
  lastProactiveAt: number
  lastAction: PetAIIntentAction | null
  rejectionCooldowns: Readonly<Partial<Record<PetAIIntentAction, number>>>
  cache: {
    key: string
    version: number
    action: PetAIIntentAction | null
    cachedAt: number
    consumed: boolean
  } | null
  stats: PetAIStats
}

interface InFlightRequest {
  id: number
  abort: AbortController
  timeoutTimer: ReturnType<typeof setTimeout> | null
  done: boolean
  startedAt: number
  contextKey: string
  version: number
}

interface CachedAIResult {
  key: string
  version: number
  intent: PetIntent | null
  cachedAt: number
  consumed: boolean
}

const FAILURE_BACKOFF_FALLBACK = [30_000, 60_000, 120_000, 300_000] as const

export class PetAIController {
  private provider: PetAIProvider
  private readonly personality: PetPersonality
  private readonly config: PetAIConfig
  private readonly now: () => number
  private readonly random: () => number

  private enabled = false
  private suspended = false
  private disposed = false
  private contextVersion = 0
  private emotion: PetAIEmotion = 'calm'
  private lastUserEvent = 'none'
  private interactionCount = 0

  private nextRegularAt = Number.POSITIVE_INFINITY
  private eventThinkDueAt: number | null = null
  private lastRequestAt = Number.NEGATIVE_INFINITY
  private failureCount = 0
  private backoffUntil = 0
  private lastProactiveAt = Number.NEGATIVE_INFINITY
  private lastAction: PetAIIntentAction | null = null
  private readonly rejectionCooldowns = new Map<PetAIIntentAction, number>()

  private inFlight: InFlightRequest | null = null
  private requestSeq = 0
  private cache: CachedAIResult | null = null

  private readonly stats: PetAIStats = {
    requests: 0,
    validResponses: 0,
    invalidResponses: 0,
    timeouts: 0,
    networkErrors: 0,
    cancelled: 0,
    stale: 0,
    suppressedProactive: 0,
    consumed: 0,
    executed: 0,
    failures: 0,
    rejections: 0,
    rejectionCooldownActive: 0,
    inFlightPeak: 0,
  }

  constructor(options: PetAIControllerOptions) {
    this.provider = options.provider
    this.personality = options.personality ?? DEFAULT_PET_PERSONALITY
    this.config = { ...DEFAULT_PET_AI_CONFIG, ...(options.config ?? {}) }
    this.now = options.now ?? (() => Date.now())
    this.random = options.random ?? Math.random
  }

  setProvider(provider: PetAIProvider): void {
    if (this.disposed) return
    this.cancelInFlight()
    this.clearCache()
    this.provider = provider
  }

  setEnabled(enabled: boolean): void {
    if (this.disposed) return
    if (!enabled) {
      if (!this.enabled && !this.inFlight && !this.cache && this.eventThinkDueAt === null) return
      this.enabled = false
      this.contextVersion++
      this.cancelInFlight()
      this.clearCache()
      this.rejectionCooldowns.clear()
      this.eventThinkDueAt = null
      this.nextRegularAt = Number.POSITIVE_INFINITY
      this.failureCount = 0
      this.backoffUntil = 0
      return
    }
    if (this.enabled) return
    this.enabled = true
    this.contextVersion++
    this.cancelInFlight()
    this.clearCache()
    this.rejectionCooldowns.clear()
    this.failureCount = 0
    this.backoffUntil = 0
    const now = this.now()
    this.nextRegularAt = now + this.nextRegularDelay()
    this.eventThinkDueAt = now + this.config.interactionDebounceMs
  }

  getEmotion(): PetAIEmotion {
    return this.emotion
  }

  /**
   * 由 PetLayer 既有 scheduleNext() 在空闲窗口调用：
   * 1) 消费已就绪的合法 AI 意图（若无则返回 null → 调用方走本地规则）；
   * 2) 在满足频率/退避/缓存/资格条件时异步发起一次 AI 请求（不阻塞、同一时刻仅一个）。
   */
  nextAutonomousIntent(snapshot: PetAIHostSnapshot): PetIntent | null {
    if (this.disposed) return null
    if (!this.enabled || this.suspended) return null
    if (!isHostEligibleForPetAI(snapshot)) return null

    const now = this.now()
    if (this.cache && this.cache.intent && !this.cache.consumed) {
      if (this.cache.version !== this.contextVersion || now - this.cache.cachedAt > this.config.cacheTtlMs) {
        this.cache = null
      } else {
        const intent = this.cache.intent
        if (this.isActionInRejectionCooldown(intent.action, now)) {
          this.cache.consumed = true
          this.stats.suppressedProactive++
          return null
        }
        if (
          this.personality.conspicuousActions.includes(intent.action)
          && now - this.lastProactiveAt < this.config.proactiveCooldownMs
        ) {
          this.cache.consumed = true
          this.stats.suppressedProactive++
          return null
        }
        this.cache.consumed = true
        this.stats.consumed++
        return intent
      }
    }

    this.maybeStartThink(snapshot, now)
    return null
  }

  /** 用户交互：失效旧上下文/取消在途请求，并按 debounce（默认 3s）安排一次思考。 */
  notifyInteraction(kind: string): void {
    if (this.disposed || !this.enabled) return
    this.contextVersion++
    this.cancelInFlight()
    this.clearCache()
    this.lastUserEvent = kind || 'interaction'
    this.interactionCount++
    this.updateEmotionForEvent(kind)
    if (!this.suspended) {
      this.eventThinkDueAt = this.now() + this.config.interactionDebounceMs
    }
  }

  /** 屏障/状态变化（菜单打开、拖动开始、睡眠、切换角色等）：取消请求并丢弃旧意图，不安排新请求。 */
  invalidateContext(reason: string = 'context-changed'): void {
    if (this.disposed) return
    this.contextVersion++
    if (!this.enabled) return
    this.cancelInFlight()
    this.clearCache()
    this.eventThinkDueAt = null
    if (reason) this.lastUserEvent = `blocked:${reason.slice(0, 24)}`
  }

  /** 页面隐藏、路由切换、关闭桌宠等：立即取消在途请求与待执行意图，暂停 AI 请求。 */
  suspend(): void {
    if (this.disposed) return
    if (this.suspended && !this.inFlight && !this.cache) return
    this.suspended = true
    this.contextVersion++
    this.cancelInFlight()
    this.clearCache()
    this.eventThinkDueAt = null
  }

  /** 恢复可见/路由返回/桌宠重新启用：恢复常规节流并在 debounce 后安排一次思考。 */
  resume(): void {
    if (this.disposed) return
    const wasSuspended = this.suspended
    this.suspended = false
    if (!this.enabled) return
    const now = this.now()
    if (wasSuspended) {
      this.nextRegularAt = now + this.nextRegularDelay()
      this.eventThinkDueAt = now + this.config.interactionDebounceMs
      return
    }
    if (!Number.isFinite(this.nextRegularAt)) {
      this.nextRegularAt = now + this.nextRegularDelay()
    }
    if (this.eventThinkDueAt === null) {
      this.eventThinkDueAt = now + this.config.interactionDebounceMs
    }
  }

  /** 宿主拒绝 AI 意图后的针对性冷却；只作用于 AI 建议，不新增定时器。 */
  notifyIntentRejected(intent: PetIntent, reason: PetIntentRejectionReason): void {
    if (this.disposed) return
    this.stats.rejections++
    if (reason === 'host_error' || !isAllowedPetIntentAction(intent.action)) return
    const now = this.now()
    this.rejectionCooldowns.set(intent.action, now + getPetIntentRejectionCooldownMs(reason))
    if (this.cache && this.cache.intent && this.cache.intent.action === intent.action) {
      this.cache.consumed = true
    }
  }

  /** 仅在该意图真正由 PetLayer 执行成功后调用：更新情绪与显眼主动动作冷却。 */
  notifyIntentExecuted(intent: PetIntent): void {
    if (this.disposed) return
    this.stats.executed++
    this.lastAction = intent.action
    this.updateEmotionForAction(intent.action)
    if (this.personality.conspicuousActions.includes(intent.action)) {
      this.lastProactiveAt = this.now()
    }
  }

  dispose(): void {
    if (this.disposed) return
    this.disposed = true
    this.enabled = false
    this.contextVersion++
    this.cancelInFlight()
    this.clearCache()
    this.rejectionCooldowns.clear()
    this.eventThinkDueAt = null
    this.nextRegularAt = Number.POSITIVE_INFINITY
  }

  getStats(): PetAIRuntimeSnapshot {
    return {
      enabled: this.enabled,
      suspended: this.suspended,
      disposed: this.disposed,
      inFlight: this.inFlight !== null,
      contextVersion: this.contextVersion,
      emotion: this.emotion,
      lastUserEvent: this.lastUserEvent,
      interactionCount: this.interactionCount,
      failureCount: this.failureCount,
      backoffUntil: this.backoffUntil,
      nextRegularAt: this.nextRegularAt,
      eventThinkDueAt: this.eventThinkDueAt,
      lastRequestAt: this.lastRequestAt,
      lastProactiveAt: this.lastProactiveAt,
      lastAction: this.lastAction,
      rejectionCooldowns: Object.freeze(Object.fromEntries(this.rejectionCooldowns)),
      cache: this.cache
        ? {
            key: this.cache.key,
            version: this.cache.version,
            action: this.cache.intent?.action ?? null,
            cachedAt: this.cache.cachedAt,
            consumed: this.cache.consumed,
          }
        : null,
      stats: { ...this.stats },
    }
  }

  /* ---------- 内部实现 ---------- */

  private nextRegularDelay(): number {
    const min = Math.max(0, this.config.regularIntervalMinMs)
    const max = Math.max(min, this.config.regularIntervalMaxMs)
    return min + this.random() * (max - min)
  }

  private isActionInRejectionCooldown(action: PetAIIntentAction, now: number): boolean {
    const until = this.rejectionCooldowns.get(action)
    if (typeof until !== 'number' || !Number.isFinite(until)) return false
    if (now < until) return true
    this.rejectionCooldowns.delete(action)
    return false
  }

  private clearCache(): void {
    this.cache = null
  }

  private settleRequest(request: InFlightRequest): void {
    request.done = true
    if (request.timeoutTimer !== null) {
      clearTimeout(request.timeoutTimer)
      request.timeoutTimer = null
    }
    if (this.inFlight === request) this.inFlight = null
  }

  private cancelInFlight(): void {
    const request = this.inFlight
    if (!request) return
    this.settleRequest(request)
    this.stats.cancelled++
    try {
      request.abort.abort()
    } catch {
      /* 忽略 abort 异常 */
    }
  }

  private maybeStartThink(snapshot: PetAIHostSnapshot, now: number): void {
    if (!this.enabled || this.suspended || this.disposed || this.inFlight) return
    if (!isHostEligibleForPetAI(snapshot)) return
    if (now < this.backoffUntil) return
    if (this.lastRequestAt !== Number.NEGATIVE_INFINITY && now - this.lastRequestAt < this.config.minRequestIntervalMs) {
      return
    }
    const dueEvent = this.eventThinkDueAt !== null && now >= this.eventThinkDueAt
    const dueRegular = now >= this.nextRegularAt
    if (!dueEvent && !dueRegular) return

    const context = this.buildContext(snapshot, now)
    const key = petContextKey(context)
    if (this.cache && this.cache.intent && this.isActionInRejectionCooldown(this.cache.intent.action, now)) {
      this.cache.consumed = true
      return
    }
    if (this.cache && this.cache.key === key && now - this.cache.cachedAt < this.config.cacheTtlMs) {
      if (dueEvent) this.eventThinkDueAt = null
      if (dueRegular) this.nextRegularAt = now + this.nextRegularDelay()
      return
    }

    if (dueEvent) this.eventThinkDueAt = null
    this.nextRegularAt = now + this.nextRegularDelay()
    this.startThink(context, key, now)
  }

  private buildContext(snapshot: PetAIHostSnapshot, now: number): PetContext {
    return buildPetContext({
      snapshot,
      emotion: this.emotion,
      lastUserEvent: this.lastUserEvent,
      interactionCount: this.interactionCount,
      now,
      personalityId: this.personality.id,
    })
  }

  private startThink(context: PetContext, key: string, now: number): void {
    this.lastRequestAt = now
    const id = ++this.requestSeq
    const abort = new AbortController()
    const request: InFlightRequest = {
      id,
      abort,
      timeoutTimer: null,
      done: false,
      startedAt: now,
      contextKey: key,
      version: this.contextVersion,
    }
    request.timeoutTimer = setTimeout(() => {
      if (this.disposed || request.done || this.inFlight !== request) return
      this.settleRequest(request)
      try {
        abort.abort()
      } catch {
        /* 忽略 abort 异常 */
      }
      this.recordFailure('timeout', key)
    }, Math.max(1, this.config.requestTimeoutMs))

    this.inFlight = request
    this.stats.requests++
    this.stats.inFlightPeak = 1

    const personality = {
      id: this.personality.id,
      name: this.personality.name,
      summary: this.personality.summary,
      traits: { ...this.personality.traits },
    }
    let promise: Promise<unknown>
    try {
      promise = Promise.resolve(
        this.provider.think({
          context,
          personality,
          signal: abort.signal,
        }),
      )
    } catch (error) {
      promise = Promise.reject(error)
    }
    promise
      .then(
        (raw) => this.handleProviderResult(request, raw),
        (error) => this.handleProviderError(request, error),
      )
      .catch(() => {
        /* 保证任何异常都不会变成 Unhandled Promise Rejection */
      })
  }

  private handleProviderResult(request: InFlightRequest, raw: unknown): void {
    if (this.disposed) return
    const stale = request.version !== this.contextVersion
    if (request.done) {
      if (stale) this.stats.stale++
      return
    }
    this.settleRequest(request)
    if (!this.enabled || this.suspended || stale) {
      this.stats.stale++
      return
    }
    const parsed = parseAndValidatePetIntent(raw, {
      maxResponseChars: this.config.maxResponseChars,
      maxReasonLength: this.config.maxReasonLength,
      minDurationMs: this.config.minDurationMs,
      maxDurationMs: this.config.maxDurationMs,
    })
    if (!parsed.ok) {
      this.stats.invalidResponses++
      this.recordFailure('invalid', request.contextKey)
      return
    }
    const intent = parsed.intent
    this.resetFailure()
    const now = this.now()
    if (
      this.personality.conspicuousActions.includes(intent.action)
      && now - this.lastProactiveAt < this.config.proactiveCooldownMs
    ) {
      this.stats.suppressedProactive++
      this.cache = {
        key: request.contextKey,
        version: request.version,
        intent: null,
        cachedAt: now,
        consumed: true,
      }
      return
    }
    this.stats.validResponses++
    if (this.isActionInRejectionCooldown(intent.action, now)) {
      this.stats.suppressedProactive++
      this.cache = { key: request.contextKey, version: request.version, intent: null, cachedAt: now, consumed: true }
      return
    }
    this.cache = {
      key: request.contextKey,
      version: request.version,
      intent,
      cachedAt: now,
      consumed: false,
    }
  }

  private handleProviderError(request: InFlightRequest, error: unknown): void {
    if (this.disposed) return
    const stale = request.version !== this.contextVersion
    if (request.done) {
      if (stale) this.stats.stale++
      return
    }
    this.settleRequest(request)
    if (!this.enabled || this.suspended || stale) {
      this.stats.stale++
      return
    }
    const name = typeof error === 'object' && error !== null && 'name' in error
      ? String((error as { name?: unknown }).name)
      : ''
    if (name === 'AbortError') {
      this.stats.cancelled++
      return
    }
    this.recordFailure('network', request.contextKey)
  }

  private resetFailure(): void {
    this.failureCount = 0
    this.backoffUntil = 0
  }

  private recordFailure(reason: 'timeout' | 'network' | 'invalid', key?: string): void {
    this.failureCount++
    this.stats.failures++
    if (reason === 'timeout') this.stats.timeouts++
    else if (reason === 'network') this.stats.networkErrors++
    const backoffs = this.config.failureBackoffMs.length
      ? this.config.failureBackoffMs
      : FAILURE_BACKOFF_FALLBACK
    const delay = backoffs[Math.min(this.failureCount - 1, backoffs.length - 1)]
    const now = this.now()
    this.backoffUntil = now + delay
    this.eventThinkDueAt = null
    if (key) {
      this.cache = {
        key,
        version: this.contextVersion,
        intent: null,
        cachedAt: now,
        consumed: true,
      }
    }
  }

  private updateEmotionForEvent(kind: string): void {
    if (kind === 'drag-start') {
      this.emotion = 'startled'
      return
    }
    if (kind === 'click' || kind === 'double-click' || kind === 'keyboard-touch') {
      this.emotion = 'affectionate'
      return
    }
    if (kind === 'drag-end' || kind === 'wake') {
      this.emotion = 'calm'
      return
    }
    this.emotion = 'curious'
  }

  private updateEmotionForAction(action: PetAIIntentAction): void {
    if (action === 'look' || action === 'walk' || action === 'run') {
      this.emotion = 'curious'
    } else if (action === 'paw' || action === 'jump') {
      this.emotion = 'happy'
    } else if (action === 'idle' || action === 'sit' || action === 'groom' || action === 'stretch') {
      this.emotion = 'calm'
    }
  }
}
