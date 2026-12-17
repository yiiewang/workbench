// 阶段 9.2B：T2 / B-lite 最小世界移动建议契约（纯数据/只读 Provider/Consumer/Consent）。
// 不依赖 DOM/Element/文本/业务数据，不创建 timer/rAF，不直接修改宠物位置；PetLayer 仍是唯一执行权威。

import type { UIWorldSnapshot } from './UIWorldSnapshot'
import { UIWORLD_QUANTIZE_STEP } from './UIWorldRegion'

export const UIWORLD_MOVE_SCHEMA_VERSION = 1 as const
// 9.2B 准入/标定后的设计初值：允许典型内容区单目标步行/奔跑在快照有效期与建议 TTL 内到达
export const UIWORLD_MAX_SNAPSHOT_AGE_MS = 5000
export const UIWORLD_SUGGESTION_TTL_MS = 4000
export const UIWORLD_EFFECTIVE_QUANTIZE_PADDING = UIWORLD_QUANTIZE_STEP + 2

export interface UIWorldMoveTarget {
  readonly x: number
  readonly y: number
}

export interface UIWorldMoveSuggestion {
  readonly schemaVersion: typeof UIWORLD_MOVE_SCHEMA_VERSION
  readonly kind: 'single-target'
  readonly target: UIWorldMoveTarget
  readonly sourcePageEpoch: number
  readonly sourceRevision: number
  readonly sourceCapturedAt: number
  readonly createdAt: number
  readonly expiresAt: number
}

export interface UIWorldMoveSuggestionRequest {
  readonly now: number
  readonly petWidth: number
  readonly petHeight: number
  readonly padding: number
  readonly random?: () => number
}

export type UIWorldMoveValidationMode = 'start' | 'move' | 'revalidate'

export interface UIWorldMoveValidationRequest {
  readonly mode: UIWorldMoveValidationMode
  readonly now: number
  readonly petWidth: number
  readonly petHeight: number
  readonly padding: number
  readonly acceptedRevision?: number
}

export type UIWorldMoveValidationReason =
  | 'no-provider'
  | 'provider-error'
  | 'feature-disabled'
  | 'invalid-suggestion'
  | 'invalid-request'
  | 'page-epoch-changed'
  | 'suggestion-expired'
  | 'snapshot-unavailable'
  | 'snapshot-stale'
  | 'target-outside-content-area'

export type UIWorldMoveValidationResult =
  | {
      readonly ok: true
      readonly revision: number
      readonly pageEpoch: number
      readonly capturedAt: number
      readonly revalidated: boolean
    }
  | { readonly ok: false; readonly reason: UIWorldMoveValidationReason }

export type UIWorldMoveRefreshOutcome =
  | { readonly status: 'refreshed'; readonly requestId: number }
  | {
      readonly status: 'failed'
      readonly requestId: number
      readonly reason: 'inactive' | 'hidden' | 'route-disabled' | 'no-layout' | 'error'
    }
  | {
      readonly status: 'cancelled'
      readonly requestId: number
      readonly reason:
        | 'teardown'
        | 'page-change'
        | 'hidden'
        | 'disposed'
        | 'host-disposed'
        | 'provider-replaced'
        | 'consumer-disposed'
    }

export type UIWorldHostRefreshRejectReason =
  | 'disposed'
  | 'inactive'
  | 'hidden'
  | 'route-disabled'
  | 'cooldown'
  | 'rate-limited'

export type UIWorldHostRefreshTicket =
  | { readonly accepted: false; readonly reason: UIWorldHostRefreshRejectReason }
  | {
      readonly accepted: true
      readonly coalesced: boolean
      readonly requestId: number
      readonly completion: Promise<UIWorldMoveRefreshOutcome>
    }

export type UIWorldMoveRefreshUnavailableReason =
  | 'no-provider'
  | 'feature-disabled'
  | 'disposed'
  | 'inactive'
  | 'hidden'
  | 'route-disabled'
  | 'cooldown'
  | 'rate-limited'
  | 'provider-error'
  | 'refresh-unsupported'
  | 'invalid-request'

export type UIWorldMoveRefreshDecision =
  | { readonly status: 'fresh' }
  | {
      readonly status: 'refresh'
      readonly coalesced: boolean
      readonly requestId: number
      readonly completion: Promise<UIWorldMoveRefreshOutcome>
    }
  | { readonly status: 'unavailable'; readonly reason: UIWorldMoveRefreshUnavailableReason }

