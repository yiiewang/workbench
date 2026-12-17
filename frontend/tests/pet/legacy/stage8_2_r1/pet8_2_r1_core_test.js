(async () => {
  const checks = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail })
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
  const proto = Document.prototype
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(proto, 'hidden')
  const visibilityDescriptor = Object.getOwnPropertyDescriptor(proto, 'visibilityState')

  let fixtureRoot = null
  const makeFixture = (children = '') => {
    if (!fixtureRoot) {
      fixtureRoot = document.createElement('div')
      fixtureRoot.id = 'pet82-r1-fixture-root'
      fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99999;background:#fff;'
      document.body.appendChild(fixtureRoot)
    }
    fixtureRoot.innerHTML = `
      <div class="d-shell" style="width:800px;height:600px;display:flex;flex-direction:column;position:relative;overflow:hidden;">
        <div class="d-body" style="flex:1;min-height:0;display:flex;position:relative;">
          <div class="main" data-living-pet-world-id="layout-main-content" data-living-pet-role="container"
            style="position:relative;width:800px;height:600px;flex:1;min-height:0;overflow:auto;">
            ${children}
          </div>
        </div>
      </div>`
    return fixtureRoot.querySelector('.main')
  }
  const clearFixture = () => { if (fixtureRoot) fixtureRoot.innerHTML = '' }
  const SAFE_CARD = '<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>'

  const listenerTracker = (() => {
    const origAdd = EventTarget.prototype.addEventListener
    const origRemove = EventTarget.prototype.removeEventListener
    const trackedTypes = new Set(['scroll', 'resize', 'visibilitychange'])
    const active = new Map()
    const addTo = (target, type, listener) => {
      let byType = active.get(target)
      if (!byType) { byType = new Map(); active.set(target, byType) }
      let set = byType.get(type)
      if (!set) { set = new Set(); byType.set(type, set) }
      set.add(listener)
    }
    const removeFrom = (target, type, listener) => {
      const byType = active.get(target)
      const set = byType && byType.get(type)
      if (set) set.delete(listener)
    }
    EventTarget.prototype.addEventListener = function (type, listener, options) {
      if (trackedTypes.has(type)) addTo(this, type, listener)
      return origAdd.call(this, type, listener, options)
    }
    EventTarget.prototype.removeEventListener = function (type, listener, options) {
      if (trackedTypes.has(type)) removeFrom(this, type, listener)
      return origRemove.call(this, type, listener, options)
    }
    const stats = () => {
      const out = { scroll: 0, resize: 0, visibilitychange: 0 }
      for (const byType of active.values()) {
        for (const type of trackedTypes) {
          const set = byType.get(type)
          if (set) out[type] += set.size
        }
      }
      return out
    }
    const reset = () => active.clear()
    const restore = () => {
      EventTarget.prototype.addEventListener = origAdd
      EventTarget.prototype.removeEventListener = origRemove
    }
    return { stats, reset, restore }
  })()

  class FakeStorage {
    constructor(initial = {}) { this.data = new Map(Object.entries(initial)) }
    getItem(k) { return this.data.has(k) ? this.data.get(k) : null }
    setItem(k, v) { this.data.set(k, String(v)) }
  }

  const createTimerSpy = () => {
    let nextId = 0
    const pending = new Map()
    const history = []
    const setTimeoutFn = (fn, ms) => {
      const handle = { id: ++nextId }
      const record = { handle, fn, ms, cleared: false }
      pending.set(handle, record)
      history.push(record)
      return handle
    }
    const clearTimeoutFn = (handle) => {
      const record = pending.get(handle)
      if (record) {
        record.cleared = true
        pending.delete(handle)
      }
    }
    const runAll = () => {
      let guard = 0
      while (pending.size > 0 && guard++ < 5) {
        for (const [handle, record] of Array.from(pending.entries())) {
          pending.delete(handle)
          record.fn()
        }
      }
    }
    return { setTimeoutFn, clearTimeoutFn, pending, history, runAll }
  }

  const createObserverSpy = () => {
    const instances = []
    class SpyObserver {
      constructor(cb) {
        this.cb = cb
        this.targets = []
        this.active = true
        this.disconnectCount = 0
        instances.push(this)
      }
      observe(el) { this.targets.push(el) }
      unobserve(el) { this.targets = this.targets.filter((x) => x !== el) }
      disconnect() { this.disconnectCount += 1; this.active = false }
    }
    return { Ctor: SpyObserver, instances, activeCount: () => instances.filter((i) => i.active).length }
  }

  try {
    const { PetEventBus } = await import('/src/platform/events')
    const { PetFeatureFlags } = await import('/src/living-pet/runtime/FeatureFlags')
    const { UIWorldObserver } = await import('/src/living-pet/world/UIWorldObserver.ts')
    const { createPetLayerAdapter } = await import('/src/living-pet/adapter/PetLayerAdapter.ts')
    const {
      registerPetLayerAdapter, unregisterPetLayerAdapter, getPetLayerAdapter, hasPetLayerAdapter,
      subscribePetLayerAdapter,
    } = await import('/src/living-pet/adapter/registry.ts')
    const {
      ensurePetRuntimeHost, destroyPetRuntimeHost, getPetRuntimeHost,
    } = await import('/src/living-pet/runtime/PetRuntimeHost.ts')

    const createHarness = (opts = {}) => {
      const events = new PetEventBus()
      const flags = new PetFeatureFlags({ storage: new FakeStorage() })
      if (opts.flag !== false) flags.setFlag('uiWorldGeometry', true)
      const state = {
        runtime: opts.runtime ?? 'running',
        route: { routeName: null, routePath: opts.route ?? '/' },
        petEnabled: opts.petEnabled !== false,
      }
      const timer = createTimerSpy()
      const ro = createObserverSpy()
      const io = createObserverSpy()
      const observer = new UIWorldObserver({
        events,
        flags,
        getRoute: () => state.route,
        getRuntimeState: () => state.runtime,
        getPetEnabled: () => state.petEnabled,
        now: () => 1000,
        ResizeObserverCtor: ro.Ctor,
        IntersectionObserverCtor: io.Ctor,
        setTimeoutFn: timer.setTimeoutFn,
        clearTimeoutFn: timer.clearTimeoutFn,
      })
      const close = () => { state.petEnabled = false; observer.sync() }
      const open = () => { state.petEnabled = true; observer.sync() }
      return { events, flags, state, timer, ro, io, observer, close, open }
    }

    const emptyDiag = (d) => d.active === false
      && d.eventSubscriptions === 0
      && d.resizeObserverActive === false
      && d.intersectionObserverActive === false
      && d.scrollListenerCount === 0
      && d.resizeListenerActive === false
      && d.visibilityListenerActive === false
      && d.pendingRefresh === false
      && d.hasSnapshot === false

    // ===================== 1-7 初始关闭 / 立即清理 / 资源断开 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: false, flag: true, route: '/' })
      h.observer.sync()
      check('r1_initial_disabled_no_collection', emptyDiag(h.observer.getDiagnostics())
        && h.observer.getDiagnostics().petEnabled === false
        && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.timer.history.length === 0
        && h.ro.instances.length === 0 && h.io.instances.length === 0
        && h.events.listenerCount() === 0
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base),
        { diag: h.observer.getDiagnostics(), timers: h.timer.history.length, ro: h.ro.instances.length, io: h.io.instances.length, events: h.events.listenerCount() })
      h.observer.dispose()
      clearFixture()
    }

    {
      const main = makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync()
      check('r1_running_collects_precondition', h.timer.pending.size === 1
        && h.events.listenerCount() === 3
        && h.observer.getDiagnostics().visibilityListenerActive === true
        && h.observer.getDiagnostics().resizeListenerActive === true,
        { diag: h.observer.getDiagnostics(), timer: h.timer.pending.size })
      h.timer.runAll()
      const snapBefore = h.observer.getSnapshot()
      check('r1_running_snapshot_precondition', snapBefore !== null
        && snapBefore.regions.some((r) => r.regionId === 'safe-card')
        && h.ro.activeCount() === 1 && h.io.activeCount() === 1
        && h.observer.getDiagnostics().scrollListenerCount > 0,
        { snap: snapBefore, diag: h.observer.getDiagnostics() })
      const ro1 = h.ro.instances[0]
      const io1 = h.io.instances[0]
      // 关闭前产生待执行 100ms 合并定时器，验证关闭时立即取消
      io1.cb([{ target: main.querySelector('[data-living-pet-world-id="safe-card"]'), intersectionRatio: 0.5, isIntersecting: true }])
      check('r1_pending_merged_timer_before_close', h.timer.pending.size === 1
        && h.observer.getDiagnostics().pendingRefresh === true,
        { pending: h.timer.pending.size, diag: h.observer.getDiagnostics() })
      let domReads = 0
      const origRect = main.getBoundingClientRect.bind(main)
      main.getBoundingClientRect = () => { domReads += 1; return origRect() }

      h.close()
      const dClose = h.observer.getDiagnostics()
      const afterCloseStats = listenerTracker.stats()
      check('r1_enabled_true_to_false_immediate_stop', emptyDiag(dClose)
        && dClose.petEnabled === false
        && h.observer.getSnapshot() === null,
        { diag: dClose })
      check('r1_close_clears_snapshot_immediately', h.observer.getSnapshot() === null && dClose.hasSnapshot === false)
      check('r1_close_disconnects_resize_observer', ro1.disconnectCount === 1 && ro1.active === false
        && h.ro.activeCount() === 0 && dClose.resizeObserverActive === false,
        { ro1: { disconnectCount: ro1.disconnectCount, active: ro1.active } })
      check('r1_close_disconnects_intersection_observer', io1.disconnectCount === 1 && io1.active === false
        && h.io.activeCount() === 0 && dClose.intersectionObserverActive === false,
        { io1: { disconnectCount: io1.disconnectCount, active: io1.active } })
      check('r1_close_removes_scroll_resize_visibility_listeners',
        JSON.stringify(afterCloseStats) === JSON.stringify(base)
        && dClose.scrollListenerCount === 0 && dClose.resizeListenerActive === false && dClose.visibilityListenerActive === false,
        { base, afterCloseStats, diag: dClose })
      check('r1_close_cancels_pending_timer', h.timer.pending.size === 0
        && h.timer.history.length === 2
        && h.timer.history[h.timer.history.length - 1].cleared === true
        && dClose.pendingRefresh === false,
        { pending: h.timer.pending.size, history: h.timer.history.map((r) => r.cleared) })
      check('r1_close_clears_event_subscriptions', h.events.listenerCount() === 0)

      // 旧 RO/IO/已排队 timer 回调在关闭后均不能写入快照或读 DOM
      for (const rec of h.timer.history) rec.fn()
      ro1.cb()
      io1.cb([{ target: main.querySelector('[data-living-pet-world-id="safe-card"]'), intersectionRatio: 0, isIntersecting: false }])
      const readsAfterStale = domReads
      check('r1_stale_callbacks_after_close_noop', h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.observer.getDiagnostics().hasSnapshot === false
        && readsAfterStale === 0,
        { pending: h.timer.pending.size, readsAfterStale })
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 8-10 关闭后旧 RO / IO / timer 回调隔离 =====================
    {
      const main = makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync()
      const timerBeforeClose = h.timer.history[0]
      h.timer.runAll()
      const oldTimer = h.timer.history[0]
      const roOld = h.ro.instances[0]
      const ioOld = h.io.instances[0]
      const snapOld = h.observer.getSnapshot()

      // 关闭前待执行 timer 场景：直接重新构造一个未 flush 的 timer 记录
      const h2 = createHarness({ petEnabled: true, flag: true, route: '/' })
      h2.observer.sync()
      const pendingTimerRecord = h2.timer.history[0]
      h2.close()
      check('r1_pending_timer_cancelled_and_invalidated', pendingTimerRecord.cleared === true
        && h2.timer.pending.size === 0)
      pendingTimerRecord.fn()
      check('r1_old_timer_callback_after_close_no_snapshot', h2.observer.getSnapshot() === null
        && h2.timer.pending.size === 0)
      h2.open()
      const reopenTimer = h2.timer.history[h2.timer.history.length - 1]
      pendingTimerRecord.fn()
      check('r1_old_timer_callback_after_reopen_ignored', h2.timer.pending.size === 1
        && h2.timer.pending.has(reopenTimer.handle)
        && h2.observer.getSnapshot() === null,
        { pending: h2.timer.pending.size, historyLen: h2.timer.history.length })
      reopenTimer.fn()
      const snapReopened = h2.observer.getSnapshot()
      check('r1_new_timer_after_reopen_writes_new_snapshot', snapReopened !== null
        && snapReopened.pageEpoch > 0 && snapReopened.regions.length === 1,
        { snap: snapReopened })
      h2.observer.dispose()

      // 旧 RO / IO 回调在关闭重开后仍不能污染新快照
      h.close()
      h.open()
      h.timer.runAll()
      const snapNew = h.observer.getSnapshot()
      const revBefore = snapNew.revision
      const codeBefore = JSON.stringify(snapNew)
      const pendingBefore = h.timer.pending.size
      roOld.cb()
      ioOld.cb([{ target: main.querySelector('[data-living-pet-world-id="safe-card"]'), intersectionRatio: 0, isIntersecting: false }])
      check('r1_old_ro_callback_after_reopen_ignored', h.timer.pending.size === pendingBefore
        && h.observer.getSnapshot() === snapNew
        && h.observer.getSnapshot().revision === revBefore,
        { pendingBefore, pendingAfter: h.timer.pending.size })
      check('r1_old_io_callback_after_reopen_ignored', h.timer.pending.size === pendingBefore
        && JSON.stringify(h.observer.getSnapshot()) === codeBefore
        && h.observer.getSnapshot() === snapNew,
        { snap: h.observer.getSnapshot() })
      check('r1_old_ro_io_callbacks_after_close_no_snapshot', (() => {
        h.close()
        roOld.cb()
        ioOld.cb([{ target: main.querySelector('[data-living-pet-world-id="safe-card"]'), intersectionRatio: 0.5, isIntersecting: true }])
        return h.observer.getSnapshot() === null && h.timer.pending.size === 0
      })())
      check('r1_old_timer_callback_after_reopen_does_not_overwrite', (() => {
        const hh = createHarness({ petEnabled: true, flag: true, route: '/' })
        hh.observer.sync()
        const old = hh.timer.history[0]
        hh.close(); hh.open(); hh.timer.runAll()
        const settled = hh.observer.getSnapshot()
        const rev = settled.revision
        old.fn()
        const ok = hh.observer.getSnapshot() === settled && hh.observer.getSnapshot().revision === rev && hh.timer.pending.size === 0
        hh.observer.dispose()
        return ok
      })())
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 11 关闭后立即重新开启，不产生重复 Observer / 监听器 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const activeStats1 = listenerTracker.stats()
      const scroll1 = h.observer.getDiagnostics().scrollListenerCount
      h.close()
      h.open()
      const dOpen = h.observer.getDiagnostics()
      check('r1_immediate_reopen_pending_single_activation',
        dOpen.active === true && dOpen.eventSubscriptions === 3
        && h.events.listenerCount() === 3
        && h.timer.pending.size === 1
        && h.ro.activeCount() === 0 && h.io.activeCount() === 0,
        { diag: dOpen, timer: h.timer.pending.size })
      h.timer.runAll()
      const activeStats2 = listenerTracker.stats()
      const dOpenAfterFlush = h.observer.getDiagnostics()
      check('r1_immediate_reopen_no_duplicate_observers',
        h.ro.activeCount() === 1 && h.io.activeCount() === 1
        && h.ro.instances.length === 2 && h.io.instances.length === 2
        && h.ro.instances[0].active === false && h.io.instances[0].active === false
        && dOpenAfterFlush.scrollListenerCount === scroll1
        && JSON.stringify(activeStats2) === JSON.stringify(activeStats1),
        { diag: dOpenAfterFlush, ro: h.ro.instances.length, io: h.io.instances.length, activeStats1, activeStats2, scroll1 })
      check('r1_reopen_creates_new_snapshot_epoch', h.observer.getSnapshot() !== null
        && h.observer.getSnapshot().regions.length === 1)
      h.observer.dispose()
      check('r1_dispose_restores_listener_baseline', JSON.stringify(listenerTracker.stats()) === JSON.stringify(base), { base, now: listenerTracker.stats() })
      clearFixture()
    }

    // ===================== 12-13 重新开启按双开关与当前路由策略恢复 =====================
    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const oldSnap = h.observer.getSnapshot()
      h.close()
      h.flags.setFlag('uiWorldGeometry', false)
      h.open()
      check('r1_reopen_flag_false_stays_stopped', emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null
        && h.flags.getFlag('uiWorldGeometry') === false, { diag: h.observer.getDiagnostics() })
      h.flags.setFlag('uiWorldGeometry', true)
      h.observer.sync()
      h.timer.runAll()
      const reopenedSnap = h.observer.getSnapshot()
      check('r1_reopen_flag_true_restores_new_snapshot',
        reopenedSnap !== null && oldSnap !== null
        && reopenedSnap.pageEpoch > oldSnap.pageEpoch
        && reopenedSnap.revision > oldSnap.revision
        && reopenedSnap.regions.some((r) => r.regionId === 'safe-card'),
        { old: oldSnap, now: reopenedSnap })
      h.observer.dispose()
      clearFixture()
    }

    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const rootSnap = h.observer.getSnapshot()
      h.close()
      // 当前路由变为 /file（layout-only），重新开启不得复用旧 / 快照
      h.state.route.routePath = '/file'
      h.open()
      const beforeFlush = h.observer.getSnapshot()
      h.timer.runAll()
      const fileSnap = h.observer.getSnapshot()
      check('r1_reopen_follows_current_route_layout_only',
        beforeFlush === null && fileSnap !== null
        && fileSnap.pageEpoch > rootSnap.pageEpoch
        && fileSnap.regions.length === 0
        && fileSnap.contentArea !== null,
        { beforeFlush, fileSnap })
      // 关闭后当前路由为 disabled：重新开启不采集；返回 allow 路由后按事件恢复
      h.close()
      h.state.route.routePath = '/inbox'
      h.open()
      check('r1_reopen_disabled_route_no_collection',
        h.observer.getDiagnostics().active === false
        && h.observer.getDiagnostics().routeMode === 'disabled'
        && h.observer.getDiagnostics().eventSubscriptions === 1
        && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0,
        { diag: h.observer.getDiagnostics() })
      h.state.route.routePath = '/'
      h.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/inbox', routeName: null, routePath: '/', timestamp: 1 })
      const afterRoute = { diag: h.observer.getDiagnostics(), pending: h.timer.pending.size, events: h.events.listenerCount() }
      h.events.emit('page:activated', { pageId: '/', routeName: null, routePath: '/', timestamp: 2 })
      const afterPage = { diag: h.observer.getDiagnostics(), pending: h.timer.pending.size, events: h.events.listenerCount() }
      h.timer.runAll()
      check('r1_route_back_to_allowed_resumes_collection',
        h.observer.getSnapshot() !== null && h.observer.getSnapshot().regions.length === 1,
        { snap: h.observer.getSnapshot(), afterRoute, afterPage, finalDiag: h.observer.getDiagnostics() })
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 14-15 Runtime pause 与桌宠开关 =====================
    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      h.state.runtime = 'paused'; h.observer.pause()
      h.close()
      check('r1_close_during_pause_stays_cleaned', emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null)
      h.state.runtime = 'running'; h.observer.sync()
      check('r1_resume_while_disabled_no_collection', emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null && h.ro.instances.every((i) => i.active === false))
      h.observer.dispose()
      clearFixture()
    }

    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: false, flag: true, route: '/' })
      h.observer.sync()
      h.state.runtime = 'paused'; h.observer.pause()
      h.open()
      check('r1_reopen_during_pause_waits_for_resume',
        emptyDiag(h.observer.getDiagnostics()) && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.events.listenerCount() === 0,
        { diag: h.observer.getDiagnostics() })
      h.state.runtime = 'running'; h.observer.sync()
      check('r1_pause_resume_after_reopen_starts_collection',
        h.observer.getDiagnostics().active === true && h.timer.pending.size === 1,
        { diag: h.observer.getDiagnostics() })
      h.timer.runAll()
      check('r1_pause_resume_after_reopen_snapshot', h.observer.getSnapshot() !== null
        && h.observer.getSnapshot().regions.length === 1)
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 16-17 FeatureFlag 与双开关矩阵 =====================
    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: false, route: '/' })
      h.observer.sync()
      const a = emptyDiag(h.observer.getDiagnostics())
      h.close()
      const b = emptyDiag(h.observer.getDiagnostics())
      h.open()
      const c = emptyDiag(h.observer.getDiagnostics())
      check('r1_flag_off_pet_toggle_no_collection', a && b && c
        && h.timer.history.length === 0 && h.ro.instances.length === 0 && h.io.instances.length === 0
        && h.observer.getSnapshot() === null,
        { a, b, c, diag: h.observer.getDiagnostics() })
      h.observer.dispose()
      clearFixture()
    }

    {
      makeFixture(SAFE_CARD)
      const combos = [
        { flag: false, pet: false, expectCollect: false },
        { flag: false, pet: true, expectCollect: false },
        { flag: true, pet: false, expectCollect: false },
        { flag: true, pet: true, expectCollect: true },
      ]
      let matrixOk = true
      const detail = []
      for (const combo of combos) {
        const h = createHarness({ petEnabled: combo.pet, flag: combo.flag, route: '/' })
        h.observer.sync()
        if (combo.expectCollect) h.timer.runAll()
        const d = h.observer.getDiagnostics()
        const snap = h.observer.getSnapshot()
        const ok = combo.expectCollect
          ? (d.active === true && snap !== null && snap.regions.length === 1 && h.ro.activeCount() === 1 && h.io.activeCount() === 1)
          : (d.active === false && snap === null && h.timer.history.length === 0 && h.ro.instances.length === 0 && h.io.instances.length === 0 && h.events.listenerCount() === 0)
        if (!ok) matrixOk = false
        detail.push({ combo, ok, diag: d, hasSnapshot: snap !== null })
        h.observer.dispose()
      }
      check('r1_dual_switch_matrix', matrixOk, detail)
      // FeatureFlag 恢复后按双开关决定
      const h = createHarness({ petEnabled: false, flag: false, route: '/' })
      h.observer.sync()
      h.flags.setFlag('uiWorldGeometry', true); h.observer.sync()
      const flagOnPetOff = emptyDiag(h.observer.getDiagnostics())
      h.open(); h.timer.runAll()
      const bothOn = h.observer.getSnapshot() !== null && h.observer.getDiagnostics().active === true
      h.flags.setFlag('uiWorldGeometry', false); h.observer.sync()
      h.open()
      const flagOffPetOn = emptyDiag(h.observer.getDiagnostics())
      h.flags.setFlag('uiWorldGeometry', true); h.observer.sync(); h.timer.runAll()
      const restored = h.observer.getSnapshot() !== null
      check('r1_flag_restore_follows_dual_switch_state', flagOnPetOff && bothOn && flagOffPetOn && restored,
        { flagOnPetOff, bothOn, flagOffPetOn, restored })
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 18 路由切换与桌宠关闭同时发生 =====================
    {
      makeFixture(SAFE_CARD)
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const firstSnap = h.observer.getSnapshot()
      const roOld = h.ro.instances[0]
      const ioOld = h.io.instances[0]
      h.state.route.routePath = '/file'
      h.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 3 })
      h.close()
      h.events.emit('page:activated', { pageId: '/file', routeName: null, routePath: '/file', timestamp: 4 })
      check('r1_route_change_and_close_simultaneous_stopped',
        emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null
        && roOld.active === false && ioOld.active === false
        && h.events.listenerCount() === 0,
        { diag: h.observer.getDiagnostics() })
      h.state.route.routePath = '/'
      h.open(); h.timer.runAll()
      const backSnap = h.observer.getSnapshot()
      roOld.cb(); ioOld.cb([])
      check('r1_route_change_close_reopen_new_epoch_no_stale',
        backSnap !== null && backSnap.pageEpoch > firstSnap.pageEpoch
        && backSnap.regions.length === 1
        && h.observer.getSnapshot() === backSnap && h.timer.pending.size === 0,
        { snap: backSnap })
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 19-20 快速连续开关 / 反复开关无泄漏 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const firstSnap = h.observer.getSnapshot()
      const oldTimers = [h.timer.history[0]]
      const oldRo = [h.ro.instances[0]]
      const oldIo = [h.io.instances[0]]

      for (let i = 0; i < 5; i++) {
        h.close()
      }
      check('r1_repeated_close_final_clean', emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null && h.events.listenerCount() === 0,
        { diag: h.observer.getDiagnostics() })
      h.open()
      check('r1_repeated_close_open_active_once', h.ro.activeCount() === 0 && h.io.activeCount() === 0
        && h.observer.getDiagnostics().eventSubscriptions === 3
        && h.timer.pending.size === 1, { diag: h.observer.getDiagnostics(), timer: h.timer.pending.size })
      const finalTimer = h.timer.history[h.timer.history.length - 1]
      for (const rec of oldTimers) rec.fn()
      for (const ro of oldRo) ro.cb()
      for (const io of oldIo) io.cb([{ target: null, intersectionRatio: 0, isIntersecting: false }])
      check('r1_rapid_toggle_old_callbacks_no_pollution', h.timer.pending.size === 1
        && h.timer.pending.has(finalTimer.handle)
        && h.observer.getSnapshot() === null,
        { pending: h.timer.pending.size })
      h.timer.runAll()
      check('r1_repeated_close_open_active_once_after_flush',
        h.ro.activeCount() === 1 && h.io.activeCount() === 1
        && h.ro.instances.length === 2 && h.io.instances.length === 2)
      const finalSnap = h.observer.getSnapshot()
      check('r1_rapid_toggle_final_snapshot_valid', finalSnap !== null
        && finalSnap.pageEpoch > firstSnap.pageEpoch
        && finalSnap.revision > firstSnap.revision
        && JSON.stringify(finalSnap) !== JSON.stringify(firstSnap),
        { firstSnap, finalSnap })
      h.observer.dispose()
      check('r1_rapid_toggle_dispose_zero_leaks', JSON.stringify(listenerTracker.stats()) === JSON.stringify(base)
        && h.events.listenerCount() === 0 && h.timer.pending.size === 0,
        { base, now: listenerTracker.stats() })

      // 反复关闭/开启循环无泄漏
      makeFixture(SAFE_CARD)
      const base2 = listenerTracker.stats()
      const h2 = createHarness({ petEnabled: true, flag: true, route: '/' })
      let leakFree = true
      const leakDetail = []
      for (let i = 0; i < 12; i++) {
        h2.open()
        const activeOk = h2.observer.getDiagnostics().eventSubscriptions === 3
          && h2.ro.activeCount() === 0 && h2.io.activeCount() === 0
          && h2.timer.pending.size === 1
        h2.timer.runAll()
        const snapOk = h2.observer.getSnapshot() !== null
          && h2.ro.activeCount() === 1 && h2.io.activeCount() === 1
          && JSON.stringify(listenerTracker.stats()) !== JSON.stringify(base2)
        h2.close()
        const d = h2.observer.getDiagnostics()
        const cleanOk = emptyDiag(d)
          && h2.events.listenerCount() === 0
          && h2.timer.pending.size === 0
          && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base2)
          && h2.observer.getSnapshot() === null
        if (!(activeOk && snapOk && cleanOk)) {
          leakFree = false
          leakDetail.push({ i, activeOk, snapOk, cleanOk, diag: d, timer: h2.timer.pending.size, stats: listenerTracker.stats() })
        }
      }
      check('r1_repeated_toggle_no_listener_or_timer_leak', leakFree
        && h2.ro.instances.length === 12 && h2.io.instances.length === 12
        && h2.ro.instances.every((x) => x.disconnectCount === 1 && x.active === false)
        && h2.io.instances.every((x) => x.disconnectCount === 1 && x.active === false),
        { leakDetail, ro: h2.ro.instances.length, io: h2.io.instances.length })
      h2.observer.dispose()
      clearFixture()
    }

    // ===================== 20b 快速交替关闭/开启（同一轮连续开关，旧回调污染） =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const initialSnap = h.observer.getSnapshot()
      const initialStats = listenerTracker.stats()
      const oldRo = h.ro.instances[0]
      const oldIo = h.io.instances[0]
      const oldTimerCb = h.timer.history[0]
      const cardEl = fixtureRoot.querySelector('[data-living-pet-world-id="safe-card"]')
      const cycleTimers = []
      let alternatingOk = initialSnap !== null && h.timer.pending.size === 0
      for (let i = 0; i < 6; i++) {
        h.close()
        h.open()
        const rec = h.timer.history[h.timer.history.length - 1]
        cycleTimers.push(rec)
        const d = h.observer.getDiagnostics()
        if (!(d.active === true && d.eventSubscriptions === 3
          && h.timer.pending.size === 1 && h.observer.getSnapshot() === null
          && h.ro.activeCount() === 0 && h.io.activeCount() === 0)) {
          alternatingOk = false
        }
      }
      const latestTimer = cycleTimers[cycleTimers.length - 1]
      for (let i = 0; i < cycleTimers.length - 1; i++) cycleTimers[i].fn()
      oldTimerCb.fn(); oldRo.cb(); oldIo.cb([{ target: cardEl, intersectionRatio: 0.5, isIntersecting: true }])
      check('r1_rapid_alternating_close_open_old_timers_ignored',
        alternatingOk && h.timer.pending.size === 1 && h.timer.pending.has(latestTimer.handle)
        && h.observer.getSnapshot() === null
        && h.ro.activeCount() === 0 && h.io.activeCount() === 0,
        { alternatingOk, pending: h.timer.pending.size, diag: h.observer.getDiagnostics() })
      h.timer.runAll()
      const finalSnap = h.observer.getSnapshot()
      check('r1_rapid_alternating_final_snapshot_valid',
        finalSnap !== null
        && finalSnap.pageEpoch === initialSnap.pageEpoch + 6
        && finalSnap.revision > initialSnap.revision
        && finalSnap.regions.length === 1
        && h.ro.instances.length === 2 && h.io.instances.length === 2
        && h.ro.activeCount() === 1 && h.io.activeCount() === 1
        && h.events.listenerCount() === 3
        && h.observer.getDiagnostics().visibilityListenerActive === true
        && h.observer.getDiagnostics().resizeListenerActive === true
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(initialStats),
        { initialSnap, finalSnap, ro: h.ro.instances.length, io: h.io.instances.length, stats: listenerTracker.stats(), initialStats })
      const finalRef = finalSnap
      const finalRev = finalSnap.revision
      const finalJson = JSON.stringify(finalSnap)
      oldTimerCb.fn(); oldRo.cb(); oldIo.cb([{ target: cardEl, intersectionRatio: 0, isIntersecting: false }])
      check('r1_rapid_alternating_old_callbacks_after_final_no_overwrite',
        h.observer.getSnapshot() === finalRef
        && h.observer.getSnapshot().revision === finalRev
        && JSON.stringify(h.observer.getSnapshot()) === finalJson
        && h.timer.pending.size === 0,
        { diag: h.observer.getDiagnostics(), pending: h.timer.pending.size })
      h.observer.dispose()
      check('r1_rapid_alternating_dispose_clean',
        JSON.stringify(listenerTracker.stats()) === JSON.stringify(base)
        && h.events.listenerCount() === 0 && h.timer.pending.size === 0
        && h.observer.getSnapshot() === null,
        { base, now: listenerTracker.stats() })
      clearFixture()
    }

    // ===================== 20c Runtime dispose 全量清理与幂等 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const ro1 = h.ro.instances[0]
      const io1 = h.io.instances[0]
      const cardEl = fixtureRoot.querySelector('[data-living-pet-world-id="safe-card"]')
      io1.cb([{ target: cardEl, intersectionRatio: 0.25, isIntersecting: true }])
      const pendingRec = h.timer.history[h.timer.history.length - 1]
      const snapBefore = h.observer.getSnapshot()
      check('r1_dispose_precondition', h.timer.pending.size === 1 && snapBefore !== null
        && h.observer.getDiagnostics().eventSubscriptions === 3,
        { pending: h.timer.pending.size, diag: h.observer.getDiagnostics() })
      h.observer.dispose()
      const d = h.observer.getDiagnostics()
      check('r1_dispose_full_cleanup',
        d.disposed === true && d.active === false
        && d.eventSubscriptions === 0 && d.resizeObserverActive === false
        && d.intersectionObserverActive === false && d.scrollListenerCount === 0
        && d.resizeListenerActive === false && d.visibilityListenerActive === false
        && d.pendingRefresh === false && d.hasSnapshot === false && d.regionCount === 0
        && d.pageActive === false && d.routeMode === 'disabled'
        && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && pendingRec.cleared === true
        && ro1.disconnectCount === 1 && ro1.active === false
        && io1.disconnectCount === 1 && io1.active === false
        && h.ro.instances.every((i) => i.active === false)
        && h.io.instances.every((i) => i.active === false)
        && h.events.listenerCount() === 0
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base),
        { diag: d, pending: h.timer.pending.size, stats: listenerTracker.stats(), ro: h.ro.instances.map((i) => ({ active: i.active, d: i.disconnectCount })), io: h.io.instances.map((i) => ({ active: i.active, d: i.disconnectCount })) })
      pendingRec.fn(); ro1.cb(); io1.cb([{ target: cardEl, intersectionRatio: 0.8, isIntersecting: true }])
      h.observer.dispose(); h.observer.pause(); h.observer.sync()
      check('r1_dispose_idempotent_no_resurrection',
        h.observer.getSnapshot() === null
        && h.observer.getDiagnostics().disposed === true
        && h.observer.getDiagnostics().eventSubscriptions === 0
        && h.timer.pending.size === 0 && h.events.listenerCount() === 0
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base)
        && h.ro.instances.every((i) => i.active === false)
        && h.io.instances.every((i) => i.active === false),
        { diag: h.observer.getDiagnostics(), stats: listenerTracker.stats(), pending: h.timer.pending.size })
      clearFixture()
    }

    // ===================== 20d 路由切换 + Runtime pause + FeatureFlag + 关闭同时发生 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const firstSnap = h.observer.getSnapshot()
      const oldRo = h.ro.instances[0]
      const oldIo = h.io.instances[0]
      const cardEl = fixtureRoot.querySelector('[data-living-pet-world-id="safe-card"]')
      oldIo.cb([{ target: cardEl, intersectionRatio: 0.3, isIntersecting: true }])
      const pendingOldTimer = h.timer.history[h.timer.history.length - 1]
      const preRaceOk = h.timer.pending.size === 1 && firstSnap !== null

      h.state.route.routePath = '/file'
      h.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 10 })
      h.state.runtime = 'paused'; h.observer.pause()
      h.flags.setFlag('uiWorldGeometry', false); h.observer.sync()
      h.state.petEnabled = false; h.observer.sync()
      h.events.emit('page:activated', { pageId: '/file', routeName: null, routePath: '/file', timestamp: 11 })
      check('r1_combined_route_pause_flag_close_stopped',
        preRaceOk && emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.events.listenerCount() === 0
        && h.ro.activeCount() === 0 && h.io.activeCount() === 0
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base),
        { diag: h.observer.getDiagnostics(), pending: h.timer.pending.size, stats: listenerTracker.stats() })

      h.state.runtime = 'running'
      h.state.petEnabled = true
      h.observer.sync()
      check('r1_combined_restore_flag_false_stays_stopped',
        emptyDiag(h.observer.getDiagnostics()) && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0, { diag: h.observer.getDiagnostics() })
      h.flags.setFlag('uiWorldGeometry', true)
      h.state.runtime = 'paused'
      h.observer.sync()
      check('r1_combined_restore_paused_stays_stopped',
        emptyDiag(h.observer.getDiagnostics()) && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0, { diag: h.observer.getDiagnostics() })
      pendingOldTimer.fn(); oldRo.cb(); oldIo.cb([{ target: cardEl, intersectionRatio: 0.7, isIntersecting: true }])
      check('r1_combined_stale_callbacks_no_resurrection',
        emptyDiag(h.observer.getDiagnostics()) && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.events.listenerCount() === 0,
        { diag: h.observer.getDiagnostics() })

      h.state.route.routePath = '/'
      h.state.runtime = 'running'
      h.observer.sync()
      const dRestored = h.observer.getDiagnostics()
      check('r1_combined_final_restore_starts_once',
        dRestored.active === true && dRestored.eventSubscriptions === 3
        && h.timer.pending.size === 1 && h.ro.activeCount() === 0 && h.io.activeCount() === 0,
        { diag: dRestored, pending: h.timer.pending.size })
      h.timer.runAll()
      const finalSnap = h.observer.getSnapshot()
      check('r1_combined_final_snapshot_new_epoch',
        finalSnap !== null && finalSnap.pageEpoch > firstSnap.pageEpoch
        && finalSnap.regions.length === 1 && h.ro.activeCount() === 1 && h.io.activeCount() === 1
        && JSON.stringify(listenerTracker.stats()) !== JSON.stringify(base),
        { firstSnap, finalSnap, stats: listenerTracker.stats() })
      const finalRef = finalSnap
      const finalRev = finalSnap.revision
      pendingOldTimer.fn(); oldRo.cb(); oldIo.cb([{ target: cardEl, intersectionRatio: 0.2, isIntersecting: true }])
      check('r1_combined_stale_after_restore_no_overwrite',
        h.observer.getSnapshot() === finalRef
        && h.observer.getSnapshot().revision === finalRev
        && h.timer.pending.size === 0,
        { diag: h.observer.getDiagnostics(), pending: h.timer.pending.size })
      h.observer.dispose()
      clearFixture()
    }

    // ===================== 20e 未收到 sync 通知时 getSnapshot / 回调门控兜底 =====================
    {
      makeFixture(SAFE_CARD)
      const base = listenerTracker.stats()
      const h = createHarness({ petEnabled: true, flag: true, route: '/' })
      h.observer.sync(); h.timer.runAll()
      const snap = h.observer.getSnapshot()
      const ro1 = h.ro.instances[0]
      h.state.petEnabled = false
      const gatedSnap = h.observer.getSnapshot()
      ro1.cb()
      check('r1_get_snapshot_and_ro_callback_gate_without_sync',
        snap !== null && gatedSnap === null
        && emptyDiag(h.observer.getDiagnostics())
        && h.observer.getSnapshot() === null
        && h.timer.pending.size === 0 && h.events.listenerCount() === 0
        && JSON.stringify(listenerTracker.stats()) === JSON.stringify(base),
        { gatedSnap, diag: h.observer.getDiagnostics(), stats: listenerTracker.stats() })
      h.observer.dispose()

      const h2 = createHarness({ petEnabled: true, flag: true, route: '/' })
      h2.observer.sync()
      h2.state.petEnabled = false
      h2.timer.runAll()
      check('r1_timer_callback_gate_without_sync',
        emptyDiag(h2.observer.getDiagnostics())
        && h2.observer.getSnapshot() === null
        && h2.timer.pending.size === 0 && h2.events.listenerCount() === 0,
        { diag: h2.observer.getDiagnostics(), pending: h2.timer.pending.size })
      h2.observer.dispose()
      clearFixture()
    }

    // ===================== 21 Adapter 窄状态通知接口 =====================
    {
      let snapshotValues = { mounted: true, hostVisible: true, enabled: false, pageVisible: true }
      const adapter = createPetLayerAdapter({ getSnapshot: () => snapshotValues })
      const calls1 = []
      const calls2 = []
      const listener1 = (v) => calls1.push(v)
      const listener2 = (v) => calls2.push(v)
      const unsub1 = adapter.subscribeEnabled(listener1)
      const unsub1Dup = adapter.subscribeEnabled(listener1)
      adapter.subscribeEnabled(listener2)
      check('r1_adapter_subscribe_initial_and_dedupe',
        JSON.stringify(calls1) === JSON.stringify([false])
        && JSON.stringify(calls2) === JSON.stringify([false]),
        { calls1, calls2 })
      snapshotValues = { ...snapshotValues, enabled: true }
      adapter.notifyEnabledChange(true)
      adapter.notifyEnabledChange(true)
      check('r1_adapter_notify_only_on_change',
        JSON.stringify(calls1) === JSON.stringify([false, true])
        && JSON.stringify(calls2) === JSON.stringify([false, true]),
        { calls1, calls2 })
      snapshotValues = { ...snapshotValues, enabled: false }
      adapter.notifyEnabledChange(false)
      unsub1()
      unsub1Dup()
      adapter.notifyEnabledChange(true)
      check('r1_adapter_unsubscribe_stops_notification',
        JSON.stringify(calls1) === JSON.stringify([false, true, false])
        && JSON.stringify(calls2) === JSON.stringify([false, true, false, true]),
        { calls1, calls2 })
      // 异常隔离
      const errorsBefore = []
      const throwing = createPetLayerAdapter({ getSnapshot: () => snapshotValues })
      throwing.subscribeEnabled(() => { throw new Error('enabled boom') })
      const goodCalls = []
      throwing.subscribeEnabled((v) => goodCalls.push(v))
      let threw = false
      try { throwing.notifyEnabledChange(false) } catch { threw = true }
      throwing.dispose()
      const afterDisposeCalls = []
      const unsubDisposed = throwing.subscribeEnabled((v) => afterDisposeCalls.push(v))
      throwing.notifyEnabledChange(true)
      check('r1_adapter_listener_exception_isolated_and_dispose',
        threw === false && goodCalls.length === 1 && goodCalls[0] === false
        && afterDisposeCalls.length === 0,
        { threw, goodCalls, afterDisposeCalls })
      let snapStates = { mounted: true, hostVisible: true, enabled: true, pageVisible: true }
      const a2 = createPetLayerAdapter({ getSnapshot: () => snapStates })
      const before = []
      a2.subscribeEnabled((v) => before.push(v))
      snapStates = { ...snapStates, enabled: false }
      const d = createPetLayerAdapter({ getSnapshot: () => ({ mounted: true, hostVisible: true, enabled: false, pageVisible: true }) })
      d.subscribeEnabled((v) => before.push(v))
      d.dispose()
      check('r1_adapter_disposed_ignores_notify', before[0] === true && before[1] === false)
    }

    // ===================== 22 Registry 适配器生命周期订阅 =====================
    {
      const seen = []
      const listener = (adapter) => seen.push(adapter ? adapter.id : null)
      const unsub = subscribePetLayerAdapter(listener)
      const dupUnsub = subscribePetLayerAdapter(listener)
      let snapshotValues = { mounted: true, hostVisible: true, enabled: false, pageVisible: true }
      const a = createPetLayerAdapter({ getSnapshot: () => snapshotValues })
      registerPetLayerAdapter(a)
      registerPetLayerAdapter(a)
      unregisterPetLayerAdapter(a)
      a.dispose()
      unsub(); dupUnsub()
      check('r1_registry_subscription_lifecycle',
        JSON.stringify(seen) === JSON.stringify([null, 'pet-layer', null])
        && !hasPetLayerAdapter() && getPetLayerAdapter() === null,
        { seen })
      // 初始已注册时订阅立即同步
      const b = createPetLayerAdapter({ getSnapshot: () => snapshotValues })
      registerPetLayerAdapter(b)
      const initial = []
      const unsub2 = subscribePetLayerAdapter((ad) => initial.push(ad === b))
      unsub2()
      b.dispose()
      check('r1_registry_subscribe_initial_sync', JSON.stringify(initial) === JSON.stringify([true]), { initial })
    }

    // ===================== 23 RuntimeHost 接线：初始同步/关闭立即停止/重开恢复/双开关独立 =====================
    {
      makeFixture(SAFE_CARD)
      const origFlagsRaw = localStorage.getItem('wb-pet-feature-flags')
      let activeHost = null
      let adapterA = null
      let adapterB = null
      try {
        localStorage.removeItem('wb-pet-feature-flags')
        const existing = getPetLayerAdapter()
        if (existing) existing.dispose()
        const fakeRouter = {
          currentRoute: { value: { name: null, path: '/', matched: [{ path: '/' }] } },
          afterEach() { return () => {} },
        }
        // 场景 A：Host 创建 → 运行 → 适配器注册后初始 enabled=false → 开启 → 关闭 → 重开
        const host = ensurePetRuntimeHost(fakeRouter)
        activeHost = host
        host.features.setFlag('uiWorldGeometry', true)
        host.runtime.start()
        await sleep(140)
        check('r1_host_initial_no_adapter_no_collection',
          host.world.getDiagnostics().active === false
          && host.world.getDiagnostics().petEnabled === false
          && host.world.getSnapshot() === null
          && host.world.getDiagnostics().eventSubscriptions === 0,
          { diag: host.world.getDiagnostics() })

        let snapVals = { mounted: true, hostVisible: true, enabled: false, pageVisible: true }
        adapterA = createPetLayerAdapter({ getSnapshot: () => snapVals })
        registerPetLayerAdapter(adapterA)
        await sleep(140)
        check('r1_host_initial_enabled_false_not_collect',
          host.world.getDiagnostics().active === false
          && host.world.getDiagnostics().petEnabled === false
          && host.world.getSnapshot() === null
          && host.world.getDiagnostics().eventSubscriptions === 0,
          { diag: host.world.getDiagnostics() })
        snapVals = { ...snapVals, enabled: true }
        adapterA.notifyEnabledChange(true)
        await sleep(150)
        const snapEnabled = host.world.getSnapshot()
        check('r1_host_enabled_reopen_collects',
          host.world.getDiagnostics().active === true
          && snapEnabled !== null && snapEnabled.regions.length === 1
          && host.world.getDiagnostics().eventSubscriptions === 3,
          { diag: host.world.getDiagnostics(), snap: snapEnabled })
        const storedBeforeToggle = localStorage.getItem('wb-pet-feature-flags')
        snapVals = { ...snapVals, enabled: false }
        adapterA.notifyEnabledChange(false)
        const dClosed = host.world.getDiagnostics()
        check('r1_host_notify_disabled_stops_immediately',
          emptyDiag(dClosed) && host.world.getSnapshot() === null,
          { diag: dClosed })
        await sleep(150)
        check('r1_host_disabled_no_later_snapshot', host.world.getSnapshot() === null)
        check('r1_host_pet_toggle_does_not_modify_flags_storage',
          localStorage.getItem('wb-pet-feature-flags') === storedBeforeToggle
          && host.features.getFlag('uiWorldGeometry') === true)
        // 关闭期间切换 FeatureFlag 不影响：flag false 时不采集，flag true 恢复但桌宠仍关
        host.features.setFlag('uiWorldGeometry', false)
        await sleep(120)
        check('r1_host_flag_off_stays_stopped', emptyDiag(host.world.getDiagnostics()) && host.world.getSnapshot() === null)
        snapVals = { ...snapVals, enabled: true }
        adapterA.notifyEnabledChange(true)
        await sleep(150)
        check('r1_host_pet_enabled_flag_off_no_collect',
          host.world.getDiagnostics().active === false && host.world.getSnapshot() === null,
          { diag: host.world.getDiagnostics() })
        host.features.setFlag('uiWorldGeometry', true)
        await sleep(150)
        check('r1_host_flag_on_restores_collection',
          host.world.getDiagnostics().active === true && host.world.getSnapshot() !== null
          && host.world.getSnapshot().regions.some((r) => r.regionId === 'safe-card'),
          { diag: host.world.getDiagnostics(), snap: host.world.getSnapshot() })
        // 桌宠关闭不得自动开启 uiWorldGeometry：flag off 时关闭再开启桌宠仍关闭
        host.features.setFlag('uiWorldGeometry', false)
        snapVals = { ...snapVals, enabled: false }
        adapterA.notifyEnabledChange(false)
        snapVals = { ...snapVals, enabled: true }
        adapterA.notifyEnabledChange(true)
        await sleep(120)
        check('r1_host_pet_reenable_does_not_auto_enable_flag',
          host.features.getFlag('uiWorldGeometry') === false
          && host.world.getSnapshot() === null
          && host.world.getDiagnostics().active === false,
          { flags: host.features.getState(), diag: host.world.getDiagnostics() })
        // 销毁 Host 清理状态订阅
        destroyPetRuntimeHost(host)
        activeHost = null
        const flagsAfterDestroy = host.features.getFlag('uiWorldGeometry')
        let postDestroyThrew = false
        try {
          snapVals = { ...snapVals, enabled: false }
          adapterA.notifyEnabledChange(false)
          snapVals = { ...snapVals, enabled: true }
          adapterA.notifyEnabledChange(true)
        } catch { postDestroyThrew = true }
        check('r1_host_destroy_cleans_adapter_subscription',
          host.world.getDiagnostics().disposed === true && !postDestroyThrew
          && flagsAfterDestroy === false && host.runtime.getState() === 'destroyed')
        adapterA.dispose()
        adapterA = null
        check('r1_host_destroy_registry_clean', getPetLayerAdapter() === null && getPetRuntimeHost() === null)

        // 场景 B：Host 已在运行且 flag=true，适配器后注册并初始 enabled=true
        localStorage.removeItem('wb-pet-feature-flags')
        const host2 = ensurePetRuntimeHost(fakeRouter)
        activeHost = host2
        host2.features.setFlag('uiWorldGeometry', true)
        host2.runtime.start()
        await sleep(130)
        check('r1_host_no_adapter_running_no_collection', host2.world.getSnapshot() === null
          && host2.world.getDiagnostics().active === false)
        let snapVals2 = { mounted: true, hostVisible: true, enabled: true, pageVisible: true }
        adapterB = createPetLayerAdapter({ getSnapshot: () => snapVals2 })
        registerPetLayerAdapter(adapterB)
        await sleep(160)
        check('r1_host_adapter_registered_initial_enabled_true_collects',
          host2.world.getDiagnostics().active === true && host2.world.getSnapshot() !== null
          && host2.world.getSnapshot().regions.length === 1,
          { diag: host2.world.getDiagnostics(), snap: host2.world.getSnapshot() })
        adapterB.dispose()
        adapterB = null
        await sleep(30)
        check('r1_host_adapter_dispose_stops_immediately',
          emptyDiag(host2.world.getDiagnostics()) && host2.world.getSnapshot() === null,
          { diag: host2.world.getDiagnostics() })
        destroyPetRuntimeHost(host2)
        activeHost = null
      } finally {
        if (adapterA) { try { adapterA.dispose() } catch {} }
        if (adapterB) { try { adapterB.dispose() } catch {} }
        const leftovers = getPetLayerAdapter()
        if (leftovers) { try { leftovers.dispose() } catch {} }
        if (activeHost) { try { destroyPetRuntimeHost(activeHost) } catch {} }
        if (origFlagsRaw === null) localStorage.removeItem('wb-pet-feature-flags')
        else localStorage.setItem('wb-pet-feature-flags', origFlagsRaw)
        clearFixture()
      }
    }
  } catch (err) {
    check('test_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    try { listenerTracker.restore() } catch {}
    try { clearFixture() } catch {}
    try { if (fixtureRoot) fixtureRoot.remove() } catch {}
    try {
      if (hiddenDescriptor) Object.defineProperty(proto, 'hidden', hiddenDescriptor)
      else delete document.hidden
      if (visibilityDescriptor) Object.defineProperty(proto, 'visibilityState', visibilityDescriptor)
      else delete document.visibilityState
    } catch {}
  }
  return {
    ok: checks.every((c) => c.ok),
    total: checks.length,
    failed: checks.filter((c) => !c.ok).length,
    checks,
  }
})()
