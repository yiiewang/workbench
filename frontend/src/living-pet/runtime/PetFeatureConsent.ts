// Living Pet 细粒度感知开关的只读 Consumer / Host Provider 端口（阶段 10.2）。
// 仅暴露细粒度用户开关；PetLayer 不依赖 PetRuntimeHost/FeatureFlags 的具体实现。

import type { PetFeatureKey, PetVisualPlayfulnessIntensity } from '../../platform/events/types'

export type PetFeatureConsentKey = Extract<PetFeatureKey, 'activity' | 'businessEvents' | 'behaviorPolicy' | 'businessReminders' | 'visualPlayfulness' | 'attention'>

export type PetVisualPlayfulnessConsentKey = Extract<PetFeatureKey, 'visualPlayfulness'>

export const PET_FEATURE_CONSENT_KEYS: readonly PetFeatureConsentKey[] = Object.freeze([
  'activity',
  'businessEvents',
  'behaviorPolicy',
  'businessReminders',
  'visualPlayfulness',
  'attention',
])

export const PET_VISUAL_PLAYFULNESS_CONSENT_KEYS: readonly PetVisualPlayfulnessConsentKey[] = Object.freeze(['visualPlayfulness'])

export const PET_VISUAL_PLAYFULNESS_INTENSITIES: readonly PetVisualPlayfulnessIntensity[] = Object.freeze(['low', 'medium', 'high'])

export interface PetFeatureConsentState {
  readonly activity: boolean
  readonly businessEvents: boolean
  readonly behaviorPolicy: boolean
  readonly businessReminders: boolean
  readonly visualPlayfulness: boolean
  readonly attention: boolean
}

export interface PetVisualPlayfulnessState {
  readonly enabled: boolean
  readonly intensity: PetVisualPlayfulnessIntensity
}

export interface PetFeatureConsentProvider {
  getState(): PetFeatureConsentState
  getFlag(feature: PetFeatureConsentKey): boolean
  setFlag(feature: PetFeatureConsentKey, enabled: boolean): boolean
  subscribe(listener: (state: PetFeatureConsentState) => void): () => void
}

export interface PetFeatureConsentProviderOptions {
  readonly getFlag: (feature: PetFeatureConsentKey) => boolean
  readonly setFlag: (feature: PetFeatureConsentKey, enabled: boolean) => boolean
  readonly subscribe: (listener: (feature: PetFeatureKey, enabled: boolean) => void) => () => void
}

export interface PetFeatureConsentPort {
  isAvailable(): boolean
  getState(): PetFeatureConsentState
  setFlag(feature: PetFeatureConsentKey, enabled: boolean): boolean
  subscribe(listener: (state: PetFeatureConsentState) => void): () => void
  dispose(): void
}

export interface PetFeatureConsentRegistration {
  readonly ok: boolean
  unregister(): void
}

const EMPTY_STATE: PetFeatureConsentState = Object.freeze({
  activity: false,
  businessEvents: false,
  behaviorPolicy: false,
  businessReminders: false,
  visualPlayfulness: false,
  attention: false,
})

const EMPTY_VISUAL_STATE: PetVisualPlayfulnessState = Object.freeze({
  enabled: false,
  intensity: 'low' as PetVisualPlayfulnessIntensity,
})

function isConsentKey(value: unknown): value is PetFeatureConsentKey {
  return typeof value === 'string'
    && (PET_FEATURE_CONSENT_KEYS as readonly string[]).includes(value)
}

function normalizeState(state: unknown): PetFeatureConsentState {
  if (!state || typeof state !== 'object') return EMPTY_STATE
  const value = state as Partial<PetFeatureConsentState>
  return Object.freeze({
    activity: value.activity === true,
    businessEvents: value.businessEvents === true,
    behaviorPolicy: value.behaviorPolicy === true,
    businessReminders: value.businessReminders === true,
    visualPlayfulness: value.visualPlayfulness === true,
    attention: value.attention === true,
  })
}

