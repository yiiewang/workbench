(async () => {
  const checks = [];
  const check = (name, ok, detail) => checks.push({ name, ok: !!ok, detail });
  const json = (v) => JSON.stringify(v);
  try {
    const { PetEventBus } = await import('/src/platform/events/bus.ts');
    const { PET_FEATURE_KEYS } = await import('/src/platform/events/types.ts');
    const { PetFeatureFlags, PET_FEATURE_STORAGE_KEY } = await import('/src/living-pet/runtime/FeatureFlags.ts');
    const {
      normalizeBehaviorEvent,
      deriveBehaviorCandidate,
      isBehaviorCandidateAuthorized,
      evaluateBehaviorProposal,
      canConsumeBehaviorProposal,
      isBehaviorProposalExpired,
      createInitialBehaviorCooldownState,
      toIdleMsBucket,
      toStatusClass,
    } = await import('/src/living-pet/behavior/PetBehaviorPolicy.ts');
    const proposalMod = await import('/src/living-pet/behavior/PetBehaviorProposal.ts');
    const {
      PetBehaviorCoordinator,
      registerPetBehaviorProposalProvider,
      takePetBehaviorProposal,
      PET_BEHAVIOR_CONTEXT_TTL_MS,
    } = await import('/src/living-pet/behavior/PetBehaviorCoordinator.ts');
    const { PetIntentExecutor } = await import('/src/pet2d/ai/PetIntentExecutor.ts');
    const { isAllowedPetIntentAction } = await import('/src/pet2d/ai/PetIntent.ts');
    const { choosePetLocalDecision, PET_LOCAL_RULE_THRESHOLDS } = await import('/src/pet2d/ai/PetLocalRules.ts');
    const { DEFAULT_PET_AI_CONFIG } = await import('/src/pet2d/ai/PetAIController.ts');
    const { DEFAULT_PET_BEHAVIOR_CONFIG, normalizePetBehaviorConfig } = proposalMod;

    class FakeStorage {
      constructor(initial = {}) { this.data = new Map(Object.entries(initial)); this.failGet = false; this.failSet = false; }
      getItem(k) { if (this.failGet) throw new Error('get failed'); return this.data.has(k) ? this.data.get(k) : null; }
      setItem(k, v) { if (this.failSet) throw new Error('set failed'); this.data.set(k, String(v)); }
    }
    const makeRoute = (path, name = null) => ({ routeName: name, routePath: path });
    const validSnapshot = (overrides = {}) => ({
      enabled: true,
      hostVisible: true,
      documentHidden: false,
      roam: true,
      reducedMotion: false,
      menuOpen: false,
      dragging: false,
      busy: false,
      state: 'idle',
      hasTarget: false,
      now: 0,
      ...overrides,
    });
    const userReturned = (timestamp = 0, activityKind = 'pointer', idleMs = 60000) => ({
      activityKind, idleMs, timestamp,
    });
    const uiSignal = (signalKey = 'ai-panel-opened', timestamp = 0) => ({ signalKey, timestamp });
    const routeChanged = (fromRoutePath, routePath, timestamp = 0) => ({
      fromRouteName: null, fromRoutePath, routeName: null, routePath, timestamp,
    });
    const pagePayload = (pageId, routePath, timestamp = 0) => ({
      pageId, routeName: null, routePath, timestamp,
    });
    const startedPayload = (requestId, timestamp = 0) => ({
      requestId, actionKey: 'job.run', method: 'POST', routeTemplate: '/api/jobs/:id/run', timestamp,
    });
    const succeededPayload = (requestId, timestamp = 0, status = 200, durationMs = 25) => ({
      requestId, actionKey: 'job.run', status, durationMs, timestamp,
    });
    const failedPayload = (requestId, timestamp = 0, status = 500, errorCategory = 'server', durationMs = 30) => ({
      requestId, actionKey: 'job.run', status, durationMs, errorCategory, timestamp,
    });

    const buildCoordinator = (opts = {}) => {
      const events = new PetEventBus();
      const storage = new FakeStorage();
      const flags = new PetFeatureFlags({ storage });
      for (const key of opts.flags || []) flags.setFlag(key, true);
      const clock = { now: opts.now ?? 0 };
      const state = { runtime: opts.runtime ?? 'running', route: makeRoute(opts.routePath ?? '/file') };
      const coordinator = new PetBehaviorCoordinator({
        events,
        flags,
        getRoute: () => state.route,
        getRuntimeState: () => state.runtime,
        now: () => clock.now,
        config: opts.config,
      });
      return { events, storage, flags, clock, state, coordinator };
    };

    // ================= 1. 配置与类型基础 =================
    {
      check('behavior_policy_config_defaults', DEFAULT_PET_BEHAVIOR_CONFIG.pendingTtlMs === 15000
        && DEFAULT_PET_BEHAVIOR_CONFIG.globalCooldownMs === 20000
        && DEFAULT_PET_BEHAVIOR_CONFIG.sameActionCooldownMs === 120000
        && DEFAULT_PET_BEHAVIOR_CONFIG.lookCooldownMs === 60000
        && DEFAULT_PET_BEHAVIOR_CONFIG.maxProposalsPer10Min === 3
        && DEFAULT_PET_BEHAVIOR_CONFIG.proposalFrequencyWindowMs === 600000
        && DEFAULT_PET_BEHAVIOR_CONFIG.lookDurationMs === 1600
        && DEFAULT_PET_BEHAVIOR_CONFIG.sequenceLookBiasMs === 1200
        && DEFAULT_PET_BEHAVIOR_CONFIG.sequenceActionBiasMs === 2000, DEFAULT_PET_BEHAVIOR_CONFIG);
      check('behavior_policy_actions_only_look', proposalMod.PET_BEHAVIOR_ACTIONS.join(',') === 'look', proposalMod.PET_BEHAVIOR_ACTIONS);
      const normalizedCfg = normalizePetBehaviorConfig({ pendingTtlMs: -5, globalCooldownMs: NaN, sameActionCooldownMs: 1000, maxProposalsPer10Min: 0, lookCooldownMs: Infinity });
      check('behavior_policy_config_normalize_fallback', normalizedCfg.pendingTtlMs === 15000 && normalizedCfg.globalCooldownMs === 20000
        && normalizedCfg.sameActionCooldownMs === 1000 && normalizedCfg.maxProposalsPer10Min === 3 && normalizedCfg.lookCooldownMs === 60000, normalizedCfg);
      check('behavior_policy_idle_buckets', toIdleMsBucket(0) === 'short' && toIdleMsBucket(59999) === 'short'
        && toIdleMsBucket(60000) === '1m' && toIdleMsBucket(299999) === '1m' && toIdleMsBucket(300000) === '5m'
        && toIdleMsBucket(1800000) === 'long' && toIdleMsBucket(-1) === 'none' && toIdleMsBucket(NaN) === 'none');
      check('behavior_policy_status_classes', toStatusClass(200) === '2xx' && toStatusClass(301) === '3xx'
        && toStatusClass(404) === '4xx' && toStatusClass(503) === '5xx' && toStatusClass(0) === 'none' && toStatusClass(199) === 'none');
    }

    // ================= 2. 事件归一化与候选判断 =================
    {
      const validEvents = [
        ['user:activity', { activityKind: 'pointer', timestamp: 1 }],
        ['user:idle', { idleMs: 60000, timestamp: 2 }],
        ['user:returned', userReturned(3)],
        ['business:ui-signal', uiSignal('ai-panel-opened', 4)],
        ['business:ui-signal', uiSignal('ai-jobs-changed', 5)],
        ['business:action-started', startedPayload('biz-1', 6)],
        ['business:action-succeeded', succeededPayload('biz-1', 7)],
        ['business:action-failed', failedPayload('biz-2', 8)],
        ['route:changed', routeChanged('/file', '/todo', 9)],
        ['page:activated', pagePayload('/todo', '/todo', 10)],
        ['page:deactivated', pagePayload('/file', '/file', 11)],
      ];
      let allNormalized = true;
      for (const [type, payload] of validEvents) {
        const ev = normalizeBehaviorEvent(type, payload);
        if (!ev) allNormalized = false;
      }
      const nonTargetNormalizedNull = ['runtime:started', 'runtime:paused', 'runtime:resumed', 'runtime:destroyed', 'runtime:feature-changed']
        .every((t) => normalizeBehaviorEvent(t, { timestamp: 1 }) === null);
      check('behavior_event_normalize_all_supported', allNormalized && nonTargetNormalizedNull);

      const candidateChecks = [
        ['user:activity', { activityKind: 'pointer', timestamp: 1 }, false],
        ['user:idle', { idleMs: 60000, timestamp: 2 }, false],
        ['user:returned', userReturned(3), true],
        ['business:ui-signal', uiSignal('ai-panel-opened', 4), true],
        ['business:ui-signal', uiSignal('ai-jobs-changed', 5), false],
        ['business:action-started', startedPayload('biz-1', 6), false],
        ['business:action-succeeded', succeededPayload('biz-1', 7), true],
        ['business:action-failed', failedPayload('biz-2', 8), false],
        ['route:changed', routeChanged('/file', '/todo', 9), false],
        ['page:activated', pagePayload('/todo', '/todo', 10), false],
        ['page:deactivated', pagePayload('/file', '/file', 11), false],
        ['runtime:started', { timestamp: 1 }, false],
        ['runtime:paused', { timestamp: 1 }, false],
        ['runtime:resumed', { timestamp: 1 }, false],
        ['runtime:destroyed', { timestamp: 1 }, false],
        ['runtime:feature-changed', { feature: 'behaviorPolicy', enabled: true, timestamp: 1 }, false],
      ];
      let candidateTableOk = true;
      for (const [type, payload, expected] of candidateChecks) {
        const candidate = deriveBehaviorCandidate(normalizeBehaviorEvent(type, payload));
        if ((candidate !== null) !== expected) candidateTableOk = false;
        if (candidate) {
          if (candidate.action !== 'look' || candidate.sourceEventType !== type
            || Object.keys(candidate).sort().join(',') !== 'action,eventTimestamp,reasonCode,source,sourceEventType') {
            candidateTableOk = false;
          }
        }
      }
      const returnedCandidate = deriveBehaviorCandidate(normalizeBehaviorEvent('user:returned', userReturned(3)));
      const uiCandidate = deriveBehaviorCandidate(normalizeBehaviorEvent('business:ui-signal', uiSignal('ai-panel-opened', 4)));
      check('behavior_candidates_only_expected_events', candidateTableOk
        && returnedCandidate.reasonCode === 'user-returned' && returnedCandidate.source === 'activity'
        && uiCandidate.reasonCode === 'ai-panel-opened' && uiCandidate.source === 'businessEvents'
        && returnedCandidate.action === 'look' && uiCandidate.action === 'look'
        && !candidateChecks.some(([type, payload, expected]) => type === 'business:action-succeeded' && expected && !('status' in payload && payload.status < 400)),
        { returnedCandidate, uiCandidate });

      const malformed = [
        ['user:activity', { activityKind: 'bad', timestamp: 1 }],
        ['user:activity', { activityKind: 'pointer', timestamp: -1 }],
        ['user:returned', { activityKind: 'pointer', idleMs: -1, timestamp: 1 }],
        ['user:returned', { activityKind: 'pointer', idleMs: 1, timestamp: '1' }],
        ['business:ui-signal', { signalKey: 'other', timestamp: 1 }],
        ['business:action-started', { requestId: 'bad-id', actionKey: 'job.run', method: 'POST', routeTemplate: '/api/jobs/:id/run', timestamp: 1 }],
        ['business:action-started', { requestId: 'biz-1', actionKey: 'other', method: 'POST', routeTemplate: '/api/jobs/:id/run', timestamp: 1 }],
        ['business:action-succeeded', { requestId: 'biz-1', actionKey: 'job.run', status: 999, durationMs: 1, timestamp: 1 }],
        ['business:action-failed', { requestId: 'biz-1', actionKey: 'job.run', status: 500, durationMs: 1, errorCategory: 'auth', timestamp: 1 }],
        ['route:changed', { fromRouteName: null, fromRoutePath: '', routeName: null, routePath: '/file', timestamp: 1 }],
        ['page:activated', { pageId: '', routeName: null, routePath: '/file', timestamp: 1 }],
        ['unknown:event', { timestamp: 1 }],
        ['user:returned', null],
        ['user:returned', []],
      ];
      let malformedOk = true;
      for (const [type, payload] of malformed) {
        if (normalizeBehaviorEvent(type, payload) !== null) malformedOk = false;
      }
      check('behavior_event_normalize_rejects_invalid_and_extra', malformedOk);

      // 额外敏感字段不被复制进归一化结果/候选：即使直接传对象也不泄漏哨兵
      const sentinelPayload = { ...userReturned(5), token: 'SENTINEL_TOKEN', body: 'SENTINEL_BODY', error: 'SENTINEL_ERROR' };
      const norm = normalizeBehaviorEvent('user:returned', sentinelPayload);
      const cand = deriveBehaviorCandidate(norm);
      check('behavior_event_normalize_no_sentinel_copy', !json(norm).includes('SENTINEL')
        && !json(cand).includes('SENTINEL') && Object.keys(norm).sort().join(',') === 'activityKind,idleMs,kind,timestamp',
        { norm, cand });

      check('behavior_candidate_source_authorization', !isBehaviorCandidateAuthorized(returnedCandidate, { activity: false, businessEvents: true, businessReminders: false })
        && isBehaviorCandidateAuthorized(returnedCandidate, { activity: true, businessEvents: false, businessReminders: false })
        && !isBehaviorCandidateAuthorized(uiCandidate, { activity: true, businessEvents: false, businessReminders: false })
        && isBehaviorCandidateAuthorized(uiCandidate, { activity: false, businessEvents: true, businessReminders: false })
        && !isBehaviorCandidateAuthorized(null, { activity: true, businessEvents: true, businessReminders: false }));
    }

    // ================= 3. 纯策略冷却/去重/pending/频率 =================
    {
      const returnedCandidate = deriveBehaviorCandidate(normalizeBehaviorEvent('user:returned', userReturned(0)));
      const uiCandidate = deriveBehaviorCandidate(normalizeBehaviorEvent('business:ui-signal', uiSignal('ai-panel-opened', 0)));
      const availBoth = { activity: true, businessEvents: true, businessReminders: false };
      const availActivity = { activity: true, businessEvents: false, businessReminders: false };
      const availBusiness = { activity: false, businessEvents: true, businessReminders: false };
      const initCooldown = createInitialBehaviorCooldownState();
      const cfg = DEFAULT_PET_BEHAVIOR_CONFIG;

      const first = evaluateBehaviorProposal({
        candidate: returnedCandidate, availability: availActivity, pending: null, cooldown: initCooldown,
        now: 0, nextProposalSequence: 1, config: cfg,
      });
      check('behavior_policy_first_accept_contract', first.accepted === true
        && first.proposal.proposalId === 'behavior-1' && first.proposal.action === 'look'
        && first.proposal.reasonCode === 'user-returned' && first.proposal.priority === 'event-suggestion'
        && first.proposal.durationMs === 1600 && first.proposal.interruptible === true
        && first.proposal.createdAt === 0 && first.proposal.expiresAt === 15000
        && first.proposal.sourceEventType === 'user:returned'
        && Object.keys(first.proposal).sort().join(',') === 'action,createdAt,durationMs,expiresAt,interruptible,priority,proposalId,reasonCode,sourceEventType',
        first);
      check('behavior_policy_first_accept_cooldown_state', first.cooldown.lastProposalAt === 0
        && first.cooldown.lastActionAt.look === 0 && first.cooldown.lastLookAt === 0
        && json(first.cooldown.recentProposalTimes) === json([0]) && first.nextProposalSequence === 2, first.cooldown);

      const pendingSame = evaluateBehaviorProposal({
        candidate: uiCandidate, availability: availBusiness, pending: first.proposal, cooldown: first.cooldown,
        now: 1000, nextProposalSequence: 2, config: cfg,
      });
      check('behavior_policy_pending_not_overwritten_same_priority', pendingSame.accepted === false
        && pendingSame.reason === 'pending-exists', pendingSame);

      const pendingExpired = evaluateBehaviorProposal({
        candidate: uiCandidate, availability: availBusiness, pending: first.proposal, cooldown: first.cooldown,
        now: 15000, nextProposalSequence: 2, config: cfg,
      });
      check('behavior_policy_expired_pending_then_global_cooldown', pendingExpired.accepted === false
        && pendingExpired.reason === 'global-cooldown', pendingExpired);

      const unauth = evaluateBehaviorProposal({
        candidate: uiCandidate, availability: availActivity, pending: null, cooldown: initCooldown,
        now: 0, nextProposalSequence: 1, config: cfg,
      });
      const noCand = evaluateBehaviorProposal({
        candidate: null, availability: availBoth, pending: null, cooldown: initCooldown,
        now: 0, nextProposalSequence: 1, config: cfg,
      });
      const badTime = evaluateBehaviorProposal({
        candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: initCooldown,
        now: -1, nextProposalSequence: 1, config: cfg,
      });
      check('behavior_policy_rejects_unauthorized_nocandidate_badtime', unauth.reason === 'unauthorized-source'
        && noCand.reason === 'no-candidate' && badTime.reason === 'invalid-time', { unauth, noCand, badTime });

      const globalCooldownState = { lastProposalAt: 1000, lastActionAt: {}, lastLookAt: null, lastBusinessReminderAt: null, recentProposalTimes: [] };
      const g1 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: globalCooldownState, now: 20999, nextProposalSequence: 1, config: cfg });
      const g2 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: globalCooldownState, now: 21000, nextProposalSequence: 1, config: cfg });
      check('behavior_policy_global_cooldown_boundary', g1.accepted === false && g1.reason === 'global-cooldown' && g2.accepted === true, { g1, g2 });

      const sameActionState = { lastProposalAt: null, lastActionAt: { look: 1000 }, lastLookAt: null, lastBusinessReminderAt: null, recentProposalTimes: [] };
      const s1 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: sameActionState, now: 120999, nextProposalSequence: 1, config: cfg });
      const s2 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: sameActionState, now: 121000, nextProposalSequence: 1, config: cfg });
      check('behavior_policy_same_action_cooldown_boundary', s1.accepted === false && s1.reason === 'same-action-cooldown' && s2.accepted === true, { s1, s2 });

      const lookCooldownState = { lastProposalAt: null, lastActionAt: {}, lastLookAt: 1000, lastBusinessReminderAt: null, recentProposalTimes: [] };
      const l1 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: lookCooldownState, now: 60999, nextProposalSequence: 1, config: cfg });
      const l2 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: lookCooldownState, now: 61000, nextProposalSequence: 1, config: cfg });
      check('behavior_policy_look_cooldown_boundary', l1.accepted === false && l1.reason === 'look-cooldown' && l2.accepted === true, { l1, l2 });

      const freqState = { lastProposalAt: null, lastActionAt: {}, lastLookAt: null, lastBusinessReminderAt: null, recentProposalTimes: [0, 1, 2] };
      const f1 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: freqState, now: 3, nextProposalSequence: 1, config: cfg });
      const f2 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: freqState, now: 600000, nextProposalSequence: 1, config: cfg });
      check('behavior_policy_frequency_limit_3_per_10min', f1.accepted === false && f1.reason === 'frequency-limit'
        && f2.accepted === true && f2.cooldown.recentProposalTimes.length === 3, { f1, f2 });

      // 默认完整配置：首次 t=0，之后在 20s/60s/120s 节点均应被同动作冷却拦截，120s 才可再次接受
      const afterFirstAt60 = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: first.cooldown, now: 60000, nextProposalSequence: 2, config: cfg });
      const afterFirstAt120 = evaluateBehaviorProposal({ candidate: uiCandidate, availability: availBoth, pending: null, cooldown: first.cooldown, now: 120000, nextProposalSequence: 2, config: cfg });
      check('behavior_policy_default_effective_look_delay_120s', afterFirstAt60.accepted === false
        && afterFirstAt60.reason === 'same-action-cooldown' && afterFirstAt120.accepted === true
        && afterFirstAt120.proposal.reasonCode === 'ai-panel-opened', { afterFirstAt60, afterFirstAt120 });

      const expireCheck = isBehaviorProposalExpired(first.proposal, 14999) === false
        && isBehaviorProposalExpired(first.proposal, 15000) === true;
      check('behavior_policy_pending_expiry_boundary', expireCheck);

      const configOverride = { ...cfg, lookDurationMs: 900 };
      const durResult = evaluateBehaviorProposal({ candidate: returnedCandidate, availability: availBoth, pending: null, cooldown: initCooldown, now: 0, nextProposalSequence: 1, config: configOverride });
      check('behavior_policy_custom_duration', durResult.accepted && durResult.proposal.durationMs === 900, durResult);
    }

    // ================= 4. 宿主消费门禁 =================
    {
      const candidate = deriveBehaviorCandidate(normalizeBehaviorEvent('user:returned', userReturned(0)));
      const ev = evaluateBehaviorProposal({
        candidate, availability: { activity: true, businessEvents: true, businessReminders: false }, pending: null,
        cooldown: createInitialBehaviorCooldownState(), now: 0, nextProposalSequence: 1,
        config: DEFAULT_PET_BEHAVIOR_CONFIG,
      });
      const proposal = ev.proposal;
      check('behavior_consume_valid_snapshot', canConsumeBehaviorProposal(proposal, validSnapshot(), 1000) === true);
      check('behavior_consume_expired_rejected', canConsumeBehaviorProposal(proposal, validSnapshot(), 15000) === false
        && canConsumeBehaviorProposal(proposal, validSnapshot(), 16000) === false);
      const gateCases = [
        ['enabled', false], ['hostVisible', false], ['documentHidden', true], ['roam', false],
        ['reducedMotion', true], ['menuOpen', true], ['dragging', true], ['busy', true],
        ['hasTarget', true], ['state', 'sleep'], ['state', 'drag'], ['state', 'thrown'], ['state', 'look'], ['state', 'walk'],
      ];
      let gatesOk = true;
      for (const [key, value] of gateCases) {
        if (canConsumeBehaviorProposal(proposal, validSnapshot({ [key]: value }), 1000) !== false) {
          gatesOk = false;
        }
      }
      // 门禁快照没有 aiEnabled 字段：AI 关闭与否不影响本地授权建议消费
      const snapshotWithoutAi = validSnapshot();
      check('behavior_consume_gates_and_ai_independent', gatesOk && !('aiEnabled' in snapshotWithoutAi)
        && canConsumeBehaviorProposal(proposal, snapshotWithoutAi, 1000) === true
        && canConsumeBehaviorProposal(null, validSnapshot(), 1000) === false);
    }

    // ================= 5. PetIntentExecutor 白名单未被绕过 =================
    {
      let canCalls = 0;
      let execCalls = 0;
      const executor = new PetIntentExecutor({
        canExecutePetIntent: () => { canCalls++; return true; },
        executePetIntent: () => { execCalls++; return true; },
      });
      const validLook = { action: 'look', reason: 'user-returned', priority: 'low', duration: 1600, interruptible: true };
      const invalid = { ...validLook, action: 'sleep' };
      const r1 = executor.execute(validLook);
      const r2 = executor.execute(invalid);
      check('behavior_intent_executor_whitelist_not_bypassed', isAllowedPetIntentAction('look') && !isAllowedPetIntentAction('sleep')
        && r1.executed === true && execCalls === 1 && r2.executed === false && r2.reason === 'invalid_intent' && canCalls === 1
        && PET_LOCAL_RULE_THRESHOLDS.walkBelow === 0.62
        && DEFAULT_PET_AI_CONFIG.requestTimeoutMs === 4000 && DEFAULT_PET_AI_CONFIG.minRequestIntervalMs === 60000,
        { r1, r2, canCalls, execCalls });
    }

    // ================= 6. FeatureFlags behaviorPolicy =================
    {
      check('featureflags_keys_include_behaviorPolicy', PET_FEATURE_KEYS.join(',') === 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness,attention', PET_FEATURE_KEYS);
      const mem = new FakeStorage();
      const flags = new PetFeatureFlags({ storage: mem });
      check('featureflags_behaviorPolicy_default_false', flags.getFlag('behaviorPolicy') === false
        && flags.getFlag('activity') === false && flags.getFlag('businessEvents') === false
        && flags.getFlag('uiWorldGeometry') === false
        && json(flags.getState().flags) === json({ activity: false, businessEvents: false, behaviorPolicy: false, businessReminders: false, uiWorldGeometry: false, uiWorldMove: false, visualPlayfulness: false, attention: false }), flags.getState());
      // 旧 v1 数据缺 behaviorPolicy 时兼容为 false
      const old = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: true, businessEvents: true, businessReminders: false } }) }) });
      check('featureflags_legacy_v1_missing_behaviorPolicy_false', old.getFlag('activity') === true && old.getFlag('businessEvents') === true
        && old.getFlag('behaviorPolicy') === false, old.getState());
      // 严格布尔
      const strict = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: false, businessEvents: false, behaviorPolicy: 'true', uiWorldGeometry: 'true' } }) }) });
      check('featureflags_behaviorPolicy_strict_boolean', strict.getFlag('behaviorPolicy') === false && strict.getFlag('uiWorldGeometry') === false, strict.getState());
      const valid = new PetFeatureFlags({ storage: new FakeStorage({ [PET_FEATURE_STORAGE_KEY]: JSON.stringify({ version: 1, flags: { activity: false, businessEvents: false, behaviorPolicy: true } }) }) });
      check('featureflags_behaviorPolicy_independent_no_auto_enable', valid.getFlag('behaviorPolicy') === true
        && valid.getFlag('activity') === false && valid.getFlag('businessEvents') === false, valid.getState());
      const changed = flags.setFlag('behaviorPolicy', true);
      const raw = JSON.parse(mem.data.get(PET_FEATURE_STORAGE_KEY));
      check('featureflags_behaviorPolicy_persist_versioned', changed === true && raw.version === 1
        && raw.flags.behaviorPolicy === true && raw.flags.activity === false && raw.flags.businessEvents === false
        && raw.flags.uiWorldGeometry === false
        && Object.keys(raw.flags).sort().join(',') === 'activity,attention,behaviorPolicy,businessEvents,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness', raw);
      // EventBus 接受 behaviorPolicy 的 feature-changed；拒绝未知 feature
      const bus = new PetEventBus();
      const seen = [];
      bus.on('runtime:feature-changed', (p) => seen.push(p));
      bus.emit('runtime:feature-changed', { feature: 'behaviorPolicy', enabled: true, timestamp: 1 });
      bus.emit('runtime:feature-changed', { feature: 'unknownBehavior', enabled: true, timestamp: 2 });
      check('eventbus_feature_changed_accepts_behaviorPolicy', seen.length === 1 && seen[0].feature === 'behaviorPolicy'
        && seen[0].enabled === true, seen);
    }

    // ================= 7. Coordinator 完整生命周期/上下文/事件流程 =================
    {
      // 7.1 默认关闭：零订阅、零事件处理、不产生建议
      {
        const c = buildCoordinator();
        c.coordinator.sync();
        const d = c.coordinator.getDiagnostics();
        check('coord_default_off_zero_subscriptions', d.active === false && d.subscriptions.total === 0
          && c.events.listenerCount() === 0 && d.pendingCount === 0, d);
        c.events.emit('user:returned', userReturned(c.clock.now));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', c.clock.now));
        check('coord_default_off_no_events_or_pending', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.takeProposal(validSnapshot()) === null);
        c.coordinator.dispose();
      }

      // 7.2 仅开 behaviorPolicy，来源关闭：不接收来源事件，只保留路由/页面清理订阅
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy'] });
        c.coordinator.sync();
        const d = c.coordinator.getDiagnostics();
        check('coord_policy_only_route_page_subscriptions', d.active === true && d.routeEligible === true
          && d.sourceActivityEnabled === false && d.sourceBusinessEnabled === false
          && d.subscriptions.route === 1 && d.subscriptions.page === 2
          && d.subscriptions.user === 0 && d.subscriptions.business === 0 && d.subscriptions.total === 3
          && c.events.listenerCount() === 3, { d, bus: c.events.listenerCount() });
        c.events.emit('user:returned', userReturned(0));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
        check('coord_policy_only_sources_off_no_pending', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.takeProposal(validSnapshot()) === null
          && c.coordinator.getContextSnapshot().user.presence === 'unknown'
          && c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === null);
        c.coordinator.dispose();
      }

      // 7.3 仅开 activity：user:returned 产生 look pending；activity/idle 不产生；消费/冷却/频率
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity'] });
        c.coordinator.sync();
        const d0 = c.coordinator.getDiagnostics();
        check('coord_activity_only_subscriptions', d0.subscriptions.route === 1 && d0.subscriptions.page === 2
          && d0.subscriptions.user === 3 && d0.subscriptions.business === 0 && d0.subscriptions.total === 6
          && c.events.listenerCount() === 6, d0.subscriptions);
        c.events.emit('user:activity', { activityKind: 'key', timestamp: 0 });
        check('coord_activity_no_behavior', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.getContextSnapshot().user.presence === 'active'
          && c.coordinator.getContextSnapshot().user.lastActivityKind === 'key');
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
        check('coord_activity_only_business_source_ignored', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === null);
        c.events.emit('user:returned', userReturned(0, 'pointer', 60000));
        const d1 = c.coordinator.getDiagnostics();
        const ctx1 = c.coordinator.getContextSnapshot();
        check('coord_user_returned_pending_look', d1.pendingCount === 1 && d1.pending.present === true
          && d1.pending.action === 'look' && d1.pending.reasonCode === 'user-returned'
          && d1.pending.sourceEventType === 'user:returned' && d1.pending.createdAt === 0
          && d1.pending.expiresAt === 15000 && ctx1.user.presence === 'returned'
          && ctx1.user.returnedAt === 0 && ctx1.user.idleMsBucket === '1m', { d1, ctx1 });
        const proposal = c.coordinator.takeProposal(validSnapshot());
        check('coord_take_proposal_consumes_valid_look', proposal && proposal.action === 'look'
          && proposal.reasonCode === 'user-returned' && proposal.proposalId === 'behavior-1'
          && proposal.durationMs === 1600 && c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.takeProposal(validSnapshot()) === null, proposal);
        // 重复事件在冷却内不重复生成建议、不覆盖
        c.clock.now = 1000;
        c.events.emit('user:returned', userReturned(1000));
        check('coord_duplicate_event_cooldown_no_pending', c.coordinator.getDiagnostics().pendingCount === 0);
        c.clock.now = 20000;
        c.events.emit('user:returned', userReturned(20000));
        check('coord_look_same_action_cooldown_blocks', c.coordinator.getDiagnostics().pendingCount === 0);
        c.clock.now = 120000;
        c.events.emit('user:returned', userReturned(120000));
        const d2 = c.coordinator.getDiagnostics();
        check('coord_accept_second_after_120s', d2.pendingCount === 1 && d2.pending.proposalCreatedAt === undefined
          && d2.pending.createdAt === 120000 && d2.pending.present === true, d2.pending);
        // 有效 pending 不被同优先级新事件覆盖
        c.clock.now = 120100;
        c.events.emit('user:returned', userReturned(120100));
        const notOverwritten = c.coordinator.getDiagnostics();
        check('coord_pending_not_overwritten_by_new_event', notOverwritten.pending.createdAt === 120000
          && notOverwritten.pendingCount === 1
          && c.coordinator.takeProposal(validSnapshot()).proposalId === 'behavior-2', notOverwritten);
        c.clock.now = 240000;
        c.events.emit('user:returned', userReturned(240000));
        check('coord_accept_third', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.takeProposal(validSnapshot()).proposalId === 'behavior-3');
        c.clock.now = 360000;
        c.events.emit('user:returned', userReturned(360000));
        check('coord_frequency_limit_blocks_fourth', c.coordinator.getDiagnostics().pendingCount === 0);
        c.clock.now = 600000;
        c.events.emit('user:returned', userReturned(600000));
        check('coord_frequency_window_allows_after_oldest_expires', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.takeProposal(validSnapshot()).proposalId === 'behavior-4');
        // idle 清理 pending 且不产生行为
        c.clock.now = 1000000;
        c.events.emit('user:returned', userReturned(1000000));
        // 此时超出频率窗口但冷却通过；生成 pending
        const beforeIdle = c.coordinator.getDiagnostics().pendingCount;
        c.clock.now = 1000010;
        c.events.emit('user:idle', { idleMs: 60000, timestamp: 1000010 });
        const afterIdle = c.coordinator.getDiagnostics();
        const ctxIdle = c.coordinator.getContextSnapshot();
        check('coord_user_idle_clears_pending_and_no_behavior', beforeIdle === 1 && afterIdle.pendingCount === 0
          && ctxIdle.user.presence === 'idle' && ctxIdle.user.idleMsBucket === '1m'
          && c.coordinator.takeProposal(validSnapshot()) === null, { beforeIdle, afterIdle, ctxIdle });
        c.coordinator.dispose();
        check('coord_dispose_cleanup_listeners', c.events.listenerCount() === 0
          && c.coordinator.getDiagnostics().subscriptions.total === 0
          && c.coordinator.getDiagnostics().pendingCount === 0);
      }

      // 7.4 仅开 businessEvents：ai-panel-opened 产生 look；job 三态/ai-jobs-changed 只更新上下文（10.4 业务提醒另需 businessReminders）
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'businessEvents'] });
        c.coordinator.sync();
        const d0 = c.coordinator.getDiagnostics();
        check('coord_business_only_subscriptions', d0.subscriptions.route === 1 && d0.subscriptions.page === 2
          && d0.subscriptions.user === 0 && d0.subscriptions.business === 4 && d0.subscriptions.total === 7, d0.subscriptions);
        c.events.emit('user:returned', userReturned(0));
        check('coord_business_only_user_source_ignored', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.getContextSnapshot().user.presence === 'unknown');
        c.events.emit('business:ui-signal', uiSignal('ai-jobs-changed', 0));
        c.events.emit('business:action-started', startedPayload('biz-1', 0));
        c.events.emit('business:action-succeeded', succeededPayload('biz-1', 1, 200, 25));
        c.events.emit('business:action-succeeded', succeededPayload('biz-1', 2, 500, 99)); // 重复终态应忽略
        c.events.emit('business:action-started', startedPayload('biz-2', 3));
        c.events.emit('business:action-failed', failedPayload('biz-2', 4, 500, 'server', 30));
        const ctxAction = c.coordinator.getContextSnapshot();
        check('coord_business_events_context_only_no_behavior', c.coordinator.getDiagnostics().pendingCount === 0
          && ctxAction.ui.jobsChangedAt === 0 && ctxAction.ui.aiPanelOpenedAt === null
          && ctxAction.business.lastActionKey === 'job.run' && ctxAction.business.lastOutcome === 'failed'
          && ctxAction.business.lastOutcomeAt === 4 && ctxAction.business.lastErrorCategory === 'server'
          && ctxAction.business.lastStatusClass === '5xx' && ctxAction.business.inFlightCount === 0,
          ctxAction);
        c.clock.now = 10;
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 10));
        const d1 = c.coordinator.getDiagnostics();
        check('coord_ai_panel_opened_pending_look', d1.pendingCount === 1 && d1.pending.action === 'look'
          && d1.pending.reasonCode === 'ai-panel-opened' && d1.pending.sourceEventType === 'business:ui-signal'
          && d1.pending.createdAt === 10 && c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === 10, d1);
        const prop = c.coordinator.takeProposal(validSnapshot());
        check('coord_business_take_proposal', prop && prop.action === 'look' && prop.reasonCode === 'ai-panel-opened'
          && prop.sourceEventType === 'business:ui-signal');
        // 并发 started 有界 inFlight 最多 8，120s 懒过期
        c.clock.now = 30;
        for (let i = 10; i < 20; i++) {
          c.events.emit('business:action-started', startedPayload(`biz-${i}`, 30));
        }
        const inflight = c.coordinator.getContextSnapshot().business.inFlightCount;
        c.clock.now = 30 + 120000;
        c.coordinator.getDiagnostics();
        const inflightPruned = c.coordinator.getContextSnapshot().business.inFlightCount;
        check('coord_inflight_bounded_and_ttl_pruned', inflight <= 8 && inflightPruned === 0,
          { inflight, inflightPruned });
        c.coordinator.dispose();
      }

      // 7.5 路由切换/页面停用/不合格路由清理（使用短冷却便于验证状态清理）
      {
        const smallCfg = { globalCooldownMs: 1, sameActionCooldownMs: 1, lookCooldownMs: 1, pendingTtlMs: 15000 };
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity', 'businessEvents'], config: smallCfg });
        c.coordinator.sync();
        c.events.emit('page:activated', pagePayload('/file', '/file', 0));
        c.events.emit('user:returned', userReturned(0));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
        c.events.emit('business:action-started', startedPayload('biz-1', 0));
        c.events.emit('business:action-succeeded', succeededPayload('biz-1', 0, 200));
        check('coord_route_cleanup_precondition', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.getContextSnapshot().user.presence === 'returned'
          && c.coordinator.getContextSnapshot().business.lastOutcome === 'succeeded'
          && c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === 0
          && c.coordinator.getContextSnapshot().page.pageActive === true);
        c.clock.now = 100;
        c.state.route = makeRoute('/todo');
        c.events.emit('route:changed', routeChanged('/file', '/todo', 100));
        const routeCtx = c.coordinator.getContextSnapshot();
        const routeDiag = c.coordinator.getDiagnostics();
        check('coord_route_change_clears_pending_page_business_ui_preserves_user', routeDiag.pendingCount === 0
          && routeCtx.page.pageActive === false && routeCtx.page.pageId === null
          && routeCtx.page.routePath === '/todo'
          && routeCtx.business.lastOutcome === null && routeCtx.business.inFlightCount === 0
          && routeCtx.ui.aiPanelOpenedAt === null && routeCtx.user.presence === 'returned'
          && routeDiag.subscriptions.total === 10, { routeDiag, routeCtx });
        // 新页 page:activated，旧页迟到 deactivated 不应清除新页状态
        c.events.emit('page:activated', pagePayload('/todo', '/todo', 110));
        c.clock.now = 120;
        c.events.emit('user:returned', userReturned(120));
        c.events.emit('page:deactivated', pagePayload('/file', '/file', 130)); // 旧页迟到
        check('coord_stale_page_deactivated_ignored', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.getContextSnapshot().page.pageId === '/todo'
          && c.coordinator.getContextSnapshot().page.pageActive === true);
        c.events.emit('page:deactivated', pagePayload('/todo', '/todo', 140));
        const pageCtx = c.coordinator.getContextSnapshot();
        check('coord_page_deactivated_clears_page_scoped_preserves_user', c.coordinator.getDiagnostics().pendingCount === 0
          && pageCtx.page.pageId === null && pageCtx.page.pageActive === false
          && pageCtx.user.presence === 'returned');
        // 进入不合格路由 /login：清空全部上下文/订阅仅保留 route:changed
        c.clock.now = 200;
        c.state.route = makeRoute('/login');
        c.events.emit('route:changed', routeChanged('/todo', '/login', 200));
        const loginDiag = c.coordinator.getDiagnostics();
        const loginCtx = c.coordinator.getContextSnapshot();
        check('coord_ineligible_route_clears_all_state_and_detaches_sources', loginDiag.active === false
          && loginDiag.routeEligible === false && loginDiag.subscriptions.total === 1
          && loginDiag.subscriptions.route === 1 && loginDiag.subscriptions.user === 0
          && loginDiag.subscriptions.business === 0 && loginDiag.subscriptions.page === 0
          && c.events.listenerCount() === 1
          && loginCtx.user.presence === 'unknown' && loginCtx.page.pageActive === false
          && loginCtx.business.lastOutcome === null && loginCtx.ui.aiPanelOpenedAt === null,
          { loginDiag, loginCtx, bus: c.events.listenerCount() });
        c.events.emit('user:returned', userReturned(210));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 210));
        check('coord_ineligible_route_ignores_source_events', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.takeProposal(validSnapshot()) === null);
        // 回到合格路由恢复来源订阅
        c.clock.now = 300;
        c.state.route = makeRoute('/file');
        c.events.emit('route:changed', routeChanged('/login', '/file', 300));
        const backDiag = c.coordinator.getDiagnostics();
        check('coord_eligible_route_restores_subscriptions', backDiag.active === true && backDiag.routeEligible === true
          && backDiag.subscriptions.total === 10 && c.events.listenerCount() === 10
          && c.coordinator.getContextSnapshot().page.pageActive === false,
          { backDiag, bus: c.events.listenerCount() });
        c.events.emit('page:activated', pagePayload('/file', '/file', 310));
        c.clock.now = 320;
        c.events.emit('user:returned', userReturned(320));
        check('coord_eligible_route_back_accepts_new_event', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.takeProposal(validSnapshot()).reasonCode === 'user-returned');
        c.coordinator.dispose();
      }

      // 7.6 来源开关独立关闭、behaviorPolicy 关闭清理
      {
        const smallCfg = { globalCooldownMs: 1, sameActionCooldownMs: 1, lookCooldownMs: 1 };
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity', 'businessEvents'], config: smallCfg });
        c.coordinator.sync();
        c.events.emit('user:returned', userReturned(0));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
        check('coord_source_toggle_precondition', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.getDiagnostics().pending.sourceEventType === 'user:returned');
        c.flags.setFlag('activity', false);
        c.coordinator.sync();
        const noActivity = c.coordinator.getDiagnostics();
        const noActivityCtx = c.coordinator.getContextSnapshot();
        check('coord_activity_off_clears_user_and_pending_source', noActivity.pendingCount === 0
          && noActivity.subscriptions.user === 0 && noActivity.subscriptions.business === 4
          && noActivity.subscriptions.total === 7
          && noActivityCtx.user.presence === 'unknown'
          && noActivityCtx.ui.aiPanelOpenedAt === 0, { noActivity, noActivityCtx });
        c.clock.now = 10;
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 10));
        check('coord_business_pending_after_activity_off', c.coordinator.getDiagnostics().pendingCount === 1
          && c.coordinator.getDiagnostics().pending.sourceEventType === 'business:ui-signal');
        c.flags.setFlag('businessEvents', false);
        c.coordinator.sync();
        const noBusiness = c.coordinator.getDiagnostics();
        check('coord_business_off_clears_business_ui_and_pending', noBusiness.pendingCount === 0
          && noBusiness.subscriptions.user === 0 && noBusiness.subscriptions.business === 0
          && noBusiness.subscriptions.route === 1 && noBusiness.subscriptions.page === 2
          && noBusiness.subscriptions.total === 3
          && c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === null
          && c.coordinator.getContextSnapshot().business.lastOutcome === null, noBusiness);
        c.flags.setFlag('behaviorPolicy', false);
        c.coordinator.sync();
        const policyOff = c.coordinator.getDiagnostics();
        check('coord_behaviorPolicy_off_clears_all', policyOff.active === false
          && policyOff.subscriptions.total === 0 && c.events.listenerCount() === 0
          && c.coordinator.takeProposal(validSnapshot()) === null, policyOff);
        c.coordinator.dispose();
      }

      // 7.7 Runtime pause / destroy / 重复 stop 清理（不影响 flags/AI 本地行为门卫）
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity', 'businessEvents'] });
        c.coordinator.sync();
        c.events.emit('user:returned', userReturned(0));
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
        c.state.runtime = 'paused';
        c.coordinator.pause();
        const paused = c.coordinator.getDiagnostics();
        check('coord_pause_clears_listeners_context_pending', paused.active === false
          && paused.subscriptions.total === 0 && c.events.listenerCount() === 0
          && paused.pendingCount === 0 && c.coordinator.getContextSnapshot().user.presence === 'unknown'
          && c.coordinator.getContextSnapshot().business.lastOutcome === null, paused);
        c.coordinator.sync();
        check('coord_paused_sync_no_attach', c.coordinator.getDiagnostics().subscriptions.total === 0
          && c.events.listenerCount() === 0);
        c.state.runtime = 'running';
        c.coordinator.sync();
        check('coord_resume_runsync_flags_preserved_subscriptions', c.coordinator.getDiagnostics().subscriptions.total === 10
          && c.flags.getFlag('behaviorPolicy') === true && c.flags.getFlag('activity') === true
          && c.flags.getFlag('businessEvents') === true);
        c.events.emit('user:returned', userReturned(100));
        c.coordinator.dispose();
        c.coordinator.dispose();
        c.coordinator.sync();
        check('coord_dispose_idempotent_cleanup', c.coordinator.getDiagnostics().disposed === true
          && c.coordinator.getDiagnostics().subscriptions.total === 0
          && c.events.listenerCount() === 0 && c.coordinator.takeProposal(validSnapshot()) === null);
      }

      // 7.8 上下文/TTL 与 pending 过期（默认配置，假时钟）
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity', 'businessEvents'] });
        c.coordinator.sync();
        c.clock.now = 1000;
        c.events.emit('user:returned', userReturned(1000));
        check('coord_pending_ttl_alive_before_15s', c.coordinator.getDiagnostics().pendingCount === 1);
        c.clock.now = 15999;
        check('coord_pending_ttl_alive_at_14999', c.coordinator.getDiagnostics().pendingCount === 1);
        c.clock.now = 16000;
        check('coord_pending_ttl_pruned_at_15s', c.coordinator.getDiagnostics().pendingCount === 0
          && c.coordinator.takeProposal(validSnapshot()) === null);
        // 用户 active 5min TTL
        c.clock.now = 20000;
        c.events.emit('user:activity', { activityKind: 'pointer', timestamp: 20000 });
        c.clock.now = 319999;
        check('coord_user_active_ttl_alive', c.coordinator.getContextSnapshot().user.presence === 'active');
        c.clock.now = 320000;
        check('coord_user_active_ttl_unknown', c.coordinator.getContextSnapshot().user.presence === 'unknown');
        // user:returned 标记 60s 后转 active，5min 后 unknown
        c.clock.now = 400000;
        c.events.emit('user:returned', userReturned(400000));
        c.clock.now = 459999;
        check('coord_returned_marker_alive_before_60s', c.coordinator.getContextSnapshot().user.presence === 'returned');
        c.clock.now = 460000;
        const returnedAfter = c.coordinator.getContextSnapshot().user;
        check('coord_returned_marker_becomes_active_after_60s', returnedAfter.presence === 'active'
          && returnedAfter.returnedAt === null, returnedAfter);
        // 业务 outcome 10min TTL
        c.clock.now = 500000;
        c.events.emit('business:action-started', startedPayload('biz-1', 500000));
        c.events.emit('business:action-succeeded', succeededPayload('biz-1', 500000, 200));
        c.clock.now = 1099999;
        check('coord_business_outcome_alive_before_10min', c.coordinator.getContextSnapshot().business.lastOutcome === 'succeeded');
        c.clock.now = 1100000;
        check('coord_business_outcome_cleared_after_10min', c.coordinator.getContextSnapshot().business.lastOutcome === null);
        // UI aiPanel TTL 120s / jobs TTL 5min
        c.clock.now = 1200000;
        c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 1200000));
        // 先消费/清 pending 避免干扰（或直接检查 ui）
        c.coordinator.takeProposal(validSnapshot());
        c.clock.now = 1320000;
        check('coord_ui_ai_panel_context_cleared_after_120s', c.coordinator.getContextSnapshot().ui.aiPanelOpenedAt === null);
        c.events.emit('business:ui-signal', uiSignal('ai-jobs-changed', 1320000));
        c.clock.now = 1619999;
        check('coord_ui_jobs_context_alive_before_5min', c.coordinator.getContextSnapshot().ui.jobsChangedAt === 1320000);
        c.clock.now = 1620000;
        check('coord_ui_jobs_context_cleared_after_5min', c.coordinator.getContextSnapshot().ui.jobsChangedAt === null);
        // idle 30min TTL
        c.clock.now = 2000000;
        c.events.emit('user:idle', { idleMs: 60000, timestamp: 2000000 });
        c.clock.now = 3799999;
        check('coord_idle_ttl_alive_before_30min', c.coordinator.getContextSnapshot().user.presence === 'idle');
        c.clock.now = 3800000;
        check('coord_idle_ttl_unknown_after_30min', c.coordinator.getContextSnapshot().user.presence === 'unknown');
        c.coordinator.dispose();
      }

      // 7.9 provider 注册/拉取/注销
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity'] });
        c.coordinator.sync();
        c.events.emit('user:returned', userReturned(0));
        const unregister = registerPetBehaviorProposalProvider(c.coordinator);
        const p1 = takePetBehaviorProposal(validSnapshot());
        const p2 = takePetBehaviorProposal(validSnapshot());
        unregister();
        unregister();
        c.clock.now = 200000; // 超出冷却
        c.events.emit('user:returned', userReturned(200000));
        const p3 = takePetBehaviorProposal(validSnapshot());
        const remainingPending = c.coordinator.getDiagnostics().pendingCount;
        c.coordinator.dispose();
        check('coord_provider_register_take_cleanup', p1 && p1.action === 'look' && p2 === null && p3 === null
          && remainingPending === 1 && c.coordinator.getDiagnostics().pendingCount === 0,
          { p1, p2, p3, remainingPending });
      }

      // 7.10 无定时器/无网络/无持久化副作用（对 coordinator 操作阶段监控）
      {
        const c = buildCoordinator({ flags: ['behaviorPolicy', 'activity', 'businessEvents'] });
        const origSetTimeout = window.setTimeout;
        const origSetInterval = window.setInterval;
        const origRAF = window.requestAnimationFrame;
        let timerCalls = 0;
        let intervalCalls = 0;
        let rafCalls = 0;
        window.setTimeout = (...args) => { timerCalls++; return origSetTimeout.apply(window, args); };
        window.setInterval = (...args) => { intervalCalls++; return origSetInterval.apply(window, args); };
        window.requestAnimationFrame = (...args) => { rafCalls++; return origRAF.apply(window, args); };
        const storageKeysBefore = [];
        for (let i = 0; i < localStorage.length; i++) storageKeysBefore.push(localStorage.key(i));
        try {
          c.coordinator.sync();
          c.events.emit('page:activated', pagePayload('/file', '/file', 0));
          c.events.emit('user:returned', userReturned(0));
          c.events.emit('business:ui-signal', uiSignal('ai-panel-opened', 0));
          c.events.emit('business:action-started', startedPayload('biz-1', 0));
          c.events.emit('business:action-succeeded', succeededPayload('biz-1', 1));
          c.coordinator.getContextSnapshot();
          c.coordinator.takeProposal(validSnapshot());
          c.coordinator.sync();
          c.coordinator.dispose();
        } finally {
          window.setTimeout = origSetTimeout;
          window.setInterval = origSetInterval;
          window.requestAnimationFrame = origRAF;
        }
        const storageKeysAfter = [];
        for (let i = 0; i < localStorage.length; i++) storageKeysAfter.push(localStorage.key(i));
        check('coord_no_timers_interval_raf_or_storage_writes', timerCalls === 0 && intervalCalls === 0 && rafCalls === 0
          && json(storageKeysBefore.sort()) === json(storageKeysAfter.sort()),
          { timerCalls, intervalCalls, rafCalls, storageKeysBefore, storageKeysAfter });
      }
    }

    check('source_files_comment_checked_separately', true);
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
