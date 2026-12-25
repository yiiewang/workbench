// 桌宠主动关注观察器（stage12-1）：只上报对象指针 + 模式 + 停留时长；
// 不读取 DOM 文本/输入值/按键内容，不解析路由参数；敏感页面不采集。
import type { PetAttentionPayload, PetFocusPayload } from '../../api/pet'

export interface AttentionFocus {
  module: string
  objectType: string
  objectId: string
  mode: 'view' | 'edit'
}

export interface AttentionObserverOptions {
  enabled: () => boolean
  getRoutePath: () => string
  post: (payload: PetAttentionPayload) => Promise<void>
  now?: () => number
  minSendGapMs?: number
  heartbeatMs?: number
  maxRecent?: number
}

const DENY_PREFIXES = ['/login', '/admin', '/m/', '/s/', '/settings', '/profile', '/m']
const SAFE_MODULES = new Set(['home', 'file', 'todo', 'jobs', 'runs', 'inbox', 'ai-chat', 'other'])
const SAFE_TYPES = new Set(['none', 'file', 'task', 'job', 'run', 'inbox-message', 'ai-session'])

function isSensitiveRoute(path: string): boolean {
  if (!path) return true
  return DENY_PREFIXES.some((p) => path === p || path.startsWith(p.endsWith('/') ? p : p + '/') || (p.endsWith('/') && path.startsWith(p)) || path === p.replace(/\/$/, ''))
}

function validFocus(focus: AttentionFocus): boolean {
  if (!SAFE_MODULES.has(focus.module) || !SAFE_TYPES.has(focus.objectType)) return false
  if (focus.mode !== 'view' && focus.mode !== 'edit') return false
  if (focus.objectId.length > 200 || /[\u0000-\u001f\u007f]/.test(focus.objectId)) return false
  if (focus.objectType === 'none') return focus.objectId === '' && focus.mode === 'view'
  return focus.objectId.trim().length > 0
}

export class AttentionObserver {
  private readonly opts: AttentionObserverOptions
  private readonly now: () => number
  private started = false
  private timer: ReturnType<typeof setInterval> | null = null
  private debounce: ReturnType<typeof setTimeout> | null = null
  private current: (AttentionFocus & { startedAt: number }) | null = null
  private recent: PetFocusPayload[] = []
  private lastSentAt = 0
  private lastObjectKey = ''

  constructor(opts: AttentionObserverOptions) {
    this.opts = opts
    this.now = opts.now ?? (() => Date.now())
  }

  start(): void {
    if (this.started) return
    this.started = true
    const heartbeat = this.opts.heartbeatMs ?? 60_000
    this.timer = setInterval(() => { void this.flush(false) }, heartbeat)
  }

  stop(): void {
    this.started = false
    if (this.timer) clearInterval(this.timer)
    this.timer = null
    if (this.debounce) clearTimeout(this.debounce)
    this.debounce = null
    this.current = null
    this.recent = []
    this.lastObjectKey = ''
  }

  updateFocus(focus: AttentionFocus | null): void {
    if (!focus) { this.clearFocus(); return }
    if (!validFocus(focus)) return
    const now = this.now()
    const key = `${focus.module}|${focus.objectType}|${focus.objectId}|${focus.mode}`
    if (this.current && this.current.module === focus.module && this.current.objectType === focus.objectType && this.current.objectId === focus.objectId && this.current.mode === focus.mode) {
      return
    }
    if (this.current) this.pushRecent(this.current, now)
    this.current = { ...focus, startedAt: now }
    if (key === this.lastObjectKey) return
    this.lastObjectKey = key
    if (this.debounce) clearTimeout(this.debounce)
    this.debounce = setTimeout(() => { void this.flush(false) }, 2000)
  }

  clearFocus(): void {
    if (this.current) this.pushRecent(this.current, this.now())
    this.current = null
    this.lastObjectKey = ''
  }

  private pushRecent(seg: AttentionFocus & { startedAt: number }, now: number): void {
    const dwell = Math.max(0, now - seg.startedAt)
    if (seg.objectType === 'none' || dwell <= 0) return
    this.recent.push({ module: seg.module, objectType: seg.objectType, objectId: seg.objectId, mode: seg.mode, dwellMs: dwell })
    const max = this.opts.maxRecent ?? 10
    if (this.recent.length > max) this.recent = this.recent.slice(-max)
  }

  private resetOnDenied(): void {
    this.current = null
    this.lastObjectKey = ''
    this.recent = []
  }

  private buildPayload(): PetAttentionPayload | null {
    if (!this.opts.enabled()) { this.resetOnDenied(); return null }
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return null
    if (isSensitiveRoute(this.opts.getRoutePath())) { this.resetOnDenied(); return null }
    const now = this.now()
    let currentFocus: PetFocusPayload
    if (this.current) {
      currentFocus = { module: this.current.module, objectType: this.current.objectType, objectId: this.current.objectId, mode: this.current.mode, dwellMs: Math.max(0, now - this.current.startedAt) }
    } else {
      const path = this.opts.getRoutePath()
      const module = path.startsWith('/file') ? 'file' : path.startsWith('/todo') ? 'todo' : path.startsWith('/jobs') ? 'jobs' : path.startsWith('/runs') ? 'runs' : path.startsWith('/inbox') ? 'inbox' : path === '/' ? 'home' : 'other'
      currentFocus = { module, objectType: 'none', objectId: '', mode: 'view', dwellMs: 0 }
    }
    return { focus: currentFocus, recent: [...this.recent], activityState: 'active', idleMs: 0 }
  }

  async flush(force = false): Promise<void> {
    if (!this.started) return
    if (!this.opts.enabled() || isSensitiveRoute(this.opts.getRoutePath())) { this.resetOnDenied(); return }
    const now = this.now()
    const gap = this.opts.minSendGapMs ?? 10_000
    if (!force && now - this.lastSentAt < gap) return
    const payload = this.buildPayload()
    if (!payload) return
    this.lastSentAt = now
    try { await this.opts.post(payload) } catch { /* 上报失败静默 */ }
  }
}
