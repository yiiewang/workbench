// RouteObserver：感知路由变化与 KeepAlive 页面激活/停用，向 PetEventBus 发布安全元数据。
// 仅使用项目已有 Vue Router + KeepAlive 生命周期桥，不读取 DOM/输入框/查询参数值/路由 params 实际值。
// 路由路径仅保留匹配到的路由模板（如 /file、/runs/:id、/s/:token），用于内部状态识别。

import type { InjectionKey } from 'vue'
import type { RouteLocationNormalized, RouteLocationNormalizedLoaded, Router } from 'vue-router'
import type { PetEventBus, RouteDescriptor } from '../../platform/events'

/** 页面生命周期桥可注入的最小 RouteObserver 能力。 */
export interface RoutePageObserver {
  notifyPageActivated(route?: RouteLocationNormalized | RouteLocationNormalizedLoaded | null): void
  notifyPageDeactivated(route?: RouteLocationNormalized | RouteLocationNormalizedLoaded | null): void
}

/** App 根提供 RouteObserver；DefaultLayout 内 KeepAlivePageBoundary 可选注入。 */
export const ROUTE_OBSERVER_INJECTION_KEY: InjectionKey<RoutePageObserver> = Symbol('living-pet-route-observer')

/** 允许传入真实 route 或测试 stub 的最小结构；不接受也不读取 query/params。 */
export interface RouteDescriptorSource {
  readonly name?: unknown
  readonly path?: unknown
  readonly matched?: ReadonlyArray<{ readonly path?: unknown }>
}

/**
 * 从匹配路由记录生成安全路径模板：
 * - 只拼接 matched 记录的 path 模板，不拼接 route.path 的实际动态值；
 * - 未匹配路由统一为 /__unmatched__，避免把任意 URL 内容写入事件；
 * - 不读取/输出 query、hash、params。
 */
export function sanitizeRouteDescriptor(route: RouteDescriptorSource | null | undefined): RouteDescriptor {
  const rawName = route?.name
  const routeName = typeof rawName === 'string' && rawName.trim()
    ? rawName.trim().slice(0, 80)
    : null

  let routePath = '/__unmatched__'
  const matched = route?.matched
  if (Array.isArray(matched) && matched.length > 0) {
    let joined = '/'
    for (const record of matched) {
      const rawPath = record && typeof record.path === 'string' ? record.path : ''
      if (!rawPath) continue
      const clean = rawPath.split(/[?#]/, 1)[0] || ''
      if (!clean) continue
      if (clean.startsWith('/')) {
        joined = clean
      } else {
        joined = `${joined.replace(/\/+$/, '')}/${clean.replace(/^\/+/, '')}`
      }
    }
    joined = joined.replace(/\/{2,}/g, '/') || '/'
    if (joined.length > 160) joined = joined.slice(0, 160)
    routePath = joined
  } else if (route?.path === '/') {
    // 唯一允许直接读取 route.path 的情况：字面根路径，不包含任何动态参数。
    routePath = '/'
  }
  return { routeName, routePath }
}

function pageIdOf(descriptor: RouteDescriptor): string {
  return descriptor.routeName ?? descriptor.routePath
}

export interface RouteObserverOptions {
  router: Router
  events: PetEventBus
  now?: () => number
}

export class RouteObserver implements RoutePageObserver {
  private readonly router: Router
  private readonly events: PetEventBus
  private readonly now: () => number
  private started = false
  private removeAfterEach: (() => void) | null = null
  private currentRoute: RouteDescriptor = { routeName: null, routePath: '/__unmatched__' }

  constructor(options: RouteObserverOptions) {
    this.router = options.router
    this.events = options.events
    this.now = options.now ?? (() => Date.now())
    const initial = this.router.currentRoute?.value
    if (initial) this.currentRoute = sanitizeRouteDescriptor(initial)
  }

  /** 幂等启动：重复调用只注册一次 router.afterEach。 */
  start(): void {
    if (this.started) return
    this.started = true
    const current = this.router.currentRoute?.value
    if (current) this.currentRoute = sanitizeRouteDescriptor(current)

    const remove = this.router.afterEach((to, from) => {
      if (!this.started) return
      const fromDescriptor = sanitizeRouteDescriptor(from)
      const toDescriptor = sanitizeRouteDescriptor(to)
      this.currentRoute = toDescriptor
      // 仅当安全路由模板发生变化时发布，避免初始导航/纯 query 变化产生重复 route:changed；
      // query 与动态参数实际值永不进入事件载荷。
      if (
        fromDescriptor.routeName === toDescriptor.routeName
        && fromDescriptor.routePath === toDescriptor.routePath
      ) {
        return
      }
      this.events.emit('route:changed', {
        fromRouteName: fromDescriptor.routeName,
        fromRoutePath: fromDescriptor.routePath,
        routeName: toDescriptor.routeName,
        routePath: toDescriptor.routePath,
        timestamp: this.now(),
      })
    })
    this.removeAfterEach = typeof remove === 'function' ? remove : null
  }

  /** 幂等停止：取消路由监听；停止后不再发布路由/页面事件。 */
  stop(): void {
    if (!this.started) return
    this.started = false
    const remove = this.removeAfterEach
    this.removeAfterEach = null
    if (remove) remove()
  }

  isStarted(): boolean {
    return this.started
  }

  /** 返回当前安全路由模板的只读副本。 */
  getCurrentRoute(): RouteDescriptor {
    return { ...this.currentRoute }
  }

  /**
   * KeepAlive 页面首次挂载/激活时调用；由 DefaultLayout 内 KeepAlivePageBoundary 注入调用。
   * 未 start 时不发布事件（避免 Runtime 销毁后残留）。
   */
  notifyPageActivated(route?: RouteLocationNormalized | RouteLocationNormalizedLoaded | null): void {
    if (!this.started || !route) return
    const descriptor = sanitizeRouteDescriptor(route)
    this.events.emit('page:activated', {
      pageId: pageIdOf(descriptor),
      routeName: descriptor.routeName,
      routePath: descriptor.routePath,
      timestamp: this.now(),
    })
  }

  notifyPageDeactivated(route?: RouteLocationNormalized | RouteLocationNormalizedLoaded | null): void {
    if (!this.started || !route) return
    const descriptor = sanitizeRouteDescriptor(route)
    this.events.emit('page:deactivated', {
      pageId: pageIdOf(descriptor),
      routeName: descriptor.routeName,
      routePath: descriptor.routePath,
      timestamp: this.now(),
    })
  }
}
