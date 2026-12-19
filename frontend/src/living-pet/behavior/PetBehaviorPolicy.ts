// 阶段 7.3：PetBehaviorPolicy 纯逻辑策略（无 Vue/DOM/PetLayer/AI/定时器/持久化依赖）。
// 负责：事件安全归一化、V1 行为候选判断、来源授权检查、冷却/去重/频率评估、宿主消费门禁。
// 只有 user:returned 与 business:ui-signal(ai-panel-opened) 可产生低显露 look 候选；其余事件均不产生可见行为。

import type {
  BusinessErrorCategory,
  BusinessUiSignalKey,
  PetEventType,
  UserActivityKind,
} from '../../platform/events'
import {
  DEFAULT_PET_BEHAVIOR_CONFIG,
  type PetBehaviorAction,
  type PetBehaviorConfig,
  type PetBehaviorHostSnapshot,
  type PetBehaviorProposal,
  type PetBehaviorReasonCode,
  type PetBehaviorSourceEventType,
  type PetBehaviorSourceKind,
} from './PetBehaviorProposal'
import type { PetNaturalLocalWeights } from '../../pet2d/ai/PetLocalRules'

const USER_ACTIVITY_KINDS: readonly UserActivityKind[] = [
  'pointer', 'key', 'wheel', 'scroll', 'touch', 'focus', 'visibility', 'page',
]
const UI_SIGNAL_KEYS: readonly BusinessUiSignalKey[] = ['ai-panel-opened', 'ai-jobs-changed']
const ERROR_CATEGORIES: readonly BusinessErrorCategory[] = ['network', 'timeout', 'server', 'unknown']
const REQUEST_ID_PATTERN = /^biz-\d{1,20}$/

export type NormalizedBehaviorEvent =
  | { readonly kind: 'user-activity'; readonly activityKind: UserActivityKind; readonly timestamp: number }
  | { readonly kind: 'user-idle'; readonly idleMs: number; readonly timestamp: number }
  | { readonly kind: 'user-returned'; readonly activityKind: UserActivityKind; readonly idleMs: number; readonly timestamp: number }
  | { readonly kind: 'ui-signal'; readonly signalKey: BusinessUiSignalKey; readonly timestamp: number }
  | { readonly kind: 'action-started'; readonly requestId: string; readonly actionKey: 'job.run'; readonly timestamp: number }
  | {
    readonly kind: 'action-succeeded'
    readonly requestId: string
    readonly actionKey: 'job.run'
    readonly status: number
    readonly durationMs: number
    readonly timestamp: number
  }
  | {
    readonly kind: 'action-failed'
    readonly requestId: string
    readonly actionKey: 'job.run'
    readonly status: number
    readonly durationMs: number
    readonly errorCategory: BusinessErrorCategory
    readonly timestamp: number
  }
  | { readonly kind: 'route-changed'; readonly fromRoutePath: string; readonly routePath: string; readonly timestamp: number }
  | { readonly kind: 'page-activated'; readonly pageId: string; readonly routePath: string; readonly timestamp: number }
  | { readonly kind: 'page-deactivated'; readonly pageId: string; readonly routePath: string; readonly timestamp: number }

export interface PetBehaviorCandidate {
  readonly action: PetBehaviorAction
  readonly reasonCode: PetBehaviorReasonCode
  readonly sourceEventType: PetBehaviorSourceEventType
  readonly source: PetBehaviorSourceKind
  readonly eventTimestamp: number
  readonly natural?: boolean
}

export interface NaturalSequenceInput {
  readonly candidate: PetBehaviorCandidate | null
  readonly lastProposalAction: PetBehaviorAction | null
  readonly weights: PetNaturalLocalWeights
  readonly config: PetBehaviorConfig
  readonly petActionWeight: number
}

export interface BehaviorSourceAvailability {
  readonly activity: boolean
  readonly businessEvents: boolean
  readonly businessReminders: boolean
}

export interface PetBehaviorCooldownState {
  readonly lastProposalAt: number | null
  readonly lastActionAt: Readonly<Partial<Record<PetBehaviorAction, number>>>
  readonly lastLookAt: number | null
  readonly lastBusinessReminderAt: number | null
  readonly recentProposalTimes: readonly number[]
}

export type BehaviorProposalRejectReason =
  | 'no-candidate'
  | 'unauthorized-source'
  | 'invalid-time'
  | 'pending-exists'
  | 'global-cooldown'
  | 'same-action-cooldown'
  | 'look-cooldown'
  | 'business-reminder-cooldown'
  | 'frequency-limit'
  | 'repetition-limit'

export interface EvaluateProposalInput {
  readonly candidate: PetBehaviorCandidate | null
  readonly availability: BehaviorSourceAvailability
  readonly pending: PetBehaviorProposal | null
  readonly cooldown: PetBehaviorCooldownState
  readonly now: number
  readonly nextProposalSequence: number
  readonly config: PetBehaviorConfig
}

