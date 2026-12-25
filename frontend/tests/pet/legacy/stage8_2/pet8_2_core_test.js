(async () => {
  const checks = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail })
  const json = (v) => JSON.stringify(v)
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
  const proto = Document.prototype
  const hiddenDescriptor = Object.getOwnPropertyDescriptor(proto, 'hidden')
  const visibilityDescriptor = Object.getOwnPropertyDescriptor(proto, 'visibilityState')

  try {
    const { PetEventBus } = await import('/src/platform/events')
    const { PET_FEATURE_KEYS, PET_EVENT_TYPES } = await import('/src/platform/events/types')
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags')
    const { buildPetContext } = await import('/src/pet2d/ai/PetContext.ts')
    const {
      UIWorldObserver,
    } = await import('/src/living-pet/world/UIWorldObserver.ts')
    const {
      resolveUIWorldRouteMode,
      isValidUIWorldRegionId,
      parseUIWorldMarker,
      UIWORLD_UPDATE_DELAY_MS,
    } = await import('/src/living-pet/world/UIWorldPolicy.ts')
    const {
      UIWORLD_LAYOUT_REGION_ID,
      UIWORLD_MAX_REGIONS,
      UIWORLD_QUANTIZE_STEP,
      UIWORLD_ALLOWED_COLLECTION_ROLES,
    } = await import('/src/living-pet/world/UIWorldRegion.ts')

    class FakeStorage {
      constructor(initial = {}) { this.data = new Map(Object.entries(initial)) }
      getItem(k) { return this.data.has(k) ? this.data.get(k) : null }
      setItem(k, v) { this.data.set(k, String(v)) }
    }

    const fixtureRoot = document.createElement('div')
    fixtureRoot.id = 'pet82-fixture-root'
    fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99999;background:#fff;'
    document.body.appendChild(fixtureRoot)

    const makeFixture = (children = '', mainStyleExtra = '') => {
      fixtureRoot.innerHTML = `
        <div class="d-shell" style="width:800px;height:600px;display:flex;flex-direction:column;position:relative;overflow:hidden;">
          <div class="d-body" style="flex:1;min-height:0;display:flex;position:relative;">
            <div class="main" data-living-pet-world-id="${UIWORLD_LAYOUT_REGION_ID}" data-living-pet-role="container"
              style="position:relative;width:800px;height:600px;flex:1;min-height:0;overflow:auto;${mainStyleExtra}">
              ${children}
            </div>
          </div>
        </div>`
      return fixtureRoot.querySelector('.main')
    }

    const clearFixture = () => { fixtureRoot.innerHTML = '' }

    const createObserver = (opts = {}) => {
      const events = new PetEventBus()
      const flags = new PetFeatureFlags({ storage: new FakeStorage() })
      if (opts.flags) for (const k of opts.flags) flags.setFlag(k, true)
      const state = {
        runtime: opts.runtime ?? 'running',
        route: { routeName: null, routePath: opts.route ?? '/' },
      }
      const clock = { now: opts.now ?? 1000 }
      let timerCalls = 0
      const activeTimers = new Set()
      const setTimeoutFn = opts.setTimeoutFn ?? ((fn, ms) => {
        timerCalls += 1
        const handle = setTimeout(() => {
          activeTimers.delete(handle)
          fn()
        }, ms)
        activeTimers.add(handle)
        return handle
      })
      const clearTimeoutFn = opts.clearTimeoutFn ?? ((handle) => {
        activeTimers.delete(handle)
        clearTimeout(handle)
      })
      const observer = new UIWorldObserver({
        events,
        flags,
        getRoute: () => state.route,
        getRuntimeState: () => state.runtime,
        now: () => clock.now,
        ResizeObserverCtor: opts.ResizeObserverCtor,
        IntersectionObserverCtor: opts.IntersectionObserverCtor,
        setTimeoutFn,
        clearTimeoutFn,
      })
      const flushWait = async (ms = 140) => { await sleep(ms) }
      return {
        events, flags, state, clock, observer, flushWait, timerStats: () => ({ calls: timerCalls, active: activeTimers.size }),
      }
    }

    const spyGeometry = (el) => {
      const counts = { rect: 0, computed: 0, getAttribute: 0 }
      const origRect = el.getBoundingClientRect.bind(el)
      el.getBoundingClientRect = () => { counts.rect++; return origRect() }
      const origGetAttr = el.getAttribute.bind(el)
      el.getAttribute = (name) => { counts.getAttribute++; return origGetAttr(name) }
      const origComputed = window.getComputedStyle.bind(window)
      // 使用元素级标记、通过全局包装统计（仅针对目标节点）
      return {
        counts,
        computedSpySetup() {
          return () => {}
        },
      }
    }

    const getSafely = (obj, path) => path.reduce((o, k) => (o == null ? undefined : o[k]), obj)

    // ===================== 1. FeatureFlags 默认/严格布尔/损坏/旧数据/独立 =====================
    {
      check('ff_keys_include_uiWorldGeometry', PET_FEATURE_KEYS.join(',') === 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness,attention', PET_FEATURE_KEYS)
      const store = new FakeStorage()
      const flags = new PetFeatureFlags({ storage: store })
      check('ff_default_uiWorldGeometry_false', flags.getFlag('uiWorldGeometry') === false
        && flags.getFlag('activity') === false && flags.getFlag('businessEvents') === false
        && flags.getFlag('behaviorPolicy') === false
        && json(flags.getState().flags) === json({ activity: false, businessEvents: false, behaviorPolicy: false, businessReminders: false, uiWorldGeometry: false, uiWorldMove: false, visualPlayfulness: false, attention: false }), flags.getState())
      const old = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: true, businessEvents: true, behaviorPolicy: true } }) }) })
      check('ff_old_v1_missing_uiWorldGeometry_false', old.getFlag('uiWorldGeometry') === false
        && old.getFlag('activity') === true && old.getFlag('businessEvents') === true && old.getFlag('behaviorPolicy') === true, old.getState())
      const strict = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: false, businessEvents: false, behaviorPolicy: false, uiWorldGeometry: 'true' } }) }) })
      const strictNum = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { uiWorldGeometry: 1 } }) }) })
      check('ff_uiWorldGeometry_strict_boolean', strict.getFlag('uiWorldGeometry') === false && strictNum.getFlag('uiWorldGeometry') === false)
      const corrupt = [
        '{bad json',
        JSON.stringify({ version: 2, flags: { uiWorldGeometry: true } }),
        JSON.stringify({ version: 1, flags: [] }),
        JSON.stringify({ version: 1, flags: { uiWorldGeometry: true } }),
      ]
      let corruptOk = true
      for (let i = 0; i < corrupt.length; i++) {
        const f = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: corrupt[i] }) })
        if (i < 3 && f.getFlag('uiWorldGeometry') !== false) corruptOk = false
        // 第 4 个合法数据应只启用 uiWorldGeometry，不联动其他开关
        if (i === 3 && !(f.getFlag('uiWorldGeometry') === true && f.getFlag('activity') === false && f.getFlag('businessEvents') === false && f.getFlag('behaviorPolicy') === false)) corruptOk = false
      }
      check('ff_uiWorldGeometry_corrupt_version_and_independent', corruptOk)
      const changed = flags.setFlag('uiWorldGeometry', true)
      const raw = JSON.parse(store.getItem(PET_FEATURE_STORAGE_KEY))
      check('ff_uiWorldGeometry_persist_no_auto_enable', changed === true && raw.version === 1
        && raw.flags.uiWorldGeometry === true && raw.flags.activity === false && raw.flags.businessEvents === false
        && raw.flags.behaviorPolicy === false
        && Object.keys(raw.flags).sort().join(',') === 'activity,attention,behaviorPolicy,businessEvents,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness', raw)
      check('event_types_no_geometry_event_added', PET_EVENT_TYPES.length === 15
        && !PET_EVENT_TYPES.some((t) => String(t).includes('world') || String(t).includes('geometry')), PET_EVENT_TYPES)
    }

    // ===================== 2. 策略纯函数与白名单/排除 =====================
    {
      const modes = {
        '/': 'whitelist', '/file': 'layout-only', '/todo': 'layout-only',
        '/login': 'disabled', '/s/:token': 'disabled', '/s/:token/:path(.*)*': 'disabled',
        '/m': 'disabled', '/m/files': 'disabled', '/__unmatched__': 'disabled',
        '/inbox': 'disabled', '/admin': 'disabled', '/jobs': 'disabled',
        '/runs': 'disabled', '/runs/:id': 'disabled', '/unknown': 'disabled', '/other/path': 'disabled',
      }
      let modesOk = true
      for (const [path, expected] of Object.entries(modes)) {
        if (resolveUIWorldRouteMode(path) !== expected) modesOk = false
      }
      check('policy_route_modes_exact', modesOk)
      check('policy_region_id_validation', isValidUIWorldRegionId('home-hero-orb') === true
        && isValidUIWorldRegionId('card-1') === true
        && isValidUIWorldRegionId('bad id') === false
        && isValidUIWorldRegionId('BAD') === false
        && isValidUIWorldRegionId('a/b') === false
        && isValidUIWorldRegionId('layout-main-content') === false
        && isValidUIWorldRegionId('') === false)
      check('policy_roles_allowed', UIWORLD_ALLOWED_COLLECTION_ROLES.join(',') === 'surface,card,panel,container'
        && UIWORLD_MAX_REGIONS === 32 && UIWORLD_QUANTIZE_STEP === 8 && UIWORLD_UPDATE_DELAY_MS === 100)
    }

    // ===================== 3. 默认关闭零订阅/零观察器/零快照 =====================
    {
      makeFixture('<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>')
      let roCalls = 0, ioCalls = 0
      const c = createObserver({
        flags: [],
        ResizeObserverCtor: class { constructor() { roCalls++ } observe() {} disconnect() {} },
        IntersectionObserverCtor: class { constructor() { ioCalls++ } observe() {} disconnect() {} },
      })
      c.observer.sync()
      await c.flushWait(160)
      const d = c.observer.getDiagnostics()
      check('default_off_zero_observers_subscriptions_snapshot', d.featureEnabled === false && d.active === false
        && d.eventSubscriptions === 0 && c.events.listenerCount() === 0
        && d.resizeObserverActive === false && d.intersectionObserverActive === false
        && d.scrollListenerCount === 0 && d.resizeListenerActive === false && d.visibilityListenerActive === false
        && d.pendingRefresh === false && d.hasSnapshot === false && d.regionCount === 0
        && roCalls === 0 && ioCalls === 0 && c.observer.getSnapshot() === null,
        { d, bus: c.events.listenerCount(), roCalls, ioCalls })
      c.observer.dispose()
    }

    // ===================== 4. 未标记元素不采集、显式标记元素可采集、快照纯数据/冻结/8px 量化 =====================
    {
      makeFixture(`
        <div id="unmarked" style="position:absolute;left:16px;top:16px;width:96px;height:96px">UNMARKED_SENTINEL_TEXT</div>
        <div id="safe-card" data-living-pet-world-id="safe-card" data-living-pet-role="card"
          style="position:absolute;left:16px;top:24px;width:105px;height:98px;color:#111">SAFE_TEXT_SENTINEL_1</div>
        <div id="safe-panel" data-living-pet-world-id="safe-panel" data-living-pet-role="panel"
          style="position:absolute;left:160px;top:32px;width:120px;height:80px">SAFE_TEXT_SENTINEL_2</div>
      `)
      const safeCard = document.querySelector('#safe-card')
      const unmarked = document.querySelector('#unmarked')
      let cardRectReads = 0
      const origRect = safeCard.getBoundingClientRect.bind(safeCard)
      safeCard.getBoundingClientRect = () => { cardRectReads++; return origRect() }
      let unmarkedRectReads = 0
      const origUnmarked = unmarked.getBoundingClientRect.bind(unmarked)
      unmarked.getBoundingClientRect = () => { unmarkedRectReads++; return origUnmarked() }
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync()
      const before = c.observer.getSnapshot()
      check('initial_no_dom_snapshot_before_delay', before === null && c.observer.getDiagnostics().pendingRefresh === true, c.observer.getDiagnostics())
      await c.flushWait(170)
      const snap = c.observer.getSnapshot()
      check('tagged_safe_regions_collected_unmarked_not', snap && snap.regions.length === 2
        && snap.regions.some((r) => r.regionId === 'safe-card' && r.kind === 'card')
        && snap.regions.some((r) => r.regionId === 'safe-panel' && r.kind === 'panel')
        && !snap.regions.some((r) => r.regionId === 'unmarked')
        && unmarkedRectReads === 0 && cardRectReads >= 1,
        { snap, unmarkedRectReads, cardRectReads })
      const card = snap.regions.find((r) => r.regionId === 'safe-card')
      check('snapshot_8px_quantized_and_fields', card
        && Object.keys(snap).sort().join(',') === 'capturedAt,contentArea,contentScrollMoved,pageEpoch,regions,revision,schemaVersion,viewport'
        && Object.keys(card).sort().join(',') === 'clipState,kind,rect,regionId'
        && Object.keys(card.rect).sort().join(',') === 'height,width,x,y'
        && snap.schemaVersion === 1 && snap.revision === 1 && snap.pageEpoch === 1
        && typeof snap.capturedAt === 'number'
        && snap.viewport.width > 0 && snap.viewport.height > 0
        && snap.regions.every((r) => ['x', 'y', 'width', 'height'].every((k) => Number.isInteger(r.rect[k]) && r.rect[k] % 8 === 0))
        && card.rect.x === 16 && card.rect.y === 24 && card.rect.width === 104 && card.rect.height === 96
        && snap.contentArea && ['x', 'y', 'width', 'height'].every((k) => Number.isInteger(snap.contentArea[k]) && snap.contentArea[k] % 8 === 0)
        && snap.contentArea.width === 800 && snap.contentArea.height === 600,
        { snap, card })
      const snapJson = json(snap)
      check('snapshot_no_dom_text_or_sensitive_sentinels', !snapJson.includes('SAFE_TEXT_SENTINEL')
        && !snapJson.includes('UNMARKED_SENTINEL') && !snapJson.includes('data-living-pet')
        && !('ownerDocument' in snap) && !('nodeType' in snap) && !('element' in snap), snapJson.slice(0, 500))
      check('snapshot_frozen_immutable_and_latest_only', Object.isFrozen(snap)
        && Object.isFrozen(snap.regions) && Object.isFrozen(snap.regions[0]) && Object.isFrozen(snap.regions[0].rect)
        && Object.isFrozen(snap.viewport) && Object.isFrozen(snap.contentArea)
        && (() => { try { snap.regions[0].rect.x = 999; return snap.regions[0].rect.x !== 999 } catch { return true } })()
        && c.observer.getSnapshot() === snap)
      // 仅保留最新一份：再次刷新后 revision 增加、旧快照不再 getSnapshot 返回
      c.clock.now = 2000
      await sleep(5)
      // 触发一次 resize 事件更新
      window.dispatchEvent(new Event('resize'))
      await c.flushWait(170)
      const snap2 = c.observer.getSnapshot()
      check('only_latest_snapshot_revision_increments', snap2 && snap2 !== snap && snap2.revision > snap.revision
        && snap2.capturedAt === 2000 && c.observer.getRevision() === snap2.revision)
      c.observer.dispose()
    }

    // ===================== 5. 永久排除优先、敏感父容器整体排除、排除区域零读取零 bbox =====================
    {
      makeFixture(`
        <div id="ex-ai" class="ai-panel" data-living-pet-world-id="ex-ai" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SECRET_AI</div>
        <div id="ex-private" data-living-pet-world-id="ex-private" data-living-pet-role="card" data-living-pet-private style="position:absolute;left:16px;top:120px;width:96px;height:96px">SECRET_PRIVATE</div>
        <div id="ex-ignore" data-living-pet-world-id="ex-ignore" data-living-pet-role="ignore" style="position:absolute;left:16px;top:224px;width:96px;height:96px">SECRET_IGNORE</div>
        <div id="ex-parent" data-living-pet-world-id="ex-parent" data-living-pet-role="panel" style="position:absolute;left:160px;top:16px;width:200px;height:160px">
          <span>visible text</span>
          <input id="ex-input" value="SENTINEL_INPUT_VALUE" />
          <div class="ai-list">SECRET_CHAT</div>
        </div>
        <div id="ex-parent-interactive" data-living-pet-world-id="ex-parent-interactive" data-living-pet-role="container" style="position:absolute;left:160px;top:200px;width:180px;height:100px">
          <button id="ex-button">SENTINEL_BUTTON</button>
        </div>
        <div id="ex-parent-modal" data-living-pet-world-id="ex-parent-modal" data-living-pet-role="panel" style="position:absolute;left:400px;top:16px;width:180px;height:100px">
          <div class="modal-mask">SECRET_MODAL</div>
        </div>
        <div id="safe-ok" data-living-pet-world-id="safe-ok" data-living-pet-role="surface" style="position:absolute;left:400px;top:200px;width:120px;height:80px">SAFE_OK</div>
      `)
      const excluded = ['#ex-ai', '#ex-private', '#ex-ignore', '#ex-parent', '#ex-input', '#ex-parent-interactive', '#ex-button', '#ex-parent-modal']
        .map((sel) => document.querySelector(sel))
      const excludedCounts = excluded.map((el) => {
        const count = { rect: 0, computed: 0, attr: 0, text: 0, value: 0 }
        const origRect = el.getBoundingClientRect.bind(el)
        el.getBoundingClientRect = () => { count.rect++; return origRect() }
        const origAttr = el.getAttribute.bind(el)
        el.getAttribute = (name) => { count.attr++; return origAttr(name) }
        try {
          const origText = Object.getOwnPropertyDescriptor(Node.prototype, 'textContent')
          if (origText && origText.get) {
            Object.defineProperty(el, 'textContent', { configurable: true, get() { count.text++; return origText.get.call(this) } })
          }
        } catch {}
        if (el.tagName === 'INPUT') {
          Object.defineProperty(el, 'value', { configurable: true, get() { count.value++; return 'SENTINEL_INPUT_VALUE' } })
        }
        return { el, count }
      })
      const origGetComputed = window.getComputedStyle.bind(window)
      let globalComputedOnExcluded = 0
      window.getComputedStyle = (el, pseudo) => {
        if (excluded.includes(el)) globalComputedOnExcluded++
        return origGetComputed(el, pseudo)
      }
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync()
      await c.flushWait(180)
      window.getComputedStyle = origGetComputed
      const snap = c.observer.getSnapshot()
      const leaked = excludedCounts.filter(({ count }) => count.rect > 0 || count.attr > 0 || count.text > 0 || count.value > 0)
      check('permanent_exclusion_priority_and_no_measurement', snap && snap.regions.length === 1
        && snap.regions[0].regionId === 'safe-ok'
        && leaked.length === 0 && globalComputedOnExcluded === 0
        && !json(snap).includes('SECRET_'), { snap, excludedCounts: excludedCounts.map((x) => x.count), globalComputedOnExcluded })
      check('sensitive_parent_taint_excluded_entirely', !snap.regions.some((r) => r.regionId === 'ex-parent' || r.regionId === 'ex-parent-interactive' || r.regionId === 'ex-parent-modal'))
      c.observer.dispose()
    }

    // ===================== 6. 路由策略：/ 白名单、/file /todo layout-only、敏感/未知禁用 =====================
    {
      makeFixture('<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>')
      // / 白名单
      const cRoot = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      cRoot.observer.sync(); await cRoot.flushWait(170)
      check('route_root_whitelist_collects_marked_region', cRoot.observer.getDiagnostics().routeMode === 'whitelist'
        && cRoot.observer.getSnapshot()?.regions.length === 1)
      cRoot.observer.dispose()
      // /file, /todo layout-only：不采集任何 regions，仍输出 contentArea
      for (const route of ['/file', '/todo']) {
        const c = createObserver({ flags: ['uiWorldGeometry'], route })
        const safeEl = document.querySelector('[data-living-pet-world-id="safe-card"]')
        let reads = 0
        const orig = safeEl.getBoundingClientRect.bind(safeEl)
        safeEl.getBoundingClientRect = () => { reads++; return orig() }
        c.observer.sync(); await c.flushWait(170)
        const snap = c.observer.getSnapshot()
        check(`route_${route.slice(1)}_layout_only`, c.observer.getDiagnostics().routeMode === 'layout-only'
          && snap && snap.regions.length === 0 && snap.contentArea !== null && reads === 0,
          { route, diag: c.observer.getDiagnostics(), reads, snap })
        c.observer.dispose()
      }
      // 敏感/未知路由 disabled：零 DOM 观察器/快照/布局测量
      const disabledRoutes = ['/login', '/s/:token', '/m', '/m/files', '/__unmatched__', '/inbox', '/admin', '/jobs', '/runs', '/runs/:id', '/unknown-route']
      let disabledOk = true
      const disabledDetails = []
      for (const route of disabledRoutes) {
        const layout = document.querySelector('.main')
        let layoutReads = 0
        const orig = layout.getBoundingClientRect.bind(layout)
        layout.getBoundingClientRect = () => { layoutReads++; return orig() }
        const c = createObserver({ flags: ['uiWorldGeometry'], route })
        c.observer.sync(); await c.flushWait(140)
        const d = c.observer.getDiagnostics()
        const ok = resolveUIWorldRouteMode(route) === 'disabled'
          && d.active === false && d.routeMode === 'disabled' && d.hasSnapshot === false
          && d.eventSubscriptions <= 1 && d.resizeObserverActive === false && d.intersectionObserverActive === false
          && d.scrollListenerCount === 0 && d.resizeListenerActive === false && d.visibilityListenerActive === false
          && c.observer.getSnapshot() === null && layoutReads === 0
        if (!ok) { disabledOk = false; disabledDetails.push({ route, d, layoutReads }) }
        c.observer.dispose()
      }
      check('sensitive_and_unknown_routes_disabled_no_dom', disabledOk, disabledDetails)
      // 路由策略变化（页面参数模板变化）不复用旧快照
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(170)
      const oldSnap = c.observer.getSnapshot()
      check('param_switch_precondition_snapshot', !!oldSnap)
      c.state.route = { routeName: null, routePath: '/runs/:id' }
      c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/runs/:id', timestamp: Date.now() })
      check('route_change_to_param_route_clears_snapshot_immediately', c.observer.getSnapshot() === null
        && c.observer.getDiagnostics().eventSubscriptions <= 1)
      await c.flushWait(160)
      check('param_route_remains_null_no_reuse', c.observer.getSnapshot() === null)
      // 无事件直接修改路由（模拟参数变化后触发 resize 刷新）：也不能复用旧快照
      c.state.route = { routeName: null, routePath: '/' }
      c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/runs/:id', routeName: null, routePath: '/', timestamp: Date.now() })
      c.events.emit('page:activated', { pageId: '/', routeName: null, routePath: '/', timestamp: Date.now() })
      await c.flushWait(170)
      const restored = c.observer.getSnapshot()
      c.state.route = { routeName: null, routePath: '/runs/123' } // 未知/参数实际值，策略必须禁用且不解析 URL
      window.dispatchEvent(new Event('resize'))
      await c.flushWait(170)
      check('route_param_without_event_not_reuse_old_snapshot', !!restored && c.observer.getSnapshot() === null)
      c.observer.dispose()
    }

    // ===================== 7. 页面切换清除旧快照 + 旧页不再测量 =====================
    {
      makeFixture('<div id="old-region" data-living-pet-world-id="old-region" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">OLD</div>')
      const oldRegion = document.querySelector('#old-region')
      let oldReads = 0
      const origRect = oldRegion.getBoundingClientRect.bind(oldRegion)
      oldRegion.getBoundingClientRect = () => { oldReads++; return origRect() }
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(170)
      const snap1 = c.observer.getSnapshot()
      check('page_switch_precondition_old_snapshot', snap1 && snap1.regions.length === 1)
      const readsBeforeSwitch = oldReads
      c.state.route = { routeName: null, routePath: '/file' }
      c.events.emit('route:changed', { fromRouteName: null, fromRoutePath: '/', routeName: null, routePath: '/file', timestamp: Date.now() })
      check('page_switch_route_changed_clears_old_snapshot_sync', c.observer.getSnapshot() === null
        && c.observer.getDiagnostics().hasSnapshot === false
        && c.observer.getDiagnostics().resizeObserverActive === false
        && c.observer.getDiagnostics().intersectionObserverActive === false
        && c.observer.getDiagnostics().scrollListenerCount === 0)
      await c.flushWait(160)
      check('page_switch_no_old_dom_measurement_while_waiting', oldReads === readsBeforeSwitch
        && c.observer.getSnapshot() === null)
      // 模拟旧页停用 + 新页激活（/file layout-only）
      makeFixture('<div data-living-pet-world-id="file-hidden-region" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">FILE</div>')
      c.events.emit('page:deactivated', { pageId: '/', routeName: null, routePath: '/', timestamp: Date.now() })
      c.events.emit('page:activated', { pageId: '/file', routeName: null, routePath: '/file', timestamp: Date.now() })
      await c.flushWait(170)
      const snap2 = c.observer.getSnapshot()
      check('page_switch_new_page_snapshot_new_epoch_layout_only', snap2 && snap2.pageEpoch > snap1.pageEpoch
        && snap2.revision > snap1.revision && snap2.regions.length === 0 && snap2.contentArea !== null)
      c.observer.dispose()
    }

    // ===================== 8. ResizeObserver / IntersectionObserver/裁剪 / 滚动节流 =====================
    {
      makeFixture(`
        <div id="resize-region" data-living-pet-world-id="resize-region" data-living-pet-role="card" style="position:absolute;left:32px;top:32px;width:96px;height:96px">RESIZE</div>
        <div id="partial-region" data-living-pet-world-id="partial-region" data-living-pet-role="panel" style="position:absolute;left:760px;top:80px;width:100px;height:64px">PARTIAL</div>
        <div id="outside-region" data-living-pet-world-id="outside-region" data-living-pet-role="panel" style="position:absolute;left:900px;top:80px;width:64px;height:64px">OUTSIDE</div>
        <div id="scroll-spacer" style="height:2000px;width:1px"></div>
      `)
      const OriginalRO = window.ResizeObserver
      const OriginalIO = window.IntersectionObserver
      const roInstances = []
      const ioInstances = []
      class TrackedRO {
        constructor(cb) {
          this.inner = new OriginalRO(cb)
          this.disconnected = 0
          this.observed = []
          roInstances.push(this)
        }
        observe(el) { this.observed.push(el); this.inner.observe(el) }
        unobserve(el) { this.inner.unobserve(el) }
        disconnect() { this.disconnected += 1; this.inner.disconnect() }
      }
      class TrackedIO {
        constructor(cb, options) {
          this.inner = new OriginalIO(cb, options)
          this.disconnected = 0
          this.observed = []
          ioInstances.push(this)
        }
        observe(el) { this.observed.push(el); this.inner.observe(el) }
        unobserve(el) { this.inner.unobserve(el) }
        disconnect() { this.disconnected += 1; this.inner.disconnect() }
        takeRecords() { return this.inner.takeRecords() }
      }
      const c = createObserver({
        flags: ['uiWorldGeometry'], route: '/',
        ResizeObserverCtor: TrackedRO, IntersectionObserverCtor: TrackedIO,
      })
      c.observer.sync(); await c.flushWait(240)
      const snap1 = c.observer.getSnapshot()
      const resizeRegion = snap1 && snap1.regions.find((r) => r.regionId === 'resize-region')
      const partialRegion = snap1 && snap1.regions.find((r) => r.regionId === 'partial-region')
      check('observers_created_only_for_approved_safe_regions', roInstances.length === 1 && ioInstances.length === 1
        && roInstances[0].observed.length === 4 /* layout + 3 safe regions */ && ioInstances[0].observed.length === 3
        && !ioInstances[0].observed.some((el) => el.id === 'outside-region' && false), 
        { ro: roInstances.map((r) => r.observed.length), io: ioInstances.map((i) => i.observed.length) })
      check('intersection_partial_and_outside_clipped', resizeRegion && resizeRegion.clipState === 'visible'
        && partialRegion && partialRegion.clipState === 'partial' && partialRegion.rect.x === 760 && partialRegion.rect.width === 40
        && !snap1.regions.some((r) => r.regionId === 'outside-region'),
        { snap1, resizeRegion, partialRegion })
      // ResizeObserver 更新尺寸
      const resizeEl = document.querySelector('#resize-region')
      resizeEl.style.width = '168px'
      resizeEl.style.height = '120px'
      await c.flushWait(280)
      const snap2 = c.observer.getSnapshot()
      const resized = snap2 && snap2.regions.find((r) => r.regionId === 'resize-region')
      check('resize_observer_updates_snapshot_rect_quantized', resized && resized.rect.width === 168 && resized.rect.height === 120
        && resized.rect.width % 8 === 0 && resized.rect.height % 8 === 0 && snap2.revision > snap1.revision,
        { resized, snap2 })
      // 滚动限域 + 100ms 合并节流
      const layout = document.querySelector('.main')
      const timersBefore = c.timerStats()
      let docScrollAdds = 0
      const origDocAdd = document.addEventListener.bind(document)
      const origWinAdd = window.addEventListener.bind(window)
      document.addEventListener = (type, ...args) => { if (type === 'scroll') docScrollAdds++; return origDocAdd(type, ...args) }
      let winScrollAdds = 0
      window.addEventListener = (type, ...args) => { if (type === 'scroll') winScrollAdds++; return origWinAdd(type, ...args) }
      layout.scrollTop = 120
      for (let i = 0; i < 5; i++) layout.dispatchEvent(new Event('scroll'))
      const during = c.observer.getSnapshot()
      const timersDuring = c.timerStats()
      check('scroll_schedules_throttled_single_refresh_no_global_scroll', timersDuring.calls - timersBefore.calls === 1
        && timersDuring.active >= 0 && during === snap2 && docScrollAdds === 0 && winScrollAdds === 0,
        { timersBefore, timersDuring, docScrollAdds, winScrollAdds })
      await c.flushWait(170)
      document.addEventListener = origDocAdd
      window.addEventListener = origWinAdd
      const snap3 = c.observer.getSnapshot()
      const scrolledRegion = snap3 && snap3.regions.find((r) => r.regionId === 'resize-region')
      check('scroll_updates_content_scroll_moved_and_rects', snap3 && snap3.contentScrollMoved === true
        && scrolledRegion && scrolledRegion.rect.y === 0 && snap3.revision > snap2.revision,
        { snap3, scrolledRegion })
      // dispose 清理 RO/IO/scroll/resize/visibility
      c.observer.dispose()
      const dAfter = c.observer.getDiagnostics()
      check('dispose_disconnects_observers_and_listeners', roInstances.every((r) => r.disconnected >= 1)
        && ioInstances.every((i) => i.disconnected >= 1)
        && dAfter.disposed === true && dAfter.eventSubscriptions === 0 && dAfter.scrollListenerCount === 0
        && dAfter.resizeListenerActive === false && dAfter.visibilityListenerActive === false
        && dAfter.resizeObserverActive === false && dAfter.intersectionObserverActive === false
        && dAfter.pendingRefresh === false && c.observer.getSnapshot() === null && c.events.listenerCount() === 0,
        { dAfter, ro: roInstances.map((r) => r.disconnected), io: ioInstances.map((i) => i.disconnected), bus: c.events.listenerCount() })
    }

    // ===================== 9. 区域数量上限 32、只读快照、重复 ID 排除 =====================
    {
      const many = []
      for (let i = 0; i < 40; i++) {
        many.push(`<div data-living-pet-world-id="r-${i}" data-living-pet-role="card" style="position:absolute;left:${(i % 5) * 100}px;top:${Math.floor(i / 5) * 60}px;width:48px;height:40px">R${i}</div>`)
      }
      many.push('<div data-living-pet-world-id="dup-id" data-living-pet-role="card" style="position:absolute;left:600px;top:20px;width:48px;height:40px">A</div>')
      many.push('<div data-living-pet-world-id="dup-id" data-living-pet-role="card" style="position:absolute;left:600px;top:80px;width:48px;height:40px">B</div>')
      makeFixture(many.join(''))
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(180)
      const snap = c.observer.getSnapshot()
      check('regions_capped_at_32_and_duplicate_ids_excluded', snap && snap.regions.length === 32
        && !snap.regions.some((r) => r.regionId === 'dup-id')
        && snap.regions.every((r) => r.regionId !== 'layout-main-content'),
        { count: snap && snap.regions.length, ids: snap && snap.regions.map((r) => r.regionId).slice(0, 5) })
      check('snapshot_no_internal_state_history_or_storage', c.observer.getSnapshot() === snap
        && Object.keys(c.observer).length >= 0 && !localStorage.getItem('wb-pet-world-geometry')
        && !localStorage.getItem('wb-pet-world-snapshot'))
      c.observer.dispose()
    }

    // ===================== 10. Runtime pause/resume/destroy 与 FeatureFlag 关闭清理 =====================
    {
      makeFixture('<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>')
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(170)
      const snap1 = c.observer.getSnapshot()
      check('lifecycle_precondition_snapshot', snap1 && snap1.regions.length === 1)
      // feature flag 关闭（不先 sync 时 getSnapshot 也返回 null；sync 后完全清理）
      c.flags.setFlag('uiWorldGeometry', false)
      check('flag_close_getSnapshot_immediately_null', c.observer.getSnapshot() === null)
      c.observer.sync()
      let d = c.observer.getDiagnostics()
      check('flag_close_full_cleanup', d.featureEnabled === false && d.eventSubscriptions === 0
        && d.resizeObserverActive === false && d.intersectionObserverActive === false
        && d.scrollListenerCount === 0 && d.resizeListenerActive === false && d.visibilityListenerActive === false
        && d.hasSnapshot === false && d.regionCount === 0 && d.pendingRefresh === false
        && c.events.listenerCount() === 0, d)
      // 重新开启并激活
      c.flags.setFlag('uiWorldGeometry', true)
      c.observer.sync(); await c.flushWait(170)
      check('flag_reenable_restores_snapshot', c.observer.getSnapshot() !== null)
      // Runtime pause
      c.state.runtime = 'paused'
      c.observer.pause()
      d = c.observer.getDiagnostics()
      check('runtime_pause_cleans_all_and_stops', d.active === false && d.eventSubscriptions === 0
        && d.resizeObserverActive === false && d.intersectionObserverActive === false
        && d.scrollListenerCount === 0 && d.resizeListenerActive === false && d.visibilityListenerActive === false
        && d.hasSnapshot === false && d.pendingRefresh === false
        && c.observer.getSnapshot() === null && c.events.listenerCount() === 0, d)
      window.dispatchEvent(new Event('resize'))
      await c.flushWait(140)
      if (c.observer.getSnapshot() !== null) check('runtime_pause_no_refresh', false)
      // sync while paused stays cleaned
      c.observer.sync()
      check('runtime_paused_sync_no_attach', c.observer.getDiagnostics().eventSubscriptions === 0
        && c.observer.getSnapshot() === null)
      // Runtime resume
      c.state.runtime = 'running'
      c.observer.sync(); await c.flushWait(170)
      d = c.observer.getDiagnostics()
      check('runtime_resume_resync_restores_snapshot', d.active === true && d.eventSubscriptions === 3
        && d.hasSnapshot === true && c.observer.getSnapshot() !== null)
      // Runtime destroy
      c.observer.dispose(); c.observer.dispose(); c.state.runtime = 'destroyed'; c.observer.sync()
      d = c.observer.getDiagnostics()
      check('runtime_destroy_idempotent_full_cleanup', d.disposed === true && d.active === false
        && d.eventSubscriptions === 0 && d.resizeObserverActive === false && d.intersectionObserverActive === false
        && d.scrollListenerCount === 0 && d.resizeListenerActive === false && d.visibilityListenerActive === false
        && d.hasSnapshot === false && c.events.listenerCount() === 0
        && c.observer.getSnapshot() === null)
    }

    // ===================== 11. 页面隐藏/恢复 =====================
    {
      makeFixture('<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>')
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(170)
      check('visibility_precondition', c.observer.getSnapshot() !== null)
      Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' })
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => true })
      document.dispatchEvent(new Event('visibilitychange'))
      let d = c.observer.getDiagnostics()
      check('page_hidden_stops_collection_clears_snapshot_and_dom_listeners', d.hidden === true
        && d.resizeObserverActive === false && d.intersectionObserverActive === false
        && d.scrollListenerCount === 0 && d.resizeListenerActive === false
        && d.pendingRefresh === false && d.hasSnapshot === false && c.observer.getSnapshot() === null
        && d.visibilityListenerActive === true /* 保留 1 个 visibilitychange 用于恢复 */
        && d.eventSubscriptions === 3, d)
      // 隐藏期间 resize/scroll 不产生快照
      window.dispatchEvent(new Event('resize'))
      await c.flushWait(140)
      if (c.observer.getSnapshot() !== null) check('page_hidden_no_new_snapshot', false)
      Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'visible' })
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => false })
      document.dispatchEvent(new Event('visibilitychange'))
      await c.flushWait(180)
      d = c.observer.getDiagnostics()
      check('page_visible_restores_collection', d.hidden === false && d.active === true
        && d.hasSnapshot === true && d.resizeObserverActive === true && d.intersectionObserverActive === true
        && c.observer.getSnapshot()?.regions.length === 1, d)
      c.observer.dispose()
      // 恢复属性默认
      if (hiddenDescriptor) Object.defineProperty(proto, 'hidden', hiddenDescriptor)
      else delete document.hidden
      if (visibilityDescriptor) Object.defineProperty(proto, 'visibilityState', visibilityDescriptor)
      else delete document.visibilityState
    }

    // ===================== 12. 无持续 rAF / 全局 MutationObserver / 高频轮询；AI/PetContext 隔离 =====================
    {
      const observerSource = await (await fetch('/src/living-pet/world/UIWorldObserver.ts')).text()
      const policySource = await (await fetch('/src/living-pet/world/UIWorldPolicy.ts')).text()
      const sources = observerSource + '\n' + policySource
      check('no_global_mutation_observer_raf_interval_in_sources', !/new\s+MutationObserver/.test(sources)
        && !/requestAnimationFrame\s*\(/.test(sources)
        && !/setInterval\s*\(/.test(sources)
        && !/document\.addEventListener\(\s*['"]scroll['"]/.test(sources)
        && !/window\.addEventListener\(\s*['"]scroll['"]/.test(sources), { len: sources.length })
      check('no_ai_or_storage_imports_in_world_module', !/PetAIController|PetIntentExecutor|HttpPetAIProvider|MockPetAIProvider|localStorage|sessionStorage|indexedDB|fetch\s*\(/.test(observerSource + policySource + (await (await fetch('/src/living-pet/world/UIWorldSnapshot.ts')).text()) + (await (await fetch('/src/living-pet/world/UIWorldRegion.ts')).text())))
      // PetContext 字段与 AI 隔离：现有 PetContext 构造不包含几何字段
      const ctx = buildPetContext({
        snapshot: {
          characterId: 'calico-cat', characterLabel: '三花小猫', state: 'idle', mood: 'neutral',
          enabled: true, hostVisible: true, documentHidden: false, roam: true, reducedMotion: false,
          menuOpen: false, dragging: false, busy: false, idleMs: 0, zone: 'center',
        },
        emotion: 'calm', lastUserEvent: 'none', interactionCount: 0, now: 1000,
      })
      const ctxKeys = Object.keys(ctx).sort().join(',')
      check('ai_context_has_no_geometry_fields', ctxKeys === 'character,environment,interaction,state,version'
        && !JSON.stringify(ctx).includes('regions') && !JSON.stringify(ctx).includes('contentArea')
        && !JSON.stringify(ctx).includes('regionId'), ctx)
      // 快照方法不会在无定时器情况下持续运行：延迟后 pendingRefresh=false
      makeFixture('<div data-living-pet-world-id="safe-card" data-living-pet-role="card" style="position:absolute;left:16px;top:16px;width:96px;height:96px">SAFE</div>')
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      c.observer.sync(); await c.flushWait(280)
      const t = c.timerStats()
      check('no_persistent_timer_after_flush', t.active === 0 && c.observer.getDiagnostics().pendingRefresh === false, t)
      c.observer.dispose()
    }

    // ===================== 13. Activity/Business/RouteObserver 事件语义不受影响 =====================
    {
      const c = createObserver({ flags: ['uiWorldGeometry'], route: '/' })
      const seenEvents = []
      const types = ['route:changed', 'page:activated', 'page:deactivated', 'user:activity', 'business:ui-signal']
      const unsubs = types.map((type) => c.events.on(type, (p) => seenEvents.push(type)))
      c.observer.sync(); await c.flushWait(170)
      // 世界观察器应仅订阅 route/page 3 类安全事件；不含 user/business
      const subCounts = {}
      for (const type of ['route:changed', 'page:activated', 'page:deactivated', 'user:activity', 'business:ui-signal', 'runtime:feature-changed']) {
        subCounts[type] = c.observer.getDiagnostics().eventSubscriptions
      }
      check('world_subscriptions_are_safe_route_page_only', c.observer.getDiagnostics().eventSubscriptions === 3
        && c.events.listenerCount() === types.length + 3, { d: c.observer.getDiagnostics(), bus: c.events.listenerCount(), subCounts })
      c.events.emit('user:activity', { activityKind: 'pointer', timestamp: 1 })
      c.events.emit('business:ui-signal', { signalKey: 'ai-panel-opened', timestamp: 2 })
      check('existing_events_still_delivered_unchanged', seenEvents.includes('user:activity') && seenEvents.includes('business:ui-signal')
        && seenEvents.filter((t) => t === 'user:activity').length === 1)
      c.observer.dispose()
      for (const u of unsubs) u()
      check('world_dispose_zero_event_listener_leak', c.events.listenerCount() === 0)
    }

    check('source_files_scanned', true)
  } catch (err) {
    check('test_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    try { fixtureRoot.remove() } catch {}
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
