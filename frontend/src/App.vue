<script setup lang="ts">
// App 根组件：仅包含全局元素（toast + RouterView + 全局弹窗 + 全局通知层）。
// 布局由子路由的 layout 组件决定（DefaultLayout 或无布局的独立页面如 LoginView）。
import { onUnmounted, provide } from 'vue'
import { useRouter } from 'vue-router'
import ShareModal from './components/modal/ShareModal.vue'
import SharePasswordModal from './components/modal/SharePasswordModal.vue'
import ConfirmHost from './components/ui/ConfirmHost.vue'
import Toast from './components/ui/Toast.vue'
import NotificationCenter from './components/shell/NotificationCenter.vue'
import PetLayer from './components/pet/PetLayer.vue'
import { ROUTE_OBSERVER_INJECTION_KEY } from './living-pet/awareness/RouteObserver'
import { getPetLayerAdapter } from './living-pet/adapter/registry'
import { ensurePetRuntimeHost, destroyPetRuntimeHost } from './living-pet/runtime/PetRuntimeHost'
import type { PetEventType, PetFeatureKey } from './platform/events'

// Living Pet Runtime 基础设施（阶段 7.1/7.2/7.3）：协调生命周期、事件/路由/活动/业务白名单/行为建议感知；
// 默认功能开关全关，不新增用户可见能力；KeepAlive 页面激活/停用通过 provide 的 RouteObserver 转接。
const router = useRouter()
const runtimeHost = ensurePetRuntimeHost(router)
provide(ROUTE_OBSERVER_INJECTION_KEY, runtimeHost.routeObserver)
let runtimeDisposed = false
// 等路由初始导航完成后再启动 Runtime，确保活动/Business 模块首次判断拿到真实安全路由模板，
// 避免在 /login 等不合格路由上被初始占位路由误判为 active。
void router.isReady().then(() => {
  if (!runtimeDisposed) runtimeHost.runtime.start()
}).catch(() => {
  // 路由初始化异常时保持 Runtime 未启动，不阻塞应用其余部分
})

if (import.meta.env.DEV && typeof window !== 'undefined') {
  const debugEvents = runtimeHost.events as unknown as {
    on(type: PetEventType, handler: (payload: unknown) => void): () => void
    off(type: PetEventType, handler: (payload: unknown) => void): boolean
    listenerCount(type?: PetEventType): number
  }
  ;(window as unknown as Record<string, unknown>).__petRuntime = {
    getState: () => runtimeHost.runtime.getState(),
    getInstanceId: () => runtimeHost.runtime.id,
    getStartedAt: () => runtimeHost.runtime.getStartedAt(),
    getAdapter: () => {
      const adapter = getPetLayerAdapter()
      return adapter ? adapter.getSnapshot() : null
    },
    isObserverActive: () => runtimeHost.routeObserver.isStarted(),
    getRoute: () => runtimeHost.routeObserver.getCurrentRoute(),
    on: (type: PetEventType, handler: (payload: unknown) => void) => debugEvents.on(type, handler),
    off: (type: PetEventType, handler: (payload: unknown) => void) => debugEvents.off(type, handler),
    getListenerCount: (type?: PetEventType) => debugEvents.listenerCount(type),
    pause: () => runtimeHost.runtime.pause('dev-hook'),
    resume: () => runtimeHost.runtime.resume(),
    getFeatureFlags: () => runtimeHost.features.getState().flags,
    setFeatureFlag: (feature: PetFeatureKey, enabled: boolean) => runtimeHost.features.setFlag(feature, enabled),
    getActivity: () => runtimeHost.activity.getDiagnostics(),
    getBusiness: () => runtimeHost.business.getDiagnostics(),
    getBehavior: () => runtimeHost.behavior.getDiagnostics(),
    getBehaviorContext: () => runtimeHost.behavior.getContextSnapshot(),
    getWorld: () => runtimeHost.world.getDiagnostics(),
    getWorldSnapshot: () => runtimeHost.world.getSnapshot(),
  }
}

onUnmounted(() => {
  runtimeDisposed = true
  if (import.meta.env.DEV && typeof window !== 'undefined') {
    delete (window as unknown as Record<string, unknown>).__petRuntime
  }
  destroyPetRuntimeHost(runtimeHost)
})
</script>

<template>
<Toast />
<RouterView />
<ShareModal />
<SharePasswordModal />
<ConfirmHost />
<!-- 全局站内信通知：任何页面右上角常驻弹出 -->
<NotificationCenter />
<!-- 桌面宠物：全局悬浮层（M1，默认关闭） -->
<PetLayer />
</template>

<style>
.form-required { color: var(--c-err); }
</style>
