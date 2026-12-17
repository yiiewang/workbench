// PetLayerAdapter 模块级注册点：由 PetLayer 在 onMounted 注册、onUnmounted 注销；
// Runtime 仅通过 getPetLayerAdapter() 读取当前适配器，不直接依赖 PetLayer.vue。
// 注册表只保留一个当前适配器，避免重复挂载/残留引用；无 window/DOM 全局状态。

import type { PetLayerAdapter } from './types'

type PetLayerAdapterRegistryListener = (adapter: PetLayerAdapter | null) => void

let currentAdapter: PetLayerAdapter | null = null
const registryListeners = new Set<PetLayerAdapterRegistryListener>()

function notifyRegistryListeners(): void {
  for (const listener of Array.from(registryListeners)) {
    try {
      listener(currentAdapter)
    } catch {
      // 注册变化监听异常隔离
    }
  }
}

/** 注册适配器；同一实例重复注册无操作；替换旧适配器时释放旧适配器。 */
export function registerPetLayerAdapter(adapter: PetLayerAdapter): void {
  if (currentAdapter === adapter) return
  const previous = currentAdapter
  currentAdapter = adapter
  if (previous) {
    try {
      previous.dispose()
    } catch {
      // 生命周期清理异常不影响新适配器注册
    }
  }
  notifyRegistryListeners()
}

/** 注销适配器（仅当当前注册的是该实例；幂等）。 */
export function unregisterPetLayerAdapter(adapter: PetLayerAdapter): void {
  if (currentAdapter !== adapter) return
  currentAdapter = null
  notifyRegistryListeners()
}

export function getPetLayerAdapter(): PetLayerAdapter | null {
  return currentAdapter
}

export function hasPetLayerAdapter(): boolean {
  return currentAdapter !== null
}

/** 订阅当前适配器的注册/注销变化（仅传窄适配器引用或 null）；订阅时立即回调当前值。 */
export function subscribePetLayerAdapter(listener: PetLayerAdapterRegistryListener): () => void {
  if (typeof listener !== 'function') return () => {}
  if (registryListeners.has(listener)) return () => {}
  registryListeners.add(listener)
  try {
    listener(currentAdapter)
  } catch {
    // 初始同步异常隔离
  }
  return () => {
    registryListeners.delete(listener)
  }
}
