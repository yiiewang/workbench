// PetRuntime 最小类型契约（阶段 7.1/7.2）。
// Runtime 只协调基础设施与生命周期，不控制 DOM/坐标/物理/动画，不调用 AI 模型，不负责业务权限。

import type { PetEventBus } from '../../platform/events'
import type { PetLayerAdapter } from '../adapter/types'

export type PetRuntimeState = 'created' | 'running' | 'paused' | 'destroyed'

export interface PetRouteObserverLifecycle {
  start(): void
  stop(): void
}

/** 可选能力模块生命周期（阶段 7.2 起：ActivityObserver/BusinessBridge 等）。 */
export interface PetRuntimeCapability {
  /** 按当前 Runtime 状态、功能开关与路由资格同步挂载/卸载自身监听与计时器；幂等。 */
  sync(): void
  /** Runtime 暂停时释放自身监听、计时器与订阅；幂等。 */
  pause(): void
  /** Runtime 销毁/卸载时彻底清理；幂等。 */
  dispose(): void
}

export interface PetRuntimeDependencies {
  events: PetEventBus
  routeObserver?: PetRouteObserverLifecycle
  getAdapter?: () => PetLayerAdapter | null
  capabilities?: readonly PetRuntimeCapability[]
  now?: () => number
}