export interface UIWorldMoveSuggestionProvider {
  takeSuggestion(request: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
  requestRefreshIfStale?(request: { readonly now: number }): UIWorldMoveRefreshDecision
}

export interface UIWorldMoveSuggestionPort {
  takeSuggestion(request: UIWorldMoveSuggestionRequest): UIWorldMoveSuggestion | null
  validateSuggestion(
    suggestion: UIWorldMoveSuggestion,
    request: UIWorldMoveValidationRequest,
  ): UIWorldMoveValidationResult
  requestRefreshIfStale(request: { readonly now: number }): UIWorldMoveRefreshDecision
  dispose(): void
}

export interface UIWorldMoveProviderRegistration {
  readonly ok: boolean
  readonly reason?: 'invalid-provider'
  unregister(): void
}

export interface UIWorldFeatureFlagsState {
  readonly geometryEnabled: boolean
  readonly moveEnabled: boolean
}

export interface UIWorldFeatureConsentProvider {
  getState(): UIWorldFeatureFlagsState
  getGeometryEnabled(): boolean
  setGeometryEnabled(enabled: boolean): boolean
  getMoveEnabled(): boolean
  setMoveEnabled(enabled: boolean): boolean
  subscribe(listener: (state: UIWorldFeatureFlagsState) => void): () => void
}

export interface UIWorldFeatureConsentPort {
  isAvailable(): boolean
  getState(): UIWorldFeatureFlagsState
  setGeometryEnabled(enabled: boolean): boolean
  setMoveEnabled(enabled: boolean): boolean
  subscribe(listener: (state: UIWorldFeatureFlagsState) => void): () => void
  dispose(): void
}

export interface UIWorldMoveSuggestionProviderOptions {
  readonly getSnapshot: () => UIWorldSnapshot | null
  readonly isSourceEnabled: () => boolean
  readonly maxSnapshotAgeMs?: number
  readonly suggestionTtlMs?: number
  readonly random?: () => number
  /** Host Refresh Proxy：Host 自建 ProxyTicket Deferred 并登记 pendingProxyTickets。 */
  readonly requestSnapshotRefresh?: () => UIWorldHostRefreshTicket
}

export interface UIWorldFeatureConsentProviderOptions {
  readonly getGeometryEnabled: () => boolean
  readonly setGeometryEnabled: (enabled: boolean) => boolean
  readonly getMoveEnabled: () => boolean
  readonly setMoveEnabled: (enabled: boolean) => boolean
  readonly subscribe: (listener: (state: UIWorldFeatureFlagsState) => void) => () => void
}

const EPSILON = 1e-6
const EMPTY_CONSENT_STATE: UIWorldFeatureFlagsState = Object.freeze({
  geometryEnabled: false,
  moveEnabled: false,
})

let currentMoveProvider: UIWorldMoveSuggestionProvider | null = null
let moveProviderGeneration = 0
let currentConsentProvider: UIWorldFeatureConsentProvider | null = null
let consentProviderGeneration = 0

function isFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value))
}

function round2(value: number): number {
  return Math.round(value * 100) / 100
}

function effectivePadding(padding: unknown): number {
  const requested = isFiniteNumber(padding) ? Math.max(0, padding) : 0
  return Math.max(requested, UIWORLD_EFFECTIVE_QUANTIZE_PADDING)
}

function isValidRect(area: UIWorldSnapshot['contentArea']): area is NonNullable<UIWorldSnapshot['contentArea']> {
  return !!area
    && isFiniteNumber(area.x)
    && isFiniteNumber(area.y)
    && isFiniteNumber(area.width)
    && isFiniteNumber(area.height)
    && area.width > 0
    && area.height > 0
}

function isTargetInsideContentArea(
  target: UIWorldMoveTarget,
  petWidth: number,
  petHeight: number,
  padding: number,
  snapshot: UIWorldSnapshot,
): boolean {
  if (!isFiniteNumber(target.x) || !isFiniteNumber(target.y)) return false
  const area = snapshot.contentArea
  if (!isValidRect(area)) return false
  const pad = effectivePadding(padding)
  const left = area.x + pad
  const right = area.x + area.width - pad
  const top = area.y + pad
  const bottom = area.y + area.height - pad
  if (right < left || bottom < top) return false
  return target.x + EPSILON >= left
    && target.x + petWidth <= right + EPSILON
    && target.y + EPSILON >= top
    && target.y + petHeight <= bottom + EPSILON
}

