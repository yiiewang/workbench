// 中性业务事件桥接工具（阶段 7.2）。
// 仅允许白名单 POST 路由模板匹配，输出固定动作标识与安全标量元数据；
// 不读取请求/响应正文、headers、query、token、cookie，不传原始 URL/错误对象/错误文本。
// 不 monkeypatch fetch/XHR，不做全局网络监听；未注册观察者时零事件、零额外分配。

import type {
  BusinessActionFailedPayload,
  BusinessActionKey,
  BusinessActionStartedPayload,
  BusinessActionSucceededPayload,
  BusinessErrorCategory,
  BusinessHttpMethod,
} from './types'

export interface BusinessActionMatch {
  readonly actionKey: BusinessActionKey
  readonly method: BusinessHttpMethod
  readonly routeTemplate: string
}

export interface BusinessActionObserver {
  onActionStarted(payload: BusinessActionStartedPayload): void
  onActionSucceeded(payload: BusinessActionSucceededPayload): void
  onActionFailed(payload: BusinessActionFailedPayload): void
}

export interface BusinessActionHandle {
  readonly requestId: string
  readonly actionKey: BusinessActionKey
  readonly method: BusinessHttpMethod
  readonly routeTemplate: string
  readonly timestamp: number
  readonly startedMono: number
  readonly observer: BusinessActionObserver
}

const JOB_RUN_ROUTE_TEMPLATE = '/api/jobs/:id/run'
const JOB_RUN_PATH_PATTERN = /^\/api\/jobs\/[^/]+\/run$/

let currentObserver: BusinessActionObserver | null = null
let nextRequestSequence = 1

function nowTimestamp(): number {
  return Date.now()
}

function nowMono(): number {
  try {
    if (typeof performance !== 'undefined' && typeof performance.now === 'function') {
      return performance.now()
    }
  } catch {
    // 性能时钟不可用时回退毫秒时间
  }
  return Date.now()
}

/** 解析 POST 业务白名单动作；只取 pathname 做固定模板匹配，丢弃 query/hash/原始 URL。 */
export function resolveBusinessAction(method: string, url: string): BusinessActionMatch | null {
  if (typeof method !== 'string' || typeof url !== 'string') return null
  if (!url.startsWith('/api/')) return null
  const normalizedMethod = method.toUpperCase()
  if (normalizedMethod !== 'POST') return null
  let pathname = ''
  try {
    pathname = new URL(url, 'http://pet.local.invalid').pathname
  } catch {
    return null
  }
  if (!JOB_RUN_PATH_PATTERN.test(pathname)) return null
  return {
    actionKey: 'job.run',
    method: 'POST',
    routeTemplate: JOB_RUN_ROUTE_TEMPLATE,
  }
}

/**
 * 注册业务动作观察者。只保留单观察者槽位，重复注册同一实例不产生重复事件。
 * 返回幂等注销函数；只有在当前槽位仍是该观察者时才清空。
 */
export function registerBusinessActionObserver(observer: BusinessActionObserver): () => void {
  currentObserver = observer
  let active = true
  return () => {
    if (!active) return
    active = false
    if (currentObserver === observer) currentObserver = null
  }
}

export function hasBusinessActionObserver(): boolean {
  return currentObserver !== null
}

/** 在 API 调用开始前尝试生成白名单动作句柄；无观察者或非白名单路由返回 null。 */
export function beginBusinessAction(method: string, url: string): BusinessActionHandle | null {
  const observer = currentObserver
  if (!observer) return null
  const match = resolveBusinessAction(method, url)
  if (!match) return null
  const requestId = `biz-${nextRequestSequence++}`
  const timestamp = nowTimestamp()
  const handle: BusinessActionHandle = {
    requestId,
    actionKey: match.actionKey,
    method: match.method,
    routeTemplate: match.routeTemplate,
    timestamp,
    startedMono: nowMono(),
    observer,
  }
  try {
    observer.onActionStarted({
      requestId,
      actionKey: match.actionKey,
      method: match.method,
      routeTemplate: match.routeTemplate,
      timestamp,
    })
  } catch {
    // 事件桥异常隔离：不影响业务 API 调用
  }
  return handle
}

function normalizeStatus(status: unknown): number {
  return typeof status === 'number' && Number.isInteger(status) && status >= 0 && status <= 599 ? status : 0
}

function safeDuration(startedMono: number): number {
  const elapsed = nowMono() - startedMono
  if (!Number.isFinite(elapsed) || elapsed < 0) return 0
  return Math.round(elapsed)
}

/** 业务动作成功结束：只传 requestId/动作标识/状态码/耗时，不传响应正文。 */
export function completeBusinessActionSuccess(handle: BusinessActionHandle | null, status: unknown): void {
  if (!handle || currentObserver !== handle.observer) return
  try {
    handle.observer.onActionSucceeded({
      requestId: handle.requestId,
      actionKey: handle.actionKey,
      status: normalizeStatus(status),
      durationMs: safeDuration(handle.startedMono),
      timestamp: nowTimestamp(),
    })
  } catch {
    // 事件桥异常隔离
  }
}

/** 失败分类仅使用固定枚举，不读取/传递原始错误文本或错误对象。 */
export function classifyBusinessFailure(error: unknown, status: number): BusinessErrorCategory {
  if (status >= 500) return 'server'
  let errorName = ''
  if (typeof error === 'object' && error !== null) {
    try {
      const name = (error as { name?: unknown }).name
      if (typeof name === 'string') errorName = name
    } catch {
      errorName = ''
    }
  }
  if (errorName === 'TimeoutError') return 'timeout'
  if (errorName === 'TypeError' || errorName === 'AbortError' || errorName === 'NetworkError') return 'network'
  if (status === 0) return 'network'
  return 'unknown'
}

/** 业务动作失败结束：只传固定错误分类与状态/耗时，不传原始 Error 或 error.message。 */
export function completeBusinessActionFailure(
  handle: BusinessActionHandle | null,
  status: unknown,
  error: unknown,
): void {
  if (!handle || currentObserver !== handle.observer) return
  const normalizedStatus = normalizeStatus(status)
  try {
    handle.observer.onActionFailed({
      requestId: handle.requestId,
      actionKey: handle.actionKey,
      status: normalizedStatus,
      errorCategory: classifyBusinessFailure(error, normalizedStatus),
      durationMs: safeDuration(handle.startedMono),
      timestamp: nowTimestamp(),
    })
  } catch {
    // 事件桥异常隔离
  }
}
