// 阶段 7.3：PetBehaviorCoordinator（Runtime 能力模块，无 DOM/坐标/物理/Sprite/AI 控制）。
// 职责：订阅已授权来源事件、维护固定槽位短期上下文、调用纯策略生成/清理单个 pending 建议；
// 仅在 PetLayer.scheduleNext() 自然空闲窗口被拉取；不创建定时器/轮询/队列，不直接执行动作。

import type {
  BusinessErrorCategory,
  PetEventBus,
  PetEventType,
  RouteDescriptor,
} from '../../platform/events'
import type { PetFeatureFlags } from '../runtime/FeatureFlags'
import type { PetRuntimeState } from '../runtime/types'
import { isEligibleLivingPetRoute } from '../awareness/routeEligibility'
import type { PetLocalDecision } from '../../pet2d/ai/PetLocalRules'
import {
  normalizePetBehaviorConfig,
  type PetBehaviorAction,
  type PetBehaviorConfig,
  type PetBehaviorHostSnapshot,
  type PetBehaviorProposal,
  type PetBehaviorReasonCode,
  type PetBehaviorSourceEventType,
} from './PetBehaviorProposal'
import {
  canConsumeBehaviorProposal,
  createInitialBehaviorCooldownState,
  deriveBehaviorCandidate,
  evaluateBehaviorProposal,
  evaluateNaturalSequence,
  isBehaviorProposalExpired,
  normalizeBehaviorEvent,
  toIdleMsBucket,
  toStatusClass,
  type BehaviorSourceAvailability,
  type IdleMsBucket,
  type PetBehaviorCandidate,
  type PetBehaviorCooldownState,
  type NaturalSequenceInput,
  type StatusClass,
} from './PetBehaviorPolicy'
import {
  chooseWeightedLocalDecision,
  getNaturalLocalWeightRanges,
  getNaturalLocalWeights,
  toPetDaypart,
  type PetDaypart,
} from '../../pet2d/ai/PetLocalRules'
import type { PetPersonalityTraits } from '../../pet2d/ai/PetPersonality'

export const PET_BEHAVIOR_CONTEXT_TTL_MS = Object.freeze({
  userActive: 5 * 60_000,
  userIdle: 30 * 60_000,
  returnedMarker: 60_000,
  inFlight: 120_000,
  terminalDedupe: 60_000,
  businessOutcome: 10 * 60_000,
  aiPanelOpened: 120_000,
  jobsChanged: 5 * 60_000,
})

const MAX_IN_FLIGHT_REQUESTS = 8
const MAX_RECENT_TERMINALS = 32

type NaturalPetAction = 'walk' | 'sit' | 'stretch' | 'groom'

type SubscribedEventType =
  | 'route:changed'
  | 'page:activated'
  | 'page:deactivated'
  | 'user:activity'
  | 'user:idle'
  | 'user:returned'
  | 'business:ui-signal'
  | 'business:action-started'
  | 'business:action-succeeded'
  | 'business:action-failed'

const PAGE_EVENTS: readonly SubscribedEventType[] = ['page:activated', 'page:deactivated']
const USER_EVENTS: readonly SubscribedEventType[] = ['user:activity', 'user:idle', 'user:returned']
const BUSINESS_EVENTS: readonly SubscribedEventType[] = [
  'business:ui-signal',
  'business:action-started',
  'business:action-succeeded',
  'business:action-failed',
]

export interface PetBehaviorCoordinatorOptions {
  readonly events: PetEventBus
  readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  readonly getRoute: () => RouteDescriptor
  readonly getRuntimeState: () => PetRuntimeState
  readonly now?: () => number
  readonly config?: Partial<PetBehaviorConfig>
  readonly getNowHour?: () => number
  readonly traits?: Partial<PetPersonalityTraits> | null
  readonly random?: () => number
}

export interface PetBehaviorContextSnapshot {
  readonly page: {
    readonly routeName: string | null
    readonly routePath: string | null
    readonly pageId: string | null
    readonly pageActive: boolean
    readonly pageChangedAt: number | null
  }
  readonly user: {
    readonly presence: 'unknown' | 'active' | 'idle' | 'returned'
    readonly lastActivityKind: string | null
    readonly lastActivityAt: number | null
    readonly idleSince: number | null
    readonly returnedAt: number | null
    readonly idleMsBucket: IdleMsBucket
  }
  readonly business: {
    readonly lastActionKey: 'job.run' | null
    readonly lastOutcome: 'succeeded' | 'failed' | null
    readonly lastOutcomeAt: number | null
    readonly lastStatusClass: StatusClass | null
    readonly lastErrorCategory: BusinessErrorCategory | null
    readonly inFlightCount: number
  }
  readonly ui: {
    readonly aiPanelOpenedAt: number | null
    readonly jobsChangedAt: number | null
  }
}

