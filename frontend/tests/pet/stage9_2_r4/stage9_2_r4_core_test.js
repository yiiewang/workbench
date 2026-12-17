(async () => {
  const checks = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail })
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
  const microtasks = async (count = 6) => {
    for (let i = 0; i < count; i += 1) await Promise.resolve()
  }
  const proto = Document.prototype
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(proto, 'hidden')
  const visibilityDescriptor = Object.getOwnPropertyDescriptor(proto, 'visibilityState')

  const activeObservers = new Set()
  const cleanupCallbacks = []
  let fixtureRoot = null
  let savedFlagsRaw = null

  try {
    const { PetEventBus } = await import('/src/platform/events')
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts')
    const {
      UIWorldObserver,
      UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS,
      UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS,
    } = await import('/src/living-pet/world/UIWorldObserver.ts')
    const { UIWORLD_LAYOUT_REGION_ID } = await import('/src/living-pet/world/UIWorldRegion.ts')
    const moveMod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts')
    const { ensurePetRuntimeHost, destroyPetRuntimeHost } = await import('/src/living-pet/runtime/PetRuntimeHost.ts')
    const { createPetLayerAdapter } = await import('/src/living-pet/adapter/PetLayerAdapter.ts')
    const { registerPetLayerAdapter, getPetLayerAdapter } = await import('/src/living-pet/adapter/registry.ts')

    class FakeStorage {
      constructor(initial = {}) { this.data = new Map(Object.entries(initial)) }
      getItem(k) { return this.data.has(k) ? this.data.get(k) : null }
      setItem(k, v) { this.data.set(k, String(v)) }
    }

    fixtureRoot = document.createElement('div')
    fixtureRoot.id = 'pet9-2-r4-fixture-root'
    fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99999;background:#fff;'
    document.body.appendChild(fixtureRoot)

    const makeFixture = (children = '') => {
      fixtureRoot.innerHTML = `
        <div class="d-shell" style="width:800px;height:600px;display:flex;flex-direction:column;position:relative;overflow:hidden;">
          <div class="d-body" style="flex:1;min-height:0;display:flex;position:relative;">
            <div class="main" data-living-pet-world-id="${UIWORLD_LAYOUT_REGION_ID}" data-living-pet-role="container"
              style="position:relative;width:800px;height:600px;flex:1;min-height:0;overflow:auto;">
              ${children}
            </div>
          </div>
        </div>`
      return fixtureRoot.querySelector('.main')
    }

    function createFakeTimers() {
      let seq = 0
      const timers = new Map()
      const setTimeoutFn = (fn, delay) => {
        seq += 1
        const id = seq
        timers.set(id, { id, fn, delay })
        return id
      }
      const clearTimeoutFn = (id) => {
        timers.delete(id)
      }
      const peek = () => Array.from(timers.values())
      const runNext = () => {
        const first = timers.values().next().value
        if (!first) return false
        timers.delete(first.id)
        first.fn()
        return true
      }
      const runAll = (limit = 12) => {
        let count = 0
        while (timers.size > 0 && count < limit) {
          if (!runNext()) break
          count += 1
        }
        return count
      }
      return {
        setTimeoutFn,
        clearTimeoutFn,
        peek,
        runNext,
        runAll,
        activeCount: () => timers.size,
        get calls() { return seq },
      }
    }

    function createObs(opts = {}) {
      const events = new PetEventBus()
      const flags = new PetFeatureFlags({ storage: new FakeStorage() })
      for (const key of opts.flags ?? ['uiWorldGeometry']) flags.setFlag(key, true)
      const state = {
        runtime: opts.runtime ?? 'running',
        route: { routeName: null, routePath: opts.route ?? '/' },
        petEnabled: opts.petEnabled ?? true,
      }
      const clock = { now: opts.now ?? 10000, throwNext: false }
      const timers = opts.timers ?? createFakeTimers()
      const options = {
        events,
        flags,
        getRoute: () => state.route,
        getRuntimeState: () => state.runtime,
        getPetEnabled: () => state.petEnabled,
        now: () => {
          if (clock.throwNext) {
            clock.throwNext = false
            throw new Error('injected-now-failure')
          }
          return clock.now
        },
        ResizeObserverCtor: null,
        IntersectionObserverCtor: null,
        setTimeoutFn: timers.setTimeoutFn,
        clearTimeoutFn: timers.clearTimeoutFn,
      }
      if (Object.prototype.hasOwnProperty.call(opts, 'doc')) options.doc = opts.doc
      if (Object.prototype.hasOwnProperty.call(opts, 'win')) options.win = opts.win
      const observer = new UIWorldObserver(options)
      activeObservers.add(observer)
      return { events, flags, state, clock, timers, observer }
    }

    function initObs(opts = {}) {
      const c = createObs(opts)
      c.observer.sync()
      c.timers.runAll(4)
      return c
    }

    function makeSnapshot(opts = {}) {
      const now = opts.now ?? 10000
      return {
        schemaVersion: 1,
        revision: opts.revision ?? 1,
        pageEpoch: opts.pageEpoch ?? 1,
        capturedAt: opts.capturedAt ?? now,
        viewport: { width: 1024, height: 768 },
        contentArea: opts.area === undefined ? { x: 80, y: 40, width: 640, height: 480 } : opts.area,
        contentScrollMoved: false,
        regions: [],
      }
    }

    function createDeferred() {
      let resolveFn
      let rejectFn
      const promise = new Promise((resolve, reject) => { resolveFn = resolve; rejectFn = reject })
      return { promise, resolve: resolveFn, reject: rejectFn }
    }

    function fakeRouter() {
      return {
        currentRoute: { value: { name: null, path: '/', matched: [{ path: '/' }] } },
        afterEach: () => () => {},
      }
    }

    savedFlagsRaw = localStorage.getItem(PET_FEATURE_STORAGE_KEY)
    async function setupHost() {
      const adapter = createPetLayerAdapter({
        getSnapshot: () => ({ mounted: true, hostVisible: true, enabled: true, pageVisible: true }),
      })
      registerPetLayerAdapter(adapter)
      const host = ensurePetRuntimeHost(fakeRouter())
      host.features.setFlag('uiWorldGeometry', true)
      host.features.setFlag('uiWorldMove', true)
      host.runtime.start()
      await sleep(250)
      for (let i = 0; i < 20; i += 1) {
        const diag = host.world.getDiagnostics()
        if (diag.hasSnapshot && !diag.pendingRefresh) break
        await sleep(50)
      }
      // RO/IO 初始回调可能追加一次合并刷新；再等待其 settle，保证按需请求从 idle timer 开始。
      await sleep(140)
      for (let i = 0; i < 10; i += 1) {
        const diag = host.world.getDiagnostics()
        if (diag.hasSnapshot && !diag.pendingRefresh) break
        await sleep(50)
      }
      const consumer = moveMod.createUIWorldMoveConsumer()
      const consent = moveMod.createUIWorldFeatureConsentConsumer()
      return { host, adapter, consumer, consent }
    }

    async function teardownHost(ctx) {
      if (!ctx) return
      try { ctx.consumer.dispose() } catch {}
      try { ctx.consent.dispose() } catch {}
      try { destroyPetRuntimeHost(ctx.host) } catch {}
      try { ctx.adapter.dispose() } catch {}
      const current = getPetLayerAdapter()
      if (current === ctx.adapter) {
        try { current.dispose() } catch {}
      }
    }

    function setDocHidden(hidden) {
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => hidden === true })
      Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => (hidden ? 'hidden' : 'visible') })
    }

    function restoreDocVisibility() {
      try { delete document.hidden } catch {}
      try { delete document.visibilityState } catch {}
      if (hiddenDescriptor) Object.defineProperty(proto, 'hidden', hiddenDescriptor)
      else { try { delete proto.hidden } catch {} }
      if (visibilityDescriptor) Object.defineProperty(proto, 'visibilityState', visibilityDescriptor)
      else { try { delete proto.visibilityState } catch {} }
    }

    // ============================================================
    // R4.1 / #1 / #2 / #3 / #4 / #14 — Observer 按需刷新核心
    // ============================================================
    {
      makeFixture('<div data-living-pet-world-id="r4-card" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 10000 })
      const snap0 = c.observer.getSnapshot()
      const timersBefore = c.timers.calls
      c.clock.now = 11000
      const ticket = c.observer.requestRefresh()
      const acceptedOk = ticket.accepted === true && ticket.coalesced === false
      c.timers.runAll(3)
      await microtasks()
      const out = ticket.accepted ? await ticket.completion : null
      const snap1 = c.observer.getSnapshot()
      check('r4_01_observer_request_refresh_success_stale',
        acceptedOk && out && out.status === 'refreshed'
        && snap0 && snap1
        && out.requestId === ticket.requestId
        && out.revision === snap1.revision && snap1.revision === snap0.revision + 1
        && out.capturedAt === snap1.capturedAt && snap1.capturedAt === 11000
        && out.pageEpoch === snap1.pageEpoch && snap1.pageEpoch === snap0.pageEpoch
        && c.timers.calls - timersBefore === 1
        && c.timers.activeCount() === 0,
        { ticket: { accepted: ticket.accepted, coalesced: ticket.coalesced, requestId: ticket.requestId }, out, snap0: snap0 && { rev: snap0.revision, cap: snap0.capturedAt }, snap1: snap1 && { rev: snap1.revision, cap: snap1.capturedAt }, timers: c.timers.calls - timersBefore })
      c.observer.dispose()
    }

    {
      const snap = makeSnapshot({ now: 10000, capturedAt: 10000 })
      let reads = 0
      let refreshCalls = 0
      const provider = moveMod.createUIWorldMoveSuggestionProvider({
        getSnapshot: () => { reads += 1; return snap },
        isSourceEnabled: () => true,
        maxSnapshotAgeMs: 5000,
        requestSnapshotRefresh: () => {
          refreshCalls += 1
          return { accepted: false, reason: 'inactive' }
        },
      })
      const fresh = provider.requestRefreshIfStale({ now: 15000 })
      const freshReads = reads
      const stale = provider.requestRefreshIfStale({ now: 15001 })
      const invalid = provider.requestRefreshIfStale(null)
      check('r4_02_provider_fresh_no_refresh_stale_requests',
        fresh && fresh.status === 'fresh' && freshReads === 1 && refreshCalls === 1
        && stale && stale.status === 'unavailable' && stale.reason === 'inactive'
        && invalid && invalid.status === 'unavailable' && invalid.reason === 'invalid-request',
        { fresh, stale, invalid, reads, refreshCalls })
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-coalesce" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 20000 })
      const snap0 = c.observer.getSnapshot()
      const beforeCalls = c.timers.calls
      c.clock.now = 21000
      const t1 = c.observer.requestRefresh()
      const t2 = c.observer.requestRefresh()
      const t3 = c.observer.requestRefresh()
      let n1 = 0, n2 = 0, n3 = 0
      const p1 = t1.accepted ? t1.completion.then((o) => { n1 += 1; return o }) : Promise.resolve(null)
      const p2 = t2.accepted ? t2.completion.then((o) => { n2 += 1; return o }) : Promise.resolve(null)
      const p3 = t3.accepted ? t3.completion.then((o) => { n3 += 1; return o }) : Promise.resolve(null)
      const timersBeforeFire = c.timers.activeCount()
      c.timers.runAll(2)
      await microtasks()
      const [o1, o2, o3] = await Promise.all([p1, p2, p3])
      const snap1 = c.observer.getSnapshot()
      check('r4_03_concurrent_requests_single_flight',
        t1.accepted === true && t1.coalesced === false
        && t2.accepted === true && t2.coalesced === true
        && t3.accepted === true && t3.coalesced === true
        && t1.requestId === t2.requestId && t1.requestId === t3.requestId
        && timersBeforeFire === 1 && c.timers.calls - beforeCalls === 1
        && c.timers.activeCount() === 0
        && n1 === 1 && n2 === 1 && n3 === 1
        && o1 && o2 && o3 && o1.status === 'refreshed' && o2.status === 'refreshed' && o3.status === 'refreshed'
        && o1.revision === o2.revision && o2.revision === o3.revision
        && snap0 && snap1 && snap1.revision === snap0.revision + 1,
        { t1: { accepted: t1.accepted, coalesced: t1.coalesced }, t2: { accepted: t2.accepted, coalesced: t2.coalesced }, t3: { accepted: t3.accepted, coalesced: t3.coalesced }, timersBeforeFire, timerDelta: c.timers.calls - beforeCalls, counts: [n1, n2, n3], o1, o2, o3 })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-event-join" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 30000 })
      const snap0 = c.observer.getSnapshot()
      const callsBefore = c.timers.calls
      window.dispatchEvent(new Event('resize'))
      const eventPending = c.timers.activeCount()
      const t = c.observer.requestRefresh()
      const pendingAfterRequest = c.timers.activeCount()
      c.timers.runAll(2)
      await microtasks()
      const out = t.accepted ? await t.completion : null
      const snap1 = c.observer.getSnapshot()
      check('r4_03_request_coalesces_existing_event_refresh',
        eventPending === 1 && pendingAfterRequest === 1 && c.timers.calls - callsBefore === 1
        && t.accepted === true && t.coalesced === true
        && out && out.status === 'refreshed'
        && snap0 && snap1 && snap1.revision === snap0.revision + 1
        && c.timers.activeCount() === 0,
        { eventPending, pendingAfterRequest, timerDelta: c.timers.calls - callsBefore, ticket: { accepted: t.accepted, coalesced: t.coalesced }, out })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-fail" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 40000 })
      const snap0 = c.observer.getSnapshot()
      c.clock.now = 41000
      const t = c.observer.requestRefresh()
      c.clock.throwNext = true
      c.timers.runAll(1)
      await microtasks()
      const failed = t.accepted ? await t.completion : null
      const rejectCooling = c.observer.requestRefresh()
      c.clock.now = 41000 + UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS - 1
      const rejectCoolingEdge = c.observer.requestRefresh()
      c.clock.now = 41000 + UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS
      const retry = c.observer.requestRefresh()
      c.timers.runAll(2)
      await microtasks()
      const retried = retry.accepted ? await retry.completion : null
      const snap1 = c.observer.getSnapshot()
      check('r4_04_failure_cooldown_effective',
        failed && failed.status === 'failed' && failed.reason === 'error'
        && rejectCooling.accepted === false && rejectCooling.reason === 'cooldown'
        && rejectCoolingEdge.accepted === false && rejectCoolingEdge.reason === 'cooldown'
        && retry.accepted === true && retried && retried.status === 'refreshed'
        && snap0 && snap1 && snap1.revision === snap0.revision + 1
        && c.timers.activeCount() === 0,
        { failed, rejectCooling, rejectCoolingEdge, retried, snap1: snap1 && { rev: snap1.revision, cap: snap1.capturedAt } })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-rate" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 50000 })
      const snap0 = c.observer.getSnapshot()
      const baseCalls = c.timers.calls
      c.clock.now = 51000
      const first = c.observer.requestRefresh()
      const coalesced = []
      for (let i = 0; i < 20; i += 1) coalesced.push(c.observer.requestRefresh())
      const timerCountWhilePending = c.timers.activeCount()
      c.timers.runAll(2)
      await microtasks()
      const firstOut = first.accepted ? await first.completion : null
      const rateLimited = c.observer.requestRefresh()
      c.clock.now += UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS - 1
      const rateLimitedEdge = c.observer.requestRefresh()
      c.clock.now += 1
      const second = c.observer.requestRefresh()
      c.timers.runAll(2)
      await microtasks()
      const secondOut = second.accepted ? await second.completion : null
      const snap1 = c.observer.getSnapshot()
      check('r4_14_singleflight_rate_limit_no_storm',
        first.accepted === true && first.coalesced === false
        && coalesced.every((t) => t.accepted === true && t.coalesced === true && t.requestId === first.requestId)
        && timerCountWhilePending === 1
        && firstOut && firstOut.status === 'refreshed'
        && rateLimited.accepted === false && rateLimited.reason === 'rate-limited'
        && rateLimitedEdge.accepted === false && rateLimitedEdge.reason === 'rate-limited'
        && second.accepted === true && secondOut && secondOut.status === 'refreshed'
        && c.timers.calls - baseCalls === 2
        && snap0 && snap1 && snap1.revision === snap0.revision + 2
        && c.timers.activeCount() === 0,
        { first: { accepted: first.accepted, coalesced: first.coalesced }, coalescedCount: coalesced.length, timerCountWhilePending, rateLimited, rateLimitedEdge, timerDelta: c.timers.calls - baseCalls, revs: [snap0 && snap0.revision, snap1 && snap1.revision] })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-hf" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 60000 })
      const baseCalls = c.timers.calls
      for (let i = 0; i < 30; i += 1) window.dispatchEvent(new Event('resize'))
      const pending = c.timers.activeCount()
      c.timers.runAll(2)
      await microtasks()
      check('r4_14_high_frequency_layout_events_coalesce',
        pending === 1 && c.timers.calls - baseCalls === 1 && c.timers.activeCount() === 0,
        { pending, timerDelta: c.timers.calls - baseCalls })
      c.observer.dispose()
    }

    // ============================================================
    // #9 / #2 — Provider/Consumer 源门控与契约
    // ============================================================
    {
      makeFixture()
      let reads = 0
      let refreshCalls = 0
      const snap = makeSnapshot({ now: 10000, capturedAt: 10000 })
      const provider = moveMod.createUIWorldMoveSuggestionProvider({
        getSnapshot: () => { reads += 1; return snap },
        isSourceEnabled: () => false,
        requestSnapshotRefresh: () => {
          refreshCalls += 1
          return { accepted: false, reason: 'disposed' }
        },
      })
      const take = provider.takeSuggestion({ now: 50000, petWidth: 176, petHeight: 182, padding: 10 })
      const decision = provider.requestRefreshIfStale({ now: 50000 })
      check('r4_09_provider_source_disabled_no_snapshot_read',
        take === null && decision.status === 'unavailable' && decision.reason === 'feature-disabled'
        && reads === 0 && refreshCalls === 0,
        { take, decision, reads, refreshCalls })
    }

    {
      const snap = makeSnapshot({ now: 10000, capturedAt: 10000 })
      const refreshDeferred = createDeferred()
      let refreshCalls = 0
      const provider = moveMod.createUIWorldMoveSuggestionProvider({
        getSnapshot: () => snap,
        isSourceEnabled: () => true,
        requestSnapshotRefresh: () => {
          refreshCalls += 1
          return {
            accepted: true,
            coalesced: false,
            requestId: 77,
            completion: refreshDeferred.promise,
          }
        },
      })
      const decision = provider.requestRefreshIfStale({ now: 20000 })
      const beforeShape = decision && decision.status === 'refresh' && decision.completion
      if (refreshDeferred.resolve) {
        refreshDeferred.resolve({
          status: 'refreshed',
          requestId: 77,
          revision: 999,
          pageEpoch: 2,
          capturedAt: 99999,
        })
      }
      await microtasks()
      const outcome = beforeShape ? await decision.completion : null
      check('r4_01_provider_refresh_outcome_strips_geometry_metadata',
        decision && decision.status === 'refresh' && refreshCalls === 1
        && outcome && outcome.status === 'refreshed' && outcome.requestId === 77
        && Object.keys(outcome).sort().join(',') === 'requestId,status',
        { decision: decision && { status: decision.status, requestId: decision.requestId, coalesced: decision.coalesced }, outcome })
    }

    // ============================================================
    // S1 / S5 — Consumer 自主 Deferred、dispose、generation、never reject
    // ============================================================
    {
      const deferred = createDeferred()
      const provider = {
        takeSuggestion: () => null,
        validateSuggestion: () => ({ ok: false, reason: 'no-provider' }),
        requestRefreshIfStale: () => ({
          status: 'refresh',
          coalesced: false,
          requestId: 5,
          completion: deferred.promise,
        }),
      }
      const reg = moveMod.registerUIWorldMoveSuggestionProvider(provider)
      const consumer = moveMod.createUIWorldMoveConsumer()
      const decision = consumer.requestRefreshIfStale({ now: 10000 })
      let thenCount = 0
      const tracked = decision.status === 'refresh' ? decision.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      consumer.dispose()
      await microtasks()
      const outcome = await tracked
      // 旧原始 Promise 晚到时必须 no-op，不得重复 resolve/二次回调
      if (deferred.resolve) deferred.resolve({ status: 'refreshed', requestId: 5 })
      await microtasks()
      check('r4_s1_consumer_dispose_settles_immediately_once',
        decision.status === 'refresh' && outcome && outcome.status === 'cancelled'
        && outcome.reason === 'consumer-disposed' && thenCount === 1,
        { decision: decision.status, outcome, thenCount })
      reg.unregister()
    }

    {
      const deferred = createDeferred()
      const p1 = {
        takeSuggestion: () => null,
        validateSuggestion: () => ({ ok: false, reason: 'no-provider' }),
        requestRefreshIfStale: () => ({
          status: 'refresh',
          coalesced: false,
          requestId: 9,
          completion: deferred.promise,
        }),
      }
      let p2Calls = 0
      const p2 = {
        takeSuggestion: () => { p2Calls += 1; return null },
        validateSuggestion: () => { p2Calls += 1; return { ok: false, reason: 'no-provider' } },
        requestRefreshIfStale: () => { p2Calls += 1; return { status: 'fresh' } },
      }
      const reg1 = moveMod.registerUIWorldMoveSuggestionProvider(p1)
      const consumer = moveMod.createUIWorldMoveConsumer()
      const decision = consumer.requestRefreshIfStale({ now: 10000 })
      let thenCount = 0
      const tracked = decision.status === 'refresh' ? decision.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      const reg2 = moveMod.registerUIWorldMoveSuggestionProvider(p2)
      if (deferred.resolve) deferred.resolve({ status: 'refreshed', requestId: 9 })
      await microtasks()
      const outcome = await tracked
      const p2CallsAfter = p2Calls
      check('r4_s5_consumer_provider_replaced_old_completion_cancelled',
        decision.status === 'refresh' && outcome && outcome.status === 'cancelled'
        && outcome.reason === 'provider-replaced' && thenCount === 1 && p2CallsAfter === 0,
        { outcome, thenCount, p2CallsAfter })
      reg2.unregister()
      reg1.unregister()
      consumer.dispose()
    }

    {
      let calls = 0
      const throwing = {
        takeSuggestion: () => null,
        validateSuggestion: () => ({ ok: false, reason: 'no-provider' }),
        requestRefreshIfStale: () => { calls += 1; throw new Error('provider boom') },
      }
      const reg = moveMod.registerUIWorldMoveSuggestionProvider(throwing)
      const consumer = moveMod.createUIWorldMoveConsumer()
      const decision = consumer.requestRefreshIfStale({ now: 10000 })
      const noMethodProvider = {
        takeSuggestion: () => null,
        validateSuggestion: () => ({ ok: false, reason: 'no-provider' }),
      }
      const reg2 = moveMod.registerUIWorldMoveSuggestionProvider(noMethodProvider)
      const unsupported = consumer.requestRefreshIfStale({ now: 10000 })
      check('r4_s1_provider_error_and_missing_method_map_unavailable',
        decision.status === 'unavailable' && decision.reason === 'provider-error'
        && unsupported.status === 'unavailable' && unsupported.reason === 'refresh-unsupported'
        && calls === 1,
        { decision, unsupported, calls })
      reg2.unregister()
      reg.unregister()
      consumer.dispose()
    }

    // ============================================================
    // S1 — Observer 所有 flush 出口 / 取消 / 异常 / 拒绝门控
    // ============================================================
    {
      makeFixture('<div data-living-pet-world-id="r4-s1-hide" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 70000 })
      const rev0 = c.observer.getSnapshot().revision
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      setDocHidden(true)
      document.dispatchEvent(new Event('visibilitychange'))
      await microtasks()
      const out = await p
      const snapNull = c.observer.getSnapshot() === null
      const timersZero = c.timers.activeCount() === 0
      restoreDocVisibility()
      check('r4_s1_observer_visibility_hidden_cancels_pending',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'hidden'
        && thenCount === 1 && snapNull && timersZero,
        { out, thenCount, snapNull, timersZero })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-flushhide" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 71000 })
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      setDocHidden(true)
      try {
        c.timers.runAll(2)
        await microtasks()
        const out = await p
        check('r4_s1_flush_hidden_early_return_settles_hidden',
          ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'hidden'
          && thenCount === 1 && c.observer.getSnapshot() === null && c.timers.activeCount() === 0,
          { out, thenCount, active: c.timers.activeCount() })
      } finally {
        restoreDocVisibility()
        c.observer.dispose()
      }
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-pause" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 72000 })
      const ticket = c.observer.requestRefresh()
      const raw = c.timers.peek()[0]
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.observer.pause()
      if (raw) raw.fn()
      await microtasks()
      const out = await p
      check('r4_s1_observer_pause_cancels_teardown_once_and_stale_callback_noop',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'teardown'
        && thenCount === 1 && c.timers.activeCount() === 0 && c.observer.getSnapshot() === null,
        { out, thenCount, active: c.timers.activeCount() })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-dispose" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 73000 })
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      const raw = c.timers.peek()[0]
      c.observer.dispose()
      if (raw) raw.fn()
      await microtasks()
      const out = await p
      check('r4_s1_observer_dispose_cancels_disposed_once',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'disposed'
        && thenCount === 1 && c.timers.activeCount() === 0,
        { out, thenCount })
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-geometry" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 74000 })
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.flags.setFlag('uiWorldGeometry', false)
      c.observer.sync()
      await microtasks()
      const out = await p
      const rejectedAfter = c.observer.requestRefresh()
      check('r4_s1_observer_geometry_off_cancels_teardown',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'teardown'
        && thenCount === 1 && c.timers.activeCount() === 0
        && c.observer.getSnapshot() === null
        && rejectedAfter.accepted === false && rejectedAfter.reason === 'inactive',
        { out, thenCount, rejectedAfter })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-route" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 75000 })
      const pe0 = c.observer.getSnapshot().pageEpoch
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.state.route = { routeName: null, routePath: '/file' }
      c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 1 })
      await microtasks()
      const out = await p
      const snapshotAfterRoute = c.observer.getSnapshot()
      c.events.emit('page:activated', { pageId: '/file', routeName: null, routePath: '/file', timestamp: 2 })
      c.timers.runAll(2)
      await microtasks()
      const newSnap = c.observer.getSnapshot()
      check('r4_10_route_change_cancels_old_request_and_new_epoch',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'page-change'
        && thenCount === 1 && snapshotAfterRoute === null
        && newSnap && newSnap.pageEpoch > pe0 && c.timers.activeCount() === 0,
        { out, thenCount, snapshotAfterRoute, newSnap: newSnap && { pe: newSnap.pageEpoch, rev: newSnap.revision }, pe0 })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-mode" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 76000 })
      const pe0 = c.observer.getSnapshot().pageEpoch
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      // 路由状态变化但未收到 route/page 事件：flush 的 mode !== activeMode 分支触发 activatePage
      c.state.route = { routeName: null, routePath: '/file' }
      c.timers.runAll(1)
      await microtasks()
      const out = await p
      const timersAfterModeFlush = c.timers.activeCount()
      c.timers.runAll(2)
      await microtasks()
      const newSnap = c.observer.getSnapshot()
      check('r4_s1_flush_mode_change_settles_old_page_change',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'page-change'
        && thenCount === 1 && timersAfterModeFlush === 1
        && newSnap && newSnap.pageEpoch > pe0,
        { out, thenCount, timersAfterModeFlush, newSnap: newSnap && { pe: newSnap.pageEpoch, rev: newSnap.revision }, pe0 })
      c.observer.dispose()
    }

    {
      makeFixture()
      const c = createObs({ now: 77000, win: null })
      let thenCount = 0
      let ticket = null
      let p = null
      c.observer.sync()
      // sync 已安排初始 event timer；按需请求加入同一 pending flight
      ticket = c.observer.requestRefresh()
      p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.timers.runAll(1)
      await microtasks()
      const out = await p
      check('r4_s1_flush_no_win_early_return_settles_once',
        ticket.accepted === true && ticket.coalesced === true
        && out && out.status === 'cancelled' && out.reason === 'page-change'
        && thenCount === 1 && c.timers.activeCount() === 0,
        { ticket: { accepted: ticket.accepted, coalesced: ticket.coalesced }, out, thenCount })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-nodoc" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 78000 })
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      // 白盒注入：模拟 flush 执行前 doc 缺失（覆盖 !doc || !win 分支）
      c.observer.docOverride = null
      c.timers.runAll(1)
      await microtasks()
      const out = await p
      check('r4_s1_flush_no_doc_early_return_settles_once',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'page-change'
        && thenCount === 1 && c.timers.activeCount() === 0,
        { out, thenCount })
      c.observer.dispose()
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-s1-routedisabled" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 78500 })
      const ticket = c.observer.requestRefresh()
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.state.route = { routeName: null, routePath: '/login' }
      c.timers.runAll(1)
      await microtasks()
      const out = await p
      check('r4_s1_flush_route_disabled_early_return_settles',
        ticket.accepted === true && out && out.status === 'cancelled' && out.reason === 'page-change'
        && thenCount === 1 && c.observer.getSnapshot() === null
        && c.observer.getDiagnostics().eventSubscriptions === 1
        && c.timers.activeCount() === 0,
        { out, thenCount, snapshot: c.observer.getSnapshot(), diag: c.observer.getDiagnostics() })
      c.observer.dispose()
    }

    {
      makeFixture()
      const c = initObs({ now: 79000 })
      c.observer.dispose()
      const disposedReject = c.observer.requestRefresh()
      const c2 = createObs({ now: 79000, flags: [] })
      const inactiveReject = c2.observer.requestRefresh()
      const c3 = initObs({ now: 79000 })
      c3.state.route = { routeName: null, routePath: '/login' }
      const routeReject = c3.observer.requestRefresh()
      setDocHidden(true)
      try {
        const hiddenReject = c3.observer.requestRefresh()
        check('r4_s1_request_reject_gates_no_promise',
          disposedReject.accepted === false && disposedReject.reason === 'disposed'
          && inactiveReject.accepted === false && inactiveReject.reason === 'inactive'
          && routeReject.accepted === false && routeReject.reason === 'route-disabled'
          && hiddenReject.accepted === false && hiddenReject.reason === 'hidden'
          && !('completion' in disposedReject) && !('completion' in hiddenReject),
          { disposedReject, inactiveReject, routeReject, hiddenReject })
      } finally {
        restoreDocVisibility()
        c2.observer.dispose()
        c3.observer.dispose()
      }
    }

    // ============================================================
    // S2 / #11 / S5 — Host Proxy 立即 dispose 与 Host 替换隔离
    // ============================================================
    {
      makeFixture('<div data-living-pet-world-id="r4-host-a" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const ctx = await setupHost()
      try {
        const snap = ctx.host.world.getSnapshot()
        const staleNow = snap ? snap.capturedAt + 6000 : Date.now() + 6000
        const d1 = ctx.consumer.requestRefreshIfStale({ now: staleNow })
        const d2 = ctx.consumer.requestRefreshIfStale({ now: staleNow })
        let n1 = 0, n2 = 0
        const p1 = d1.status === 'refresh' ? d1.completion.then((o) => { n1 += 1; return o }) : Promise.resolve(null)
        const p2 = d2.status === 'refresh' ? d2.completion.then((o) => { n2 += 1; return o }) : Promise.resolve(null)
        const startedAt = Date.now()
        destroyPetRuntimeHost(ctx.host)
        await microtasks(10)
        const o1 = await p1
        const o2 = await p2
        const elapsed = Date.now() - startedAt
        await sleep(140)
        check('r4_s2_host_dispose_immediately_settles_pending_proxy_tickets',
          snap !== null && d1.status === 'refresh' && d2.status === 'refresh'
          && d1.coalesced === false && d2.coalesced === true
          && d1.requestId === d2.requestId
          && o1 && o2 && o1.status === 'cancelled' && o2.status === 'cancelled'
          && (o1.reason === 'provider-replaced' || o1.reason === 'host-disposed' || o1.reason === 'consumer-disposed')
          && (o2.reason === 'provider-replaced' || o2.reason === 'host-disposed' || o2.reason === 'consumer-disposed')
          && n1 === 1 && n2 === 1 && elapsed < 100
          && ctx.host.world.getSnapshot() === null && ctx.host.runtime.getState() === 'destroyed',
          { d1: { status: d1.status, coalesced: d1.coalesced, requestId: d1.requestId, reason: d1.reason }, d2: { status: d2.status, coalesced: d2.coalesced, requestId: d2.requestId, reason: d2.reason }, o1, o2, n1, n2, elapsed })
      } finally {
        await teardownHost(ctx)
      }
    }

    {
      makeFixture('<div data-living-pet-world-id="r4-host-replace" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const ctxA = await setupHost()
      let ctxB = null
      try {
        const snapA = ctxA.host.world.getSnapshot()
        const staleNow = snapA ? snapA.capturedAt + 6000 : Date.now() + 6000
        const dA = ctxA.consumer.requestRefreshIfStale({ now: staleNow })
        let thenCountA = 0
        const oldCompletion = dA.status === 'refresh'
          ? dA.completion.then((o) => { thenCountA += 1; return o })
          : Promise.resolve(null)
        destroyPetRuntimeHost(ctxA.host)
        try { ctxA.adapter.dispose() } catch {}
        ctxB = await setupHost()
        const snapB0 = ctxB.host.world.getSnapshot()
        const revB0 = snapB0 ? snapB0.revision : null
        let thenCountA2 = thenCountA
        const oldOut = await oldCompletion
        await sleep(140)
        const snapB1 = ctxB.host.world.getSnapshot()
        // 新 Host 的 Provider 只能由新实例自身请求触发；旧 A completion 不改变 B 的 revision/状态
        const freshB = ctxB.consumer.requestRefreshIfStale({ now: Date.now() })
        let freshBCancelled = false
        if (freshB.status === 'refresh') {
          const fp = freshB.completion
          ctxB.consumer.dispose()
          const fo = await fp
          freshBCancelled = fo && fo.status === 'cancelled'
        }
        check('r4_11_host_replace_old_request_cannot_wake_new_instance',
          snapA !== null && dA.status === 'refresh'
          && oldOut && oldOut.status === 'cancelled'
          && (oldOut.reason === 'provider-replaced' || oldOut.reason === 'host-disposed' || oldOut.reason === 'consumer-disposed')
          && thenCountA2 === 1
          && snapB0 !== null && snapB1 !== null && snapB1.revision === revB0
          && ctxB.host.runtime.getState() === 'running'
          && ctxB.host.world.getSnapshot() !== null
          && (freshB.status === 'fresh' || freshB.status === 'unavailable' || freshBCancelled),
          { dA: dA.status, oldOut, thenCountA2, revB0, revB1: snapB1 && snapB1.revision, bState: ctxB.host.runtime.getState(), freshB: freshB.status })
      } finally {
        await teardownHost(ctxA)
        await teardownHost(ctxB)
      }
    }

    // ============================================================
    // S5 / S1 — 旧 Observer timer 回调晚到与 Host 销毁后旧结果 no-op
    // ============================================================
    {
      makeFixture('<div data-living-pet-world-id="r4-late" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 80000 })
      const rev0 = c.observer.getSnapshot().revision
      const ticket = c.observer.requestRefresh()
      const rawTimer = c.timers.peek()[0]
      let thenCount = 0
      const p = ticket.accepted ? ticket.completion.then((o) => { thenCount += 1; return o }) : Promise.resolve(null)
      c.observer.dispose()
      if (rawTimer) rawTimer.fn()
      await microtasks()
      const out = await p
      check('r4_s5_old_timer_callback_after_dispose_noop',
        ticket.accepted === true && out && out.status === 'cancelled'
        && thenCount === 1 && c.observer.getSnapshot() === null
        && c.observer.getRevision() === rev0 && c.timers.activeCount() === 0,
        { out, thenCount, revAfter: c.observer.getRevision(), rev0, active: c.timers.activeCount() })
    }

    // ============================================================
    // #10 / #12 / #8 / #6 — 额外拒绝/边界覆盖
    // ============================================================
    {
      makeFixture('<div data-living-pet-world-id="r4-pet-off" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')
      const c = initObs({ now: 81000 })
      c.state.petEnabled = false
      c.observer.sync()
      const reject = c.observer.requestRefresh()
      check('r4_t07_pet_disabled_teardown_rejects_refresh',
        reject.accepted === false && reject.reason === 'inactive'
        && c.observer.getSnapshot() === null && c.timers.activeCount() === 0,
        { reject, snapshot: c.observer.getSnapshot(), timers: c.timers.activeCount() })
      c.observer.dispose()
    }

    restoreDocVisibility()
  } catch (err) {
    check('stage9_2_r4_core_test_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    try { restoreDocVisibility() } catch {}
    for (const observer of Array.from(activeObservers)) {
      try { observer.dispose() } catch {}
    }
    activeObservers.clear()
    while (cleanupCallbacks.length) {
      try { cleanupCallbacks.pop()() } catch {}
    }
    try {
      if (savedFlagsRaw === null) localStorage.removeItem(PET_FEATURE_STORAGE_KEY)
      else localStorage.setItem(PET_FEATURE_STORAGE_KEY, savedFlagsRaw)
    } catch {}
    try { if (fixtureRoot) fixtureRoot.remove() } catch {}
  }

  return {
    ok: checks.every((c) => c.ok),
    total: checks.length,
    failed: checks.filter((c) => !c.ok).length,
    checks,
  }
})()
