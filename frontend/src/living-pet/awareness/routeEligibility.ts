// Living Pet V1 路由资格判断（阶段 7.2）。
// 仅基于 RouteObserver 已经脱敏的路由模板，不读取 DOM、query、params 或业务数据。
// V1 仅限 PC 已登录桌面页：/login、/s/*、/m* 与未匹配路由均不具备感知资格。

import type { RouteDescriptor } from '../../platform/events'
import type { PetLayerAdapterSnapshot } from '../adapter/types'

/** 判断安全路由模板是否属于 V1 合格 PC 桌面页。 */
export function isEligibleLivingPetRoute(routePath: string): boolean {
  if (typeof routePath !== 'string' || routePath.length === 0) return false
  if (routePath === '/__unmatched__') return false
  if (routePath === '/login') return false
  if (routePath === '/m' || routePath.startsWith('/m/')) return false
  if (routePath === '/s' || routePath.startsWith('/s/')) return false
  return true
}

/** 综合安全路由与 Adapter 可见性快照判断当前是否处于 V1 资格范围。 */
export function isLivingPetRouteEligible(
  route: RouteDescriptor,
  adapterSnapshot?: PetLayerAdapterSnapshot | null,
): boolean {
  if (!isEligibleLivingPetRoute(route.routePath)) return false
  if (adapterSnapshot && adapterSnapshot.mounted && !adapterSnapshot.hostVisible) return false
  return true
}
