(async () => {
  const checks = []
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail })
  const json = (value) => JSON.stringify(value)
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

  const cleanups = []
  let fixtureRoot = null

  try {
    const { PET_FEATURE_KEYS } = await import('/src/platform/events/types.ts')
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts')
    const moveMod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts')
    const { ensurePetRuntimeHost, destroyPetRuntimeHost, getPetRuntimeHost } = await import('/src/living-pet/runtime/PetRuntimeHost.ts')
    const { createPetLayerAdapter } = await import('/src/living-pet/adapter/PetLayerAdapter.ts')
    const { registerPetLayerAdapter, getPetLayerAdapter } = await import('/src/living-pet/adapter/registry.ts')

    const PET_W = 176
    const PET_H = 182
    const EDGE_PAD = 10

    function makeSnapshot(opts = {}) {
      const now = opts.now ?? Date.now()
      const area = opts.area === undefined
        ? { x: 80, y: 40, width: 640, height: 480 }
        : opts.area
      const snapshot = {
        schemaVersion: 1,
        revision: opts.revision ?? 1,
        pageEpoch: opts.pageEpoch ?? 1,
        capturedAt: opts.capturedAt ?? now,
        viewport: { width: 1024, height: 768 },
        contentArea: area,
        contentScrollMoved: false,
        regions: [],
      }
      return snapshot
    }

    function makeSuggestion(now, target, opts = {}) {
      const capturedAt = opts.capturedAt ?? now
      const revision = opts.revision ?? 1
      const pageEpoch = opts.pageEpoch ?? 1
      const createdAt = opts.createdAt ?? now
      const expiresAt = opts.expiresAt ?? Math.min(createdAt + 2000, capturedAt + 3000)
      return {
        schemaVersion: 1,
        kind: 'single-target',
        target,
        sourcePageEpoch: pageEpoch,
        sourceRevision: revision,
        sourceCapturedAt: capturedAt,
        createdAt,
        expiresAt,
      }
    }

    function makeProviderHarness(opts = {}) {
      const now = opts.now ?? Date.now()
      const state = {
        snapshot: opts.snapshot === undefined ? makeSnapshot({ now }) : opts.snapshot,
        enabled: opts.enabled !== false,
        snapshotCalls: 0,
        takeCalls: 0,
        validateCalls: 0,
      }
      const provider = moveMod.createUIWorldMoveSuggestionProvider({
        getSnapshot: () => {
          state.snapshotCalls += 1
          return state.snapshot
        },
        isSourceEnabled: () => state.enabled,
        maxSnapshotAgeMs: opts.maxAge ?? 3000,
        suggestionTtlMs: opts.ttl ?? 2000,
        random: opts.random ?? (() => 0),
      })
      return { state, provider }
    }

    function registerTrackedMove(provider) {
      const reg = moveMod.registerUIWorldMoveSuggestionProvider(provider)
      if (reg.ok) cleanups.push(() => reg.unregister())
      return reg
    }

    function registerTrackedConsent(provider) {
      const reg = moveMod.registerUIWorldFeatureConsentProvider(provider)
      if (reg.ok) cleanups.push(() => reg.unregister())
      return reg
    }

    // ===================== 1. FeatureFlags v1 / uiWorldMove =====================
    {
      const mem = new Map()
      const storage = {
        getItem: (key) => (mem.has(key) ? mem.get(key) : null),
        setItem: (key, value) => { mem.set(key, value) },
      }
      const defaults = new PetFeatureFlags({ storage })
      check('ff_keys_include_uiWorldMove_v1',
        PET_FEATURE_KEYS.join(',') === 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness,attention'
        && defaults.getFlag('uiWorldGeometry') === false
        && defaults.getFlag('uiWorldMove') === false,
        { keys: PET_FEATURE_KEYS, flags: defaults.getState() })
      check('ff_defaults_both_world_flags_false',
        json(defaults.getState()) === json({
          version: 1,
          flags: { activity: false, businessEvents: false, behaviorPolicy: false, businessReminders: false, uiWorldGeometry: false, uiWorldMove: false, visualPlayfulness: false, attention: false },
        }), defaults.getState())

      const oldV1 = new PetFeatureFlags({
        storage: new (class {
          constructor() { this.value = JSON.stringify({ version: 1, flags: { activity: true, businessEvents: true, behaviorPolicy: false, uiWorldGeometry: true } }) }
          getItem() { return this.value }
          setItem(_k, v) { this.value = v }
        })(),
      })
      check('ff_old_v1_missing_move_defaults_false_preserves_old',
        oldV1.getFlag('activity') === true
        && oldV1.getFlag('businessEvents') === true
        && oldV1.getFlag('uiWorldGeometry') === true
        && oldV1.getFlag('uiWorldMove') === false
        && oldV1.getFlag('behaviorPolicy') === false,
        oldV1.getState())

      const corruptVersion = new PetFeatureFlags({
        storage: { getItem: () => JSON.stringify({ version: 2, flags: { uiWorldGeometry: true, uiWorldMove: true } }), setItem: () => {} },
      })
      const corruptJson = new PetFeatureFlags({
        storage: { getItem: () => '{bad json', setItem: () => {} },
      })
      check('ff_corrupt_or_version_mismatch_all_off',
        corruptVersion.getFlag('uiWorldMove') === false && corruptVersion.getFlag('uiWorldGeometry') === false
        && corruptJson.getFlag('uiWorldMove') === false && corruptJson.getFlag('uiWorldGeometry') === false,
        { corruptVersion: corruptVersion.getState(), corruptJson: corruptJson.getState() })

      const strictBool = new PetFeatureFlags({
        storage: { getItem: () => JSON.stringify({ version: 1, flags: { uiWorldMove: 'true', uiWorldGeometry: 1, activity: 'true' } }), setItem: () => {} },
      })
      check('ff_uiWorldMove_strict_boolean',
        strictBool.getFlag('uiWorldMove') === false && strictBool.getFlag('uiWorldGeometry') === false && strictBool.getFlag('activity') === false,
        strictBool.getState())

      defaults.setFlag('uiWorldMove', true)
      const persistedAfterMove = JSON.parse(mem.get(PET_FEATURE_STORAGE_KEY))
      check('ff_uiWorldMove_independent_persist_v1',
        persistedAfterMove.version === 1
        && persistedAfterMove.flags.uiWorldMove === true
        && persistedAfterMove.flags.uiWorldGeometry === false
        && persistedAfterMove.flags.activity === false,
        persistedAfterMove)
      defaults.setFlag('uiWorldGeometry', true)
      defaults.setFlag('uiWorldMove', false)
      const persistedAfterToggle = JSON.parse(mem.get(PET_FEATURE_STORAGE_KEY))
      check('ff_two_switches_toggle_independently',
        persistedAfterToggle.version === 1
        && persistedAfterToggle.flags.uiWorldMove === false
        && persistedAfterToggle.flags.uiWorldGeometry === true,
        persistedAfterToggle)
    }

    // ===================== 2. Provider 生成与校验语义 =====================
    {
      const now = Date.now()
      const h = makeProviderHarness({ now, enabled: false })
      const suggestionDisabled = h.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const disabledCheck = h.provider.validateSuggestion(makeSuggestion(now, { x: 100, y: 100 }), {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('provider_source_disabled_no_snapshot_read',
        suggestionDisabled === null
        && disabledCheck.ok === false && disabledCheck.reason === 'feature-disabled'
        && h.state.snapshotCalls === 0,
        { suggestionDisabled, disabledCheck, snapshotCalls: h.state.snapshotCalls })
    }

    {
      const now = Date.now()
      const h0 = makeProviderHarness({ now, random: () => 0 })
      const sMin = h0.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const h1 = makeProviderHarness({ now, random: () => 1 })
      const sMax = h1.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const area = { x: 80, y: 40, width: 640, height: 480 }
      const inside = (s) => s && s.target.x >= area.x + 10 && s.target.x + PET_W <= area.x + area.width - 10
        && s.target.y >= area.y + 10 && s.target.y + PET_H <= area.y + area.height - 10
      check('provider_take_respects_contentarea_quantize_padding',
        sMin && sMax && inside(sMin) && inside(sMax)
        && sMin.target.x === area.x + 10 && sMin.target.y === area.y + 10
        && sMax.target.x === area.x + area.width - PET_W - 10 && sMax.target.y === area.y + area.height - PET_H - 10
        && Object.isFrozen(sMin) && Object.isFrozen(sMin.target)
        && sMin.sourcePageEpoch === 1 && sMin.sourceRevision === 1,
        { sMin, sMax })
    }

    {
      const now = Date.now()
      const small = makeProviderHarness({ now, snapshot: makeSnapshot({ now, area: { x: 80, y: 40, width: 190, height: 300 } }) })
      const nullSnap = makeProviderHarness({ now, snapshot: null })
      const stale = makeProviderHarness({ now, snapshot: makeSnapshot({ now, capturedAt: now - 3001 }) })
      check('provider_take_rejects_small_null_or_stale_snapshot',
        small.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 }) === null
        && nullSnap.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 }) === null
        && stale.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 }) === null,
        { small: small.state.snapshotCalls, nullSnap: nullSnap.state.snapshotCalls, stale: stale.state.snapshotCalls })
    }

    {
      const now = Date.now()
      const capturedAt = now - 1500
      const h = makeProviderHarness({ now, snapshot: makeSnapshot({ now, capturedAt }), maxAge: 3000, ttl: 2000 })
      const suggestion = h.provider.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      check('provider_ttl_not_exceed_snapshot_validity',
        suggestion && suggestion.sourceCapturedAt === capturedAt
        && suggestion.expiresAt === capturedAt + 3000
        && suggestion.expiresAt < now + 2000
        && suggestion.expiresAt <= suggestion.sourceCapturedAt + 3000,
        suggestion)
      const overlong = makeSuggestion(now, { x: 100, y: 100 }, { capturedAt: now, expiresAt: now + 3001 })
      const overlongVal = h.provider.validateSuggestion(overlong, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('provider_validate_rejects_ttl_beyond_snapshot_validity',
        overlongVal.ok === false && overlongVal.reason === 'suggestion-expired', overlongVal)
    }

    {
      const now = Date.now()
      const h = makeProviderHarness({ now, snapshot: makeSnapshot({ now, pageEpoch: 2, revision: 2 }) })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { pageEpoch: 1, revision: 1, capturedAt: now })
      const result = h.provider.validateSuggestion(suggestion, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      const activeResult = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      check('provider_validate_page_epoch_change_cancels',
        result.ok === false && result.reason === 'page-epoch-changed'
        && activeResult.ok === false && activeResult.reason === 'page-epoch-changed',
        { result, activeResult })
    }

    {
      const now = Date.now()
      const h = makeProviderHarness({ now, snapshot: makeSnapshot({ now, revision: 2, pageEpoch: 1 }) })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { pageEpoch: 1, revision: 1, capturedAt: now })
      const r1 = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      const r2 = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 2,
      })
      check('provider_validate_revision_change_valid_target_continues',
        r1.ok === true && r1.revision === 2 && r1.revalidated === true
        && r2.ok === true && r2.revision === 2 && r2.revalidated === false,
        { r1, r2 })
    }

    {
      const now = Date.now()
      const h = makeProviderHarness({
        now,
        snapshot: makeSnapshot({ now, revision: 2, pageEpoch: 1, area: { x: 400, y: 300, width: 300, height: 200 } }),
      })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { pageEpoch: 1, revision: 1, capturedAt: now })
      const result = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      check('provider_validate_revision_change_contentarea_invalid_cancels',
        result.ok === false && result.reason === 'target-outside-content-area', result)
    }

    {
      const now = Date.now()
      const h = makeProviderHarness({ now, snapshot: makeSnapshot({ now, capturedAt: now - 3001, revision: 1 }) })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { capturedAt: now, revision: 1, expiresAt: now + 2000 })
      const staleMove = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      check('provider_validate_stale_capturedat_rejected_all_modes',
        staleMove.ok === false && staleMove.reason === 'snapshot-stale', staleMove)
    }

    {
      const now = Date.now()
      const h = makeProviderHarness({ now })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { createdAt: now, expiresAt: now + 100 })
      const expired = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now: now + 101, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      const beforeCreate = h.provider.validateSuggestion(suggestion, {
        mode: 'start', now: now - 1, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('provider_validate_expired_suggestion_rejected',
        expired.ok === false && expired.reason === 'suggestion-expired'
        && beforeCreate.ok === false,
        { expired, beforeCreate })
    }

    {
      const now = Date.now()
      const nullH = makeProviderHarness({ now, snapshot: null })
      const suggestion = makeSuggestion(now, { x: 100, y: 100 }, { capturedAt: now })
      const unavailable = nullH.provider.validateSuggestion(suggestion, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      const h = makeProviderHarness({ now })
      const invalidMode = h.provider.validateSuggestion(suggestion, {
        mode: 'bad', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      const missingAccepted = h.provider.validateSuggestion(suggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      const invalidShape = h.provider.validateSuggestion({ ...suggestion, kind: 'bad' }, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('provider_validate_unavailable_and_invalid_requests',
        unavailable.ok === false && unavailable.reason === 'snapshot-unavailable'
        && invalidMode.ok === false && invalidMode.reason === 'invalid-request'
        && missingAccepted.ok === false && missingAccepted.reason === 'invalid-request'
        && invalidShape.ok === false && invalidShape.reason === 'invalid-suggestion',
        { unavailable, invalidMode, missingAccepted, invalidShape })
    }

    {
      const now = Date.now()
      const area = { x: 80, y: 40, width: 640, height: 480 }
      const h = makeProviderHarness({ now, snapshot: makeSnapshot({ now, area }) })
      const atNine = makeSuggestion(now, { x: area.x + 9, y: area.y + 10 }, { capturedAt: now })
      const atTen = makeSuggestion(now, { x: area.x + 10, y: area.y + 10 }, { capturedAt: now })
      const r9 = h.provider.validateSuggestion(atNine, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      const r10 = h.provider.validateSuggestion(atTen, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('provider_validate_effective_quantize_padding_boundary',
        r9.ok === false && r9.reason === 'target-outside-content-area' && r10.ok === true,
        { r9, r10 })
    }

    // ===================== 3. Registry / Consumer / Consent =====================
    {
      const now = Date.now()
      const fakeSuggestion = makeSuggestion(now, { x: 120, y: 120 }, { capturedAt: now })
      let calls = 0
      const providerA = {
        takeSuggestion: () => { calls += 1; return fakeSuggestion },
        validateSuggestion: () => { calls += 1; return { ok: true, revision: 1, pageEpoch: 1, capturedAt: now, revalidated: false } },
      }
      const regA = registerTrackedMove(providerA)
      const invalidReg1 = moveMod.registerUIWorldMoveSuggestionProvider(null)
      const invalidReg2 = moveMod.registerUIWorldMoveSuggestionProvider({ takeSuggestion: 'bad' })
      const consumer = moveMod.createUIWorldMoveConsumer()
      const got = consumer.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      check('registry_invalid_provider_no_override',
        regA.ok === true && invalidReg1.ok === false && invalidReg1.reason === 'invalid-provider'
        && invalidReg2.ok === false && got === fakeSuggestion && calls >= 1,
        { regA, invalidReg1, invalidReg2, got })

      const providerB = {
        takeSuggestion: () => ({ ...fakeSuggestion, target: { x: 140, y: 140 } }),
        validateSuggestion: () => ({ ok: true, revision: 2, pageEpoch: 1, capturedAt: now, revalidated: true }),
      }
      const regB = registerTrackedMove(providerB)
      regA.unregister()
      const gotAfterOldUnreg = consumer.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const valB = consumer.validateSuggestion(fakeSuggestion, {
        mode: 'move', now, petWidth: PET_W, petHeight: PET_H, padding: 0, acceptedRevision: 1,
      })
      check('registry_identity_generation_stale_unregister_noop',
        regB.ok === true && gotAfterOldUnreg && gotAfterOldUnreg.target.x === 140
        && valB.ok === true && valB.revision === 2,
        { gotAfterOldUnreg, valB })
      regB.unregister()
      const noneTake = consumer.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const noneValidate = consumer.validateSuggestion(fakeSuggestion, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('consumer_no_provider_safe',
        noneTake === null && noneValidate.ok === false && noneValidate.reason === 'no-provider',
        { noneTake, noneValidate })

      const throwingProvider = {
        takeSuggestion: () => { throw new Error('take boom') },
        validateSuggestion: () => { throw new Error('validate boom') },
      }
      registerTrackedMove(throwingProvider)
      const throwTake = consumer.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const throwValidate = consumer.validateSuggestion(fakeSuggestion, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('consumer_provider_exception_isolated',
        throwTake === null && throwValidate.ok === false && throwValidate.reason === 'provider-error',
        { throwTake, throwValidate })
      cleanups.pop()?.()

      let spyCalls = 0
      const spyProvider = {
        takeSuggestion: () => { spyCalls += 1; return fakeSuggestion },
        validateSuggestion: () => { spyCalls += 1; return { ok: true, revision: 1, pageEpoch: 1, capturedAt: now, revalidated: false } },
      }
      registerTrackedMove(spyProvider)
      const disposable = moveMod.createUIWorldMoveConsumer()
      disposable.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const callsBeforeDispose = spyCalls
      disposable.dispose()
      const afterDisposeTake = disposable.takeSuggestion({ now, petWidth: PET_W, petHeight: PET_H, padding: 0 })
      const afterDisposeVal = disposable.validateSuggestion(fakeSuggestion, {
        mode: 'start', now, petWidth: PET_W, petHeight: PET_H, padding: 0,
      })
      check('consumer_dispose_stops_provider_calls',
        callsBeforeDispose === 1 && spyCalls === 1 && afterDisposeTake === null
        && afterDisposeVal.ok === false && afterDisposeVal.reason === 'no-provider',
        { callsBeforeDispose, spyCalls, afterDisposeTake, afterDisposeVal })
      cleanups.pop()?.()
    }

    {
      let state = { geometryEnabled: false, moveEnabled: false }
      const listeners = new Set()
      const consentA = {
        getState: () => state,
        getGeometryEnabled: () => state.geometryEnabled,
        setGeometryEnabled: (v) => { const changed = state.geometryEnabled !== (v === true); state = { ...state, geometryEnabled: v === true }; if (changed) listeners.forEach((fn) => fn(state)); return changed },
        getMoveEnabled: () => state.moveEnabled,
        setMoveEnabled: (v) => { const changed = state.moveEnabled !== (v === true); state = { ...state, moveEnabled: v === true }; if (changed) listeners.forEach((fn) => fn(state)); return changed },
        subscribe: (fn) => { listeners.add(fn); return () => listeners.delete(fn) },
      }
      const regInvalid = moveMod.registerUIWorldFeatureConsentProvider({ getState: 'bad' })
      const regA = registerTrackedConsent(consentA)
      const consumer = moveMod.createUIWorldFeatureConsentConsumer()
      const seen = []
      const unsub = consumer.subscribe((s) => seen.push({ ...s }))
      const setG = consumer.setGeometryEnabled(true)
      const stateAfterG = consumer.getState()
      const setM = consumer.setMoveEnabled(true)
      const stateAfterM = consumer.getState()
      check('consent_consumer_independent_controls_and_subscription',
        regInvalid.ok === false && regA.ok === true
        && setG === true && stateAfterG.geometryEnabled === true && stateAfterG.moveEnabled === false
        && setM === true && stateAfterM.geometryEnabled === true && stateAfterM.moveEnabled === true
        && seen.length >= 2,
        { setG, setM, stateAfterG, stateAfterM, seen })
      unsub()
      consumer.dispose()
      const afterDisposeState = consumer.getState()
      check('consent_consumer_dispose_safe',
        afterDisposeState.geometryEnabled === false && afterDisposeState.moveEnabled === false
        && consumer.isAvailable() === false && consumer.setMoveEnabled(true) === false,
        afterDisposeState)
      regA.unregister()
      cleanups.pop()
    }

    {
      let state = { geometryEnabled: true, moveEnabled: false }
      let calls = 0
      const consentA = {
        getState: () => state,
        getGeometryEnabled: () => state.geometryEnabled,
        setGeometryEnabled: (v) => { state = { ...state, geometryEnabled: v === true }; return true },
        getMoveEnabled: () => state.moveEnabled,
        setMoveEnabled: (v) => { state = { ...state, moveEnabled: v === true }; return true },
        subscribe: () => () => {},
      }
      const regA = registerTrackedConsent(consentA)
      const consentB = {
        getState: () => ({ geometryEnabled: false, moveEnabled: true }),
        getGeometryEnabled: () => false,
        setGeometryEnabled: () => false,
        getMoveEnabled: () => true,
        setMoveEnabled: () => false,
        subscribe: () => () => {},
      }
      const regB = registerTrackedConsent(consentB)
      const consumer = moveMod.createUIWorldFeatureConsentConsumer()
      regA.unregister()
      const gotB = consumer.getState()
      check('consent_registry_identity_generation_stale_unregister_noop',
        regA.ok === true && regB.ok === true && gotB.geometryEnabled === false && gotB.moveEnabled === true, gotB)
      regB.unregister()
      check('consent_registry_unregister_disables_consumer',
        consumer.isAvailable() === false && consumer.getState().moveEnabled === false, consumer.getState())
      consumer.dispose()

      const throwingConsent = {
        getState: () => { calls += 1; throw new Error('state boom') },
        getGeometryEnabled: () => { throw new Error('geo boom') },
        setGeometryEnabled: () => { throw new Error('set geo boom') },
        getMoveEnabled: () => { throw new Error('move boom') },
        setMoveEnabled: () => { throw new Error('set move boom') },
        subscribe: () => { throw new Error('sub boom') },
      }
      registerTrackedConsent(throwingConsent)
      const safeConsumer = moveMod.createUIWorldFeatureConsentConsumer()
      let unsubscribeSafe = null
      let threw = false
      try {
        unsubscribeSafe = safeConsumer.subscribe(() => {})
        check('consent_provider_exception_isolated',
          safeConsumer.getState().geometryEnabled === false
          && safeConsumer.setGeometryEnabled(true) === false
          && safeConsumer.setMoveEnabled(true) === false
          && typeof unsubscribeSafe === 'function' && calls >= 1,
          { state: safeConsumer.getState(), calls })
      } catch {
        threw = true
        check('consent_provider_exception_isolated', false, 'threw')
      }
      if (!threw && typeof unsubscribeSafe === 'function') unsubscribeSafe()
      safeConsumer.dispose()
      cleanups.pop()?.()
    }

    // ===================== 4. 真实 Host / Provider / Consent 集成 =====================
    {
      const savedFlags = localStorage.getItem(PET_FEATURE_STORAGE_KEY)
      const hooks = new Set()
      const fakeRouter = {
        currentRoute: { value: { name: null, path: '/', matched: [{ path: '/' }] } },
        afterEach(cb) { hooks.add(cb); return () => hooks.delete(cb) },
      }
      fixtureRoot = document.createElement('div')
      fixtureRoot.id = 'stage9_2_core_fixture'
      fixtureRoot.style.cssText = 'position:fixed;left:0;top:0;width:800px;height:600px;z-index:99998;background:#fff;'
      fixtureRoot.innerHTML = `
        <div class="d-shell" style="width:800px;height:600px;display:flex;flex-direction:column;position:relative;overflow:hidden;">
          <div class="main" data-living-pet-world-id="layout-main-content" data-living-pet-role="container"
            style="position:relative;width:800px;height:600px;flex:1;min-height:0;overflow:auto;">
            <div data-living-pet-world-id="safe-card" data-living-pet-role="card"
              style="position:absolute;left:16px;top:16px;width:96px;height:96px;">SAFE</div>
          </div>
        </div>`
      document.body.appendChild(fixtureRoot)
      localStorage.removeItem(PET_FEATURE_STORAGE_KEY)
      let host = null
      let adapter = null
      try {
        host = ensurePetRuntimeHost(fakeRouter)
        const consentConsumer = moveMod.createUIWorldFeatureConsentConsumer()
        const providerConsumer = moveMod.createUIWorldMoveConsumer()
        const featureListenersBefore = host.features.listenerCount()
        const unsubscribeConsent = consentConsumer.subscribe(() => {})
        const featureListenersSubscribed = host.features.listenerCount()
        unsubscribeConsent()
        const featureListenersAfterUnsub = host.features.listenerCount()
        check('host_registers_provider_and_consent',
          consentConsumer.isAvailable() === true
          && consentConsumer.getState().geometryEnabled === false
          && consentConsumer.getState().moveEnabled === false
          && host.features.getFlag('uiWorldGeometry') === false
          && host.features.getFlag('uiWorldMove') === false
          && featureListenersBefore >= 1
          && featureListenersSubscribed === featureListenersBefore + 1
          && featureListenersAfterUnsub === featureListenersBefore,
          { consent: consentConsumer.getState(), featureListenersBefore, featureListenersSubscribed, featureListenersAfterUnsub })

        adapter = createPetLayerAdapter({
          getSnapshot: () => ({ mounted: true, hostVisible: true, enabled: true, pageVisible: true }),
        })
        registerPetLayerAdapter(adapter)
        host.runtime.start()
        await sleep(60)
        consentConsumer.setGeometryEnabled(true)
        consentConsumer.setMoveEnabled(true)
        await sleep(220)
        const snap = host.world.getSnapshot()
        const flagsState = host.features.getState().flags
        const suggestion = providerConsumer.takeSuggestion({ now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })
        const target = suggestion && suggestion.target
        check('host_real_snapshot_to_provider_consumer',
          snap !== null && snap.contentArea !== null
          && flagsState.uiWorldGeometry === true && flagsState.uiWorldMove === true
          && consentConsumer.getState().geometryEnabled === true
          && consentConsumer.getState().moveEnabled === true
          && suggestion !== null
          && target.x >= snap.contentArea.x + 10
          && target.x + PET_W <= snap.contentArea.x + snap.contentArea.width - 10
          && target.y >= snap.contentArea.y + 10
          && target.y + PET_H <= snap.contentArea.y + snap.contentArea.height - 10,
          { snap, flagsState, suggestion, consent: consentConsumer.getState() })

        const validation = suggestion
          ? providerConsumer.validateSuggestion(suggestion, {
              mode: 'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
            })
          : null
        check('host_real_provider_validation_ok', validation && validation.ok === true, validation)

        consentConsumer.setMoveEnabled(false)
        const moveOffFlags = host.features.getState().flags
        const takeAfterMoveOff = providerConsumer.takeSuggestion({ now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })
        const validateAfterMoveOff = suggestion
          ? providerConsumer.validateSuggestion(suggestion, {
              mode: 'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
            })
          : null
        check('host_move_off_blocks_suggestion_without_disabling_geometry',
          moveOffFlags.uiWorldMove === false && moveOffFlags.uiWorldGeometry === true
          && takeAfterMoveOff === null
          && validateAfterMoveOff && validateAfterMoveOff.ok === false && validateAfterMoveOff.reason === 'feature-disabled'
          && host.world.getDiagnostics().active === true
          && host.world.getSnapshot() !== null,
          { moveOffFlags, takeAfterMoveOff, validateAfterMoveOff, diag: host.world.getDiagnostics() })

        consentConsumer.setGeometryEnabled(false)
        await sleep(30)
        const diagOff = host.world.getDiagnostics()
        const snapshotOff = host.world.getSnapshot()
        const validateGeoOff = suggestion
          ? providerConsumer.validateSuggestion(suggestion, {
              mode: 'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
            })
          : null
        check('host_geometry_off_stops_observer_and_cleans_resources',
          diagOff.active === false && diagOff.eventSubscriptions === 0
          && diagOff.resizeObserverActive === false && diagOff.intersectionObserverActive === false
          && diagOff.scrollListenerCount === 0 && diagOff.resizeListenerActive === false
          && diagOff.visibilityListenerActive === false && diagOff.hasSnapshot === false
          && snapshotOff === null
          && validateGeoOff && validateGeoOff.ok === false && validateGeoOff.reason === 'feature-disabled',
          { diagOff, snapshotOff, validateGeoOff })

        consentConsumer.dispose()
        providerConsumer.dispose()
        destroyPetRuntimeHost(host)
        const featureListenersAfterDestroy = host.features.listenerCount()
        host = null
        const freshProvider = moveMod.createUIWorldMoveConsumer()
        const afterDestroyTake = freshProvider.takeSuggestion({ now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD })
        const afterDestroyVal = suggestion
          ? freshProvider.validateSuggestion(suggestion, {
              mode: 'start', now: Date.now(), petWidth: PET_W, petHeight: PET_H, padding: EDGE_PAD,
            })
          : { ok: false, reason: 'no-provider' }
        const freshConsent = moveMod.createUIWorldFeatureConsentConsumer()
        check('host_destroy_unregisters_provider_and_consent',
          afterDestroyTake === null && afterDestroyVal.ok === false && afterDestroyVal.reason === 'no-provider'
          && freshConsent.isAvailable() === false
          && featureListenersAfterDestroy === 0
          && getPetRuntimeHost() === null,
          { afterDestroyTake, afterDestroyVal, available: freshConsent.isAvailable(), featureListenersAfterDestroy })
        freshProvider.dispose()
        freshConsent.dispose()
      } finally {
        if (host) destroyPetRuntimeHost(host)
        if (adapter) {
          try { adapter.dispose() } catch {}
          if (getPetLayerAdapter() === adapter) {
            try { getPetLayerAdapter()?.dispose() } catch {}
          }
        }
        for (const hook of hooks) { try { hook() } catch {} }
        fixtureRoot.remove()
        fixtureRoot = null
        if (savedFlags === null) localStorage.removeItem(PET_FEATURE_STORAGE_KEY)
        else localStorage.setItem(PET_FEATURE_STORAGE_KEY, savedFlags)
      }
    }
  } catch (err) {
    check('stage9_2_core_test_script_exception', false, String(err && (err.stack || err.message) || err))
  } finally {
    while (cleanups.length) {
      try { cleanups.pop()() } catch {}
    }
    try { if (fixtureRoot) fixtureRoot.remove() } catch {}
  }

  return {
    ok: checks.every((c) => c.ok),
    total: checks.length,
    failed: checks.filter((c) => !c.ok).length,
    checks,
  }
})()
