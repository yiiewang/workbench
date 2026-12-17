// 业务事件桥接模块（阶段 7.2）。
// 负责把平台层白名单 API 动作元数据与两个无 detail 的安全 CustomEvent 转为 PetEventBus 事件。
// 不修改原 CustomEvent 派发/监听行为；不 monkeypatch fetch/XHR；不读取/传递正文、headers、query、错误原文。

import type {
  BusinessActionFailedPayload,
  BusinessActionStartedPayload,
  BusinessActionSucceededPayload,
  BusinessUiSignalKey,
  PetEventBus,
  PetEventPayloadMap,
  RouteDescriptor,
} from '../../platform/events'
import {
  registerBusinessActionObserver,
  type BusinessActionObserver,
} from '../../platform/events/business'
import type { PetFeatureFlags } from '../runtime/FeatureFlags'
import type { PetRuntimeState } from '../runtime/types'
import { isEligibleLivingPetRoute } from './routeEligibility'

export interface BusinessBridgeEventTarget {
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

export interface BusinessBridgeOptions {
  readonly events: PetEventBus
  readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  readonly getRoute: () => RouteDescriptor
  readonly getRuntimeState: () => PetRuntimeState
  readonly windowTarget?: BusinessBridgeEventTarget | null
  readonly now?: () => number
}

interface UiListenerBinding {
  readonly type: string
  readonly listener: EventListener
}

const ALLOWED_UI_EVENT_TYPES = ['workbench:ai-open', 'aijobs:changed'] as const

export class BusinessBridge {
  private readonly events: PetEventBus
  private readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  private readonly getRoute: () => RouteDescriptor
  private readonly getRuntimeState: () => PetRuntimeState
  private readonly windowTarget: BusinessBridgeEventTarget | null
  private readonly now: () => number

  private disposed = false
  private routeUnsubscribe: (() => void) | null = null
  private unregisterActionObserver: (() => void) | null = null
  private uiListeners: UiListenerBinding[] = []

  private readonly actionObserver: BusinessActionObserver = {
    onActionStarted: (payload: BusinessActionStartedPayload) => {
      this.emitIfActive('business:action-started', payload)
    },
    onActionSucceeded: (payload: BusinessActionSucceededPayload) => {
      this.emitIfActive('business:action-succeeded', payload)
    },
    onActionFailed: (payload: BusinessActionFailedPayload) => {
      this.emitIfActive('business:action-failed', payload)
    },
  }

  constructor(options: BusinessBridgeOptions) {
    this.events = options.events
    this.flags = options.flags
    this.getRoute = options.getRoute
    this.getRuntimeState = options.getRuntimeState
    this.windowTarget = options.windowTarget !== undefined
      ? options.windowTarget
      : (typeof window !== 'undefined' ? (window as unknown as BusinessBridgeEventTarget) : null)
    this.now = options.now ?? (() => Date.now())
  }

  /** 按功能开关、Runtime 状态与 V1 路由资格同步业务桥钩子；幂等。 */
  sync(): void {
    if (this.disposed) return
    if (!this.isEnabled()) {
      this.detachAll()
      return
    }
    this.ensureRouteSubscription()
    if (!this.isEligibleRoute()) {
      this.detachBusinessHooks()
      return
    }
    this.ensureActionObserver()
    this.ensureUiListeners()
  }

  /** Runtime 暂停时释放全部监听器、观察者注册与路由订阅。 */
  pause(): void {
    if (this.disposed) return
    this.detachAll()
  }

  /** Runtime 销毁/模块关闭时彻底清理；幂等。 */
  dispose(): void {
    if (this.disposed) return
    this.disposed = true
    this.detachAll()
  }

  /** 诊断计数（不含内容），用于生命周期与泄漏测试。 */
  getDiagnostics(): {
    active: boolean
    routeSubscriptions: number
    actionObserverRegistered: boolean
    uiListeners: number
  } {
    return {
      active: this.isActive(),
      routeSubscriptions: this.routeUnsubscribe ? 1 : 0,
      actionObserverRegistered: this.unregisterActionObserver !== null,
      uiListeners: this.uiListeners.length,
    }
  }

