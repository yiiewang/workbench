// 中性平台事件总线的最小类型契约（阶段 7.1/7.2）。
// 本文件不依赖 Vue / pet UI / DOM；事件载荷只允许非敏感的轻量元数据。
// 禁止携带：输入框内容、密码/认证信息、聊天正文、文件内容、用户敏感业务数据。

export const PET_EVENT_TYPES = [
  'runtime:started',
  'runtime:paused',
  'runtime:resumed',
  'runtime:destroyed',
  'route:changed',
  'page:activated',
  'page:deactivated',
  'user:activity',
  'user:idle',
  'user:returned',
  'business:action-started',
  'business:action-succeeded',
  'business:action-failed',
  'business:ui-signal',
  'runtime:feature-changed',
] as const

export type PetEventType = (typeof PET_EVENT_TYPES)[number]

/** Runtime 生命周期事件载荷：仅时间戳。 */
export interface RuntimeLifecycleEventPayload {
  readonly timestamp: number
}

/** 路由变化事件载荷：只包含路由名称/路径模板与时间戳（绝不包含 query、params 实际值、token）。 */
export interface RouteChangedEventPayload {
  readonly fromRouteName: string | null
  readonly fromRoutePath: string
  readonly routeName: string | null
  readonly routePath: string
  readonly timestamp: number
}

/** 页面激活/停用事件载荷：只包含安全页面标识、路由模板与时间戳。 */
export interface PageLifecycleEventPayload {
  readonly pageId: string
  readonly routeName: string | null
  readonly routePath: string
  readonly timestamp: number
}

/** 用户活动类型：仅离散事件分类，不包含键值、坐标或目标 DOM。 */
export type UserActivityKind =
  | 'pointer'
  | 'key'
  | 'wheel'
  | 'scroll'
  | 'touch'
  | 'focus'
  | 'visibility'
  | 'page'

/** 用户活跃事件载荷：节流后的活动样本，只含分类与时间戳。 */
export interface UserActivityEventPayload {
  readonly activityKind: UserActivityKind
  readonly timestamp: number
}

/** 用户空闲事件载荷：进入空闲状态时的空闲时长与时间戳。 */
export interface UserIdleEventPayload {
  readonly idleMs: number
  readonly timestamp: number
}

/** 用户返回事件载荷：空闲/离开后重新活跃的分类、空闲时长与时间戳。 */
export interface UserReturnedEventPayload {
  readonly activityKind: UserActivityKind
  readonly idleMs: number
  readonly timestamp: number
}

export type BusinessHttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

/** 业务动作白名单标识（阶段 7.2 首批仅 job.run）。 */
export type BusinessActionKey = 'job.run'

/** 业务事件失败分类：只允许固定枚举，不允许原始错误文本。 */
export type BusinessErrorCategory = 'network' | 'timeout' | 'server' | 'unknown'

/** 现有安全 UI 信号白名单标识。 */
export type BusinessUiSignalKey = 'ai-panel-opened' | 'ai-jobs-changed'

/** 业务动作开始事件载荷：只含白名单标识、方法与静态路由模板。 */
export interface BusinessActionStartedPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly method: BusinessHttpMethod
  readonly routeTemplate: string
  readonly timestamp: number
}

/** 业务动作成功事件载荷：只含状态码与耗时，不含响应正文。 */
export interface BusinessActionSucceededPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly status: number
  readonly durationMs: number
  readonly timestamp: number
}

/** 业务动作失败事件载荷：错误仅用固定分类，不含 Error 对象或错误文本。 */
export interface BusinessActionFailedPayload {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly status: number
  readonly errorCategory: BusinessErrorCategory
  readonly durationMs: number
  readonly timestamp: number
}

/** 安全 UI 信号载荷：仅白名单 signalKey 与时间戳。 */
export interface BusinessUiSignalPayload {
  readonly signalKey: BusinessUiSignalKey
  readonly timestamp: number
}

/** 功能开关 key（阶段 7.2：activity/businessEvents；阶段 7.3 新增 behaviorPolicy；阶段 10.4 新增 businessReminders；阶段 8.2 新增 uiWorldGeometry；阶段 9.2B 新增 uiWorldMove；后续能力按阶段评审追加）。 */
export const PET_FEATURE_KEYS = ['activity', 'businessEvents', 'behaviorPolicy', 'businessReminders', 'uiWorldGeometry', 'uiWorldMove', 'visualPlayfulness', 'attention'] as const

export type PetFeatureKey = (typeof PET_FEATURE_KEYS)[number]

/** 视觉恶作剧表现强度：只影响纯视觉副本，默认关闭。 */
export type PetVisualPlayfulnessIntensity = 'low' | 'medium' | 'high'

/** 功能开关变更事件载荷：仅开关 key、布尔值、时间戳。 */
export interface RuntimeFeatureChangedPayload {
  readonly feature: PetFeatureKey
  readonly enabled: boolean
  readonly timestamp: number
}

export interface PetEventPayloadMap {
  'runtime:started': RuntimeLifecycleEventPayload
  'runtime:paused': RuntimeLifecycleEventPayload
  'runtime:resumed': RuntimeLifecycleEventPayload
  'runtime:destroyed': RuntimeLifecycleEventPayload
  'route:changed': RouteChangedEventPayload
  'page:activated': PageLifecycleEventPayload
  'page:deactivated': PageLifecycleEventPayload
  'user:activity': UserActivityEventPayload
  'user:idle': UserIdleEventPayload
  'user:returned': UserReturnedEventPayload
  'business:action-started': BusinessActionStartedPayload
  'business:action-succeeded': BusinessActionSucceededPayload
  'business:action-failed': BusinessActionFailedPayload
  'business:ui-signal': BusinessUiSignalPayload
  'runtime:feature-changed': RuntimeFeatureChangedPayload
}

export type PetEventHandler<K extends PetEventType> = (payload: PetEventPayloadMap[K]) => void

export type PetEventUnsubscribe = () => void

/** 安全路由标识（供事件载荷与内部状态使用）。 */
export interface RouteDescriptor {
  readonly routeName: string | null
  readonly routePath: string
}
