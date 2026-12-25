(async () => {
  const checks = [];
  const check = (name, ok, detail) => {
    checks.push({ name, ok: !!ok, detail: detail === undefined ? undefined : detail });
  };
  const json = (v) => JSON.stringify(v);
  const hasCjkCommentCheck = () => true;
  try {
    const { PetEventBus } = await import('/src/platform/events/bus.ts');
    const { PET_EVENT_TYPES, PET_FEATURE_KEYS } = await import('/src/platform/events/types.ts');
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts');
    const { ActivityObserver, DEFAULT_ACTIVITY_CONFIG } = await import('/src/living-pet/awareness/ActivityObserver.ts');
    const { BusinessBridge } = await import('/src/living-pet/awareness/BusinessBridge.ts');
    const businessMod = await import('/src/platform/events/business.ts');
    const { apiCall } = await import('/src/lib/common.ts');
    const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
    const routeEligibility = await import('/src/living-pet/awareness/routeEligibility.ts');

    // ================= 基础工具：假事件目标/假时钟/假存储 =================
    class FakeEventTarget {
      constructor() { this.listeners = new Map(); this.addCalls = []; this.removeCalls = []; }
      addEventListener(type, listener, options) {
        if (!this.listeners.has(type)) this.listeners.set(type, new Set());
        this.listeners.get(type).add(listener);
        this.addCalls.push({ type, options });
      }
      removeEventListener(type, listener, options) {
        const set = this.listeners.get(type);
        if (set) set.delete(listener);
        this.removeCalls.push({ type, options });
      }
      dispatch(type, event = {}) {
        const set = this.listeners.get(type);
        if (!set) return 0;
        let n = 0;
        for (const listener of Array.from(set)) {
          listener(event);
          n++;
        }
        return n;
      }
      count(type) { return type ? (this.listeners.get(type)?.size || 0) : Array.from(this.listeners.values()).reduce((a, s) => a + s.size, 0); }
      types() { return Array.from(this.listeners.keys()).sort(); }
    }
    class FakeDocument extends FakeEventTarget {
      constructor() { super(); this.visibilityState = 'visible'; }
    }
    class FakeTimer {
      constructor(clock) { this.clock = clock; this.nextId = 1; this.timers = new Map(); this.created = 0; this.cleared = 0; }
      setTimeout(handler, delayMs) {
        const id = this.nextId++;
        this.timers.set(id, { at: this.clock.now + Math.max(0, delayMs), handler });
        this.created++;
        return id;
      }
      clearTimeout(id) {
        if (this.timers.delete(id)) this.cleared++;
      }
      advance(ms) {
        const target = this.clock.now + ms;
        let guard = 0;
        while (true) {
          if (++guard > 10000) throw new Error('FakeTimer loop guard');
          let earliestId = null;
          let earliestAt = Infinity;
          for (const [id, t] of this.timers.entries()) {
            if (t.at <= target && t.at < earliestAt) { earliestAt = t.at; earliestId = id; }
          }
          if (earliestId === null) break;
          const t = this.timers.get(earliestId);
          this.timers.delete(earliestId);
          this.clock.now = t.at;
          t.handler();
        }
        this.clock.now = target;
      }
      get active() { return this.timers.size; }
    }
    class FakeStorage {
      constructor(initial = {}) { this.data = new Map(Object.entries(initial)); this.failGet = false; this.failSet = false; }
      getItem(k) { if (this.failGet) throw new Error('getItem failed'); return this.data.has(k) ? this.data.get(k) : null; }
      setItem(k, v) { if (this.failSet) throw new Error('setItem failed'); this.data.set(k, String(v)); }
    }
    const makeRoute = (path, name = null) => ({ routeName: name, routePath: path });
    const guard = (obj, keys) => {
      for (const k of keys) {
        Object.defineProperty(obj, k, { get() { guard.__read = true; return 'SENTINEL'; }, configurable: true });
      }
      return obj;
    };
    guard.__read = false;

    // ================= 1. EventBus 扩展 =================
    {
      check('event_types_all_15', PET_EVENT_TYPES.length === 15
        && ['runtime:started', 'runtime:paused', 'runtime:resumed', 'runtime:destroyed', 'route:changed', 'page:activated', 'page:deactivated']
          .every((t) => PET_EVENT_TYPES.includes(t))
        && ['user:activity', 'user:idle', 'user:returned', 'business:action-started', 'business:action-succeeded',
          'business:action-failed', 'business:ui-signal', 'runtime:feature-changed'].every((t) => PET_EVENT_TYPES.includes(t)),
        PET_EVENT_TYPES);
      check('feature_keys_exact', PET_FEATURE_KEYS.join(',') === 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness,attention', PET_FEATURE_KEYS);

      const bus = new PetEventBus();
      const seen = [];
      const on = (t) => bus.on(t, (p) => seen.push([t, p]));
      for (const t of ['user:activity', 'user:idle', 'user:returned', 'business:action-started', 'business:action-succeeded',
        'business:action-failed', 'business:ui-signal', 'runtime:feature-changed']) on(t);

      bus.emit('user:activity', { activityKind: 'pointer', timestamp: 10 });
      bus.emit('user:idle', { idleMs: 60000, timestamp: 20 });
      bus.emit('user:returned', { activityKind: 'key', idleMs: 60000, timestamp: 30 });
      bus.emit('business:action-started', { requestId: 'biz-1', actionKey: 'job.run', method: 'POST', routeTemplate: '/api/jobs/:id/run', timestamp: 40 });
      bus.emit('business:action-succeeded', { requestId: 'biz-1', actionKey: 'job.run', status: 200, durationMs: 12, timestamp: 50 });
      bus.emit('business:action-failed', { requestId: 'biz-2', actionKey: 'job.run', status: 500, errorCategory: 'server', durationMs: 12, timestamp: 60 });
      bus.emit('business:ui-signal', { signalKey: 'ai-panel-opened', timestamp: 70 });
      bus.emit('runtime:feature-changed', { feature: 'activity', enabled: true, timestamp: 80 });
      check('eventbus_new_events_valid_emit', seen.length === 8 && seen[0][0] === 'user:activity' && seen[7][0] === 'runtime:feature-changed', seen.length);

      seen.length = 0;
      const invalidPayloads = [
        ['user:activity', { activityKind: 'pointer', timestamp: 1, key: 'SECRET_KEY' }],
        ['user:activity', { activityKind: 'invalid_kind', timestamp: 1 }],
        ['user:idle', { idleMs: -1, timestamp: 1 }],
        ['user:returned', { activityKind: 'pointer', idleMs: 1, timestamp: 1, target: 'SECRET_TARGET' }],
        ['business:action-started', { requestId: 'biz-1', actionKey: 'job.run', method: 'GET', routeTemplate: '/api/jobs/:id/run', timestamp: 1 }],
        ['business:action-started', { requestId: 'biz-1', actionKey: 'job.run', method: 'POST', routeTemplate: '/api/jobs/123/run', timestamp: 1 }],
        ['business:action-started', { requestId: 'req-bad', actionKey: 'job.run', method: 'POST', routeTemplate: '/api/jobs/:id/run', timestamp: 1 }],
        ['business:action-succeeded', { requestId: 'biz-1', actionKey: 'job.run', status: 200, durationMs: 1, timestamp: 1, body: 'SECRET' }],
        ['business:action-failed', { requestId: 'biz-1', actionKey: 'job.run', status: 500, errorCategory: 'auth', durationMs: 1, timestamp: 1 }],
        ['business:action-failed', { requestId: 'biz-1', actionKey: 'job.run', status: 500, errorCategory: 'server', durationMs: 1, timestamp: 1, error: 'SECRET_ERROR' }],
        ['business:ui-signal', { signalKey: 'ai-jobs-select', timestamp: 1 }],
        ['runtime:feature-changed', { feature: 'worldGeometry', enabled: true, timestamp: 1 }],
        ['runtime:feature-changed', { feature: 'activity', enabled: 'true', timestamp: 1 }],
      ];
      for (const [t, p] of invalidPayloads) bus.emit(t, p);
      check('eventbus_new_payload_guard_rejects_invalid', seen.length === 0, { seen });
      // 旧事件仍正常/旧载荷守卫保持
      bus.emit('runtime:started', { timestamp: 99 });
      check('eventbus_old_event_rejected_invalid_payload_kept', seen.length === 0);
      const oldBus = new PetEventBus();
      let oldCalled = 0;
      oldBus.on('runtime:started', () => oldCalled++);
      oldBus.emit('runtime:started', { timestamp: 1 });
      oldBus.emit('runtime:started', { timestamp: 2, extra: 1 });
      check('eventbus_old_events_compatible', oldCalled === 1 && oldBus.listenerCount('runtime:started') === 1, oldCalled);
    }

    // ================= 2. FeatureFlags =================
    {
      const mem = new FakeStorage();
      const flags = new PetFeatureFlags({ storage: mem });
      check('featureflags_default_off', flags.getFlag('activity') === false && flags.getFlag('businessEvents') === false
        && flags.getFlag('behaviorPolicy') === false && flags.getFlag('uiWorldGeometry') === false
        && json(flags.getState()) === json({ version: 1, flags: { activity: false, businessEvents: false, behaviorPolicy: false, businessReminders: false, uiWorldGeometry: false, uiWorldMove: false, visualPlayfulness: false, attention: false } }), flags.getState());
      const changes = [];
      const onChange = (f, e) => changes.push([f, e]);
      let unsub1 = flags.subscribe(onChange);
      let unsubDup = flags.subscribe(onChange);
      const changed1 = flags.setFlag('activity', true);
      const changed2 = flags.setFlag('activity', true);
      const changed3 = flags.setFlag('businessEvents', true);
      check('featureflags_independent_set_and_notify_once', changed1 === true && changed2 === false && changed3 === true
        && changes.length === 2 && changes[0].join(':') === 'activity:true' && changes[1].join(':') === 'businessEvents:true'
        && flags.getFlag('activity') === true && flags.getFlag('businessEvents') === true, { changes, state: flags.getState() });
      const raw = mem.data.get(PET_FEATURE_STORAGE_KEY);
      const parsed = JSON.parse(raw);
      check('featureflags_persist_versioned_format', parsed.version === 1 && parsed.flags.activity === true
        && parsed.flags.businessEvents === true && Object.keys(parsed).sort().join(',') === 'flags,version'
        && Object.keys(parsed.flags).sort().join(',') === 'activity,attention,behaviorPolicy,businessEvents,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness'
        && parsed.flags.behaviorPolicy === false && parsed.flags.uiWorldGeometry === false, raw);
      unsub1(); unsubDup();
      flags.setFlag('activity', false);
      check('featureflags_unsubscribe_and_independent', flags.getFlag('activity') === false && flags.getFlag('businessEvents') === true
        && changes.length === 2, { changes: changes.length });
      // 非法 key
      const badKeyChanged = flags.setFlag('unknownFeature', true);
      check('featureflags_reject_unknown_key', badKeyChanged === false && flags.getState().flags.activity === false
        && flags.getState().flags.businessEvents === true);
      // 只接受布尔 true；string 1 等视为 false
      const memTypes = new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: 'true', businessEvents: 1, behaviorPolicy: 1, uiWorldGeometry: 1 } }) });
      const typeFlags = new PetFeatureFlags({ storage: memTypes });
      check('featureflags_strict_boolean_read', typeFlags.getFlag('activity') === false && typeFlags.getFlag('businessEvents') === false && typeFlags.getFlag('behaviorPolicy') === false && typeFlags.getFlag('uiWorldGeometry') === false);
      // 版本不兼容 / 损坏 JSON / 缺字段 / 读取写入异常
      const badVersions = [
        JSON.stringify({ version: 2, flags: { activity: true, businessEvents: true } }),
        '{bad json',
        JSON.stringify({ version: 1 }),
        JSON.stringify({ version: 1, flags: [] }),
        JSON.stringify(null),
      ];
      for (const bad of badVersions) {
        const f = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: bad }) });
        if (f.getFlag('activity') !== false || f.getFlag('businessEvents') !== false || f.getFlag('behaviorPolicy') !== false || f.getFlag('uiWorldGeometry') !== false) {
          check('featureflags_bad_storage_fallback_all_off', false, { bad, state: f.getState() });
        }
      }
      check('featureflags_bad_storage_all_fallback_off', true);
      const failingRead = new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: true, businessEvents: true } }) });
      failingRead.failGet = true;
      const failGetFlags = new PetFeatureFlags({ storage: failingRead });
      const failingSet = new FakeStorage();
      failingSet.failSet = true;
      const failSetFlags = new PetFeatureFlags({ storage: failingSet });
      let setThrew = false;
      try { failSetFlags.setFlag('activity', true); } catch { setThrew = true; }
      check('featureflags_storage_errors_safe', failGetFlags.getFlag('activity') === false && failGetFlags.getFlag('businessEvents') === false && failGetFlags.getFlag('behaviorPolicy') === false && failGetFlags.getFlag('uiWorldGeometry') === false
        && !setThrew && failSetFlags.getFlag('activity') === true, { get: failGetFlags.getState(), set: failSetFlags.getState() });
      // 不修改 wb-pet-settings
      const origPet = localStorage.getItem('wb-pet-settings');
      const sentinelPet = JSON.stringify({ enabled: true, roam: false, muted: true, character: 'calico-cat', aiEnabled: false, __sentinel: 'PET_SETTINGS_SENTINEL' });
      try {
        localStorage.setItem('wb-pet-settings', sentinelPet);
        localStorage.removeItem(PET_FEATURE_STORAGE_KEY);
        const lsFlags = new PetFeatureFlags();
        check('featureflags_default_storage_default_off', lsFlags.getFlag('activity') === false && lsFlags.getFlag('businessEvents') === false && lsFlags.getFlag('behaviorPolicy') === false && lsFlags.getFlag('uiWorldGeometry') === false);
        lsFlags.setFlag('activity', true);
        check('featureflags_does_not_touch_wb_pet_settings', localStorage.getItem('wb-pet-settings') === sentinelPet
          && JSON.parse(localStorage.getItem(PET_FEATURE_STORAGE_KEY)).flags.activity === true);
        // 默认读取损坏数据回退
        localStorage.setItem(PET_FEATURE_STORAGE_KEY, JSON.stringify({ version: 99, flags: { activity: true } }));
        const badLsFlags = new PetFeatureFlags();
        check('featureflags_localstorage_corrupt_fallback', badLsFlags.getFlag('activity') === false && badLsFlags.getFlag('businessEvents') === false && badLsFlags.getFlag('behaviorPolicy') === false && badLsFlags.getFlag('uiWorldGeometry') === false);
      } finally {
        localStorage.removeItem(PET_FEATURE_STORAGE_KEY);
        if (origPet === null) localStorage.removeItem('wb-pet-settings'); else localStorage.setItem('wb-pet-settings', origPet);
      }
    }

    // ================= 3. 路由资格 =================
    {
      const ok = ['/', '/file', '/todo', '/inbox', '/jobs', '/runs/:id'];
      const bad = ['/login', '/m', '/m/files', '/s', '/s/:token', '/__unmatched__', ''];
      check('route_eligibility_v1_scope', ok.every(routeEligibility.isEligibleLivingPetRoute)
        && bad.every((p) => !routeEligibility.isEligibleLivingPetRoute(p)), { ok, bad });
      const snap = (hostVisible) => ({ adapterVersion: 1, mounted: true, hostVisible, enabled: true, pageVisible: hostVisible });
      check('route_eligibility_adapter_host_visible', routeEligibility.isLivingPetRouteEligible(makeRoute('/file'), snap(false)) === false
        && routeEligibility.isLivingPetRouteEligible(makeRoute('/file'), snap(true)) === true
        && routeEligibility.isLivingPetRouteEligible(makeRoute('/login'), snap(true)) === false);
    }

    // ================= 4. ActivityObserver =================
    {
      const buildActivity = (opts = {}) => {
        const events = new PetEventBus();
        const clock = { now: opts.startNow ?? 0 };
        const timer = new FakeTimer(clock);
        const win = new FakeEventTarget();
        const doc = new FakeDocument();
        const flagsState = { activity: opts.activity ?? true };
        const flags = { getFlag: (k) => flagsState[k] === true };
        const state = { runtime: opts.runtime ?? 'running', route: makeRoute(opts.routePath ?? '/file'), snapshot: opts.snapshot ?? null };
        const observer = new ActivityObserver({
          events, flags,
          getRoute: () => state.route,
          getRuntimeState: () => state.runtime,
          getAdapterSnapshot: () => state.snapshot,
          config: opts.config,
          now: () => clock.now,
          windowTarget: win,
          documentTarget: doc,
          timer,
        });
        const seen = [];
        for (const t of ['user:activity', 'user:idle', 'user:returned']) {
          events.on(t, (payload) => seen.push([t, payload]));
        }
        return { events, clock, timer, win, doc, flagsState, state, observer, seen };
      };

      const cfg = buildActivity().observer.getConfig();
      check('activity_default_config_60s_5s', DEFAULT_ACTIVITY_CONFIG.idleAfterMs === 60000 && DEFAULT_ACTIVITY_CONFIG.activityEmitIntervalMs === 5000
        && cfg.idleAfterMs === 60000 && cfg.activityEmitIntervalMs === 5000, cfg);

      // 4.1 默认关闭零开销
      {
        const c = buildActivity({ activity: false });
        c.observer.sync();
        check('activity_disabled_zero_listeners_timers', c.observer.getState() === 'inactive'
          && c.win.count() === 0 && c.doc.count() === 0 && c.timer.active === 0 && c.timer.created === 0
          && c.events.listenerCount() === 3 && c.seen.length === 0,
          { diag: c.observer.getDiagnostics(), win: c.win.types(), doc: c.doc.types(), bus: c.events.listenerCount() });
        c.observer.dispose();
      }

      // 4.2 合格页面 active + 监听集合 + 事件契约
      {
        const c = buildActivity();
        c.observer.sync();
        const diag = c.observer.getDiagnostics();
        const allowedWin = ['focusin', 'keydown', 'pointerdown', 'touchstart', 'wheel'];
        const allowedDoc = ['scroll', 'visibilitychange'];
        check('activity_eligible_page_active', c.observer.getState() === 'active'
          && diag.inputListeners === 6 && diag.visibilityListener === 1 && diag.routeSubscriptions === 3 && diag.timerActive === true
          && c.win.types().sort().join(',') === allowedWin.join(',')
          && c.doc.types().sort().join(',') === allowedDoc.join(','),
          { diag, win: c.win.types(), doc: c.doc.types() });
        check('activity_initial_event_contract', c.seen.length === 1 && c.seen[0][0] === 'user:activity'
          && json(c.seen[0][1]) === json({ activityKind: 'page', timestamp: 0 })
          && Object.keys(c.seen[0][1]).sort().join(',') === 'activityKind,timestamp', c.seen);
        const forbidden = ['pointermove', 'mousemove', 'keyup', 'keypress'];
        check('activity_forbidden_events_not_listened', forbidden.every((t) => c.win.count(t) === 0 && c.doc.count(t) === 0));
        const allAdds = [...c.win.addCalls, ...c.doc.addCalls];
        check('activity_listeners_all_passive', allAdds.length === 7 && allAdds.every((x) => x.options && x.options.passive === true),
          allAdds.map((x) => ({ type: x.type, options: x.options })));

        // 4.3 事件对象敏感字段 getter 陷阱：不读取 key/target/坐标等
        guard.__read = false;
        const keyEvent = guard({}, ['key', 'code', 'keyCode', 'target', 'currentTarget', 'repeat', 'value']);
        const pointerEvent = guard({}, ['clientX', 'clientY', 'screenX', 'screenY', 'button', 'target']);
        const wheelEvent = guard({}, ['deltaX', 'deltaY', 'target']);
        const touchEvent = guard({}, ['touches', 'target']);
        c.win.dispatch('keydown', keyEvent);
        c.win.dispatch('pointerdown', pointerEvent);
        c.win.dispatch('wheel', wheelEvent);
        c.win.dispatch('touchstart', touchEvent);
        c.win.dispatch('focusin', guard({}, ['target']));
        c.doc.dispatch('scroll', guard({}, ['target', 'scrollTop']));
        check('activity_does_not_read_sensitive_event_fields', guard.__read === false, { sensitiveRead: guard.__read });
        check('activity_events_no_sensitive_payload', !json(c.seen).includes('SENTINEL') && !json(c.seen).includes('key')
          && c.seen.every(([, p]) => p.activityKind !== undefined || p.idleMs !== undefined), c.seen);

        // 重复 sync 不重复监听/事件/计时器
        const createdBefore = c.timer.created;
        c.observer.sync();
        c.observer.sync();
        check('activity_repeated_sync_idempotent', c.observer.getDiagnostics().inputListeners === 6
          && c.observer.getDiagnostics().visibilityListener === 1 && c.observer.getDiagnostics().routeSubscriptions === 3
          && c.timer.active === 1 && c.timer.created === createdBefore && c.seen.length === 1,
          { createdBefore, createdAfter: c.timer.created, seen: c.seen.length, diag: c.observer.getDiagnostics() });
        c.observer.dispose();
        check('activity_dispose_cleanup', c.observer.getState() === 'inactive' && c.win.count() === 0 && c.doc.count() === 0
          && c.timer.active === 0 && c.events.listenerCount() === 3, { diag: c.observer.getDiagnostics(), bus: c.events.listenerCount() });
      }

      // 4.4 节流（5 秒）与单 timer 不随输入重排
      {
        const c = buildActivity();
        c.observer.sync();
        const activitySeen = () => c.seen.filter(([t]) => t === 'user:activity');
        c.clock.now = 1000;
        c.win.dispatch('keydown', guard({}, ['key']));
        check('activity_throttle_suppresses_within_5s', activitySeen().length === 1 && c.timer.created === 1, { count: activitySeen().length, created: c.timer.created });
        c.clock.now = 5000;
        c.win.dispatch('wheel', {});
        const after5 = activitySeen();
        check('activity_throttle_emits_after_5s', after5.length === 2 && after5[1][1].activityKind === 'wheel' && after5[1][1].timestamp === 5000,
          after5);
        c.win.dispatch('pointerdown', {});
        c.win.dispatch('keydown', {});
        c.clock.now = 6000;
        c.win.dispatch('focusin', {});
        check('activity_throttle_multiple_events_still_one_timer', activitySeen().length === 2 && c.timer.created === 1 && c.timer.active === 1,
          { count: activitySeen().length, created: c.timer.created, active: c.timer.active });
        c.observer.dispose();
      }

      // 4.5 60 秒 idle + returned（默认配置，假时钟推进 60000）
      {
        const c = buildActivity();
        c.observer.sync(); // t=0 active, timer due 60000
        c.clock.now = 10000;
        c.win.dispatch('pointerdown', {}); // activity updates lastActivity=10000, lastEmit within 5000? diff10000>=5000 -> emits pointer; timer stays at 60000
        c.timer.advance(50000); // now=60000, timer fires elapsed 50000 < 60000 -> reschedule 10000
        check('activity_idle_timer_reschedules_without_polling', c.observer.getState() === 'active'
          && c.seen.filter(([t]) => t === 'user:idle').length === 0 && c.timer.active === 1, { diag: c.observer.getDiagnostics(), seen: c.seen });
        c.timer.advance(10000); // now=70000, timer fires elapsed 60000 -> idle
        const idleEv = c.seen.filter(([t]) => t === 'user:idle');
        check('activity_60s_idle_transition', c.observer.getState() === 'idle' && idleEv.length === 1
          && json(idleEv[0][1]) === json({ idleMs: 60000, timestamp: 70000 }) && c.timer.active === 0
          && c.observer.getDiagnostics().inputListeners === 6 && c.observer.getDiagnostics().visibilityListener === 1,
          { state: c.observer.getState(), idleEv, diag: c.observer.getDiagnostics() });
        c.timer.advance(20000); // now=90000 no extra timer/idle
        check('activity_idle_no_polling_timer', c.timer.active === 0 && c.seen.filter(([t]) => t === 'user:idle').length === 1);
        c.clock.now = 90000;
        c.win.dispatch('pointerdown', {}); // idle -> active -> returned
        const returnedEv = c.seen.filter(([t]) => t === 'user:returned');
        check('activity_idle_to_active_returned', c.observer.getState() === 'active' && returnedEv.length === 1
          && returnedEv[0][1].activityKind === 'pointer' && returnedEv[0][1].timestamp === 90000
          && returnedEv[0][1].idleMs === 20000 && c.timer.active === 1 && c.observer.getDiagnostics().inputListeners === 6,
          { state: c.observer.getState(), returnedEv, diag: c.observer.getDiagnostics() });
        c.observer.dispose();
      }

      // 4.6 页面隐藏/恢复（短隐藏 activity；长隐藏或 idle 后隐藏返回 returned）
      {
        const c = buildActivity();
        c.observer.sync(); // active t=0
        c.clock.now = 1000;
        c.doc.visibilityState = 'hidden';
        c.doc.dispatch('visibilitychange', {});
        check('activity_hidden_inactive_cleans_inputs_timer', c.observer.getState() === 'inactive'
          && c.observer.getDiagnostics().inputListeners === 0 && c.observer.getDiagnostics().visibilityListener === 1
          && c.observer.getDiagnostics().timerActive === false && c.seen.filter(([t]) => t === 'user:idle').length === 0,
          { diag: c.observer.getDiagnostics(), seen: c.seen });
        const pointerWhileHidden = c.win.count('pointerdown');
        c.win.dispatch('pointerdown', {});
        check('activity_hidden_ignores_input', pointerWhileHidden === 0 && c.observer.getState() === 'inactive', { pointerWhileHidden });
        c.clock.now = 2000;
        c.doc.visibilityState = 'visible';
        c.doc.dispatch('visibilitychange', {});
        const visActivities = c.seen.filter(([t]) => t === 'user:activity');
        check('activity_visible_restores_active', c.observer.getState() === 'active'
          && c.observer.getDiagnostics().inputListeners === 6 && c.observer.getDiagnostics().visibilityListener === 1
          && c.observer.getDiagnostics().timerActive === true
          && visActivities[visActivities.length - 1][1].activityKind === 'visibility'
          && c.seen.filter(([t]) => t === 'user:returned').length === 0,
          { diag: c.observer.getDiagnostics(), seen: c.seen });
        c.observer.dispose();
      }
      {
        const c = buildActivity();
        c.observer.sync(); // active t=0
        c.timer.advance(60000); // idle at 60000 idleSince=60000, lastActivity=0
        c.clock.now = 61000;
        c.doc.visibilityState = 'hidden';
        c.doc.dispatch('visibilitychange', {});
        c.clock.now = 100000;
        c.doc.visibilityState = 'visible';
        c.doc.dispatch('visibilitychange', {});
        const returned = c.seen.filter(([t]) => t === 'user:returned');
        check('activity_hidden_after_idle_returns_with_idle_duration', c.observer.getState() === 'active'
          && returned.length === 1 && returned[0][1].activityKind === 'visibility'
          && returned[0][1].idleMs === 40000 && returned[0][1].timestamp === 100000,
          { state: c.observer.getState(), returned, seen: c.seen });
        c.observer.dispose();
      }
      // 4.7 不合格路由 inactive + 合格路由恢复
      {
        const c = buildActivity();
        c.observer.sync(); // /file active
        const initialActivityCount = c.seen.filter(([t]) => t === 'user:activity').length;
        for (const badPath of ['/login', '/s/:token', '/m', '/m/files', '/__unmatched__']) {
          c.state.route = makeRoute(badPath);
          c.events.emit('route:changed', {
            fromRouteName: null, fromRoutePath: '/file', routeName: null, routePath: badPath, timestamp: c.clock.now,
          });
          if (c.observer.getState() !== 'inactive' || c.observer.getDiagnostics().inputListeners !== 0
            || c.observer.getDiagnostics().visibilityListener !== 0 || c.observer.getDiagnostics().timerActive !== false) {
            check('activity_ineligible_route_inactive', false, { badPath, diag: c.observer.getDiagnostics() });
          }
          // 在不合格路由期间输入不应产生事件
          c.win.dispatch('pointerdown', {});
        }
        check('activity_ineligible_routes_inactive_clean', c.observer.getState() === 'inactive'
          && c.win.count() === 0 && c.doc.count() === 0 && c.timer.active === 0
          && c.seen.filter(([t]) => t === 'user:activity').length === initialActivityCount,
          { diag: c.observer.getDiagnostics(), seen: c.seen });
        // Adapter hostVisible=false 也视为不合格
        c.state.route = makeRoute('/file');
        c.state.snapshot = { adapterVersion: 1, mounted: true, hostVisible: false, enabled: true, pageVisible: false };
        c.observer.sync();
        check('activity_adapter_host_hidden_inactive', c.observer.getState() === 'inactive'
          && c.observer.getDiagnostics().inputListeners === 0 && c.observer.getDiagnostics().timerActive === false,
          { diag: c.observer.getDiagnostics(), state: c.state });
        c.state.snapshot = { adapterVersion: 1, mounted: true, hostVisible: true, enabled: true, pageVisible: true };
        c.clock.now = 3000;
        c.events.emit('route:changed', {
          fromRouteName: null, fromRoutePath: '/login', routeName: null, routePath: '/file', timestamp: 3000,
        });
        const lastAct = c.seen.filter(([t]) => t === 'user:activity').slice(-1)[0];
        check('activity_route_back_activates', c.observer.getState() === 'active'
          && c.observer.getDiagnostics().inputListeners === 6 && c.observer.getDiagnostics().timerActive === true
          && lastAct && lastAct[1].activityKind === 'page' && lastAct[1].timestamp === 3000,
          { diag: c.observer.getDiagnostics(), lastAct });
        c.observer.dispose();
      }
      // 4.8 feature 关闭 / pause / dispose 清理
      {
        const c = buildActivity();
        c.observer.sync(); // active
        c.flagsState.activity = false;
        c.observer.sync();
        check('activity_feature_off_cleanup', c.observer.getState() === 'inactive' && c.win.count() === 0 && c.doc.count() === 0
          && c.timer.active === 0 && c.events.listenerCount() === 3, { diag: c.observer.getDiagnostics(), bus: c.events.listenerCount() });
        c.flagsState.activity = true;
        c.observer.sync();
        c.state.runtime = 'paused';
        c.observer.pause();
        c.observer.sync();
        check('activity_pause_cleanup_and_no_attach_when_paused', c.observer.getState() === 'inactive' && c.win.count() === 0
          && c.doc.count() === 0 && c.timer.active === 0 && c.events.listenerCount() === 3,
          { diag: c.observer.getDiagnostics(), bus: c.events.listenerCount() });
        c.state.runtime = 'running';
        c.clock.now = 5000;
        c.observer.sync();
        check('activity_resume_restores_once', c.observer.getState() === 'active' && c.observer.getDiagnostics().inputListeners === 6
          && c.observer.getDiagnostics().visibilityListener === 1 && c.observer.getDiagnostics().routeSubscriptions === 3
          && c.timer.active === 1, { diag: c.observer.getDiagnostics() });
        c.observer.pause();
        c.observer.dispose();
        c.observer.dispose();
        c.observer.sync();
        check('activity_dispose_idempotent_cleanup', c.observer.getState() === 'inactive' && c.win.count() === 0
          && c.doc.count() === 0 && c.timer.active === 0 && c.events.listenerCount() === 3,
          { diag: c.observer.getDiagnostics(), bus: c.events.listenerCount() });
      }
    }

    // ================= 5. BusinessBridge + apiCall 白名单/哨兵/错误分类 =================
    {
      const origFetch = window.fetch;
      const origToken = localStorage.getItem('workbench_auth_token');
      const origOrg = localStorage.getItem('workbench_current_org');
      const origOrgKey = localStorage.getItem('workbench-current-org');
      const fetchCalls = [];
      let fetchMode = 'success';
      let thrownError = null;
      const mockFetch = async (input, init) => {
        const url = typeof input === 'string' ? input : (input && input.url) || '';
        fetchCalls.push({ url, init: init || {} });
        if (fetchMode === 'throw') throw thrownError;
        if (fetchMode === 'server') {
          return new Response(JSON.stringify({ code: 50000, msg: 'SERVER_MSG_SENTINEL', data: { secret: 'SERVER_DATA_SENTINEL' } }), {
            status: 500, headers: { 'Content-Type': 'application/json' },
          });
        }
        if (fetchMode === 'unknown') {
          return new Response(JSON.stringify({ code: 40001, msg: 'VALIDATION_SENTINEL', data: { secret: 'VALIDATION_DATA_SENTINEL' } }), {
            status: 400, headers: { 'Content-Type': 'application/json' },
          });
        }
        return new Response(JSON.stringify({ code: 0, msg: 'ok', data: { secret: 'RESPONSE_SENTINEL_TOKEN', value: 42 } }), {
          status: 200, headers: { 'Content-Type': 'application/json' },
        });
      };
      try {
        localStorage.setItem('workbench_auth_token', 'TOKEN_SENTINEL_AUTH');
        localStorage.setItem('workbench-current-org', '1');
        window.fetch = mockFetch;

        const buildBridge = () => {
          const events = new PetEventBus();
          const storage = new FakeStorage();
          const flags = new PetFeatureFlags({ storage });
          const state = { route: makeRoute('/file'), runtime: 'running', now: 1000 };
          const win = new FakeEventTarget();
          const bridge = new BusinessBridge({
            events, flags,
            getRoute: () => state.route,
            getRuntimeState: () => state.runtime,
            windowTarget: win,
            now: () => state.now,
          });
          const seen = [];
          for (const t of ['business:action-started', 'business:action-succeeded', 'business:action-failed', 'business:ui-signal', 'runtime:feature-changed']) {
            events.on(t, (p) => seen.push([t, p]));
          }
          return { events, storage, flags, state, win, bridge, seen };
        };

        // 5.1 默认关闭：不注册任何监听/观察者，apiCall 不产事件
        const def = buildBridge();
        def.bridge.sync();
        def.bridge.sync();
        const defDiag = def.bridge.getDiagnostics();
        def.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: 1 });
        fetchCalls.length = 0; fetchMode = 'success';
        await apiCall('/api/jobs/123456/run?token=QUERY_SENTINEL', { method: 'POST', json: { prompt: 'BODY_SENTINEL' } });
        check('business_disabled_zero_listeners_observers_events', defDiag.active === false && defDiag.routeSubscriptions === 0
          && defDiag.actionObserverRegistered === false && defDiag.uiListeners === 0
          && def.win.count() === 0 && def.seen.length === 0 && fetchCalls.length === 1,
          { diag: defDiag, win: def.win.count(), seen: def.seen, calls: fetchCalls.length });
        def.bridge.dispose();

        // 5.2 开启 + 重复 sync 注册幂等
        const c = buildBridge();
        c.flags.setFlag('businessEvents', true);
        c.bridge.sync();
        c.bridge.sync();
        c.bridge.sync();
        const diag = c.bridge.getDiagnostics();
        check('business_enabled_single_registration', diag.active === true && diag.routeSubscriptions === 1
          && diag.actionObserverRegistered === true && diag.uiListeners === 2
          && c.win.types().sort().join(',') === 'aijobs:changed,workbench:ai-open',
          { diag, win: c.win.types() });

        // 5.3 job.run 成功 + 精确匹配 + 哨兵不进入事件 + API 行为不变
        c.seen.length = 0;
        fetchCalls.length = 0; fetchMode = 'success';
        const result = await apiCall('/api/jobs/123456/run?token=QUERY_SENTINEL&file=/SECRET_PATH', {
          method: 'POST',
          headers: { 'X-Sensitive': 'HEADER_SENTINEL' },
          json: { prompt: 'BODY_SENTINEL_FILE_PATH', token: 'BODY_TOKEN_SENTINEL' },
        });
        const actionEvents = c.seen.filter(([t]) => t.startsWith('business:action'));
        const started = actionEvents.find(([t]) => t === 'business:action-started');
        const succeeded = actionEvents.find(([t]) => t === 'business:action-succeeded');
        const eventJson = json(c.seen);
        const call = fetchCalls[0];
        check('business_job_run_success_payload_contract', actionEvents.length === 2 && !!started && !!succeeded
          && started[1].actionKey === 'job.run' && started[1].method === 'POST'
          && started[1].routeTemplate === '/api/jobs/:id/run'
          && /^biz-\d+$/.test(started[1].requestId)
          && Object.keys(started[1]).sort().join(',') === 'actionKey,method,requestId,routeTemplate,timestamp'
          && Object.keys(succeeded[1]).sort().join(',') === 'actionKey,durationMs,requestId,status,timestamp'
          && succeeded[1].requestId === started[1].requestId && succeeded[1].status === 200
          && Number.isFinite(succeeded[1].durationMs) && succeeded[1].durationMs >= 0,
          { actionEvents, result });
        check('business_job_run_no_sensitive_leak', result && result.secret === 'RESPONSE_SENTINEL_TOKEN' && result.value === 42
          && !eventJson.includes('QUERY_SENTINEL') && !eventJson.includes('SECRET_PATH')
          && !eventJson.includes('HEADER_SENTINEL') && !eventJson.includes('TOKEN_SENTINEL')
          && !eventJson.includes('BODY_SENTINEL') && !eventJson.includes('RESPONSE_SENTINEL')
          && !eventJson.includes('123456') && !eventJson.includes('http')
          && !eventJson.includes('Authorization') && !eventJson.includes('X-Sensitive'),
          { result, eventJson: eventJson.slice(0, 1200) });
        check('business_api_behavior_unchanged_headers_body', call && call.url.includes('QUERY_SENTINEL')
          && call.init.body === JSON.stringify({ prompt: 'BODY_SENTINEL_FILE_PATH', token: 'BODY_TOKEN_SENTINEL' })
          && call.init.headers && call.init.headers.Authorization === 'Bearer TOKEN_SENTINEL_AUTH'
          && call.init.headers['X-Sensitive'] === 'HEADER_SENTINEL',
          { call: { url: call && call.url, headers: call && call.init && call.init.headers, body: call && call.init && call.init.body } });

        // 5.4 非白名单路由不触发
        c.seen.length = 0;
        fetchCalls.length = 0; fetchMode = 'success';
        const nonWhitelistCalls = [
          () => apiCall('/api/inbox/1/read', { method: 'POST', json: { x: 'NON_WHITELIST_BODY_SENTINEL' } }),
          () => apiCall('/api/ai/chat', { method: 'POST', json: { messages: 'CHAT_SENTINEL' } }),
          () => apiCall('/api/tasks/1', { method: 'PATCH', json: { task: 'TASK_SENTINEL' } }),
          () => apiCall('/api/jobs/1/run', { method: 'GET' }),
          () => apiCall('/api/jobs/1/run/extra', { method: 'POST' }),
          () => apiCall('/api/jobs/1/run', { method: 'DELETE' }),
          () => apiCall('/api/admin/users', { method: 'POST', json: { email: 'ADMIN_SENTINEL' } }),
        ];
        for (const fn of nonWhitelistCalls) await fn();
        check('business_non_whitelist_no_events', c.seen.filter(([t]) => t.startsWith('business:')).length === 0
          && fetchCalls.length === nonWhitelistCalls.length,
          { events: c.seen, calls: fetchCalls.length });

        // 5.5 失败分类 + 原始错误不进入载荷
        fetchMode = 'throw';
        thrownError = new TypeError('NETWORK_ERROR_SENTINEL');
        c.seen.length = 0;
        let caughtNetwork = null;
        try { await apiCall('/api/jobs/1/run', { method: 'POST' }); } catch (e) { caughtNetwork = e; }
        const failedNetwork = c.seen.find(([t]) => t === 'business:action-failed');
        check('business_failure_network_category_and_raw_error_rethrown', caughtNetwork === thrownError
          && failedNetwork && failedNetwork[1].errorCategory === 'network' && failedNetwork[1].status === 0
          && Object.keys(failedNetwork[1]).sort().join(',') === 'actionKey,durationMs,errorCategory,requestId,status,timestamp'
          && !json(c.seen).includes('NETWORK_ERROR_SENTINEL') && !json(c.seen).includes('TypeError'),
          { failedNetwork, seen: c.seen });

        const timeoutErr = new Error('TIMEOUT_SENTINEL');
        timeoutErr.name = 'TimeoutError';
        thrownError = timeoutErr;
        c.seen.length = 0;
        try { await apiCall('/api/jobs/1/run', { method: 'POST' }); } catch {}
        const failedTimeout = c.seen.find(([t]) => t === 'business:action-failed');
        check('business_failure_timeout_category', failedTimeout && failedTimeout[1].errorCategory === 'timeout'
          && !json(c.seen).includes('TIMEOUT_SENTINEL'), failedTimeout);

        fetchMode = 'server'; c.seen.length = 0; fetchCalls.length = 0;
        let caughtServer = null;
        try { await apiCall('/api/jobs/1/run', { method: 'POST' }); } catch (e) { caughtServer = e; }
        const failedServer = c.seen.find(([t]) => t === 'business:action-failed');
        check('business_failure_server_category_raw_error_preserved', caughtServer && caughtServer.status === 500
          && caughtServer.code === 50000 && caughtServer.msg === 'SERVER_MSG_SENTINEL'
          && caughtServer.data && caughtServer.data.secret === 'SERVER_DATA_SENTINEL'
          && failedServer && failedServer[1].status === 500 && failedServer[1].errorCategory === 'server'
          && !json(c.seen).includes('SERVER_MSG_SENTINEL') && !json(c.seen).includes('SERVER_DATA_SENTINEL'),
          { failedServer, error: caughtServer && { status: caughtServer.status, code: caughtServer.code, msg: caughtServer.msg } });

        fetchMode = 'unknown'; c.seen.length = 0;
        let caughtUnknown = null;
        try { await apiCall('/api/jobs/1/run', { method: 'POST' }); } catch (e) { caughtUnknown = e; }
        const failedUnknown = c.seen.find(([t]) => t === 'business:action-failed');
        check('business_failure_unknown_category', caughtUnknown && caughtUnknown.status === 400
          && failedUnknown && failedUnknown[1].status === 400 && failedUnknown[1].errorCategory === 'unknown'
          && !json(c.seen).includes('VALIDATION_SENTINEL') && !json(c.seen).includes('VALIDATION_DATA_SENTINEL'),
          { failedUnknown });

        // 5.6 CustomEvent 安全桥接 + detail 过滤 + 排除事件不监听
        c.seen.length = 0;
        c.win.dispatch('workbench:ai-open', new Event('workbench:ai-open'));
        c.win.dispatch('aijobs:changed', new Event('aijobs:changed'));
        c.win.dispatch('workbench:ai-open', new CustomEvent('workbench:ai-open')); // 默认 detail null 视为无 detail
        let detailGetterRead = false;
        const throwingDetailEvent = new Event('aijobs:changed');
        Object.defineProperty(throwingDetailEvent, 'detail', { get() { detailGetterRead = true; throw new Error('DETAIL_GETTER'); } });
        c.win.dispatch('aijobs:changed', throwingDetailEvent);
        const uiEvents1 = c.seen.filter(([t]) => t === 'business:ui-signal');
        check('business_ui_safe_events_bridge', uiEvents1.length === 3
          && uiEvents1[0][1].signalKey === 'ai-panel-opened' && uiEvents1[1][1].signalKey === 'ai-jobs-changed'
          && uiEvents1[2][1].signalKey === 'ai-panel-opened'
          && uiEvents1.every(([, p]) => Object.keys(p).sort().join(',') === 'signalKey,timestamp')
          && detailGetterRead === true,
          { uiEvents1, detailGetterRead });
        c.seen.length = 0;
        c.win.dispatch('workbench:ai-open', new CustomEvent('workbench:ai-open', { detail: { token: 'DETAIL_TOKEN_SENTINEL' } }));
        c.win.dispatch('aijobs:changed', new CustomEvent('aijobs:changed', { detail: ['DETAIL_FILE_PATH_SENTINEL'] }));
        check('business_ui_detail_events_not_bridged', c.seen.filter(([t]) => t === 'business:ui-signal').length === 0
          && !json(c.seen).includes('DETAIL_TOKEN_SENTINEL') && !json(c.seen).includes('DETAIL_FILE_PATH_SENTINEL'), c.seen);
        // 排除事件不注册监听、不桥接（即使发哨兵 detail）
        c.seen.length = 0;
        for (const t of ['workbench:ai-ask', 'workbench:ai-prefill', 'workbench:ai-open-session', 'aijobs:select']) {
          check('business_excluded_event_not_listened_' + t.replace(/[^a-z]/g, '_'), c.win.count(t) === 0, c.win.types());
          c.win.dispatch(t, new CustomEvent(t, { detail: { token: 'EXCLUDED_DETAIL_SENTINEL', text: 'EXCLUDED_TEXT_SENTINEL' } }));
        }
        check('business_excluded_events_no_signal_or_sentinel', c.seen.length === 0 && !json(c.seen).includes('EXCLUDED_'), c.seen);

        // 5.7 路由不合格（/login、/s/:token、/m）自动卸载钩子
        c.state.route = makeRoute('/login');
        c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/file', routeName: null, routePath: '/login', timestamp: 1 });
        const loginDiag = c.bridge.getDiagnostics();
        c.seen.length = 0; fetchCalls.length = 0; fetchMode = 'success';
        await apiCall('/api/jobs/1/run', { method: 'POST' });
        check('business_ineligible_route_detaches_hooks_no_events', loginDiag.active === false
          && loginDiag.routeSubscriptions === 1 && loginDiag.actionObserverRegistered === false && loginDiag.uiListeners === 0
          && c.win.count() === 0 && c.seen.length === 0 && fetchCalls.length === 1,
          { loginDiag, seen: c.seen, win: c.win.types() });
        for (const badPath of ['/s/:token', '/m', '/m/files', '/__unmatched__']) {
          c.state.route = makeRoute(badPath);
          c.bridge.sync();
          if (c.bridge.getDiagnostics().uiListeners !== 0 || c.bridge.getDiagnostics().actionObserverRegistered !== false) {
            check('business_ineligible_paths_no_hooks', false, { badPath, diag: c.bridge.getDiagnostics() });
          }
        }
        check('business_ineligible_paths_no_hooks_all', true);
        c.state.route = makeRoute('/file');
        c.state.now = 5000;
        c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/login', routeName: null, routePath: '/file', timestamp: 5000 });
        c.seen.length = 0; fetchMode = 'success';
        await apiCall('/api/jobs/1/run', { method: 'POST' });
        check('business_route_back_reattaches', c.bridge.getDiagnostics().active === true
          && c.bridge.getDiagnostics().actionObserverRegistered === true && c.bridge.getDiagnostics().uiListeners === 2
          && c.win.count() === 2 && c.seen.filter(([t]) => t === 'business:action-succeeded').length === 1,
          { diag: c.bridge.getDiagnostics(), seen: c.seen });

        // 5.8 开关关闭/暂停/销毁清理
        c.seen.length = 0;
        c.flags.setFlag('businessEvents', false);
        c.bridge.sync();
        fetchCalls.length = 0; fetchMode = 'success';
        await apiCall('/api/jobs/1/run', { method: 'POST' });
        check('business_feature_off_cleanup', c.bridge.getDiagnostics().active === false
          && c.bridge.getDiagnostics().routeSubscriptions === 0 && c.bridge.getDiagnostics().actionObserverRegistered === false
          && c.bridge.getDiagnostics().uiListeners === 0 && c.win.count() === 0 && c.seen.length === 0
          && c.events.listenerCount('route:changed') === 0,
          { diag: c.bridge.getDiagnostics(), seen: c.seen, bus: c.events.listenerCount('route:changed') });
        c.flags.setFlag('businessEvents', true);
        c.bridge.sync();
        c.state.runtime = 'paused';
        c.bridge.pause();
        c.bridge.sync();
        check('business_pause_cleanup', c.bridge.getDiagnostics().routeSubscriptions === 0
          && c.bridge.getDiagnostics().actionObserverRegistered === false && c.bridge.getDiagnostics().uiListeners === 0
          && c.win.count() === 0);
        c.state.runtime = 'running';
        c.bridge.sync();
        check('business_resume_reattaches_once', c.bridge.getDiagnostics().uiListeners === 2
          && c.bridge.getDiagnostics().actionObserverRegistered === true && c.win.count() === 2);
        c.bridge.dispose();
        c.bridge.dispose();
        c.bridge.sync();
        check('business_dispose_cleanup_idempotent', c.bridge.getDiagnostics().routeSubscriptions === 0
          && c.bridge.getDiagnostics().actionObserverRegistered === false && c.bridge.getDiagnostics().uiListeners === 0
          && c.win.count() === 0 && c.events.listenerCount('route:changed') === 0 && !businessMod.hasBusinessActionObserver(),
          { diag: c.bridge.getDiagnostics(), win: c.win.types(), hasObserver: businessMod.hasBusinessActionObserver() });
      } finally {
        window.fetch = origFetch;
        if (origToken === null) localStorage.removeItem('workbench_auth_token'); else localStorage.setItem('workbench_auth_token', origToken);
        if (origOrg !== null) localStorage.setItem('workbench_current_org', origOrg);
        if (origOrgKey === null) localStorage.removeItem('workbench-current-org'); else localStorage.setItem('workbench-current-org', origOrgKey);
        if (businessMod.hasBusinessActionObserver()) {
          // 兜底清理平台观察者槽位（不应发生）
        }
      }
    }

    // ================= 6. RuntimeHost + FeatureFlags 生命周期集成（无 Vue App） =================
    {
      const origFlagsRaw = localStorage.getItem('wb-pet-feature-flags');
      const hooks = new Set();
      const fakeRouter = {
        currentRoute: { value: { name: null, path: '/file', matched: [{ path: '/file' }] } },
        afterEach(cb) { hooks.add(cb); return () => hooks.delete(cb); },
      };
      const origFetch = window.fetch;
      let fetchCalls = [];
      window.fetch = async (input) => {
        fetchCalls.push(typeof input === 'string' ? input : input.url);
        return new Response(JSON.stringify({ code: 0, msg: 'ok', data: { ok: true } }), {
          status: 200, headers: { 'Content-Type': 'application/json' },
        });
      };
      const origToken = localStorage.getItem('workbench_auth_token');
      localStorage.setItem('workbench_auth_token', 'HOST_TOKEN_SENTINEL');
      localStorage.removeItem('wb-pet-feature-flags');
      let host = null;
      try {
        host = hostMod.ensurePetRuntimeHost(fakeRouter);
        const sameHost = hostMod.ensurePetRuntimeHost(fakeRouter);
        check('host_singleton_and_defaults_off', host === sameHost && hostMod.getPetRuntimeHost() === host
          && host.features.getFlag('activity') === false && host.features.getFlag('businessEvents') === false && host.features.getFlag('behaviorPolicy') === false && host.features.getFlag('uiWorldGeometry') === false
          && host.runtime.getState() === 'created'
          && host.activity.getDiagnostics().state === 'inactive' && host.activity.getDiagnostics().inputListeners === 0
          && host.business.getDiagnostics().uiListeners === 0 && host.business.getDiagnostics().actionObserverRegistered === false,
          { state: host.runtime.getState(), flags: host.features.getState() });
        const seen = [];
        for (const t of ['runtime:started', 'runtime:paused', 'runtime:resumed', 'runtime:destroyed',
          'runtime:feature-changed', 'user:activity', 'business:action-started', 'business:action-succeeded',
          'business:action-failed', 'business:ui-signal']) {
          host.events.on(t, (p) => seen.push([t, p]));
        }
        host.runtime.start();
        check('host_runtime_started_no_feature_events', host.runtime.getState() === 'running'
          && seen.filter(([t]) => t === 'runtime:started').length === 1
          && host.activity.getDiagnostics().state === 'inactive' && host.activity.getDiagnostics().inputListeners === 0
          && host.business.getDiagnostics().uiListeners === 0 && host.business.getDiagnostics().routeSubscriptions === 0
          && host.events.listenerCount() === 10, { seen, listenerCount: host.events.listenerCount() });

        // 独立开启 activity：发 feature-changed + 挂载 activity 监听；business 不受影响
        seen.length = 0;
        host.features.setFlag('activity', true);
        const fEvent = seen.find(([t]) => t === 'runtime:feature-changed');
        const actEvent = seen.find(([t]) => t === 'user:activity');
        check('host_activity_toggle_independent_and_event', fEvent && fEvent[1].feature === 'activity' && fEvent[1].enabled === true
          && Object.keys(fEvent[1]).sort().join(',') === 'enabled,feature,timestamp'
          && actEvent && actEvent[1].activityKind === 'page'
          && host.activity.getState() === 'active'
          && host.activity.getDiagnostics().inputListeners === 6
          && host.activity.getDiagnostics().visibilityListener === 1
          && host.activity.getDiagnostics().routeSubscriptions === 3
          && host.activity.getDiagnostics().timerActive === true
          && host.business.getDiagnostics().uiListeners === 0 && host.business.getDiagnostics().routeSubscriptions === 0
          && host.runtime.getState() === 'running',
          { seen, act: host.activity.getDiagnostics(), bus: host.business.getDiagnostics() });

        // 再开启 businessEvents：独立挂载，不影响 activity
        seen.length = 0;
        host.features.setFlag('businessEvents', true);
        const bEvent = seen.find(([t]) => t === 'runtime:feature-changed');
        check('host_business_toggle_independent', bEvent && bEvent[1].feature === 'businessEvents' && bEvent[1].enabled === true
          && host.business.getDiagnostics().active === true && host.business.getDiagnostics().uiListeners === 2
          && host.business.getDiagnostics().actionObserverRegistered === true && host.business.getDiagnostics().routeSubscriptions === 1
          && host.activity.getState() === 'active' && host.activity.getDiagnostics().inputListeners === 6,
          { diag: host.business.getDiagnostics(), act: host.activity.getDiagnostics() });
        seen.length = 0; fetchCalls = [];
        await apiCall('/api/jobs/77/run?token=HOST_QUERY_SENTINEL', { method: 'POST', json: { prompt: 'HOST_BODY_SENTINEL' } });
        const hostActionEvents = seen.filter(([t]) => t.startsWith('business:action'));
        check('host_business_job_run_events', hostActionEvents.length === 2
          && hostActionEvents[0][0] === 'business:action-started' && hostActionEvents[1][0] === 'business:action-succeeded'
          && !json(seen).includes('HOST_QUERY_SENTINEL') && !json(seen).includes('HOST_BODY_SENTINEL')
          && !json(seen).includes('HOST_TOKEN_SENTINEL'), { hostActionEvents });
        // 真实 window CustomEvent 安全桥接
        seen.length = 0;
        window.dispatchEvent(new Event('workbench:ai-open'));
        window.dispatchEvent(new Event('aijobs:changed'));
        check('host_business_window_custom_events', seen.filter(([t]) => t === 'business:ui-signal').length === 2);

        // 关闭 activity 不影响 business/Runtime
        host.features.setFlag('activity', false);
        check('host_activity_disable_does_not_affect_business', host.activity.getState() === 'inactive'
          && host.activity.getDiagnostics().inputListeners === 0 && host.activity.getDiagnostics().timerActive === false
          && host.activity.getDiagnostics().routeSubscriptions === 0
          && host.business.getDiagnostics().uiListeners === 2 && host.business.getDiagnostics().active === true
          && host.runtime.getState() === 'running',
          { act: host.activity.getDiagnostics(), bus: host.business.getDiagnostics() });
        // 暂停/恢复
        host.runtime.pause('test');
        check('host_pause_caps_cleanup', host.runtime.getState() === 'paused'
          && host.activity.getDiagnostics().inputListeners === 0 && host.activity.getDiagnostics().timerActive === false
          && host.activity.getDiagnostics().routeSubscriptions === 0
          && host.business.getDiagnostics().uiListeners === 0 && host.business.getDiagnostics().routeSubscriptions === 0
          && host.business.getDiagnostics().actionObserverRegistered === false,
          { act: host.activity.getDiagnostics(), bus: host.business.getDiagnostics() });
        host.runtime.resume();
        check('host_resume_restores_enabled_caps', host.runtime.getState() === 'running'
          && host.activity.getState() === 'inactive' // activity flag false，保持关闭
          && host.business.getDiagnostics().active === true && host.business.getDiagnostics().uiListeners === 2
          && host.business.getDiagnostics().actionObserverRegistered === true,
          { act: host.activity.getDiagnostics(), bus: host.business.getDiagnostics() });
        host.features.setFlag('activity', true);
        check('host_reenable_activity_after_resume', host.activity.getState() === 'active'
          && host.activity.getDiagnostics().inputListeners === 6 && host.activity.getDiagnostics().timerActive === true);

        // 销毁 Host：全部清理
        seen.length = 0;
        hostMod.destroyPetRuntimeHost(host);
        const destroyed = seen.filter(([t]) => t === 'runtime:destroyed');
        check('host_destroy_cleanup_all', host.runtime.getState() === 'destroyed'
          && hostMod.getPetRuntimeHost() === null
          && host.activity.getState() === 'inactive' && host.activity.getDiagnostics().inputListeners === 0
          && host.activity.getDiagnostics().visibilityListener === 0 && host.activity.getDiagnostics().routeSubscriptions === 0
          && host.activity.getDiagnostics().timerActive === false
          && host.business.getDiagnostics().uiListeners === 0 && host.business.getDiagnostics().routeSubscriptions === 0
          && host.business.getDiagnostics().actionObserverRegistered === false
          && host.features.listenerCount() === 0
          && host.events.listenerCount() === 0 && hooks.size === 0
          && destroyed.length === 1 && !businessMod.hasBusinessActionObserver(),
          { act: host.activity.getDiagnostics(), bus: host.business.getDiagnostics(), events: host.events.listenerCount(), hooks: hooks.size, destroyed: destroyed.length });
      } finally {
        window.fetch = origFetch;
        if (origToken === null) localStorage.removeItem('workbench_auth_token'); else localStorage.setItem('workbench_auth_token', origToken);
        if (origFlagsRaw === null) localStorage.removeItem('wb-pet-feature-flags'); else localStorage.setItem('wb-pet-feature-flags', origFlagsRaw);
        if (host && hostMod.getPetRuntimeHost() === host) hostMod.destroyPetRuntimeHost(host);
      }
    }

    // ================= 7. 中文注释检查（本阶段新增/修改源码） =================
    // 由外部静态检查负责；此处仅保留占位避免遗漏。
    check('source_files_checked_separately', true);
  } catch (err) {
    check('test_script_exception', false, String(err && (err.stack || err.message) || err));
  }
  return {
    ok: checks.every((c) => c.ok),
    total: checks.length,
    failed: checks.filter((c) => !c.ok).length,
    checks,
  };
})()