export type EvaluateProposalResult =
  | {
    readonly accepted: true
    readonly proposal: PetBehaviorProposal
    readonly cooldown: PetBehaviorCooldownState
    readonly nextProposalSequence: number
  }
  | { readonly accepted: false; readonly reason: BehaviorProposalRejectReason }

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isTimestamp(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
}

function isNonNegativeFinite(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
}

function isStatusCode(value: unknown): value is number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 599
}

function isActivityKind(value: unknown): value is UserActivityKind {
  return typeof value === 'string' && (USER_ACTIVITY_KINDS as readonly string[]).includes(value)
}

function isUiSignalKey(value: unknown): value is BusinessUiSignalKey {
  return typeof value === 'string' && (UI_SIGNAL_KEYS as readonly string[]).includes(value)
}

function isErrorCategory(value: unknown): value is BusinessErrorCategory {
  return typeof value === 'string' && (ERROR_CATEGORIES as readonly string[]).includes(value)
}

function isSafePathText(value: unknown): value is string {
  return typeof value === 'string' && value.length > 0 && value.length <= 160
}

function isSafePageId(value: unknown): value is string {
  return typeof value === 'string' && value.length > 0 && value.length <= 160
}

function readRequestId(value: unknown): string | null {
  return typeof value === 'string' && REQUEST_ID_PATTERN.test(value) ? value : null
}

/**
 * 事件安全归一化：只提取固定安全标量字段，不复制额外字段、不读取自由文本/正文/错误原文。
 * 未知事件、非法载荷或非本策略关注事件统一返回 null。
 */
export function normalizeBehaviorEvent(type: PetEventType | string, payload: unknown): NormalizedBehaviorEvent | null {
  if (typeof type !== 'string' || !isRecord(payload)) return null
  const timestamp = payload.timestamp
  if (!isTimestamp(timestamp)) return null

  if (type === 'user:activity') {
    if (!isActivityKind(payload.activityKind)) return null
    return { kind: 'user-activity', activityKind: payload.activityKind, timestamp }
  }
  if (type === 'user:idle') {
    if (!isNonNegativeFinite(payload.idleMs)) return null
    return { kind: 'user-idle', idleMs: payload.idleMs, timestamp }
  }
  if (type === 'user:returned') {
    if (!isActivityKind(payload.activityKind) || !isNonNegativeFinite(payload.idleMs)) return null
    return {
      kind: 'user-returned',
      activityKind: payload.activityKind,
      idleMs: payload.idleMs,
      timestamp,
    }
  }
  if (type === 'business:ui-signal') {
    if (!isUiSignalKey(payload.signalKey)) return null
    return { kind: 'ui-signal', signalKey: payload.signalKey, timestamp }
  }
  if (type === 'business:action-started') {
    const requestId = readRequestId(payload.requestId)
    if (!requestId || payload.actionKey !== 'job.run') return null
    return { kind: 'action-started', requestId, actionKey: 'job.run', timestamp }
  }
  if (type === 'business:action-succeeded') {
    const requestId = readRequestId(payload.requestId)
    if (!requestId || payload.actionKey !== 'job.run') return null
    if (!isStatusCode(payload.status) || !isNonNegativeFinite(payload.durationMs)) return null
    return {
      kind: 'action-succeeded',
      requestId,
      actionKey: 'job.run',
      status: payload.status,
      durationMs: payload.durationMs,
      timestamp,
    }
  }
  if (type === 'business:action-failed') {
    const requestId = readRequestId(payload.requestId)
    if (!requestId || payload.actionKey !== 'job.run') return null
    if (!isStatusCode(payload.status) || !isNonNegativeFinite(payload.durationMs)) return null
    if (!isErrorCategory(payload.errorCategory)) return null
    return {
      kind: 'action-failed',
      requestId,
      actionKey: 'job.run',
      status: payload.status,
      durationMs: payload.durationMs,
      errorCategory: payload.errorCategory,
      timestamp,
    }
  }
  if (type === 'route:changed') {
    if (!isSafePathText(payload.fromRoutePath) || !isSafePathText(payload.routePath)) return null
    return {
      kind: 'route-changed',
      fromRoutePath: payload.fromRoutePath,
      routePath: payload.routePath,
      timestamp,
    }
  }
  if (type === 'page:activated') {
    if (!isSafePageId(payload.pageId) || !isSafePathText(payload.routePath)) return null
    return { kind: 'page-activated', pageId: payload.pageId, routePath: payload.routePath, timestamp }
  }
  if (type === 'page:deactivated') {
    if (!isSafePageId(payload.pageId) || !isSafePathText(payload.routePath)) return null
    return { kind: 'page-deactivated', pageId: payload.pageId, routePath: payload.routePath, timestamp }
  }
  return null
}

