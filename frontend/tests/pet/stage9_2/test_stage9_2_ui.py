import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9531
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
_RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
_RESULT_DIR.mkdir(parents=True, exist_ok=True)

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
    if (!localStorage.getItem('wb-pet-settings')) localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:false, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
  } catch (e) {}
  // 确定性随机：本地规则 roll=0.5 -> walk；生产目标落在 contentArea 中心附近
  Math.random = () => 0.5;
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });

  // 可动态切换的 reducedMotion matchMedia
  const origMatchMedia = window.matchMedia ? window.matchMedia.bind(window) : null;
  window.__petReduceMotion = { matches: false, listeners: new Set() };
  window.matchMedia = (query) => {
    if (String(query).includes('prefers-reduced-motion')) {
      return {
        media: query,
        get matches() { return window.__petReduceMotion.matches === true; },
        addEventListener(type, fn) { if (type === 'change') window.__petReduceMotion.listeners.add(fn); },
        removeEventListener(type, fn) { if (type === 'change') window.__petReduceMotion.listeners.delete(fn); },
        addListener(fn) { window.__petReduceMotion.listeners.add(fn); },
        removeListener(fn) { window.__petReduceMotion.listeners.delete(fn); },
      };
    }
    if (origMatchMedia) return origMatchMedia(query);
    return { media: query, matches: false, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {} };
  };
  window.__setReducedMotion = (value) => {
    window.__petReduceMotion.matches = value === true;
    const evt = { matches: value === true, media: '(prefers-reduced-motion: reduce)' };
    for (const fn of Array.from(window.__petReduceMotion.listeners)) {
      try { fn(evt); } catch (e) {}
    }
  };

  if (window.fetch && !window.fetch.__pet92Mocked) {
    const origFetch = window.fetch.bind(window);
    const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
    const mocked = async (input, init) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      if (url.startsWith('/api/userinfo')) {
        return json({ user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] });
      }
      if (url.startsWith('/api/tree')) return json({ path: '', dirs: [], files: [] });
      if (url.startsWith('/api/tasks/revision')) return json({ revision: 0 });
      if (url.startsWith('/api/tasks')) return json({ orgs: {}, revision: 0 });
      if (url.startsWith('/api/share/')) return json({ resourcePath: '/', resourceType: 'dir', accessCount: 1, maxAccessCount: 0, expiresAt: '', effectiveAt: '', hasPassword: false, remark: '', isDir: true, path: '/', currentPath: '/', dirs: [], files: [] });
      if (url.startsWith('/api/')) return json({});
      return origFetch(input, init);
    };
    mocked.__pet92Mocked = true;
    window.fetch = mocked;
  }
})();
"""

R1_LIFECYCLE_SCRIPT = r"""
(() => {
  try {
    const armedOnStart = localStorage.getItem('__r1_arm_images') === '1';
    const lc = {
      armed: armedOnStart,
      pendingImages: [],
      afterUnmount: false,
      postUnmountTimers: 0,
      postUnmountRafs: 0,
      providerCalls: 0,
    };
    window.__r1Lifecycle = lc;
    const origSetTimeout = window.setTimeout.bind(window);
    window.setTimeout = function(fn, delay, ...args) {
      if (lc.afterUnmount) lc.postUnmountTimers += 1;
      return origSetTimeout(fn, delay, ...args);
    };
    const origRaf = window.requestAnimationFrame.bind(window);
    window.requestAnimationFrame = function(fn) {
      if (lc.afterUnmount) lc.postUnmountRafs += 1;
      return origRaf(fn);
    };
    const proto = window.HTMLImageElement && window.HTMLImageElement.prototype;
    const desc = proto ? Object.getOwnPropertyDescriptor(proto, 'src') : null;
    if (proto && desc && desc.set && desc.get) {
      Object.defineProperty(proto, 'src', {
        configurable: true,
        enumerable: desc.enumerable,
        get() { return desc.get.call(this); },
        set(value) {
          const s = String(value);
          const isPetAsset = s.includes('/pet2d/') || s.includes('/pet2d-local/') || s.includes('calico-cat');
          if (lc.armed && isPetAsset) {
            lc.pendingImages.push({ img: this, src: s, setter: desc.set });
            return;
          }
          desc.set.call(this, value);
        },
      });
    }
    window.__r1ArmImages = () => { lc.armed = true; };
    window.__r1ReleaseImages = () => {
      lc.armed = false;
      const items = lc.pendingImages.splice(0);
      for (const item of items) {
        try { item.setter.call(item.img, item.src); } catch (e) {}
      }
      return items.length;
    };
  } catch (e) {}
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

        async def wait_ready():
            return await wait_for(lambda: ev("""(()=>{
              const h = window.__petRuntime;
              if (!h) return null;
              const a = h.getAdapter();
              if (!(a && a.mounted && h.getState() === 'running')) return null;
              return { state: h.getState(), id: h.getInstanceId(), adapter: a, flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot(), petWorld: window.__petWorldMove ? window.__petWorldMove.getState() : null };
            })()"""), timeout=18)

        async def wait_world_target(timeout=8.0):
            return await wait_for(lambda: ev("""(()=>{
              const s = window.__petWorldMove && window.__petWorldMove.getState();
              if (!s || s.targetOwner !== 'world' || !s.hasActiveWorldMove || !s.target) return null;
              return s;
            })()"""), timeout=timeout, interval=0.05)

        async def refresh_world_snapshot():
            await ev("""(async()=>{
              const m = document.querySelector('.main');
              if (m) m.dispatchEvent(new Event('scroll'));
              await new Promise(r => setTimeout(r, 190));
              return true;
            })()""")
            return await ev("(()=>window.__petRuntime && window.__petRuntime.getWorld().active === true)()")

        async def open_settings():
            return await ev("""(async()=>{
              const launcher = document.querySelector('.pet-launcher');
              if (launcher) launcher.click();
              else {
                const pet = document.querySelector('.pet');
                if (!pet) return false;
                pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 120, clientY: 120 }));
                await new Promise(r => setTimeout(r, 35));
                const btn = Array.from(document.querySelectorAll('.pet-menu button')).find(b => (b.textContent || '').trim() === '设置');
                if (btn) btn.click();
              }
              await new Promise(r => setTimeout(r, 55));
              return !!document.querySelector('.pet-settings');
            })()""")

        async def close_settings():
            return await ev("""(async()=>{
              const btn = Array.from(document.querySelectorAll('.pet-settings ~ *, button')).find(b => (b.textContent || '').trim() === '完成');
              if (btn) btn.click();
              await new Promise(r => setTimeout(r, 35));
              return !document.querySelector('.pet-settings');
            })()""")

        async def click_switch(label):
            return await ev(f"""(async()=>{{
              const sw = document.querySelector('.pet-settings button[role="switch"][aria-label={json.dumps(label)}]');
              if (!sw) return {{ error: 'no-switch' }};
              const before = sw.getAttribute('aria-checked');
              if (sw.disabled) return {{ error: 'disabled', before }};
              sw.click();
              await new Promise(r => setTimeout(r, 45));
              return {{ error: null, before, after: sw.getAttribute('aria-checked') }};
            }})()""")

        async def read_full():
            return await ev("""(()=>{
              const h = window.__petRuntime;
              const pw = window.__petWorldMove ? window.__petWorldMove.getState() : null;
              const pet = document.querySelector('.pet');
              return {
                flags: h ? h.getFeatureFlags() : null,
                world: h ? h.getWorld() : null,
                snapshot: h ? h.getWorldSnapshot() : null,
                adapter: h ? h.getAdapter() : null,
                petWorld: pw,
                petState: pet ? pet.getAttribute('data-state') : null,
                storedFlags: localStorage.getItem('wb-pet-feature-flags'),
                storedSettings: localStorage.getItem('wb-pet-settings'),
                settingsText: document.querySelector('.pet-settings') ? document.querySelector('.pet-settings').textContent : '',
                switches: Array.from(document.querySelectorAll('.pet-settings button[role="switch"]')).map(b => ({
                  label: b.getAttribute('aria-label'), checked: b.getAttribute('aria-checked'), disabled: b.disabled,
                })),
              };
            })()""")

        r1_flags = {'version': 1, 'flags': {
            'activity': False, 'businessEvents': False, 'behaviorPolicy': False,
            'uiWorldGeometry': True, 'uiWorldMove': True,
        }}
        r1_settings = {
            'enabled_true': {'enabled': True, 'roam': True, 'muted': True, 'character': 'calico-cat', 'aiEnabled': False},
            'enabled_false': {'enabled': False, 'roam': True, 'muted': True, 'character': 'calico-cat', 'aiEnabled': False},
            'enabled_true_no_roam': {'enabled': True, 'roam': False, 'muted': True, 'character': 'calico-cat', 'aiEnabled': False},
        }

        async def r1_prepare(settings_obj, arm_images):
            settings_str = json.dumps(json.dumps(settings_obj, ensure_ascii=False))
            flags_str = json.dumps(json.dumps(r1_flags, ensure_ascii=False))
            arm_str = json.dumps('1' if arm_images else '0')
            return await ev(f"""(()=>{{
              localStorage.setItem('wb-pet-settings', {settings_str});
              localStorage.setItem('wb-pet-feature-flags', {flags_str});
              localStorage.setItem('__r1_arm_images', {arm_str});
              localStorage.removeItem('wb-pet-position');
              return true;
            }})()""")

        async def r1_wait_pending(timeout=6.0):
            return await wait_for(lambda: ev("window.__r1Lifecycle ? window.__r1Lifecycle.pendingImages.length : 0"), timeout=timeout, interval=0.04)

        async def r1_unmount_release_measure():
            before = await ev("""(async()=>{
              const lc = window.__r1Lifecycle;
              const pw = window.__petWorldMove;
              const oldState = pw && pw.getState ? pw.getState.bind(pw) : null;
              const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
              const reg = mod.registerUIWorldMoveSuggestionProvider({
                takeSuggestion: () => { if (lc.afterUnmount) lc.providerCalls += 1; return null; },
                validateSuggestion: () => { if (lc.afterUnmount) lc.providerCalls += 1; return { ok: false, reason: 'provider-error' }; },
              });
              const oldStateBefore = oldState ? oldState() : null;
              window.__r1OldWorldState = oldState;
              window.__r1SpyReg = reg;
              const app = document.querySelector('#app').__vue_app__;
              if (!app) return { error: 'no-app' };
              app.unmount();
              lc.afterUnmount = true;
              lc.postUnmountTimers = 0;
              lc.postUnmountRafs = 0;
              lc.providerCalls = 0;
              return {
                error: null,
                regOk: reg.ok,
                pending: lc.pendingImages.length,
                oldStateBefore,
                petWorldHookDeleted: window.__petWorldMove === undefined,
                runtimeHookDeleted: window.__petRuntime === undefined,
              };
            })()""")
            released = await ev("window.__r1ReleaseImages ? window.__r1ReleaseImages() : -1")
            await asyncio.sleep(0.35)
            await asyncio.sleep(1.45)
            after = await ev("""(async()=>{
              const lc = window.__r1Lifecycle;
              const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
              const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
              const oldState = window.__r1OldWorldState ? window.__r1OldWorldState() : null;
              const result = {
                timers: lc.postUnmountTimers,
                rafs: lc.postUnmountRafs,
                providerCalls: lc.providerCalls,
                pendingImages: lc.pendingImages.length,
                oldState,
                host: hostMod.getPetRuntimeHost(),
                consentAvailable: mod.createUIWorldFeatureConsentConsumer().isAvailable(),
                reduceMotionListeners: window.__petReduceMotion ? window.__petReduceMotion.listeners.size : -1,
                petElementsGone: document.querySelector('.pet') === null && document.querySelector('.pet-launcher') === null,
                unhandled: (window.__unhandled || []).slice(),
              };
              if (window.__r1SpyReg && typeof window.__r1SpyReg.unregister === 'function') {
                try { window.__r1SpyReg.unregister(); } catch (e) {}
              }
              return result;
            })()""")
            return before, released, after

        def r1_scenario_result(name, ready_ok, pending_val, before, released, after):
            old = (after or {}).get('oldState') or {}
            ok = (
                bool(ready_ok)
                and before is not None and after is not None
                and before.get('error') is None and before.get('regOk') is True
                and (pending_val or 0) > 0 and before.get('pending', 0) > 0
                and released >= 1
                and before.get('petWorldHookDeleted') is True
                and before.get('runtimeHookDeleted') is True
                and after.get('timers') == 0
                and after.get('rafs') == 0
                and after.get('providerCalls') == 0
                and after.get('pendingImages') == 0
                and old.get('targetOwner') == 'none'
                and old.get('hasActiveWorldMove') is False
                and old.get('target') is None
                and old.get('state') not in ('walk', 'run')
                and after.get('host') is None
                and after.get('consentAvailable') is False
                and after.get('reduceMotionListeners') == 0
                and after.get('petElementsGone') is True
                and len(after.get('unhandled') or []) == 0
            )
            detail = {
                'scenario': name, 'ready': bool(ready_ok), 'pending': pending_val,
                'before': before, 'released': released, 'after': after,
            }
            return ok, detail

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        ready = await wait_ready()
        check('ui_app_ready_initial', ready is not None and ready['state'] == 'running', ready)

        # ===== 1. 设置面板双开关/说明/默认关闭 =====
        opened = await open_settings()
        ui = await read_full()
        geom_sw = next((s for s in ui['switches'] if s['label'] == '页面几何感知'), None)
        move_sw = next((s for s in ui['switches'] if s['label'] == '内容区自主移动'), None)
        note_text = ui['settingsText'] or ''
        check('ui_settings_two_independent_switches_default_false',
            opened and geom_sw and move_sw
            and geom_sw['checked'] == 'false' and geom_sw['disabled'] is False
            and move_sw['checked'] == 'false' and move_sw['disabled'] is False
            and ui['flags']['uiWorldGeometry'] is False and ui['flags']['uiWorldMove'] is False
            and ui['petWorld']['geometryEnabled'] is False and ui['petWorld']['moveEnabled'] is False,
            {'switches': ui['switches'], 'flags': ui['flags'], 'petWorld': ui['petWorld']})
        check('ui_settings_privacy_and_dependency_copy',
            '不读取文本' in note_text and '白名单' in note_text
            and '内容区域' in note_text and '单个安全目标' in note_text
            and '不扩大几何采集' in note_text and '需同时开启' in note_text,
            {'snippet': note_text[:500]})

        # 启用桌宠（此时两个世界开关仍关闭）
        res_enable = await click_switch('启用桌面宠物')
        await close_settings()
        await asyncio.sleep(0.35)
        s_both_off = await read_full()
        samples_off = []
        for _ in range(18):
            st = await ev("(()=>{const s=window.__petWorldMove&&window.__petWorldMove.getState(); return s?{owner:s.targetOwner,active:s.hasActiveWorldMove,state:s.state,last:s.lastEvent}:null;})()")
            samples_off.append(st)
            await asyncio.sleep(0.06)
        check('ui_dual_switch_both_off_observer_stopped_no_world',
            res_enable.get('error') is None
            and s_both_off['flags']['uiWorldGeometry'] is False and s_both_off['flags']['uiWorldMove'] is False
            and s_both_off['world']['active'] is False and s_both_off['world']['hasSnapshot'] is False
            and s_both_off['snapshot'] is None
            and s_both_off['petWorld']['geometryEnabled'] is False and s_both_off['petWorld']['moveEnabled'] is False
            and all(x and x['active'] is False and x['owner'] != 'world' for x in samples_off),
            {'state': s_both_off, 'samples': samples_off[:2]})

        # ===== 2. 仅几何感知开启 =====
        await open_settings()
        r_geo = await click_switch('页面几何感知')
        await close_settings()
        await asyncio.sleep(0.28)
        s_geo_only = await read_full()
        stored_geo_only = json.loads(s_geo_only['storedFlags'] or '{}')
        samples_geo = []
        for _ in range(24):
            st = await ev("(()=>{const s=window.__petWorldMove&&window.__petWorldMove.getState(); return s?{owner:s.targetOwner,active:s.hasActiveWorldMove,state:s.state,last:s.lastEvent}:null;})()")
            samples_geo.append(st)
            await asyncio.sleep(0.06)
        saw_floor = any(x and (x['owner'] == 'floor' or x['state'] in ('walk', 'run')) for x in samples_geo)
        check('ui_dual_switch_geometry_only_collects_floor_no_world',
            r_geo.get('error') is None and r_geo.get('after') == 'true'
            and s_geo_only['flags']['uiWorldGeometry'] is True and s_geo_only['flags']['uiWorldMove'] is False
            and stored_geo_only.get('flags') == {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'businessReminders': False, 'uiWorldGeometry': True, 'uiWorldMove': False, 'visualPlayfulness': False}
            and s_geo_only['world']['active'] is True and s_geo_only['snapshot'] is not None
            and s_geo_only['petWorld']['geometryEnabled'] is True and s_geo_only['petWorld']['moveEnabled'] is False
            and all(x and x['active'] is False and x['owner'] != 'world' for x in samples_geo)
            and saw_floor,
            {'state': s_geo_only, 'stored': stored_geo_only, 'sawFloor': saw_floor, 'samples': samples_geo[:3]})

        # ===== 3. 仅移动开启（几何关闭）：移动不可用、Observer 关闭、不自动开启几何 =====
        await open_settings()
        r_geo_off = await click_switch('页面几何感知')
        r_move_on = await click_switch('内容区自主移动')
        ui_move_only = await read_full()
        await close_settings()
        await asyncio.sleep(0.28)
        s_move_only = await read_full()
        stored_move_only = json.loads(s_move_only['storedFlags'] or '{}')
        samples_move = []
        for _ in range(18):
            st = await ev("(()=>{const s=window.__petWorldMove&&window.__petWorldMove.getState(); return s?{owner:s.targetOwner,active:s.hasActiveWorldMove,state:s.state,last:s.lastEvent}:null;})()")
            samples_move.append(st)
            await asyncio.sleep(0.06)
        check('ui_dual_switch_move_only_geometry_off_unavailable_no_auto_geometry',
            r_geo_off.get('error') is None and r_geo_off.get('after') == 'false'
            and r_move_on.get('error') is None and r_move_on.get('after') == 'true'
            and s_move_only['flags']['uiWorldMove'] is True and s_move_only['flags']['uiWorldGeometry'] is False
            and stored_move_only.get('flags') == {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'businessReminders': False, 'uiWorldGeometry': False, 'uiWorldMove': True, 'visualPlayfulness': False}
            and '需要同时开启“页面几何感知”' in (ui_move_only['settingsText'] or '')
            and s_move_only['world']['active'] is False and s_move_only['world']['hasSnapshot'] is False
            and s_move_only['snapshot'] is None
            and s_move_only['petWorld']['geometryEnabled'] is False and s_move_only['petWorld']['moveEnabled'] is True
            and all(x and x['active'] is False and x['owner'] != 'world' for x in samples_move),
            {'state': s_move_only, 'switchesText': (ui_move_only['settingsText'] or '')[:300], 'samples': samples_move[:2]})

        # ===== 4. 关闭桌宠不改 flags；开启几何后刷新持久化；仅开关变化由用户主动触发 =====
        closed = await ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 120, clientY: 120 }));
          await new Promise(r => setTimeout(r, 35));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find(b => (b.textContent || '').trim() === '关闭宠物');
          if (!btn) return { error: 'no-close-btn' };
          btn.click();
          await new Promise(r => setTimeout(r, 40));
          const h = window.__petRuntime;
          return { error: null, flags: h.getFeatureFlags(), storedFlags: localStorage.getItem('wb-pet-feature-flags'), world: h.getWorld(), snapshot: h.getWorldSnapshot(), petWorld: window.__petWorldMove ? window.__petWorldMove.getState() : null, launcher: !!document.querySelector('.pet-launcher') };
        })()""")
        check('ui_close_pet_preserves_flags_and_cleans_observer',
            closed.get('error') is None
            and closed['flags']['uiWorldMove'] is True and closed['flags']['uiWorldGeometry'] is False
            and closed['world']['active'] is False and closed['snapshot'] is None
            and closed['world']['eventSubscriptions'] == 0
            and closed['petWorld']['targetOwner'] == 'none' and closed['petWorld']['hasActiveWorldMove'] is False
            and closed['launcher'] is True,
            closed)

        # 用户主动开启几何（桌宠仍关闭），随后刷新验证持久化
        await open_settings()
        r_geo_reopen = await click_switch('页面几何感知')
        await close_settings()
        await asyncio.sleep(0.08)
        stored_after_close = await ev("(()=>({flags: window.__petRuntime.getFeatureFlags(), stored: localStorage.getItem('wb-pet-feature-flags'), settings: localStorage.getItem('wb-pet-settings')}))()")
        check('ui_geometry_enabled_while_pet_closed_does_not_observe',
            r_geo_reopen.get('error') is None and r_geo_reopen.get('after') == 'true'
            and stored_after_close['flags']['uiWorldGeometry'] is True and stored_after_close['flags']['uiWorldMove'] is True
            and stored_after_close['stored'] is not None
            and (await ev("(()=>window.__petRuntime.getWorld().active)()")) is False,
            stored_after_close)

        await cmd('Page.navigate', {'url': BASE + '/'})
        ready2 = await wait_ready()
        await asyncio.sleep(0.25)
        s_reload = await read_full()
        ready2_settings = await open_settings()
        reload_ui = await read_full()
        await close_settings()
        switches_reload = {s['label']: s['checked'] for s in reload_ui['switches']}
        check('ui_reload_persists_both_flags_v1_no_auto_observe_when_pet_closed',
            ready2 is not None and ready2_settings
            and s_reload['flags']['uiWorldGeometry'] is True and s_reload['flags']['uiWorldMove'] is True
            and switches_reload.get('页面几何感知') == 'true' and switches_reload.get('内容区自主移动') == 'true'
            and json.loads(s_reload['storedFlags'] or '{}').get('version') == 1
            and s_reload['world']['active'] is False and s_reload['world']['hasSnapshot'] is False
            and s_reload['snapshot'] is None,
            {'state': s_reload, 'switches': switches_reload})

        # 重新开启桌宠（双开关均保持 true）：真实 Provider/Observer/PetLayer 世界移动
        await open_settings()
        r_reenable = await click_switch('启用桌面宠物')
        await close_settings()
        await asyncio.sleep(0.24)
        await refresh_world_snapshot()
        target1 = await wait_world_target(timeout=8.0)
        sleep_after_target = 0.06
        await asyncio.sleep(sleep_after_target)
        s_world = await read_full()
        snap_world = s_world['snapshot']
        pw_world = s_world['petWorld']
        target = pw_world.get('target') if pw_world else None
        area = snap_world.get('contentArea') if snap_world else None
        check('ui_dual_switch_both_on_real_world_move_inside_contentarea',
            r_reenable.get('error') is None and target1 is not None
            and snap_world is not None and area is not None
            and s_world['flags']['uiWorldGeometry'] is True and s_world['flags']['uiWorldMove'] is True
            and s_world['world']['active'] is True
            and pw_world['targetOwner'] == 'world' and pw_world['hasActiveWorldMove'] is True
            and target is not None and target['x'] >= area['x'] + 10 and target['x'] + 176 <= area['x'] + area['width'] - 10
            and target['y'] >= area['y'] + 10 and target['y'] + 182 <= area['y'] + area['height'] - 10
            and pw_world['lastEvent'] is not None and pw_world['lastEvent']['type'] == 'start'
            and s_world['petState'] in ('walk', 'run'),
            {'state': s_world, 'target': target, 'area': area, 'target1': target1})

        # ===== 5. revision 变化但目标仍有效：继续移动并更新验证基线 =====
        rev_before = s_world['world']['revision'] if s_world['world'] else None
        snap_rev_before = snap_world['revision'] if snap_world else None
        pw_before = s_world['petWorld']
        scroll_res = await ev("""(()=>{const m=document.querySelector('.main'); if(!m) return false; m.dispatchEvent(new Event('scroll')); return true;})()""")
        await asyncio.sleep(0.38)
        s_rev = await read_full()
        pw_rev = s_rev['petWorld']
        check('ui_revision_refresh_revalidates_and_continues_target',
            scroll_res is True
            and s_rev['snapshot'] is not None and snap_rev_before is not None
            and s_rev['snapshot']['revision'] > snap_rev_before
            and pw_rev is not None and pw_rev['targetOwner'] == 'world' and pw_rev['hasActiveWorldMove'] is True
            and pw_before is not None and pw_before.get('target') and pw_rev.get('target')
            and pw_rev['target'] == pw_before['target']
            and pw_rev['validatedRevision'] is not None and pw_before['validatedRevision'] is not None
            and pw_rev['validatedRevision'] > pw_before['validatedRevision'],
            {'snapBefore': snap_rev_before, 'snapAfter': s_rev['snapshot'], 'pwBefore': pw_before, 'pwAfter': pw_rev})

        # ===== 6. 路由变化取消当前世界目标 =====
        route_res = await ev("""(async()=>{
          const router = (await import('/src/router/index.ts')).default;
          await router.push('/file');
          await new Promise(r => setTimeout(r, 120));
          const h = window.__petRuntime;
          const pw = window.__petWorldMove ? window.__petWorldMove.getState() : null;
          return { path: location.pathname, flags: h.getFeatureFlags(), world: h.getWorld(), snapshot: h.getWorldSnapshot(), petWorld: pw };
        })()""")
        check('ui_route_change_cancels_world_target_and_keeps_flags',
            route_res['path'] == '/file'
            and route_res['flags']['uiWorldGeometry'] is True and route_res['flags']['uiWorldMove'] is True
            and route_res['petWorld'] is not None
            and route_res['petWorld']['targetOwner'] == 'none' and route_res['petWorld']['hasActiveWorldMove'] is False
            and route_res['petWorld']['lastEvent'] is not None and route_res['petWorld']['lastEvent']['type'] == 'cancel'
            and route_res['petWorld']['lastEvent']['reason'] == 'route-change',
            route_res)

        # ===== 7. 新页面/新实例：用户拖动、resize、hidden、reducedMotion、Provider 注销 =====
        await ev("""(()=>{localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false})); return true;})()""")
        await cmd('Page.navigate', {'url': BASE + '/'})
        await wait_ready()
        await asyncio.sleep(0.2)
        await refresh_world_snapshot()
        target_p2 = await wait_world_target(timeout=8.0)
        check('ui_page2_world_target_precondition', target_p2 is not None, target_p2)

        drag_res = await ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true, button: 0, pointerId: 1, clientX: r.left + 20, clientY: r.top + 20 }));
          const immediate = window.__petWorldMove.getState();
          pet.dispatchEvent(new PointerEvent('pointercancel', { bubbles: true, pointerId: 1 }));
          return { error: null, immediate, afterCancel: window.__petWorldMove.getState() };
        })()""")
        check('ui_user_drag_immediately_preempts_world_target',
            drag_res.get('error') is None
            and drag_res['immediate']['targetOwner'] == 'none'
            and drag_res['immediate']['hasActiveWorldMove'] is False
            and drag_res['immediate']['lastEvent'] is not None
            and drag_res['immediate']['lastEvent']['type'] == 'cancel'
            and drag_res['immediate']['lastEvent']['reason'] == 'user-drag',
            drag_res)

        await refresh_world_snapshot()
        target_resize = await wait_world_target(timeout=8.0)
        resize_res = await ev("""(async()=>{
          window.dispatchEvent(new Event('resize'));
          await new Promise(r => setTimeout(r, 80));
          const h = window.__petRuntime;
          return { petWorld: window.__petWorldMove.getState(), world: h.getWorld(), flags: h.getFeatureFlags() };
        })()""")
        check('ui_window_resize_safely_cancels_world_target',
            target_resize is not None
            and resize_res['petWorld']['targetOwner'] == 'none'
            and resize_res['petWorld']['hasActiveWorldMove'] is False
            and resize_res['petWorld']['lastEvent'] is not None
            and resize_res['petWorld']['lastEvent']['type'] == 'cancel'
            and resize_res['petWorld']['lastEvent']['reason'] == 'resize'
            and resize_res['flags']['uiWorldGeometry'] is True and resize_res['flags']['uiWorldMove'] is True,
            resize_res)

        await refresh_world_snapshot()
        target_hidden = await wait_world_target(timeout=8.0)
        hidden_res = await ev("""(async()=>{
          const hiddenDesc = Object.getOwnPropertyDescriptor(Document.prototype, 'hidden');
          const visDesc = Object.getOwnPropertyDescriptor(Document.prototype, 'visibilityState');
          try {
            Object.defineProperty(document, 'hidden', { configurable: true, get: () => true });
            Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
          } catch (e) {}
          document.dispatchEvent(new Event('visibilitychange'));
          await new Promise(r => setTimeout(r, 100));
          const h = window.__petRuntime;
          const hiddenState = { petWorld: window.__petWorldMove.getState(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
          try { delete document.hidden; } catch (e) {}
          try { delete document.visibilityState; } catch (e) {}
          document.dispatchEvent(new Event('visibilitychange'));
          await new Promise(r => setTimeout(r, 300));
          const visibleState = { petWorld: window.__petWorldMove.getState(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
          return { hiddenState, visibleState };
        })()""")
        check('ui_page_hidden_cancels_world_target_and_stops_observer',
            target_hidden is not None
            and hidden_res['hiddenState']['petWorld']['targetOwner'] == 'none'
            and hidden_res['hiddenState']['petWorld']['hasActiveWorldMove'] is False
            and hidden_res['hiddenState']['petWorld']['lastEvent'] is not None
            and hidden_res['hiddenState']['petWorld']['lastEvent']['reason'] == 'document-hidden'
            and hidden_res['hiddenState']['snapshot'] is None
            and hidden_res['hiddenState']['world']['active'] is False,
            hidden_res)
        check('ui_page_visible_restores_observer_collection',
            hidden_res['visibleState']['snapshot'] is not None
            and hidden_res['visibleState']['world']['active'] is True,
            hidden_res['visibleState'])

        await refresh_world_snapshot()
        target_rm = await wait_world_target(timeout=8.0)
        rm_res = await ev("""(async()=>{
          window.__setReducedMotion(true);
          await new Promise(r => setTimeout(r, 90));
          const h = window.__petRuntime;
          const onState = { petWorld: window.__petWorldMove.getState(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
          window.__setReducedMotion(false);
          await new Promise(r => setTimeout(r, 90));
          const offState = { petWorld: window.__petWorldMove.getState(), world: h.getWorld(), snapshot: h.getWorldSnapshot() };
          return { onState, offState };
        })()""")
        check('ui_reduced_motion_dynamic_on_cancels_world_and_off_recovers_gate',
            target_rm is not None
            and rm_res['onState']['petWorld']['reducedMotion'] is True
            and rm_res['onState']['petWorld']['targetOwner'] == 'none'
            and rm_res['onState']['petWorld']['hasActiveWorldMove'] is False
            and rm_res['onState']['petWorld']['lastEvent'] is not None
            and rm_res['onState']['petWorld']['lastEvent']['reason'] == 'reduced-motion'
            and rm_res['onState']['world']['active'] is True and rm_res['onState']['snapshot'] is not None
            and rm_res['offState']['petWorld']['reducedMotion'] is False
            and rm_res['offState']['world']['active'] is True,
            rm_res)

        # ===== 7b. 世界目标激活时关闭桌宠：必须先清旧目标并停止观察；重开后继续 =====
        await refresh_world_snapshot()
        target_close = await wait_world_target(timeout=8.0)
        close_res = await ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 120, clientY: 120 }));
          await new Promise(r => setTimeout(r, 35));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find(b => (b.textContent || '').trim() === '关闭宠物');
          if (!btn) return { error: 'no-close-btn' };
          btn.click();
          await new Promise(r => setTimeout(r, 45));
          const h = window.__petRuntime;
          return { error: null, flags: h.getFeatureFlags(), storedFlags: localStorage.getItem('wb-pet-feature-flags'), world: h.getWorld(), snapshot: h.getWorldSnapshot(), petWorld: window.__petWorldMove ? window.__petWorldMove.getState() : null, launcher: !!document.querySelector('.pet-launcher') };
        })()""")
        check('ui_close_pet_during_world_move_clears_target_and_observer',
            target_close is not None
            and close_res.get('error') is None
            and close_res['flags']['uiWorldGeometry'] is True and close_res['flags']['uiWorldMove'] is True
            and close_res['petWorld'] is not None
            and close_res['petWorld']['targetOwner'] == 'none'
            and close_res['petWorld']['hasActiveWorldMove'] is False
            and close_res['petWorld']['lastEvent'] is not None
            and close_res['petWorld']['lastEvent']['type'] == 'cancel'
            and close_res['petWorld']['lastEvent']['reason'] in ('menu-open', 'pet-disabled')
            and close_res['world']['active'] is False and close_res['world']['eventSubscriptions'] == 0
            and close_res['world']['resizeObserverActive'] is False and close_res['world']['intersectionObserverActive'] is False
            and close_res['snapshot'] is None and close_res['launcher'] is True,
            {
              'targetClose': bool(target_close),
              'error': close_res.get('error'),
              'petWorld': close_res.get('petWorld'),
              'world': {k: close_res.get('world', {}).get(k) for k in ('active', 'eventSubscriptions', 'resizeObserverActive', 'intersectionObserverActive', 'hasSnapshot')},
              'snapshot': close_res.get('snapshot'),
              'launcher': close_res.get('launcher'),
              'flags': close_res.get('flags'),
            })

        # 重新开启桌宠（保留双开关），进入 Provider 替换/注销与 floor 回退验证
        reopened_ok = await ev("""(async()=>{
          const launcher = document.querySelector('.pet-launcher');
          if (!launcher) return { error: 'no-launcher' };
          launcher.click();
          await new Promise(r => setTimeout(r, 55));
          const sw = document.querySelector('.pet-settings button[role="switch"][aria-label="启用桌面宠物"]');
          if (!sw) return { error: 'no-switch' };
          if (sw.getAttribute('aria-checked') !== 'true') sw.click();
          await new Promise(r => setTimeout(r, 40));
          const done = Array.from(document.querySelectorAll('button')).find(b => (b.textContent || '').trim() === '完成');
          if (done) done.click();
          await new Promise(r => setTimeout(r, 40));
          return { error: null, flags: window.__petRuntime.getFeatureFlags() };
        })()""")
        await asyncio.sleep(0.24)
        await refresh_world_snapshot()
        target_provider = await wait_world_target(timeout=8.0)
        check('ui_reopen_after_close_world_target_restores',
            reopened_ok.get('error') is None
            and reopened_ok['flags']['uiWorldGeometry'] is True and reopened_ok['flags']['uiWorldMove'] is True
            and target_provider is not None,
            {'reopen': reopened_ok, 'target': target_provider})
        provider_res = await ev("""(async()=>{
          const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
          const reg = mod.registerUIWorldMoveSuggestionProvider({
            takeSuggestion: () => null,
            validateSuggestion: () => ({ ok: false, reason: 'provider-error' }),
          });
          await new Promise(r => setTimeout(r, 90));
          const afterReplace = window.__petWorldMove.getState();
          reg.unregister();
          const consumer = mod.createUIWorldMoveConsumer();
          const afterUnreg = {
            take: consumer.takeSuggestion({ now: Date.now(), petWidth: 176, petHeight: 182, padding: 10 }),
            validate: consumer.validateSuggestion({}, { mode: 'start', now: Date.now(), petWidth: 176, petHeight: 182, padding: 10 }),
          };
          consumer.dispose();
          return { ok: reg.ok, afterReplace, afterUnreg };
        })()""")
        check('ui_provider_swap_and_unregister_cancels_world_target_safely',
            target_provider is not None
            and provider_res['ok'] is True
            and provider_res['afterReplace']['targetOwner'] == 'none'
            and provider_res['afterReplace']['hasActiveWorldMove'] is False
            and provider_res['afterReplace']['lastEvent'] is not None
            and provider_res['afterReplace']['lastEvent']['type'] in ('cancel', 'invalid')
            and provider_res['afterReplace']['lastEvent']['reason'] == 'provider-error'
            and provider_res['afterUnreg']['take'] is None
            and provider_res['afterUnreg']['validate']['ok'] is False
            and             provider_res['afterUnreg']['validate']['reason'] == 'no-provider',
            provider_res)

        # Provider 不可用/缺失时，world 目标取消后应由现有 floor 规则恢复
        floor_recovered = await wait_for(lambda: ev("""(()=>{
          const s = window.__petWorldMove && window.__petWorldMove.getState();
          if (!s || s.hasActiveWorldMove || s.targetOwner === 'world') return null;
          if (s.targetOwner === 'floor' || s.state === 'walk' || s.state === 'run') {
            return { owner: s.targetOwner, state: s.state, target: s.target, active: s.hasActiveWorldMove, last: s.lastEvent };
          }
          return null;
        })()"""), timeout=4.5, interval=0.06)
        check('ui_world_invalid_or_provider_missing_floor_recovers',
            floor_recovered is not None
            and floor_recovered['owner'] in ('floor', 'none')
            and floor_recovered['active'] is False
            and (floor_recovered['owner'] == 'floor' or floor_recovered['state'] in ('walk', 'run')),
            floor_recovered)

        # ===== 7c. 9.2B-R1：挂起异步 Promise 后卸载页面，恢复 Promise 后不得残留 timer/rAF/Provider/目标 =====
        r1_script = await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': R1_LIFECYCLE_SCRIPT})
        r1_script_id = r1_script.get('identifier')
        r1_lifecycle_results = []

        # 场景 1：onMounted 异步 IIFE 尚未完成（角色图片加载被挂起）时卸载
        await r1_prepare(r1_settings['enabled_true'], True)
        await cmd('Page.navigate', {'url': BASE + '/'})
        s1_ready = await wait_ready()
        s1_pending = await r1_wait_pending()
        s1_before, s1_released, s1_after = await r1_unmount_release_measure()
        s1_ok, s1_detail = r1_scenario_result('onMounted_async_pending', s1_ready is not None, s1_pending, s1_before, s1_released, s1_after)
        r1_lifecycle_results.append((s1_ok, s1_detail))

        # 场景 2：settings.enabled watcher 已进入异步流程（启用桌宠后角色加载挂起）时卸载
        await r1_prepare(r1_settings['enabled_false'], False)
        await cmd('Page.navigate', {'url': BASE + '/'})
        s2_ready = await wait_ready()
        await wait_for(lambda: ev("!!document.querySelector('.pet-launcher')"), timeout=5.0)
        await asyncio.sleep(0.25)
        await ev("window.__r1ArmImages && window.__r1ArmImages(); true")
        await open_settings()
        await click_switch('启用桌面宠物')
        s2_pending = await r1_wait_pending()
        s2_before, s2_released, s2_after = await r1_unmount_release_measure()
        s2_ok, s2_detail = r1_scenario_result('settings_enabled_watcher_pending', s2_ready is not None, s2_pending, s2_before, s2_released, s2_after)
        r1_lifecycle_results.append((s2_ok, s2_detail))

        # 场景 3：hostVisible watcher 已进入异步流程（隐藏->可见后角色加载挂起）时卸载
        await r1_prepare(r1_settings['enabled_true_no_roam'], False)
        await cmd('Page.navigate', {'url': BASE + '/'})
        s3_ready = await wait_ready()
        await wait_for(lambda: ev("!!document.querySelector('.pet[data-ready=\"true\"]')"), timeout=6.0)
        await ev("window.__r1ArmImages && window.__r1ArmImages(); true")
        await ev("""(async()=>{
          const auth = await import('/src/stores/auth.ts');
          auth.clearAuth();
          await new Promise(r => setTimeout(r, 40));
          auth.setAuth('test-token', { userId: 1, orgId: 1, userName: 'tester', nickname: 'Tester', orgName: 'Test Org', role: 'admin', isPlatformAdmin: true, email: 'tester@example.com' });
          return true;
        })()""")
        s3_pending = await r1_wait_pending()
        s3_before, s3_released, s3_after = await r1_unmount_release_measure()
        s3_ok, s3_detail = r1_scenario_result('host_visible_watcher_pending', s3_ready is not None, s3_pending, s3_before, s3_released, s3_after)
        r1_lifecycle_results.append((s3_ok, s3_detail))

        if r1_script_id:
            try:
                await cmd('Page.removeScriptToEvaluateOnNewDocument', {'identifier': r1_script_id})
            except Exception:
                pass
        r1_ok = all(ok for ok, _ in r1_lifecycle_results)

        # 为原有卸载清理断言准备新的 App 实例（保留原断言，不替换为 R1 结果）
        await r1_prepare(r1_settings['enabled_true'], False)
        await cmd('Page.navigate', {'url': BASE + '/'})
        await wait_ready()
        await asyncio.sleep(0.2)

        # ===== 8. PetLayer 卸载后 Provider 不再被调用；Host 清理；flags 持久化不变 =====
        unmount_res = await ev("""(async()=>{
          const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
          const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
          let calls = 0;
          const reg = mod.registerUIWorldMoveSuggestionProvider({
            takeSuggestion: () => { calls += 1; return null; },
            validateSuggestion: () => { calls += 1; return { ok: false, reason: 'provider-error' }; },
          });
          const hook = window.__petRuntime;
          const before = { world: hook.getWorld(), snapshot: hook.getWorldSnapshot(), flags: hook.getFeatureFlags(), calls };
          const app = document.querySelector('#app').__vue_app__;
          app.unmount();
          await new Promise(r => setTimeout(r, 650));
          const after = {
            calls,
            petWorldHookDeleted: window.__petWorldMove === undefined,
            runtimeHookDeleted: window.__petRuntime === undefined,
            host: hostMod.getPetRuntimeHost(),
            consentAvailable: mod.createUIWorldFeatureConsentConsumer().isAvailable(),
            storedFlags: localStorage.getItem('wb-pet-feature-flags'),
            storedSettings: localStorage.getItem('wb-pet-settings'),
            reduceMotionListeners: window.__petReduceMotion.listeners.size,
            petElementsGone: document.querySelector('.pet') === null && document.querySelector('.pet-launcher') === null,
            unhandled: (window.__unhandled || []).slice(),
          };
          reg.unregister();
          return { before, after, regOk: reg.ok };
        })()""")
        stored_after_unmount = json.loads(unmount_res['after']['storedFlags'] or '{}') if unmount_res.get('after') else {}
        check('ui_petlayer_unmount_provider_not_called_and_host_cleaned',
            unmount_res.get('regOk') is True
            and unmount_res['before']['calls'] == 0
            and unmount_res['after']['calls'] == 0
            and unmount_res['after']['petWorldHookDeleted'] is True
            and unmount_res['after']['runtimeHookDeleted'] is True
            and unmount_res['after']['host'] is None
            and unmount_res['after']['consentAvailable'] is False
            and unmount_res['after']['storedFlags'] is not None
            and stored_after_unmount.get('version') == 1
            and stored_after_unmount.get('flags', {}).get('uiWorldGeometry') is True
            and stored_after_unmount.get('flags', {}).get('uiWorldMove') is True
            and unmount_res['after']['storedSettings'] is not None
            and unmount_res['after']['reduceMotionListeners'] == 0
            and unmount_res['after']['petElementsGone'] is True
            and len(unmount_res.get('after', {}).get('unhandled') or []) == 0
            and r1_ok is True,
            {
                'r1_lifecycle': [
                    {'scenario': d.get('scenario'), 'ok': ok, 'ready': d.get('ready'), 'pending': d.get('pending'),
                     'released': d.get('released'),
                     'timers': (d.get('after') or {}).get('timers'),
                     'rafs': (d.get('after') or {}).get('rafs'),
                     'providerCalls': (d.get('after') or {}).get('providerCalls'),
                     'oldState': (d.get('after') or {}).get('oldState'),
                     'host': (d.get('after') or {}).get('host'),
                     'consentAvailable': (d.get('after') or {}).get('consentAvailable'),
                     'reduceMotionListeners': (d.get('after') or {}).get('reduceMotionListeners'),
                     'petElementsGone': (d.get('after') or {}).get('petElementsGone'),
                     'unhandled': (d.get('after') or {}).get('unhandled')}
                    for ok, d in r1_lifecycle_results
                ],
                'unmount': {
                    'regOk': unmount_res.get('regOk'),
                    'beforeCalls': (unmount_res.get('before') or {}).get('calls'),
                    'after': unmount_res.get('after'),
                },
            })

        check('ui_stage9_2_no_console_errors_or_exceptions', len(errs) == 0 and len(excs) == 0, {'errs': errs[:8], 'excs': excs[:8]})
        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'stage9_2_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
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
