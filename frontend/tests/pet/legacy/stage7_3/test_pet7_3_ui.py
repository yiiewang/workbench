import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9507
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4020'
_RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
_RESULT_DIR.mkdir(parents=True, exist_ok=True)

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
    if (!localStorage.getItem('wb-pet-settings')) localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
  } catch (e) {}
  window.__unhandled = [];
  window.__pet73AIStats = () => {
    if (!window.__petAI) return null;
    try {
      const s = window.__petAI.getStats();
      return { ...s, ...(s && s.stats ? s.stats : {}) };
    } catch (e) { return null; }
  };
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  if (window.fetch && !window.fetch.__pet73Mocked) {
    const origFetch = window.fetch.bind(window);
    window.__fetchUrls = [];
    const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
    const mocked = async (input, init) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      window.__fetchUrls.push(url);
      if (url.startsWith('/api/userinfo')) {
        const data = { user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] };
        return json(data);
      }
      if (url.startsWith('/api/tree')) return json({ path: '', dirs: [], files: [] });
      if (url.startsWith('/api/tasks/revision')) return json({ revision: 0 });
      if (url.startsWith('/api/tasks')) return json({ orgs: { '1': { '1': { tasks: [], revision: 0 } } }, revision: 0 });
      if (url.startsWith('/api/share/')) return json({ resourcePath: '/', resourceType: 'dir', accessCount: 1, maxAccessCount: 0, expiresAt: '', effectiveAt: '', hasPassword: false, remark: '', isDir: true, path: '/', currentPath: '/', dirs: [], files: [] });
      if (url.startsWith('/api/')) return json({});
      return origFetch(input, init);
    };
    mocked.__pet73Mocked = true;
    window.fetch = mocked;
  }
})();
"""

async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=50 * 1024 * 1024) as ws:
        i = 0
        checks = []
        errs = []
        excs = []

        async def cmd(m, p=None):
            nonlocal i
            i += 1
            mid = i
            await ws.send(json.dumps({'id': mid, 'method': m, 'params': p or {}}))
            while True:
                msg = json.loads(await ws.recv())
                if msg.get('method') == 'Runtime.exceptionThrown':
                    e = msg['params']['exceptionDetails']
                    excs.append(str(e.get('exception', {}).get('description') or e.get('text'))[:400])
                if msg.get('method') == 'Runtime.consoleAPICalled':
                    t = msg['params'].get('type')
                    vals = [a.get('value') or a.get('description', '') for a in msg['params'].get('args', [])]
                    if t in ('error', 'warning'):
                        errs.append(t + ': ' + ' '.join(map(str, vals))[:400])
                if msg.get('id') == mid:
                    return msg.get('result', {})

        async def ev(expr):
            r = await cmd('Runtime.evaluate', {'expression': expr, 'returnByValue': True, 'awaitPromise': True})
            if 'exceptionDetails' in r:
                raise RuntimeError(str(r['exceptionDetails'])[:1500])
            return r.get('result', {}).get('value')

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail})
            print(('PASS' if ok else 'FAIL'), name, json.dumps(detail, ensure_ascii=False)[:650] if detail is not None else '')

        async def wait_for(fn, timeout=15.0, interval=0.08):
            t0 = time.time()
            last = None
            while time.time() - t0 < timeout:
                last = await fn()
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        async def wait_ready():
            return await wait_for(lambda: ev("""(()=>{
              const h = window.__petRuntime;
              const pet = document.querySelector('.pet');
              if (!h || !pet) return null;
              const a = h.getAdapter();
              if (!(a && a.mounted && h.getState() === 'running' && h.isObserverActive())) return null;
              return {
                state: h.getState(), id: h.getInstanceId(), adapter: a, route: h.getRoute(),
                flags: h.getFeatureFlags(), activity: h.getActivity(), business: h.getBusiness(),
                behavior: h.getBehavior(), ctx: h.getBehaviorContext(),
                petState: pet.getAttribute('data-state'), petReady: pet.getAttribute('data-ready'),
                ai: window.__petAI ? window.__pet73AIStats() : null,
                hasPetAI: !!window.__petAI,
              };
            })()"""), timeout=18)

        async def nav(path, wait_ms=260):
            js = f"(async()=>{{const r=(await import('/src/router/index.ts')).default; await r.push({json.dumps(path)}); await new Promise(x=>setTimeout(x,{wait_ms})); return location.pathname;}})()"
            return await ev(js)

        async def emit_event(type_name, payload_js):
            js = f"""(async()=>{{
              const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
              const host = hostMod.getPetRuntimeHost();
              if (!host) return {{ ok:false, reason:'no-host' }};
              host.events.emit({json.dumps(type_name)}, {payload_js});
              return {{ ok:true, behavior: host.behavior.getDiagnostics(), ctx: host.behavior.getContextSnapshot(), listenerCount: host.events.listenerCount() }};
            }})()"""
            return await ev(js)

        async def emit_when_idle(type_name, payload_js, timeout_ms=14000):
            js = f"""(async()=>{{
              const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
              const host = hostMod.getPetRuntimeHost();
              if (!host) return {{ ok:false, reason:'no-host' }};
              const waited = await new Promise((resolve) => {{
                const started = Date.now();
                const timer = setInterval(() => {{
                  const el = document.querySelector('.pet');
                  const st = el ? el.getAttribute('data-state') : null;
                  if (st === 'idle' || Date.now() - started > {timeout_ms}) {{
                    clearInterval(timer);
                    resolve({{ stateAtEmit: st, timedOut: st !== 'idle' }});
                  }}
                }}, 20);
              }});
              if (window.__petStates) window.__petStates = [waited.stateAtEmit];
              host.events.emit({json.dumps(type_name)}, {payload_js});
              return {{ ok:true, waited, behavior: host.behavior.getDiagnostics(), ctx: host.behavior.getContextSnapshot(), listenerCount: host.events.listenerCount() }};
            }})()"""
            return await ev(js)

        async def watch_pet_states():
            return await ev("""(() => {
              const el = document.querySelector('.pet');
              window.__petStates = [el ? el.getAttribute('data-state') : null];
              if (window.__petStateObserver) window.__petStateObserver.disconnect();
              window.__petStateObserver = new MutationObserver(() => {
                const s = el.getAttribute('data-state');
                if (window.__petStates[window.__petStates.length - 1] !== s) window.__petStates.push(s);
              });
              window.__petStateObserver.observe(el, { attributes: true, attributeFilter: ['data-state'] });
              return true;
            })()""")

        async def clear_pet_states():
            return await ev("window.__petStates = [document.querySelector('.pet')?.getAttribute('data-state') || null]; true")

        async def subscribe_events():
            await ev("""(() => {
              window.__pet73Events = [];
              window.__pet73Subs = [];
              const types = ['runtime:started','runtime:paused','runtime:resumed','runtime:destroyed','route:changed',
                'page:activated','page:deactivated','user:activity','user:idle','user:returned','business:ui-signal',
                'business:action-started','business:action-succeeded','business:action-failed','runtime:feature-changed'];
              for (const t of types) {
                window.__pet73Subs.push(window.__petRuntime.on(t, (payload) => window.__pet73Events.push({ type: t, payload })));
              }
              return true;
            })()""")

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        initial = await wait_for(lambda: ev("""(()=>{
          const pet = document.querySelector('.pet');
          const ready = pet && pet.getAttribute('data-ready') === 'true';
          const h = window.__petRuntime;
          if (!h || !ready) return null;
          const a = h.getAdapter();
          return a && a.mounted && h.getState() === 'running' ? { id: h.getInstanceId(), flags: h.getFeatureFlags(), behavior: h.getBehavior(), petState: pet.getAttribute('data-state'), ai: window.__pet73AIStats() } : null;
        })()"""), timeout=18)
        check('behavior_ui_pet_ready_ai_off_defaults_off', initial and initial['flags']['activity'] is False
            and initial['flags']['businessEvents'] is False and initial['flags']['behaviorPolicy'] is False and initial['flags']['uiWorldGeometry'] is False
            and initial['behavior']['active'] is False and initial['behavior']['subscriptions']['total'] == 0
            and initial['ai']['enabled'] is False and initial['ai']['requests'] == 0,
            initial)
        await subscribe_events()
        baseline_listeners = await ev("window.__petRuntime.getListenerCount()")
        check('behavior_ui_subscriptions_baseline', baseline_listeners == 15, {'baseline': baseline_listeners})

        # 启用三个独立开关：来源 activity/business 与 behaviorPolicy
        await ev("window.__petRuntime.setFeatureFlag('activity', true); window.__petRuntime.setFeatureFlag('businessEvents', true); window.__petRuntime.setFeatureFlag('behaviorPolicy', true); true")
        await asyncio.sleep(0.18)
        enabled = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),behavior:h.getBehavior(),listenerCount:h.getListenerCount(),ai:window.__pet73AIStats(),stored:localStorage.getItem('wb-pet-feature-flags')};})()")
        stored = json.loads(enabled['stored'])
        check('behavior_ui_enable_all_flags_and_subscriptions', enabled['flags']['activity'] is True
            and enabled['flags']['businessEvents'] is True and enabled['flags']['behaviorPolicy'] is True
            and enabled['activity']['state'] == 'active' and enabled['business']['active'] is True
            and enabled['behavior']['active'] is True and enabled['behavior']['subscriptions']['total'] == 10
            and enabled['behavior']['subscriptions']['route'] == 1 and enabled['behavior']['subscriptions']['page'] == 2
            and enabled['behavior']['subscriptions']['user'] == 3 and enabled['behavior']['subscriptions']['business'] == 4
            and enabled['listenerCount'] == baseline_listeners + 3 + 1 + 10
            and stored['flags'] == {'activity': True, 'businessEvents': True, 'behaviorPolicy': True, 'businessReminders': False, 'uiWorldGeometry': False, 'uiWorldMove': False, 'visualPlayfulness': False}
            and enabled['ai']['enabled'] is False and enabled['ai']['requests'] == 0,
            {'flags': enabled['flags'], 'activity': enabled['activity'], 'business': enabled['business'],
             'behavior': enabled['behavior'], 'listeners': enabled['listenerCount'], 'stored': enabled['stored']})

        # ===== 场景 A：AI 关闭时，user:returned 经 PetLayer 自然调度执行本地 look（不触发 AI） =====
        await watch_pet_states()
        emitted = await emit_when_idle('user:returned', "{activityKind:'pointer', idleMs:60000, timestamp: Date.now()}")
        check('behavior_ui_user_returned_creates_pending_look', emitted and emitted.get('ok')
            and emitted['waited']['stateAtEmit'] == 'idle' and emitted['waited']['timedOut'] is False
            and emitted['behavior']['pendingCount'] == 1
            and emitted['behavior']['pending']['action'] == 'look'
            and emitted['behavior']['pending']['reasonCode'] == 'user-returned'
            and emitted['behavior']['pending']['sourceEventType'] == 'user:returned'
            and emitted['ctx']['user']['presence'] == 'returned', emitted)
        look_wait = await wait_for(lambda: ev("document.querySelector('.pet')?.getAttribute('data-state') === 'look'"), timeout=4.5, interval=0.05)
        after_look = await ev("(()=>{const h=window.__petRuntime; return {petState:document.querySelector('.pet')?.getAttribute('data-state'),states:window.__petStates.slice(),behavior:h.getBehavior(),ctx:h.getBehaviorContext(),ai:window.__pet73AIStats(),fetchUrls:window.__fetchUrls.slice()};})()")
        check('behavior_ui_ai_off_local_look_executed_via_schedule', look_wait is True
            and 'look' in after_look['states']
            and after_look['behavior']['pendingCount'] == 0
            and after_look['ai']['requests'] == 0 and after_look['ai']['executed'] == 0
            and not any('/api/pet/think' in u for u in after_look['fetchUrls'])
            and after_look['ai']['enabled'] is False,
            {'look_wait': look_wait, 'states': after_look['states'], 'behavior': after_look['behavior'], 'ai': after_look['ai']})

        # 重复事件/冷却：等本次 look 结束且回到 idle 后再发同事件不应产生新 pending
        await wait_for(lambda: ev("document.querySelector('.pet')?.getAttribute('data-state') === 'idle'"), timeout=4, interval=0.06)
        dup = await ev("""(async()=>{
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const h = hostMod.getPetRuntimeHost();
          h.events.emit('user:returned', {activityKind:'pointer', idleMs:60000, timestamp: Date.now()});
          return { behavior: h.behavior.getDiagnostics() };
        })()""")
        check('behavior_ui_duplicate_event_blocked_by_look_cooldown', dup['behavior']['pendingCount'] == 0,
            dup['behavior'])

        # ===== 场景 B：暂停/恢复、behaviorPolicy 关闭、来源开关独立关闭清理 =====
        pause_test = await ev("""(async()=>{
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const h = hostMod.getPetRuntimeHost();
          h.events.emit('user:returned', {activityKind:'key', idleMs:60000, timestamp: Date.now()}); // 冷却内不生成，但即使无 pending 也验证 pause 清理
          window.__petRuntime.pause();
          const paused = { runtime: window.__petRuntime.getState(), behavior: window.__petRuntime.getBehavior(), activity: window.__petRuntime.getActivity(), business: window.__petRuntime.getBusiness(), listenerCount: window.__petRuntime.getListenerCount() };
          window.__petRuntime.resume();
          await new Promise(r => setTimeout(r, 120));
          const resumed = { runtime: window.__petRuntime.getState(), behavior: window.__petRuntime.getBehavior(), listenerCount: window.__petRuntime.getListenerCount() };
          return { paused, resumed };
        })()""")
        check('behavior_ui_pause_clears_and_resume_restores', pause_test['paused']['runtime'] == 'paused'
            and pause_test['paused']['behavior']['active'] is False
            and pause_test['paused']['behavior']['subscriptions']['total'] == 0
            and pause_test['paused']['behavior']['pendingCount'] == 0
            and pause_test['paused']['activity']['inputListeners'] == 0
            and pause_test['paused']['business']['uiListeners'] == 0
            and pause_test['paused']['listenerCount'] == baseline_listeners
            and pause_test['resumed']['runtime'] == 'running'
            and pause_test['resumed']['behavior']['active'] is True
            and pause_test['resumed']['behavior']['subscriptions']['total'] == 10
            and pause_test['resumed']['listenerCount'] == baseline_listeners + 3 + 1 + 10,
            pause_test)

        # behaviorPolicy 关闭清理 pending/上下文，其他模块不受影响；重新开启恢复；来源独立关闭
        toggle_test = await ev("""(async()=>{
          const h = window.__petRuntime;
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const host = hostMod.getPetRuntimeHost();
          // 先清除旧冷却：短暂关闭再开启 behaviorPolicy
          h.setFeatureFlag('behaviorPolicy', false);
          h.setFeatureFlag('behaviorPolicy', true);
          host.events.emit('user:returned', {activityKind:'pointer', idleMs:60000, timestamp: Date.now()});
          const beforeOff = { behavior: h.getBehavior(), ctx: h.getBehaviorContext() };
          h.setFeatureFlag('behaviorPolicy', false);
          const afterOff = { flags: h.getFeatureFlags(), behavior: h.getBehavior(), ctx: h.getBehaviorContext(), activity: h.getActivity(), business: h.getBusiness(), runtime: h.getState(), listenerCount: h.getListenerCount() };
          h.setFeatureFlag('behaviorPolicy', true);
          const afterOn = { behavior: h.getBehavior(), listenerCount: h.getListenerCount() };
          // 来源开关独立关闭：仅关 activity
          h.setFeatureFlag('activity', false);
          const noActivity = { flags: h.getFeatureFlags(), behavior: h.getBehavior(), ctx: h.getBehaviorContext(), activity: h.getActivity() };
          h.setFeatureFlag('activity', true);
          // 仅关 businessEvents
          h.setFeatureFlag('businessEvents', false);
          const noBusiness = { flags: h.getFeatureFlags(), behavior: h.getBehavior(), ctx: h.getBehaviorContext(), business: h.getBusiness() };
          h.setFeatureFlag('businessEvents', true);
          const restored = { flags: h.getFeatureFlags(), behavior: h.getBehavior(), listenerCount: h.getListenerCount() };
          return { beforeOff, afterOff, afterOn, noActivity, noBusiness, restored };
        })()""")
        check('behavior_ui_flag_toggle_cleanup_and_independence', toggle_test['beforeOff']['behavior']['pendingCount'] == 1
            and toggle_test['afterOff']['flags']['behaviorPolicy'] is False
            and toggle_test['afterOff']['behavior']['active'] is False
            and toggle_test['afterOff']['behavior']['subscriptions']['total'] == 0
            and toggle_test['afterOff']['behavior']['pendingCount'] == 0
            and toggle_test['afterOff']['ctx']['user']['presence'] == 'unknown'
            and toggle_test['afterOff']['activity']['state'] == 'active'
            and toggle_test['afterOff']['business']['active'] is True
            and toggle_test['afterOff']['runtime'] == 'running'
            and toggle_test['afterOff']['listenerCount'] == baseline_listeners + 3 + 1
            and toggle_test['afterOn']['behavior']['subscriptions']['total'] == 10
            and toggle_test['afterOn']['listenerCount'] == baseline_listeners + 3 + 1 + 10
            and toggle_test['noActivity']['flags']['activity'] is False
            and toggle_test['noActivity']['behavior']['subscriptions']['user'] == 0
            and toggle_test['noActivity']['behavior']['subscriptions']['business'] == 4
            and toggle_test['noActivity']['behavior']['subscriptions']['total'] == 7
            and toggle_test['noActivity']['ctx']['user']['presence'] == 'unknown'
            and toggle_test['noBusiness']['flags']['businessEvents'] is False
            and toggle_test['noBusiness']['behavior']['subscriptions']['business'] == 0
            and toggle_test['noBusiness']['behavior']['subscriptions']['user'] == 3
            and toggle_test['noBusiness']['behavior']['subscriptions']['total'] == 6
            and toggle_test['noBusiness']['ctx']['ui']['aiPanelOpenedAt'] is None
            and toggle_test['restored']['behavior']['subscriptions']['total'] == 10
            and toggle_test['restored']['listenerCount'] == baseline_listeners + 3 + 1 + 10,
            {'afterOff': toggle_test['afterOff'], 'noActivity': toggle_test['noActivity'],
             'noBusiness': toggle_test['noBusiness'], 'restored': toggle_test['restored']})

        # ===== 场景 C：business:ui-signal ai-panel-opened 正确映射并执行 look；ai-jobs-changed 无行为 =====
        await ev("window.__petRuntime.setFeatureFlag('behaviorPolicy', false); window.__petRuntime.setFeatureFlag('behaviorPolicy', true); true")
        panel_emit = await emit_when_idle('business:ui-signal', "{signalKey:'ai-panel-opened', timestamp: Date.now()}")
        check('behavior_ui_ai_panel_signal_creates_pending_look', panel_emit and panel_emit.get('ok')
            and panel_emit['waited']['stateAtEmit'] == 'idle' and panel_emit['waited']['timedOut'] is False
            and panel_emit['behavior']['pendingCount'] == 1
            and panel_emit['behavior']['pending']['action'] == 'look'
            and panel_emit['behavior']['pending']['reasonCode'] == 'ai-panel-opened'
            and panel_emit['behavior']['pending']['sourceEventType'] == 'business:ui-signal'
            and panel_emit['ctx']['ui']['aiPanelOpenedAt'] is not None,
            panel_emit)
        panel_look = await wait_for(lambda: ev("document.querySelector('.pet')?.getAttribute('data-state') === 'look'"), timeout=4.5, interval=0.05)
        panel_after = await ev("(()=>{const h=window.__petRuntime; return {states:window.__petStates.slice(),behavior:h.getBehavior(),ai:window.__pet73AIStats(),fetchUrls:window.__fetchUrls.slice()};})()")
        check('behavior_ui_ai_panel_look_executed', panel_look is True
            and 'look' in panel_after['states']
            and panel_after['behavior']['pendingCount'] == 0
            and panel_after['ai']['requests'] == 0
            and not any('/api/pet/think' in u for u in panel_after['fetchUrls']),
            {'panel_look': panel_look, 'states': panel_after['states'], 'behavior': panel_after['behavior'], 'ai': panel_after['ai']})
        # ai-jobs-changed 不产生建议
        await ev("window.__petRuntime.setFeatureFlag('behaviorPolicy', false); window.__petRuntime.setFeatureFlag('behaviorPolicy', true); true")
        await asyncio.sleep(0.08)
        jobs_emit = await emit_event('business:ui-signal', "{signalKey:'ai-jobs-changed', timestamp: Date.now()}")
        check('behavior_ui_ai_jobs_changed_no_behavior', jobs_emit and jobs_emit['behavior']['pendingCount'] == 0
            and jobs_emit['ctx']['ui']['jobsChangedAt'] is not None, jobs_emit)

        # ===== 场景 D：登录页/不合格路由清理 + 返回恢复（行为模块不影响 Runtime/AI） =====
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.clearAuth();
          await r.push('/login');
          await new Promise(x=>setTimeout(x,350));
        })()""")
        login_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, route:h.getRoute(), id:h.getInstanceId(), runtime:h.getState(), behavior:h.getBehavior(), ctx:h.getBehaviorContext(), activity:h.getActivity(), business:h.getBusiness(), listenerCount:h.getListenerCount()};})()")
        login_emit = await emit_event('user:returned', "{activityKind:'pointer', idleMs:60000, timestamp: Date.now()}")
        login_signal = await emit_event('business:ui-signal', "{signalKey:'ai-panel-opened', timestamp: Date.now()}")
        check('behavior_ui_login_route_clears_and_ignores_events', login_state['path'] == '/login'
            and login_state['route']['routePath'] == '/login'
            and login_state['runtime'] == 'running' and login_state['id'] == initial['id']
            and login_state['behavior']['active'] is False and login_state['behavior']['routeEligible'] is False
            and login_state['behavior']['subscriptions']['total'] == 1
            and login_state['behavior']['subscriptions']['route'] == 1
            and login_state['behavior']['subscriptions']['user'] == 0 and login_state['behavior']['subscriptions']['business'] == 0
            and login_state['behavior']['pendingCount'] == 0
            and login_state['ctx']['user']['presence'] == 'unknown'
            and login_state['activity']['inputListeners'] == 0 and login_state['business']['uiListeners'] == 0
            and login_state['listenerCount'] == baseline_listeners + 3 + 1 + 1
            and login_emit['behavior']['pendingCount'] == 0 and login_signal['behavior']['pendingCount'] == 0,
            {'state': login_state, 'emit': login_emit, 'signal': login_signal})
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.setAuth('test-token', {userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'});
          await r.push('/file');
          await new Promise(x=>setTimeout(x,420));
        })()""")
        login_back = await ev("(()=>{const h=window.__petRuntime; const pet=document.querySelector('.pet'); return {path:location.pathname, route:h.getRoute(), id:h.getInstanceId(), runtime:h.getState(), behavior:h.getBehavior(), ctx:h.getBehaviorContext(), activity:h.getActivity(), business:h.getBusiness(), listenerCount:h.getListenerCount(), petState:pet&&pet.getAttribute('data-state')};})()")
        check('behavior_ui_route_back_restores_subscriptions', login_back['path'] == '/file'
            and login_back['route']['routePath'] == '/file'
            and login_back['runtime'] == 'running' and login_back['id'] == initial['id']
            and login_back['behavior']['active'] is True
            and login_back['behavior']['subscriptions']['total'] == 10
            and login_back['behavior']['pendingCount'] == 0
            and login_back['activity']['state'] == 'active' and login_back['business']['active'] is True
            and login_back['listenerCount'] == baseline_listeners + 3 + 1 + 10,
            login_back)

        # ===== 场景 E：睡眠不可被事件唤醒 =====
        await ev("window.__petRuntime.setFeatureFlag('behaviorPolicy', false); window.__petRuntime.setFeatureFlag('behaviorPolicy', true); true")
        await wait_for(lambda: ev("document.querySelector('.pet')?.getAttribute('data-state') === 'idle'"), timeout=4, interval=0.06)
        sleep_open = await ev("""(() => {
          const el = document.querySelector('.pet');
          el.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 500, clientY: 500 }));
          return true;
        })()""")
        await asyncio.sleep(0.12)
        sleep_click = await ev("""(() => {
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find(b => b.textContent && b.textContent.includes('让它休息'));
          if (!btn) return { clicked: false, menu: document.querySelector('.pet-menu')?.innerText || null };
          btn.click();
          return { clicked: true };
        })()""")
        sleep_wait = await wait_for(lambda: ev("document.querySelector('.pet')?.getAttribute('data-state') === 'sleep'"), timeout=2.5, interval=0.05)
        sleep_emit = await emit_event('user:returned', "{activityKind:'pointer', idleMs:60000, timestamp: Date.now()}")
        await asyncio.sleep(2.3)
        sleep_after = await ev("(()=>{const h=window.__petRuntime; const pet=document.querySelector('.pet'); return {petState:pet&&pet.getAttribute('data-state'), behavior:h.getBehavior(), ctx:h.getBehaviorContext(), ai:window.__pet73AIStats(), fetchUrls:window.__fetchUrls.slice()};})()")
        check('behavior_ui_sleep_not_woken_by_event', sleep_wait is True and sleep_emit['behavior']['pendingCount'] == 1
            and sleep_after['petState'] == 'sleep'
            and sleep_after['ai']['requests'] == 0
            and not any('/api/pet/think' in u for u in sleep_after['fetchUrls']),
            {'click': sleep_click, 'wait': sleep_wait, 'emit': sleep_emit['behavior'],
             'after': {'petState': sleep_after['petState'], 'behavior': sleep_after['behavior'], 'ai': sleep_after['ai']}})

        # ===== 场景 F：AI 开启时，AI 合法意图优先于事件建议，事件不触发 AI 请求 =====
        ai_setup = await ev("""(() => {
          const s = JSON.parse(localStorage.getItem('wb-pet-settings') || '{}');
          localStorage.setItem('wb-pet-settings', JSON.stringify({ ...s, enabled: true, roam: true, muted: true, character: 'calico-cat', aiEnabled: true }));
          localStorage.setItem('wb-pet-feature-flags', JSON.stringify({ version: 1, flags: { activity: true, businessEvents: true, behaviorPolicy: true } }));
          return true;
        })()""")
        await cmd('Page.reload')
        ai_ready = await wait_for(lambda: ev("""(()=>{
          const pet = document.querySelector('.pet'); const h = window.__petRuntime;
          if (!pet || pet.getAttribute('data-ready') !== 'true' || !h) return null;
          const a = h.getAdapter();
          return a && a.mounted && h.getState() === 'running' && window.__petAI ? { id: h.getInstanceId(), flags: h.getFeatureFlags(), behavior: h.getBehavior(), ai: window.__pet73AIStats(), petState: pet.getAttribute('data-state') } : null;
        })()"""), timeout=18)
        check('behavior_ui_ai_scenario_loaded_flags_persist', ai_ready and ai_ready['flags']['behaviorPolicy'] is True
            and ai_ready['behavior']['subscriptions']['total'] == 10 and ai_ready['ai']['enabled'] is True
            and ai_ready['ai']['requests'] == 0, ai_ready)
        provider_set = await ev("""(() => {
          window.__aiProviderCalls = 0;
          window.__petAI.setProvider({
            id: 'ui-test-provider',
            think: async () => {
              window.__aiProviderCalls++;
              return { action: 'sit', reason: 'ui-ai-priority', priority: 'normal', duration: 1600, interruptible: true };
            },
          });
          return true;
        })()""")
        # 等待 AI 缓存有一个已通过校验的意图（不主动发事件）
        cached = await wait_for(lambda: ev("(()=>{const s=window.__pet73AIStats(); return s.validResponses >= 1 ? s : null;})()"), timeout=14.0, interval=0.08)
        check('behavior_ui_ai_single_request_cached', cached and cached['requests'] == 1
            and cached['validResponses'] == 1,
            cached)
        await watch_pet_states()
        # 在 AI 缓存就绪且宠物处于自然 idle 窗口时同步发事件；等待下一次自然调度边界
        ai_emit = await emit_when_idle('user:returned', "{activityKind:'pointer', idleMs:60000, timestamp: Date.now()}")
        sit_seen = await wait_for(lambda: ev("(()=>{const s=window.__pet73AIStats(); return s.executed >= 1 && s.lastAction === 'sit' && (window.__petStates.includes('sit') || document.querySelector('.pet')?.getAttribute('data-state') === 'sit');})()"), timeout=10.0, interval=0.05)
        ai_after = await ev("(()=>{const h=window.__petRuntime; return {states:window.__petStates.slice(),petState:document.querySelector('.pet')?.getAttribute('data-state'),behavior:h.getBehavior(),ai:window.__pet73AIStats(),providerCalls:window.__aiProviderCalls,fetchUrls:window.__fetchUrls.slice()};})()")
        states_after_emit = ai_after['states']
        sit_index = states_after_emit.index('sit') if 'sit' in states_after_emit else -1
        look_index = states_after_emit.index('look') if 'look' in states_after_emit else 10**9
        check('behavior_ui_ai_intent_priority_over_event_suggestion', ai_emit and ai_emit.get('ok')
            and ai_emit['waited']['stateAtEmit'] == 'idle' and ai_emit['waited']['timedOut'] is False
            and ai_emit['behavior']['pendingCount'] == 1
            and sit_seen is True and sit_index >= 0 and sit_index < look_index
            and ai_after['ai']['executed'] >= 1 and ai_after['ai']['lastAction'] == 'sit'
            and ai_after['providerCalls'] == 1 and ai_after['ai']['requests'] == 1
            and not any('/api/pet/think' in u for u in ai_after['fetchUrls']),
            {'emit': ai_emit['behavior'], 'states': states_after_emit, 'sitIndex': sit_index, 'lookIndex': look_index,
             'ai': ai_after['ai'], 'providerCalls': ai_after['providerCalls']})
        # 事件突发不会增加 AI 请求次数
        requests_before_burst = ai_after['ai']['requests']
        await emit_event('user:returned', "{activityKind:'pointer', idleMs:60000, timestamp: Date.now()}")
        await emit_event('business:ui-signal', "{signalKey:'ai-panel-opened', timestamp: Date.now()}")
        await emit_event('user:activity', "{activityKind:'key', timestamp: Date.now()}")
        await emit_event('business:action-started', "{requestId:'biz-900', actionKey:'job.run', method:'POST', routeTemplate:'/api/jobs/:id/run', timestamp: Date.now()}")
        await emit_event('business:action-succeeded', "{requestId:'biz-900', actionKey:'job.run', status:200, durationMs:12, timestamp: Date.now()}")
        await asyncio.sleep(1.2)
        burst_after = await ev("(()=>{const h=window.__petRuntime; return {ai:window.__pet73AIStats(),providerCalls:window.__aiProviderCalls,behavior:h.getBehavior(),fetchUrls:window.__fetchUrls.slice()};})()")
        check('behavior_ui_event_burst_does_not_add_ai_requests', burst_after['ai']['requests'] == requests_before_burst
            and burst_after['providerCalls'] == 1
            and not any('/api/pet/think' in u for u in burst_after['fetchUrls']),
            {'before': requests_before_burst, 'after': burst_after['ai'], 'providerCalls': burst_after['providerCalls']})

        # ===== 场景 G：真实 App unmount 清理（含 behavior provider 注销） =====
        unmount = await ev("""(async()=>{
          const hook = window.__petRuntime;
          window.__pet73CapturedHook = hook;
          const aiHook = window.__petAI;
          const app = document.querySelector('#app').__vue_app__;
          const before = { id: hook.getInstanceId(), state: hook.getState(), behavior: hook.getBehavior() };
          app.unmount();
          await new Promise(x => setTimeout(x, 160));
          const registry = await import('/src/living-pet/adapter/registry.ts');
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const behaviorMod = await import('/src/living-pet/behavior/PetBehaviorCoordinator.ts');
          const after = {
            windowHookDeleted: window.__petRuntime === undefined,
            state: hook.getState(),
            adapter: hook.getAdapter(),
            listenerCount: hook.getListenerCount(),
            behavior: hook.getBehavior(),
            ctx: hook.getBehaviorContext(),
            registryAdapter: registry.getPetLayerAdapter(),
            host: hostMod.getPetRuntimeHost(),
            aiDisposedAfter: aiHook ? aiHook.getStats().disposed : null,
            petAIHookDeleted: window.__petAI === undefined,
            providerTakeNull: behaviorMod.takePetBehaviorProposal({
              enabled:true,hostVisible:true,documentHidden:false,roam:true,reducedMotion:false,
              menuOpen:false,dragging:false,busy:false,state:'idle',hasTarget:false,now:Date.now(),
            }) === null,
            unhandled: window.__unhandled || [],
          };
          return { before, after };
        })()""")
        after = unmount['after']
        check('behavior_ui_unmount_full_cleanup', unmount['before']['behavior']['subscriptions']['total'] == 10
            and after['windowHookDeleted'] is True and after['state'] == 'destroyed'
            and after['adapter'] is None and after['registryAdapter'] is None and after['host'] is None
            and after['listenerCount'] == 0 and after['behavior']['disposed'] is True
            and after['behavior']['active'] is False
            and after['behavior']['subscriptions']['total'] == 0
            and after['behavior']['pendingCount'] == 0
            and after['ctx']['user']['presence'] == 'unknown'
            and after['ctx']['page']['pageActive'] is False
            and after['aiDisposedAfter'] is True and after['petAIHookDeleted'] is True
            and after['providerTakeNull'] is True and len(after['unhandled']) == 0,
            {'before': unmount['before'], 'after': after})
        check('behavior_ui_no_console_errors_or_exceptions', len(errs) == 0 and len(excs) == 0,
            {'errs': errs[:8], 'excs': excs[:8]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'pet7_3_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        print('ERRS', errs[:8], 'EXCS', excs[:8])
        passed = (
            isinstance(result, dict)
            and result.get('ok') is True
            and isinstance(result.get('total'), int)
            and result.get('total', 0) > 0
            and not result.get('failed')
            and not result.get('console_errors')
            and not result.get('exceptions')
        )
        if not passed:
            print('RESULT FAIL')
            sys.exit(1)

if __name__ == '__main__':
    asyncio.run(main())
