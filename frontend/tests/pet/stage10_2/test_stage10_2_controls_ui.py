#!/usr/bin/env python3
"""Stage 10.2 感知开关控制面 UI 验收（真实 Vite + 无头 Chrome）。"""

import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9533
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)
RESULT_FILE = RESULT_DIR / 'stage10_2_controls_ui_result.json'

MOCK = r"""
(() => {
  try {
    localStorage.setItem('workbench_auth_token','test-token');
    localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    localStorage.setItem('workbench-current-org','1');
    localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
    localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:80, y:120}));
    localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,businessReminders:false,uiWorldGeometry:false,uiWorldMove:false,visualPlayfulness:false}}));
  } catch (e) {}
  Math.random = () => 0.5;
  window.__s102Events = [];
  window.__s102Timers = { active: false, count: 0 };
  window.__s102Rafs = { active: false, count: 0 };
  const origSetTimeout = window.setTimeout.bind(window);
  window.setTimeout = function(fn, delay, ...args) {
    if (window.__s102Timers.active) window.__s102Timers.count += 1;
    return origSetTimeout(fn, delay, ...args);
  };
  const origRaf = window.requestAnimationFrame.bind(window);
  window.requestAnimationFrame = function(fn) {
    if (window.__s102Rafs.active) window.__s102Rafs.count += 1;
    return origRaf(fn);
  };
  const origMatchMedia = window.matchMedia ? window.matchMedia.bind(window) : null;
  window.__s102ReduceMotion = { matches: false, listeners: new Set() };
  window.matchMedia = (query) => {
    if (String(query).includes('prefers-reduced-motion')) {
      return {
        media: query,
        get matches() { return window.__s102ReduceMotion.matches === true; },
        addEventListener(type, fn) { if (type === 'change') window.__s102ReduceMotion.listeners.add(fn); },
        removeEventListener(type, fn) { if (type === 'change') window.__s102ReduceMotion.listeners.delete(fn); },
        addListener(fn) { window.__s102ReduceMotion.listeners.add(fn); },
        removeListener(fn) { window.__s102ReduceMotion.listeners.delete(fn); },
      };
    }
    return origMatchMedia ? origMatchMedia(query) : { media: query, matches: false, addEventListener(){}, removeEventListener(){}, addListener(){}, removeListener(){} };
  };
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
  mocked.__s102Mocked = true;
  window.fetch = mocked;
})();
"""

LABELS = {
    'activity': '活动感知',
    'businessEvents': '业务界面信号',
    'behaviorPolicy': '行为建议策略',
    'businessReminders': '业务提醒',
    'uiWorldGeometry': '页面几何感知',
    'uiWorldMove': '内容区自主移动',
    'visualPlayfulness': '视觉恶作剧',
}
FEATURE_KEYS = list(LABELS)

READY_EXPR = """(()=>{
  const h = window.__petRuntime;
  if (!h || h.getState() !== 'running') return null;
  if (!document.querySelector('.pet[data-ready="true"]')) return null;
  return { flags: h.getFeatureFlags(), listenerCount: h.getListenerCount() };
})()"""

RESOURCE_EXPR = """(()=>{
  const h = window.__petRuntime;
  if (!h) return null;
  return {
    flags: h.getFeatureFlags(),
    activity: h.getActivity(),
    business: h.getBusiness(),
    behavior: h.getBehavior(),
    world: h.getWorld(),
    listeners: h.getListenerCount(),
  };
})()"""


def zero_activity(value):
    return (value['inputListeners'] == 0 and value['visibilityListener'] == 0
            and value['routeSubscriptions'] == 0 and value['timerActive'] is False)


def zero_business(value):
    return (value['active'] is False and value['routeSubscriptions'] == 0
            and value['actionObserverRegistered'] is False and value['uiListeners'] == 0)


def zero_behavior(value):
    return (value['active'] is False and value['subscriptions']['total'] == 0
            and value['pendingCount'] == 0)


def zero_observer_resources(value):
    diag = value['world']
    counts = ('eventSubscriptions', 'scrollListenerCount')
    flags = ('resizeObserverActive', 'intersectionObserverActive',
             'resizeListenerActive', 'visibilityListenerActive', 'pendingRefresh')
    return (all(diag.get(key) == 0 for key in counts)
            and all(diag.get(key) is False for key in flags)
            and diag.get('active') is False)


