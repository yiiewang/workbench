// 用户活动/空闲观察器（阶段 7.2）。
// 三状态：inactive / active / idle；默认空闲阈值 60s，活动事件节流 5s。
// 仅使用最少离散 passive 监听，不读取键值、输入框内容、鼠标坐标、目标 DOM、页面文本；
// 不监听 pointermove/mousemove/keyup/keypress；不轮询、不使用 rAF；单实例至多一个一次性 idle 计时器。

import type { PetEventBus, PetEventPayloadMap, RouteDescriptor, UserActivityKind } from '../../platform/events'
import type { PetLayerAdapterSnapshot } from '../adapter/types'
import type { PetFeatureFlags } from '../runtime/FeatureFlags'
import type { PetRuntimeState } from '../runtime/types'
import { isLivingPetRouteEligible } from './routeEligibility'

export type ActivityState = 'inactive' | 'active' | 'idle'

export interface ActivityConfig {
  /** 连续无有效活动进入 idle 的阈值（默认 60000ms）。 */
  readonly idleAfterMs: number
  /** active 状态下 user:activity 事件节流间隔（默认 5000ms）。 */
  readonly activityEmitIntervalMs: number
}

export const DEFAULT_ACTIVITY_CONFIG: ActivityConfig = Object.freeze({
  idleAfterMs: 60_000,
  activityEmitIntervalMs: 5_000,
})

export interface ActivityEventTarget {
  addEventListener(
    type: string,
    listener: EventListener,
    options?: boolean | AddEventListenerOptions,
  ): void
  removeEventListener(
    type: string,
    listener: EventListener,
    options?: boolean | EventListenerOptions,
  ): void
}

export interface ActivityDocumentTarget extends ActivityEventTarget {
  readonly visibilityState: DocumentVisibilityState
}

export interface ActivityTimerScheduler {
  setTimeout(handler: () => void, delayMs: number): unknown
  clearTimeout(handle: unknown): void
}

export interface ActivityObserverOptions {
  readonly events: PetEventBus
  readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  readonly getRoute: () => RouteDescriptor
  readonly getRuntimeState: () => PetRuntimeState
  readonly getAdapterSnapshot?: () => PetLayerAdapterSnapshot | null
  readonly config?: Partial<ActivityConfig>
  readonly now?: () => number
  readonly windowTarget?: ActivityEventTarget | null
  readonly documentTarget?: ActivityDocumentTarget | null
  readonly timer?: ActivityTimerScheduler
}

interface AttachedListener {
  readonly target: ActivityEventTarget
  readonly type: string
  readonly listener: EventListener
  readonly options: AddEventListenerOptions
}

const DEFAULT_TIMER: ActivityTimerScheduler = {
  setTimeout: (handler, delayMs) => setTimeout(handler, delayMs),
  clearTimeout: (handle) => clearTimeout(handle as ReturnType<typeof setTimeout>),
}

function normalizeConfig(partial?: Partial<ActivityConfig>): ActivityConfig {
  const idleAfter = partial?.idleAfterMs
  const emitInterval = partial?.activityEmitIntervalMs
  return {
    idleAfterMs: typeof idleAfter === 'number' && Number.isFinite(idleAfter) && idleAfter > 0
      ? idleAfter
      : DEFAULT_ACTIVITY_CONFIG.idleAfterMs,
    activityEmitIntervalMs: typeof emitInterval === 'number' && Number.isFinite(emitInterval) && emitInterval > 0
      ? emitInterval
      : DEFAULT_ACTIVITY_CONFIG.activityEmitIntervalMs,
  }
}

export class ActivityObserver {
  private readonly events: PetEventBus
  private readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  private readonly getRoute: () => RouteDescriptor
  private readonly getRuntimeState: () => PetRuntimeState
  private readonly getAdapterSnapshot?: () => PetLayerAdapterSnapshot | null
  private readonly config: ActivityConfig
  private readonly now: () => number
  private readonly windowTarget: ActivityEventTarget | null
  private readonly documentTarget: ActivityDocumentTarget | null
  private readonly timer: ActivityTimerScheduler