export interface PetBehaviorPendingSummary {
  readonly present: boolean
  readonly action: PetBehaviorProposal['action'] | null
  readonly reasonCode: PetBehaviorReasonCode | null
  readonly sourceEventType: PetBehaviorSourceEventType | null
  readonly createdAt: number | null
  readonly expiresAt: number | null
}

export interface PetBehaviorDiagnostics {
  readonly active: boolean
  readonly disposed: boolean
  readonly behaviorPolicyEnabled: boolean
  readonly sourceActivityEnabled: boolean
  readonly sourceBusinessEnabled: boolean
  readonly sourceBusinessRemindersEnabled: boolean
  readonly routeEligible: boolean
  readonly subscriptions: {
    readonly route: number
    readonly page: number
    readonly user: number
    readonly business: number
    readonly total: number
  }
  readonly pending: PetBehaviorPendingSummary
  readonly pendingCount: number
  readonly naturalSequence: {
    readonly daypart: PetDaypart
    readonly lastProposalAction: PetBehaviorAction | null
    readonly lastNaturalAction: NaturalPetAction | null
    readonly lastProposalAt: number | null
  }
}

export interface PetBehaviorProposalProvider {
  takeProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null
  takeNaturalProposal?(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null
  chooseNaturalLocalDecision?(): PetLocalDecision | null
}

let activeBehaviorProvider: PetBehaviorProposalProvider | null = null

/**
 * 注册唯一行为建议 provider（PetLayer 只通过该窄接口在自然调度窗口拉取）。
 * 返回幂等注销函数；仅当槽位仍是该 provider 时清空。
 */
export function registerPetBehaviorProposalProvider(provider: PetBehaviorProposalProvider | null): () => void {
  activeBehaviorProvider = provider
  let active = true
  return () => {
    if (!active) return
    active = false
    if (activeBehaviorProvider === provider) activeBehaviorProvider = null
  }
}

/** PetLayer 唯一调度器调用的窄只读入口；异常/未注册时安全返回 null。 */
export function takePetBehaviorProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null {
  const provider = activeBehaviorProvider
  if (!provider) return null
  try {
    return provider.takeProposal(snapshot)
  } catch {
    return null
  }
}

/** 10.3：由唯一调度器在同一自然窗口拉取自然序列建议；异常/未注册时安全返回 null。 */
export function takeNaturalPetBehaviorProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null {
  const provider = activeBehaviorProvider
  if (!provider || typeof provider.takeNaturalProposal !== 'function') return null
  try {
    return provider.takeNaturalProposal(snapshot)
  } catch {
    return null
  }
}

/** PetLayer 唯一调度器的本地动作选择端口；未注册、策略关闭或异常时返回 null，由旧本地规则兜底。 */
export function chooseNaturalPetLocalDecision(): PetLocalDecision | null {
  const provider = activeBehaviorProvider
  if (!provider || typeof provider.chooseNaturalLocalDecision !== 'function') return null
  try {
    return provider.chooseNaturalLocalDecision()
  } catch {
    return null
  }
}

interface PageState {
  routeName: string | null
  routePath: string | null
  pageId: string | null
  pageActive: boolean
  pageChangedAt: number | null
}

interface UserState {
  presence: 'unknown' | 'active' | 'idle' | 'returned'
  lastActivityKind: string | null
  lastActivityAt: number | null
  idleSince: number | null
  returnedAt: number | null
  idleMsBucket: IdleMsBucket
}

interface BusinessState {
  lastActionKey: 'job.run' | null
  lastOutcome: 'succeeded' | 'failed' | null
  lastOutcomeAt: number | null
  lastStatusClass: StatusClass | null
  lastErrorCategory: BusinessErrorCategory | null
}

interface UiState {
  aiPanelOpenedAt: number | null
  jobsChangedAt: number | null
}

function createInitialPageState(): PageState {
  return { routeName: null, routePath: null, pageId: null, pageActive: false, pageChangedAt: null }
}

function createInitialUserState(): UserState {
  return {
    presence: 'unknown',
    lastActivityKind: null,
    lastActivityAt: null,
    idleSince: null,
    returnedAt: null,
    idleMsBucket: 'none',
  }
}

function createInitialBusinessState(): BusinessState {
  return {
    lastActionKey: null,
    lastOutcome: null,
    lastOutcomeAt: null,
    lastStatusClass: null,
    lastErrorCategory: null,
  }
}

function createInitialUiState(): UiState {
  return { aiPanelOpenedAt: null, jobsChangedAt: null }
}

export class PetBehaviorCoordinator implements PetBehaviorProposalProvider {
  private readonly events: PetEventBus
  private readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  private readonly getRoute: () => RouteDescriptor
  private readonly getRuntimeState: () => PetRuntimeState
  private readonly now: () => number
  private readonly getNowHour: () => number
  private readonly config: PetBehaviorConfig
  private readonly traits: Partial<PetPersonalityTraits> | null
  private readonly random: () => number