function isValidSuggestionShape(suggestion: unknown): suggestion is UIWorldMoveSuggestion {
  if (!suggestion || typeof suggestion !== 'object') return false
  const item = suggestion as Partial<UIWorldMoveSuggestion>
  if (item.schemaVersion !== UIWORLD_MOVE_SCHEMA_VERSION) return false
  if (item.kind !== 'single-target') return false
  if (!item.target || typeof item.target !== 'object') return false
  if (!isFiniteNumber(item.target.x) || !isFiniteNumber(item.target.y)) return false
  return isFiniteNumber(item.sourcePageEpoch)
    && isFiniteNumber(item.sourceRevision)
    && isFiniteNumber(item.sourceCapturedAt)
    && isFiniteNumber(item.createdAt)
    && isFiniteNumber(item.expiresAt)
}

function safeSourceEnabled(options: UIWorldMoveSuggestionProviderOptions): boolean {
  try {
    return options.isSourceEnabled() === true
  } catch {
    return false
  }
}

const MOVE_REFRESH_UNAVAILABLE_REASONS: readonly UIWorldMoveRefreshUnavailableReason[] = [
  'no-provider',
  'feature-disabled',
  'disposed',
  'inactive',
  'hidden',
  'route-disabled',
  'cooldown',
  'rate-limited',
  'provider-error',
  'refresh-unsupported',
  'invalid-request',
]

function isUnavailableReason(value: unknown): value is UIWorldMoveRefreshUnavailableReason {
  return typeof value === 'string' && (MOVE_REFRESH_UNAVAILABLE_REASONS as readonly string[]).includes(value)
}

function normalizeMoveRefreshOutcome(raw: unknown, fallbackRequestId: number): UIWorldMoveRefreshOutcome {
  if (!raw || typeof raw !== 'object') {
    return { status: 'failed', requestId: fallbackRequestId, reason: 'error' }
  }
  const item = raw as Record<string, unknown>
  const requestId = isFiniteNumber(item.requestId) ? item.requestId : fallbackRequestId
  if (item.status === 'refreshed') {
    return { status: 'refreshed', requestId }
  }
  if (item.status === 'failed') {
    const reason = item.reason
    if (reason === 'inactive' || reason === 'hidden' || reason === 'route-disabled'
      || reason === 'no-layout' || reason === 'error') {
      return { status: 'failed', requestId, reason }
    }
    return { status: 'failed', requestId, reason: 'error' }
  }
  if (item.status === 'cancelled') {
    const reason = item.reason
    if (reason === 'teardown' || reason === 'page-change' || reason === 'hidden' || reason === 'disposed'
      || reason === 'host-disposed' || reason === 'provider-replaced' || reason === 'consumer-disposed') {
      return { status: 'cancelled', requestId, reason }
    }
    return { status: 'cancelled', requestId, reason: 'teardown' }
  }
  return { status: 'failed', requestId, reason: 'error' }
}

function isValidHostRefreshTicket(value: unknown): value is UIWorldHostRefreshTicket {
  if (!value || typeof value !== 'object') return false
  const ticket = value as Record<string, unknown>
  if (typeof ticket.accepted !== 'boolean') return false
  if (!ticket.accepted) {
    const reason = ticket.reason
    return reason === 'disposed' || reason === 'inactive' || reason === 'hidden'
      || reason === 'route-disabled' || reason === 'cooldown' || reason === 'rate-limited'
  }
  if (!isFiniteNumber(ticket.requestId)) return false
  const completion = ticket.completion as PromiseLike<unknown> | undefined
  return !!completion && typeof completion.then === 'function'
}

function fail(reason: UIWorldMoveValidationReason): UIWorldMoveValidationResult {
  return { ok: false, reason }
}

