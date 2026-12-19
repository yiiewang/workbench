import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9511
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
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
  window.__pet82AIStats = () => {
    if (!window.__petAI) return null;
    try { const s = window.__petAI.getStats(); return { ...s, ...(s && s.stats ? s.stats : {}) }; } catch (e) { return null; }
  };
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  if (window.fetch && !window.fetch.__pet82Mocked) {
    const origFetch = window.fetch.bind(window);
    window.__fetchUrls = [];
    const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
    const mocked = async (input, init) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      window.__fetchUrls.push(url);
      if (url.startsWith('/api/userinfo')) {
        return json({ user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] });
      }
      if (url.startsWith('/api/tree')) return json({ path: '', dirs: [{ name: 'SECRET_DIR_SENTINEL', path: '/SECRET_DIR_SENTINEL' }], files: [{ name: 'SENSITIVE_FILE_SENTINEL.txt', path: '/SENSITIVE_FILE_SENTINEL.txt', size: 12, isDir: false }] });
      if (url.startsWith('/api/tasks/revision')) return json({ revision: 0 });
      if (url.startsWith('/api/tasks')) return json({ orgs: { '1': { '1': { tasks: [{ id: '1', title: 'SENSITIVE_TASK_SENTINEL', status: 'todo', priority: 'high', contentPreview: 'SENSITIVE_NOTE_SENTINEL' }], revision: 0 } } }, revision: 0 });
      if (url.startsWith('/api/share/')) return json({ resourcePath: '/', resourceType: 'dir', accessCount: 1, maxAccessCount: 0, expiresAt: '', effectiveAt: '', hasPassword: false, remark: '', isDir: true, path: '/', currentPath: '/', dirs: [], files: [] });
      if (url.startsWith('/api/')) return json({});
      return origFetch(input, init);
    };
    mocked.__pet82Mocked = true;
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
                raise RuntimeError(str(r['exceptionDetails'])[:1800])
            return r.get('result', {}).get('value')

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail})
            print(('PASS' if ok else 'FAIL'), name, json.dumps(detail, ensure_ascii=False)[:800] if detail is not None else '')

        async def wait_for(fn, timeout=15.0, interval=0.08):
            t0 = time.time()
            last = None
            while time.time() - t0 < timeout:
                last = await fn()
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        async def nav(path, wait_ms=360):
            return await ev(f"""(async()=>{{
              const r=(await import('/src/router/index.ts')).default;
              await r.push({json.dumps(path)});
              await new Promise(x=>setTimeout(x,{wait_ms}));
              return location.pathname;
            }})()""")

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        initial = await wait_for(lambda: ev("""(()=>{
          const h = window.__petRuntime;
          if (!h) return null;
          const a = h.getAdapter();
          if (!(a && a.mounted && h.getState() === 'running')) return null;
          const orb = document.querySelector('.orb');
          const main = document.querySelector('.main');
          return { state: h.getState(), id: h.getInstanceId(), flags: h.getFeatureFlags(), world: h.getWorld(),
            snapshot: h.getWorldSnapshot(), adapter: a, route: h.getRoute(),
            orbMarker: orb && orb.getAttribute('data-living-pet-world-id'), orbRole: orb && orb.getAttribute('data-living-pet-role'),
            mainMarker: main && main.getAttribute('data-living-pet-world-id'), mainRole: main && main.getAttribute('data-living-pet-role'),
            ai: window.__pet82AIStats ? window.__pet82AIStats() : null,
            urls: window.__fetchUrls.slice(), localStorageDump: (()=>{const o={}; for(let i=0;i<localStorage.length;i++){const k=localStorage.key(i);o[k]=localStorage.getItem(k)} return o})()
          };
        })()"""), timeout=18)
        check('app_default_world_flag_off_zero_observers', initial and initial['state'] == 'running'
            and initial['flags']['uiWorldGeometry'] is False
            and initial['flags']['activity'] is False and initial['flags']['businessEvents'] is False
            and initial['flags']['behaviorPolicy'] is False
            and initial['world']['featureEnabled'] is False and initial['world']['active'] is False
            and initial['world']['eventSubscriptions'] == 0 and initial['world']['resizeObserverActive'] is False
            and initial['world']['intersectionObserverActive'] is False and initial['world']['scrollListenerCount'] == 0
            and initial['world']['resizeListenerActive'] is False and initial['world']['visibilityListenerActive'] is False
            and initial['world']['hasSnapshot'] is False and initial['snapshot'] is None
            and initial['orbMarker'] == 'home-hero-orb' and initial['orbRole'] == 'surface'
            and initial['mainMarker'] == 'layout-main-content' and initial['mainRole'] == 'container',
            {'flags': initial and initial['flags'], 'world': initial and initial['world'],
             'orb': initial and initial['orbMarker'], 'main': initial and initial['mainMarker']})
        # 订阅全部事件以核对监听计数（与既有 7.2/7.3 测试一致）
        await ev("""(() => {
          window.__pet82Events = [];
          window.__pet82Subs = [];
          const types = ['runtime:started','runtime:paused','runtime:resumed','runtime:destroyed','route:changed',
            'page:activated','page:deactivated','user:activity','user:idle','user:returned','business:ui-signal',
            'business:action-started','business:action-succeeded','business:action-failed','runtime:feature-changed'];
          for (const t of types) window.__pet82Subs.push(window.__petRuntime.on(t, (p) => window.__pet82Events.push({ type: t, payload: p })));
          return true;
        })()""")
        baseline_listeners = await ev("window.__petRuntime.getListenerCount()")
        check('app_event_listener_baseline_unchanged', baseline_listeners == 15, {'baseline': baseline_listeners})

        # 启用 uiWorldGeometry：真实 App 自动出现布局边界 + home-hero-orb 安全区域
        await ev("window.__petRuntime.setFeatureFlag('uiWorldGeometry', true); true")
        await asyncio.sleep(0.32)
        enabled = await ev("""(()=>{
          const h = window.__petRuntime;
          return { flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot(),
            listenerCount: h.getListenerCount(), path: location.pathname,
            ai: window.__pet82AIStats ? window.__pet82AIStats() : null,
            urls: window.__fetchUrls.slice(),
            homeText: document.querySelector('.home')?.innerText?.slice(0, 500) || '',
            snapshotJson: JSON.stringify(h.getWorldSnapshot()),
            storageHasGeometry: (()=>{ for(let i=0;i<localStorage.length;i++){const v=localStorage.getItem(localStorage.key(i)); if(v && (v.includes('home-hero-orb') || v.includes('contentArea') || v.includes('layout-main-content'))) return true;} return false; })(),
            storedFlags: localStorage.getItem('wb-pet-feature-flags')
          };
        })()""")
        snap = enabled['snapshot']
        expected_flags = {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'businessReminders': False, 'uiWorldGeometry': True, 'uiWorldMove': False, 'visualPlayfulness': False}
        check('app_enable_world_collects_root_safe_region_and_layout',
            enabled['path'] == '/' and enabled['flags'] == expected_flags
            and enabled['world']['active'] is True and enabled['world']['routeMode'] == 'whitelist'
            and enabled['world']['eventSubscriptions'] == 3
            and enabled['world']['resizeObserverActive'] is True and enabled['world']['intersectionObserverActive'] is True
            and enabled['world']['scrollListenerCount'] > 0 and enabled['world']['resizeListenerActive'] is True
            and enabled['world']['visibilityListenerActive'] is True
            and enabled['listenerCount'] == baseline_listeners + 3
            and snap is not None and snap['schemaVersion'] == 1 and snap['revision'] >= 1 and snap['pageEpoch'] >= 1
            and isinstance(snap['viewport'], dict) and snap['viewport']['width'] > 0 and snap['viewport']['height'] > 0
            and isinstance(snap['contentArea'], dict) and all(isinstance(v, int) and v % 8 == 0 for v in snap['contentArea'].values())
            and any(r['regionId'] == 'home-hero-orb' and r['kind'] == 'surface' for r in snap['regions'])
            and all(all(isinstance(r['rect'][k], int) and r['rect'][k] % 8 == 0 for k in ('x','y','width','height')) for r in snap['regions'])
            and all(r['clipState'] in ('visible', 'partial') for r in snap['regions'])
            and enabled['ai']['requests'] == 0 and not any('/api/pet/think' in u for u in enabled['urls'])
            and 'SENSITIVE_FILE_SENTINEL' not in enabled['snapshotJson']
            and 'SENSITIVE_TASK_SENTINEL' not in enabled['snapshotJson']
            and 'SECRET_DIR_SENTINEL' not in enabled['snapshotJson']
            and 'SENSITIVE' in enabled['homeText']
            and enabled['storageHasGeometry'] is False,
            {'flags': enabled['flags'], 'world': enabled['world'], 'listenerCount': enabled['listenerCount'],
             'snap': snap, 'ai': enabled['ai'], 'urlCount': len(enabled['urls']),
             'homeText': enabled['homeText'][:180], 'storageHasGeometry': enabled['storageHasGeometry']})
        root_epoch = snap['pageEpoch'] if snap else 0
        root_revision = snap['revision'] if snap else 0

        # 导航 /file：layout-only，旧快照清除、regions 为空、contentArea 保留
        await nav('/file', 380)
        file_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, route:h.getRoute(), world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        fsnap = file_state['snapshot']
        check('app_file_layout_only_clears_old_regions', file_state['path'] == '/file'
            and file_state['route']['routePath'] == '/file'
            and file_state['world']['routeMode'] == 'layout-only' and file_state['world']['active'] is True
            and file_state['world']['eventSubscriptions'] == 3
            and fsnap is not None and isinstance(fsnap['contentArea'], dict)
            and fsnap['regions'] == [] and fsnap['pageEpoch'] > root_epoch and fsnap['revision'] > root_revision
            and file_state['listenerCount'] == baseline_listeners + 3,
            {'state': file_state})
        file_epoch = fsnap['pageEpoch'] if fsnap else 0

        # 导航 /todo：layout-only
        await nav('/todo', 380)
        todo_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, route:h.getRoute(), world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        tsnap = todo_state['snapshot']
        check('app_todo_layout_only', todo_state['path'] == '/todo'
            and todo_state['world']['routeMode'] == 'layout-only' and todo_state['world']['active'] is True
            and tsnap is not None and isinstance(tsnap['contentArea'], dict)
            and tsnap['regions'] == [] and tsnap['pageEpoch'] > file_epoch,
            {'state': todo_state})
        todo_epoch = tsnap['pageEpoch'] if tsnap else 0

        # 敏感路由 /inbox：整页禁用，清除快照/DOM 观察器/监听，仅保留 route:changed 安全事件订阅
        await nav('/inbox', 360)
        inbox_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, route:h.getRoute(), world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        check('app_sensitive_route_inbox_disabled_no_snapshot_no_dom', inbox_state['path'] == '/inbox'
            and inbox_state['world']['routeMode'] == 'disabled' and inbox_state['world']['active'] is False
            and inbox_state['world']['eventSubscriptions'] <= 1 and inbox_state['world']['resizeObserverActive'] is False
            and inbox_state['world']['intersectionObserverActive'] is False and inbox_state['world']['scrollListenerCount'] == 0
            and inbox_state['world']['resizeListenerActive'] is False and inbox_state['world']['visibilityListenerActive'] is False
            and inbox_state['world']['hasSnapshot'] is False and inbox_state['snapshot'] is None
            and inbox_state['listenerCount'] <= baseline_listeners + 1,
            {'state': inbox_state})
        # 返回 / 恢复白名单
        await nav('/', 380)
        back = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        bsnap = back['snapshot']
        check('app_return_root_restores_new_epoch_snapshot', back['path'] == '/'
            and back['world']['routeMode'] == 'whitelist' and back['world']['active'] is True
            and bsnap is not None and bsnap['pageEpoch'] > todo_epoch
            and any(r['regionId'] == 'home-hero-orb' for r in bsnap['regions'])
            and back['listenerCount'] == baseline_listeners + 3,
            {'state': back})

        # 页面隐藏/恢复
        hidden = await ev("""(() => {
          Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
          Object.defineProperty(document, 'hidden', { configurable: true, get: () => true });
          document.dispatchEvent(new Event('visibilitychange'));
          const h = window.__petRuntime;
          return { world: h.getWorld(), snapshot: h.getWorldSnapshot() };
        })()""")
        await asyncio.sleep(0.16)
        hidden_after = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('app_page_hidden_stops_collection_and_clears_snapshot', hidden['world']['hidden'] is True
            and hidden['world']['resizeObserverActive'] is False and hidden['world']['intersectionObserverActive'] is False
            and hidden['world']['scrollListenerCount'] == 0 and hidden['world']['resizeListenerActive'] is False
            and hidden['world']['visibilityListenerActive'] is True
            and hidden['snapshot'] is None and hidden_after['snapshot'] is None
            and hidden_after['world']['hasSnapshot'] is False, {'hidden': hidden['world'], 'after': hidden_after})
        visible = await ev("""(() => {
          Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'visible' });
          Object.defineProperty(document, 'hidden', { configurable: true, get: () => false });
          document.dispatchEvent(new Event('visibilitychange'));
          return true;
        })()""")
        await asyncio.sleep(0.32)
        visible_after = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('app_page_visible_restores_collection', visible_after['snapshot'] is not None
            and visible_after['world']['hidden'] is False and visible_after['world']['active'] is True
            and any(r['regionId'] == 'home-hero-orb' for r in visible_after['snapshot']['regions']),
            {'world': visible_after['world'], 'hasRect': visible_after['snapshot'] and visible_after['snapshot']['regions']})

        # Runtime pause / resume
        paused = await ev("""(() => {
          window.__petRuntime.pause();
          const h = window.__petRuntime;
          return { runtime: h.getState(), world: h.getWorld(), snapshot: h.getWorldSnapshot(), listenerCount: h.getListenerCount() };
        })()""")
        check('app_runtime_pause_stops_world_cleans_all', paused['runtime'] == 'paused'
            and paused['world']['eventSubscriptions'] == 0
            and paused['world']['resizeObserverActive'] is False and paused['world']['intersectionObserverActive'] is False
            and paused['world']['scrollListenerCount'] == 0 and paused['world']['resizeListenerActive'] is False
            and paused['world']['visibilityListenerActive'] is False
            and paused['world']['hasSnapshot'] is False and paused['snapshot'] is None
            and paused['listenerCount'] == baseline_listeners, {'paused': paused})
        await ev("window.__petRuntime.resume(); true")
        await asyncio.sleep(0.32)
        resumed = await ev("(()=>{const h=window.__petRuntime; return {runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        check('app_runtime_resume_restores_world_collection', resumed['runtime'] == 'running'
            and resumed['world']['active'] is True and resumed['world']['eventSubscriptions'] == 3
            and resumed['snapshot'] is not None and any(r['regionId'] == 'home-hero-orb' for r in resumed['snapshot']['regions'])
            and resumed['listenerCount'] == baseline_listeners + 3,
            {'resumed': {'world': resumed['world'], 'listenerCount': resumed['listenerCount'], 'hasSnap': resumed['snapshot'] is not None}})

        # FeatureFlag 关闭/重新开启完全清理
        off = await ev("""(() => {
          window.__petRuntime.setFeatureFlag('uiWorldGeometry', false);
          const h = window.__petRuntime;
          return { flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot(), listenerCount: h.getListenerCount(), stored: localStorage.getItem('wb-pet-feature-flags') };
        })()""")
        stored_off = json.loads(off['stored'])
        check('app_feature_flag_off_full_cleanup', off['flags']['uiWorldGeometry'] is False
            and off['world']['featureEnabled'] is False and off['world']['active'] is False
            and off['world']['eventSubscriptions'] == 0
            and off['world']['resizeObserverActive'] is False and off['world']['intersectionObserverActive'] is False
            and off['world']['scrollListenerCount'] == 0 and off['world']['resizeListenerActive'] is False
            and off['world']['visibilityListenerActive'] is False
            and off['world']['hasSnapshot'] is False and off['snapshot'] is None
            and off['listenerCount'] == baseline_listeners
            and stored_off['flags'] == {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'businessReminders': False, 'uiWorldGeometry': False, 'uiWorldMove': False, 'visualPlayfulness': False},
            {'off': off})
        await ev("window.__petRuntime.setFeatureFlag('uiWorldGeometry', true); true")
        await asyncio.sleep(0.32)
        reenabled = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        check('app_feature_flag_reenable_restores_snapshot', reenabled['snapshot'] is not None
            and reenabled['world']['active'] is True and reenabled['listenerCount'] == baseline_listeners + 3,
            {'world': reenabled['world'], 'hasSnap': reenabled['snapshot'] is not None})

        # 登录页排除 + 返回恢复
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.clearAuth();
          await r.push('/login');
          await new Promise(x=>setTimeout(x,360));
        })()""")
        login_state = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, route:h.getRoute(), id:h.getInstanceId(), runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        check('app_login_route_disabled_no_snapshot_no_dom', login_state['path'] == '/login'
            and login_state['route']['routePath'] == '/login'
            and login_state['runtime'] == 'running' and login_state['id'] == initial['id']
            and login_state['world']['routeMode'] == 'disabled' and login_state['world']['active'] is False
            and login_state['world']['eventSubscriptions'] <= 1 and login_state['world']['resizeObserverActive'] is False
            and login_state['world']['intersectionObserverActive'] is False and login_state['world']['scrollListenerCount'] == 0
            and login_state['world']['resizeListenerActive'] is False and login_state['world']['visibilityListenerActive'] is False
            and login_state['snapshot'] is None and login_state['listenerCount'] <= baseline_listeners + 1,
            {'login': login_state})
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          const r = (await import('/src/router/index.ts')).default;
          auth.setAuth('test-token', {userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'});
          await r.push('/');
          await new Promise(x=>setTimeout(x,380));
        })()""")
        back_login = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, world:h.getWorld(), snapshot:h.getWorldSnapshot(), listenerCount:h.getListenerCount()};})()")
        check('app_login_back_restores_world_snapshot', back_login['path'] == '/'
            and back_login['world']['active'] is True and back_login['world']['routeMode'] == 'whitelist'
            and back_login['snapshot'] is not None
            and any(r['regionId'] == 'home-hero-orb' for r in back_login['snapshot']['regions'])
            and back_login['listenerCount'] == baseline_listeners + 3,
            {'state': {'world': back_login['world'], 'path': back_login['path']}})

        # AI 隔离/无遥测/无存储
        isolation = await ev("""(()=>{
          const h = window.__petRuntime;
          const snapshot = h.getWorldSnapshot();
          const urls = window.__fetchUrls.slice();
          const sentinels = JSON.stringify(localStorage).includes('home-hero-orb') || JSON.stringify(localStorage).includes('contentArea');
          return { ai: window.__pet82AIStats ? window.__pet82AIStats() : null, urls, sentinels,
            snapshotJson: JSON.stringify(snapshot), hasSensitive: /SENSITIVE_|SECRET_/.test(JSON.stringify(snapshot)) };
        })()""")
        check('app_privacy_ai_storage_isolation', isolation['ai']['requests'] == 0
            and not any('/api/pet/think' in u for u in isolation['urls'])
            and isolation['sentinels'] is False and isolation['hasSensitive'] is False,
            {'ai': isolation['ai'], 'sentinels': isolation['sentinels'], 'hasSensitive': isolation['hasSensitive'], 'urls': isolation['urls'][-5:]})

        # 真实 App unmount 全清理（含 world）
        unmount = await ev("""(async()=>{
          const hook = window.__petRuntime;
          const aiHook = window.__petAI;
          const app = document.querySelector('#app').__vue_app__;
          const before = { id: hook.getInstanceId(), state: hook.getState(), world: hook.getWorld() };
          app.unmount();
          await new Promise(x => setTimeout(x, 160));
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const registry = await import('/src/living-pet/adapter/registry.ts');
          const after = {
            windowHookDeleted: window.__petRuntime === undefined,
            state: hook.getState(), adapter: hook.getAdapter(), listenerCount: hook.getListenerCount(),
            world: hook.getWorld(), snapshot: hook.getWorldSnapshot(),
            registryAdapter: registry.getPetLayerAdapter(), host: hostMod.getPetRuntimeHost(),
            aiDisposedAfter: aiHook ? aiHook.getStats().disposed : null,
            petAIHookDeleted: window.__petAI === undefined,
            unhandled: window.__unhandled || [],
          };
          return { before, after };
        })()""")
        after = unmount['after']
        check('app_unmount_world_full_cleanup', unmount['before']['world']['active'] is True
            and after['windowHookDeleted'] is True and after['state'] == 'destroyed'
            and after['adapter'] is None and after['registryAdapter'] is None and after['host'] is None
            and after['listenerCount'] == 0 and after['world']['disposed'] is True
            and after['world']['eventSubscriptions'] == 0 and after['world']['resizeObserverActive'] is False
            and after['world']['intersectionObserverActive'] is False and after['world']['scrollListenerCount'] == 0
            and after['world']['resizeListenerActive'] is False and after['world']['visibilityListenerActive'] is False
            and after['world']['hasSnapshot'] is False and after['snapshot'] is None
            and after['aiDisposedAfter'] is True and after['petAIHookDeleted'] is True
            and len(after['unhandled']) == 0,
            {'before': unmount['before'], 'after': after})
        check('app_no_console_errors_or_exceptions', len(errs) == 0 and len(excs) == 0, {'errs': errs[:8], 'excs': excs[:8]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'pet8_2_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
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