  private readonly subscriptions = new Map<SubscribedEventType, () => void>()
  private readonly handlers: Record<SubscribedEventType, (payload: unknown) => void>

  private disposed = false
  private routeEligible = false
  private page: PageState = createInitialPageState()
  private user: UserState = createInitialUserState()
  private business: BusinessState = createInitialBusinessState()
  private ui: UiState = createInitialUiState()
  private readonly inFlight = new Map<string, number>()
  private readonly recentTerminals = new Map<string, number>()

  private pending: PetBehaviorProposal | null = null
  private cooldown: PetBehaviorCooldownState = createInitialBehaviorCooldownState()
  private proposalSequence = 1
  private daypart: PetDaypart = 'night'
  private lastProposalAction: PetBehaviorAction | null = null
  private lastProposalAt: number | null = null
  private lastNaturalAction: NaturalPetAction | null = null

  constructor(options: PetBehaviorCoordinatorOptions) {
    this.events = options.events
    this.flags = options.flags
    this.getRoute = options.getRoute
    this.getRuntimeState = options.getRuntimeState
    this.now = options.now ?? (() => Date.now())
    this.getNowHour = options.getNowHour ?? (() => new Date(this.now()).getHours())
    this.config = normalizePetBehaviorConfig(options.config)
    this.traits = options.traits ?? null
    this.random = options.random ?? Math.random
    this.daypart = toPetDaypart(this.getNowHour())
    this.handlers = {
      'route:changed': (payload) => this.handleRouteChanged(payload),
      'page:activated': (payload) => this.handlePageActivated(payload),
      'page:deactivated': (payload) => this.handlePageDeactivated(payload),
      'user:activity': (payload) => this.handleUserActivity(payload),
      'user:idle': (payload) => this.handleUserIdle(payload),
      'user:returned': (payload) => this.handleUserReturned(payload),
      'business:ui-signal': (payload) => this.handleUiSignal(payload),
      'business:action-started': (payload) => this.handleActionStarted(payload),
      'business:action-succeeded': (payload) => this.handleActionTerminal(payload, 'succeeded'),
      'business:action-failed': (payload) => this.handleActionTerminal(payload, 'failed'),
    }
  }

  getConfig(): PetBehaviorConfig {
    return { ...this.config }
  }

  /**
   * 按 Runtime 状态、behaviorPolicy 与来源开关同步订阅和上下文。
   * 幂等；由 Runtime 能力生命周期与 FeatureFlags 变更驱动，不创建任何定时器/轮询。
   */
  sync(): void {
    if (this.disposed) return
    if (!this.isPolicyActive()) {
      this.deactivateAll()
      return
    }

    const route = this.safeCurrentRoute()
    const routeEligible = isEligibleLivingPetRoute(route.routePath)
    this.routeEligible = routeEligible
    this.ensureSubscription('route:changed')
    if (!routeEligible) {
      this.detachSubscriptionsExcept(['route:changed'])
      this.resetAllState()
      return
    }

    this.ensureSubscription('page:activated')
    this.ensureSubscription('page:deactivated')
    this.page.routeName = route.routeName
    this.page.routePath = route.routePath

    const availability = this.getSourceAvailability()
    if (availability.activity) {
      for (const type of USER_EVENTS) this.ensureSubscription(type)
    } else {
      this.detachSubscriptions(USER_EVENTS)
      this.resetUserState()
      this.clearPendingIfSource('user:returned')
    }
    if (availability.businessEvents) {
      for (const type of BUSINESS_EVENTS) this.ensureSubscription(type)
    } else {
      this.detachSubscriptions(BUSINESS_EVENTS)
      this.resetBusinessState()
      this.resetUiState()
      this.clearPendingIfSource('business:ui-signal')
    }
    this.pruneExpired(this.now())
  }

