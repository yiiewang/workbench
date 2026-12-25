#!/usr/bin/env python3
"""Stage 10.6 视觉互动与 Overlay 恶作剧核心契约测试（真实 Vite + 无头 Chrome）。"""

import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9538
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4027'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)
RESULT_FILE = RESULT_DIR / 'stage10_6_visual_interaction_core_result.json'

MOCK = r"""
(() => {
  try {
    localStorage.setItem('workbench_auth_token','test-token');
    localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    localStorage.setItem('workbench-current-org','1');
    localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false, visualPlayfulnessIntensity:'low'}));
    localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:80, y:120}));
    localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,businessReminders:false,uiWorldGeometry:false,uiWorldMove:false,visualPlayfulness:false,attention:false}}));
  } catch (e) {}
  const origFetch = window.fetch.bind(window);
  const json = (data, status = 200) => new Response(JSON.stringify({ code: 0, msg: 'ok', data }), { status, headers: { 'Content-Type': 'application/json' } });
  const mocked = async (input, init) => {
    const url = typeof input === 'string' ? input : (input && input.url) || '';
    if (url.startsWith('/api/userinfo')) return json({ user: { userId: 1, userName: 'tester', nickname: 'Tester', mobile: '', email: 'tester@example.com', isPlatformAdmin: true }, orgs: [{ orgId: 1, orgName: 'Test Org', role: 'owner', status: 'active', features: ['file','share','todo','admin'] }], currentOrgId: 1, role: 'admin', features: ['file','share','todo','admin'] });
    if (url.startsWith('/api/tree')) return json({ path: '', dirs: [], files: [] });
    if (url.startsWith('/api/tasks/revision')) return json({ revision: 0 });
    if (url.startsWith('/api/tasks')) return json({ orgs: {}, revision: 0 });
    if (url.startsWith('/api/')) return json({});
    return origFetch(input, init);
  };
  window.fetch = mocked;
})();
"""


