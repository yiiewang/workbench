import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9503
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
  if (window.fetch && !window.fetch.__pet72Mocked) {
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
    mocked.__pet72Mocked = true;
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
                raise RuntimeError(str(r['exceptionDetails'])[:1200])
            return r.get('result', {}).get('value')

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail})
            print(('PASS' if ok else 'FAIL'), name, json.dumps(detail, ensure_ascii=False)[:600] if detail is not None else '')

        async def wait_for(fn, timeout=15.0):
            t0 = time.time()
            last = None
            while time.time() - t0 < timeout:
                last = await fn()
                if last:
                    return last
                await asyncio.sleep(0.12)
            return last

        async def wait_ready():
            return await wait_for(lambda: ev("""(()=>{
              const h = window.__petRuntime;
              if (!h) return null;
              const a = h.getAdapter();
              return a && a.mounted && h.getState() === 'running' && h.isObserverActive() ? {
                state: h.getState(), id: h.getInstanceId(), startedAt: h.getStartedAt(),
                adapter: a, route: h.getRoute(), observer: h.isObserverActive(),
                flags: h.getFeatureFlags(), activity: h.getActivity(), business: h.getBusiness(),
                hasPetAI: !!window.__petAI,
              } : null;
            })()"""), timeout=18)

        async def subscribe_events():
            await ev("""(() => {
              window.__pet72Events = [];
              window.__pet72Subs = [];
              const types = ['runtime:started','runtime:paused','runtime:resumed','runtime:destroyed','route:changed',
                'page:activated','page:deactivated','user:activity','user:idle','user:returned',
                'business:action-started','business:action-succeeded','business:action-failed',
                'business:ui-signal','runtime:feature-changed'];
              for (const t of types) {
                window.__pet72Subs.push(window.__petRuntime.on(t, (payload) => {
                  window.__pet72Events.push({ type: t, payload });
                }));
              }
              return true;
            })()""")

        async def nav(path, wait_ms=220):
            js = f"(async()=>{{const r=(await import('/src/router/index.ts')).default; await r.push({json.dumps(path)}); await new Promise(x=>setTimeout(x,{wait_ms})); return location.pathname;}})()"
            return await ev(js)

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        initial = await wait_ready()
        check('app_default_flags_off_and_zero_hooks', initial and initial['state'] == 'running'
            and initial['flags']['activity'] is False and initial['flags']['businessEvents'] is False and initial['flags']['behaviorPolicy'] is False and initial['flags']['uiWorldGeometry'] is False
            and initial['activity']['state'] == 'inactive' and initial['activity']['inputListeners'] == 0
            and initial['activity']['visibilityListener'] == 0 and initial['activity']['routeSubscriptions'] == 0
            and initial['activity']['timerActive'] is False
            and initial['business']['active'] is False and initial['business']['routeSubscriptions'] == 0
            and initial['business']['actionObserverRegistered'] is False and initial['business']['uiListeners'] == 0
            and initial['adapter']['mounted'] is True and initial['adapter']['hostVisible'] is True
            and initial['route']['routePath'] == '/', initial)
        initial_id = initial['id']
        initial_started_at = initial['startedAt']
        await subscribe_events()
        baseline_listeners = await ev("window.__petRuntime.getListenerCount()")
        check('app_subscribed_event_listeners_baseline', baseline_listeners == 15, {'baseline': baseline_listeners})
        await asyncio.sleep(0.25)
        baseline_events = await ev("window.__pet72Events.slice()")
        check('app_default_off_no_events', len(baseline_events) == 0, baseline_events)

        # 数据损坏/版本不兼容：重载后全部关闭
        await ev("localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version: 99, flags: {activity: true, businessEvents: true, behaviorPolicy: true, uiWorldGeometry: true}}))")
        await cmd('Page.reload')
        reloaded = await wait_ready()
        check('app_bad_flags_version_fallback_off', reloaded and reloaded['flags']['activity'] is False
            and reloaded['flags']['businessEvents'] is False and reloaded['flags']['behaviorPolicy'] is False and reloaded['flags']['uiWorldGeometry'] is False
            and reloaded['activity']['state'] == 'inactive' and reloaded['activity']['inputListeners'] == 0
            and reloaded['business']['uiListeners'] == 0 and reloaded['business']['routeSubscriptions'] == 0,
            {'flags': reloaded and reloaded['flags'], 'activity': reloaded and reloaded['activity'], 'business': reloaded and reloaded['business']})
        await subscribe_events()
        baseline_listeners = await ev("window.__petRuntime.getListenerCount()")
        initial_id = reloaded['id']
        initial_started_at = reloaded['startedAt']

        # 打开 activity：独立启用 + 初始 active/user:activity + 持久化格式
        await ev("window.__pet72Events.length = 0")
        enabled_activity = await ev("window.__petRuntime.setFeatureFlag('activity', true)")
        await asyncio.sleep(0.16)
        act_state = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),state:h.getState(),id:h.getInstanceId(),events:window.__pet72Events.slice(),stored:localStorage.getItem('wb-pet-feature-flags')};})()")
        f_events = [e for e in act_state['events'] if e['type'] == 'runtime:feature-changed']
        u_events = [e for e in act_state['events'] if e['type'] == 'user:activity']
        stored_ok = False
        try:
            parsed = json.loads(act_state['stored'])
            stored_ok = parsed.get('version') == 1 and parsed.get('flags') == {'activity': True, 'businessEvents': False, 'behaviorPolicy': False, 'businessReminders': False, 'uiWorldGeometry': False, 'uiWorldMove': False, 'visualPlayfulness': False}
        except Exception:
            stored_ok = False
        check('app_enable_activity_independent', enabled_activity is True and act_state['flags']['activity'] is True
            and act_state['flags']['businessEvents'] is False and act_state['flags']['behaviorPolicy'] is False and act_state['flags']['uiWorldGeometry'] is False and act_state['state'] == 'running' and act_state['id'] == initial_id
            and len(f_events) == 1 and f_events[0]['payload']['feature'] == 'activity'
            and f_events[0]['payload']['enabled'] is True
            and set(f_events[0]['payload'].keys()) == {'feature', 'enabled', 'timestamp'}
            and act_state['activity']['state'] == 'active' and act_state['activity']['inputListeners'] == 6
            and act_state['activity']['visibilityListener'] == 1 and act_state['activity']['routeSubscriptions'] == 3
            and act_state['activity']['timerActive'] is True
            and act_state['business']['active'] is False and act_state['business']['uiListeners'] == 0
            and act_state['business']['routeSubscriptions'] == 0
            and len(u_events) == 1 and u_events[0]['payload']['activityKind'] == 'page'
            and stored_ok,
            {'flags': act_state['flags'], 'activity': act_state['activity'], 'business': act_state['business'], 'f': f_events, 'u': u_events, 'stored': act_state['stored']})

        # 真实键盘/滚轮输入节流 + 载荷无敏感内容
        await ev("window.__pet72Events.length = 0")
        await ev("window.dispatchEvent(new KeyboardEvent('keydown', { key: 'SECRET_KEY_SENTINEL', code: 'KeyS', ctrlKey: false, metaKey: false })); window.dispatchEvent(new WheelEvent('wheel', { deltaY: 12, clientX: 5, clientY: 7 })); true")
        await asyncio.sleep(0.1)
        within = await ev("window.__pet72Events.filter(e=>e.type==='user:activity').slice()")
        check('app_activity_throttle_within_5s_suppressed', len(within) == 0, within)
        await asyncio.sleep(5.15)
        await ev("window.__pet72Events.length = 0")
        await ev("window.dispatchEvent(new WheelEvent('wheel', { deltaY: 12, clientX: 5, clientY: 7 })); true")
        await asyncio.sleep(0.1)
        after_throttle = await ev("(()=>{const h=window.__petRuntime; return {events:window.__pet72Events.filter(e=>e.type==='user:activity').slice(), diag:h.getActivity()};})()")
        check('app_activity_emits_after_5s_safe_payload', len(after_throttle['events']) == 1
            and after_throttle['events'][0]['payload']['activityKind'] == 'wheel'
            and set(after_throttle['events'][0]['payload'].keys()) == {'activityKind', 'timestamp'}
            and 'SECRET_KEY_SENTINEL' not in json.dumps(after_throttle['events'])
            and after_throttle['diag']['inputListeners'] == 6 and after_throttle['diag']['timerActive'] is True,
            after_throttle)
        await ev("window.dispatchEvent(new Event('keydown')); window.dispatchEvent(new PointerEvent('pointerdown', {bubbles:false})); true")
        await asyncio.sleep(0.06)
        still_one = await ev("window.__pet72Events.filter(e=>e.type==='user:activity').length")
        check('app_activity_immediate_repeat_suppressed', still_one == 1, {'count': still_one})

        # 隐藏/恢复（visibilityState 覆盖 + visibilitychange）
        await ev("window.__pet72Events.length = 0; Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true }); document.dispatchEvent(new Event('visibilitychange')); true")
        await asyncio.sleep(0.1)
        hidden_state = await ev("(()=>{const h=window.__petRuntime; return {activity:h.getActivity(),events:window.__pet72Events.slice()};})()")
        await ev("window.dispatchEvent(new PointerEvent('pointerdown', {bubbles:false})); true")
        await asyncio.sleep(0.06)
        hidden_events_after = await ev("window.__pet72Events.filter(e=>e.type==='user:activity' || e.type==='user:idle' || e.type==='user:returned').length")
        check('app_page_hidden_inactive_cleans_inputs_timer', hidden_state['activity']['state'] == 'inactive'
            and hidden_state['activity']['inputListeners'] == 0 and hidden_state['activity']['visibilityListener'] == 1
            and hidden_state['activity']['timerActive'] is False and hidden_state['activity']['routeSubscriptions'] == 3
            and len([e for e in hidden_state['events'] if e['type'] in ('user:idle', 'user:returned')]) == 0
            and hidden_events_after == 0,
            {'hidden': hidden_state['activity'], 'events': hidden_state['events'], 'after': hidden_events_after})
        await ev("Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true }); document.dispatchEvent(new Event('visibilitychange')); true")
        await asyncio.sleep(0.1)
        visible_state = await ev("(()=>{const h=window.__petRuntime; return {activity:h.getActivity(),events:window.__pet72Events.filter(e=>e.type==='user:activity' || e.type==='user:returned').slice()};})()")
        check('app_page_visible_restores_active', visible_state['activity']['state'] == 'active'
            and visible_state['activity']['inputListeners'] == 6 and visible_state['activity']['visibilityListener'] == 1
            and visible_state['activity']['timerActive'] is True and len(visible_state['events']) == 1
            and visible_state['events'][0]['type'] == 'user:activity'
            and visible_state['events'][0]['payload']['activityKind'] == 'visibility',
            visible_state)
        await ev("try { delete document.visibilityState; } catch (e) {} true")

        # 打开 businessEvents：独立启用 + 安全 CustomEvent 桥接
        await ev("window.__pet72Events.length = 0")
        await ev("window.__petRuntime.setFeatureFlag('businessEvents', true)")
        await asyncio.sleep(0.15)
        biz_state = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),state:h.getState(),id:h.getInstanceId(),events:window.__pet72Events.slice()};})()")
        biz_f = [e for e in biz_state['events'] if e['type'] == 'runtime:feature-changed']
        check('app_enable_business_independent', biz_state['flags']['activity'] is True and biz_state['flags']['businessEvents'] is True
            and biz_state['state'] == 'running' and biz_state['id'] == initial_id
            and len(biz_f) == 1 and biz_f[0]['payload']['feature'] == 'businessEvents' and biz_f[0]['payload']['enabled'] is True
            and biz_state['business']['active'] is True and biz_state['business']['uiListeners'] == 2
            and biz_state['business']['actionObserverRegistered'] is True and biz_state['business']['routeSubscriptions'] == 1
            and biz_state['activity']['state'] == 'active' and biz_state['activity']['inputListeners'] == 6,
            {'flags': biz_state['flags'], 'activity': biz_state['activity'], 'business': biz_state['business'], 'f': biz_f})
        await ev("window.__pet72Events.length = 0; window.dispatchEvent(new Event('workbench:ai-open')); window.dispatchEvent(new Event('aijobs:changed')); true")
        await asyncio.sleep(0.08)
        ui_safe = await ev("window.__pet72Events.filter(e=>e.type==='business:ui-signal').slice()")
        check('app_ui_safe_custom_events_bridge', len(ui_safe) == 2
            and ui_safe[0]['payload']['signalKey'] == 'ai-panel-opened'
            and ui_safe[1]['payload']['signalKey'] == 'ai-jobs-changed'
            and all(set(e['payload'].keys()) == {'signalKey', 'timestamp'} for e in ui_safe), ui_safe)
        await ev("window.__pet72Events.length = 0; window.dispatchEvent(new CustomEvent('workbench:ai-open', {detail:{token:'UI_DETAIL_TOKEN_SENTINEL'}})); window.dispatchEvent(new CustomEvent('aijobs:changed', {detail:{filePath:'/UI_DETAIL_PATH_SENTINEL'}})); window.dispatchEvent(new Event('aijobs:select')); true")
        await asyncio.sleep(0.08)
        detail_events = await ev("window.__pet72Events.filter(e=>e.type==='business:ui-signal' || e.type.startsWith('business:action')).slice()")
        check('app_ui_detail_events_not_bridged', len(detail_events) == 0 and 'UI_DETAIL_TOKEN_SENTINEL' not in json.dumps(detail_events)
            and 'UI_DETAIL_PATH_SENTINEL' not in json.dumps(detail_events), detail_events)

        # job.run API 白名单成功 + 哨兵不进入事件 + API 行为保持
        await ev("window.__pet72Events.length = 0")
        job_res = await ev("""(async()=>{
          const origFetch = window.fetch;
          const calls = [];
          window.fetch = async (input, init) => {
            const url = typeof input === 'string' ? input : (input && input.url) || '';
            calls.push({ url, method: init && init.method, headers: init && init.headers, body: init && init.body });
            return new Response(JSON.stringify({ code: 0, msg: 'ok', data: { secret: 'UI_RESPONSE_SENTINEL', value: 7 } }), {
              status: 200, headers: { 'Content-Type': 'application/json' },
            });
          };
          const origToken = localStorage.getItem('workbench_auth_token');
          localStorage.setItem('workbench_auth_token', 'UI_TOKEN_SENTINEL');
          try {
            const common = await import('/src/lib/common.ts');
            const result = await common.apiCall('/api/jobs/999/run?token=UI_QUERY_SENTINEL&path=/UI_FILE_SENTINEL', {
              method: 'POST',
              headers: { 'X-Sensitive': 'UI_HEADER_SENTINEL' },
              json: { prompt: 'UI_BODY_SENTINEL' },
            });
            return { ok: true, result, calls };
          } catch (e) {
            return { ok: false, error: String(e && e.message || e), calls };
          } finally {
            window.fetch = origFetch;
            if (origToken === null) localStorage.removeItem('workbench_auth_token'); else localStorage.setItem('workbench_auth_token', origToken);
          }
        })()""")
        await asyncio.sleep(0.08)
        job_events = await ev("window.__pet72Events.filter(e=>e.type.startsWith('business:action')).slice()")
        job_event_json = json.dumps(job_events)
        job_call = job_res['calls'][0] if job_res and job_res.get('calls') else None
        started = next((e for e in job_events if e['type'] == 'business:action-started'), None)
        succeeded = next((e for e in job_events if e['type'] == 'business:action-succeeded'), None)
        check('app_job_run_api_success_and_payload_contract', job_res and job_res.get('ok') is True
            and job_res['result'].get('secret') == 'UI_RESPONSE_SENTINEL' and job_res['result'].get('value') == 7
            and len(job_events) == 2 and started and succeeded
            and started['payload']['actionKey'] == 'job.run' and started['payload']['method'] == 'POST'
            and started['payload']['routeTemplate'] == '/api/jobs/:id/run'
            and succeeded['payload']['requestId'] == started['payload']['requestId']
            and succeeded['payload']['status'] == 200 and succeeded['payload']['durationMs'] >= 0
            and set(started['payload'].keys()) == {'requestId', 'actionKey', 'method', 'routeTemplate', 'timestamp'}
            and set(succeeded['payload'].keys()) == {'requestId', 'actionKey', 'status', 'durationMs', 'timestamp'},
            {'job': job_res and {'ok': job_res.get('ok'), 'result': job_res.get('result'), 'error': job_res.get('error')}, 'events': job_events})
        check('app_job_run_no_sensitive_leak_and_api_unchanged', not any(s in job_event_json for s in [
            'UI_RESPONSE_SENTINEL', 'UI_TOKEN_SENTINEL', 'UI_QUERY_SENTINEL', 'UI_FILE_SENTINEL',
            'UI_HEADER_SENTINEL', 'UI_BODY_SENTINEL', '999', 'Authorization', 'X-Sensitive',
        ]) and job_call and 'UI_QUERY_SENTINEL' in job_call['url']
            and job_call['headers']['Authorization'] == 'Bearer UI_TOKEN_SENTINEL'
            and job_call['headers']['X-Sensitive'] == 'UI_HEADER_SENTINEL'
            and job_call['body'] == json.dumps({'prompt': 'UI_BODY_SENTINEL'}, separators=(',', ':')),
            {'json': job_event_json[:1200], 'call': {'url': job_call and job_call['url'], 'headers': job_call and job_call['headers'], 'body': job_call and job_call['body']}})

        # 非白名单接口不触发
        await ev("window.__pet72Events.length = 0")
        non_res = await ev("""(async()=>{
          const origFetch = window.fetch;
          let count = 0;
          window.fetch = async () => { count++; return new Response(JSON.stringify({ code: 0, msg: 'ok', data: {} }), { status: 200, headers: { 'Content-Type': 'application/json' } }); };
          try {
            const common = await import('/src/lib/common.ts');
            await common.apiCall('/api/inbox/123/read', { method: 'POST', json: { x: 'NON_WHITELIST_SENTINEL' } });
            await common.apiCall('/api/tasks/1', { method: 'PATCH', json: { task: 'TASK_SENTINEL' } });
            await common.apiCall('/api/ai/chat', { method: 'POST', json: { messages: 'CHAT_SENTINEL' } });
            await common.apiCall('/api/jobs/1/run', { method: 'GET' });
            return { ok: true, count };
          } catch (e) {
            return { ok: false, error: String(e && e.message || e), count };
          } finally {
            window.fetch = origFetch;
          }
        })()""")
        await asyncio.sleep(0.08)
        non_events = await ev("window.__pet72Events.filter(e=>e.type.startsWith('business:')).slice()")
        check('app_non_whitelist_api_no_events', non_res and non_res.get('ok') is True and non_res.get('count') == 4
            and len(non_events) == 0, {'non_res': non_res, 'events': non_events})

        # job.run 失败分类（server）
        await ev("window.__pet72Events.length = 0")
        server_res = await ev("""(async()=>{
          const origFetch = window.fetch;
          window.fetch = async () => new Response(JSON.stringify({ code: 50000, msg: 'UI_SERVER_MSG_SENTINEL', data: { secret: 'UI_SERVER_DATA_SENTINEL' } }), { status: 500, headers: { 'Content-Type': 'application/json' } });
          try {
            const common = await import('/src/lib/common.ts');
            await common.apiCall('/api/jobs/5/run', { method: 'POST' });
            return { threw: false };
          } catch (e) {
            return { threw: true, status: e && e.status, code: e && e.code, msg: e && e.msg, data: e && e.data };
          } finally {
            window.fetch = origFetch;
          }
        })()""")
        await asyncio.sleep(0.08)
        server_events = await ev("window.__pet72Events.filter(e=>e.type==='business:action-failed').slice()")
        server_all = await ev("window.__pet72Events.filter(e=>e.type.startsWith('business:action')).slice()")
        check('app_job_run_failure_classified_no_raw_error', server_res and server_res.get('threw') is True
            and server_res.get('status') == 500 and server_res.get('code') == 50000
            and server_res.get('msg') == 'UI_SERVER_MSG_SENTINEL'
            and server_res.get('data', {}).get('secret') == 'UI_SERVER_DATA_SENTINEL'
            and len(server_events) == 1 and server_events[0]['payload']['errorCategory'] == 'server'
            and server_events[0]['payload']['status'] == 500
            and 'UI_SERVER_MSG_SENTINEL' not in json.dumps(server_all)
            and 'UI_SERVER_DATA_SENTINEL' not in json.dumps(server_all),
            {'res': server_res, 'events': server_all})

        # 开关独立启停，互不影响
        await ev("window.__pet72Events.length = 0")
        await ev("window.__petRuntime.setFeatureFlag('activity', false)")
        await asyncio.sleep(0.12)
        ind_state = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),state:h.getState(),id:h.getInstanceId(),events:window.__pet72Events.slice()};})()")
        await ev("window.__pet72Events.length = 0; window.dispatchEvent(new Event('workbench:ai-open')); true")
        await asyncio.sleep(0.06)
        ind_ui = await ev("window.__pet72Events.filter(e=>e.type==='business:ui-signal').length")
        check('app_disable_activity_keeps_business_active', ind_state['flags']['activity'] is False
            and ind_state['flags']['businessEvents'] is True
            and ind_state['activity']['state'] == 'inactive' and ind_state['activity']['inputListeners'] == 0
            and ind_state['activity']['visibilityListener'] == 0 and ind_state['activity']['routeSubscriptions'] == 0
            and ind_state['activity']['timerActive'] is False
            and ind_state['business']['active'] is True and ind_state['business']['uiListeners'] == 2
            and ind_state['business']['actionObserverRegistered'] is True and ind_ui == 1
            and ind_state['state'] == 'running' and ind_state['id'] == initial_id,
            {'flags': ind_state['flags'], 'activity': ind_state['activity'], 'business': ind_state['business'], 'ui': ind_ui})
        await ev("window.__pet72Events.length = 0; window.__petRuntime.setFeatureFlag('businessEvents', false)")
        await asyncio.sleep(0.12)
        biz_off = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),state:h.getState(),id:h.getInstanceId()};})()")
        check('app_disable_business_only_self', biz_off['flags']['businessEvents'] is False
            and biz_off['business']['active'] is False and biz_off['business']['uiListeners'] == 0
            and biz_off['business']['actionObserverRegistered'] is False and biz_off['business']['routeSubscriptions'] == 0
            and biz_off['activity']['state'] == 'inactive'
            and biz_off['state'] == 'running' and biz_off['id'] == initial_id, biz_off)
        # 重新启用两者，用于后续 App 集成路由/KeepAlive/登录页测试
        await ev("window.__petRuntime.setFeatureFlag('activity', true); window.__petRuntime.setFeatureFlag('businessEvents', true); true")
        await asyncio.sleep(0.16)
        reenabled = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),state:h.getState(),id:h.getInstanceId(),listenerCount:h.getListenerCount()};})()")
        check('app_reenable_both_active', reenabled['flags']['activity'] is True and reenabled['flags']['businessEvents'] is True
            and reenabled['activity']['state'] == 'active' and reenabled['activity']['inputListeners'] == 6
            and reenabled['activity']['visibilityListener'] == 1 and reenabled['activity']['routeSubscriptions'] == 3
            and reenabled['activity']['timerActive'] is True
            and reenabled['business']['active'] is True and reenabled['business']['uiListeners'] == 2
            and reenabled['business']['actionObserverRegistered'] is True and reenabled['business']['routeSubscriptions'] == 1
            and reenabled['state'] == 'running' and reenabled['id'] == initial_id
            and reenabled['listenerCount'] == baseline_listeners + 4,
            reenabled)
        baseline_events_listeners = baseline_listeners + 4

        # KeepAlive 路由切换：稳定、无重复监听/事件/销毁
        await ev("window.__pet72Events.length = 0")
        await nav('/file', 260); await nav('/todo', 260); await nav('/file', 260)
        keepalive = await ev("(()=>{const h=window.__petRuntime; return {route:h.getRoute(),id:h.getInstanceId(),state:h.getState(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),events:window.__pet72Events.slice()};})()")
        ka_user_events = [e for e in keepalive['events'] if e['type'].startswith('user:')]
        ka_biz_events = [e for e in keepalive['events'] if e['type'].startswith('business:')]
        ka_route_events = [e for e in keepalive['events'] if e['type'] == 'route:changed']
        check('app_keepalive_routes_keep_modules_stable', keepalive['route']['routePath'] == '/file'
            and keepalive['id'] == initial_id and keepalive['state'] == 'running'
            and keepalive['activity']['state'] == 'active' and keepalive['activity']['inputListeners'] == 6
            and keepalive['activity']['visibilityListener'] == 1 and keepalive['activity']['routeSubscriptions'] == 3
            and keepalive['activity']['timerActive'] is True
            and keepalive['business']['active'] is True and keepalive['business']['uiListeners'] == 2
            and keepalive['business']['routeSubscriptions'] == 1
            and keepalive['listenerCount'] == baseline_events_listeners
            and len(ka_route_events) == 3 and len(ka_user_events) == 0 and len(ka_biz_events) == 0,
            {'route': keepalive['route'], 'activity': keepalive['activity'], 'business': keepalive['business'], 'listeners': keepalive['listenerCount'], 'routeEvents': len(ka_route_events), 'userEvents': len(ka_user_events)})

        # 快速路由切换：无重复订阅/泄漏
        await ev("window.__pet72Events.length = 0")
        for p in ['/todo', '/file', '/todo', '/file', '/todo']:
            await nav(p, 45)
        await asyncio.sleep(0.25)
        rapid = await ev("(()=>{const h=window.__petRuntime; return {route:h.getRoute(),id:h.getInstanceId(),state:h.getState(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),routeChanges:window.__pet72Events.filter(e=>e.type==='route:changed').length,userEvents:window.__pet72Events.filter(e=>e.type.startsWith('user:')).length};})()")
        check('app_rapid_route_switch_no_duplicates', rapid['route']['routePath'] == '/todo'
            and rapid['id'] == initial_id and rapid['state'] == 'running'
            and rapid['activity']['state'] == 'active' and rapid['activity']['inputListeners'] == 6
            and rapid['activity']['routeSubscriptions'] == 3 and rapid['activity']['timerActive'] is True
            and rapid['business']['active'] is True and rapid['business']['uiListeners'] == 2
            and rapid['business']['routeSubscriptions'] == 1
            and rapid['listenerCount'] == baseline_events_listeners
            and rapid['routeChanges'] == 5 and rapid['userEvents'] == 0,
            rapid)

        # 不合格路由 /s/:token：模块 inactive/detach，输入与 UI 事件不产生
        await nav('/file', 240)
        await ev("window.__pet72Events.length = 0")
        await nav('/s/UI_SHARE_TOKEN_SENTINEL?password=UI_SHARE_PASSWORD_SENTINEL', 320)
        share_state = await ev("(()=>{const h=window.__petRuntime; return {route:h.getRoute(),id:h.getInstanceId(),state:h.getState(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),events:window.__pet72Events.slice()};})()")
        share_json = json.dumps(share_state)
        await ev("window.__pet72Events.length = 0; window.dispatchEvent(new PointerEvent('pointerdown', {bubbles:false})); window.dispatchEvent(new KeyboardEvent('keydown', {key:'q'})); window.dispatchEvent(new Event('workbench:ai-open')); true")
        await asyncio.sleep(0.08)
        share_after = await ev("window.__pet72Events.filter(e=>e.type.startsWith('user:') || e.type.startsWith('business:')).slice()")
        check('app_share_route_inactive_detached_no_sensitive_leak', share_state['route']['routePath'] == '/s/:token'
            and share_state['state'] == 'running' and share_state['id'] == initial_id
            and share_state['activity']['state'] == 'inactive' and share_state['activity']['inputListeners'] == 0
            and share_state['activity']['visibilityListener'] == 0 and share_state['activity']['timerActive'] is False
            and share_state['business']['active'] is False and share_state['business']['uiListeners'] == 0
            and share_state['business']['actionObserverRegistered'] is False
            and share_state['listenerCount'] == baseline_events_listeners
            and len(share_after) == 0
            and 'UI_SHARE_TOKEN_SENTINEL' not in share_json and 'UI_SHARE_PASSWORD_SENTINEL' not in share_json,
            {'route': share_state['route'], 'activity': share_state['activity'], 'business': share_state['business'], 'after': share_after})
        await ev("window.__pet72Events.length = 0")
        await nav('/file', 280)
        back_from_share = await ev("(()=>{const h=window.__petRuntime; return {route:h.getRoute(),id:h.getInstanceId(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),events:window.__pet72Events.slice()};})()")
        check('app_share_route_back_restores_modules', back_from_share['route']['routePath'] == '/file'
            and back_from_share['id'] == initial_id
            and back_from_share['activity']['state'] == 'active' and back_from_share['activity']['inputListeners'] == 6
            and back_from_share['activity']['visibilityListener'] == 1 and back_from_share['activity']['routeSubscriptions'] == 3
            and back_from_share['business']['active'] is True and back_from_share['business']['uiListeners'] == 2
            and back_from_share['business']['actionObserverRegistered'] is True
            and back_from_share['listenerCount'] == baseline_events_listeners
            and any(e['type'] == 'user:activity' and e['payload']['activityKind'] == 'page' for e in back_from_share['events']),
            {'route': back_from_share['route'], 'activity': back_from_share['activity'], 'business': back_from_share['business'], 'events': back_from_share['events']})

        # 登录页排除（布局卸载 + 路由不合格）
        await ev("window.__pet72Events.length = 0")
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.clearAuth();
          await r.push('/login');
          await new Promise(x=>setTimeout(x,350));
        })()""")
        login_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname,route:h.getRoute(),id:h.getInstanceId(),state:h.getState(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),events:window.__pet72Events.slice()};})()")
        login_user_biz_events = [e for e in login_state['events'] if e['type'].startswith('user:') or e['type'].startswith('business:')]
        await ev("window.__pet72Events.length = 0; window.dispatchEvent(new PointerEvent('pointerdown', {bubbles:false})); window.dispatchEvent(new KeyboardEvent('keydown', {key:'q'})); window.dispatchEvent(new Event('workbench:ai-open')); true")
        await asyncio.sleep(0.08)
        login_after = await ev("window.__pet72Events.filter(e=>e.type.startsWith('user:') || e.type.startsWith('business:')).slice()")
        check('app_login_page_excluded_and_layout_unmounted', login_state['path'] == '/login'
            and login_state['route']['routePath'] == '/login'
            and login_state['state'] == 'running' and login_state['id'] == initial_id
            and login_state['activity']['state'] == 'inactive' and login_state['activity']['inputListeners'] == 0
            and login_state['activity']['visibilityListener'] == 0 and login_state['activity']['timerActive'] is False
            and login_state['business']['active'] is False and login_state['business']['uiListeners'] == 0
            and login_state['business']['actionObserverRegistered'] is False
            and login_state['listenerCount'] == baseline_events_listeners
            and len(login_user_biz_events) == 0 and len(login_after) == 0
            and any(e['type'] == 'page:deactivated' for e in login_state['events'])
            and not any(e['type'] == 'runtime:started' for e in login_state['events']),
            {'path': login_state['path'], 'activity': login_state['activity'], 'business': login_state['business'], 'userBiz': login_user_biz_events, 'after': login_after})
        await ev("window.__pet72Events.length = 0")
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.setAuth('test-token', {userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'});
          await r.push('/file');
          await new Promise(x=>setTimeout(x,420));
        })()""")
        login_back = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname,route:h.getRoute(),id:h.getInstanceId(),state:h.getState(),activity:h.getActivity(),business:h.getBusiness(),listenerCount:h.getListenerCount(),events:window.__pet72Events.slice()};})()")
        check('app_login_back_restores_without_new_runtime', login_back['path'] == '/file'
            and login_back['route']['routePath'] == '/file'
            and login_back['id'] == initial_id and login_back['state'] == 'running'
            and login_back['activity']['state'] == 'active' and login_back['activity']['inputListeners'] == 6
            and login_back['activity']['visibilityListener'] == 1 and login_back['activity']['routeSubscriptions'] == 3
            and login_back['business']['active'] is True and login_back['business']['uiListeners'] == 2
            and login_back['business']['actionObserverRegistered'] is True
            and login_back['listenerCount'] == baseline_events_listeners
            and any(e['type'] == 'user:activity' and e['payload']['activityKind'] == 'page' for e in login_back['events'])
            and not any(e['type'] == 'runtime:started' for e in login_back['events']),
            {'path': login_back['path'], 'activity': login_back['activity'], 'business': login_back['business'], 'events': login_back['events']})

        # 快速独立开关循环：无监听/计时器/事件订阅累积
        await ev("window.__pet72Events.length = 0")
        await ev("""(() => {
          const h = window.__petRuntime;
          for (let i = 0; i < 6; i++) {
            h.setFeatureFlag('activity', false);
            h.setFeatureFlag('activity', true);
            h.setFeatureFlag('businessEvents', false);
            h.setFeatureFlag('businessEvents', true);
          }
          return true;
        })()""")
        await asyncio.sleep(0.2)
        loop_state = await ev("(()=>{const h=window.__petRuntime; return {flags:h.getFeatureFlags(),activity:h.getActivity(),business:h.getBusiness(),id:h.getInstanceId(),state:h.getState(),listenerCount:h.getListenerCount(),featureEvents:window.__pet72Events.filter(e=>e.type==='runtime:feature-changed').length};})()")
        check('app_rapid_toggle_no_leak_or_duplicate', loop_state['flags']['activity'] is True and loop_state['flags']['businessEvents'] is True
            and loop_state['activity']['state'] == 'active' and loop_state['activity']['inputListeners'] == 6
            and loop_state['activity']['visibilityListener'] == 1 and loop_state['activity']['routeSubscriptions'] == 3
            and loop_state['activity']['timerActive'] is True
            and loop_state['business']['active'] is True and loop_state['business']['uiListeners'] == 2
            and loop_state['business']['actionObserverRegistered'] is True and loop_state['business']['routeSubscriptions'] == 1
            and loop_state['id'] == initial_id and loop_state['state'] == 'running'
            and loop_state['listenerCount'] == baseline_events_listeners
            and loop_state['featureEvents'] == 24,
            loop_state)

        # 最终真实 App unmount：Adapter/Runtime/Flags/Activity/Business/监听器全部清理
        await ev("window.__pet72Events.length = 0")
        unmount = await ev("""(async()=>{
          const hook = window.__petRuntime;
          window.__pet72CapturedHook = hook;
          const aiHook = window.__petAI;
          const container = document.querySelector('#app');
          const app = container && container.__vue_app__;
          const before = { id: hook.getInstanceId(), state: hook.getState(), route: hook.getRoute() };
          if (!app || typeof app.unmount !== 'function') return { ok: false, reason: 'no app unmount', before };
          app.unmount();
          await new Promise(x => setTimeout(x, 140));
          const registry = await import('/src/living-pet/adapter/registry.ts');
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          return {
            ok: true, before,
            windowHookDeleted: window.__petRuntime === undefined,
            state: hook.getState(),
            adapter: hook.getAdapter(),
            listenerCount: hook.getListenerCount(),
            activity: hook.getActivity(),
            business: hook.getBusiness(),
            observedRoute: hook.getRoute(),
            registryAdapter: registry.getPetLayerAdapter(),
            host: hostMod.getPetRuntimeHost(),
            aiDisposedAfter: aiHook ? aiHook.getStats().disposed : null,
            petAIHookDeleted: window.__petAI === undefined,
            events: window.__pet72Events.slice(),
            unhandled: window.__unhandled || [],
          };
        })()""")
        unmount_events = unmount.get('events') or []
        destroyed_events = [e for e in unmount_events if e['type'] == 'runtime:destroyed']
        unmount_deact = [e['payload']['pageId'] for e in unmount_events if e['type'] == 'page:deactivated']
        check('app_unmount_full_cleanup', unmount.get('ok') is True
            and unmount.get('windowHookDeleted') is True
            and unmount.get('state') == 'destroyed'
            and unmount.get('adapter') is None and unmount.get('registryAdapter') is None
            and unmount.get('host') is None and unmount.get('listenerCount') == 0
            and unmount.get('activity') == {'state': 'inactive', 'inputListeners': 0, 'visibilityListener': 0, 'routeSubscriptions': 0, 'timerActive': False}
            and unmount.get('business') == {'active': False, 'routeSubscriptions': 0, 'actionObserverRegistered': False, 'uiListeners': 0}
            and unmount.get('aiDisposedAfter') is True and unmount.get('petAIHookDeleted') is True
            and len(destroyed_events) == 1 and '/file' in unmount_deact
            and len(unmount.get('unhandled') or []) == 0,
            {'result': {k: unmount.get(k) for k in ['ok','before','windowHookDeleted','state','adapter','listenerCount','activity','business','observedRoute','registryAdapter','host','aiDisposedAfter','petAIHookDeleted','unhandled'] if k in unmount},
             'destroyedEvents': len(destroyed_events), 'deactivated': unmount_deact})

        check('app_no_console_errors_or_js_exceptions', len(errs) == 0 and len(excs) == 0,
            {'errs': errs[:8], 'excs': excs[:8]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'pet7_2_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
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