  /** Runtime 暂停时释放全部监听与状态（不触碰 AI 控制器/其他 Runtime 能力）。 */
  pause(): void {
    if (this.disposed) return
    this.deactivateAll()
  }

  /** Runtime 销毁/模块卸载时彻底清理并注销 provider；幂等。 */
  dispose(): void {
    if (this.disposed) return
    this.disposed = true
    this.routeEligible = false
    this.detachAllSubscriptions()
    this.resetAllState()
    if (activeBehaviorProvider === this) activeBehaviorProvider = null
  }

  /**
   * 仅由 PetLayer.scheduleNext() 在自然空闲窗口调用：拉取并消费至多 1 个有效建议。
   * 过期/宿主门禁不满足/来源未授权时直接丢弃 pending，不补执行、不排队。
   */
  takeProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null {
    if (this.disposed) return null
    if (!this.isPolicyActive()) {
      this.deactivateAll()
      return null
    }
    if (!this.isRouteCurrentlyEligible()) {
      this.sync()
      return null
    }
    if (!this.routeEligible) this.sync()
    if (!this.routeEligible) return null

    const now = this.now()
    this.pruneExpired(now)
    this.syncDaypart(now)
    const proposal = this.pending
    if (!proposal) return null
    if (isBehaviorProposalExpired(proposal, now)) {
      this.pending = null
      return null
    }
    const availability = this.getSourceAvailability()
    if (!this.isSourceAuthorizedForProposal(proposal, availability)) {
      this.pending = null
      return null
    }
    if (!canConsumeBehaviorProposal(proposal, snapshot, now)) {
      // 睡眠/拖拽/抛掷/busy/菜单/隐藏等强约束下不可消费；丢弃不补执行
      this.pending = null
      return null
    }
    this.pending = null
    if (proposal.priority !== 'natural-sequence') {
      this.lastProposalAction = proposal.action
      this.lastProposalAt = now
    }
    return proposal
  }

  /**
   * 10.3：由 PetLayer.scheduleNext() 在同一自然调度窗口主动申请。
   * 仅在无 pending、无冷却阻断时产生候选；不创建定时器，也不进入 AI 或业务事件来源。
   */
  takeNaturalProposal(snapshot: PetBehaviorHostSnapshot): PetBehaviorProposal | null {
    if (this.disposed || !this.isPolicyActive() || !this.routeEligible) return null
    const now = this.now()
    this.pruneExpired(now)
    this.syncDaypart(now)
    if (this.pending) {
      return canConsumeBehaviorProposal(this.pending, snapshot, now) ? this.takeProposal(snapshot) : null
    }
    if (this.cooldown.lastProposalAt !== null && now - this.cooldown.lastProposalAt < this.config.globalCooldownMs) {
      return null
    }
    if (this.cooldown.recentProposalTimes.length >= this.config.maxProposalsPer10Min) return null
    const weights = getNaturalLocalWeights(this.daypart, this.traits)
    const ranges = getNaturalLocalWeightRanges(weights)
    const candidateForGate: PetBehaviorProposal = {
      proposalId: 'natural-gate',
      action: 'look',
      reasonCode: this.daypart === 'night' ? 'daypart-transition' : 'natural-sequence',
      sourceEventType: 'natural:sequence',
      priority: 'natural-sequence',
      durationMs: this.config.lookDurationMs + this.config.sequenceLookBiasMs,
      interruptible: true,
      createdAt: now,
      expiresAt: now + this.config.pendingTtlMs,
    }
    if (!canConsumeBehaviorProposal(candidateForGate, snapshot, now)) return null
    const candidate: PetBehaviorCandidate = {
      action: 'look',
      reasonCode: candidateForGate.reasonCode,
      sourceEventType: 'natural:sequence',
      source: 'activity',
      eventTimestamp: now,
      natural: true,
    }
    const nextPetAction = this.selectNaturalAction(weights)
    if (!nextPetAction) return null
    const input: NaturalSequenceInput = {
      candidate,
      lastProposalAction: this.lastProposalAction,
      weights,
      config: this.config,
      petActionWeight: nextPetAction === 'walk'
        ? ranges.walkBelow
        : nextPetAction === 'sit'
          ? ranges.sitBelow - ranges.walkBelow
          : nextPetAction === 'stretch'
            ? ranges.stretchBelow - ranges.sitBelow
            : 1 - ranges.stretchBelow,
    }
    const result = evaluateNaturalSequence(input)
    if (!result.accepted) return null
    this.pending = result.proposal
    this.lastProposalAction = candidate.action
    this.lastProposalAt = now
    if (!canConsumeBehaviorProposal(this.pending, snapshot, now)) {
      this.pending = null
      return null
    }
    const accepted = this.pending
    this.pending = null
    return accepted
  }

