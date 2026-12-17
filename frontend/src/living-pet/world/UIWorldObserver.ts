// 阶段 8.2：UIWorldObserver（Runtime 能力模块，只读、脱敏、事件驱动、无持续扫描）。
// 仅观察显式白名单安全区域与 .main 布局壳；不读文本/业务属性/输入值；不控制 PetLayer/Pet2D/物理/动画。
// 不向 EventBus 发布几何事件；不接入任何消费者；不向 AI/日志/存储/遥测写入快照。

import type { PetEventBus, PetEventType, RouteDescriptor } from '../../platform/events'
import type { PetFeatureFlags } from '../runtime/FeatureFlags'
import type { PetRuntimeCapability, PetRuntimeState } from '../runtime/types'
import {
  freezeUIWorldSnapshot,
  UIWORLD_SCHEMA_VERSION,
  type UIWorldGeometryReadPort,
  type UIWorldSnapshot,
} from './UIWorldSnapshot'
import {
  UIWORLD_LAYOUT_REGION_ID,
  UIWORLD_MAX_REGIONS,
  type UIWorldClipState,
  type UIWorldRect,
  type UIWorldRegion,
} from './UIWorldRegion'
import {
  intersectUIWorldRects,
  isUIWorldRectClipped,
  parseUIWorldMarker,
  quantizeUIWorldRect,
  resolveUIWorldRouteMode,
  UIWORLD_ATTR_ID,
  UIWORLD_UPDATE_DELAY_MS,
  type UIWorldValidatedMarker,
  type UIWorldRouteMode,
} from './UIWorldPolicy'

export const UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS = 1000
export const UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS = 2000

export type UIWorldRefreshRejectReason =
  | 'disposed'
  | 'inactive'
  | 'hidden'
  | 'route-disabled'
  | 'cooldown'
  | 'rate-limited'

export type UIWorldRefreshCancelReason = 'teardown' | 'page-change' | 'hidden' | 'disposed'

export type UIWorldRefreshOutcome =
  | {
      readonly status: 'refreshed'
      readonly requestId: number
      readonly revision: number
      readonly pageEpoch: number
      readonly capturedAt: number
    }
  | {
      readonly status: 'failed'
      readonly requestId: number
      readonly reason: 'inactive' | 'hidden' | 'route-disabled' | 'no-layout' | 'error'
    }
  | {
      readonly status: 'cancelled'
      readonly requestId: number
      readonly reason: UIWorldRefreshCancelReason
    }

export type UIWorldRefreshTicket =
  | { readonly accepted: false; readonly reason: UIWorldRefreshRejectReason }
  | {
      readonly accepted: true
      readonly coalesced: boolean
      readonly requestId: number
      readonly completion: Promise<UIWorldRefreshOutcome>
    }

export interface UIWorldObserverOptions {
  readonly events: PetEventBus
  readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  readonly getRoute: () => RouteDescriptor
  readonly getRuntimeState: () => PetRuntimeState
  /** 桌宠启用状态（窄布尔读取）；未接入 Adapter 的独立实例缺省视为启用。 */
  readonly getPetEnabled?: () => boolean
  /** 可注入时钟（测试用）；缺省 Date.now。 */
  readonly now?: () => number
  /** 可注入文档/窗口与观察器构造器（测试用）；缺省使用浏览器全局。 */
  readonly doc?: Document | null
  readonly win?: Window | null
  readonly ResizeObserverCtor?: typeof ResizeObserver | null
  readonly IntersectionObserverCtor?: typeof IntersectionObserver | null
  readonly setTimeoutFn?: (handler: () => void, delayMs: number) => unknown
  readonly clearTimeoutFn?: (handle: unknown) => void
}

/** 安全诊断计数（不含任何几何内容/DOM 引用/文本，供生命周期与泄漏测试使用）。 */
export interface UIWorldObserverDiagnostics {
  readonly active: boolean
  readonly disposed: boolean
  readonly featureEnabled: boolean
  readonly runtimeRunning: boolean
  readonly petEnabled: boolean
  readonly routeMode: UIWorldRouteMode
  readonly pageActive: boolean
  readonly hidden: boolean
  readonly pageEpoch: number
  readonly revision: number
  readonly hasSnapshot: boolean
  readonly regionCount: number
  readonly eventSubscriptions: number
  readonly resizeObserverActive: boolean
  readonly intersectionObserverActive: boolean
  readonly scrollListenerCount: number
  readonly resizeListenerActive: boolean
  readonly visibilityListenerActive: boolean
  readonly pendingRefresh: boolean
}

interface ApprovedRegionItem {
  readonly el: Element
  readonly marker: UIWorldValidatedMarker
}

interface DemandRefreshFlight {
  readonly requestId: number
  readonly completion: Promise<UIWorldRefreshOutcome>
  readonly resolve: (outcome: UIWorldRefreshOutcome) => void
  settled: boolean
}

const UIWORLD_SUBSCRIPTION_TYPES: readonly PetEventType[] = [
  'route:changed',
  'page:activated',
  'page:deactivated',
]

