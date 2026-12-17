// PetLayerAdapter 工厂：仅包装窄生命周期回调，幂等 pause/resume/dispose；不持有 DOM/ref。
// 仅承担生命周期和必要事件转接；不控制位置、物理、动画或直接修改 PetLayer 内部状态。

import { unregisterPetLayerAdapter } from './registry'
import {
  PET_LAYER_ADAPTER_ID,
  PET_LAYER_ADAPTER_VERSION,
  type PetLayerAdapter,
  type PetLayerAdapterHooks,
  type PetLayerAdapterSnapshot,
  type PetLayerEnabledListener,
} from './types'

export function createPetLayerAdapter(hooks: PetLayerAdapterHooks): PetLayerAdapter {
  let disposed = false
  let paused = false
  const enabledListeners = new Set<PetLayerEnabledListener>()
  let lastBroadcastEnabled = !!hooks.getSnapshot().enabled

  const disposedSnapshot: PetLayerAdapterSnapshot = {
    adapterVersion: PET_LAYER_ADAPTER_VERSION,
    mounted: false,
    hostVisible: false,
    enabled: false,
    pageVisible: false,
  }

  const adapter: PetLayerAdapter = {
    id: PET_LAYER_ADAPTER_ID,

    getSnapshot(): PetLayerAdapterSnapshot {
      if (disposed) return disposedSnapshot
      const snapshot = hooks.getSnapshot()
      return {
        adapterVersion: PET_LAYER_ADAPTER_VERSION,
        mounted: !!snapshot.mounted,
        hostVisible: !!snapshot.hostVisible,
        enabled: !!snapshot.enabled,
        pageVisible: !!snapshot.pageVisible,
      }
    },

    subscribeEnabled(listener: PetLayerEnabledListener): () => void {
      if (typeof listener !== 'function' || disposed) return () => {}
      if (enabledListeners.has(listener)) return () => {}
      enabledListeners.add(listener)
      const current = adapter.getSnapshot().enabled
      lastBroadcastEnabled = current
      try {
        listener(current)
      } catch {
        // 监听器异常隔离，不影响其他订阅者
      }
      return () => {
        enabledListeners.delete(listener)
      }
    },

    notifyEnabledChange(enabled: boolean): void {
      if (disposed) return
      const next = enabled === true
      if (next === lastBroadcastEnabled) return
      lastBroadcastEnabled = next
      for (const listener of Array.from(enabledListeners)) {
        try {
          listener(next)
        } catch {
          // 单个监听器异常不影响其他订阅者
        }
      }
    },

    pause(reason: string): void {
      if (disposed || paused) return
      paused = true
      try {
        hooks.onPause?.(reason)
      } catch {
        // 生命周期转接异常隔离，不影响 Runtime 状态与其他清理
      }
    },

    resume(): void {
      if (disposed || !paused) return
      paused = false
      try {
        hooks.onResume?.()
      } catch {
        // 生命周期转接异常隔离
      }
    },

    dispose(): void {
      if (disposed) return
      disposed = true
      paused = false
      enabledListeners.clear()
      try {
        hooks.onDispose?.()
      } catch {
        // 清理异常不阻止注销
      }
      unregisterPetLayerAdapter(adapter)
    },
  }

  return adapter
}
