// 类型安全的进程内事件总线（纯 TS，无新依赖，无 window/document 全局监听）。
// 特性：on / off / emit / 取消订阅 / 重复订阅防护 / 监听器异常隔离 / clear 清理。
// 注意：不得在事件 payload 中存放 DOM、输入值、认证凭据、聊天或文件内容。

import {
  PET_EVENT_TYPES,
  PET_FEATURE_KEYS,
  type PetEventPayloadMap,
  type PetEventHandler,
  type PetEventType,
  type PetEventUnsubscribe,
  type UserActivityKind,
} from './types'

type UnknownHandler = (payload: unknown) => void

const PAYLOAD_KEYS: Record<PetEventType, readonly string[]> = {
  'runtime:started': ['timestamp'],
  'runtime:paused': ['timestamp'],
  'runtime:resumed': ['timestamp'],
  'runtime:destroyed': ['timestamp'],
  'route:changed': ['fromRouteName', 'fromRoutePath', 'routeName', 'routePath', 'timestamp'],
  'page:activated': ['pageId', 'routeName', 'routePath', 'timestamp'],
  'page:deactivated': ['pageId', 'routeName', 'routePath', 'timestamp'],
  'user:activity': ['activityKind', 'timestamp'],
  'user:idle': ['idleMs', 'timestamp'],
  'user:returned': ['activityKind', 'idleMs', 'timestamp'],
  'business:action-started': ['requestId', 'actionKey', 'method', 'routeTemplate', 'timestamp'],
  'business:action-succeeded': ['requestId', 'actionKey', 'status', 'durationMs', 'timestamp'],
  'business:action-failed': ['requestId', 'actionKey', 'status', 'errorCategory', 'durationMs', 'timestamp'],
  'business:ui-signal': ['signalKey', 'timestamp'],
  'runtime:feature-changed': ['feature', 'enabled', 'timestamp'],
}

const USER_ACTIVITY_KINDS: readonly UserActivityKind[] = [
  'pointer', 'key', 'wheel', 'scroll', 'touch', 'focus', 'visibility', 'page',
]
const BUSINESS_METHODS: readonly string[] = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']
const BUSINESS_ERROR_CATEGORIES: readonly string[] = ['network', 'timeout', 'server', 'unknown']
const BUSINESS_UI_SIGNALS: readonly string[] = ['ai-panel-opened', 'ai-jobs-changed']
const BUSINESS_ACTION_ROUTE_TEMPLATE: Record<string, string> = {
  'job.run': '/api/jobs/:id/run',
}

function isNullableRouteName(value: unknown): boolean {
  return value === null || (typeof value === 'string' && value.length <= 80)
}

function isSafePathText(value: unknown): boolean {
  return typeof value === 'string' && value.length > 0 && value.length <= 160
}

function isNonNegativeFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
}

function isValidStatusCode(value: unknown): value is number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 599
}

function isValidUserActivityKind(value: unknown): value is UserActivityKind {
  return typeof value === 'string' && (USER_ACTIVITY_KINDS as readonly string[]).includes(value)
}

function isValidRequestId(value: unknown): boolean {
  return typeof value === 'string' && /^biz-\d{1,20}$/.test(value)
}

function isValidBusinessActionBase(record: Record<string, unknown>): boolean {
  if (record.actionKey !== 'job.run') return false
  if (typeof record.requestId !== 'string' || !isValidRequestId(record.requestId)) return false
  return true
}