def resource_delta(before, after):
    def counts(value):
        return {
            'activityInput': value['activity']['inputListeners'],
            'activityVisibility': value['activity']['visibilityListener'],
            'activityRoutes': value['activity']['routeSubscriptions'],
            'activityTimer': int(value['activity']['timerActive']),
            'businessUi': value['business']['uiListeners'],
            'businessRoutes': value['business']['routeSubscriptions'],
            'behaviorSubs': value['behavior']['subscriptions']['total'],
            'worldSubs': value['world']['eventSubscriptions'],
            'worldScroll': value['world']['scrollListenerCount'],
            'worldResizeObserver': int(value['world']['resizeObserverActive']),
            'worldIntersectionObserver': int(value['world']['intersectionObserverActive']),
            'worldResizeListener': int(value['world']['resizeListenerActive']),
            'worldVisibilityListener': int(value['world']['visibilityListenerActive']),
            'worldTimer': int(value['world']['pendingRefresh']),
        }
    left, right = counts(before), counts(after)
    return {key: right[key] - left[key] for key in left}


class Page:
    def __init__(self):
        self.ws = None
        self._seq = 0
        self.checks = []
        self.errs = []
        self.excs = []

    def check(self, name, ok, detail=None):
        self.checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

    async def connect(self):
        pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
        self.ws = await websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=60 * 1024 * 1024)
        await self.cmd('Runtime.enable')
        await self.cmd('Page.enable')
        await self.cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})

    async def close(self):
        if self.ws is not None:
            await self.ws.close()

    async def cmd(self, method, params=None):
        self._seq += 1
        mid = self._seq
        await self.ws.send(json.dumps({'id': mid, 'method': method, 'params': params or {}}))
        while True:
            msg = json.loads(await self.ws.recv())
            if msg.get('method') == 'Runtime.exceptionThrown':
                e = msg['params']['exceptionDetails']
                self.excs.append(str(e.get('exception', {}).get('description') or e.get('text'))[:400])
            if msg.get('method') == 'Runtime.consoleAPICalled':
                t = msg['params'].get('type')
                vals = [a.get('value') or a.get('description', '') for a in msg['params'].get('args', [])]
                if t in ('error', 'warning'):
                    self.errs.append(t + ': ' + ' '.join(map(str, vals))[:400])
            if msg.get('id') == mid:
                return msg.get('result', {})

    async def ev(self, expression):
        r = await self.cmd('Runtime.evaluate', {'expression': expression, 'returnByValue': True, 'awaitPromise': True})
        if 'exceptionDetails' in r:
            raise RuntimeError(str(r['exceptionDetails'])[:1800])
        return r.get('result', {}).get('value')

    async def wait_expr(self, expression, timeout=12.0, interval=0.08):
        deadline = asyncio.get_event_loop().time() + timeout
        last = None
        while asyncio.get_event_loop().time() < deadline:
            last = await self.ev(expression)
            if last:
                return last
            await asyncio.sleep(interval)
        return last

    async def ready(self):
        await self.cmd('Page.navigate', {'url': BASE + '/'})
        return await self.wait_expr(READY_EXPR)

    async def subscribe_events(self):
        return await self.ev("""(()=>{
          const h = window.__petRuntime;
          window.__s102Events.length = 0;
          const types = ['user:activity','user:idle','user:returned','business:action-started',
            'business:action-succeeded','business:action-failed','business:ui-signal','runtime:feature-changed'];
          window.__s102Unsubs = types.map((type) => h.on(type, (p) => window.__s102Events.push({type, p})));
          return types.length;
        })()""")

    async def open_settings(self):
        return await self.ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 12, clientY: r.y + 12 }));
          await new Promise((res) => setTimeout(res, 40));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '设置');
          if (!btn) return { error: 'no-settings-menu-button' };
          btn.click();
          await new Promise((res) => setTimeout(res, 80));
          return { error: null, open: !!document.querySelector('.pet-settings') };
        })()""")

    async def switches(self):
        return await self.ev("""(()=>Array.from(
          document.querySelectorAll('.pet-settings button[role="switch"]')
        ).map((el) => ({
          label: el.getAttribute('aria-label'),
          checked: el.getAttribute('aria-checked'),
          disabled: el.disabled,
          tag: el.tagName,
          focusable: el.tabIndex >= 0,
        })))()""")

    async def click_switch(self, label):
        expr = """(async()=>{
          const el = document.querySelector('.pet-settings button[role="switch"][aria-label=%s]');
          if (!el || el.disabled) return { error: 'unavailable' };
          const before = el.getAttribute('aria-checked');
          el.click();
          await new Promise((r) => setTimeout(r, 80));
          return { before, after: el.getAttribute('aria-checked') };
        })()""" % json.dumps(label)
        return await self.ev(expr)

    async def keyboard_toggle(self, label):
        expr = """(()=>{
          const el = document.querySelector('.pet-settings button[role="switch"][aria-label=%s]');
          if (!el || el.disabled) return null;
          el.focus();
          return { focused: document.activeElement === el, before: el.getAttribute('aria-checked') };
        })()""" % json.dumps(label)
        before = await self.ev(expr)
        if not before:
            return None
        await self.cmd('Input.dispatchKeyEvent', {'type': 'keyDown', 'key': 'Enter', 'code': 'Enter',
                                                  'text': '\r', 'unmodifiedText': '\r',
                                                  'windowsVirtualKeyCode': 13, 'nativeVirtualKeyCode': 13})
        await asyncio.sleep(0.04)
        await self.cmd('Input.dispatchKeyEvent', {'type': 'keyUp', 'key': 'Enter', 'code': 'Enter',
                                                  'windowsVirtualKeyCode': 13, 'nativeVirtualKeyCode': 13})
        await asyncio.sleep(0.1)
        after = await self.ev("""(()=>{
          const el = document.querySelector('.pet-settings button[role="switch"][aria-label=%s]');
          return el ? el.getAttribute('aria-checked') : null;
        })()""" % json.dumps(label))
        return {'focused': before['focused'], 'before': before['before'], 'after': after}

    async def dev_set(self, feature, enabled):
        return await self.ev('window.__petRuntime.setFeatureFlag(%s, %s); true'
                             % (json.dumps(feature), json.dumps(enabled)))

    def result(self):
        failed = [c['name'] for c in self.checks if not c['ok']]
        return {
            'ok': len(failed) == 0 and len(self.checks) > 0,
            'total': len(self.checks),
            'failed': failed,
            'checks': self.checks,
            'console_errors': self.errs[:8],
            'exceptions': self.excs[:8],
        }


async def main():
    page = Page()
    await page.connect()
    try:
        ready = await page.ready()
        page.check('s102_default_flags_all_off',
                   ready is not None and all(ready['flags'][key] is False for key in FEATURE_KEYS),
                   {'ready': ready})

        opened = await page.open_settings()
        switches = await page.switches()
        labels = [s['label'] for s in switches]
        flag_switches = [s for s in switches if s['label'] in LABELS.values()]
        page.check('s102_six_flags_have_ui_default_off',
                   opened.get('open') is True
                   and sorted(s['label'] for s in flag_switches) == sorted(LABELS.values())
                   and all(s['checked'] == 'false' for s in flag_switches)
                   and all(s['disabled'] is False for s in flag_switches),
                   {'opened': opened, 'switches': switches})
        page.check('s102_switches_accessible_and_keyboard_reachable',
                   all(s['tag'] == 'BUTTON' and s['focusable'] and s['label'] for s in switches),
                   {'switches': switches})

        baseline = await page.ev(RESOURCE_EXPR)
        page.check('s102_off_baseline_no_observer_resources',
                   zero_activity(baseline['activity'])
                   and zero_business(baseline['business'])
                   and zero_behavior(baseline['behavior'])
                   and zero_observer_resources(baseline),
                   {'baseline': baseline})

        click_activity = await page.click_switch(LABELS['activity'])
        after_click = await page.ev(RESOURCE_EXPR)
        persisted = await page.ev("JSON.parse(localStorage.getItem('wb-pet-feature-flags'))")
        page.check('s102_activity_switch_updates_flag_and_observer',
                   click_activity.get('before') == 'false' and click_activity.get('after') == 'true'
                   and after_click['flags']['activity'] is True
                   and persisted['flags']['activity'] is True
                   and after_click['activity']['inputListeners'] > 0,
                   {'click': click_activity, 'after': after_click, 'persisted': persisted})

        await page.dev_set('activity', False)
        await asyncio.sleep(0.1)
        dev_off = await page.switches()
        activity_off = next(s for s in dev_off if s['label'] == LABELS['activity'])
        page.check('s102_dev_hook_syncs_ui_state', activity_off['checked'] == 'false',
                   {'switches': dev_off})

        keyboard = await page.keyboard_toggle(LABELS['businessEvents'])
        page.check('s102_keyboard_toggle_changes_business_flag',
                   keyboard is not None and keyboard['focused'] is True
                   and keyboard['before'] == 'false' and keyboard['after'] == 'true',
                   {'keyboard': keyboard})

        for feature in FEATURE_KEYS:
            await page.dev_set(feature, True)
        await asyncio.sleep(0.12)
        enabled = await page.ev(RESOURCE_EXPR)
        page.check('s102_all_flags_enable_expected_capabilities',
                   enabled['activity']['inputListeners'] > 0
                   and enabled['business']['active'] is True
                   and enabled['behavior']['behaviorPolicyEnabled'] is True
                   and enabled['behavior']['subscriptions']['total'] > 0
                   and enabled['world']['active'] is True,
                   {'enabled': enabled})

        await page.subscribe_events()
        for feature in FEATURE_KEYS:
            await page.dev_set(feature, False)
        await page.ev("window.__s102Timers.active = true; window.__s102Rafs.active = true; true")
        await page.ev("document.dispatchEvent(new Event('visibilitychange')); window.dispatchEvent(new Event('resize')); true")
        await page.ev("document.dispatchEvent(new PointerEvent('pointerdown', {bubbles:true})); true")
        await asyncio.sleep(0.35)
        expr = """(()=>{
          window.__s102Timers.active = false; window.__s102Rafs.active = false;
          return { resources: (%s), events: window.__s102Events.slice(),
            timers: window.__s102Timers.count, rafs: window.__s102Rafs.count };
        })()""" % RESOURCE_EXPR.strip()
        closed = await page.ev(expr)
        closed_resources = closed['resources']
        delivery = [e for e in closed['events'] if e['type'] != 'runtime:feature-changed']
        page.check('s102_disabled_resources_released',
                   zero_activity(closed_resources['activity'])
                   and zero_business(closed_resources['business'])
                   and zero_behavior(closed_resources['behavior'])
                   and zero_observer_resources(closed_resources)
                   and all(closed_resources['flags'][key] is False for key in FEATURE_KEYS),
                   {'closed': closed_resources})
        # 桌宠位置/物理与 Pet2D 渲染本来就有两条 rAF 循环；全局 spy 计数只作诊断，
        # 不作为门禁。实际资源门禁使用各 observer 的 listener/timer/订阅诊断计数。
        page.check('s102_disabled_no_event_delivery',
                   len(delivery) == 0,
                   {'events': delivery, 'timers': closed['timers'], 'rafs': closed['rafs']})
        page.check('s102_resource_count_snapshot_returns_to_baseline',
                   all(value == 0 for value in resource_delta(baseline, closed_resources).values()),
                   {'delta': resource_delta(baseline, closed_resources)})

        await page.ev("""(()=>{
          window.__s102ReduceMotion.matches = true;
          for (const fn of window.__s102ReduceMotion.listeners) fn({ matches: true });
          return true;
        })()""")
        reduced = await page.ev("""(async()=>{
          const mod = await import('/src/living-pet/behavior/PetBehaviorPolicy.ts');
          const snapshot = { enabled: true, hostVisible: true, documentHidden: false,
            roam: true, reducedMotion: true, menuOpen: false, dragging: false,
            busy: false, state: 'idle', hasTarget: false, now: Date.now() };
          const proposal = { proposalId: 'test', action: 'look', reasonCode: 'user-returned',
            priority: 'event-suggestion', durationMs: 1000, interruptible: true,
            createdAt: Date.now(), expiresAt: Date.now() + 10000,
            sourceEventType: 'user:returned' };
          const relaxed = Object.assign({}, snapshot, { reducedMotion: false });
          return { blocked: mod.canConsumeBehaviorProposal(proposal, snapshot, Date.now()),
            allowed: mod.canConsumeBehaviorProposal(proposal, relaxed, Date.now()) };
        })()""")
        page.check('s102_reduced_motion_blocks_behavior_consumption',
                   reduced['blocked'] is False and reduced['allowed'] is True,
                   {'reduced': reduced})

        result = page.result()
        json.dump(result, open(RESULT_FILE, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE stage10_2 ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        for c in result['checks']:
            if not c['ok']:
                print('FAIL', c['name'], json.dumps(c['detail'], ensure_ascii=False)[:2200])
        print('ERRS', page.errs[:8], 'EXCS', page.excs[:8])
        return result['ok'] and not result['console_errors'] and not result['exceptions']
    finally:
        await page.close()


if __name__ == '__main__':
    sys.dont_write_bytecode = True
    sys.exit(0 if asyncio.run(main()) else 1)
