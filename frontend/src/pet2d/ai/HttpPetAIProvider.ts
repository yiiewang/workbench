// 桌宠行为 AI 真实 HTTP Provider：调用后端独立接口 POST /api/pet/think。
// 仅使用项目 authFetch（自动携带 token/X-Org-Id），不接触/不保存 API Key、不直接访问上游。
// 只负责把后端信封解包为原始 intent；严格白名单/schema 校验仍由 PetAIController + PetIntent 完成，
// 失败/超时/未登录/接口不可用时抛错，由控制器退避并自动回退本地规则。
// 超时统一：前端 PetAIController.requestTimeoutMs = 4000ms；本 Provider 自身也设 4000ms 兜底，
// 即使单独调用也不会无限等待；后端 /api/pet/think 上游超时同样为 4000ms。

import { authFetch } from '../../lib/common'
import type { PetAIProvider, PetAIThinkRequest } from './PetAIProvider'

/** 与 PetAIController.requestTimeoutMs / Go /api/pet/think 上游超时统一的 4 秒。 */
export const DEFAULT_HTTP_PET_AI_TIMEOUT_MS = 4_000

export interface HttpPetAIProviderOptions {
  /** 仅用于测试/版本化端点覆盖；默认 /api/pet/think */
  endpoint?: string
  /** 仅用于测试用短超时覆盖；默认 4000ms（与控制器/后端统一） */
  timeoutMs?: number
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function abortedError(): Error {
  if (typeof DOMException === 'function') {
    return new DOMException('The operation was aborted.', 'AbortError') as unknown as Error
  }
  const err = new Error('The operation was aborted.')
  err.name = 'AbortError'
  return err
}

function timeoutError(): Error {
  const err = new Error('pet AI request timeout')
  err.name = 'TimeoutError'
  return err
}

export class HttpPetAIProvider implements PetAIProvider {
  readonly id = 'http'
  private readonly endpoint: string
  private readonly timeoutMs: number

  constructor(options: HttpPetAIProviderOptions = {}) {
    this.endpoint = options.endpoint || '/api/pet/think'
    const configured = options.timeoutMs
    this.timeoutMs = typeof configured === 'number' && Number.isFinite(configured) && configured > 0
      ? configured
      : DEFAULT_HTTP_PET_AI_TIMEOUT_MS
  }

  async think(request: PetAIThinkRequest): Promise<unknown> {
    if (request.signal.aborted) {
      throw abortedError()
    }

    // Provider 自身兜底超时（默认 4s），同时透传控制器 signal 以支持取消/隐藏页面立即中止。
    const internal = new AbortController()
    let timedOut = false
    const onExternalAbort = () => {
      internal.abort()
    }
    request.signal.addEventListener('abort', onExternalAbort, { once: true })
    const timer = setTimeout(() => {
      if (!request.signal.aborted) timedOut = true
      internal.abort()
    }, Math.max(1, this.timeoutMs))

    try {
      // 请求体仅包含桌宠精简上下文与性格配置（不含用户文件/聊天/身份/坐标/API Key）
      const response = await authFetch(this.endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          context: request.context,
          personality: request.personality,
        }),
        signal: internal.signal,
      })

      const text = await response.text()
      let payload: unknown
      try {
        payload = text ? JSON.parse(text) : null
      } catch {
        throw new Error(`pet AI invalid response (HTTP ${response.status})`)
      }

      if (!response.ok) {
        const code = isRecord(payload) && typeof payload.code === 'number' ? payload.code : 0
        throw new Error(`pet AI request failed (HTTP ${response.status}, code ${code})`)
      }
      if (!isRecord(payload) || payload.code !== 0) {
        const code = isRecord(payload) && typeof payload.code === 'number' ? payload.code : -1
        throw new Error(`pet AI request rejected (code ${code})`)
      }
      if (!isRecord(payload.data) || !('intent' in payload.data)) {
        throw new Error('pet AI invalid response envelope')
      }
      // 原始 intent 交给 PetAIController 的 parseAndValidatePetIntent 做二次严格校验
      return payload.data.intent
    } catch (error) {
      // 控制器主动取消（交互/隐藏/关闭/超时）保持 AbortError 语义，由控制器按取消处理。
      if (request.signal.aborted) {
        if (isRecord(error) && error.name === 'AbortError') throw error
        throw abortedError()
      }
      // Provider 自身超时不应被控制器当作普通取消而跳过失败退避：抛 TimeoutError（非 AbortError）。
      if (timedOut) throw timeoutError()
      throw error
    } finally {
      clearTimeout(timer)
      request.signal.removeEventListener('abort', onExternalAbort)
    }
  }
}
