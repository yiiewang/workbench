// PetRuntime：Living Pet 最小运行时基础设施（阶段 7.1）。
// 仅负责运行状态与基础设施生命周期协调（事件总线、RouteObserver、PetLayerAdapter 生命周期转接）；
// 不直接控制 DOM、坐标、物理和动画，不直接调用 AI 模型，不替代 PetLayer 职责。

import type { PetEventBus } from '../../platform/events'
import type { PetLayerAdapter } from '../adapter/types'
import type {
  PetRuntimeCapability,
  PetRuntimeDependencies,
  PetRuntimeState,
  PetRouteObserverLifecycle,
} from './types'

// 模块级唯一活跃实例守卫：同一时刻只允许一个已启动的 Runtime（destroy 后释放）。
let activeRuntime: PetRuntime | null = null
let runtimeSequence = 0

export class PetRuntime {
  readonly id: string
  private readonly events: PetEventBus
  private readonly routeObserver?: PetRouteObserverLifecycle
  private readonly getAdapter?: () => PetLayerAdapter | null
  private readonly capabilities: readonly PetRuntimeCapability[]
  private readonly now: () => number
  private state: PetRuntimeState = 'created'
  private startedAt: number | null = null

  constructor(deps: PetRuntimeDependencies) {
    if (!deps || !deps.events) {
      throw new TypeError('PetRuntime requires an events bus')
    }
    this.id = `pet-runtime-${++runtimeSequence}`
    this.events = deps.events
    this.routeObserver = deps.routeObserver
    this.getAdapter = deps.getAdapter
    this.capabilities = deps.capabilities ?? []
    this.now = deps.now ?? (() => Date.now())
  }

  getState(): PetRuntimeState {
    return this.state
  }

  getStartedAt(): number | null {
    return this.startedAt
  }

  /** 幂等启动；同一时刻只允许一个活跃 Runtime 实例。 */
  start(): void {
    if (this.state !== 'created') return
    if (activeRuntime && activeRuntime !== this) {
      throw new Error('PetRuntime is already active; duplicate runtime instances are not allowed')
    }
    activeRuntime = this
    this.state = 'running'
    const timestamp = this.now()
    this.startedAt = timestamp
    try {
      this.routeObserver?.start()
    } catch {
      // 基础设施观察器启动异常不阻止 Runtime 记录运行状态
    }
    this.events.emit('runtime:started', { timestamp })
    this.syncCapabilities()
  }

  /** 在 Runtime running 状态下同步所有可选能力模块；供功能开关变化后调用。 */
  syncCapabilities(): void {
    if (this.state !== 'running') return
    for (const capability of this.capabilities) {
      try {
        capability.sync()
      } catch {
        // 单个能力模块异常不影响 Runtime 与其他模块
      }
    }
  }

  /** 幂等暂停；仅 running -> paused 时通知 adapter.pause 并发布事件。 */
  pause(reason = 'runtime-pause'): void {
    if (this.state !== 'running') return
    this.state = 'paused'
    this.callAdapterPause(reason)
    this.pauseCapabilities()
    this.events.emit('runtime:paused', { timestamp: this.now() })
  }

  /** 幂等恢复；仅 paused -> running 时通知 adapter.resume 并发布事件。 */
  resume(): void {
    if (this.state !== 'paused') return
    this.state = 'running'
    this.callAdapterResume()
    this.events.emit('runtime:resumed', { timestamp: this.now() })
    this.syncCapabilities()
  }

  /**
   * 幂等销毁：停止 RouteObserver、必要时恢复 adapter 生命周期、发布一次 runtime:destroyed，
   * 最后清空事件总线监听器（防止引用/监听器残留）。不销毁 PetLayer/AI 控制器本身。
   */
  destroy(): void {
    if (this.state === 'destroyed') return
    const wasActive = this.state === 'running' || this.state === 'paused'
    const wasPaused = this.state === 'paused'
    this.state = 'destroyed'
    if (activeRuntime === this) activeRuntime = null

    try {
      this.routeObserver?.stop()
    } catch {
      // 停止观察器异常不阻止 Runtime 清理监听器
    }
    if (wasPaused) this.callAdapterResume()
    this.disposeCapabilities()
    if (wasActive) {
      this.events.emit('runtime:destroyed', { timestamp: this.now() })
    }
    this.events.clear()
  }

  private callAdapterPause(reason: string): void {
    try {
      this.getAdapter?.()?.pause(reason)
    } catch {
      // adapter 生命周期异常隔离
    }
  }

  private callAdapterResume(): void {
    try {
      this.getAdapter?.()?.resume()
    } catch {
      // adapter 生命周期异常隔离
    }
  }

  private pauseCapabilities(): void {
    for (const capability of this.capabilities) {
      try {
        capability.pause()
      } catch {
        // 单个能力模块暂停异常隔离
      }
    }
  }

  private disposeCapabilities(): void {
    for (const capability of this.capabilities) {
      try {
        capability.dispose()
      } catch {
        // 单个能力模块销毁异常隔离
      }
    }
  }
}