  private isEnabled(): boolean {
    return !this.disposed && this.flags.getFlag('businessEvents') && this.getRuntimeState() === 'running'
  }

  private isEligibleRoute(): boolean {
    try {
      return isEligibleLivingPetRoute(this.getRoute().routePath)
    } catch {
      return false
    }
  }

  private isActive(): boolean {
    return this.isEnabled() && this.isEligibleRoute()
  }

  private ensureRouteSubscription(): void {
    if (this.routeUnsubscribe) return
    try {
      this.routeUnsubscribe = this.events.on('route:changed', () => {
        try {
          this.sync()
        } catch {
          // 路由回调异常隔离
        }
      })
    } catch {
      this.routeUnsubscribe = null
    }
  }

  private unsubscribeRoute(): void {
    const unsub = this.routeUnsubscribe
    this.routeUnsubscribe = null
    if (!unsub) return
    try {
      unsub()
    } catch {
      // 取消订阅异常隔离
    }
  }

  private ensureActionObserver(): void {
    if (this.unregisterActionObserver) return
    try {
      this.unregisterActionObserver = registerBusinessActionObserver(this.actionObserver)
    } catch {
      this.unregisterActionObserver = null
    }
  }

  private unregisterAction(): void {
    const unregister = this.unregisterActionObserver
    this.unregisterActionObserver = null
    if (!unregister) return
    try {
      unregister()
    } catch {
      // 注销异常隔离
    }
  }

  private ensureUiListeners(): void {
    if (this.uiListeners.length > 0 || !this.windowTarget) return
    const target = this.windowTarget
    const definitions: Array<{ type: string; signalKey: BusinessUiSignalKey }> = [
      { type: ALLOWED_UI_EVENT_TYPES[0], signalKey: 'ai-panel-opened' },
      { type: ALLOWED_UI_EVENT_TYPES[1], signalKey: 'ai-jobs-changed' },
    ]
    const attached: UiListenerBinding[] = []
    for (const def of definitions) {
      const listener: EventListener = (event) => {
        this.handleUiSignalEvent(event, def.signalKey)
      }
      try {
        target.addEventListener(def.type, listener)
        attached.push({ type: def.type, listener })
      } catch {
        // 单个监听注册失败不中断其他监听注册
      }
    }
    this.uiListeners = attached
  }

  private detachUiListeners(): void {
    const bindings = this.uiListeners
    this.uiListeners = []
    if (!this.windowTarget) return
    const target = this.windowTarget
    for (const binding of bindings) {
      try {
        target.removeEventListener(binding.type, binding.listener)
      } catch {
        // 清理异常隔离
      }
    }
  }

  /**
   * 仅桥接没有 detail 的允许事件；detail 非 null/undefined（含读取异常）一律忽略，
   * 不检查、不记录、不传递 detail 内容。
   */
  private handleUiSignalEvent(event: Event, signalKey: BusinessUiSignalKey): void {
    if (!this.isActive()) return
    let detail: unknown
    try {
      detail = (event as Partial<CustomEvent>).detail
    } catch {
      return
    }
    if (detail !== undefined && detail !== null) return
    this.emitIfActive('business:ui-signal', {
      signalKey,
      timestamp: this.now(),
    })
  }

  private emitIfActive<K extends 'business:action-started' | 'business:action-succeeded' | 'business:action-failed' | 'business:ui-signal'>(
    type: K,
    payload: PetEventPayloadMap[K],
  ): void {
    if (!this.isActive()) return
    try {
      this.events.emit(type, payload)
    } catch {
      // 事件派发异常隔离，不影响业务调用方
    }
  }

  private detachBusinessHooks(): void {
    this.unregisterAction()
    this.detachUiListeners()
  }

  private detachAll(): void {
    this.detachBusinessHooks()
    this.unsubscribeRoute()
  }
}