  /** 10.3：本地自然动作选择也复用同一权重与相邻动作去重；关闭行为策略时由 PetLayer 回退旧规则。 */
  chooseNaturalLocalDecision(): PetLocalDecision | null {
    if (this.disposed || !this.isPolicyActive() || !this.routeEligible) return null
    const now = this.now()
    this.pruneExpired(now)
    this.syncDaypart(now)
    const weights = getNaturalLocalWeights(this.daypart, this.traits)
    const action = this.selectNaturalAction(weights)
    if (!action) return null
    this.lastNaturalAction = action
    if (action === 'walk') return { type: 'walk' }
    return { type: 'action', action }
  }

  private selectNaturalAction(weights: ReturnType<typeof getNaturalLocalWeights>): NaturalPetAction | null {
    const preferred = chooseWeightedLocalDecision(weights, this.random())
    const preferredAction: NaturalPetAction = preferred.type === 'walk' ? 'walk' : preferred.action
    if (preferredAction !== this.lastNaturalAction) return preferredAction
    const alternatives: NaturalPetAction[] = (['walk', 'sit', 'stretch', 'groom'] as const)
      .filter((action) => action !== this.lastNaturalAction)
    const adjusted = { ...weights }
    adjusted[preferredAction] = 0
    const second = chooseWeightedLocalDecision(adjusted, this.random())
    if (second.type === 'walk' && adjusted.walk > 0) return 'walk'
    if (second.type === 'action' && adjusted[second.action] > 0) return second.action
    return alternatives[0] ?? null
  }

  private syncDaypart(now: number): void {
    if (!Number.isFinite(now) || now < 0) return
    const next = toPetDaypart(this.getNowHour())
    if (next !== this.daypart) {
      this.daypart = next
      this.lastProposalAction = null
    }
  }

  /** 只读诊断计数（含 pending 摘要，无任何敏感内容），供生命周期/泄漏测试使用。 */
  getDiagnostics(): PetBehaviorDiagnostics {
    const now = this.now()
    this.pruneExpired(now)
    this.syncDaypart(now)
    return {
      active: this.isPolicyActive() && this.routeEligible,
      disposed: this.disposed,
      behaviorPolicyEnabled: this.safeFlag('behaviorPolicy'),
      sourceActivityEnabled: this.safeFlag('activity'),
      sourceBusinessEnabled: this.safeFlag('businessEvents'),
      sourceBusinessRemindersEnabled: this.safeFlag('businessReminders'),
      routeEligible: this.routeEligible,
      subscriptions: this.subscriptionCounts(),
      pending: this.getPendingSummary(),
      pendingCount: this.pending ? 1 : 0,
      naturalSequence: {
        daypart: this.daypart,
        lastProposalAction: this.lastProposalAction,
        lastNaturalAction: this.lastNaturalAction,
        lastProposalAt: this.lastProposalAt,
      },
    }
  }

  /** 安全上下文只读副本（固定槽位，无业务正文/请求 ID/错误文本）。 */
  getContextSnapshot(): PetBehaviorContextSnapshot {
    this.pruneExpired(this.now())
    return {
      page: { ...this.page },
      user: { ...this.user },
      business: {
        lastActionKey: this.business.lastActionKey,
        lastOutcome: this.business.lastOutcome,
        lastOutcomeAt: this.business.lastOutcomeAt,
        lastStatusClass: this.business.lastStatusClass,
        lastErrorCategory: this.business.lastErrorCategory,
        inFlightCount: this.inFlight.size,
      },
      ui: { ...this.ui },
    }
  }

  private isPolicyActive(): boolean {
    if (this.disposed) return false
    return this.safeFlag('behaviorPolicy') && this.safeRuntimeRunning()
  }

  private safeFlag(feature: 'activity' | 'businessEvents' | 'businessReminders' | 'behaviorPolicy'): boolean {
    try {
      return this.flags.getFlag(feature) === true
    } catch {
      return false
    }
  }

  private safeRuntimeRunning(): boolean {
    try {
      return this.getRuntimeState() === 'running'
    } catch {
      return false
    }
  }

  private safeCurrentRoute(): RouteDescriptor {
    try {
      const route = this.getRoute()
      if (route && typeof route.routePath === 'string') {
        return {
          routeName: typeof route.routeName === 'string' ? route.routeName : null,
          routePath: route.routePath,
        }
      }
    } catch {
      // 路由读取异常按未匹配处理
    }
    return { routeName: null, routePath: '/__unmatched__' }
  }