export function isPetVisualPlayfulnessIntensity(value: unknown): value is PetVisualPlayfulnessIntensity {
  return typeof value === 'string' && (PET_VISUAL_PLAYFULNESS_INTENSITIES as readonly string[]).includes(value)
}

export function normalizePetVisualPlayfulnessState(value: unknown): PetVisualPlayfulnessState {
  if (!value || typeof value !== 'object') return EMPTY_VISUAL_STATE
  const state = value as Partial<PetVisualPlayfulnessState>
  return Object.freeze({
    enabled: state.enabled === true,
    intensity: isPetVisualPlayfulnessIntensity(state.intensity) ? state.intensity : 'low',
  })
}

let currentProvider: PetFeatureConsentProvider | null = null
let providerGeneration = 0

export function createPetFeatureConsentProvider(
  options: PetFeatureConsentProviderOptions,
): PetFeatureConsentProvider {
  function readFlag(feature: PetFeatureConsentKey): boolean {
    try {
      return options.getFlag(feature) === true
    } catch {
      return false
    }
  }
  return {
    getState() {
      return Object.freeze({
        activity: readFlag('activity'),
        businessEvents: readFlag('businessEvents'),
        behaviorPolicy: readFlag('behaviorPolicy'),
        businessReminders: readFlag('businessReminders'),
        visualPlayfulness: readFlag('visualPlayfulness'),
        attention: readFlag('attention'),
      })
    },
    getFlag: readFlag,
    setFlag(feature, enabled) {
      if (!isConsentKey(feature)) return false
      try {
        return options.setFlag(feature, enabled === true) === true
      } catch {
        return false
      }
    },
    subscribe(listener) {
      if (typeof listener !== 'function') return () => {}
      try {
        const unsubscribe = options.subscribe((feature) => {
          if (!isConsentKey(feature)) return
          try {
            listener(normalizeState({
              activity: readFlag('activity'),
              businessEvents: readFlag('businessEvents'),
              behaviorPolicy: readFlag('behaviorPolicy'),
              businessReminders: readFlag('businessReminders'),
              visualPlayfulness: readFlag('visualPlayfulness'),
              attention: readFlag('attention'),
            }))
          } catch {
            // 监听器异常隔离
          }
        })
        return typeof unsubscribe === 'function' ? () => {
          try {
            unsubscribe()
          } catch {
            // 取消订阅异常隔离
          }
        } : () => {}
      } catch {
        return () => {}
      }
    },
  }
}

export function registerPetFeatureConsentProvider(
  provider: PetFeatureConsentProvider | null,
): PetFeatureConsentRegistration {
  if (!provider
    || typeof provider.getState !== 'function'
    || typeof provider.setFlag !== 'function'
    || typeof provider.subscribe !== 'function') {
    return { ok: false, unregister: () => {} }
  }
  if (currentProvider === provider) return { ok: true, unregister: () => {} }
  currentProvider = provider
  providerGeneration += 1
  const owner = provider
  const ownerGeneration = providerGeneration
  return {
    ok: true,
    unregister: () => {
      if (currentProvider === owner && providerGeneration === ownerGeneration) {
        currentProvider = null
        providerGeneration += 1
      }
    },
  }
}

export function createPetFeatureConsentConsumer(): PetFeatureConsentPort {
  let disposed = false
  return {
    isAvailable() {
      return !disposed && currentProvider !== null
    },
    getState() {
      if (disposed || !currentProvider) return EMPTY_STATE
      try {
        return normalizeState(currentProvider.getState())
      } catch {
        return EMPTY_STATE
      }
    },
    setFlag(feature, enabled) {
      if (disposed || !currentProvider || !isConsentKey(feature)) return false
      try {
        return currentProvider.setFlag(feature, enabled === true) === true
      } catch {
        return false
      }
    },
    subscribe(listener) {
      if (disposed || !currentProvider || typeof listener !== 'function') return () => {}
      try {
        return currentProvider.subscribe((state) => {
          if (disposed) return
          try {
            listener(normalizeState(state))
          } catch {
            // 监听器异常隔离
          }
        })
      } catch {
        return () => {}
      }
    },
    dispose() {
      disposed = true
    },
  }
}