  private state: ActivityState = 'inactive'
  private disposed = false
  private inputListeners: AttachedListener[] = []
  private visibilityListener: AttachedListener | null = null
  private routeUnsubs: Array<() => void> = []
  private timerHandle: unknown = null
  private lastActivityAt: number | null = null
  private idleSince: number | null = null
  private lastEmitAt: number | null = null
  private wasHidden = false
  private wasIdleBeforeHidden = false

  constructor(options: ActivityObserverOptions) {
    this.events = options.events
    this.flags = options.flags
    this.getRoute = options.getRoute
    this.getRuntimeState = options.getRuntimeState
    this.getAdapterSnapshot = options.getAdapterSnapshot
    this.config = normalizeConfig(options.config)
    this.now = options.now ?? (() => Date.now())
    this.windowTarget = options.windowTarget !== undefined
      ? options.windowTarget
      : (typeof window !== 'undefined' ? (window as unknown as ActivityEventTarget) : null)
    this.documentTarget = options.documentTarget !== undefined
      ? options.documentTarget
      : (typeof document !== 'undefined' ? (document as unknown as ActivityDocumentTarget) : null)
    this.timer = options.timer ?? DEFAULT_TIMER
  }

  getState(): ActivityState {
    return this.state
  }

  getConfig(): ActivityConfig {
    return { ...this.config }
  }

  /** 返回监听器/计时器诊断计数（仅计数，不含任何内容），用于生命周期与泄漏测试。 */
  getDiagnostics(): {
    state: ActivityState
    inputListeners: number
    visibilityListener: number
    routeSubscriptions: number
    timerActive: boolean
  } {
    return {
      state: this.state,
      inputListeners: this.inputListeners.length,
      visibilityListener: this.visibilityListener ? 1 : 0,
      routeSubscriptions: this.routeUnsubs.length,
      timerActive: this.timerHandle !== null,
    }
  }

  /**
   * 按当前 Runtime 状态、功能开关、路由资格与文档可见性同步观察器。
   * 幂等；由 PetRuntime 生命周期与路由/开关变更驱动，不包含轮询逻辑。
   */
  sync(): void {
    if (this.disposed) return
    const enabled = this.isFeatureActive()
    if (!enabled) {
      this.detachAll()
      this.state = 'inactive'
      this.clearContext()
      return
    }

    this.ensureRouteSubscriptions()
    const eligible = this.isRouteEligibleNow()
    if (!eligible) {
      this.detachDomListeners()
      this.clearIdleTimer()
      this.state = 'inactive'
      this.clearContext()
      return
    }

    const visible = this.isDocumentVisible()
    if (!visible) {
      if (this.state !== 'inactive') {
        this.wasIdleBeforeHidden = this.state === 'idle'
      }
      this.wasHidden = true
      this.detachInputListeners()
      this.clearIdleTimer()
      this.ensureVisibilityListener()
      this.state = 'inactive'
      return
    }

    if (this.state === 'inactive') {
      const now = this.now()
      const wasHidden = this.wasHidden
      const previouslyIdle = this.wasIdleBeforeHidden
      const previousActivityAt = this.lastActivityAt
      const previousIdleSince = this.idleSince
      this.wasHidden = false
      this.wasIdleBeforeHidden = false
      this.state = 'active'
      this.idleSince = null
      this.lastActivityAt = now
      this.lastEmitAt = now
      if (wasHidden) {
        const shouldReturn = previouslyIdle
          || (previousActivityAt !== null && now - previousActivityAt >= this.config.idleAfterMs)
        const base = shouldReturn && previousIdleSince !== null ? previousIdleSince : previousActivityAt
        const awayMs = base === null ? 0 : Math.max(0, now - base)
        if (shouldReturn) {
          this.emitReturned('visibility', awayMs, now)
        } else {
          this.emitActivity('visibility', now)
        }
      } else {
        this.emitActivity('page', now)
      }
      this.ensureInputListeners()
      this.ensureVisibilityListener()
      this.scheduleIdleTimer(now)
      return
    }

    // 已处于 active/idle 且仍合格可见：只补齐监听，不重复发事件
    this.ensureInputListeners()
    this.ensureVisibilityListener()
    if (this.state === 'active' && this.timerHandle === null && this.lastActivityAt !== null) {
      this.scheduleIdleTimer(this.now())
    }
  }