  private isRouteCurrentlyEligible(): boolean {
    return isEligibleLivingPetRoute(this.safeCurrentRoute().routePath)
  }

  private getSourceAvailability(): BehaviorSourceAvailability {
    return {
      activity: this.safeFlag('activity'),
      businessEvents: this.safeFlag('businessEvents'),
      businessReminders: this.safeFlag('businessReminders'),
    }
  }

  private isSourceAuthorizedForProposal(
    proposal: PetBehaviorProposal,
    availability: BehaviorSourceAvailability,
  ): boolean {
    if (proposal.sourceEventType === 'user:returned') return availability.activity === true
    if (proposal.sourceEventType === 'business:ui-signal') return availability.businessEvents === true
    if (proposal.sourceEventType === 'business:action-succeeded') return availability.businessReminders === true
    return false
  }

  private canHandleSourceEvent(source: 'activity' | 'businessEvents'): boolean {
    if (!this.isPolicyActive()) return false
    if (!this.isRouteCurrentlyEligible()) {
      this.sync()
      return false
    }
    if (!this.routeEligible) this.sync()
    if (!this.routeEligible) return false
    if (!this.safeFlag(source)) return false
    if (source === 'businessEvents' && !this.safeFlag('behaviorPolicy')) return false
    return true
  }

  private canHandleLifecycleEvent(): boolean {
    if (!this.isPolicyActive()) return false
    if (!this.isRouteCurrentlyEligible()) {
      this.sync()
      return false
    }
    if (!this.routeEligible) this.sync()
    return this.routeEligible
  }

  private deactivateAll(): void {
    this.routeEligible = false
    this.detachAllSubscriptions()
    this.resetAllState()
  }

  private ensureSubscription(type: SubscribedEventType): void {
    if (this.subscriptions.has(type)) return
    try {
      const handler = this.handlers[type]
      const unsubscribe = this.events.on(type, handler as (payload: unknown) => void)
      this.subscriptions.set(type, unsubscribe)
    } catch {
      // 订阅失败不保留半注册状态
    }
  }

  private detachSubscription(type: SubscribedEventType): void {
    const unsubscribe = this.subscriptions.get(type)
    if (!unsubscribe) return
    this.subscriptions.delete(type)
    try {
      unsubscribe()
    } catch {
      // 取消订阅异常隔离
    }
  }

  private detachSubscriptions(types: readonly SubscribedEventType[]): void {
    for (const type of types) this.detachSubscription(type)
  }

  private detachSubscriptionsExcept(keep: readonly SubscribedEventType[]): void {
    for (const type of Array.from(this.subscriptions.keys())) {
      if (!keep.includes(type)) this.detachSubscription(type)
    }
  }

  private detachAllSubscriptions(): void {
    for (const type of Array.from(this.subscriptions.keys())) {
      this.detachSubscription(type)
    }
  }

  private subscriptionCounts(): PetBehaviorDiagnostics['subscriptions'] {
    const has = (type: SubscribedEventType): number => (this.subscriptions.has(type) ? 1 : 0)
    const route = has('route:changed')
    const page = PAGE_EVENTS.reduce((sum, type) => sum + has(type), 0)
    const user = USER_EVENTS.reduce((sum, type) => sum + has(type), 0)
    const business = BUSINESS_EVENTS.reduce((sum, type) => sum + has(type), 0)
    return {
      route,
      page,
      user,
      business,
      total: this.subscriptions.size,
    }
  }

  private getPendingSummary(): PetBehaviorPendingSummary {
    const proposal = this.pending
    if (!proposal) {
      return {
        present: false,
        action: null,
        reasonCode: null,
        sourceEventType: null,
        createdAt: null,
        expiresAt: null,
      }
    }
    return {
      present: true,
      action: proposal.action,
      reasonCode: proposal.reasonCode,
      sourceEventType: proposal.sourceEventType,
      createdAt: proposal.createdAt,
      expiresAt: proposal.expiresAt,
    }
  }

  private clearPendingIfSource(source: PetBehaviorSourceEventType): void {
    if (this.pending && this.pending.sourceEventType === source) this.pending = null
  }

  private clearPageScopedState(): void {
    this.page = createInitialPageState()
    this.business = createInitialBusinessState()
    this.ui = createInitialUiState()
    this.inFlight.clear()
    this.recentTerminals.clear()
    this.pending = null
  }

  private resetPageState(): void {
    this.page = createInitialPageState()
  }

