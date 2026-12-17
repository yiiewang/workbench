(async () => {
  const checks = [];
  const check = (name, ok, detail) => {
    checks.push({ name, ok: !!ok, detail: detail === undefined ? undefined : detail });
  };
  try {
    const { PetEventBus } = await import('/src/platform/events/bus.ts');
    const { PET_EVENT_TYPES } = await import('/src/platform/events/types.ts');
    const { PetRuntime } = await import('/src/living-pet/runtime/PetRuntime.ts');
    const { RouteObserver, sanitizeRouteDescriptor } = await import('/src/living-pet/awareness/RouteObserver.ts');
    const { createPetLayerAdapter } = await import('/src/living-pet/adapter/PetLayerAdapter.ts');
    const {
      registerPetLayerAdapter, unregisterPetLayerAdapter, getPetLayerAdapter, hasPetLayerAdapter,
    } = await import('/src/living-pet/adapter/registry.ts');
    const {
      ensurePetRuntimeHost, destroyPetRuntimeHost, getPetRuntimeHost,
    } = await import('/src/living-pet/runtime/PetRuntimeHost.ts');

    // ================= EventBus =================
    {
      const bus = new PetEventBus();
      const seen = [];
      const h1 = (p) => seen.push(['h1', p.timestamp]);
      const h2 = (p) => seen.push(['h2', p.timestamp]);
      const unsub1 = bus.on('runtime:started', h1);
      bus.on('runtime:started', h2);
      bus.emit('runtime:started', { timestamp: 100 });
      check('eventbus_basic_on_emit', seen.length === 2 && seen[0][0] === 'h1' && seen[1][0] === 'h2' && seen[0][1] === 100, seen);
      bus.on('runtime:paused', h1);
      bus.emit('runtime:paused', { timestamp: 101 });
      check('eventbus_type_isolation', seen.length === 3 && seen[2][0] === 'h1' && seen[2][1] === 101, seen);

      // duplicate subscription protection
      let dupCalls = 0;
      const dupHandler = () => { dupCalls++; };
      const unsubA = bus.on('runtime:resumed', dupHandler);
      const unsubB = bus.on('runtime:resumed', dupHandler);
      bus.emit('runtime:resumed', { timestamp: 102 });
      check('eventbus_duplicate_subscription_guard', dupCalls === 1 && bus.listenerCount('runtime:resumed') === 1, { dupCalls, count: bus.listenerCount('runtime:resumed') });
      unsubA();
      bus.emit('runtime:resumed', { timestamp: 103 });
      unsubB();
      unsubA();
      check('eventbus_unsubscribe_idempotent', dupCalls === 1 && bus.listenerCount('runtime:resumed') === 0, { dupCalls });

      // off
      let offCalls = 0;
      const offHandler = () => { offCalls++; };
      bus.on('runtime:destroyed', offHandler);
      const removed = bus.off('runtime:destroyed', offHandler);
      const removedAgain = bus.off('runtime:destroyed', offHandler);
      bus.emit('runtime:destroyed', { timestamp: 104 });
      check('eventbus_off', removed === true && removedAgain === false && offCalls === 0 && bus.listenerCount('runtime:destroyed') === 0, { removed, removedAgain, offCalls });

      // exception isolation
      const order = [];
      const bus2 = new PetEventBus();
      bus2.on('route:changed', () => { order.push('throw'); throw new Error('boom'); });
      bus2.on('route:changed', () => order.push('after'));
      let emitThrew = false;
      try {
        bus2.emit('route:changed', {
          fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 200,
        });
      } catch { emitThrew = true; }
      check('eventbus_listener_exception_isolated', !emitThrew && order.join(',') === 'throw,after', { emitThrew, order });

      // unsubscribe during emit uses snapshot
      const snapBus = new PetEventBus();
      const snapOrder = [];
      let unsubSecond = null;
      snapBus.on('runtime:paused', () => { snapOrder.push('first'); unsubSecond(); });
      unsubSecond = snapBus.on('runtime:paused', () => snapOrder.push('second'));
      snapBus.emit('runtime:paused', { timestamp: 201 });
      snapBus.emit('runtime:paused', { timestamp: 202 });
      check('eventbus_unsubscribe_during_emit_snapshot', snapOrder.join(',') === 'first,second,first', snapOrder);

      // payload validation rejects extra/sensitive fields and invalid types
      const guardBus = new PetEventBus();
      let guardCalls = 0;
      guardBus.on('runtime:started', () => guardCalls++);
      guardBus.on('route:changed', () => guardCalls++);
      guardBus.emit('runtime:started', { timestamp: 1, password: 'secret' });
      guardBus.emit('runtime:started', { timestamp: -1 });
      guardBus.emit('runtime:started', { timestamp: '1' });
      guardBus.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 1, query: 'secret=1' });
      guardBus.emit('runtime:started', { timestamp: 1 });
      check('eventbus_payload_guard_allows_only_metadata', guardCalls === 1, { guardCalls });

      // invalid subscription type / handler
      let typeThrew = false;
      let handlerThrew = false;
      try { bus.on('unknown:event', () => {}); } catch { typeThrew = true; }
      try { bus.on('runtime:started', null); } catch { handlerThrew = true; }
      check('eventbus_type_and_handler_validation', typeThrew === true && handlerThrew === true, { typeThrew, handlerThrew });

      // clear + listenerCount
      const clearBus = new PetEventBus();
      clearBus.on('runtime:started', () => {});
      clearBus.on('runtime:started', () => {});
      clearBus.on('page:activated', () => {});
      const beforeClear = clearBus.listenerCount();
      clearBus.clear();
      check('eventbus_clear_and_count', beforeClear === 3 && clearBus.listenerCount() === 0, { beforeClear, after: clearBus.listenerCount() });

      // no window listener registration
      const origAdd = window.addEventListener;
      let windowAdds = 0;
      window.addEventListener = function (...args) { windowAdds++; return origAdd.apply(this, args); };
      try {
        const noWinBus = new PetEventBus();
        const h = () => {};
        const un = noWinBus.on('page:activated', h);
        noWinBus.emit('page:activated', { pageId: '/', routeName: null, routePath: '/', timestamp: 1 });
        un();
        noWinBus.clear();
      } finally {
        window.addEventListener = origAdd;
      }
      check('eventbus_no_window_listeners', windowAdds === 0, { windowAdds });
      check('event_types_exact_minimal_set', PET_EVENT_TYPES.join(',') === 'runtime:started,runtime:paused,runtime:resumed,runtime:destroyed,route:changed,page:activated,page:deactivated,user:activity,user:idle,user:returned,business:action-started,business:action-succeeded,business:action-failed,business:ui-signal,runtime:feature-changed', PET_EVENT_TYPES);
    }

    // ================= PetRuntime =================
    {
      const makeRuntimeDeps = (nowRef, adapterRef) => {
        const events = new PetEventBus();
        const calls = { observerStart: 0, observerStop: 0, adapterPause: [], adapterResume: 0, adapterDispose: 0 };
        const observer = {
          start() { calls.observerStart++; },
          stop() { calls.observerStop++; },
        };
        const adapter = {
          id: 'stub',
          getSnapshot() { return { adapterVersion: 1, mounted: true, hostVisible: true, enabled: false, pageVisible: true }; },
          pause(reason) { calls.adapterPause.push(reason); },
          resume() { calls.adapterResume++; },
          dispose() { calls.adapterDispose++; },
        };
        return {
          events, calls, observer, adapter,
          create: () => new PetRuntime({
            events, routeObserver: observer, now: () => nowRef.value,
            getAdapter: () => adapterRef.enabled ? adapter : null,
          }),
        };
      };

      const nowRef = { value: 1000 };
      const adapterRef = { enabled: true };
      const deps = makeRuntimeDeps(nowRef, adapterRef);
      const eventsSeen = [];
      deps.events.on('runtime:started', (p) => eventsSeen.push(['started', p]));
      deps.events.on('runtime:paused', (p) => eventsSeen.push(['paused', p]));
      deps.events.on('runtime:resumed', (p) => eventsSeen.push(['resumed', p]));
      deps.events.on('runtime:destroyed', (p) => eventsSeen.push(['destroyed', p]));
      let routeListenerCalls = 0;
      deps.events.on('route:changed', () => routeListenerCalls++);

      const rt = deps.create();
      check('runtime_initial_state', rt.getState() === 'created' && rt.getStartedAt() === null, { state: rt.getState() });
      rt.start();
      check('runtime_start_once_and_event', rt.getState() === 'running' && rt.getStartedAt() === 1000
        && deps.calls.observerStart === 1 && eventsSeen.length === 1 && eventsSeen[0][0] === 'started'
        && Object.keys(eventsSeen[0][1]).join(',') === 'timestamp' && eventsSeen[0][1].timestamp === 1000,
        { state: rt.getState(), calls: deps.calls, eventsSeen });
      nowRef.value = 1001;
      rt.start();
      check('runtime_start_idempotent', rt.getState() === 'running' && deps.calls.observerStart === 1 && eventsSeen.length === 1, { calls: deps.calls, eventsSeen });

      // duplicate active runtime guard
      const otherDeps = makeRuntimeDeps({ value: 2000 }, { enabled: false });
      const other = otherDeps.create();
      let dupStartThrew = false;
      try { other.start(); } catch { dupStartThrew = true; }
      check('runtime_no_duplicate_active_instance', dupStartThrew === true && other.getState() === 'created' && otherDeps.calls.observerStart === 0, { dupStartThrew, otherState: other.getState() });

      // pause/resume idempotency
      nowRef.value = 1002;
      rt.pause('test-reason');
      check('runtime_pause_once', rt.getState() === 'paused' && deps.calls.adapterPause.length === 1
        && deps.calls.adapterPause[0] === 'test-reason' && eventsSeen.filter(e => e[0] === 'paused').length === 1,
        { state: rt.getState(), calls: deps.calls, eventsSeen });
      rt.pause('again');
      check('runtime_pause_idempotent', rt.getState() === 'paused' && deps.calls.adapterPause.length === 1 && eventsSeen.filter(e => e[0] === 'paused').length === 1, { calls: deps.calls });
      nowRef.value = 1003;
      rt.resume();
      check('runtime_resume_once', rt.getState() === 'running' && deps.calls.adapterResume === 1 && eventsSeen.filter(e => e[0] === 'resumed').length === 1, { state: rt.getState(), calls: deps.calls });
      rt.resume();
      check('runtime_resume_idempotent', rt.getState() === 'running' && deps.calls.adapterResume === 1 && eventsSeen.filter(e => e[0] === 'resumed').length === 1, { calls: deps.calls });

      // destroy while paused resumes adapter then emits destroyed once and clears listeners
      rt.pause('paused-before-destroy');
      nowRef.value = 1004;
      const routeListenersBeforeDestroy = deps.events.listenerCount('route:changed');
      rt.destroy();
      const destroyedEvents = eventsSeen.filter(e => e[0] === 'destroyed');
      check('runtime_destroy_cleanup', rt.getState() === 'destroyed' && deps.calls.observerStop === 1
        && deps.calls.adapterResume === 2 && destroyedEvents.length === 1
        && Object.keys(destroyedEvents[0][1]).join(',') === 'timestamp'
        && deps.events.listenerCount() === 0 && routeListenersBeforeDestroy === 1,
        { state: rt.getState(), calls: deps.calls, destroyedEvents, listenerCount: deps.events.listenerCount() });
      const stopCalls = deps.calls.observerStop;
      const destroyedCount = destroyedEvents.length;
      rt.destroy();
      check('runtime_destroy_idempotent', rt.getState() === 'destroyed' && deps.calls.observerStop === stopCalls
        && eventsSeen.filter(e => e[0] === 'destroyed').length === destroyedCount, { calls: deps.calls });

      // destroyed runtime cannot restart; another instance can start after destroy release
      rt.start();
      check('runtime_start_after_destroy_noop', rt.getState() === 'destroyed' && deps.calls.observerStart === 1, { calls: deps.calls });
      other.start();
      const otherStarted = other.getState() === 'running';
      other.destroy();
      check('runtime_new_instance_after_destroy', otherStarted && other.getState() === 'destroyed' && otherDeps.calls.observerStart === 1 && otherDeps.calls.observerStop === 1, { otherState: other.getState(), calls: otherDeps.calls });

      // no adapter registered should not throw
      const noAdapterDeps = makeRuntimeDeps({ value: 3000 }, { enabled: false });
      const noAdapterRt = noAdapterDeps.create();
      let noAdapterThrew = false;
      try {
        noAdapterRt.start(); noAdapterRt.pause(); noAdapterRt.resume(); noAdapterRt.destroy();
      } catch { noAdapterThrew = true; }
      check('runtime_without_adapter_safe', !noAdapterThrew && noAdapterDeps.calls.adapterPause.length === 0 && noAdapterRt.getState() === 'destroyed', { noAdapterThrew, calls: noAdapterDeps.calls });
    }

    // ================= Adapter factory + registry =================
    {
      let snapshotValues = { mounted: true, hostVisible: true, enabled: false, pageVisible: true };
      const hookCalls = { pause: [], resume: 0, dispose: 0 };
      const adapter = createPetLayerAdapter({
        getSnapshot: () => snapshotValues,
        onPause: (reason) => hookCalls.pause.push(reason),
        onResume: () => hookCalls.resume++,
        onDispose: () => hookCalls.dispose++,
      });
      const snap = adapter.getSnapshot();
      check('adapter_snapshot_contract', adapter.id === 'pet-layer' && snap.adapterVersion === 1 && snap.mounted === true
        && snap.hostVisible === true && snap.enabled === false && snap.pageVisible === true
        && Object.keys(snap).sort().join(',') === 'adapterVersion,enabled,hostVisible,mounted,pageVisible', snap);
      snapshotValues = { mounted: true, hostVisible: false, enabled: true, pageVisible: false };
      check('adapter_snapshot_reflects_hooks_only', adapter.getSnapshot().hostVisible === false && adapter.getSnapshot().enabled === true, adapter.getSnapshot());

      registerPetLayerAdapter(adapter);
      registerPetLayerAdapter(adapter);
      check('adapter_registry_register_idempotent', hasPetLayerAdapter() && getPetLayerAdapter() === adapter, null);
      adapter.pause('r1');
      adapter.pause('r2');
      check('adapter_pause_idempotent', hookCalls.pause.length === 1 && hookCalls.pause[0] === 'r1', hookCalls);
      adapter.resume();
      adapter.resume();
      check('adapter_resume_idempotent', hookCalls.resume === 1, hookCalls);
      adapter.dispose();
      adapter.dispose();
      adapter.pause('after-dispose');
      adapter.resume();
      check('adapter_dispose_cleanup', hookCalls.dispose === 1 && hookCalls.pause.length === 1 && hookCalls.resume === 1
        && !hasPetLayerAdapter() && getPetLayerAdapter() === null
        && adapter.getSnapshot().mounted === false, { hookCalls, has: hasPetLayerAdapter() });

      // replacement disposes previous; stale unregister doesn't clear newer
      const hooksA = { dispose: 0 };
      const a = createPetLayerAdapter({ getSnapshot: () => snapshotValues, onDispose: () => hooksA.dispose++ });
      const b = createPetLayerAdapter({ getSnapshot: () => snapshotValues });
      registerPetLayerAdapter(a);
      registerPetLayerAdapter(b);
      const replacedState = { hooksADispose: hooksA.dispose, currentIsB: getPetLayerAdapter() === b };
      unregisterPetLayerAdapter(a);
      const staleUnregisterKeepsB = getPetLayerAdapter() === b;
      b.dispose();
      check('adapter_registry_single_active_and_clean', replacedState.hooksADispose === 1 && replacedState.currentIsB === true
        && staleUnregisterKeepsB === true && getPetLayerAdapter() === null, { replacedState, staleUnregisterKeepsB });

      // pause/resume/dispose hook exceptions isolated
      const throwing = createPetLayerAdapter({
        getSnapshot: () => snapshotValues,
        onPause: () => { throw new Error('pause boom'); },
        onResume: () => { throw new Error('resume boom'); },
        onDispose: () => { throw new Error('dispose boom'); },
      });
      registerPetLayerAdapter(throwing);
      let throwingThrew = false;
      try { throwing.pause('x'); throwing.resume(); throwing.dispose(); } catch { throwingThrew = true; }
      check('adapter_hook_exception_isolated', !throwingThrew && getPetLayerAdapter() === null, { throwingThrew });
    }

    // ================= RouteObserver (unit with fake router) =================
    {
      const bus = new PetEventBus();
      const seen = [];
      for (const type of ['route:changed', 'page:activated', 'page:deactivated']) {
        bus.on(type, (payload) => seen.push([type, payload]));
      }
      function makeRoute(pattern, actualPath, extra = {}) {
        return {
          name: extra.name ?? null,
          path: actualPath,
          matched: pattern ? [{ path: pattern }] : [],
          query: extra.query ?? { password: 'QUERY_SECRET' },
          params: extra.params ?? { token: 'PARAM_SECRET' },
        };
      }
      const afterEachHooks = new Set();
      let afterEachRegistrations = 0;
      const initialRoute = makeRoute('/', '/');
      const fakeRouter = {
        currentRoute: { value: initialRoute },
        afterEach(cb) {
          afterEachRegistrations++;
          afterEachHooks.add(cb);
          return () => { afterEachHooks.delete(cb); };
        },
      };
      function navigate(to, from) {
        for (const hook of Array.from(afterEachHooks)) hook(to, from);
      }
      let tick = 5000;
      const observer = new RouteObserver({ router: fakeRouter, events: bus, now: () => tick++ });
      check('route_observer_initial_sanitized', JSON.stringify(observer.getCurrentRoute()) === JSON.stringify({ routeName: null, routePath: '/' }), observer.getCurrentRoute());
      observer.start();
      observer.start();
      check('route_observer_start_idempotent', observer.isStarted() && afterEachHooks.size === 1 && afterEachRegistrations === 1, { regs: afterEachRegistrations, hooks: afterEachHooks.size });

      // DOM must not be touched by RouteObserver
      const origQuerySelector = document.querySelector;
      let domReadCalls = 0;
      document.querySelector = function (...args) { domReadCalls++; return origQuerySelector.apply(this, args); };
      let domError = null;
      try {
        const prev = makeRoute('/', '/');
        const next = makeRoute('/file', '/file', { name: 'file', query: { q: 'SENSITIVE_QUERY_VALUE' } });
        navigate(next, prev);
        observer.notifyPageActivated(next);
        observer.notifyPageDeactivated(next);
      } catch (e) {
        domError = String(e && e.message || e);
      } finally {
        document.querySelector = origQuerySelector;
      }
      check('route_observer_no_dom_read', domError === null && domReadCalls === 0, { domError, domReadCalls });

      const routeEvents = seen.filter(e => e[0] === 'route:changed');
      const routePayload = routeEvents[0] && routeEvents[0][1];
      check('route_observer_route_changed_sanitized', routeEvents.length === 1 && routePayload.fromRoutePath === '/'
        && routePayload.routePath === '/file' && routePayload.routeName === 'file'
        && Object.keys(routePayload).sort().join(',') === 'fromRouteName,fromRoutePath,routeName,routePath,timestamp'
        && !JSON.stringify(seen).includes('SENSITIVE_QUERY_VALUE')
        && !JSON.stringify(seen).includes('QUERY_SECRET')
        && !JSON.stringify(seen).includes('PARAM_SECRET'),
        { routeEvents, seen });

      const pageEvents = seen.filter(e => e[0] === 'page:activated' || e[0] === 'page:deactivated');
      check('route_observer_page_events_contract', pageEvents.length === 2
        && pageEvents[0][0] === 'page:activated' && pageEvents[1][0] === 'page:deactivated'
        && pageEvents[0][1].pageId === 'file' && pageEvents[0][1].routeName === 'file' && pageEvents[0][1].routePath === '/file'
        && Object.keys(pageEvents[0][1]).sort().join(',') === 'pageId,routeName,routePath,timestamp',
        pageEvents);

      // dynamic path / token / query redaction
      seen.length = 0;
      const beforeRuns = makeRoute('/file', '/file');
      const runsRoute = makeRoute('/runs/:id', '/runs/RUN_SECRET_123', { query: { node: 'NODE_SECRET' } });
      navigate(runsRoute, beforeRuns);
      observer.notifyPageActivated(runsRoute);
      const runsPayloads = JSON.stringify(seen);
      const runsRouteEv = seen.find(e => e[0] === 'route:changed');
      check('route_observer_runs_param_redacted', runsRouteEv && runsRouteEv[1].routePath === '/runs/:id'
        && !runsPayloads.includes('RUN_SECRET_123') && !runsPayloads.includes('NODE_SECRET'), { runsRouteEv, seen });

      seen.length = 0;
      const shareRoute = makeRoute('/s/:token', '/s/SHARE_TOKEN_SECRET_XYZ', { query: { password: 'SHARE_PWD_SECRET' } });
      navigate(shareRoute, runsRoute);
      observer.notifyPageDeactivated(runsRoute);
      observer.notifyPageActivated(shareRoute);
      const sharePayloads = JSON.stringify(seen);
      const shareRouteEv = seen.find(e => e[0] === 'route:changed');
      check('route_observer_share_token_redacted', shareRouteEv && shareRouteEv[1].routePath === '/s/:token'
        && !sharePayloads.includes('SHARE_TOKEN_SECRET_XYZ') && !sharePayloads.includes('SHARE_PWD_SECRET')
        && !sharePayloads.includes('password'), { shareRouteEv, seen });

      // unmatched route never leaks actual path
      seen.length = 0;
      const unmatched = makeRoute('', '/UNMATCHED_SECRET_TOKEN_ABC', {});
      navigate(unmatched, shareRoute);
      const unmatchedPayloads = JSON.stringify(seen);
      const unmatchedEv = seen.find(e => e[0] === 'route:changed');
      check('route_observer_unmatched_path_redacted', unmatchedEv && unmatchedEv[1].routePath === '/__unmatched__'
        && !unmatchedPayloads.includes('UNMATCHED_SECRET_TOKEN_ABC'), { unmatchedEv, seen });

      // nested route patterns joined
      const nestedDesc = sanitizeRouteDescriptor({ matched: [{ path: '/m' }, { path: 's/:token' }], path: '/m/s/ABC', query: { x: 1 } });
      check('route_observer_nested_pattern_join', nestedDesc.routeName === null && nestedDesc.routePath === '/m/s/:token', nestedDesc);

      // same safe descriptor (initial/query-only navigation) does not emit duplicate route:changed
      const sameA = makeRoute('/file', '/file');
      navigate(sameA, unmatched);
      seen.length = 0;
      const sameB = makeRoute('/file', '/file', { query: { tab: 'shares', secret: 'SAME_ROUTE_QUERY_SECRET' } });
      navigate(sameB, sameA);
      check('route_observer_same_descriptor_suppressed', seen.filter(e => e[0] === 'route:changed').length === 0
        && !JSON.stringify(seen).includes('SAME_ROUTE_QUERY_SECRET'), seen);

      // stop removes hook and suppresses page events
      const seenBeforeStop = seen.length;
      observer.stop();
      observer.stop();
      check('route_observer_stop_idempotent', !observer.isStarted() && afterEachHooks.size === 0, { hooks: afterEachHooks.size });
      navigate(makeRoute('/todo', '/todo'), unmatched);
      observer.notifyPageActivated(makeRoute('/todo', '/todo'));
      observer.notifyPageDeactivated(makeRoute('/todo', '/todo'));
      observer.start();
      const restartedHooks = afterEachHooks.size;
      observer.stop();
      check('route_observer_stop_suppresses_and_restart_works', seen.length === seenBeforeStop && restartedHooks === 1 && afterEachHooks.size === 0,
        { before: seenBeforeStop, after: seen.length, restartedHooks, hooks: afterEachHooks.size });
    }

    // ================= RuntimeHost singleton =================
    {
      const afterEachHooks = new Set();
      const fakeRouter = {
        currentRoute: { value: { name: null, path: '/', matched: [{ path: '/' }] } },
        afterEach(cb) { afterEachHooks.add(cb); return () => afterEachHooks.delete(cb); },
      };
      const host1 = ensurePetRuntimeHost(fakeRouter);
      const host2 = ensurePetRuntimeHost(fakeRouter);
      check('runtime_host_singleton', host1 === host2 && host1.runtime === host2.runtime && getPetRuntimeHost() === host1 && host1.runtime.getState() === 'created',
        { same: host1 === host2, state: host1.runtime.getState() });
      host1.runtime.start();
      const id1 = host1.runtime.id;
      const host3 = ensurePetRuntimeHost(fakeRouter);
      check('runtime_host_singleton_after_start', host3 === host1 && host3.runtime.id === id1 && host3.runtime.getState() === 'running', { id1 });
      destroyPetRuntimeHost(host1);
      const afterDestroy = { state: host1.runtime.getState(), get: getPetRuntimeHost(), observerStarted: host1.routeObserver.isStarted(), listeners: host1.events.listenerCount(), hookCount: afterEachHooks.size };
      check('runtime_host_destroy_cleanup', afterDestroy.state === 'destroyed' && afterDestroy.get === null
        && afterDestroy.observerStarted === false && afterDestroy.listeners === 0 && afterDestroy.hookCount === 0, afterDestroy);
      destroyPetRuntimeHost(host1);
      const host4 = ensurePetRuntimeHost(fakeRouter);
      check('runtime_host_recreate_after_destroy', host4 !== host1 && host4.runtime.id !== id1 && host4.runtime.getState() === 'created', { id2: host4.runtime.id });
      host4.runtime.start();
      destroyPetRuntimeHost(host4);
    }

    // ================= no global window listener registration in modules =================
    {
      const origAdd = window.addEventListener;
      let adds = 0;
      window.addEventListener = function (...args) { adds++; return origAdd.apply(this, args); };
      try {
        const bus = new PetEventBus();
        const hooks = new Set();
        const fakeRouter = {
          currentRoute: { value: { name: null, path: '/', matched: [{ path: '/' }] } },
          afterEach(cb) { hooks.add(cb); return () => hooks.delete(cb); },
        };
        const obs = new RouteObserver({ router: fakeRouter, events: bus });
        obs.start();
        for (const cb of hooks) cb({ name: null, path: '/todo', matched: [{ path: '/todo' }] }, { name: null, path: '/', matched: [{ path: '/' }] });
        obs.notifyPageActivated({ name: null, path: '/todo', matched: [{ path: '/todo' }] });
        obs.notifyPageDeactivated({ name: null, path: '/todo', matched: [{ path: '/todo' }] });
        obs.stop();
        const adapter = createPetLayerAdapter({ getSnapshot: () => ({ mounted: true, hostVisible: true, enabled: false, pageVisible: true }) });
        registerPetLayerAdapter(adapter);
        adapter.pause('x'); adapter.resume(); adapter.dispose();
        const rt = new PetRuntime({ events: bus, routeObserver: obs });
        rt.start(); rt.pause(); rt.resume(); rt.destroy();
      } finally {
        window.addEventListener = origAdd;
      }
      check('modules_register_no_window_listeners', adds === 0, { adds });
    }
  } catch (err) {
    check('test_script_exception', false, String(err && (err.stack || err.message) || err));
  }
  return {
    ok: checks.every(c => c.ok),
    total: checks.length,
    failed: checks.filter(c => !c.ok).length,
    checks,
  };
})()