  /** Runtime 暂停时释放全部监听、计时器与订阅，保留功能开关值。 */
  pause(): void {
    if (this.disposed) return
    this.detachAll()
    this.state = 'inactive'
    this.clearContext()
  }

  /** Runtime 销毁/模块关闭时彻底清理；幂等且之后不再响应同步。 */
  dispose(): void {
    if (this.disposed) return
    this.disposed = true
    this.detachAll()
    this.state = 'inactive'
    this.clearContext()
  }

  private isFeatureActive(): boolean {
    if (this.disposed) return false
    return this.flags.getFlag('activity') && this.getRuntimeState() === 'running'
  }

  private isDocumentVisible(): boolean {
    return this.documentTarget !== null && this.documentTarget.visibilityState === 'visible'
  }

  private isRouteEligibleNow(): boolean {
    try {
      const snapshot = this.getAdapterSnapshot ? this.getAdapterSnapshot() : null
      return isLivingPetRouteEligible(this.getRoute(), snapshot)
    } catch {
      return false
    }
  }

  private ensureRouteSubscriptions(): void {
    if (this.routeUnsubs.length > 0) return
    const subscribe = (type: 'route:changed' | 'page:activated' | 'page:deactivated') => {
      return this.events.on(type, () => {
        this.handleLifecycleSignal()
      })
    }
    try {
      this.routeUnsubs = [
        subscribe('route:changed'),
        subscribe('page:activated'),
        subscribe('page:deactivated'),
      ]
    } catch {
      // 订阅失败时释放已创建订阅，下一次 sync 重试
      this.unsubscribeRoutes()
    }
  }

  private unsubscribeRoutes(): void {
    const unsubs = this.routeUnsubs
    this.routeUnsubs = []
    for (const unsub of unsubs) {
      try {
        unsub()
      } catch {
        // 取消订阅失败不影响清理其他订阅
      }
    }
  }

  private handleLifecycleSignal(): void {
    try {
      this.sync()
    } catch {
      // 生命周期回调异常隔离，不影响事件总线其他监听器
    }
  }

  private handleVisibilityChange(): void {
    this.handleLifecycleSignal()
  }

  private ensureVisibilityListener(): void {
    if (this.visibilityListener || !this.documentTarget) return
    const listener: EventListener = () => {
      this.handleVisibilityChange()
    }
    const options: AddEventListenerOptions = { passive: true }
    try {
      this.documentTarget.addEventListener('visibilitychange', listener, options)
      this.visibilityListener = {
        target: this.documentTarget,
        type: 'visibilitychange',
        listener,
        options,
      }
    } catch {
      // 目标不可用时不保留半注册状态
      try {
        this.documentTarget.removeEventListener('visibilitychange', listener, options)
      } catch {
        // 忽略
      }
    }
  }

  private detachVisibilityListener(): void {
    const binding = this.visibilityListener
    if (!binding) return
    this.visibilityListener = null
    try {
      binding.target.removeEventListener(binding.type, binding.listener, binding.options)
    } catch {
      // 清理异常隔离
    }
  }

  private ensureInputListeners(): void {
    if (this.inputListeners.length > 0 || !this.windowTarget || !this.documentTarget) return
    const definitions: Array<{
      target: ActivityEventTarget
      type: string
      kind: UserActivityKind
      options: AddEventListenerOptions
    }> = [
      { target: this.windowTarget, type: 'pointerdown', kind: 'pointer', options: { passive: true, capture: true } },
      { target: this.windowTarget, type: 'keydown', kind: 'key', options: { passive: true } },
      { target: this.windowTarget, type: 'wheel', kind: 'wheel', options: { passive: true } },
      { target: this.documentTarget, type: 'scroll', kind: 'scroll', options: { passive: true, capture: true } },
      { target: this.windowTarget, type: 'touchstart', kind: 'touch', options: { passive: true } },
      { target: this.windowTarget, type: 'focusin', kind: 'focus', options: { passive: true } },
    ]
    const attached: AttachedListener[] = []
    for (const def of definitions) {
      // 回调忽略事件对象，不读取 key/code/target/clientX/clientY/touches 等任何字段
      const listener: EventListener = () => {
        this.handleActivity(def.kind)
      }
      try {
        def.target.addEventListener(def.type, listener, def.options)
        attached.push({ target: def.target, type: def.type, listener, options: def.options })
      } catch {
        // 单事件注册失败时跳过，不中断其他事件注册
      }
    }
    this.inputListeners = attached
  }