  private resetUserState(): void {
    this.user = createInitialUserState()
  }

  private resetBusinessState(): void {
    this.business = createInitialBusinessState()
    this.inFlight.clear()
    this.recentTerminals.clear()
  }

  private resetUiState(): void {
    this.ui = createInitialUiState()
  }

  private resetAllState(): void {
    this.resetPageState()
    this.resetUserState()
    this.resetBusinessState()
    this.resetUiState()
    this.pending = null
    this.cooldown = createInitialBehaviorCooldownState()
  }

  private pruneExpired(now: number): void {
    if (!Number.isFinite(now) || now < 0) return
    if (this.pending && isBehaviorProposalExpired(this.pending, now)) this.pending = null

    for (const [requestId, startedAt] of Array.from(this.inFlight.entries())) {
      if (now - startedAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.inFlight) this.inFlight.delete(requestId)
    }
    for (const [requestId, terminalAt] of Array.from(this.recentTerminals.entries())) {
      if (now - terminalAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.terminalDedupe) this.recentTerminals.delete(requestId)
    }

    if (
      this.user.presence === 'active'
      && this.user.lastActivityAt !== null
      && now - this.user.lastActivityAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.userActive
    ) {
      this.resetUserState()
    } else if (this.user.presence === 'returned') {
      if (this.user.returnedAt !== null && now - this.user.returnedAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.returnedMarker) {
        this.user.returnedAt = null
        if (
          this.user.lastActivityAt !== null
          && now - this.user.lastActivityAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.userActive
        ) {
          this.resetUserState()
        } else {
          this.user.presence = 'active'
        }
      }
    } else if (
      this.user.presence === 'idle'
      && this.user.idleSince !== null
      && now - this.user.idleSince >= PET_BEHAVIOR_CONTEXT_TTL_MS.userIdle
    ) {
      this.resetUserState()
    }

    if (
      this.business.lastOutcomeAt !== null
      && now - this.business.lastOutcomeAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.businessOutcome
    ) {
      this.business = createInitialBusinessState()
    }
    if (
      this.ui.aiPanelOpenedAt !== null
      && now - this.ui.aiPanelOpenedAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.aiPanelOpened
    ) {
      this.ui.aiPanelOpenedAt = null
    }
    if (
      this.ui.jobsChangedAt !== null
      && now - this.ui.jobsChangedAt >= PET_BEHAVIOR_CONTEXT_TTL_MS.jobsChanged
    ) {
      this.ui.jobsChangedAt = null
    }
  }

  private considerCandidate(candidate: PetBehaviorCandidate, now: number): void {
    const availability = this.getSourceAvailability()
    const result = evaluateBehaviorProposal({
      candidate,
      availability,
      pending: this.pending,
      cooldown: this.cooldown,
      now,
      nextProposalSequence: this.proposalSequence,
      config: this.config,
    })
    if (!result.accepted) return
    this.pending = result.proposal
    this.cooldown = result.cooldown
    this.proposalSequence = result.nextProposalSequence
  }

  private handleRouteChanged(payload: unknown): void {
    if (!this.isPolicyActive()) return
    const event = normalizeBehaviorEvent('route:changed', payload)
    if (!event || event.kind !== 'route-changed') return
    // 路由模板变化：清除旧页 pending 与页面级业务/UI 上下文（保留全局用户活动上下文与冷却）
    this.clearPageScopedState()
    this.sync()
    if (this.isPolicyActive() && this.routeEligible) {
      const route = this.safeCurrentRoute()
      this.page.routeName = route.routeName
      this.page.routePath = event.routePath
      this.page.pageChangedAt = event.timestamp
    }
  }

  private handlePageActivated(payload: unknown): void {
    if (!this.canHandleLifecycleEvent()) return
    const event = normalizeBehaviorEvent('page:activated', payload)
    if (!event || event.kind !== 'page-activated') return
    const now = this.now()
    this.pruneExpired(now)
    this.page.pageActive = true
    this.page.pageId = event.pageId
    this.page.routePath = event.routePath
    this.page.pageChangedAt = event.timestamp
  }

  private handlePageDeactivated(payload: unknown): void {
    if (!this.canHandleLifecycleEvent()) return
    const event = normalizeBehaviorEvent('page:deactivated', payload)
    if (!event || event.kind !== 'page-deactivated') return
    const now = this.now()
    this.pruneExpired(now)
    // 忽略旧页面迟到 deactivated，避免清除新页面刚建立的状态
    if (this.page.pageId !== null && event.pageId !== this.page.pageId) return
    this.clearPageScopedState()
  }

