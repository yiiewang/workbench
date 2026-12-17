// PetLayerAdapter 窄接口（阶段 7.1）：隔离 PetLayer.vue 与未来 Runtime。
// Runtime 只能看到生命周期与少量非敏感只读状态；不得访问 PetLayer 内部 ref、坐标、物理或 AI 控制器。
// PetLayer 对位置、物理、交互和行为执行保持最终控制权。

export const PET_LAYER_ADAPTER_ID = 'pet-layer' as const
export const PET_LAYER_ADAPTER_VERSION = 1 as const

/** 只读生命周期快照：仅生命周期/可见性布尔字段，不含坐标、敏感业务或 AI 内部状态。 */
export interface PetLayerAdapterSnapshot {
  readonly adapterVersion: typeof PET_LAYER_ADAPTER_VERSION
  readonly mounted: boolean
  readonly hostVisible: boolean
  readonly enabled: boolean
  readonly pageVisible: boolean
}

/** PetLayer 在 setup 内提供的窄回调集合；不暴露 ref/组件内部变量。 */
export interface PetLayerAdapterHooks {
  getSnapshot(): {
    mounted: boolean
    hostVisible: boolean
    enabled: boolean
    pageVisible: boolean
  }
  /** Runtime pause 时的生命周期转接（PetLayer 可将其映射到既有 AI suspend 等，不涉及物理/位置）。 */
  onPause?(reason: string): void
  /** Runtime resume 时的生命周期转接。 */
  onResume?(): void
  onDispose?(): void
}

export type PetLayerEnabledListener = (enabled: boolean) => void

export interface PetLayerAdapter {
  readonly id: string
  getSnapshot(): PetLayerAdapterSnapshot
  /** 订阅桌宠启用状态（仅布尔）；订阅时立即回调当前值，返回幂等取消函数，同一监听器不重复注册。 */
  subscribeEnabled(listener: PetLayerEnabledListener): () => void
  /** 由 PetLayer 在 settings.enabled 变化时通知；仅传递布尔值，不触发 Runtime/AI/物理。 */
  notifyEnabledChange(enabled: boolean): void
  /** 幂等：重复 pause 不重复调用 hook。 */
  pause(reason: string): void
  /** 幂等：仅在已 pause 时调用 hook；重复 resume 无副作用。 */
  resume(): void
  /** 幂等：注销注册并释放 hook 引用，不销毁 PetLayer/AI 控制器本身。 */
  dispose(): void
}
