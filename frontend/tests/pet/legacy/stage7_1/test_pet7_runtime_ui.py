import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9501
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4020'
_RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
_RESULT_DIR.mkdir(parents=True, exist_ok=True)

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
  } catch (e) {}
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  if (window.fetch && !window.fetch.__pet7Mocked) {
    const origFetch = window.fetch.bind(window);
    const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
    const mocked = async (input, init) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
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
    mocked.__pet7Mocked = true;
    window.fetch = mocked;
  }
})();
"""

async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=40 * 1024 * 1024) as ws:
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
                raise RuntimeError(str(r['exceptionDetails'])[:1000])
            return r.get('result', {}).get('value')

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail})
            print(('PASS' if ok else 'FAIL'), name, json.dumps(detail, ensure_ascii=False)[:500] if detail is not None else '')

        async def wait_for(fn, timeout=12.0):
            t0 = time.time()
            last = None
            while time.time() - t0 < timeout:
                last = await fn()
                if last:
                    return last
                await asyncio.sleep(0.12)
            return last

        async def nav(path, wait_ms=220):
            js = f"(async()=>{{const r=(await import('/src/router/index.ts')).default; await r.push({json.dumps(path)}); await new Promise(x=>setTimeout(x,{wait_ms})); return location.pathname;}})()"
            return await ev(js)

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        initial_ready = await wait_for(lambda: ev("(()=>{const h=window.__petRuntime; if(!h) return null; const a=h.getAdapter(); return a&&a.mounted&&h.getState()==='running'&&h.isObserverActive()?{state:h.getState(),id:h.getInstanceId(),startedAt:h.getStartedAt(),adapter:a,route:h.getRoute(),observer:h.isObserverActive(),hasPetAI:!!window.__petAI}:null;})()"), timeout=15)
        check('runtime_app_initial_single_instance', initial_ready and initial_ready['state'] == 'running'
            and isinstance(initial_ready['id'], str) and isinstance(initial_ready['startedAt'], (int, float))
            and initial_ready['adapter']['mounted'] is True and initial_ready['adapter']['hostVisible'] is True
            and initial_ready['adapter']['enabled'] is False and initial_ready['adapter']['pageVisible'] is True
            and initial_ready['hasPetAI'] is True and initial_ready['observer'] is True
            and initial_ready['route']['routePath'] == '/', initial_ready)
        initial_id = initial_ready['id']
        initial_started_at = initial_ready['startedAt']
        # 等待 Vue Router 初始导航/页面首次激活稳定后再订阅与断言，避免启动竞态
        await ev("new Promise((resolve) => setTimeout(() => resolve(true), 320))")

        # subscribe dev hook listeners for event integration checks
        await ev("""(() => {
          window.__pet7Events = [];
          window.__pet7Subs = [];
          const types = ['runtime:started','runtime:paused','runtime:resumed','runtime:destroyed','route:changed','page:activated','page:deactivated'];
          for (const t of types) {
            window.__pet7Subs.push(window.__petRuntime.on(t, (payload) => {
              window.__pet7Events.push({ type: t, payload });
            }));
          }
          return true;
        })()""")
        listeners_before = await ev("window.__petRuntime.getListenerCount()")

        # PetLayerAdapter pause/resume through Runtime -> existing PetAIController suspend/resume
        await ev("window.__pet7Events.length = 0")
        before_suspend = await ev("window.__petAI.getStats().suspended")
        await ev("window.__petRuntime.pause()")
        pause1 = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),events:window.__pet7Events.slice(),suspended:window.__petAI.getStats().suspended};})()")
        await ev("window.__petRuntime.pause()")
        pause2 = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),events:window.__pet7Events.slice(),suspended:window.__petAI.getStats().suspended};})()")
        await ev("window.__petRuntime.resume()")
        resume1 = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),events:window.__pet7Events.slice(),suspended:window.__petAI.getStats().suspended};})()")
        await ev("window.__petRuntime.resume()")
        resume2 = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),events:window.__pet7Events.slice(),suspended:window.__petAI.getStats().suspended,hasPet:!!document.querySelector('.pet-host')};})()")
        paused_events = [e for e in resume2['events'] if e['type'] == 'runtime:paused']
        resumed_events = [e for e in resume2['events'] if e['type'] == 'runtime:resumed']
        check('runtime_pause_resume_adapter_ai_lifecycle', before_suspend is False and pause1['state'] == 'paused' and pause1['suspended'] is True
            and pause2['state'] == 'paused' and len(paused_events) == 1
            and resume1['state'] == 'running' and resume1['suspended'] is False
            and resume2['state'] == 'running' and resume2['suspended'] is False and len(resumed_events) == 1
            and resume2['hasPet'] is True,
            {'before': before_suspend, 'pause1': {'state': pause1['state'], 'suspended': pause1['suspended']}, 'pause2': {'state': pause2['state'], 'suspended': pause2['suspended']},
             'resume1': {'state': resume1['state'], 'suspended': resume1['suspended']}, 'resume2': {'state': resume2['state'], 'suspended': resume2['suspended']},
             'pausedEvents': len(paused_events), 'resumedEvents': len(resumed_events)})

        # KeepAlive route cycle /file -> /todo -> /file
        await ev("window.__pet7Events.length = 0")
        await nav('/file', 280)
        await nav('/todo', 280)
        await nav('/file', 280)
        events = await ev("window.__pet7Events")
        route_events = [e['payload'] for e in events if e['type'] == 'route:changed']
        act_events = [e['payload'] for e in events if e['type'] == 'page:activated']
        deact_events = [e['payload'] for e in events if e['type'] == 'page:deactivated']
        route_pairs = [(p['fromRoutePath'], p['routePath']) for p in route_events]
        page_ids_act = [p['pageId'] for p in act_events]
        page_ids_deact = [p['pageId'] for p in deact_events]
        check('keepalive_route_changed_sequence', route_pairs == [('/', '/file'), ('/file', '/todo'), ('/todo', '/file')],
            {'route_pairs': route_pairs, 'route_events': route_events})
        check('keepalive_page_activated_sequence', page_ids_act == ['/file', '/todo', '/file'],
            {'activated': page_ids_act, 'events': act_events})
        check('keepalive_page_deactivated_sequence', page_ids_deact == ['/', '/file', '/todo'],
            {'deactivated': page_ids_deact, 'events': deact_events})
        check('keepalive_payloads_only_safe_metadata', all(set(p.keys()) == {'pageId', 'routeName', 'routePath', 'timestamp'} for p in act_events + deact_events)
            and all(set(p.keys()) == {'fromRouteName', 'fromRoutePath', 'routeName', 'routePath', 'timestamp'} for p in route_events),
            {'event_count': len(events)})
        after_cycle = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),id:h.getInstanceId(),startedAt:h.getStartedAt(),listenerCount:h.getListenerCount(),observer:h.isObserverActive(),route:h.getRoute()};})()")
        check('keepalive_runtime_not_recreated', after_cycle['state'] == 'running' and after_cycle['id'] == initial_id
            and after_cycle['startedAt'] == initial_started_at and after_cycle['listenerCount'] == listeners_before
            and after_cycle['observer'] is True and after_cycle['route']['routePath'] == '/file', after_cycle)

        # Query redaction on real route
        await nav('/todo', 220)
        await ev("window.__pet7Events.length = 0")
        await nav('/file?tab=shares&secret=QUERY_SECRET_VALUE', 250)
        q_events = await ev("window.__pet7Events")
        q_json = json.dumps(q_events, ensure_ascii=False)
        q_route = next((e['payload'] for e in q_events if e['type'] == 'route:changed'), None)
        check('route_query_redacted_in_app', q_route is not None and q_route['routePath'] == '/file'
            and 'QUERY_SECRET_VALUE' not in q_json and '"tab"' not in q_json and '"secret"' not in q_json,
            {'route': q_route, 'events': q_events})

        # Share token redaction on real route (public share route uses IndexView; mock API)
        await nav('/todo', 220)
        await ev("window.__pet7Events.length = 0")
        await nav('/s/TOPSECRETSHARE123?password=SHARE_PASSWORD_XYZ', 380)
        share_events = await ev("window.__pet7Events")
        share_json = json.dumps(share_events, ensure_ascii=False)
        share_route = next((e['payload'] for e in share_events if e['type'] == 'route:changed'), None)
        share_activated = [e['payload'] for e in share_events if e['type'] == 'page:activated']
        check('share_token_password_redacted_in_app', share_route is not None and share_route['routePath'] == '/s/:token'
            and any(p['routePath'] == '/s/:token' for p in share_activated)
            and 'TOPSECRETSHARE123' not in share_json and 'SHARE_PASSWORD_XYZ' not in share_json,
            {'route': share_route, 'activated': share_activated})
        await nav('/file', 250)

        # Rapid route switches: no duplicate activation, no listener growth, same runtime instance
        listeners_before_rapid = await ev("window.__petRuntime.getListenerCount()")
        await ev("window.__pet7Events.length = 0")
        for p in ['/todo', '/file', '/todo', '/file', '/todo']:
            await nav(p, 45)
        await asyncio.sleep(0.35)
        rapid_events = await ev("window.__pet7Events")
        rapid_routes = [e['payload'] for e in rapid_events if e['type'] == 'route:changed']
        rapid_act = [e['payload']['pageId'] for e in rapid_events if e['type'] == 'page:activated']
        rapid_deact = [e['payload']['pageId'] for e in rapid_events if e['type'] == 'page:deactivated']
        # no duplicate consecutive activation events for same page; alternating file/todo
        no_dup_act = all(rapid_act[i] != rapid_act[i - 1] for i in range(1, len(rapid_act)))
        no_dup_deact = all(rapid_deact[i] != rapid_deact[i - 1] for i in range(1, len(rapid_deact)))
        after_rapid = await ev("(()=>{const h=window.__petRuntime; return {state:h.getState(),id:h.getInstanceId(),listenerCount:h.getListenerCount(),route:h.getRoute()};})()")
        check('rapid_route_switch_no_duplicates_or_recreation', len(rapid_routes) == 5 and no_dup_act and no_dup_deact
            and after_rapid['id'] == initial_id and after_rapid['state'] == 'running'
            and after_rapid['listenerCount'] == listeners_before_rapid and after_rapid['route']['routePath'] == '/todo',
            {'routes': [p['routePath'] for p in rapid_routes], 'activated': rapid_act, 'deactivated': rapid_deact, 'after': after_rapid})

        # Layout unmount via /login (clearAuth), then restore /file -> KeepAlive boundary deactivated/activated, runtime same
        await ev("window.__pet7Events.length = 0")
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.clearAuth();
          await r.push('/login');
          await new Promise(x=>setTimeout(x,320));
        })()""")
        login_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname,state:h.getState(),id:h.getInstanceId(),adapter:h.getAdapter(),observer:h.isObserverActive(),events:window.__pet7Events};})()")
        login_events = login_state['events']
        login_route = next((e['payload'] for e in login_events if e['type'] == 'route:changed'), None)
        login_deact = [e['payload']['pageId'] for e in login_events if e['type'] == 'page:deactivated']
        check('layout_unmount_page_deactivated_and_host_hidden', login_state['path'] == '/login'
            and login_route is not None and login_route['routePath'] == '/login'
            and '/todo' in login_deact
            and login_state['state'] == 'running' and login_state['id'] == initial_id
            and login_state['observer'] is True
            and login_state['adapter']['mounted'] is True and login_state['adapter']['hostVisible'] is False
            and login_state['adapter']['pageVisible'] is False,
            {'path': login_state['path'], 'route': login_route, 'deactivated': login_deact, 'adapter': login_state['adapter'], 'state': login_state['state']})

        await ev("window.__pet7Events.length = 0")
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.setAuth('test-token', {userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'});
          await r.push('/file');
          await new Promise(x=>setTimeout(x,400));
        })()""")
        back_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname,state:h.getState(),id:h.getInstanceId(),adapter:h.getAdapter(),observer:h.isObserverActive(),route:h.getRoute(),events:window.__pet7Events,listenerCount:h.getListenerCount()};})()")
        back_events = back_state['events']
        back_act = [e['payload']['pageId'] for e in back_events if e['type'] == 'page:activated']
        back_route = next((e['payload'] for e in back_events if e['type'] == 'route:changed'), None)
        check('layout_remount_reactivates_without_new_runtime', back_state['path'] == '/file'
            and back_route is not None and back_route['routePath'] == '/file'
            and '/file' in back_act
            and back_state['state'] == 'running' and back_state['id'] == initial_id
            and back_state['adapter']['hostVisible'] is True and back_state['adapter']['pageVisible'] is True
            and back_state['observer'] is True and back_state['listenerCount'] == listeners_before,
            {'path': back_state['path'], 'route': back_route, 'activated': back_act, 'adapter': back_state['adapter'], 'id': back_state['id']})

        # Final: real App unmount -> PetLayer adapter disposed/unregistered, page deactivated, Runtime destroyed & listeners cleared
        # Final: real App unmount -> PetLayer adapter disposed/unregistered, page deactivated, Runtime destroyed & listeners cleared
        await ev("window.__pet7Events.length = 0")
        unmount_result = await ev("""(async()=>{
          const hook = window.__petRuntime;
          window.__pet7CapturedHook = hook;
          const aiHook = window.__petAI;
          const container = document.querySelector('#app');
          const app = container && container.__vue_app__;
          const before = { id: hook.getInstanceId(), state: hook.getState(), route: hook.getRoute(), aiDisposedBefore: aiHook ? aiHook.getStats().disposed : null };
          if (!app || typeof app.unmount !== 'function') return { ok:false, reason:'no app unmount', before };
          app.unmount();
          await new Promise(x=>setTimeout(x,120));
          const registry = await import('/src/living-pet/adapter/registry.ts');
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          return {
            ok: true, before,
            windowHookDeleted: window.__petRuntime === undefined,
            state: hook.getState(),
            adapter: hook.getAdapter(),
            listenerCount: hook.getListenerCount(),
            observerActive: hook.isObserverActive(),
            registryAdapter: registry.getPetLayerAdapter(),
            host: hostMod.getPetRuntimeHost(),
            aiDisposedAfter: aiHook ? aiHook.getStats().disposed : null,
            petAIHookDeleted: window.__petAI === undefined,
            events: window.__pet7Events.slice(),
            unhandled: window.__unhandled || [],
          };
        })()""")
        unmount_events = unmount_result.get('events') or []
        destroyed_events = [e for e in unmount_events if e['type'] == 'runtime:destroyed']
        unmount_deact = [e['payload']['pageId'] for e in unmount_events if e['type'] == 'page:deactivated']
        check('app_unmount_petlayer_adapter_runtime_cleanup', unmount_result.get('ok') is True
            and unmount_result.get('windowHookDeleted') is True
            and unmount_result.get('state') == 'destroyed'
            and unmount_result.get('adapter') is None
            and unmount_result.get('listenerCount') == 0
            and unmount_result.get('observerActive') is False
            and unmount_result.get('registryAdapter') is None
            and unmount_result.get('host') is None
            and unmount_result.get('aiDisposedAfter') is True and unmount_result.get('petAIHookDeleted') is True
            and len(destroyed_events) == 1 and '/file' in unmount_deact
            and len(unmount_result.get('unhandled') or []) == 0,
            {'result': {k: unmount_result.get(k) for k in ['ok','before','windowHookDeleted','state','adapter','listenerCount','observerActive','registryAdapter','host','aiDisposedAfter','petAIHookDeleted','unhandled'] if k in unmount_result},
             'destroyedEvents': len(destroyed_events), 'deactivated': unmount_deact})

        check('runtime_ui_no_console_errors_or_js_exceptions', len(errs) == 0 and len(excs) == 0,
            {'errs': errs[:6], 'excs': excs[:6]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'pet7_runtime_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        print('ERRS', errs[:6], 'EXCS', excs[:6])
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
