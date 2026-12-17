// KeepAlive 页面生命周期桥：由 DefaultLayout 在 <KeepAlive> 内包裹真实页面组件。
// 组件本身不创建 DOM 包裹节点（render 透明返回页面 VNode），不读取 DOM/输入框；
// 仅通过 Vue onActivated/onDeactivated/onMounted/onBeforeUnmount 把 KeepAlive 生命周期
// 转接给 RouteObserver，保证 page:activated / page:deactivated 语义真正适配 KeepAlive。

import {
  defineComponent,
  h,
  inject,
  onActivated,
  onBeforeUnmount,
  onDeactivated,
  onMounted,
  toRaw,
  type Component,
  type PropType,
} from 'vue'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { ROUTE_OBSERVER_INJECTION_KEY } from './RouteObserver'

const componentCacheKeys = new WeakMap<object, number>()
let nextComponentKey = 0

/**
 * 为页面组件分配稳定缓存标识，保持既有 <KeepAlive> 按组件类型缓存的语义
 * （等价于原先无 key 的 <component :is="Component" />），同时让边界组件本身可被缓存。
 */
export function getPageComponentCacheKey(component: Component): number | string {
  const target = (typeof component === 'object' || typeof component === 'function') && component !== null
    ? (toRaw(component as object) as object)
    : null
  if (target) {
    let key = componentCacheKeys.get(target)
    if (key === undefined) {
      key = ++nextComponentKey
      componentCacheKeys.set(target, key)
    }
    return key
  }
  return `page-${typeof component}`
}

export const KeepAlivePageBoundary = defineComponent({
  name: 'KeepAlivePageBoundary',
  inheritAttrs: false,
  props: {
    component: {
      type: [Object, Function] as PropType<Component>,
      required: true,
    },
    route: {
      type: Object as PropType<RouteLocationNormalizedLoaded>,
      required: true,
    },
  },
  setup(props) {
    const observer = inject(ROUTE_OBSERVER_INJECTION_KEY, null)
    let active = false
    let activeRoute: RouteLocationNormalizedLoaded | null = null

    // KeepAlive 下首次挂载时 onMounted 与 onActivated 都可能触发，内部 active 去重确保只发一次。
    const activate = () => {
      if (active) return
      active = true
      activeRoute = props.route
      observer?.notifyPageActivated(activeRoute)
    }

    // onDeactivated（KeepAlive 缓存失活）与 onBeforeUnmount（真正卸载）共用去重，避免重复事件。
    const deactivate = () => {
      if (!active) return
      active = false
      const route = activeRoute ?? props.route
      activeRoute = null
      observer?.notifyPageDeactivated(route)
    }

    onMounted(activate)
    onActivated(activate)
    onDeactivated(deactivate)
    onBeforeUnmount(deactivate)

    return () => h(toRaw(props.component))
  },
})