/** 仅少量白名单事件产生低显露 look 候选；其余事件即使归一化成功也不产生行为建议。 */
export function deriveBehaviorCandidate(event: NormalizedBehaviorEvent | null): PetBehaviorCandidate | null {
  if (!event) return null
  if (event.kind === 'user-returned') {
    return {
      action: 'look',
      reasonCode: 'user-returned',
      sourceEventType: 'user:returned',
      source: 'activity',
      eventTimestamp: event.timestamp,
    }
  }
  if (event.kind === 'ui-signal' && event.signalKey === 'ai-panel-opened') {
    return {
      action: 'look',
      reasonCode: 'ai-panel-opened',
      sourceEventType: 'business:ui-signal',
      source: 'businessEvents',
      eventTimestamp: event.timestamp,
    }
  }
  if (event.kind === 'action-succeeded' && event.actionKey === 'job.run' && event.status < 400) {
    return {
      action: 'look',
      reasonCode: 'job-run-succeeded',
      sourceEventType: 'business:action-succeeded',
      source: 'businessEvents',
      eventTimestamp: event.timestamp,
    }
  }
  return null
}

/** 10.4 业务互动只把匿名 job.run 成功终态映射为低显露 look 候选；started/failed 只更新上下文。 */
export function evaluateNaturalSequence(input: NaturalSequenceInput): EvaluateProposalResult {
  const { candidate, lastProposalAction, config } = input
  if (!candidate) return { accepted: false, reason: 'no-candidate' }
  if (lastProposalAction === candidate.action) return { accepted: false, reason: 'repetition-limit' }
  const { petActionWeight } = input
  if (!Number.isFinite(petActionWeight) || petActionWeight <= 0) {
    return { accepted: false, reason: 'repetition-limit' }
  }
  const now = candidate.eventTimestamp
  if (!isTimestamp(now)) return { accepted: false, reason: 'invalid-time' }
  const duration = config.lookDurationMs + config.sequenceLookBiasMs
  const proposal: PetBehaviorProposal = {
    proposalId: `natural-${now}-${candidate.action}`,
    action: 'look',
    reasonCode: candidate.reasonCode,
    priority: 'natural-sequence',
    durationMs: duration,
    interruptible: true,
    createdAt: now,
    expiresAt: now + config.pendingTtlMs,
    sourceEventType: candidate.sourceEventType,
  }
  return {
    accepted: true,
    proposal,
    cooldown: createInitialBehaviorCooldownState(),
    nextProposalSequence: 1,
  }
}

/** 来源开关未授权时，对应来源候选不得生成/执行建议。 */
export function isBehaviorCandidateAuthorized(
  candidate: PetBehaviorCandidate | null,
  availability: BehaviorSourceAvailability,
): boolean {
  if (!candidate) return false
  if (candidate.natural === true) return true
  if (candidate.source === 'activity') return availability.activity === true
  if (candidate.source === 'businessEvents') {
    if (candidate.sourceEventType === 'business:action-succeeded') return availability.businessReminders === true
    return availability.businessEvents === true
  }
  return false
}

export function createInitialBehaviorCooldownState(): PetBehaviorCooldownState {
  return {
    lastProposalAt: null,
    lastActionAt: {},
    lastLookAt: null,
    lastBusinessReminderAt: null,
    recentProposalTimes: [],
  }
}

export function isBehaviorProposalExpired(proposal: PetBehaviorProposal | null, now: number): boolean {
  if (!proposal) return true
  if (!Number.isFinite(now) || now < 0) return true
  return now >= proposal.expiresAt
}

/**
 * 纯策略评估：pending 未过期时不得被同优先级新建议覆盖；通过全局/同动作/look 冷却与 3 次每 10 分钟上限后
 * 才接受新建议，并基于接受时刻记录冷却与频率窗口（后续惰性过期，不依赖定时器）。
 */