export class UIWorldObserver implements PetRuntimeCapability, UIWorldGeometryReadPort {
  private readonly events: PetEventBus
  private readonly flags: Pick<PetFeatureFlags, 'getFlag'>
  private readonly getRoute: () => RouteDescriptor
  private readonly getRuntimeState: () => PetRuntimeState
  private readonly getPetEnabled?: () => boolean
  private readonly now: () => number
  private readonly docOverride: Document | null | undefined
  private readonly winOverride: Window | null | undefined
  private readonly resizeObserverCtorOverride: typeof ResizeObserver | null | undefined
  private readonly intersectionObserverCtorOverride: typeof IntersectionObserver | null | undefined
  private readonly setTimeoutFn?: (handler: () => void, delayMs: number) => unknown
  private readonly clearTimeoutFn?: (handle: unknown) => void

  private disposed = false
  private pageActive = false
  private activeMode: UIWorldRouteMode = 'disabled'
  private routeMode: UIWorldRouteMode = 'disabled'
  private eventRoutePath: string | null = null
  private hidden = false
  private pageEpoch = 0
  private revision = 0
  // gateEpoch 在完整 teardown（关闭/暂停/开关关闭等）递增，隔离旧事件/可见性回调
  private gateEpoch = 0
  // observationGeneration 在 DOM 观察器/监听器重建时递增，隔离旧 RO/IO/scroll/resize/timer 回调
  private observationGeneration = 0
  private snapshot: UIWorldSnapshot | null = null
  private refreshTimer: unknown | null = null
  private demandFlight: DemandRefreshFlight | null = null
  private refreshRequestSequence = 0
  private lastDemandStartedAt: number | null = null
  private demandCooldownUntil = 0

  private readonly subscriptions = new Map<PetEventType, () => void>()

  // 以下 DOM 引用仅存在于当前活动页生命周期，页面失活/隐藏/暂停/关闭/销毁时全部清空
  private layoutRoot: Element | null = null
  private regionElements: Element[] = []
  private regionMarkers = new Map<Element, UIWorldValidatedMarker>()
  private ioRatios = new Map<Element, number>()
  private resizeObserver: ResizeObserver | null = null
  private intersectionObserver: IntersectionObserver | null = null
  private readonly scrollTargets = new Set<Element>()
  private readonly scrollListeners = new Map<Element, EventListener>()
  private resizeWindow: Window | null = null
  private resizeListener: EventListener | null = null
  private visibilityDoc: Document | null = null
  private visibilityListener: EventListener | null = null

  constructor(options: UIWorldObserverOptions) {
    this.events = options.events
    this.flags = options.flags
    this.getRoute = options.getRoute
    this.getRuntimeState = options.getRuntimeState
    this.getPetEnabled = options.getPetEnabled
    this.now = options.now ?? (() => Date.now())
    this.docOverride = options.doc
    this.winOverride = options.win
    this.resizeObserverCtorOverride = options.ResizeObserverCtor
    this.intersectionObserverCtorOverride = options.IntersectionObserverCtor
    this.setTimeoutFn = options.setTimeoutFn
    this.clearTimeoutFn = options.clearTimeoutFn
  }

  /* ================= PetRuntimeCapability 生命周期 ================= */

  /** 按 Runtime 状态、uiWorldGeometry 开关、路由/页面策略同步；幂等，不创建持续扫描。 */
  sync(): void {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }

    const route = this.safeCurrentRoute()
    this.eventRoutePath = null
    const mode = resolveUIWorldRouteMode(route.routePath)
    this.routeMode = mode
    this.syncEventSubscriptions(mode)
    this.hidden = this.isDocumentHidden()

    if (mode === 'disabled') {
      this.deactivatePage()
      return
    }

    if (this.hidden) {
      if (!this.pageActive || this.activeMode !== mode) {
        this.activatePage(mode)
      } else {
        this.detachDomObservation()
        this.cancelRefresh('hidden')
        this.snapshot = null
        this.ensureVisibilityListener()
      }
      return
    }