  private handleUserActivity(payload: unknown): void {
    if (!this.canHandleSourceEvent('activity')) return
    const event = normalizeBehaviorEvent('user:activity', payload)
    if (!event || event.kind !== 'user-activity') return
    const now = this.now()
    this.pruneExpired(now)
    this.user.presence = 'active'
    this.user.lastActivityKind = event.activityKind
    this.user.lastActivityAt = event.timestamp
    this.user.idleSince = null
    this.user.returnedAt = null
  }

  private handleUserIdle(payload: unknown): void {
    if (!this.canHandleSourceEvent('activity')) return
    const event = normalizeBehaviorEvent('user:idle', payload)
    if (!event || event.kind !== 'user-idle') return
    const now = this.now()
    this.pruneExpired(now)
    this.user.presence = 'idle'
    this.user.idleSince = event.timestamp
    this.user.idleMsBucket = toIdleMsBucket(event.idleMs)
    this.user.returnedAt = null
    // 进入空闲即清理待消费关注建议，避免空闲后迟到执行
    this.pending = null
  }

  private handleUserReturned(payload: unknown): void {
    if (!this.canHandleSourceEvent('activity')) return
    const event = normalizeBehaviorEvent('user:returned', payload)
    if (!event || event.kind !== 'user-returned') return
    const now = this.now()
    this.pruneExpired(now)
    this.user.presence = 'returned'
    this.user.lastActivityKind = event.activityKind
    this.user.lastActivityAt = event.timestamp
    this.user.idleSince = null
    this.user.returnedAt = event.timestamp
    this.user.idleMsBucket = toIdleMsBucket(event.idleMs)
    this.considerCandidate(deriveBehaviorCandidate(event) as PetBehaviorCandidate, now)
  }

  private handleUiSignal(payload: unknown): void {
    if (!this.canHandleSourceEvent('businessEvents')) return
    const event = normalizeBehaviorEvent('business:ui-signal', payload)
    if (!event || event.kind !== 'ui-signal') return
    const now = this.now()
    this.pruneExpired(now)
    if (event.signalKey === 'ai-panel-opened') {
      this.ui.aiPanelOpenedAt = event.timestamp
      this.considerCandidate(deriveBehaviorCandidate(event) as PetBehaviorCandidate, now)
    } else {
      this.ui.jobsChangedAt = event.timestamp
    }
  }

  private handleActionStarted(payload: unknown): void {
    if (!this.canHandleSourceEvent('businessEvents')) return
    const event = normalizeBehaviorEvent('business:action-started', payload)
    if (!event || event.kind !== 'action-started') return
    const now = this.now()
    this.pruneExpired(now)
    this.business.lastActionKey = 'job.run'
    if (this.inFlight.has(event.requestId)) return
    if (this.inFlight.size >= MAX_IN_FLIGHT_REQUESTS) {
      const oldest = this.inFlight.keys().next().value
      if (oldest !== undefined) this.inFlight.delete(oldest)
    }
    this.inFlight.set(event.requestId, event.timestamp)
  }

  private handleActionTerminal(payload: unknown, kind: 'succeeded' | 'failed'): void {
    if (!this.canHandleSourceEvent('businessEvents')) return
    const eventType: PetEventType = kind === 'succeeded' ? 'business:action-succeeded' : 'business:action-failed'
    const event = normalizeBehaviorEvent(eventType, payload)
    if (!event || (event.kind !== 'action-succeeded' && event.kind !== 'action-failed')) return
    const now = this.now()
    this.pruneExpired(now)
    if (this.recentTerminals.has(event.requestId)) return
    this.recentTerminals.set(event.requestId, event.timestamp)
    if (this.recentTerminals.size > MAX_RECENT_TERMINALS) {
      const oldest = this.recentTerminals.keys().next().value
      if (oldest !== undefined) this.recentTerminals.delete(oldest)
    }
    this.inFlight.delete(event.requestId)
    this.business.lastActionKey = 'job.run'
    this.business.lastOutcomeAt = event.timestamp
    this.business.lastStatusClass = toStatusClass(event.status)
    if (event.kind === 'action-succeeded') {
      this.business.lastOutcome = 'succeeded'
      this.business.lastErrorCategory = null
    } else {
      this.business.lastOutcome = 'failed'
      this.business.lastErrorCategory = event.errorCategory
    }
    if (event.kind === 'action-succeeded') {
      this.considerCandidate(deriveBehaviorCandidate(event) as PetBehaviorCandidate, now)
    }
  }
}
