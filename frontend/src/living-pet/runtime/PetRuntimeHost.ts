// Runtime Host 单例（阶段 7.1/7.2/7.3/8.2）：App 根组件通过 ensurePetRuntimeHost 获取唯一 Runtime 实例。
// 统一管理 PetEventBus、RouteObserver、FeatureFlags、ActivityObserver、BusinessBridge、
// PetBehaviorCoordinator、UIWorldObserver 的生命周期；防止重复挂载、KeepAlive 激活或快速路由切换时重复创建 Runtime/监听器。

import type { Router } from 'vue-router'
import { PetEventBus } from '../../platform/events'
import { getPetLayerAdapter, subscribePetLayerAdapter } from '../adapter/registry'
import type { PetLayerAdapter } from '../adapter/types'
import { ActivityObserver } from '../awareness/ActivityObserver'
import { BusinessBridge } from '../awareness/BusinessBridge'
import { RouteObserver } from '../awareness/RouteObserver'
import {
  PetBehaviorCoordinator,
  registerPetBehaviorProposalProvider,
} from '../behavior/PetBehaviorCoordinator'
import { UIWorldObserver } from '../world/UIWorldObserver'
import {
  UIWORLD_MAX_SNAPSHOT_AGE_MS,
  UIWORLD_SUGGESTION_TTL_MS,
  createUIWorldFeatureConsentProvider,
  createUIWorldMoveSuggestionProvider,
  registerUIWorldFeatureConsentProvider,
  registerUIWorldMoveSuggestionProvider,
  type UIWorldHostRefreshTicket,
  type UIWorldMoveRefreshOutcome,
} from '../world/UIWorldMoveSuggestion'
import { PetFeatureFlags } from './FeatureFlags'
import { DEFAULT_PET_PERSONALITY } from '../../pet2d/ai/PetPersonality'
import {
  createPetFeatureConsentProvider,
  registerPetFeatureConsentProvider,
} from './PetFeatureConsent'
import { PetRuntime } from './PetRuntime'

export interface PetRuntimeHost {
  readonly runtime: PetRuntime
  readonly events: PetEventBus
  readonly routeObserver: RouteObserver
  readonly features: PetFeatureFlags
  readonly activity: ActivityObserver
  readonly business: BusinessBridge
  readonly behavior: PetBehaviorCoordinator
  readonly world: UIWorldObserver
}

let currentHost: PetRuntimeHost | null = null
let hostGenerationSequence = 0
const hostFeatureCleanups = new WeakMap<PetRuntimeHost, () => void>()
const hostBehaviorProviderCleanups = new WeakMap<PetRuntimeHost, () => void>()
const hostPetStateCleanups = new WeakMap<PetRuntimeHost, () => void>()
const hostWorldMoveCleanups = new WeakMap<PetRuntimeHost, () => void>()
const hostFeatureConsentCleanups = new WeakMap<PetRuntimeHost, () => void>()

function disposeHostFeatureConsent(host: PetRuntimeHost): void {
  const cleanup = hostFeatureConsentCleanups.get(host)
  if (!cleanup) return
  hostFeatureConsentCleanups.delete(host)
  try {
    cleanup()
  } catch {
    // 感知开关 Provider 注销异常隔离
  }
}

function disposeHostWorldMoveResources(host: PetRuntimeHost): void {
  const cleanup = hostWorldMoveCleanups.get(host)
  if (!cleanup) return
  hostWorldMoveCleanups.delete(host)
  try {
    cleanup()
  } catch {
    // 世界移动 Provider/Consent 注销异常隔离
  }
}

function disposeHostPetStateSubscription(host: PetRuntimeHost): void {
  const cleanup = hostPetStateCleanups.get(host)
  if (!cleanup) return
  hostPetStateCleanups.delete(host)
  try {
    cleanup()
  } catch {
    // 取消桌宠状态订阅异常不影响 Host 释放
  }
}

function disposeHostFeatureSubscription(host: PetRuntimeHost): void {
  const cleanup = hostFeatureCleanups.get(host)
  if (!cleanup) return
  hostFeatureCleanups.delete(host)
  try {
    cleanup()
  } catch {
    // 取消功能开关订阅异常不影响 Host 释放
  }
}