    if (!this.pageActive || this.activeMode !== mode) {
      this.activatePage(mode)
      return
    }
    if (!this.snapshot) this.scheduleRefresh()
  }

  /** Runtime 暂停：释放全部监听/观察器/快照/DOM 引用；不触碰其他 Runtime 能力。 */
  pause(): void {
    if (this.disposed) return
    this.teardownAll()
  }

  /** Runtime 销毁/卸载：彻底清理并幂等；之后快照始终为 null。 */
  dispose(): void {
    if (this.disposed) return
    this.disposed = true
    this.teardownAll()
  }

  /* ================= 窄只读接口 ================= */

  /** 受控按需刷新：仅 Host Refresh Proxy 调用；复用现有 100ms 合并 timer，不新建第二套 timer。 */
  requestRefresh(): UIWorldRefreshTicket {
    if (this.disposed) return { accepted: false, reason: 'disposed' }
    if (!this.isRuntimeAndFeatureActive()) return { accepted: false, reason: 'inactive' }
    if (!this.pageActive) return { accepted: false, reason: 'inactive' }
    if (this.hidden || this.isDocumentHidden()) return { accepted: false, reason: 'hidden' }
    const routePath = this.eventRoutePath ?? this.safeCurrentRoute().routePath
    const mode = resolveUIWorldRouteMode(routePath)
    this.routeMode = mode
    if (mode === 'disabled') return { accepted: false, reason: 'route-disabled' }

    if (this.demandFlight && !this.demandFlight.settled) {
      return this.ticketForFlight(this.demandFlight, true)
    }
    if (this.refreshTimer !== null) {
      const flight = this.createDemandFlight()
      this.demandFlight = flight
      return this.ticketForFlight(flight, true)
    }

    const now = this.safeNow()
    if (now < this.demandCooldownUntil) return { accepted: false, reason: 'cooldown' }
    if (
      this.lastDemandStartedAt !== null
      && now - this.lastDemandStartedAt < UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS
    ) {
      return { accepted: false, reason: 'rate-limited' }
    }

    const flight = this.createDemandFlight()
    this.demandFlight = flight
    let scheduled = false
    try {
      scheduled = this.scheduleRefresh()
    } catch {
      scheduled = false
    }
    if (!scheduled) {
      this.settleDemandFlight(flight, {
        status: 'failed',
        requestId: flight.requestId,
        reason: 'error',
      })
      return { accepted: false, reason: this.disposed ? 'disposed' : 'inactive' }
    }
    this.lastDemandStartedAt = now
    return this.ticketForFlight(flight, false)
  }

  /** 返回最新一份不可变纯数据快照；默认关闭/暂停/销毁/隐藏/不可用时为 null。 */
  getSnapshot(): UIWorldSnapshot | null {
    if (this.disposed) return null
    if (!this.isRuntimeAndFeatureActive()) return null
    if (!this.pageActive || this.hidden) return null
    return this.snapshot
  }

  /** 当前快照版本号；仅内存整数，不读取 DOM。 */
  getRevision(): number {
    return this.revision
  }

  /** 安全诊断（无几何内容/DOM 引用/文本），供生命周期/泄漏测试与 DEV 诊断。 */
  getDiagnostics(): UIWorldObserverDiagnostics {
    return {
      active: this.isRuntimeAndFeatureActive() && this.pageActive && !this.hidden,
      disposed: this.disposed,
      featureEnabled: this.safeFlag(),
      runtimeRunning: this.safeRuntimeRunning(),
      petEnabled: this.safePetEnabled(),
      routeMode: this.routeMode,
      pageActive: this.pageActive,
      hidden: this.hidden,
      pageEpoch: this.pageEpoch,
      revision: this.revision,
      hasSnapshot: this.snapshot !== null,
      regionCount: this.snapshot ? this.snapshot.regions.length : this.regionElements.length,
      eventSubscriptions: this.subscriptions.size,
      resizeObserverActive: this.resizeObserver !== null,
      intersectionObserverActive: this.intersectionObserver !== null,
      scrollListenerCount: this.scrollTargets.size,
      resizeListenerActive: this.resizeWindow !== null,
      visibilityListenerActive: this.visibilityDoc !== null,
      pendingRefresh: this.refreshTimer !== null,
    }
  }

  /* ================= 内部状态与安全访问 ================= */

  private safeFlag(): boolean {
    try {
      return this.flags.getFlag('uiWorldGeometry') === true
    } catch {
      return false
    }
  }

  private safeRuntimeRunning(): boolean {
    try {
      return this.getRuntimeState() === 'running'
    } catch {
      return false
    }
  }

  private safePetEnabled(): boolean {
    if (!this.getPetEnabled) return true
    try {
      return this.getPetEnabled() === true
    } catch {
      return false
    }
  }

  private isRuntimeAndFeatureActive(): boolean {
    if (this.disposed) return false
    return this.safeFlag() && this.safeRuntimeRunning() && this.safePetEnabled()
  }

  private safeCurrentRoute(): RouteDescriptor {
    try {
      const route = this.getRoute()
      if (route && typeof route.routePath === 'string') {
        return {
          routeName: typeof route.routeName === 'string' ? route.routeName : null,
          routePath: route.routePath,
        }
      }
    } catch {
      // 路由读取异常按未匹配处理
    }
    return { routeName: null, routePath: '/__unmatched__' }
  }

  private extractEventRoutePath(payload: unknown): string | null {
    if (typeof payload !== 'object' || payload === null) return null
    const raw = (payload as { routePath?: unknown }).routePath
    if (typeof raw !== 'string' || raw.length === 0) return null
    return raw.slice(0, 160)
  }

  private routePathForEvent(payload: unknown): string {
    const eventPath = this.extractEventRoutePath(payload)
    if (eventPath !== null) {
      this.eventRoutePath = eventPath
      return eventPath
    }
    const route = this.safeCurrentRoute()
    this.eventRoutePath = route.routePath
    return route.routePath
  }

  private getDoc(): Document | null {
    if (this.docOverride !== undefined) return this.docOverride
    return typeof document !== 'undefined' ? document : null
  }

  private getWin(): Window | null {
    if (this.winOverride !== undefined) return this.winOverride
    return typeof window !== 'undefined' ? window : null
  }

  private isDocumentHidden(): boolean {
    const doc = this.getDoc()
    if (!doc) return true
    try {
      return doc.visibilityState === 'hidden' || doc.hidden === true
    } catch {
      return true
    }
  }

  private resolveResizeObserverCtor(): typeof ResizeObserver | null {
    if (this.resizeObserverCtorOverride !== undefined) return this.resizeObserverCtorOverride
    return typeof ResizeObserver !== 'undefined' ? ResizeObserver : null
  }

  private resolveIntersectionObserverCtor(): typeof IntersectionObserver | null {
    if (this.intersectionObserverCtorOverride !== undefined) return this.intersectionObserverCtorOverride
    return typeof IntersectionObserver !== 'undefined' ? IntersectionObserver : null
  }

  private setTimer(handler: () => void, delayMs: number): unknown {
    if (this.setTimeoutFn) return this.setTimeoutFn(handler, delayMs)
    return setTimeout(handler, delayMs)
  }

  private clearTimer(handle: unknown): void {
    if (this.clearTimeoutFn) {
      this.clearTimeoutFn(handle)
      return
    }
    clearTimeout(handle as ReturnType<typeof setTimeout>)
  }

  /* ================= EventBus 订阅 ================= */

  private syncEventSubscriptions(mode: UIWorldRouteMode): void {
    if (!this.isRuntimeAndFeatureActive()) {
      this.removeAllEventSubscriptions()
      return
    }
    this.ensureSubscription('route:changed', this.handleRouteChanged)
    if (mode === 'disabled') {
      this.removeSubscription('page:activated')
      this.removeSubscription('page:deactivated')
    } else {
      this.ensureSubscription('page:activated', this.handlePageActivated)
      this.ensureSubscription('page:deactivated', this.handlePageDeactivated)
    }
  }

  private ensureSubscription(type: PetEventType, handler: (payload: unknown) => void): void {
    if (this.subscriptions.has(type)) return
    const epoch = this.gateEpoch
    const guarded = (payload: unknown): void => {
      if (this.disposed || epoch !== this.gateEpoch) return
      handler(payload)
    }
    try {
      const unsubscribe = this.events.on(type, guarded)
      this.subscriptions.set(type, unsubscribe)
    } catch {
      // 订阅失败不保留半注册状态
    }
  }

  private removeSubscription(type: PetEventType): void {
    const unsubscribe = this.subscriptions.get(type)
    if (!unsubscribe) return
    this.subscriptions.delete(type)
    try {
      unsubscribe()
    } catch {
      // 取消订阅异常隔离
    }
  }

  private removeAllEventSubscriptions(): void {
    for (const type of UIWORLD_SUBSCRIPTION_TYPES) this.removeSubscription(type)
    for (const type of Array.from(this.subscriptions.keys())) this.removeSubscription(type)
  }

  /* ================= 路由/页面事件处理 ================= */

  private readonly handleRouteChanged = (payload: unknown): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    const routePath = this.routePathForEvent(payload)
    const mode = resolveUIWorldRouteMode(routePath)
    this.routeMode = mode
    this.syncEventSubscriptions(mode)
    // 路由 afterEach 时旧页 DOM 可能仍在，必须先清空旧页快照/观察器，等待新页 page:activated 后再解析
    this.deactivatePage()
    this.hidden = this.isDocumentHidden()
    if (mode === 'disabled') return
    // 仅等待 page:activated 触发页面级延迟解析；不在此处读取 DOM
  }

  private readonly handlePageActivated = (payload: unknown): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    const routePath = this.routePathForEvent(payload)
    const mode = resolveUIWorldRouteMode(routePath)
    this.routeMode = mode
    this.syncEventSubscriptions(mode)
    if (mode === 'disabled') {
      this.deactivatePage()
      return
    }
    if (!this.pageActive || this.activeMode !== mode) {
      this.activatePage(mode)
      return
    }
    if (!this.hidden && !this.snapshot) this.scheduleRefresh()
  }

  private readonly handlePageDeactivated = (): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    this.deactivatePage()
    this.hidden = this.isDocumentHidden()
  }

  private readonly handleVisibilityChange = (): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    const hiddenNow = this.isDocumentHidden()
    if (hiddenNow) {
      this.hidden = true
      this.cancelRefresh('hidden')
      this.detachDomObservation()
      this.snapshot = null
      return
    }
    this.hidden = false
    if (!this.pageActive) return
    const routePath = this.eventRoutePath ?? this.safeCurrentRoute().routePath
    const mode = resolveUIWorldRouteMode(routePath)
    this.routeMode = mode
    if (mode === 'disabled') {
      this.deactivatePage()
      return
    }
    if (this.activeMode !== mode) {
      this.activatePage(mode)
      return
    }
    this.ensureResizeListener()
    this.scheduleRefresh()
  }

  private activatePage(mode: UIWorldRouteMode): void {
    if (this.disposed || !this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    this.deactivatePage()
    this.pageActive = true
    this.activeMode = mode
    this.pageEpoch += 1
    this.hidden = this.isDocumentHidden()
    if (!this.getDoc()) {
      this.pageActive = false
      this.activeMode = 'disabled'
      return
    }
    this.ensureVisibilityListener()
    if (!this.hidden) {
      this.ensureResizeListener()
      this.scheduleRefresh()
    }
  }

  private deactivatePage(): void {
    this.cancelRefresh('page-change')
    this.detachDomObservation()
    this.removeVisibilityListener()
    this.snapshot = null
    this.pageActive = false
    this.activeMode = 'disabled'
  }

  private teardownAll(): void {
    this.gateEpoch += 1
    this.cancelRefresh(this.disposed ? 'disposed' : 'teardown')
    this.removeAllEventSubscriptions()
    this.removeVisibilityListener()
    this.detachDomObservation()
    this.snapshot = null
    this.eventRoutePath = null
    this.pageActive = false
    this.activeMode = 'disabled'
    this.routeMode = 'disabled'
    this.hidden = false
  }

  /* ================= 监听器与观察器管理 ================= */

  private ensureVisibilityListener(): void {
    const doc = this.getDoc()
    if (!doc || this.visibilityDoc) return
    const epoch = this.gateEpoch
    const listener: EventListener = () => {
      if (this.disposed || epoch !== this.gateEpoch) return
      this.handleVisibilityChange()
    }
    try {
      doc.addEventListener('visibilitychange', listener, { passive: true } as AddEventListenerOptions)
      this.visibilityDoc = doc
      this.visibilityListener = listener
    } catch {
      this.visibilityDoc = null
      this.visibilityListener = null
    }
  }

  private removeVisibilityListener(): void {
    const doc = this.visibilityDoc
    if (!doc) return
    const listener = this.visibilityListener ?? (this.handleVisibilityChange as EventListener)
    this.visibilityDoc = null
    this.visibilityListener = null
    try {
      doc.removeEventListener('visibilitychange', listener, { passive: true } as EventListenerOptions)
    } catch {
      // 监听移除异常隔离
    }
  }

  private ensureResizeListener(): void {
    const win = this.getWin()
    if (!win || this.resizeWindow) return
    const generation = this.observationGeneration
    const listener: EventListener = () => {
      if (this.disposed || generation !== this.observationGeneration) return
      this.handleWindowResize()
    }
    try {
      win.addEventListener('resize', listener, { passive: true } as AddEventListenerOptions)
      this.resizeWindow = win
      this.resizeListener = listener
    } catch {
      this.resizeWindow = null
      this.resizeListener = null
    }
  }

  private removeResizeListener(): void {
    const win = this.resizeWindow
    if (!win) return
    const listener = this.resizeListener ?? (this.handleWindowResize as EventListener)
    this.resizeWindow = null
    this.resizeListener = null
    try {
      win.removeEventListener('resize', listener, { passive: true } as EventListenerOptions)
    } catch {
      // 监听移除异常隔离
    }
  }

  private readonly handleWindowResize = (): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    if (!this.pageActive || this.hidden) return
    this.scheduleRefresh()
  }

  private readonly handleScroll = (): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    if (!this.pageActive || this.hidden) return
    this.scheduleRefresh()
  }

  private readonly handleResizeObserver = (): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    if (!this.pageActive || this.hidden) return
    this.scheduleRefresh()
  }

  private readonly handleIntersection = (entries: IntersectionObserverEntry[]): void => {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    if (!this.pageActive || this.hidden) return
    if (!Array.isArray(entries)) return
    let changed = false
    for (const entry of entries) {
      if (!entry) continue
      const target = entry.target
      if (!target || !this.regionMarkers.has(target)) continue
      const rawRatio = entry.intersectionRatio
      const ratio = typeof rawRatio === 'number' && Number.isFinite(rawRatio)
        ? Math.max(0, Math.min(1, rawRatio))
        : (entry.isIntersecting ? 1 : 0)
      const previous = this.ioRatios.get(target)
      if (previous !== ratio) {
        this.ioRatios.set(target, ratio)
        changed = true
      }
    }
    if (changed) this.scheduleRefresh()
  }

  private disconnectResizeObserver(): void {
    if (!this.resizeObserver) return
    const ro = this.resizeObserver
    this.resizeObserver = null
    try {
      ro.disconnect()
    } catch {
      // 断开观察器异常隔离
    }
  }

  private disconnectIntersectionObserver(): void {
    if (!this.intersectionObserver) return
    const io = this.intersectionObserver
    this.intersectionObserver = null
    try {
      io.disconnect()
    } catch {
      // 断开观察器异常隔离
    }
  }

  private removeScrollListeners(): void {
    if (this.scrollTargets.size === 0) return
    for (const target of Array.from(this.scrollTargets)) {
      const listener = this.scrollListeners.get(target) ?? (this.handleScroll as EventListener)
      try {
        target.removeEventListener('scroll', listener, { passive: true } as EventListenerOptions)
      } catch {
        // 监听移除异常隔离
      }
    }
    this.scrollTargets.clear()
    this.scrollListeners.clear()
  }

  /** 清除当前页面全部 DOM 观察器/滚动/resize 监听及 DOM 引用；可幂等重复调用。 */
  private detachDomObservation(): void {
    this.observationGeneration += 1
    this.disconnectResizeObserver()
    this.disconnectIntersectionObserver()
    this.removeScrollListeners()
    this.removeResizeListener()
    this.layoutRoot = null
    this.regionElements = []
    this.regionMarkers.clear()
    this.ioRatios.clear()
  }

  private createDemandFlight(): DemandRefreshFlight {
    this.refreshRequestSequence += 1
    const requestId = this.refreshRequestSequence
    let resolveFn!: (outcome: UIWorldRefreshOutcome) => void
    const completion = new Promise<UIWorldRefreshOutcome>((resolve) => {
      resolveFn = resolve
    })
    return { requestId, completion, resolve: resolveFn, settled: false }
  }

  private ticketForFlight(flight: DemandRefreshFlight, coalesced: boolean): UIWorldRefreshTicket {
    return {
      accepted: true,
      coalesced,
      requestId: flight.requestId,
      completion: flight.completion,
    }
  }

  private safeNow(): number {
    try {
      const value = this.now()
      return typeof value === 'number' && Number.isFinite(value) ? value : Date.now()
    } catch {
      return Date.now()
    }
  }

  private settleDemandFlight(flight: DemandRefreshFlight, outcome: UIWorldRefreshOutcome): void {
    if (flight.settled) return
    if (this.demandFlight === flight) this.demandFlight = null
    flight.settled = true
    if (outcome.status === 'failed') {
      this.demandCooldownUntil = this.safeNow() + UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS
    }
    try {
      flight.resolve(outcome)
    } catch {
      // Promise resolver 异常隔离
    }
  }

  private cancelDemandFlight(reason: UIWorldRefreshCancelReason): void {
    const flight = this.demandFlight
    if (!flight) return
    if (this.demandFlight === flight) this.demandFlight = null
    if (flight.settled) return
    this.settleDemandFlight(flight, {
      status: 'cancelled',
      requestId: flight.requestId,
      reason,
    })
  }

  private scheduleRefresh(): boolean {
    if (this.disposed) return false
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return false
    }
    if (!this.pageActive || this.hidden) return false
    if (this.refreshTimer !== null) return true
    const generation = this.observationGeneration
    const handle = this.setTimer(() => {
      if (this.refreshTimer !== handle) return
      this.refreshTimer = null
      if (this.disposed || generation !== this.observationGeneration) {
        this.cancelDemandFlight(this.disposed ? 'disposed' : 'teardown')
        return
      }
      this.flush()
    }, UIWORLD_UPDATE_DELAY_MS)
    this.refreshTimer = handle
    return true
  }

  private cancelRefresh(reason: UIWorldRefreshCancelReason = 'teardown'): void {
    if (this.refreshTimer !== null) {
      const handle = this.refreshTimer
      this.refreshTimer = null
      this.clearTimer(handle)
    }
    this.cancelDemandFlight(reason)
  }

  /* ================= DOM 解析与观察器绑定 ================= */

  private findLayoutRoot(doc: Document): Element | null {
    try {
      const marked = doc.querySelector(`[${UIWORLD_ATTR_ID}="${UIWORLD_LAYOUT_REGION_ID}"]`)
      if (marked && marked.nodeType === 1) return marked
      const fallback = doc.querySelector('.d-shell > .d-body > .main') || doc.querySelector('.main')
      if (fallback && fallback.nodeType === 1) return fallback
    } catch {
      // DOM 查询异常安全退化
    }
    return null
  }

  /**
   * 在活动页面布局根内解析显式白名单标记。
   * 仅对通过永久排除/taint 检查的标记元素读取固定安全属性；排除元素零读取、零测量。
   */
  private collectApprovedRegions(layoutRoot: Element): ApprovedRegionItem[] {
    let nodes: Element[] = []
    try {
      nodes = Array.from(layoutRoot.querySelectorAll(`[${UIWORLD_ATTR_ID}]`))
    } catch {
      return []
    }
    const validated: ApprovedRegionItem[] = []
    const idCounts = new Map<string, number>()
    for (const el of nodes) {
      if (el === layoutRoot) continue
      const marker = parseUIWorldMarker(el)
      if (!marker) continue
      validated.push({ el, marker })
      idCounts.set(marker.regionId, (idCounts.get(marker.regionId) || 0) + 1)
    }
    const approved: ApprovedRegionItem[] = []
    for (const item of validated) {
      if (idCounts.get(item.marker.regionId) !== 1) continue
      approved.push(item)
      if (approved.length >= UIWORLD_MAX_REGIONS) break
    }
    return approved
  }

  private updateDomObservation(layoutRoot: Element | null, approved: ApprovedRegionItem[]): void {
    const nextElements = approved.map((item) => item.el)
    const sameLayout = this.layoutRoot === layoutRoot
    const sameRegions = sameLayout
      && this.regionElements.length === nextElements.length
      && approved.every((item, index) => {
        if (this.regionElements[index] !== item.el) return false
        const existing = this.regionMarkers.get(item.el)
        return !!existing
          && existing.regionId === item.marker.regionId
          && existing.kind === item.marker.kind
      })

    if (!sameLayout || !sameRegions) {
      this.detachDomObservation()
      this.layoutRoot = layoutRoot
      this.regionElements = nextElements
      this.regionMarkers = new Map(approved.map((item) => [item.el, item.marker]))
      this.ioRatios = new Map()
      if (layoutRoot) this.setupDomObservation(layoutRoot, approved)
      return
    }
    if (layoutRoot) this.ensureResizeListener()
  }

  private setupDomObservation(layoutRoot: Element, approved: ApprovedRegionItem[]): void {
    this.ensureResizeListener()
    const generation = this.observationGeneration

    const ResizeObserverCtor = this.resolveResizeObserverCtor()
    if (ResizeObserverCtor) {
      try {
        const ro = new ResizeObserverCtor(() => {
          if (this.disposed || generation !== this.observationGeneration) return
          this.handleResizeObserver()
        })
        ro.observe(layoutRoot)
        for (const item of approved) ro.observe(item.el)
        this.resizeObserver = ro
      } catch {
        this.resizeObserver = null
      }
    }

    if (approved.length > 0) {
      const IntersectionObserverCtor = this.resolveIntersectionObserverCtor()
      if (IntersectionObserverCtor) {
        try {
          const io = new IntersectionObserverCtor(
            (entries: IntersectionObserverEntry[]) => {
              if (this.disposed || generation !== this.observationGeneration) return
              this.handleIntersection(entries)
            },
            { root: null, rootMargin: '0px', threshold: [0, 0.01, 1] },
          )
          for (const item of approved) io.observe(item.el)
          this.intersectionObserver = io
        } catch {
          this.intersectionObserver = null
        }
      }
    }

    // 限域 passive scroll：仅绑定布局根与授权区域到布局根之间的祖先链，不绑定 document/window capture
    const targets = new Set<Element>()
    targets.add(layoutRoot)
    for (const item of approved) {
      let current: Element | null = item.el
      while (current) {
        targets.add(current)
        if (current === layoutRoot) break
        current = current.parentElement
      }
    }
    for (const target of targets) {
      if (this.scrollTargets.has(target)) continue
      const listener: EventListener = () => {
        if (this.disposed || generation !== this.observationGeneration) return
        this.handleScroll()
      }
      try {
        target.addEventListener('scroll', listener, { passive: true } as AddEventListenerOptions)
        this.scrollTargets.add(target)
        this.scrollListeners.set(target, listener)
      } catch {
        // 单个滚动监听绑定失败不影响其他目标
      }
    }
  }

  /* ================= 快照计算 ================= */

  private flush(): void {
    const flight = this.demandFlight
    const baseRevision = this.revision
    let failed = false
    try {
      this.flushInternal()
    } catch {
      failed = true
    }
    this.settleFlightAfterFlush(flight, baseRevision, failed)
  }

  private settleFlightAfterFlush(
    flight: DemandRefreshFlight | null,
    baseRevision: number,
    failed: boolean,
  ): void {
    if (!flight || flight.settled) return
    if (failed) {
      this.settleDemandFlight(flight, {
        status: 'failed',
        requestId: flight.requestId,
        reason: 'error',
      })
      return
    }
    if (this.disposed) {
      this.settleDemandFlight(flight, {
        status: 'cancelled',
        requestId: flight.requestId,
        reason: 'disposed',
      })
      return
    }
    if (!this.pageActive) {
      this.settleDemandFlight(flight, {
        status: 'cancelled',
        requestId: flight.requestId,
        reason: 'page-change',
      })
      return
    }
    if (this.hidden) {
      this.settleDemandFlight(flight, {
        status: 'cancelled',
        requestId: flight.requestId,
        reason: 'hidden',
      })
      return
    }
    if (this.revision > baseRevision && this.snapshot) {
      const snapshot = this.snapshot
      this.settleDemandFlight(flight, {
        status: 'refreshed',
        requestId: flight.requestId,
        revision: snapshot.revision,
        pageEpoch: snapshot.pageEpoch,
        capturedAt: snapshot.capturedAt,
      })
      return
    }
    this.settleDemandFlight(flight, {
      status: 'failed',
      requestId: flight.requestId,
      reason: 'no-layout',
    })
  }

  private flushInternal(): void {
    if (this.disposed) return
    if (!this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    if (!this.pageActive || this.hidden) return
    const doc = this.getDoc()
    const win = this.getWin()
    if (!doc || !win) {
      this.deactivatePage()
      return
    }
    const liveRoutePath = this.safeCurrentRoute().routePath
    const routePath = this.eventRoutePath ?? liveRoutePath
    const mode = resolveUIWorldRouteMode(routePath)
    this.routeMode = mode
    if (mode === 'disabled') {
      this.eventRoutePath = null
      this.deactivatePage()
      this.syncEventSubscriptions('disabled')
      return
    }
    if (mode !== this.activeMode) {
      this.eventRoutePath = null
      this.activatePage(mode)
      return
    }
    this.eventRoutePath = null
    if (this.isDocumentHidden()) {
      this.hidden = true
      this.cancelRefresh('hidden')
      this.detachDomObservation()
      this.snapshot = null
      return
    }

    const viewport = this.readViewport(win, doc)
    const viewportRect: UIWorldRect = { x: 0, y: 0, width: viewport.width, height: viewport.height }
    const layoutRoot = this.findLayoutRoot(doc)
    const approved = layoutRoot && mode === 'whitelist' ? this.collectApprovedRegions(layoutRoot) : []
    this.updateDomObservation(layoutRoot, approved)

    let layoutRaw: UIWorldRect | null = null
    if (layoutRoot) {
      const measuredLayout = this.measureElementRect(layoutRoot)
      if (measuredLayout) layoutRaw = intersectUIWorldRects(measuredLayout, viewportRect)
    }
    const contentArea = layoutRaw ? quantizeUIWorldRect(layoutRaw) : null

    const regions: UIWorldRegion[] = []
    if (mode === 'whitelist' && layoutRoot && layoutRaw && contentArea) {
      for (const item of approved) {
        if (regions.length >= UIWORLD_MAX_REGIONS) break
        const el = item.el
        const ratio = this.ioRatios.get(el)
        if (typeof ratio === 'number' && ratio <= 0) continue

        let cs: CSSStyleDeclaration | null = null
        try {
          cs = win.getComputedStyle(el)
        } catch {
          cs = null
        }
        if (!cs || cs.display === 'none' || cs.visibility === 'hidden' || cs.visibility === 'collapse') continue

        const raw = this.measureElementRect(el)
        if (!raw) continue
        const clipped = intersectUIWorldRects(raw, layoutRaw)
        if (!clipped) continue
        const quantized = quantizeUIWorldRect(clipped)
        if (!quantized) continue

        const clippedByBounds = isUIWorldRectClipped(raw, layoutRaw)
        const clipState: UIWorldClipState = (typeof ratio === 'number' && ratio < 0.999) || clippedByBounds
          ? 'partial'
          : 'visible'
        regions.push({
          regionId: item.marker.regionId,
          kind: item.marker.kind,
          rect: quantized,
          clipState,
        })
      }
    }

    let contentScrollMoved = false
    if (layoutRoot) {
      try {
        contentScrollMoved = layoutRoot.scrollTop > 0 || layoutRoot.scrollLeft > 0
      } catch {
        contentScrollMoved = false
      }
    }

    if (this.disposed || !this.isRuntimeAndFeatureActive()) {
      this.teardownAll()
      return
    }
    const nextRevision = this.revision + 1
    const nextSnapshot = freezeUIWorldSnapshot({
      schemaVersion: UIWORLD_SCHEMA_VERSION,
      revision: nextRevision,
      pageEpoch: this.pageEpoch,
      capturedAt: this.now(),
      viewport: { width: viewport.width, height: viewport.height },
      contentArea,
      contentScrollMoved,
      regions,
    })
    this.revision = nextRevision
    this.snapshot = nextSnapshot
  }

  private readViewport(win: Window, doc: Document): { width: number; height: number } {
    let width = 0
    let height = 0
    try {
      width = typeof win.innerWidth === 'number' && Number.isFinite(win.innerWidth)
        ? win.innerWidth
        : doc.documentElement?.clientWidth ?? 0
      height = typeof win.innerHeight === 'number' && Number.isFinite(win.innerHeight)
        ? win.innerHeight
        : doc.documentElement?.clientHeight ?? 0
    } catch {
      width = 0
      height = 0
    }
    return {
      width: Math.max(0, Math.round(width)),
      height: Math.max(0, Math.round(height)),
    }
  }

  /** 读取元素自身 client CSS px 矩形并立即转换为纯数字；不保存 DOMRect 对象。 */
  private measureElementRect(el: Element): UIWorldRect | null {
    try {
      const rect = el.getBoundingClientRect()
      if (!rect) return null
      const x = Number(rect.left)
      const y = Number(rect.top)
      const width = Number(rect.width)
      const height = Number(rect.height)
      if (!Number.isFinite(x) || !Number.isFinite(y) || !Number.isFinite(width) || !Number.isFinite(height)) return null
      if (width <= 0 || height <= 0) return null
      return { x, y, width, height }
    } catch {
      return null
    }
  }
}