  private detachInputListeners(): void {
    const bindings = this.inputListeners
    this.inputListeners = []
    for (const binding of bindings) {
      try {
        binding.target.removeEventListener(binding.type, binding.listener, binding.options)
      } catch {
        // 清理异常隔离
      }
    }
  }

  private detachDomListeners(): void {
    this.detachInputListeners()
    this.detachVisibilityListener()
  }

  private detachAll(): void {
    this.detachDomListeners()
    this.clearIdleTimer()
    this.unsubscribeRoutes()
  }

  private clearContext(): void {
    this.lastActivityAt = null
    this.idleSince = null
    this.lastEmitAt = null
    this.wasHidden = false
    this.wasIdleBeforeHidden = false
  }

  private handleActivity(kind: UserActivityKind): void {
    if (this.disposed) return
    const now = this.now()
    if (this.state === 'active') {
      this.lastActivityAt = now
      if (this.lastEmitAt === null || now - this.lastEmitAt >= this.config.activityEmitIntervalMs) {
        this.lastEmitAt = now
        this.emitActivity(kind, now)
      }
      if (this.timerHandle === null) this.scheduleIdleTimer(now)
      return
    }
    if (this.state === 'idle') {
      const base = this.idleSince ?? this.lastActivityAt ?? now
      const idleMs = Math.max(0, now - base)
      this.state = 'active'
      this.idleSince = null
      this.lastActivityAt = now
      this.lastEmitAt = now
      this.emitReturned(kind, idleMs, now)
      this.scheduleIdleTimer(now)
    }
  }

  private handleIdleTimer(): void {
    this.timerHandle = null
    if (this.disposed || this.state !== 'active') return
    if (!this.isFeatureActive() || !this.isRouteEligibleNow() || !this.isDocumentVisible()) {
      return
    }
    const now = this.now()
    const last = this.lastActivityAt
    if (last === null) return
    const elapsed = Math.max(0, now - last)
    if (elapsed >= this.config.idleAfterMs) {
      this.state = 'idle'
      this.idleSince = now
      this.emit('user:idle', { idleMs: elapsed, timestamp: now })
      return
    }
    // 达标前有活动：按最近活动时间补一个单次计时器，不轮询
    this.scheduleIdleTimer(now)
  }

  private scheduleIdleTimer(now: number): void {
    if (this.disposed) return
    const last = this.lastActivityAt ?? now
    const delay = Math.max(0, last + this.config.idleAfterMs - now)
    this.clearIdleTimer()
    try {
      this.timerHandle = this.timer.setTimeout(() => {
        this.handleIdleTimer()
      }, delay)
    } catch {
      this.timerHandle = null
    }
  }

  private clearIdleTimer(): void {
    const handle = this.timerHandle
    if (handle === null) return
    this.timerHandle = null
    try {
      this.timer.clearTimeout(handle)
    } catch {
      // 清理异常隔离
    }
  }

  private emitActivity(activityKind: UserActivityKind, timestamp: number): void {
    this.emit('user:activity', { activityKind, timestamp })
  }

  private emitReturned(activityKind: UserActivityKind, idleMs: number, timestamp: number): void {
    this.emit('user:returned', { activityKind, idleMs: Math.max(0, Math.round(idleMs)), timestamp })
  }

  private emit<K extends 'user:activity' | 'user:idle' | 'user:returned'>(
    type: K,
    payload: PetEventPayloadMap[K],
  ): void {
    try {
      this.events.emit(type, payload)
    } catch {
      // 事件派发异常隔离
    }
  }
}