export function evaluateBehaviorProposal(input: EvaluateProposalInput): EvaluateProposalResult {
  const { candidate, availability, pending, cooldown, now, nextProposalSequence, config } = input
  if (!candidate) return { accepted: false, reason: 'no-candidate' }
  if (!isBehaviorCandidateAuthorized(candidate, availability)) {
    return { accepted: false, reason: 'unauthorized-source' }
  }
  if (!Number.isFinite(now) || now < 0) return { accepted: false, reason: 'invalid-time' }

  if (pending && !isBehaviorProposalExpired(pending, now)) {
    // 仍有效且同优先级的 pending 不可被新建议覆盖
    return { accepted: false, reason: 'pending-exists' }
  }

  const windowStart = now - config.proposalFrequencyWindowMs
  const recent = cooldown.recentProposalTimes.filter((at) => {
    return typeof at === 'number' && Number.isFinite(at) && at > windowStart && at <= now
  })

  if (
    cooldown.lastProposalAt !== null
    && Number.isFinite(cooldown.lastProposalAt)
    && now - cooldown.lastProposalAt < config.globalCooldownMs
  ) {
    return { accepted: false, reason: 'global-cooldown' }
  }
  const lastActionAt = cooldown.lastActionAt[candidate.action]
  if (
    typeof lastActionAt === 'number'
    && Number.isFinite(lastActionAt)
    && now - lastActionAt < config.sameActionCooldownMs
  ) {
    return { accepted: false, reason: 'same-action-cooldown' }
  }
  if (
    candidate.action === 'look'
    && cooldown.lastLookAt !== null
    && Number.isFinite(cooldown.lastLookAt)
    && now - cooldown.lastLookAt < config.lookCooldownMs
  ) {
    return { accepted: false, reason: 'look-cooldown' }
  }
  if (recent.length >= config.maxProposalsPer10Min) {
    return { accepted: false, reason: 'frequency-limit' }
  }
  if (
    candidate.sourceEventType === 'business:action-succeeded'
    && cooldown.lastBusinessReminderAt !== null
    && Number.isFinite(cooldown.lastBusinessReminderAt)
    && now - cooldown.lastBusinessReminderAt < config.businessReminderCooldownMs
  ) {
    return { accepted: false, reason: 'business-reminder-cooldown' }
  }

  const sequence = Number.isInteger(nextProposalSequence) && nextProposalSequence > 0 ? nextProposalSequence : 1
  const createdAt = now
  const proposal: PetBehaviorProposal = {
    proposalId: `behavior-${sequence}`,
    action: candidate.action,
    reasonCode: candidate.reasonCode,
    priority: 'event-suggestion',
    durationMs: config.lookDurationMs,
    interruptible: true,
    createdAt,
    expiresAt: createdAt + config.pendingTtlMs,
    sourceEventType: candidate.sourceEventType,
  }
  const nextRecent = [...recent, now].slice(-config.maxProposalsPer10Min)
  const nextCooldown: PetBehaviorCooldownState = {
    lastProposalAt: now,
    lastActionAt: {
      ...cooldown.lastActionAt,
      [candidate.action]: now,
    },
    lastLookAt: candidate.action === 'look' ? now : cooldown.lastLookAt,
    lastBusinessReminderAt: candidate.sourceEventType === 'business:action-succeeded'
      ? now
      : cooldown.lastBusinessReminderAt,
    recentProposalTimes: nextRecent,
  }
  return {
    accepted: true,
    proposal,
    cooldown: nextCooldown,
    nextProposalSequence: sequence + 1,
  }
}

/**
 * 宿主消费门禁：睡眠、拖拽、抛掷、busy、菜单、隐藏、禁用、不可漫游、reducedMotion、已有目标点均拒绝；
 * 不读取/不要求 settings.aiEnabled（行为建议独立于 AI 开关）。
 */
export function canConsumeBehaviorProposal(
  proposal: PetBehaviorProposal | null,
  snapshot: PetBehaviorHostSnapshot,
  now: number,
): boolean {
  if (!proposal || isBehaviorProposalExpired(proposal, now)) return false
  if (!snapshot || typeof snapshot !== 'object') return false
  return snapshot.enabled === true
    && snapshot.hostVisible === true
    && snapshot.documentHidden === false
    && snapshot.roam === true
    && snapshot.reducedMotion === false
    && snapshot.menuOpen === false
    && snapshot.dragging === false
    && snapshot.busy === false
    && snapshot.state === 'idle'
    && snapshot.hasTarget === false
}

export type IdleMsBucket = 'none' | 'short' | '1m' | '5m' | 'long'

export function toIdleMsBucket(idleMs: unknown): IdleMsBucket {
  if (typeof idleMs !== 'number' || !Number.isFinite(idleMs) || idleMs < 0) return 'none'
  if (idleMs < 60_000) return 'short'
  if (idleMs < 300_000) return '1m'
  if (idleMs < 1_800_000) return '5m'
  return 'long'
}

export type StatusClass = '2xx' | '3xx' | '4xx' | '5xx' | 'none'

export function toStatusClass(status: unknown): StatusClass {
  if (typeof status !== 'number' || !Number.isInteger(status)) return 'none'
  if (status >= 200 && status <= 299) return '2xx'
  if (status >= 300 && status <= 399) return '3xx'
  if (status >= 400 && status <= 499) return '4xx'
  if (status >= 500 && status <= 599) return '5xx'
  return 'none'
}

export { DEFAULT_PET_BEHAVIOR_CONFIG }