export function createUIWorldMoveSuggestionProvider(
  options: UIWorldMoveSuggestionProviderOptions,
): UIWorldMoveSuggestionProvider {
  const maxAgeMs = isFiniteNumber(options.maxSnapshotAgeMs) && options.maxSnapshotAgeMs > 0
    ? options.maxSnapshotAgeMs
    : UIWORLD_MAX_SNAPSHOT_AGE_MS
  const ttlMs = isFiniteNumber(options.suggestionTtlMs) && options.suggestionTtlMs > 0
    ? options.suggestionTtlMs
    : UIWORLD_SUGGESTION_TTL_MS
  const random = typeof options.random === 'function' ? options.random : Math.random

  function getSnapshotSafe(): UIWorldSnapshot | null {
    try {
      const snapshot = options.getSnapshot()
      return snapshot && typeof snapshot === 'object' ? snapshot : null
    } catch {
      return null
    }
  }

  return {
    takeSuggestion(request) {
      // 关闭任一开关时先短路，绝不读取几何快照
      if (!safeSourceEnabled(options)) return null
      if (!request || typeof request !== 'object') return null
      if (!isFiniteNumber(request.now) || !isFiniteNumber(request.petWidth) || !isFiniteNumber(request.petHeight)) return null
      if (request.petWidth <= 0 || request.petHeight <= 0) return null

      const snapshot = getSnapshotSafe()
      if (!snapshot || snapshot.schemaVersion !== UIWORLD_MOVE_SCHEMA_VERSION) return null
      if (!isFiniteNumber(snapshot.revision) || !isFiniteNumber(snapshot.pageEpoch) || !isFiniteNumber(snapshot.capturedAt)) return null
      if (request.now < snapshot.capturedAt || request.now - snapshot.capturedAt > maxAgeMs) return null
      const area = snapshot.contentArea
      if (!isValidRect(area)) return null

      const pad = effectivePadding(request.padding)
      const minX = area.x + pad
      const maxX = area.x + area.width - request.petWidth - pad
      const minY = area.y + pad
      const maxY = area.y + area.height - request.petHeight - pad
      if (maxX < minX || maxY < minY) return null

      let randomValue = 0.5
      try {
        const candidate = request.random ?? random
        const value = candidate()
        if (isFiniteNumber(value)) randomValue = clamp(value, 0, 1)
      } catch {
        randomValue = 0.5
      }
      const rawX = round2(minX + randomValue * (maxX - minX))
      const rawY = round2(minY + randomValue * (maxY - minY))
      const target: UIWorldMoveTarget = Object.freeze({
        x: clamp(rawX, minX, maxX),
        y: clamp(rawY, minY, maxY),
      })
      const expiresAt = Math.min(request.now + ttlMs, snapshot.capturedAt + maxAgeMs)
      if (!(expiresAt > request.now)) return null

      return Object.freeze({
        schemaVersion: UIWORLD_MOVE_SCHEMA_VERSION,
        kind: 'single-target',
        target,
        sourcePageEpoch: snapshot.pageEpoch,
        sourceRevision: snapshot.revision,
        sourceCapturedAt: snapshot.capturedAt,
        createdAt: request.now,
        expiresAt,
      })
    },

    validateSuggestion(suggestion, request) {
      if (!safeSourceEnabled(options)) return fail('feature-disabled')
      if (!request || typeof request !== 'object') return fail('invalid-request')
      if (request.mode !== 'start' && request.mode !== 'move' && request.mode !== 'revalidate') {
        return fail('invalid-request')
      }
      if (!isFiniteNumber(request.now) || !isFiniteNumber(request.petWidth) || !isFiniteNumber(request.petHeight)) {
        return fail('invalid-request')
      }
      if (request.petWidth <= 0 || request.petHeight <= 0) return fail('invalid-request')
      if (request.padding !== undefined && !isFiniteNumber(request.padding)) return fail('invalid-request')
      if (request.mode !== 'start' && !isFiniteNumber(request.acceptedRevision)) return fail('invalid-request')
      if (!isValidSuggestionShape(suggestion)) return fail('invalid-suggestion')
      if (suggestion.expiresAt <= suggestion.createdAt) return fail('invalid-suggestion')
      if (suggestion.expiresAt > suggestion.sourceCapturedAt + maxAgeMs + EPSILON) return fail('suggestion-expired')

      const snapshot = getSnapshotSafe()
      if (!snapshot || snapshot.schemaVersion !== UIWORLD_MOVE_SCHEMA_VERSION) return fail('snapshot-unavailable')
      if (!isFiniteNumber(snapshot.pageEpoch) || !isFiniteNumber(snapshot.revision) || !isFiniteNumber(snapshot.capturedAt)) {
        return fail('snapshot-unavailable')
      }
      if (snapshot.pageEpoch !== suggestion.sourcePageEpoch) return fail('page-epoch-changed')
      if (request.now < suggestion.createdAt || request.now > suggestion.expiresAt) return fail('suggestion-expired')
      // 当前快照 capturedAt 有效期：所有 mode 每次校验都检查，过期快照拒绝使用
      if (request.now < snapshot.capturedAt || request.now - snapshot.capturedAt > maxAgeMs) {
        return fail('snapshot-stale')
      }
      if (request.now > snapshot.capturedAt + maxAgeMs + EPSILON) return fail('snapshot-stale')
      if (!isTargetInsideContentArea(suggestion.target, request.petWidth, request.petHeight, request.padding, snapshot)) {
        return fail('target-outside-content-area')
      }

      const revisionChanged = request.mode !== 'start'
        && request.acceptedRevision !== undefined
        && snapshot.revision !== request.acceptedRevision
      const revalidated = request.mode === 'start'
        ? snapshot.revision !== suggestion.sourceRevision
        : revisionChanged
      return {
        ok: true,
        revision: snapshot.revision,
        pageEpoch: snapshot.pageEpoch,
        capturedAt: snapshot.capturedAt,
        revalidated,
      }
    },

    requestRefreshIfStale(request) {
      if (!request || typeof request !== 'object' || !isFiniteNumber(request.now)) {
        return { status: 'unavailable', reason: 'invalid-request' }
      }
      // 关闭任一开关时先短路，绝不读取几何快照
      if (!safeSourceEnabled(options)) {
        return { status: 'unavailable', reason: 'feature-disabled' }
      }
      const snapshot = getSnapshotSafe()
      if (
        snapshot
        && snapshot.schemaVersion === UIWORLD_MOVE_SCHEMA_VERSION
        && isFiniteNumber(snapshot.revision)
        && isFiniteNumber(snapshot.pageEpoch)
        && isFiniteNumber(snapshot.capturedAt)
        && request.now >= snapshot.capturedAt
        && request.now - snapshot.capturedAt <= maxAgeMs
      ) {
        return { status: 'fresh' }
      }
      if (typeof options.requestSnapshotRefresh !== 'function') {
        return { status: 'unavailable', reason: 'refresh-unsupported' }
      }
      let ticket: unknown
      try {
        ticket = options.requestSnapshotRefresh()
      } catch {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      if (!isValidHostRefreshTicket(ticket)) {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      if (!ticket.accepted) {
        return {
          status: 'unavailable',
          reason: isUnavailableReason(ticket.reason) ? ticket.reason : 'provider-error',
        }
      }
      const requestId = ticket.requestId
      let completion: Promise<UIWorldMoveRefreshOutcome>
      try {
        completion = Promise.resolve(ticket.completion).then(
          (raw) => normalizeMoveRefreshOutcome(raw, requestId),
          () => ({ status: 'failed', requestId, reason: 'error' } as const),
        )
      } catch {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      return {
        status: 'refresh',
        coalesced: ticket.coalesced === true,
        requestId,
        completion,
      }
    },
  }
}

export function createUIWorldFeatureConsentProvider(
  options: UIWorldFeatureConsentProviderOptions,
): UIWorldFeatureConsentProvider {
  function readGeometry(): boolean {
    try {
      return options.getGeometryEnabled() === true
    } catch {
      return false
    }
  }
  function readMove(): boolean {
    try {
      return options.getMoveEnabled() === true
    } catch {
      return false
    }
  }
  return {
    getState() {
      return Object.freeze({ geometryEnabled: readGeometry(), moveEnabled: readMove() })
    },
    getGeometryEnabled: readGeometry,
    getMoveEnabled: readMove,
    setGeometryEnabled(enabled) {
      try {
        return options.setGeometryEnabled(enabled === true) === true
      } catch {
        return false
      }
    },
    setMoveEnabled(enabled) {
      try {
        return options.setMoveEnabled(enabled === true) === true
      } catch {
        return false
      }
    },
    subscribe(listener) {
      if (typeof listener !== 'function') return () => {}
      try {
        const unsubscribe = options.subscribe((state) => {
          try {
            listener(Object.freeze({
              geometryEnabled: state?.geometryEnabled === true,
              moveEnabled: state?.moveEnabled === true,
            }))
          } catch {
            // 监听器异常隔离
          }
        })
        return typeof unsubscribe === 'function' ? () => {
          try {
            unsubscribe()
          } catch {
            // 取消订阅异常隔离
          }
        } : () => {}
      } catch {
        return () => {}
      }
    },
  }
}

function normalizeConsentState(state: unknown): UIWorldFeatureFlagsState {
  if (!state || typeof state !== 'object') return EMPTY_CONSENT_STATE
  const value = state as Partial<UIWorldFeatureFlagsState>
  return Object.freeze({
    geometryEnabled: value.geometryEnabled === true,
    moveEnabled: value.moveEnabled === true,
  })
}

export function registerUIWorldMoveSuggestionProvider(
  provider: UIWorldMoveSuggestionProvider | null,
): UIWorldMoveProviderRegistration {
  try {
    if (!provider
      || typeof provider.takeSuggestion !== 'function'
      || typeof provider.validateSuggestion !== 'function') {
      return { ok: false, reason: 'invalid-provider', unregister: () => {} }
    }
    if (currentMoveProvider === provider) {
      return { ok: true, unregister: () => {} }
    }
    currentMoveProvider = provider
    moveProviderGeneration += 1
    const owner = provider
    const ownerGeneration = moveProviderGeneration
    return {
      ok: true,
      unregister: () => {
        try {
          if (currentMoveProvider === owner && moveProviderGeneration === ownerGeneration) {
            currentMoveProvider = null
            moveProviderGeneration += 1
          }
        } catch {
          // 注销异常隔离
        }
      },
    }
  } catch {
    return { ok: false, reason: 'invalid-provider', unregister: () => {} }
  }
}

export function createUIWorldMoveConsumer(): UIWorldMoveSuggestionPort {
  let disposed = false
  const pendingTickets = new Set<{
    readonly requestId: number
    readonly resolve: (outcome: UIWorldMoveRefreshOutcome) => void
    settled: boolean
  }>()

  function settleTicket(
    ticket: { readonly requestId: number; readonly resolve: (outcome: UIWorldMoveRefreshOutcome) => void; settled: boolean },
    outcome: UIWorldMoveRefreshOutcome,
  ): void {
    if (ticket.settled) return
    ticket.settled = true
    pendingTickets.delete(ticket)
    try {
      ticket.resolve(outcome)
    } catch {
      // 消费者票据 resolver 异常隔离
    }
  }

  return {
    takeSuggestion(request) {
      if (disposed || !currentMoveProvider) return null
      try {
        return currentMoveProvider.takeSuggestion(request)
      } catch {
        return null
      }
    },
    validateSuggestion(suggestion, request) {
      if (disposed || !currentMoveProvider) return fail('no-provider')
      try {
        const result = currentMoveProvider.validateSuggestion(suggestion, request)
        if (!result || typeof result !== 'object' || typeof result.ok !== 'boolean') {
          return fail('provider-error')
        }
        return result
      } catch {
        return fail('provider-error')
      }
    },
    requestRefreshIfStale(request) {
      if (disposed || !currentMoveProvider) {
        return { status: 'unavailable', reason: 'no-provider' }
      }
      if (!request || typeof request !== 'object' || !isFiniteNumber(request.now)) {
        return { status: 'unavailable', reason: 'invalid-request' }
      }
      const provider = currentMoveProvider
      const generation = moveProviderGeneration
      if (typeof provider.requestRefreshIfStale !== 'function') {
        return { status: 'unavailable', reason: 'refresh-unsupported' }
      }
      let rawDecision: unknown
      try {
        rawDecision = provider.requestRefreshIfStale(request)
      } catch {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      if (!rawDecision || typeof rawDecision !== 'object') {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      const decision = rawDecision as Record<string, unknown>
      if (decision.status === 'fresh') {
        return { status: 'fresh' }
      }
      if (decision.status === 'unavailable') {
        return {
          status: 'unavailable',
          reason: isUnavailableReason(decision.reason) ? decision.reason : 'provider-error',
        }
      }
      if (decision.status !== 'refresh') {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      if (!isFiniteNumber(decision.requestId)) {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      const upstream = decision.completion as PromiseLike<unknown> | undefined
      if (!upstream || typeof upstream.then !== 'function') {
        return { status: 'unavailable', reason: 'provider-error' }
      }
      if (disposed) {
        return { status: 'unavailable', reason: 'no-provider' }
      }
      let resolveFn!: (outcome: UIWorldMoveRefreshOutcome) => void
      const completion = new Promise<UIWorldMoveRefreshOutcome>((resolve) => {
        resolveFn = resolve
      })
      const ticket = {
        requestId: decision.requestId,
        resolve: resolveFn,
        settled: false,
      }
      pendingTickets.add(ticket)
      try {
        Promise.resolve(upstream).then(
          (raw) => {
            if (ticket.settled) return
            if (disposed) {
              settleTicket(ticket, {
                status: 'cancelled',
                requestId: ticket.requestId,
                reason: 'consumer-disposed',
              })
              return
            }
            if (currentMoveProvider !== provider || moveProviderGeneration !== generation) {
              settleTicket(ticket, {
                status: 'cancelled',
                requestId: ticket.requestId,
                reason: 'provider-replaced',
              })
              return
            }
            settleTicket(ticket, normalizeMoveRefreshOutcome(raw, ticket.requestId))
          },
          () => {
            if (!ticket.settled) {
              settleTicket(ticket, {
                status: 'failed',
                requestId: ticket.requestId,
                reason: 'error',
              })
            }
          },
        )
      } catch {
        settleTicket(ticket, {
          status: 'failed',
          requestId: ticket.requestId,
          reason: 'error',
        })
      }
      return {
        status: 'refresh',
        coalesced: decision.coalesced === true,
        requestId: decision.requestId,
        completion,
      }
    },
    dispose() {
      if (disposed) return
      disposed = true
      for (const ticket of Array.from(pendingTickets)) {
        settleTicket(ticket, {
          status: 'cancelled',
          requestId: ticket.requestId,
          reason: 'consumer-disposed',
        })
      }
      pendingTickets.clear()
    },
  }
}

export function registerUIWorldFeatureConsentProvider(
  provider: UIWorldFeatureConsentProvider | null,
): UIWorldMoveProviderRegistration {
  try {
    if (!provider
      || typeof provider.getState !== 'function'
      || typeof provider.getGeometryEnabled !== 'function'
      || typeof provider.setGeometryEnabled !== 'function'
      || typeof provider.getMoveEnabled !== 'function'
      || typeof provider.setMoveEnabled !== 'function'
      || typeof provider.subscribe !== 'function') {
      return { ok: false, reason: 'invalid-provider', unregister: () => {} }
    }
    if (currentConsentProvider === provider) {
      return { ok: true, unregister: () => {} }
    }
    currentConsentProvider = provider
    consentProviderGeneration += 1
    const owner = provider
    const ownerGeneration = consentProviderGeneration
    return {
      ok: true,
      unregister: () => {
        try {
          if (currentConsentProvider === owner && consentProviderGeneration === ownerGeneration) {
            currentConsentProvider = null
            consentProviderGeneration += 1
          }
        } catch {
          // 注销异常隔离
        }
      },
    }
  } catch {
    return { ok: false, reason: 'invalid-provider', unregister: () => {} }
  }
}

export function createUIWorldFeatureConsentConsumer(): UIWorldFeatureConsentPort {
  let disposed = false
  return {
    isAvailable() {
      return !disposed && currentConsentProvider !== null
    },
    getState() {
      if (disposed || !currentConsentProvider) return EMPTY_CONSENT_STATE
      try {
        return normalizeConsentState(currentConsentProvider.getState())
      } catch {
        return EMPTY_CONSENT_STATE
      }
    },
    setGeometryEnabled(enabled) {
      if (disposed || !currentConsentProvider) return false
      try {
        return currentConsentProvider.setGeometryEnabled(enabled === true) === true
      } catch {
        return false
      }
    },
    setMoveEnabled(enabled) {
      if (disposed || !currentConsentProvider) return false
      try {
        return currentConsentProvider.setMoveEnabled(enabled === true) === true
      } catch {
        return false
      }
    },
    subscribe(listener) {
      if (disposed || !currentConsentProvider) return () => {}
      try {
        return currentConsentProvider.subscribe((state) => {
          if (disposed) return
          try {
            listener(normalizeConsentState(state))
          } catch {
            // 监听器异常隔离
          }
        })
      } catch {
        return () => {}
      }
    },
    dispose() {
      disposed = true
    },
  }
}
