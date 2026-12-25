// Living Pet 独立功能开关（阶段 7.2）。
// 与现有 wb-pet-settings 完全隔离：只保存布尔偏好，默认全部关闭，不保存任何敏感内容。
// 读取失败、JSON 损坏、版本不兼容或字段非法时全部回退关闭，不影响核心桌宠与 Runtime。

import { PET_FEATURE_KEYS, type PetFeatureKey } from '../../platform/events/types'

export const PET_FEATURE_STORAGE_KEY = 'wb-pet-feature-flags'
export const PET_FEATURE_FLAGS_VERSION = 1 as const

export type { PetFeatureKey }
export type PetFeatureFlagMap = Record<PetFeatureKey, boolean>

export interface PetFeatureFlagsState {
  readonly version: typeof PET_FEATURE_FLAGS_VERSION
  readonly flags: PetFeatureFlagMap
}

export const DEFAULT_PET_FEATURE_FLAGS: Readonly<PetFeatureFlagsState> = Object.freeze({
  version: PET_FEATURE_FLAGS_VERSION,
  flags: Object.freeze({
    activity: false,
    businessEvents: false,
    behaviorPolicy: false,
    businessReminders: false,
    uiWorldGeometry: false,
    uiWorldMove: false,
    visualPlayfulness: false,
    attention: false,
  }),
})

export interface FeatureFlagsStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

export interface PetFeatureFlagsOptions {
  /** 允许注入存储（测试/非浏览器环境）；缺省使用 localStorage；传 null 表示不持久化。 */
  storage?: FeatureFlagsStorage | null
}

type FeatureChangeListener = (feature: PetFeatureKey, enabled: boolean) => void

function resolveDefaultStorage(): FeatureFlagsStorage | null {
  try {
    if (typeof localStorage === 'undefined') return null
    return localStorage
  } catch {
    return null
  }
}

function createDefaultFlags(): PetFeatureFlagMap {
  return {
    activity: DEFAULT_PET_FEATURE_FLAGS.flags.activity,
    businessEvents: DEFAULT_PET_FEATURE_FLAGS.flags.businessEvents,
    behaviorPolicy: DEFAULT_PET_FEATURE_FLAGS.flags.behaviorPolicy,
    businessReminders: DEFAULT_PET_FEATURE_FLAGS.flags.businessReminders,
    uiWorldGeometry: DEFAULT_PET_FEATURE_FLAGS.flags.uiWorldGeometry,
    uiWorldMove: DEFAULT_PET_FEATURE_FLAGS.flags.uiWorldMove,
    visualPlayfulness: DEFAULT_PET_FEATURE_FLAGS.flags.visualPlayfulness,
    attention: DEFAULT_PET_FEATURE_FLAGS.flags.attention,
  }
}

function isFeatureKey(value: unknown): value is PetFeatureKey {
  return typeof value === 'string' && (PET_FEATURE_KEYS as readonly string[]).includes(value)
}

function isPlainRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export class PetFeatureFlags {
  private readonly storage: FeatureFlagsStorage | null
  private readonly listeners = new Set<FeatureChangeListener>()
  private flags: PetFeatureFlagMap

  constructor(options: PetFeatureFlagsOptions = {}) {
    this.storage = options.storage === undefined ? resolveDefaultStorage() : options.storage
    this.flags = this.readFlags()
  }

  /** 读取当前某个独立开关，默认为 false。 */
  getFlag(feature: PetFeatureKey): boolean {
    return this.flags[feature] === true
  }

  /** 返回当前状态副本，避免调用方修改内部状态。 */
  getState(): PetFeatureFlagsState {
    return {
      version: PET_FEATURE_FLAGS_VERSION,
      flags: { ...this.flags },
    }
  }

  /**
   * 独立修改开关并尽可能持久化。返回是否发生实际变化。
   * 同一值重复设置不产生变化通知；存储写入异常不影响内存状态与调用方。
   */
  setFlag(feature: PetFeatureKey, enabled: boolean): boolean {
    if (!isFeatureKey(feature)) return false
    const next = enabled === true
    if (this.flags[feature] === next) return false
    this.flags[feature] = next
    this.persist()
    const snapshot = Array.from(this.listeners)
    for (const listener of snapshot) {
      try {
        listener(feature, next)
      } catch {
        // 监听器异常隔离：单个订阅异常不影响其他订阅者
      }
    }
    return true
  }

  /** 订阅开关变更，返回幂等取消订阅函数；同一监听器重复订阅只保留一份。 */
  subscribe(listener: FeatureChangeListener): () => void {
    if (typeof listener !== 'function') return () => {}
    if (!this.listeners.has(listener)) this.listeners.add(listener)
    let active = true
    return () => {
      if (!active) return
      active = false
      this.listeners.delete(listener)
    }
  }

  /** 当前订阅者数量（用于生命周期/泄漏测试）。 */
  listenerCount(): number {
    return this.listeners.size
  }

  private readFlags(): PetFeatureFlagMap {
    const defaults = createDefaultFlags()
    if (!this.storage) return defaults
    try {
      const raw = this.storage.getItem(PET_FEATURE_STORAGE_KEY)
      if (!raw) return defaults
      const parsed: unknown = JSON.parse(raw)
      if (!isPlainRecord(parsed)) return defaults
      if (parsed.version !== PET_FEATURE_FLAGS_VERSION) return defaults
      if (!isPlainRecord(parsed.flags)) return defaults
      const storedFlags = parsed.flags
      for (const key of PET_FEATURE_KEYS) {
        defaults[key] = storedFlags[key] === true
      }
      return defaults
    } catch {
      // 读取失败或数据损坏时全部关闭
      return defaults
    }
  }

  private persist(): void {
    if (!this.storage) return
    try {
      const state: PetFeatureFlagsState = {
        version: PET_FEATURE_FLAGS_VERSION,
        flags: { ...this.flags },
      }
      this.storage.setItem(PET_FEATURE_STORAGE_KEY, JSON.stringify(state))
    } catch {
      // 存储写入失败不影响内存状态
    }
  }
}
