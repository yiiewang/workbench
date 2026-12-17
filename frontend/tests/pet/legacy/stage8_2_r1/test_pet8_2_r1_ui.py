import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9521
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
_RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
_RESULT_DIR.mkdir(parents=True, exist_ok=True)

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
    if (!localStorage.getItem('wb-pet-settings')) localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:false, muted:true, character:'calico-cat', aiEnabled:false}));
  } catch (e) {}
  window.__unhandled = [];
  window.__pet82R1AIStats = () => {
    if (!window.__petAI) return null;
    try { const s = window.__petAI.getStats(); return { ...s, ...(s && s.stats ? s.stats : {}) }; } catch (e) { return null; }
  };
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  if (window.fetch && !window.fetch.__pet82R1Mocked) {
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
    mocked.__pet82R1Mocked = true;
    window.fetch = mocked;
  }
})();
"""

async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=60 * 1024 * 1024) as ws:
        m_seq = 0
        checks = []
        errs = []
        excs = []

        async def cmd(m, p=None):
            nonlocal m_seq
            m_seq += 1
            mid = m_seq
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
            print(('PASS' if ok else 'FAIL'), name, json.dumps(detail, ensure_ascii=False)[:900] if detail is not None else '')

        async def wait_for(fn, timeout=15.0, interval=0.08):
            t0 = time.time()
            last = None
            while time.time() - t0 < timeout:
                last = await fn()
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        async def wait_app_ready():
            return await wait_for(lambda: ev("""(()=>{
              const h = window.__petRuntime;
              if (!h) return null;
              const a = h.getAdapter();
              if (!(a && a.mounted && h.getState() === 'running')) return null;
              return { state: h.getState(), id: h.getInstanceId(), adapter: a, flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
            })()"""), timeout=18)

        async def close_pet_via_menu():
            return await ev("""(async()=>{
              const pet = document.querySelector('.pet');
              if (!pet) return { error: 'no-pet' };
              pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 120, clientY: 120 }));
              await new Promise(r => setTimeout(r, 35));
              const menu = document.querySelector('.pet-menu');
              const btn = menu ? Array.from(menu.querySelectorAll('button')).find(b => (b.textContent || '').trim() === '关闭宠物') : null;
              if (!btn) return { error: 'no-close-btn', hasMenu: !!menu };
              btn.click();
              const h = window.__petRuntime;
              return {
                error: null,
                id: h.getInstanceId(),
                adapter: h.getAdapter(),
                world: h.getWorld(),
                snapshot: h.getWorldSnapshot(),
                flags: h.getFeatureFlags(),
                listenerCount: h.getListenerCount(),
                storedFlags: localStorage.getItem('wb-pet-feature-flags'),
                immediateSettings: JSON.parse(localStorage.getItem('wb-pet-settings') || 'null'),
              };
            })()""")

        async def reopen_pet_via_settings():
            return await ev("""(async()=>{
              const launcher = document.querySelector('.pet-launcher');
              if (!launcher) return { error: 'no-launcher' };
              launcher.click();
              await new Promise(r => setTimeout(r, 50));
              const sw = document.querySelector('.pet-settings button[role="switch"][aria-label="启用桌面宠物"]');
              if (!sw) return { error: 'no-switch' };
              const before = sw.getAttribute('aria-checked');
              if (before !== 'true') sw.click();
              await new Promise(r => setTimeout(r, 35));
              const done = Array.from(document.querySelectorAll('button')).find(b => (b.textContent || '').trim() === '完成');
              if (done) done.click();
              await new Promise(r => setTimeout(r, 40));
              const h = window.__petRuntime;
              return { error: null, before, adapter: h.getAdapter(), world: h.getWorld(), flags: h.getFeatureFlags(), snapshot: h.getWorldSnapshot() };
            })()""")

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        initial = await wait_app_ready()
        check('r1_ui_app_ready_enabled_true_flag_off',
            initial is not None and initial['adapter']['enabled'] is True
            and initial['flags']['uiWorldGeometry'] is False
            and initial['world']['petEnabled'] is True and initial['world']['active'] is False
            and initial['world']['eventSubscriptions'] == 0
            and initial['world']['resizeObserverActive'] is False
            and initial['world']['intersectionObserverActive'] is False
            and initial['world']['scrollListenerCount'] == 0
            and initial['world']['resizeListenerActive'] is False
            and initial['world']['visibilityListenerActive'] is False
            and initial['world']['hasSnapshot'] is False and initial['snapshot'] is None,
            initial)

        # 启用独立几何开关，真实 App 采集
        await ev("window.__petRuntime.setFeatureFlag('uiWorldGeometry', true); true")
        await asyncio.sleep(0.34)
        collected = await ev("""(()=>{
          const h = window.__petRuntime;
          return { flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot(),
            adapter: h.getAdapter(), storedFlags: localStorage.getItem('wb-pet-feature-flags'),
            storedSettings: JSON.parse(localStorage.getItem('wb-pet-settings') || 'null'),
            listenerCount: h.getListenerCount() };
        })()""")
        csnap = collected['snapshot']
        check('r1_ui_enabled_true_flag_true_collects',
            collected['flags']['uiWorldGeometry'] is True
            and collected['world']['petEnabled'] is True and collected['world']['active'] is True
            and collected['world']['routeMode'] == 'whitelist'
            and collected['world']['eventSubscriptions'] == 3
            and collected['world']['resizeObserverActive'] is True
            and collected['world']['intersectionObserverActive'] is True
            and collected['world']['scrollListenerCount'] > 0
            and collected['world']['resizeListenerActive'] is True
            and collected['world']['visibilityListenerActive'] is True
            and csnap is not None and csnap['pageEpoch'] >= 1
            and any(r['regionId'] == 'home-hero-orb' for r in csnap['regions']),
            {'flags': collected['flags'], 'world': collected['world'], 'snap': csnap, 'listenerCount': collected['listenerCount']})
        root_epoch = csnap['pageEpoch'] if csnap else 0
        root_rev = csnap['revision'] if csnap else 0
        stored_flags_before = collected['storedFlags']

        # 真实 UI 点击关闭宠物：立即停止、清空快照、断开/移除所有采集资源
        closed = await close_pet_via_menu()
        immediate = closed['world'] if closed else {}
        check('r1_ui_close_immediate_stops_and_clears',
            closed is not None and closed.get('error') is None
            and closed['id'] == initial['id']
            and closed['adapter']['enabled'] is False
            and closed['flags']['uiWorldGeometry'] is True
            and immediate.get('petEnabled') is False and immediate.get('active') is False
            and immediate.get('eventSubscriptions') == 0
            and immediate.get('resizeObserverActive') is False
            and immediate.get('intersectionObserverActive') is False
            and immediate.get('scrollListenerCount') == 0
            and immediate.get('resizeListenerActive') is False
            and immediate.get('visibilityListenerActive') is False
            and immediate.get('pendingRefresh') is False
            and immediate.get('hasSnapshot') is False
            and closed['snapshot'] is None
            and closed['listenerCount'] == 0
            and closed['storedFlags'] == stored_flags_before,
            closed)
        await asyncio.sleep(0.05)
        after_close = await ev("""(()=>{
          const h = window.__petRuntime;
          return { world: h.getWorld(), snapshot: h.getWorldSnapshot(),
            launcher: !!document.querySelector('.pet-launcher'), hasPet: !!document.querySelector('.pet'),
            settings: JSON.parse(localStorage.getItem('wb-pet-settings') || 'null'),
            storedFlags: localStorage.getItem('wb-pet-feature-flags'),
            adapter: h.getAdapter() };
        })()""")
        check('r1_ui_close_dom_and_settings_state',
            after_close['launcher'] is True and after_close['hasPet'] is False
            and after_close['settings']['enabled'] is False
            and after_close['settings']['character'] == 'calico-cat'
            and after_close['storedFlags'] == stored_flags_before
            and after_close['adapter']['enabled'] is False,
            after_close)
        # 关闭后触发 resize/scroll 均不产生快照
        await ev("""(()=>{ window.dispatchEvent(new Event('resize')); const m=document.querySelector('.main'); if (m) m.dispatchEvent(new Event('scroll')); return true; })()""")
        await asyncio.sleep(0.16)
        after_events = await ev("(()=>{ const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot()}; })()")
        check('r1_ui_closed_resize_scroll_no_snapshot',
            after_events['world']['active'] is False
            and after_events['world']['eventSubscriptions'] == 0
            and after_events['world']['resizeObserverActive'] is False
            and after_events['world']['intersectionObserverActive'] is False
            and after_events['world']['pendingRefresh'] is False
            and after_events['snapshot'] is None,
            after_events)

        # 重新开启桌宠（flag 保持 true）：按当前路由 / 恢复采集，不复用旧快照
        reopened = await reopen_pet_via_settings()
        await asyncio.sleep(0.32)
        reopen_state = await ev("""(()=>{
          const h=window.__petRuntime;
          return { id:h.getInstanceId(), adapter:h.getAdapter(), world:h.getWorld(), snapshot:h.getWorldSnapshot(),
            flags:h.getFeatureFlags(), storedFlags:localStorage.getItem('wb-pet-feature-flags'),
            settings:JSON.parse(localStorage.getItem('wb-pet-settings')||'null'), listenerCount:h.getListenerCount() };
        })()""")
        rsnap = reopen_state['snapshot']
        check('r1_ui_reopen_restores_by_route_and_flag',
            reopened is not None and reopened.get('error') is None
            and reopen_state['id'] == initial['id']
            and reopen_state['adapter']['enabled'] is True
            and reopen_state['settings']['enabled'] is True
            and reopen_state['flags']['uiWorldGeometry'] is True
            and reopen_state['world']['petEnabled'] is True and reopen_state['world']['active'] is True
            and reopen_state['world']['eventSubscriptions'] == 3
            and rsnap is not None and rsnap['pageEpoch'] > root_epoch and rsnap['revision'] > root_rev
            and any(r['regionId'] == 'home-hero-orb' for r in rsnap['regions'])
            and reopen_state['storedFlags'] == stored_flags_before,
            {'reopened': reopened, 'state': reopen_state})

        # 双开关：关闭桌宠不修改 uiWorldGeometry；flag=false 时重新开启桌宠不得自动开启
        closed2 = await close_pet_via_menu()
        check('r1_ui_close_again_stops_immediately',
            closed2 is not None and closed2.get('error') is None
            and closed2['world']['active'] is False and closed2['snapshot'] is None
            and closed2['flags']['uiWorldGeometry'] is True
            and closed2['storedFlags'] == stored_flags_before,
            closed2)
        await ev("window.__petRuntime.setFeatureFlag('uiWorldGeometry', false); true")
        await asyncio.sleep(0.06)
        reopened_flag_off = await reopen_pet_via_settings()
        await asyncio.sleep(0.30)
        flag_off_state = await ev("""(()=>{
          const h=window.__petRuntime;
          return { adapter:h.getAdapter(), world:h.getWorld(), snapshot:h.getWorldSnapshot(),
            flags:h.getFeatureFlags(), storedFlags:h.getFeatureFlags(),
            settings:JSON.parse(localStorage.getItem('wb-pet-settings')||'null') };
        })()""")
        check('r1_ui_reopen_flag_false_no_collection_no_auto_enable',
            reopened_flag_off is not None and reopened_flag_off.get('error') is None
            and flag_off_state['adapter']['enabled'] is True
            and flag_off_state['settings']['enabled'] is True
            and flag_off_state['flags']['uiWorldGeometry'] is False
            and flag_off_state['world']['petEnabled'] is True and flag_off_state['world']['active'] is False
            and flag_off_state['world']['eventSubscriptions'] == 0
            and flag_off_state['world']['resizeObserverActive'] is False
            and flag_off_state['world']['intersectionObserverActive'] is False
            and flag_off_state['world']['scrollListenerCount'] == 0
            and flag_off_state['world']['resizeListenerActive'] is False
            and flag_off_state['world']['visibilityListenerActive'] is False
            and flag_off_state['world']['hasSnapshot'] is False
            and flag_off_state['snapshot'] is None,
            {'reopen': reopened_flag_off, 'state': flag_off_state})
        # FeatureFlag 恢复：双开关均开启时重新采集
        await ev("window.__petRuntime.setFeatureFlag('uiWorldGeometry', true); true")
        await asyncio.sleep(0.32)
        flag_on_state = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot(), flags:h.getFeatureFlags()};})()")
        check('r1_ui_flag_restore_with_pet_enabled_collects',
            flag_on_state['flags']['uiWorldGeometry'] is True
            and flag_on_state['world']['active'] is True
            and flag_on_state['snapshot'] is not None
            and any(r['regionId'] == 'home-hero-orb' for r in flag_on_state['snapshot']['regions']),
            flag_on_state)

        # Runtime pause 期间关闭桌宠 / 重新开启桌宠
        paused = await ev("""(()=>{
          window.__petRuntime.pause();
          const h=window.__petRuntime;
          return { runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot() };
        })()""")
        check('r1_ui_pause_stops_world', paused['runtime'] == 'paused'
            and paused['world']['active'] is False and paused['snapshot'] is None
            and paused['world']['eventSubscriptions'] == 0, paused)
        closed_paused = await close_pet_via_menu()
        await ev("window.__petRuntime.resume(); true")
        await asyncio.sleep(0.20)
        resumed_while_closed = await ev("(()=>{const h=window.__petRuntime; return {runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_close_during_pause_then_resume_stays_stopped',
            closed_paused is not None and closed_paused.get('error') is None
            and resumed_while_closed['runtime'] == 'running'
            and resumed_while_closed['world']['active'] is False
            and resumed_while_closed['world']['eventSubscriptions'] == 0
            and resumed_while_closed['snapshot'] is None,
            {'closed': closed_paused, 'resumed': resumed_while_closed})
        await reopen_pet_via_settings()
        await asyncio.sleep(0.32)
        reopened_normal = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_reopen_after_resume_collects',
            reopened_normal['world']['active'] is True and reopened_normal['snapshot'] is not None, reopened_normal)
        # 暂停中重新开启：等待 Runtime 恢复后再启动
        await ev("window.__petRuntime.pause(); true")
        await close_pet_via_menu()
        await reopen_pet_via_settings()
        await asyncio.sleep(0.20)
        reopen_paused = await ev("(()=>{const h=window.__petRuntime; return {runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_reopen_during_pause_waits_for_resume',
            reopen_paused['runtime'] == 'paused'
            and reopen_paused['world']['active'] is False
            and reopen_paused['world']['eventSubscriptions'] == 0
            and reopen_paused['snapshot'] is None,
            reopen_paused)
        await ev("window.__petRuntime.resume(); true")
        await asyncio.sleep(0.32)
        after_resume = await ev("(()=>{const h=window.__petRuntime; return {runtime:h.getState(), world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_resume_after_reopen_collects',
            after_resume['runtime'] == 'running'
            and after_resume['world']['active'] is True
            and after_resume['snapshot'] is not None, after_resume)

        # 路由切换与关闭同时发生：先关闭再立即 push /file；关闭期间不得恢复
        simultaneous = await ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 120, clientY: 120 }));
          await new Promise(r => setTimeout(r, 35));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find(b => (b.textContent || '').trim() === '关闭宠物');
          if (!btn) return { error: 'no-close-btn' };
          const router = (await import('/src/router/index.ts')).default;
          btn.click();
          const h = window.__petRuntime;
          const immediate = { world: h.getWorld(), snapshot: h.getWorldSnapshot() };
          const p = router.push('/file');
          await p;
          await new Promise(r => setTimeout(r, 360));
          const afterRoute = { path: location.pathname, route: h.getRoute(), world: h.getWorld(), snapshot: h.getWorldSnapshot(), flags: h.getFeatureFlags() };
          return { error: null, immediate, afterRoute };
        })()""")
        check('r1_ui_route_switch_with_close_stays_stopped',
            simultaneous is not None and simultaneous.get('error') is None
            and simultaneous['immediate']['world']['active'] is False
            and simultaneous['immediate']['snapshot'] is None
            and simultaneous['afterRoute']['path'] == '/file'
            and simultaneous['afterRoute']['route']['routePath'] == '/file'
            and simultaneous['afterRoute']['world']['active'] is False
            and simultaneous['afterRoute']['world']['eventSubscriptions'] == 0
            and simultaneous['afterRoute']['snapshot'] is None
            and simultaneous['afterRoute']['flags']['uiWorldGeometry'] is True,
            simultaneous)
        # 在 /file 重新开启：按当前路由 layout-only 恢复
        await reopen_pet_via_settings()
        await asyncio.sleep(0.32)
        file_reopen = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        fsnap = file_reopen['snapshot']
        check('r1_ui_reopen_file_layout_only_current_route',
            file_reopen['path'] == '/file'
            and file_reopen['world']['active'] is True
            and file_reopen['world']['routeMode'] == 'layout-only'
            and fsnap is not None and fsnap['regions'] == []
            and isinstance(fsnap['contentArea'], dict)
            and fsnap['pageEpoch'] > root_epoch,
            file_reopen)
        await ev("""(async()=>{ const r=(await import('/src/router/index.ts')).default; await r.push('/'); await new Promise(x=>setTimeout(x,360)); })()""")
        root_back = await ev("(()=>{const h=window.__petRuntime; return {path:location.pathname, world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_back_root_whitelist_restores',
            root_back['path'] == '/'
            and root_back['world']['active'] is True
            and root_back['world']['routeMode'] == 'whitelist'
            and root_back['snapshot'] is not None
            and any(r['regionId'] == 'home-hero-orb' for r in root_back['snapshot']['regions']),
            root_back)

        # 真实 App 卸载全清理
        unmount = await ev("""(async()=>{
          const hook = window.__petRuntime;
          const app = document.querySelector('#app').__vue_app__;
          const before = { world: hook.getWorld(), snapshot: hook.getWorldSnapshot() };
          app.unmount();
          await new Promise(x => setTimeout(x, 160));
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          const registry = await import('/src/living-pet/adapter/registry.ts');
          const after = {
            windowHookDeleted: window.__petRuntime === undefined,
            state: hook.getState(), adapter: hook.getAdapter(), listenerCount: hook.getListenerCount(),
            world: hook.getWorld(), snapshot: hook.getWorldSnapshot(),
            registryAdapter: registry.getPetLayerAdapter(), host: hostMod.getPetRuntimeHost(),
            unhandled: window.__unhandled || [],
          };
          return { before, after };
        })()""")
        after = unmount['after']
        check('r1_ui_app_unmount_full_cleanup',
            unmount['before']['world']['active'] is True
            and after['windowHookDeleted'] is True and after['state'] == 'destroyed'
            and after['adapter'] is None and after['registryAdapter'] is None and after['host'] is None
            and after['listenerCount'] == 0
            and after['world']['disposed'] is True
            and after['world']['active'] is False
            and after['world']['eventSubscriptions'] == 0
            and after['world']['resizeObserverActive'] is False
            and after['world']['intersectionObserverActive'] is False
            and after['world']['scrollListenerCount'] == 0
            and after['world']['resizeListenerActive'] is False
            and after['world']['visibilityListenerActive'] is False
            and after['world']['hasSnapshot'] is False and after['snapshot'] is None
            and len(after['unhandled']) == 0,
            unmount)

        # 场景 B：初始 settings.enabled=false + uiWorldGeometry=true，真实 App 不采集；开启桌宠后采集
        await ev("""(()=>{
          localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:false, roam:false, muted:true, character:'calico-cat', aiEnabled:false}));
          localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false, businessEvents:false, behaviorPolicy:false, uiWorldGeometry:true}}));
          return true;
        })()""")
        await cmd('Page.navigate', {'url': BASE + '/'})
        await asyncio.sleep(0.6)
        initial_disabled = await wait_app_ready()
        await asyncio.sleep(0.24)
        initial_disabled_state = await ev("""(()=>{
          const h = window.__petRuntime;
          return { adapter: h.getAdapter(), flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
        })()""")
        check('r1_ui_initial_disabled_flag_on_no_collection',
            initial_disabled is not None
            and initial_disabled_state['adapter']['enabled'] is False
            and initial_disabled_state['flags']['uiWorldGeometry'] is True
            and initial_disabled_state['world']['petEnabled'] is False
            and initial_disabled_state['world']['active'] is False
            and initial_disabled_state['world']['eventSubscriptions'] == 0
            and initial_disabled_state['world']['resizeObserverActive'] is False
            and initial_disabled_state['world']['intersectionObserverActive'] is False
            and initial_disabled_state['world']['scrollListenerCount'] == 0
            and initial_disabled_state['world']['resizeListenerActive'] is False
            and initial_disabled_state['world']['visibilityListenerActive'] is False
            and initial_disabled_state['world']['hasSnapshot'] is False
            and initial_disabled_state['snapshot'] is None,
            initial_disabled_state)
        await ev("""(()=>{ window.dispatchEvent(new Event('resize')); const m=document.querySelector('.main'); if (m) m.dispatchEvent(new Event('scroll')); return true; })()""")
        await asyncio.sleep(0.16)
        initial_disabled_after_events = await ev("(()=>{const h=window.__petRuntime; return {world:h.getWorld(), snapshot:h.getWorldSnapshot()};})()")
        check('r1_ui_initial_disabled_resize_scroll_no_snapshot',
            initial_disabled_after_events['snapshot'] is None
            and initial_disabled_after_events['world']['hasSnapshot'] is False
            and initial_disabled_after_events['world']['pendingRefresh'] is False,
            initial_disabled_after_events)
        stored_flags_disabled = await ev("localStorage.getItem('wb-pet-feature-flags')")
        opened_from_disabled = await reopen_pet_via_settings()
        await asyncio.sleep(0.34)
        enabled_from_disabled = await ev("""(()=>{
          const h=window.__petRuntime;
          return { adapter:h.getAdapter(), world:h.getWorld(), snapshot:h.getWorldSnapshot(),
            flags:h.getFeatureFlags(), storedFlags:localStorage.getItem('wb-pet-feature-flags'),
            storedSettings:localStorage.getItem('wb-pet-settings') };
        })()""")
        esnap = enabled_from_disabled['snapshot']
        check('r1_ui_enable_pet_initial_disabled_collects',
            opened_from_disabled is not None and opened_from_disabled.get('error') is None
            and enabled_from_disabled['adapter']['enabled'] is True
            and enabled_from_disabled['world']['petEnabled'] is True
            and enabled_from_disabled['world']['active'] is True
            and enabled_from_disabled['world']['eventSubscriptions'] == 3
            and enabled_from_disabled['flags']['uiWorldGeometry'] is True
            and enabled_from_disabled['storedFlags'] == stored_flags_disabled
            and esnap is not None and any(r['regionId'] == 'home-hero-orb' for r in esnap['regions']),
            {'open': opened_from_disabled, 'state': enabled_from_disabled})
        closed_final = await close_pet_via_menu()
        check('r1_ui_final_close_immediate_clean',
            closed_final is not None and closed_final.get('error') is None
            and closed_final['world']['active'] is False and closed_final['snapshot'] is None
            and closed_final['world']['eventSubscriptions'] == 0,
            closed_final)
        check('r1_ui_no_console_errors_or_exceptions', len(errs) == 0 and len(excs) == 0, {'errs': errs[:8], 'excs': excs[:8]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'pet8_2_r1_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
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
