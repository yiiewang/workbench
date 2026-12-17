(async () => {
  const checks = []
  const unknowns = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail: detail || {} })
  const microtasks = async (count = 14) => {
    for (let i = 0; i < count; i += 1) await Promise.resolve()
  }
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

  let fixtureRoot = null
  let restoreSetProbe = null
  let savedFlagsRaw = null
  const pendingRelease = []
  const hostContexts = []

  function createDeferred() {
    let resolveFn
    let rejectFn
    let resolveCalls = 0
    const promise = new Promise((resolve, reject) => { resolveFn = resolve; rejectFn = reject })
    return {
      promise,
      resolve(value) { resolveCalls += 1; resolveFn(value) },
      reject(error) { rejectFn(error) },
      get resolveCalls() { return resolveCalls },
    }
  }

  function createTicketWatch(completion) {
    const watch = { count: 0, rejected: 0, outcomes: [], firstOutcome: null }
    watch.donePromise = completion.then(
      (outcome) => { watch.count += 1; watch.outcomes.push(outcome); if (!watch.firstOutcome) watch.firstOutcome = outcome; return { kind: 'fulfilled', outcome } },
      (error) => { watch.rejected += 1; watch.outcomes.push({ status: 'rejected', error: String(error) }); return { kind: 'rejected', error: String(error) } },
    )
    return watch
  }

  async function raceTimeout(promise, ms = 120) {
    let timerId = null
    const timeout = new Promise((resolve) => { timerId = setTimeout(() => resolve({ kind: 'timeout' }), ms) })
    try {
      return await Promise.race([promise, timeout])
    } finally {
      if (timerId !== null) clearTimeout(timerId)
    }
  }

  function installTicketSetProbe() {
    const originalAdd = Set.prototype.add
    const originalDelete = Set.prototype.delete
    const events = { adds: [], deletes: [] }
    const isTicketLike = (value) => !!value && typeof value === 'object'
      && typeof value.requestId === 'number'
      && typeof value.resolve === 'function'
      && typeof value.settled === 'boolean'
    Set.prototype.add = function patchedAdd(value) {
      const result = originalAdd.call(this, value)
      if (isTicketLike(value)) events.adds.push({ requestId: value.requestId, sizeAfter: this.size })
      return result
    }
    Set.prototype.delete = function patchedDelete(value) {
      const existed = this.has(value)
      const result = originalDelete.call(this, value)
      if (isTicketLike(value)) events.deletes.push({ requestId: value.requestId, existed, result, sizeAfter: this.size })
      return result
    }
    restoreSetProbe = () => {
      Set.prototype.add = originalAdd
      Set.prototype.delete = originalDelete
      restoreSetProbe = null
    }
    return events
  }

  try {
    const { PetEventBus } = await import('/src/platform/events')
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts')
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
    fixtureRoot.id = 'pet9-2-r5-s2-fixture-root'
    fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99999;background:#fff;'
    document.body.appendChild(fixtureRoot)

    function makeFixture() {
      fixtureRoot.innerHTML = `
        <div class="d-shell" style="width:800px;height:600px;display:flex;flex-direction:column;position:relative;overflow:hidden;">
          <div class="d-body" style="flex:1;min-height:0;display:flex;position:relative;">
            <div class="main" data-living-pet-world-id="${UIWORLD_LAYOUT_REGION_ID}" data-living-pet-role="container"
              style="position:relative;width:800px;height:600px;flex:1;min-height:0;overflow:auto;">
              <div data-living-pet-world-id="r5-s2-card" data-living-pet-role="card"
                style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>
            </div>
          </div>
        </div>`
      return fixtureRoot.querySelector('.main')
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
      await sleep(140)
      for (let i = 0; i < 10; i += 1) {
        const diag = host.world.getDiagnostics()
        if (diag.hasSnapshot && !diag.pendingRefresh) break
        await sleep(50)
      }
      const consumer = moveMod.createUIWorldMoveConsumer()
      const consent = moveMod.createUIWorldFeatureConsentConsumer()
      const ctx = { host, adapter, consumer, consent }
      hostContexts.push(ctx)
      return ctx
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

    makeFixture()

    // ============================================================
    // S2 Host：永不 resolve 的底层 Observer completion
    // ============================================================
    {
      const ctx = await setupHost()
      const rawDeferred = createDeferred()
      pendingRelease.push(rawDeferred)
      let setEvents = null
      try {
        const snap = ctx.host.world.getSnapshot()
        const staleNow = snap ? snap.capturedAt + 6000 : Date.now() + 6000
        const originalRequestRefresh = ctx.host.world.requestRefresh
        const patchedRequestId = 9001
        ctx.host.world.requestRefresh = function patchedWorldRequestRefresh() {
          return {
            accepted: true,
            coalesced: false,
            requestId: patchedRequestId,
            completion: rawDeferred.promise,
          }
        }
        setEvents = installTicketSetProbe()
        const decision = ctx.consumer.requestRefreshIfStale({ now: staleNow })
        const watch = decision.status === 'refresh' ? createTicketWatch(decision.completion) : null
        await microtasks()
        const pendingBeforeDispose = !!(watch && watch.count === 0 && decision.status === 'refresh')
        const addsBeforeDispose = setEvents.adds.map((e) => ({ requestId: e.requestId, sizeAfter: e.sizeAfter }))

        // Host 销毁（同步 cleanup -> proxy.dispose，底层 rawDeferred 仍保持 pending）
        destroyPetRuntimeHost(ctx.host)
        const race = watch ? await raceTimeout(watch.donePromise, 120) : { kind: 'no-watch' }
        await microtasks()
        const underlyingResolvedBeforeCheck = rawDeferred.resolveCalls > 0
        const hostDestroyed = ctx.host.runtime.getState() === 'destroyed'
        const snapshotAfterDestroy = ctx.host.world.getSnapshot()
        check('r5_s2_host_ticket_settles_cancelled_without_underlying_resolution',
          decision.status === 'refresh' && decision.requestId === patchedRequestId
          && watch !== null && pendingBeforeDispose && race.kind === 'fulfilled'
          && watch.count === 1 && watch.rejected === 0
          && watch.firstOutcome && watch.firstOutcome.status === 'cancelled'
          && (watch.firstOutcome.reason === 'provider-replaced' || watch.firstOutcome.reason === 'host-disposed')
          && underlyingResolvedBeforeCheck === false && rawDeferred.resolveCalls === 0
          && hostDestroyed === true && snapshotAfterDestroy === null,
          {
            decision: { status: decision.status, coalesced: decision.coalesced, requestId: decision.requestId },
            pendingBeforeDispose,
            completionCount: watch && watch.count,
            rejectedCount: watch && watch.rejected,
            outcome: watch && watch.firstOutcome,
            underlyingResolveCalls: rawDeferred.resolveCalls,
            underlyingResolvedBeforeCheck,
            hostDestroyed,
            snapshotAfterDestroy,
            raceKind: race.kind,
          })

        const deletesAfterDispose = setEvents.deletes.map((e) => ({
          requestId: e.requestId, existed: e.existed, result: e.result, sizeAfter: e.sizeAfter,
        }))
        check('r5_s2_host_pending_proxy_tickets_cleared',
          setEvents.adds.length >= 2
          && addsBeforeDispose.some((e) => e.requestId === patchedRequestId && e.sizeAfter === 1)
          && setEvents.deletes.length >= 2
          && setEvents.deletes.every((e) => e.existed === true && e.result === true && e.sizeAfter === 0)
          && deletesAfterDispose.some((e) => e.requestId === patchedRequestId),
          { adds: addsBeforeDispose, deletes: deletesAfterDispose })

        // 最后释放底层 never-resolving promise：旧结果只能 no-op
        rawDeferred.resolve({ status: 'refreshed', requestId: patchedRequestId, revision: 999, pageEpoch: 9, capturedAt: Date.now() })
        await microtasks()
        const completionCountAfterLate = watch ? watch.count : -1
        const outcomeAfterLate = watch ? watch.firstOutcome : null
        check('r5_s2_host_late_underlying_resolution_noop',
          rawDeferred.resolveCalls === 1 && watch && watch.count === 1 && watch.rejected === 0
          && completionCountAfterLate === 1 && outcomeAfterLate
          && outcomeAfterLate.status === 'cancelled'
          && outcomeAfterLate === watch.firstOutcome
          && setEvents.deletes.length >= 2,
          {
            rawResolveCalls: rawDeferred.resolveCalls,
            completionCountAfterLate,
            outcomeAfterLate,
            sameOutcomeReference: outcomeAfterLate === (watch && watch.firstOutcome),
          })
        ctx.host.world.requestRefresh = originalRequestRefresh
      } finally {
        if (restoreSetProbe) restoreSetProbe()
        if (rawDeferred.resolveCalls === 0) {
          try { rawDeferred.resolve({ status: 'cancelled', requestId: 9001, reason: 'teardown' }) } catch {}
        }
        await teardownHost(ctx)
      }
    }

    // ============================================================
    // S2 Consumer：永不 resolve 的底层 Provider completion
    // ============================================================
    {
      const rawDeferred = createDeferred()
      pendingRelease.push(rawDeferred)
      const requestId = 4242
      let registration = null
      let consumer = null
      let setEvents = null
      try {
        const provider = {
          takeSuggestion: () => null,
          validateSuggestion: () => ({ ok: false, reason: 'no-provider' }),
          requestRefreshIfStale: () => ({
            status: 'refresh',
            coalesced: false,
            requestId,
            completion: rawDeferred.promise,
          }),
        }
        registration = moveMod.registerUIWorldMoveSuggestionProvider(provider)
        consumer = moveMod.createUIWorldMoveConsumer()
        setEvents = installTicketSetProbe()
        const decision = consumer.requestRefreshIfStale({ now: Date.now() })
        const watch = decision.status === 'refresh' ? createTicketWatch(decision.completion) : null
        await microtasks()
        const pendingBeforeDispose = !!(watch && watch.count === 0 && decision.status === 'refresh')
        const addsBeforeDispose = setEvents.adds.map((e) => ({ requestId: e.requestId, sizeAfter: e.sizeAfter }))

        consumer.dispose()
        const race = watch ? await raceTimeout(watch.donePromise, 120) : { kind: 'no-watch' }
        await microtasks()
        const afterDisposeDecision = consumer.requestRefreshIfStale({ now: Date.now() })
        consumer.dispose()
        check('r5_s2_consumer_ticket_settles_cancelled_without_underlying_resolution',
          decision.status === 'refresh' && decision.requestId === requestId
          && watch !== null && pendingBeforeDispose && race.kind === 'fulfilled'
          && watch.count === 1 && watch.rejected === 0
          && watch.firstOutcome && watch.firstOutcome.status === 'cancelled'
          && watch.firstOutcome.reason === 'consumer-disposed'
          && rawDeferred.resolveCalls === 0
          && afterDisposeDecision.status === 'unavailable' && afterDisposeDecision.reason === 'no-provider',
          {
            decision: { status: decision.status, coalesced: decision.coalesced, requestId: decision.requestId },
            pendingBeforeDispose,
            completionCount: watch && watch.count,
            rejectedCount: watch && watch.rejected,
            outcome: watch && watch.firstOutcome,
            underlyingResolveCalls: rawDeferred.resolveCalls,
            afterDisposeDecision,
            raceKind: race.kind,
          })

        const deletesAfterDispose = setEvents.deletes.map((e) => ({
          requestId: e.requestId, existed: e.existed, result: e.result, sizeAfter: e.sizeAfter,
        }))
        check('r5_s2_consumer_pending_tickets_cleared',
          setEvents.adds.length === 1
          && addsBeforeDispose[0] && addsBeforeDispose[0].requestId === requestId && addsBeforeDispose[0].sizeAfter === 1
          && setEvents.deletes.length === 1
          && deletesAfterDispose[0] && deletesAfterDispose[0].requestId === requestId
          && deletesAfterDispose[0].existed === true && deletesAfterDispose[0].result === true
          && deletesAfterDispose[0].sizeAfter === 0,
          { adds: addsBeforeDispose, deletes: deletesAfterDispose })

        rawDeferred.resolve({ status: 'refreshed', requestId, revision: 888, pageEpoch: 8, capturedAt: Date.now() })
        await microtasks()
        const completionCountAfterLate = watch ? watch.count : -1
        const outcomeAfterLate = watch ? watch.firstOutcome : null
        check('r5_s2_consumer_late_underlying_resolution_noop',
          rawDeferred.resolveCalls === 1 && watch && watch.count === 1 && watch.rejected === 0
          && completionCountAfterLate === 1 && outcomeAfterLate
          && outcomeAfterLate.status === 'cancelled' && outcomeAfterLate.reason === 'consumer-disposed'
          && outcomeAfterLate === watch.firstOutcome
          && setEvents.deletes.length === 1,
          {
            rawResolveCalls: rawDeferred.resolveCalls,
            completionCountAfterLate,
            outcomeAfterLate,
            sameOutcomeReference: outcomeAfterLate === (watch && watch.firstOutcome),
          })
      } finally {
        if (restoreSetProbe) restoreSetProbe()
        if (registration) { try { registration.unregister() } catch {} }
        if (consumer) { try { consumer.dispose() } catch {} }
        if (rawDeferred.resolveCalls === 0) {
          try { rawDeferred.resolve({ status: 'cancelled', requestId, reason: 'teardown' }) } catch {}
        }
      }
    }

    unknowns.push({
      id: 's2_internal_pending_set_size_accessor',
      reason: 'Host pendingProxyTickets 与 Consumer pendingTickets 均位于闭包内、生产公开 API 未暴露 size 访问器；R5 通过标准 Set.prototype.add/delete 的测试期只读探针观察 ticket-like 对象添加与删除（sizeAfter=0）取得集合清空的直接行为证据，未修改生产代码或暴露内部状态。',
    })
  } catch (err) {
    check('stage9_2_r5_s2_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    if (restoreSetProbe) { try { restoreSetProbe() } catch {} }
    for (const d of pendingRelease) {
      if (d.resolveCalls === 0) { try { d.resolve({ status: 'cancelled', requestId: 0, reason: 'teardown' }) } catch {} }
    }
    while (hostContexts.length > 0) {
      try { await teardownHost(hostContexts.pop()) } catch {}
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
    unknowns,
  }
})()