/** 轻量运行时载荷守卫：拒绝额外字段/敏感扩展，只允许约定元数据键。 */
function isValidPayload(type: PetEventType, payload: unknown): payload is Record<string, unknown> {
  if (typeof payload !== 'object' || payload === null || Array.isArray(payload)) return false
  const record = payload as Record<string, unknown>
  const expectedKeys = PAYLOAD_KEYS[type]
  const keys = Object.keys(record)
  if (keys.length !== expectedKeys.length) return false
  for (const key of keys) {
    if (!expectedKeys.includes(key)) return false
  }
  const timestamp = record.timestamp
  if (!isNonNegativeFiniteNumber(timestamp)) return false

  if (type === 'route:changed') {
    return isNullableRouteName(record.fromRouteName)
      && isSafePathText(record.fromRoutePath)
      && isNullableRouteName(record.routeName)
      && isSafePathText(record.routePath)
  }
  if (type === 'page:activated' || type === 'page:deactivated') {
    return typeof record.pageId === 'string' && record.pageId.length > 0 && record.pageId.length <= 160
      && isNullableRouteName(record.routeName)
      && isSafePathText(record.routePath)
  }
  if (type === 'user:activity') {
    return isValidUserActivityKind(record.activityKind)
  }
  if (type === 'user:idle') {
    return isNonNegativeFiniteNumber(record.idleMs)
  }
  if (type === 'user:returned') {
    return isValidUserActivityKind(record.activityKind) && isNonNegativeFiniteNumber(record.idleMs)
  }
  if (type === 'business:action-started') {
    if (!isValidBusinessActionBase(record)) return false
    if (typeof record.method !== 'string' || !BUSINESS_METHODS.includes(record.method)) return false
    if (record.method !== 'POST') return false
    if (record.routeTemplate !== BUSINESS_ACTION_ROUTE_TEMPLATE['job.run']) return false
    return true
  }
  if (type === 'business:action-succeeded') {
    return isValidBusinessActionBase(record)
      && isValidStatusCode(record.status)
      && isNonNegativeFiniteNumber(record.durationMs)
  }
  if (type === 'business:action-failed') {
    return isValidBusinessActionBase(record)
      && isValidStatusCode(record.status)
      && typeof record.errorCategory === 'string'
      && BUSINESS_ERROR_CATEGORIES.includes(record.errorCategory)
      && isNonNegativeFiniteNumber(record.durationMs)
  }
  if (type === 'business:ui-signal') {
    return typeof record.signalKey === 'string' && BUSINESS_UI_SIGNALS.includes(record.signalKey)
  }
  if (type === 'runtime:feature-changed') {
    return typeof record.feature === 'string'
      && (PET_FEATURE_KEYS as readonly string[]).includes(record.feature)
      && typeof record.enabled === 'boolean'
  }
  return true
}

export class PetEventBus {
  private readonly listeners = new Map<PetEventType, Set<UnknownHandler>>()

  /**
   * 订阅事件，返回幂等的取消订阅函数。
   * 同一事件类型重复订阅同一 handler 只保留一份，避免重复触发。
   */
  on<K extends PetEventType>(type: K, handler: PetEventHandler<K>): PetEventUnsubscribe {
    if (!(PET_EVENT_TYPES as readonly string[]).includes(type)) {
      throw new TypeError(`Unknown pet event type: ${String(type)}`)
    }
    if (typeof handler !== 'function') {
      throw new TypeError('PetEventBus.on requires a function handler')
    }
    let bucket = this.listeners.get(type)
    if (!bucket) {
      bucket = new Set<UnknownHandler>()
      this.listeners.set(type, bucket)
    }
    const stored = handler as UnknownHandler
    if (!bucket.has(stored)) bucket.add(stored)

    let active = true
    return () => {
      if (!active) return
      active = false
      this.off(type, handler)
    }
  }

  /** 取消订阅；返回是否确实移除了监听器。 */
  off<K extends PetEventType>(type: K, handler: PetEventHandler<K>): boolean {
    const bucket = this.listeners.get(type)
    if (!bucket) return false
    const removed = bucket.delete(handler as UnknownHandler)
    if (bucket.size === 0) this.listeners.delete(type)
    return removed
  }

  /**
   * 同步发布事件。监听器按订阅顺序调用；任一监听器异常不会影响其他监听器，
   * 也不会让 emit 抛错。遍历快照，允许监听器在回调中取消订阅。
   */
  emit<K extends PetEventType>(type: K, payload: PetEventPayloadMap[K]): void {
    if (!isValidPayload(type, payload)) return
    const bucket = this.listeners.get(type)
    if (!bucket || bucket.size === 0) return
    const snapshot = Array.from(bucket)
    for (const handler of snapshot) {
      try {
        ;(handler as PetEventHandler<K>)(payload)
      } catch {
        // 监听器异常隔离：不记录敏感 payload，不中断其他监听器。
      }
    }
  }

  /** 清空所有事件监听器（Runtime destroy / 卸载时调用，避免引用与监听器残留）。 */
  clear(): void {
    this.listeners.clear()
  }

  /** 当前监听器数量（用于生命周期/泄漏测试与 DEV 诊断）。 */
  listenerCount(type?: PetEventType): number {
    if (type) return this.listeners.get(type)?.size ?? 0
    let total = 0
    for (const bucket of this.listeners.values()) total += bucket.size
    return total
  }
}