async def evaluate(ws_url):
    async with websockets.connect(ws_url, max_size=60 * 1024 * 1024) as ws:
        seq = 0

        async def cmd(method, params=None):
            nonlocal seq
            seq += 1
            mid = seq
            await ws.send(json.dumps({'id': mid, 'method': method, 'params': params or {}}))
            while True:
                response = json.loads(await ws.recv())
                if response.get('id') == mid:
                    return response.get('result', {})

        async def ev(expr):
            result = await cmd('Runtime.evaluate', {'expression': expr, 'awaitPromise': True, 'returnByValue': True})
            if 'exceptionDetails' in result:
                raise RuntimeError(result['exceptionDetails'])
            return result.get('result', {}).get('value')

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})
        await cmd('Page.navigate', {'url': BASE + '/'})
        for _ in range(80):
            ready = await ev("!!(window.__petRuntime && window.__petRuntime.getState() === 'running' && document.querySelector('.pet[data-ready=\"true\"]'))")
            if ready:
                break
            await asyncio.sleep(0.1)

        checks = []

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

        baseline = await ev("""(() => {
          const h = window.__petRuntime;
          return { flags: h.getFeatureFlags(), copy: !!document.querySelector('.pet-visual-copy') };
        })()""")
        check('s106_default_disabled', baseline['flags']['visualPlayfulness'] is False and baseline['copy'] is False, baseline)

        contract = await ev("""(async () => {
          const consent = await import('/src/living-pet/runtime/PetFeatureConsent.ts');
          const types = await import('/src/platform/events/types.ts');
          const flags = await import('/src/living-pet/runtime/FeatureFlags.ts');
          const storage = { getItem: () => null, setItem: () => {} };
          const f = new flags.PetFeatureFlags({ storage });
          return {
            keys: types.PET_FEATURE_KEYS.join(','),
            consentKeys: consent.PET_FEATURE_CONSENT_KEYS.join(','),
            defaults: f.getState().flags,
            normalized: consent.normalizePetVisualPlayfulnessState({enabled: true, intensity: 'bad'}),
          };
        })()""")
        check('s106_flag_default_and_intensity_normalized',
              contract['keys'] == 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness,attention'
              and contract['consentKeys'] == 'activity,businessEvents,behaviorPolicy,businessReminders,visualPlayfulness,attention'
              and contract['defaults']['visualPlayfulness'] is False
              and contract['normalized']['intensity'] == 'low', contract)

        opened = await ev("""(async () => {
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 12, clientY: r.y + 12 }));
          await new Promise((res) => setTimeout(res, 40));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '设置');
          btn.click();
          await new Promise((res) => setTimeout(res, 80));
          const switches = Array.from(document.querySelectorAll('.pet-settings button[role=switch]')).map((el) => el.getAttribute('aria-label'));
          const groups = Array.from(document.querySelectorAll('.pet-settings [role=group]')).map((el) => el.getAttribute('aria-label'));
          const intensity = Array.from(document.querySelectorAll('.pet-settings .ui-segmented')).map((el) => Array.from(el.querySelectorAll('button')).map((b) => b.textContent.trim()).join(','));
          return { switches, groups, intensity };
        })()""")
        check('s106_settings_controls_exist', '视觉恶作剧' in opened['switches'] and '视觉表现' in opened['groups'] and '低,中,高' in opened['intensity'], opened)

        style = await ev("""(() => {
          const pet = document.querySelector('.pet');
          const layer = document.querySelector('.pet-layer');
          const cs = getComputedStyle(layer);
          return { petPointer: getComputedStyle(pet).pointerEvents, layerPointer: cs.pointerEvents, zIndex: cs.zIndex };
        })()""")
        check('s106_pet_layer_is_pointer_transparent', style['layerPointer'] == 'none' and style['petPointer'] == 'auto', style)

        before_dom = await ev("""(() => { const app = document.querySelector('#app'); return app ? app.innerHTML.length : document.body.innerHTML.length; })()""")
        trigger = await ev("""(async () => {
          window.__petRuntime.setFeatureFlag('visualPlayfulness', true);
          await new Promise((r) => setTimeout(r, 80));
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          const opts = { bubbles: true, cancelable: true, clientX: r.x + 8, clientY: r.y + 8, pointerId: 1, button: 0, pointerType: 'mouse' };
          pet.dispatchEvent(new PointerEvent('pointerdown', opts));
          pet.dispatchEvent(new PointerEvent('pointerup', opts));
          pet.dispatchEvent(new PointerEvent('pointerdown', opts));
          pet.dispatchEvent(new PointerEvent('pointerup', opts));
          await new Promise((res) => setTimeout(res, 100));
          const copy = document.querySelector('.pet-visual-copy');
          return {
            flag: window.__petRuntime.getFeatureFlags().visualPlayfulness,
            exists: !!copy,
            ariaHidden: copy ? copy.getAttribute('aria-hidden') : null,
            pointer: copy ? getComputedStyle(copy).pointerEvents : null,
            canvas: !!(copy && copy.querySelector('canvas')),
            tabs: copy ? copy.querySelectorAll('[tabindex]').length : -1,
          };
        })()""")
        check('s106_double_click_renders_non_interactive_copy', trigger['flag'] is True and trigger['exists'] is True and trigger['ariaHidden'] == 'true' and trigger['pointer'] == 'none' and trigger['canvas'] is True and trigger['tabs'] == 0, trigger)

        after_dom = await ev("""(() => { const app = document.querySelector('#app'); return app ? app.innerHTML.length : document.body.innerHTML.length; })()""")
        check('s106_business_dom_not_rewritten', abs(after_dom - before_dom) < 6000, {'before': before_dom, 'after': after_dom})

        pass_through = await ev("""(async () => {
          const copy = document.querySelector('.pet-visual-copy');
          if (!copy) return { hit: null };
          const r = copy.getBoundingClientRect();
          const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
          return { hit: hit ? (hit.className || hit.tagName) : null };
        })()""")
        check('s106_click_hits_underlying_element', pass_through['hit'] is not None and 'pet-visual-copy' not in str(pass_through['hit']), pass_through)

        cleaned = await ev("""(async () => {
          window.__petRuntime.setFeatureFlag('visualPlayfulness', false);
          await new Promise((r) => setTimeout(r, 80));
          return { flag: window.__petRuntime.getFeatureFlags().visualPlayfulness, copy: !!document.querySelector('.pet-visual-copy') };
        })()""")
        check('s106_disabled_clears_immediately', cleaned['flag'] is False and cleaned['copy'] is False, cleaned)

        reduced = await ev("""(async () => {
          window.__petRuntime.setFeatureFlag('visualPlayfulness', true);
          const mql = window.matchMedia('(prefers-reduced-motion: reduce)');
          if (mql && typeof mql.dispatchEvent === 'function') {
            Object.defineProperty(mql, 'matches', { configurable: true, get: () => true });
            mql.dispatchEvent(new Event('change'));
          }
          await new Promise((r) => setTimeout(r, 100));
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('dblclick', { bubbles: true, cancelable: true, clientX: r.x + 8, clientY: r.y + 8 }));
          await new Promise((res) => setTimeout(res, 100));
          return { copy: !!document.querySelector('.pet-visual-copy') };
        })()""")
        check('s106_reduced_motion_blocks_copy', reduced['copy'] is False, reduced)

        return {'ok': all(c['ok'] for c in checks), 'total': len(checks),
                'failed': sum(1 for c in checks if not c['ok']), 'checks': checks}


async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    data = await evaluate(pages[0]['webSocketDebuggerUrl'])
    RESULT_FILE.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding='utf-8')
    print('STAGE10_6_CORE ok=', data['ok'], 'total=', data['total'], 'failed=', data['failed'])
    for item in data['checks']:
        if not item['ok']:
            print('FAIL', item['name'], json.dumps(item['detail'], ensure_ascii=False)[:1500])
    return 0 if data['ok'] else 1


if __name__ == '__main__':
    sys.dont_write_bytecode = True
    sys.exit(asyncio.run(main()))
