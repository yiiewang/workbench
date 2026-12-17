(async () => {
  const checks = []
  const unknowns = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail: detail || {} })
  const microtasks = async (count = 14) => {
    for (let i = 0; i < count; i += 1) await Promise.resolve()
  }

  const activeObservers = new Set()
  let fixtureRoot = null

  function setDocHidden(hidden) {
    Object.defineProperty(document, 'hidden', { configurable: true, get: () => hidden === true })
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => (hidden ? 'hidden' : 'visible') })
  }

  function restoreDocVisibility() {
    try { delete document.hidden } catch {}
    try { delete document.visibilityState } catch {}
  }

  try {
    const { PetEventBus } = await import('/src/platform/events')
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts')
    const {
      UIWorldObserver,
      UIWORLD_ON_DEMAND_REFRESH_MIN_INTERVAL_MS,
      UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS,
    } = await import('/src/living-pet/world/UIWorldObserver.ts')
    const { UIWORLD_LAYOUT_REGION_ID } = await import('/src/living-pet/world/UIWorldRegion.ts')

    class FakeStorage {
      constructor(initial = {}) { this.data = new Map(Object.entries(initial)) }
      getItem(k) { return this.data.has(k) ? this.data.get(k) : null }
      setItem(k, v) { this.data.set(k, String(v)) }
    }

    fixtureRoot = document.createElement('div')
    fixtureRoot.id = 'pet9-2-r5-s1-fixture-root'
    fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99999;background:#fff;'
    document.body.appendChild(fixtureRoot)

    function makeFixture(children = '') {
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
      const runAll = (limit = 12) => {
        let count = 0
        while (timers.size > 0 && count < limit) {
          const first = timers.values().next().value
          timers.delete(first.id)
          first.fn()
          count += 1
        }
        return count
      }
      return { setTimeoutFn, clearTimeoutFn, peek, runAll, activeCount: () => timers.size, get calls() { return seq } }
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
            throw new Error('r5-injected-flush-now-error')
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
      c.timers.runAll(5)
      return c
    }

    function watchTicket(ticket) {
      const watch = {
        accepted: ticket.accepted === true,
        reason: ticket.accepted ? undefined : ticket.reason,
        requestId: ticket.accepted ? ticket.requestId : null,
        coalesced: ticket.accepted ? ticket.coalesced : undefined,
        completionCount: 0,
        rejectedCount: 0,
        outcomes: [],
      }
      if (ticket.accepted) {
        ticket.completion.then(
          (outcome) => { watch.completionCount += 1; watch.outcomes.push(outcome) },
          (error) => { watch.rejectedCount += 1; watch.outcomes.push({ status: 'rejected', error: String(error) }) },
        )
      }
      return watch
    }

    async function settleWatch(watch) {
      await microtasks()
      return {
        accepted: watch.accepted,
        reason: watch.reason,
        requestId: watch.requestId,
        coalesced: watch.coalesced,
        completionCount: watch.completionCount,
        rejectedCount: watch.rejectedCount,
        outcome: watch.outcomes.length > 0 ? watch.outcomes[watch.outcomes.length - 1] : null,
        duplicateResolve: watch.completionCount > 1 || watch.rejectedCount > 0,
        outstandingWaiter: watch.accepted && watch.completionCount === 0 && watch.rejectedCount === 0,
      }
    }

    function snapshotAfter(observer) {
      const snap = observer.getSnapshot()
      if (!snap) return null
      return { revision: snap.revision, pageEpoch: snap.pageEpoch, capturedAt: snap.capturedAt }
    }

    function detailOf(wf, observer, extra = {}) {
      return Object.assign({
        accepted: wf.accepted,
        completionCount: wf.completionCount,
        rejectedCount: wf.rejectedCount,
        outcome: wf.outcome,
        outstandingWaiter: wf.outstandingWaiter,
        duplicateResolve: wf.duplicateResolve,
        snapshotAfter: snapshotAfter(observer),
      }, extra)
    }

    makeFixture('<div data-living-pet-world-id="r5-s1-card" data-living-pet-role="card" style="position:absolute;left:20px;top:20px;width:120px;height:90px;"></div>')

    // 1) 正常 flush 成功
    {
      const c = initObs({ now: 10000 })
      const snap0 = c.observer.getSnapshot()
      c.clock.now = 11000
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.timers.runAll(2)
      const wf = await settleWatch(watch)
      const snap1 = c.observer.getSnapshot()
      check('r5_s1_flush_success',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'refreshed'
        && snap0 && snap1 && snap1.revision === snap0.revision + 1
        && wf.outcome.revision === snap1.revision && wf.outcome.pageEpoch === snap1.pageEpoch
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, {
          initialSnapshot: { revision: snap0.revision, pageEpoch: snap0.pageEpoch, capturedAt: snap0.capturedAt },
          timersActive: c.timers.activeCount(),
          snapshotPublished: snap1 !== null,
        }))
      c.observer.dispose()
    }

    // 2) inactive（flush 内检测 feature 关闭 -> teardownAll -> cancelled teardown）
    {
      const c = initObs({ now: 12000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.flags.setFlag('uiWorldGeometry', false)
      c.timers.runAll(1)
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_inactive_flush',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'teardown'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null && diag.active === false
        && diag.eventSubscriptions === 0 && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag, timersActive: c.timers.activeCount() }))
      c.observer.dispose()
    }

    // 3) document hidden（flush 内 isDocumentHidden 出口）
    {
      const c = initObs({ now: 14000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      setDocHidden(true)
      try {
        c.timers.runAll(1)
        const wf = await settleWatch(watch)
        const diag = c.observer.getDiagnostics()
        check('r5_s1_document_hidden_flush',
          ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
          && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'hidden'
          && wf.outstandingWaiter === false && wf.duplicateResolve === false
          && c.observer.getSnapshot() === null && diag.hidden === true
          && c.timers.activeCount() === 0,
          detailOf(wf, c.observer, { diagnostics: diag }))
      } finally {
        restoreDocVisibility()
        c.observer.dispose()
      }
    }

    // 4) no route（flush 内 route disabled）
    {
      const c = initObs({ now: 16000, route: '/' })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.state.route = { routeName: null, routePath: '/login' }
      c.timers.runAll(1)
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_no_route_flush',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'page-change'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null
        && diag.routeMode === 'disabled' && diag.eventSubscriptions === 1
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag }))
      c.observer.dispose()
    }

    // 5) mode change（flush 内 route mode 切换 -> deactivate 旧 + activate 新 pageEpoch）
    {
      const c = initObs({ now: 18000, route: '/' })
      const pe0 = c.observer.getSnapshot().pageEpoch
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.state.route = { routeName: null, routePath: '/file' }
      c.timers.runAll(1)
      const intermediateSnapshot = c.observer.getSnapshot()
      const timersAfterOldFlush = c.timers.activeCount()
      const wf = await settleWatch(watch)
      c.timers.runAll(2)
      await microtasks()
      const finalSnapshot = c.observer.getSnapshot()
      check('r5_s1_mode_change_flush',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'page-change'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && intermediateSnapshot === null && timersAfterOldFlush === 1
        && finalSnapshot !== null && finalSnapshot.pageEpoch > pe0
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, {
          initialPageEpoch: pe0,
          intermediateSnapshot: intermediateSnapshot ? { revision: intermediateSnapshot.revision, pageEpoch: intermediateSnapshot.pageEpoch } : null,
          timersAfterOldFlush,
          finalSnapshot: finalSnapshot ? { revision: finalSnapshot.revision, pageEpoch: finalSnapshot.pageEpoch } : null,
        }))
      c.observer.dispose()
    }

    // 6) no window（公开 options.win=null，flush 内 !win 出口）
    {
      const c = createObs({ now: 20000, win: null })
      c.observer.sync()
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.timers.runAll(1)
      const wf = await settleWatch(watch)
      check('r5_s1_no_window_flush',
        ticket.accepted === true && ticket.coalesced === true
        && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'page-change'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { coalesced: ticket.coalesced, timersActive: c.timers.activeCount() }))
      c.observer.dispose()
    }

    // 7) no document（公开 options.doc=null：前置门禁拒绝，无法产生 accepted flight）
    {
      const c = createObs({ now: 21000, doc: null })
      c.observer.sync()
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_no_document_reject_no_accepted_flight',
        ticket.accepted === false && ticket.reason === 'inactive'
        && wf.completionCount === 0 && wf.outstandingWaiter === false
        && wf.duplicateResolve === false && c.observer.getSnapshot() === null
        && diag.pageActive === false && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { rejectionReason: ticket.reason, diagnostics: diag, timersActive: c.timers.activeCount() }))
      c.observer.dispose()
      unknowns.push({
        id: 's1_no_document_flush_with_accepted_flight',
        reason: 'options.doc=null 时 activatePage 因 !getDoc() 不建立 pageActive，requestRefresh 在公开门禁被拒绝，无法产生 accepted flight；flushInternal !doc 独立分支在公开 options 下不可达；!doc||!win 共享出口已由 no_window_flush 覆盖。',
      })
    }

    // 8) flush 异常（公开 now 注入 throw -> failed(error)，不发布/不递增 revision）
    {
      const c = initObs({ now: 22000 })
      const snap0 = c.observer.getSnapshot()
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.clock.throwNext = true
      c.timers.runAll(1)
      const wf = await settleWatch(watch)
      const snap1 = c.observer.getSnapshot()
      c.clock.now = 22000 + UIWORLD_ON_DEMAND_REFRESH_FAILURE_COOLDOWN_MS - 1
      const cooling = c.observer.requestRefresh()
      check('r5_s1_flush_exception_failed_cooldown',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'failed' && wf.outcome.reason === 'error'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && snap0 && snap1 && snap1.revision === snap0.revision
        && cooling.accepted === false && cooling.reason === 'cooldown'
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, {
          initialRevision: snap0 && snap0.revision,
          snapshotRevisionAfterFailure: snap1 && snap1.revision,
          cooldownReject: cooling,
        }))
      c.observer.dispose()
    }

    // 9) cancelRefresh（公开 visibilitychange hidden 事件路径）
    {
      const c = initObs({ now: 24000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      setDocHidden(true)
      try {
        document.dispatchEvent(new Event('visibilitychange'))
        const wf = await settleWatch(watch)
        const diag = c.observer.getDiagnostics()
        check('r5_s1_cancel_refresh_visibility_hidden',
          ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
          && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'hidden'
          && wf.outstandingWaiter === false && wf.duplicateResolve === false
          && c.observer.getSnapshot() === null && diag.hidden === true
          && diag.eventSubscriptions > 0 && c.timers.activeCount() === 0,
          detailOf(wf, c.observer, { diagnostics: diag, path: 'visibilitychange-hidden' }))
      } finally {
        restoreDocVisibility()
        c.observer.dispose()
      }
    }

    // 10) deactivate（公开 page:deactivated 事件路径）
    {
      const c = initObs({ now: 26000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.events.emit('page:deactivated', { pageId: '/', routeName: null, routePath: '/', timestamp: 1 })
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_deactivate_page_event',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'page-change'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null && diag.pageActive === false
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag, path: 'page:deactivated' }))
      c.observer.dispose()
    }

    // 11) teardown（公开 flags 关闭 + sync）
    {
      const c = initObs({ now: 28000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      c.flags.setFlag('uiWorldGeometry', false)
      c.observer.sync()
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_teardown_geometry_off_sync',
        ticket.accepted === true && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'teardown'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null && diag.eventSubscriptions === 0
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag }))
      c.observer.dispose()
    }

    // 12) pause（公开 pause + 捕获的旧 timer 回调晚到）
    {
      const c = initObs({ now: 30000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      const rawTimer = c.timers.peek()[0] || null
      c.observer.pause()
      if (rawTimer) rawTimer.fn()
      const wf = await settleWatch(watch)
      const diag = c.observer.getDiagnostics()
      check('r5_s1_pause_cancels_and_stale_timer_noop',
        ticket.accepted === true && rawTimer !== null
        && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'teardown'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && c.observer.getSnapshot() === null && diag.eventSubscriptions === 0
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag, staleTimerInvoked: rawTimer !== null }))
      c.observer.dispose()
    }

    // 13) dispose（公开 dispose + 旧 timer 回调晚到 + 后续拒绝）
    {
      const c = initObs({ now: 32000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      const rawTimer = c.timers.peek()[0] || null
      c.observer.dispose()
      if (rawTimer) rawTimer.fn()
      const wf = await settleWatch(watch)
      const rejectedAfter = c.observer.requestRefresh()
      const diag = c.observer.getDiagnostics()
      check('r5_s1_dispose_cancels_and_rejects_after',
        ticket.accepted === true && rawTimer !== null
        && wf.completionCount === 1 && wf.rejectedCount === 0
        && wf.outcome && wf.outcome.status === 'cancelled' && wf.outcome.reason === 'disposed'
        && wf.outstandingWaiter === false && wf.duplicateResolve === false
        && rejectedAfter.accepted === false && rejectedAfter.reason === 'disposed'
        && c.observer.getSnapshot() === null && diag.disposed === true
        && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { diagnostics: diag, rejectedAfter, staleTimerInvoked: rawTimer !== null }))
    }

    // 14) 已取消 timer 的旧回调晚到（独立验证不发布快照/不重复 settle）
    {
      const c = initObs({ now: 34000 })
      const ticket = c.observer.requestRefresh()
      const watch = watchTicket(ticket)
      const rawTimer = c.timers.peek()[0] || null
      c.observer.pause()
      const beforeLate = snapshotAfter(c.observer)
      if (rawTimer) rawTimer.fn()
      await microtasks()
      const afterLate = snapshotAfter(c.observer)
      const wf = await settleWatch(watch)
      check('r5_s1_stale_timer_callback_late_noop',
        ticket.accepted === true && rawTimer !== null && beforeLate === null && afterLate === null
        && wf.completionCount === 1 && wf.rejectedCount === 0 && wf.duplicateResolve === false
        && wf.outcome && wf.outcome.status === 'cancelled'
        && c.observer.getSnapshot() === null && c.timers.activeCount() === 0,
        detailOf(wf, c.observer, { staleTimerInvoked: rawTimer !== null }))
      c.observer.dispose()
      unknowns.push({
        id: 's1_timer_generation_early_exit',
        reason: 'scheduleRefresh 回调中 generation !== observationGeneration 分支要求 refreshTimer 仍等于 handle 且 generation 被 detach 而未 cancel；公开接口 detach/deactivate/hidden/teardown/pause/dispose 均同时 cancelRefresh/timer，无公开入口可在保留当前 timer handle 时仅递增 observationGeneration；R5 不以私有字段修改触发，改以旧 timer 回调晚到 no-op 验证旧回调隔离；该精确分支为 UNKNOWN。',
      })
      unknowns.push({
        id: 's1_flush_disposed_early_return',
        reason: 'flushInternal 首行 disposed 提前 return 在公开流程中不可达：dispose() 先 cancelRefresh 取消 timer、结算 flight；timer 回调入口也先检查 disposed/generation 再 flush；accepted flight 的 disposed 语义已由 dispose_cancels_and_rejects_after 覆盖，该内部防御分支为 UNKNOWN。',
      })
      unknowns.push({
        id: 's1_flush_page_inactive_or_hidden_field_early_return',
        reason: 'flushInternal 的 if (!pageActive || this.hidden) return 需在 accepted flight 存在时 field hidden/pageActive 已失活但 refresh 未被 cancel；公开 sync/visibilitychange/page 事件在置失活时同步 cancelRefresh，无法独立触发该行；document hidden 出口由 document_hidden_flush 覆盖，page 失活由 deactivate_page_event 覆盖，该内部防御分支为 UNKNOWN。',
      })
    }

    restoreDocVisibility()
  } catch (err) {
    check('stage9_2_r5_s1_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    try { restoreDocVisibility() } catch {}
    for (const observer of Array.from(activeObservers)) {
      try { observer.dispose() } catch {}
    }
    activeObservers.clear()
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
