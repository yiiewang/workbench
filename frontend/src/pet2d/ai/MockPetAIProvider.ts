// Mock AI Provider（纯 TS）：仅用于验证行为链路，不调用真实 AI 服务/网络。
// 支持模拟：正常合法动作、非法动作、禁用动作(sleep)、格式错误 JSON、超长内容、
// 请求超时、网络失败、延迟响应、旧上下文响应（延迟场景由控制器结合上下文版本验证）。

import type { PetAIProvider, PetAIThinkRequest } from './PetAIProvider'
import type { PetAIIntentAction, PetIntent } from './PetIntent'
import type { PetContext } from './PetContext'
import type { PetAIPersonalityPrompt } from './PetAIProvider'

export type MockPetAIScenario =
  | 'valid'
  | 'invalid-action'
  | 'forbidden-action'
  | 'malformed-json'
  | 'oversized'
  | 'timeout'
  | 'network-error'
  | 'delayed'
  | 'stale'
  | 'custom'

export interface MockPetAIProviderOptions {
  scenario?: MockPetAIScenario
  action?: PetAIIntentAction
  intent?: Partial<PetIntent>
  delayMs?: number
  oversizedChars?: number
  customResponse?: unknown | ((request: PetAIThinkRequest) => unknown | Promise<unknown>)
}

export interface MockPetAIRequestLog {
  context: PetContext
  personality: PetAIPersonalityPrompt
}

function createAbortError(): Error {
  const err = new Error('mock pet ai aborted')
  err.name = 'AbortError'
  return err
}

function waitWithAbort(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    if (signal.aborted) {
      reject(createAbortError())
      return
    }
    let settled = false
    const finish = (fn: () => void) => {
      if (settled) return
      settled = true
      clearTimeout(timer)
      signal.removeEventListener('abort', onAbort)
      fn()
    }
    const onAbort = () => finish(() => reject(createAbortError()))
    const timer = setTimeout(() => finish(resolve), Math.max(0, ms))
    signal.addEventListener('abort', onAbort, { once: true })
  })
}

function waitForAbort(signal: AbortSignal): Promise<never> {
  return new Promise<never>((_, reject) => {
    if (signal.aborted) {
      reject(createAbortError())
      return
    }
    const onAbort = () => reject(createAbortError())
    signal.addEventListener('abort', onAbort, { once: true })
  })
}

export class MockPetAIProvider implements PetAIProvider {
  readonly id = 'mock'
  readonly requests: MockPetAIRequestLog[] = []
  private scenario: MockPetAIScenario = 'valid'
  private action: PetAIIntentAction | undefined
  private intent: Partial<PetIntent> | undefined
  private delayMs = 120
  private oversizedChars = 4096
  private customResponse: MockPetAIProviderOptions['customResponse']

  constructor(options: MockPetAIProviderOptions = {}) {
    this.configure(options)
  }

  get callCount(): number {
    return this.requests.length
  }

  configure(options: MockPetAIProviderOptions = {}): void {
    if ('scenario' in options && options.scenario) this.scenario = options.scenario
    if ('action' in options) this.action = options.action
    if ('intent' in options) this.intent = options.intent
    if (typeof options.delayMs === 'number' && Number.isFinite(options.delayMs)) {
      this.delayMs = Math.max(0, options.delayMs)
    }
    if (typeof options.oversizedChars === 'number' && Number.isFinite(options.oversizedChars)) {
      this.oversizedChars = Math.max(0, Math.floor(options.oversizedChars))
    }
    if ('customResponse' in options) this.customResponse = options.customResponse
  }

  setScenario(scenario: MockPetAIScenario, options: Omit<MockPetAIProviderOptions, 'scenario'> = {}): void {
    this.scenario = scenario
    this.configure(options)
  }

  reset(): void {
    this.requests.length = 0
  }

  private validRaw(): string {
    const base: PetIntent = {
      action: this.action ?? 'look',
      reason: '想安静地观察周围',
      priority: 'normal',
      duration: 2000,
      interruptible: true,
    }
    const intent: PetIntent = {
      ...base,
      ...(this.intent ?? {}),
      ...(this.action ? { action: this.action } : {}),
    }
    return JSON.stringify(intent)
  }

  async think(request: PetAIThinkRequest): Promise<unknown> {
    this.requests.push({ context: request.context, personality: request.personality })
    const signal = request.signal
    if (signal.aborted) throw createAbortError()

    switch (this.scenario) {
      case 'valid':
        return this.validRaw()
      case 'invalid-action':
        return JSON.stringify({
          action: 'fly',
          reason: '模拟非法动作',
          priority: 'normal',
          duration: 2000,
          interruptible: true,
        })
      case 'forbidden-action':
        return JSON.stringify({
          action: 'sleep',
          reason: '模拟禁用动作 sleep',
          priority: 'normal',
          duration: 2000,
          interruptible: true,
        })
      case 'malformed-json':
        return '{"action":"look","reason":"broken'
      case 'oversized':
        return `{"action":"look","reason":"${'x'.repeat(this.oversizedChars)}","priority":"normal","duration":2000,"interruptible":true}`
      case 'timeout':
        return waitForAbort(signal)
      case 'network-error':
        throw new Error('mock network error')
      case 'delayed':
      case 'stale':
        await waitWithAbort(this.delayMs, signal)
        return this.validRaw()
      case 'custom': {
        const custom = this.customResponse
        if (typeof custom === 'function') {
          return await (custom as (req: PetAIThinkRequest) => unknown | Promise<unknown>)(request)
        }
        return custom
      }
      default:
        return this.validRaw()
    }
  }
}