function disposeHostBehaviorProvider(host: PetRuntimeHost): void {
  const cleanup = hostBehaviorProviderCleanups.get(host)
  if (!cleanup) return
  hostBehaviorProviderCleanups.delete(host)
  try {
    cleanup()
  } catch {
    // 取消行为建议 provider 注册异常不影响 Host 释放
  }
}

/** 获取或创建当前唯一 Runtime Host；若现有实例已销毁则创建新实例。 */
export function ensurePetRuntimeHost(router: Router): PetRuntimeHost {
  if (currentHost && currentHost.runtime.getState() !== 'destroyed') {
    return currentHost
  }
  if (currentHost) {
    disposeHostWorldMoveResources(currentHost)
    disposeHostFeatureConsent(currentHost)
    disposeHostFeatureSubscription(currentHost)
    disposeHostBehaviorProvider(currentHost)
    disposeHostPetStateSubscription(currentHost)
    currentHost = null
  }
  const events = new PetEventBus()
  const features = new PetFeatureFlags()
  const routeObserver = new RouteObserver({ router, events })
  let runtime: PetRuntime
  const getRoute = () => routeObserver.getCurrentRoute()
  const getRuntimeState = () => runtime.getState()
  const getAdapterSnapshot = () => getPetLayerAdapter()?.getSnapshot() ?? null
  const getPetEnabled = () => {
    try {
      return getPetLayerAdapter()?.getSnapshot().enabled === true
    } catch {
      return false
    }
  }
  const behavior = new PetBehaviorCoordinator({
    events,
    flags: features,
    getRoute,
    getRuntimeState,
    traits: DEFAULT_PET_PERSONALITY.traits,
  })
  const activity = new ActivityObserver({
    events,
    flags: features,
    getRoute,
    getRuntimeState,
    getAdapterSnapshot,
  })
  const business = new BusinessBridge({
    events,
    flags: features,
    getRoute,
    getRuntimeState,
  })
  const world = new UIWorldObserver({
    events,
    flags: features,
    getRoute,
    getRuntimeState,
    getPetEnabled,
  })
  const hostGeneration = ++hostGenerationSequence
  let hostRef: PetRuntimeHost | null = null
  let runtimeRef: PetRuntime | null = null
  let proxyDisposed = false
  const pendingProxyTickets = new Set<{
    readonly requestId: number
    readonly resolve: (outcome: UIWorldMoveRefreshOutcome) => void
    settled: boolean
  }>()
  const settleProxyTicket = (
    ticket: { readonly requestId: number; readonly resolve: (outcome: UIWorldMoveRefreshOutcome) => void; settled: boolean },
    outcome: UIWorldMoveRefreshOutcome,
  ): void => {
    if (ticket.settled) return
    ticket.settled = true
    pendingProxyTickets.delete(ticket)
    try {
      ticket.resolve(outcome)
    } catch {
      // Host Proxy 票据 resolver 异常隔离
    }
  }
  const mapObserverRefreshOutcome = (
    raw: unknown,
    fallbackRequestId: number,
  ): UIWorldMoveRefreshOutcome => {
    if (!raw || typeof raw !== 'object') {
      return { status: 'failed', requestId: fallbackRequestId, reason: 'error' }
    }
    const item = raw as Record<string, unknown>
    const requestId = typeof item.requestId === 'number' && Number.isFinite(item.requestId)
      ? item.requestId
      : fallbackRequestId
    if (item.status === 'refreshed') {
      return { status: 'refreshed', requestId }
    }
    if (item.status === 'failed') {
      const reason = item.reason
      if (reason === 'inactive' || reason === 'hidden' || reason === 'route-disabled'
        || reason === 'no-layout' || reason === 'error') {
        return { status: 'failed', requestId, reason }
      }
      return { status: 'failed', requestId, reason: 'error' }
    }
    if (item.status === 'cancelled') {
      const reason = item.reason
      if (reason === 'teardown' || reason === 'page-change' || reason === 'hidden' || reason === 'disposed') {
        return { status: 'cancelled', requestId, reason }
      }
      return { status: 'cancelled', requestId, reason: 'teardown' }
    }
    return { status: 'failed', requestId, reason: 'error' }
  }
  const worldRefreshProxy = {
    requestRefresh(): UIWorldHostRefreshTicket {
      if (proxyDisposed || hostGeneration !== hostGenerationSequence || !hostRef || currentHost !== hostRef) {
        return { accepted: false, reason: 'disposed' }
      }
      if (runtimeRef && runtimeRef.getState() === 'destroyed') {
        return { accepted: false, reason: 'disposed' }
      }
      let observerTicket: ReturnType<UIWorldObserver['requestRefresh']>
      try {
        observerTicket = world.requestRefresh()
      } catch {
        return { accepted: false, reason: 'inactive' }
      }
      if (!observerTicket.accepted) {
        return { accepted: false, reason: observerTicket.reason }
      }
      let resolveFn!: (outcome: UIWorldMoveRefreshOutcome) => void
      const completion = new Promise<UIWorldMoveRefreshOutcome>((resolve) => {
        resolveFn = resolve
      })
      const ticket = {
        requestId: observerTicket.requestId,
        resolve: resolveFn,
        settled: false,
      }
      pendingProxyTickets.add(ticket)
      try {
        Promise.resolve(observerTicket.completion).then(
          (raw) => {
            if (ticket.settled) return
            settleProxyTicket(ticket, mapObserverRefreshOutcome(raw, ticket.requestId))
          },
          () => {
            if (!ticket.settled) {
              settleProxyTicket(ticket, {
                status: 'failed',
                requestId: ticket.requestId,
                reason: 'error',
              })
            }
          },
        )
      } catch {
        settleProxyTicket(ticket, {
          status: 'failed',
          requestId: ticket.requestId,
          reason: 'error',
        })
      }
      return {
        accepted: true,
        coalesced: observerTicket.coalesced,
        requestId: observerTicket.requestId,
        completion,
      }
    },
    dispose(): void {
      if (proxyDisposed) return
      proxyDisposed = true
      for (const ticket of Array.from(pendingProxyTickets)) {
        settleProxyTicket(ticket, {
          status: 'cancelled',
          requestId: ticket.requestId,
          reason: 'host-disposed',
        })
      }
      pendingProxyTickets.clear()
    },
  }
  const worldMoveProvider = createUIWorldMoveSuggestionProvider({
    getSnapshot: () => world.getSnapshot(),
    isSourceEnabled: () => {
      try {
        return features.getFlag('uiWorldGeometry') === true && features.getFlag('uiWorldMove') === true
      } catch {
        return false
      }
    },
    maxSnapshotAgeMs: UIWORLD_MAX_SNAPSHOT_AGE_MS,
    suggestionTtlMs: UIWORLD_SUGGESTION_TTL_MS,
    requestSnapshotRefresh: () => worldRefreshProxy.requestRefresh(),
  })
  const worldFeatureConsentProvider = createUIWorldFeatureConsentProvider({
    getGeometryEnabled: () => features.getFlag('uiWorldGeometry'),
    setGeometryEnabled: (enabled) => features.setFlag('uiWorldGeometry', enabled),
    getMoveEnabled: () => features.getFlag('uiWorldMove'),
    setMoveEnabled: (enabled) => features.setFlag('uiWorldMove', enabled),
    subscribe: (listener) => features.subscribe((feature) => {
      if (feature === 'uiWorldGeometry' || feature === 'uiWorldMove') {
        listener({
          geometryEnabled: features.getFlag('uiWorldGeometry'),
          moveEnabled: features.getFlag('uiWorldMove'),
        })
      }
    }),
  })
  const featureConsentProvider = createPetFeatureConsentProvider({
    getFlag: (feature) => features.getFlag(feature),
    setFlag: (feature, enabled) => features.setFlag(feature, enabled),
    subscribe: (listener) => features.subscribe(listener),
  })
  runtime = new PetRuntime({
    events,
    routeObserver,
    getAdapter: () => getPetLayerAdapter(),
    capabilities: [behavior, activity, business, world],
  })
  runtimeRef = runtime
  const host: PetRuntimeHost = {
    runtime,
    events,
    routeObserver,
    features,
    activity,
    business,
    behavior,
    world,
  }
  hostRef = host
  const unsubscribeFeatures = features.subscribe((feature, enabled) => {
    if (runtime.getState() === 'destroyed') return
    events.emit('runtime:feature-changed', {
      feature,
      enabled,
      timestamp: Date.now(),
    })
    runtime.syncCapabilities()
  })
  hostFeatureCleanups.set(host, unsubscribeFeatures)
  const unregisterBehaviorProvider = registerPetBehaviorProposalProvider(behavior)
  hostBehaviorProviderCleanups.set(host, unregisterBehaviorProvider)
  const moveProviderRegistration = registerUIWorldMoveSuggestionProvider(worldMoveProvider)
  const featureConsentRegistration = registerUIWorldFeatureConsentProvider(worldFeatureConsentProvider)
  const petFeatureConsentRegistration = registerPetFeatureConsentProvider(featureConsentProvider)
  hostFeatureConsentCleanups.set(host, () => {
    try {
      petFeatureConsentRegistration.unregister()
    } catch {
      // 细粒度开关 Provider 注销异常隔离
    }
  })
  hostWorldMoveCleanups.set(host, () => {
    try {
      moveProviderRegistration.unregister()
    } catch {
      // Provider 注销异常隔离
    }
    try {
      featureConsentRegistration.unregister()
    } catch {
      // Consent 注销异常隔离
    }
    try {
      worldRefreshProxy.dispose()
    } catch {
      // Host Refresh Proxy 释放异常隔离
    }
  })
  let currentAdapter: PetLayerAdapter | null = null
  let unsubscribeAdapterEnabled: (() => void) | null = null
  const syncWorldForPetState = (): void => {
    if (runtime.getState() === 'destroyed') return
    world.sync()
  }
  const applyAdapter = (adapter: PetLayerAdapter | null): void => {
    if (currentAdapter === adapter) return
    if (unsubscribeAdapterEnabled) {
      const cleanup = unsubscribeAdapterEnabled
      unsubscribeAdapterEnabled = null
      try {
        cleanup()
      } catch {
        // 旧适配器订阅清理异常隔离
      }
    }
    currentAdapter = adapter
    if (!adapter) {
      syncWorldForPetState()
      return
    }
    try {
      unsubscribeAdapterEnabled = adapter.subscribeEnabled(() => syncWorldForPetState())
    } catch {
      unsubscribeAdapterEnabled = null
      syncWorldForPetState()
    }
  }
  let unsubscribeRegistryAdapter: () => void = () => {}
  try {
    unsubscribeRegistryAdapter = subscribePetLayerAdapter((adapter) => applyAdapter(adapter))
  } catch {
    unsubscribeRegistryAdapter = () => {}
  }
  hostPetStateCleanups.set(host, () => {
    const cleanupRegistry = unsubscribeRegistryAdapter
    unsubscribeRegistryAdapter = () => {}
    try {
      cleanupRegistry()
    } catch {
      // 注册变化订阅清理异常隔离
    }
    if (unsubscribeAdapterEnabled) {
      const cleanupAdapter = unsubscribeAdapterEnabled
      unsubscribeAdapterEnabled = null
      try {
        cleanupAdapter()
      } catch {
        // 适配器启用状态订阅清理异常隔离
      }
    }
    currentAdapter = null
  })
  currentHost = host
  return currentHost
}

export function getPetRuntimeHost(): PetRuntimeHost | null {
  return currentHost
}

/** 销毁并释放 Runtime Host（App 卸载时调用；幂等）。 */
export function destroyPetRuntimeHost(host: PetRuntimeHost | null = currentHost): void {
  if (!host) return
  if (currentHost === host) currentHost = null
  disposeHostWorldMoveResources(host)
  disposeHostFeatureConsent(host)
  disposeHostFeatureSubscription(host)
  disposeHostBehaviorProvider(host)
  disposeHostPetStateSubscription(host)
  host.runtime.destroy()
}
