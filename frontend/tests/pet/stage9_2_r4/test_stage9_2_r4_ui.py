import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9533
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
    if (!localStorage.getItem('wb-pet-feature-flags')) localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,uiWorldGeometry:true,uiWorldMove:true}}));
    if (!localStorage.getItem('wb-pet-position')) localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:560, y:320}));
    if (!window.__r4RealNow) window.__r4RealNow = Date.now.bind(Date);
  } catch (e) {}
  Math.random = () => 0.5;
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  window.__r4Probe = {
    refreshCalls: [], outcomes: [], worldStarts: [], pendingSeen: false, pendingSeenAt: null,
    worldActiveSeen: false, floorSeen: false, lastStartAt: null,
    countAfterGate: false, rafAfterGate: 0, timerAfterGate: 0, rafWhilePending: 0,
  };
  const origSetTimeout = window.setTimeout.bind(window);
  window.setTimeout = function(fn, delay, ...args) {
    if (window.__r4Probe && window.__r4Probe.countAfterGate) window.__r4Probe.timerAfterGate += 1;
    return origSetTimeout(fn, delay, ...args);
  };
  const origRaf = window.requestAnimationFrame.bind(window);
  window.requestAnimationFrame = function(fn) {
    if (window.__r4Probe && window.__r4Probe.countAfterGate) window.__r4Probe.rafAfterGate += 1;
    try {
      if (window.__r4Probe && window.__petWorldMove && window.__petWorldMove.getState().hasPendingRefresh) {
        window.__r4Probe.rafWhilePending += 1;
      }
    } catch (e) {}
    return origRaf(fn);
  };
  const origInterval = window.setInterval.bind(window);
  window.__r4InstallObserverProbe = async () => {
    let host = null;
    try {
      const hostMod = await import('/src/living-pet/runtime/PetRuntimeHost.ts');
      host = hostMod.getPetRuntimeHost();
    } catch (e) { return false; }
    const w = host && host.world;
    if (!w) return false;
    if (!w.__r4Probed) {
      w.__r4Probed = true;
      const origRefresh = w.requestRefresh.bind(w);
      w.requestRefresh = function() {
        const ticket = origRefresh();
        const p = window.__r4Probe;
        p.refreshCalls.push({ at: Date.now(), accepted: ticket.accepted, coalesced: ticket.coalesced, reason: ticket.reason, requestId: ticket.requestId });
        if (ticket.accepted) {
          ticket.completion.then(
            (o) => { p.outcomes.push(Object.assign({ at: Date.now() }, o)); },
            (e) => { p.outcomes.push({ at: Date.now(), status: 'promise-rejected', error: String(e) }); }
          );
          if (typeof window.__r4OnRefreshTicket === 'function') {
            try { window.__r4OnRefreshTicket(ticket); } catch (e) {}
          }
        }
        return ticket;
      };
    }
    if (!window.__r4Monitor) {
      window.__r4Monitor = origInterval(() => {
        const s = window.__petWorldMove ? window.__petWorldMove.getState() : null;
        if (!s) return;
        const p = window.__r4Probe;
        if (s.hasPendingRefresh && !p.pendingSeen) { p.pendingSeen = true; p.pendingSeenAt = Date.now(); }
        if (s.targetOwner === 'world' && s.hasActiveWorldMove) p.worldActiveSeen = true;
        if (s.targetOwner === 'floor') p.floorSeen = true;
        if (s.lastEvent && s.lastEvent.type === 'start' && s.lastEvent.at !== p.lastStartAt) {
          p.lastStartAt = s.lastEvent.at;
          p.worldStarts.push({ at: s.lastEvent.at, target: s.target || null, owner: s.targetOwner });
        }
      }, 25);
    }
    return true;
  };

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

  if (window.fetch && !window.fetch.__pet9r4Mocked) {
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
    mocked.__pet9r4Mocked = true;
    window.fetch = mocked;
  }
})();
"""

READY_EXPR = """(async()=>{
  const h = window.__petRuntime;
  if (!h) return null;
  const a = h.getAdapter();
  const sn = h.getWorldSnapshot();
  const pet = document.querySelector('.pet');
  if (!(h.getState() === 'running' && a && a.mounted && pet && pet.getAttribute('data-ready') === 'true')) return null;
  if (!window.__r4InstallObserverProbe) return null;
  const probeOk = await window.__r4InstallObserverProbe();
  if (!probeOk) return null;
  return {
    flags: h.getFeatureFlags(),
    world: h.getWorld(),
    snapshot: sn ? { revision: sn.revision, pageEpoch: sn.pageEpoch, capturedAt: sn.capturedAt } : null,
    petWorld: window.__petWorldMove ? window.__petWorldMove.getState() : null,
    pet: (() => { const r = pet.getBoundingClientRect(); return { x: +r.x.toFixed(2), y: +r.y.toFixed(2), state: pet.getAttribute('data-state') }; })(),
  };
})()"""

SET_FLAGS_EXPR = """(()=>{
  try {
    localStorage.setItem('workbench_auth_token','test-token');
    localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    localStorage.setItem('workbench-current-org','1');
    localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
    localStorage.setItem('wb-pet-feature-flags', JSON.stringify(%s));
    localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:560, y:320}));
    return true;
  } catch (e) { return String(e); }
})()"""


async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=60 * 1024 * 1024) as ws:
        m_seq = 0
        checks = []
        errs = []
        excs = []

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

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
                return {'__exception__': r['exceptionDetails'].get('text'), 'detail': str(r['exceptionDetails'])[:500]}
            return r.get('result', {}).get('value')

        async def wait_expr(expr, timeout=10.0, interval=0.1):
            deadline = asyncio.get_event_loop().time() + timeout
            last = None
            while asyncio.get_event_loop().time() < deadline:
                last = await ev(expr)
                if last:
                    return last
                await asyncio.sleep(interval)
            return last

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})

        default_flags = json.dumps({'version': 1, 'flags': {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'uiWorldGeometry': True, 'uiWorldMove': True}})
        floor_flags = json.dumps({'version': 1, 'flags': {'activity': False, 'businessEvents': False, 'behaviorPolicy': False, 'uiWorldGeometry': False, 'uiWorldMove': False}})
        has_origin = False

        async def reload_ready(flags=default_flags, timeout=15.0):
            nonlocal has_origin
            if has_origin:
                await ev(SET_FLAGS_EXPR % flags)
            await cmd('Page.navigate', {'url': BASE + '/'})
            has_origin = True
            ready = await wait_expr(READY_EXPR, timeout=timeout, interval=0.1)
            await asyncio.sleep(0.18)
            # 安装/刷新监视并确保初始 RO/IO 合并刷新已稳定
            ready = await ev(READY_EXPR)
            await asyncio.sleep(0.16)
            ready = await ev(READY_EXPR)
            return ready

        async def stale_time_shift():
            return await ev("(()=>{ if (!window.__r4RealNow) window.__r4RealNow = Date.now.bind(Date); Date.now = () => window.__r4RealNow() + 7000; return Date.now(); })()")

        # =====================================================================
        # 1) 静态真实等待 >5s：快照自然过期 -> 下一次 walk 决策按需刷新 -> World 恢复
        #    （同时覆盖 #1/#2/#5/#14 静态回归、S4 不重复刷新）
        # =====================================================================
        ready = await reload_ready()
        initial = await ev("(()=>{ const h=window.__petRuntime; const sn=h.getWorldSnapshot(); return { ready:!!sn, snap: sn?{rev:sn.revision,cap:sn.capturedAt,pageEpoch:sn.pageEpoch}:null, flags:h.getFeatureFlags(), pw:window.__petWorldMove.getState() }; })()")
        await ev("(()=>{ window.__r4Probe.worldActiveSeen = false; return true; })()")
        fresh_world = await wait_expr("(()=>{ const p=window.__r4Probe; return p && p.worldActiveSeen === true ? window.__petWorldMove.getState() : null; })()", timeout=4.0, interval=0.05)
        probe_after_fresh = await ev("window.__r4Probe")
        check('ui_r4_02_fresh_snapshot_no_refresh',
            ready is not None and initial.get('snap') is not None
            and fresh_world is not None and fresh_world.get('targetOwner') == 'world'
            and probe_after_fresh.get('refreshCalls') == []
            and (probe_after_fresh.get('outcomes') or []) == [],
            {'initial': initial, 'freshWorld': fresh_world, 'probe': probe_after_fresh})

        snap_before = initial.get('snap') or {}
        t0 = asyncio.get_event_loop().time()
        first_outcome = await wait_expr("(()=>{ const p=window.__r4Probe; return p && p.outcomes && p.outcomes.length > 0 ? p.outcomes[0] : null; })()", timeout=9.5, interval=0.08)
        waited = asyncio.get_event_loop().time() - t0
        after_outcome = await ev("(()=>{ const h=window.__petRuntime; const sn=h.getWorldSnapshot(); const p=window.__r4Probe; return { snap: sn?{rev:sn.revision,cap:sn.capturedAt,pageEpoch:sn.pageEpoch,age:Date.now()-sn.capturedAt}:null, probe:p, pw:window.__petWorldMove.getState() }; })()")
        await asyncio.sleep(0.75)
        after_settle = await ev("(()=>{ const h=window.__petRuntime; const sn=h.getWorldSnapshot(); const p=window.__r4Probe; return { snap: sn?{rev:sn.revision,cap:sn.capturedAt,pageEpoch:sn.pageEpoch,age:Date.now()-sn.capturedAt}:null, probe:p, pw:window.__petWorldMove.getState() }; })()")
        snap_after = after_settle.get('snap') or {}
        starts_after_outcome = [s for s in (after_settle.get('probe', {}).get('worldStarts') or []) if first_outcome and s.get('at', 0) >= first_outcome.get('at', 0) - 5]
        stale_age = (first_outcome.get('at', 0) - snap_before.get('cap', 0)) if first_outcome else 0
        check('ui_r4_01_static_stale_refresh_recovers_world',
            ready is not None and first_outcome is not None
            and first_outcome.get('status') == 'refreshed'
            and stale_age >= 5000
            and snap_before.get('cap') is not None and snap_after.get('cap') is not None
            and snap_after.get('cap') > snap_before.get('cap')
            and snap_after.get('rev', 0) > snap_before.get('rev', 0)
            and snap_after.get('age', 99999) < 5000
            and (after_settle.get('probe', {}).get('pendingSeen') is True)
            and len(starts_after_outcome) >= 1
            and len(after_settle.get('probe', {}).get('refreshCalls') or []) >= 1
            and len(after_settle.get('probe', {}).get('refreshCalls') or []) <= 3,
            {'waited': round(waited, 2), 'staleAge': stale_age, 'before': snap_before, 'firstOutcome': first_outcome, 'after': snap_after, 'startsAfterOutcome': starts_after_outcome, 'refreshCalls': after_settle.get('probe', {}).get('refreshCalls'), 'pw': after_settle.get('pw')})

        calls_at_settle = len((after_settle.get('probe', {}).get('refreshCalls') or []))
        await asyncio.sleep(0.55)
        no_storm = await ev("(()=>{ const p=window.__r4Probe; const pw=window.__petWorldMove?window.__petWorldMove.getState():null; return { calls:p.refreshCalls.length, outcomes:p.outcomes.length, pw, snapAge:(()=>{const s=window.__petRuntime.getWorldSnapshot(); return s?Date.now()-s.capturedAt:null})() }; })()")
        starts_near_outcome = len(starts_after_outcome)
        check('ui_r4_05_single_resume_no_refresh_storm',
            first_outcome is not None and first_outcome.get('status') == 'refreshed'
            and no_storm.get('calls') == calls_at_settle
            and no_storm.get('pw', {}).get('hasPendingRefresh') is False
            and starts_near_outcome <= 1
            and (after_settle.get('probe', {}).get('pendingSeen') is True)
            and (after_settle.get('probe', {}).get('rafWhilePending') or 0) >= 1
            and no_storm.get('snapAge') is not None and no_storm.get('snapAge') < 5000,
            {'callsAtSettle': calls_at_settle, 'noStorm': no_storm, 'startsNearOutcome': starts_near_outcome, 'rafWhilePending': after_settle.get('probe', {}).get('rafWhilePending'), 'firstOutcome': first_outcome})
        check('ui_s4_completion_no_recursive_refresh',
            first_outcome is not None and first_outcome.get('status') == 'refreshed'
            and probe_after_fresh.get('refreshCalls') == []
            and no_storm.get('calls') == calls_at_settle
            and no_storm.get('pw', {}).get('hasActiveWorldMove') in (True, False),
            {'firstOutcome': first_outcome, 'freshCalls': probe_after_fresh.get('refreshCalls'), 'noStorm': no_storm})

        # #14 高频 layout 变化不形成按需刷新风暴（快照 fresh 时按需请求不产生）
        rev_before_hf = await ev("window.__petRuntime.getWorld().revision")
        calls_before_hf = await ev("window.__r4Probe.refreshCalls.length")
        await ev("(()=>{ for (let i=0;i<50;i++) window.dispatchEvent(new Event('resize')); return true; })()")
        await asyncio.sleep(0.35)
        hf = await ev("(()=>{ const h=window.__petRuntime; const p=window.__r4Probe; return { rev:h.getWorld().revision, calls:p.refreshCalls.length, pending:window.__petWorldMove.getState().hasPendingRefresh, snap:h.getWorldSnapshot()?{rev:h.getWorldSnapshot().revision,age:Date.now()-h.getWorldSnapshot().capturedAt}:null }; })()")
        check('ui_r4_14_high_frequency_layout_events_no_refresh_storm',
            hf.get('calls') == calls_before_hf
            and hf.get('pending') is False
            and hf.get('rev') is not None and rev_before_hf is not None
            and (hf.get('rev') - rev_before_hf) <= 3,
            {'before': {'rev': rev_before_hf, 'calls': calls_before_hf}, 'after': hf})

        # =====================================================================
        # 2) S3 + #6：页面隐藏门禁（pending 被微任务中同步取消、停止 loop、旧完成 no-op）
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(() => {
              const setHidden = (v) => {
                Object.defineProperty(document, 'hidden', { configurable: true, get: () => v });
                Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => (v ? 'hidden' : 'visible') });
              };
              window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
              window.__r4Probe.countAfterGate = true;
              window.__r4Probe.rafAfterGate = 0;
              window.__r4Probe.timerAfterGate = 0;
              setHidden(true);
              document.dispatchEvent(new Event('visibilitychange'));
              const pw = window.__petWorldMove ? window.__petWorldMove.getState() : null;
              window.__r4Gate.after = pw;
              window.__r4Gate.gateDoneAt = Date.now();
              window.__r4Gate.done = true;
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.45)
        hidden_gate = await ev("""(()=>({
          gate: window.__r4Gate,
          probe: window.__r4Probe,
          pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
          snapshot: window.__petRuntime ? window.__petRuntime.getWorldSnapshot() : 'runtime-gone',
          world: window.__petRuntime ? window.__petRuntime.getWorld() : null,
        }))()""")
        hg_gate = hidden_gate.get('gate') or {}
        hg_probe = hidden_gate.get('probe') or {}
        outcomes_after_hidden = [o for o in (hg_probe.get('outcomes') or []) if o.get('at', 0) >= hg_gate.get('gateDoneAt', 0)]
        starts_after_hidden = [s for s in (hg_probe.get('worldStarts') or []) if s.get('at', 0) >= hg_gate.get('gateDoneAt', 0)]
        check('ui_r4_06_hidden_gate_clears_pending_and_no_refresh_resume',
            ready is not None and gate_done is True
            and hg_gate.get('after') is not None
            and hg_gate.get('after', {}).get('hasPendingRefresh') is False
            and hg_gate.get('after', {}).get('targetOwner') == 'none'
            and hg_gate.get('after', {}).get('hasActiveWorldMove') is False
            and hidden_gate.get('snapshot') is None
            and hidden_gate.get('world', {}).get('active') is False
            and hidden_gate.get('world', {}).get('hidden') is True
            and hidden_gate.get('world', {}).get('visibilityListenerActive') is True
            and len(hg_probe.get('refreshCalls') or []) == hg_gate.get('callsAtGate')
            and not any(o.get('status') == 'refreshed' for o in outcomes_after_hidden)
            and len(starts_after_hidden) == 0,
            {'ready': bool(ready), 'gateDone': gate_done, 'gate': hg_gate, 'outcomesAfter': outcomes_after_hidden, 'startsAfter': starts_after_hidden, 'world': hidden_gate.get('world')})
        check('ui_s3_hidden_gate_no_loop_timer_restart',
            gate_done is True and hg_probe.get('rafAfterGate') == 0 and hg_probe.get('timerAfterGate') == 0,
            {'rafAfterGate': hg_probe.get('rafAfterGate'), 'timerAfterGate': hg_probe.get('timerAfterGate'), 'hg_gate': hg_gate})

        # =====================================================================
        # 3) S3 + #7：settings.enabled=false（通过真实 UI 右键关闭宠物触发）
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(async () => {
              const pet = document.querySelector('.pet');
              if (!pet) { window.__r4Gate.error = 'no-pet'; window.__r4Gate.done = true; return; }
              const r = pet.getBoundingClientRect();
              pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 80, clientY: r.y + 80 }));
              await new Promise((res) => setTimeout(res, 25));
              const btn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '关闭宠物');
              if (!btn) { window.__r4Gate.error = 'no-close-button'; window.__r4Gate.done = true; return; }
              window.__r4Probe.countAfterGate = true;
              window.__r4Probe.rafAfterGate = 0;
              window.__r4Probe.timerAfterGate = 0;
              btn.click();
              await Promise.resolve();
              window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
              window.__r4Gate.after = window.__petWorldMove ? window.__petWorldMove.getState() : null;
              window.__r4Gate.gateDoneAt = Date.now();
              window.__r4Gate.done = true;
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.4)
        close_gate = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            gate: window.__r4Gate, probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            world: h ? h.getWorld() : null,
            snapshot: h ? h.getWorldSnapshot() : 'runtime-gone',
            settings: localStorage.getItem('wb-pet-settings'),
          };
        })()""")
        cg_gate = close_gate.get('gate') or {}
        cg_probe = close_gate.get('probe') or {}
        outcomes_after_close = [o for o in (cg_probe.get('outcomes') or []) if o.get('at', 0) >= cg_gate.get('gateDoneAt', 0)]
        starts_after_close = [s for s in (cg_probe.get('worldStarts') or []) if s.get('at', 0) >= cg_gate.get('gateDoneAt', 0)]
        check('ui_r4_07_pet_close_gate_clears_pending_no_refresh',
            ready is not None and gate_done is True and cg_gate.get('error') is None
            and cg_gate.get('after') is not None
            and cg_gate.get('after', {}).get('hasPendingRefresh') is False
            and cg_gate.get('after', {}).get('targetOwner') == 'none'
            and cg_gate.get('after', {}).get('hasActiveWorldMove') is False
            and close_gate.get('world', {}).get('active') is False
            and close_gate.get('world', {}).get('eventSubscriptions') == 0
            and close_gate.get('snapshot') is None
            and '"enabled":false' in (close_gate.get('settings') or '')
            and len(cg_probe.get('refreshCalls') or []) == cg_gate.get('callsAtGate')
            and not any(o.get('status') == 'refreshed' for o in outcomes_after_close)
            and len(starts_after_close) == 0,
            {'ready': bool(ready), 'gate': cg_gate, 'world': close_gate.get('world'), 'snapshot': close_gate.get('snapshot'), 'settings': close_gate.get('settings'), 'outcomesAfter': outcomes_after_close, 'startsAfter': starts_after_close})
        check('ui_s3_pet_close_gate_no_loop_timer_restart',
            gate_done is True and cg_probe.get('rafAfterGate') == 0 and cg_probe.get('timerAfterGate') == 0,
            {'rafAfterGate': cg_probe.get('rafAfterGate'), 'timerAfterGate': cg_probe.get('timerAfterGate'), 'gate': cg_gate})

        # =====================================================================
        # 4) S3：hostVisible=false（真实 auth.clearAuth 触发 hostVisible watcher）
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(async () => {
              try {
                const auth = await import('/src/stores/auth.ts');
                auth.clearAuth();
                await new Promise((res) => setTimeout(res, 35));
                window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
                window.__r4Probe.countAfterGate = true;
                window.__r4Probe.rafAfterGate = 0;
                window.__r4Probe.timerAfterGate = 0;
                window.__r4Gate.after = window.__petWorldMove ? window.__petWorldMove.getState() : null;
                window.__r4Gate.gateDoneAt = Date.now();
                window.__r4Gate.done = true;
              } catch (e) {
                window.__r4Gate.error = String(e);
                window.__r4Gate.done = true;
              }
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.4)
        host_gate = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            gate: window.__r4Gate, probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            world: h ? h.getWorld() : null,
            snapshot: h ? h.getWorldSnapshot() : 'runtime-gone',
            hostVisible: document.querySelector('.pet') ? true : false,
          };
        })()""")
        hg2_gate = host_gate.get('gate') or {}
        hg2_probe = host_gate.get('probe') or {}
        outcomes_after_host = [o for o in (hg2_probe.get('outcomes') or []) if o.get('at', 0) >= hg2_gate.get('gateDoneAt', 0)]
        starts_after_host = [s for s in (hg2_probe.get('worldStarts') or []) if s.get('at', 0) >= hg2_gate.get('gateDoneAt', 0)]
        check('ui_s3_host_visible_false_clears_pending_and_stops_loop',
            ready is not None and gate_done is True and hg2_gate.get('error') is None
            and hg2_gate.get('after') is not None
            and hg2_gate.get('after', {}).get('hasPendingRefresh') is False
            and hg2_gate.get('after', {}).get('targetOwner') == 'none'
            and hg2_gate.get('after', {}).get('hasActiveWorldMove') is False
            and hg2_probe.get('rafAfterGate') == 0 and hg2_probe.get('timerAfterGate') == 0
            and len(hg2_probe.get('refreshCalls') or []) == hg2_gate.get('callsAtGate')
            and len(starts_after_host) == 0,
            {'ready': bool(ready), 'gate': hg2_gate, 'rafAfterGate': hg2_probe.get('rafAfterGate'), 'timerAfterGate': hg2_probe.get('timerAfterGate'), 'outcomesAfter': outcomes_after_host, 'startsAfter': starts_after_host})

        # =====================================================================
        # 5) S3：onUnmounted（App.unmount 卸载 PetLayer/Runtime）
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(() => {
              const hook = window.__petWorldMove;
              window.__r4Gate.getOldState = hook ? hook.getState : null;
              window.__r4Gate.before = hook ? hook.getState() : null;
              window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
              window.__r4Probe.countAfterGate = true;
              window.__r4Probe.rafAfterGate = 0;
              window.__r4Probe.timerAfterGate = 0;
              try {
                const app = document.querySelector('#app').__vue_app__;
                app.unmount();
              } catch (e) {
                window.__r4Gate.error = String(e);
              }
              window.__r4Gate.oldStateAfter = typeof window.__r4Gate.getOldState === 'function' ? window.__r4Gate.getOldState() : null;
              window.__r4Gate.hooksDeleted = window.__petWorldMove === undefined && window.__petRuntime === undefined;
              window.__r4Gate.gateDoneAt = Date.now();
              window.__r4Gate.done = true;
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.45)
        unmount_gate = await ev("""(()=>({
          gate: window.__r4Gate,
          probe: window.__r4Probe,
          hooksDeleted: window.__petWorldMove === undefined && window.__petRuntime === undefined,
          unhandled: window.__unhandled || [],
        }))()""")
        ug_gate = unmount_gate.get('gate') or {}
        ug_probe = unmount_gate.get('probe') or {}
        starts_after_unmount = [s for s in (ug_probe.get('worldStarts') or []) if s.get('at', 0) >= ug_gate.get('gateDoneAt', 0)]
        outcomes_after_unmount = [o for o in (ug_probe.get('outcomes') or []) if o.get('at', 0) >= ug_gate.get('gateDoneAt', 0)]
        old_state_after = ug_gate.get('oldStateAfter') or {}
        check('ui_s3_unmount_clears_pending_and_stops_loop',
            ready is not None and gate_done is True and ug_gate.get('error') is None
            and ug_gate.get('hooksDeleted') is True
            and unmount_gate.get('hooksDeleted') is True
            and old_state_after.get('hasPendingRefresh') is False
            and old_state_after.get('targetOwner') == 'none'
            and old_state_after.get('hasActiveWorldMove') is False
            and old_state_after.get('state') not in ('walk', 'run')
            and ug_probe.get('rafAfterGate') == 0 and ug_probe.get('timerAfterGate') == 0
            and len(ug_probe.get('refreshCalls') or []) == ug_gate.get('callsAtGate')
            and not any(o.get('status') == 'refreshed' for o in outcomes_after_unmount)
            and len(starts_after_unmount) == 0
            and len(unmount_gate.get('unhandled') or []) == 0,
            {'ready': bool(ready), 'gate': {k: v for k, v in ug_gate.items() if k != 'getOldState'}, 'rafAfterGate': ug_probe.get('rafAfterGate'), 'timerAfterGate': ug_probe.get('timerAfterGate'), 'startsAfter': starts_after_unmount, 'unhandled': unmount_gate.get('unhandled')})

        # =====================================================================
        # 6) #13 + S6：拖动/pointerdown 抢占（hadWorld=false 的 cancelWorldMove 早退前也必须清 pending）
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(() => {
              const pet = document.querySelector('.pet');
              if (!pet) { window.__r4Gate.error = 'no-pet'; window.__r4Gate.done = true; return; }
              const r = pet.getBoundingClientRect();
              const before = window.__petWorldMove.getState();
              window.__r4Gate.before = before;
              window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
              pet.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true, button: 0, pointerId: 7, clientX: r.x + 80, clientY: r.y + 80 }));
              window.__r4Gate.after = window.__petWorldMove.getState();
              window.__r4Gate.gateDoneAt = Date.now();
              window.__r4Gate.done = true;
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.4)
        drag_gate = await ev("""(()=>({ gate: window.__r4Gate, probe: window.__r4Probe, pw: window.__petWorldMove ? window.__petWorldMove.getState() : null, worldSnapshot: window.__petRuntime ? window.__petRuntime.getWorldSnapshot() : null }))()""")
        dg_gate = drag_gate.get('gate') or {}
        dg_probe = drag_gate.get('probe') or {}
        outcomes_after_drag = [o for o in (dg_probe.get('outcomes') or []) if o.get('at', 0) >= dg_gate.get('gateDoneAt', 0)]
        starts_after_drag = [s for s in (dg_probe.get('worldStarts') or []) if s.get('at', 0) >= dg_gate.get('gateDoneAt', 0)]
        check('ui_r4_13_drag_clears_pending_no_refresh',
            ready is not None and gate_done is True and dg_gate.get('error') is None
            and dg_gate.get('after') is not None
            and dg_gate.get('after', {}).get('hasPendingRefresh') is False
            and dg_gate.get('after', {}).get('targetOwner') == 'none'
            and dg_gate.get('after', {}).get('hasActiveWorldMove') is False
            and len(dg_probe.get('refreshCalls') or []) == dg_gate.get('callsAtGate')
            and len(starts_after_drag) == 0,
            {'ready': bool(ready), 'gate': {k: v for k, v in dg_gate.items() if k != 'getOldState'}, 'outcomesAfter': outcomes_after_drag, 'startsAfter': starts_after_drag})
        check('ui_s6_cancel_world_move_invalidates_pending_before_early_return',
            gate_done is True and dg_gate.get('before', {}).get('targetOwner') == 'none'
            and dg_gate.get('before', {}).get('hasActiveWorldMove') is False
            and dg_gate.get('before', {}).get('hasPendingRefresh') is True
            and dg_gate.get('after', {}).get('hasPendingRefresh') is False
            and dg_gate.get('after', {}).get('targetOwner') == 'none',
            {'before': dg_gate.get('before'), 'after': dg_gate.get('after')})

        # =====================================================================
        # 7) #8 geometry 关闭：同步清 pending，Observer teardown，不复活移动
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(async () => {
              try {
                const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
                const c = mod.createUIWorldFeatureConsentConsumer();
                c.setGeometryEnabled(false);
                c.dispose();
                await new Promise((res) => setTimeout(res, 20));
                window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
                window.__r4Gate.after = window.__petWorldMove ? window.__petWorldMove.getState() : null;
                window.__r4Gate.gateDoneAt = Date.now();
                window.__r4Gate.done = true;
              } catch (e) {
                window.__r4Gate.error = String(e);
                window.__r4Gate.done = true;
              }
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.35)
        geo_gate = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            gate: window.__r4Gate, probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            flags: h ? h.getFeatureFlags() : null,
            world: h ? h.getWorld() : null,
            snapshot: h ? h.getWorldSnapshot() : 'runtime-gone',
            storedFlags: localStorage.getItem('wb-pet-feature-flags'),
          };
        })()""")
        gg_gate = geo_gate.get('gate') or {}
        gg_probe = geo_gate.get('probe') or {}
        outcomes_after_geo = [o for o in (gg_probe.get('outcomes') or []) if o.get('at', 0) >= gg_gate.get('gateDoneAt', 0)]
        starts_after_geo = [s for s in (gg_probe.get('worldStarts') or []) if s.get('at', 0) >= gg_gate.get('gateDoneAt', 0)]
        check('ui_r4_08_geometry_off_clears_pending_and_observer',
            ready is not None and gate_done is True and gg_gate.get('error') is None
            and gg_gate.get('after') is not None
            and gg_gate.get('after', {}).get('hasPendingRefresh') is False
            and gg_gate.get('after', {}).get('targetOwner') == 'none'
            and gg_gate.get('after', {}).get('hasActiveWorldMove') is False
            and geo_gate.get('flags', {}).get('uiWorldGeometry') is False
            and geo_gate.get('flags', {}).get('uiWorldMove') is True
            and geo_gate.get('world', {}).get('active') is False
            and geo_gate.get('world', {}).get('eventSubscriptions') == 0
            and geo_gate.get('snapshot') is None
            and len(gg_probe.get('refreshCalls') or []) == gg_gate.get('callsAtGate')
            and not any(o.get('status') == 'refreshed' for o in outcomes_after_geo)
            and len(starts_after_geo) == 0,
            {'ready': bool(ready), 'gate': gg_gate, 'flags': geo_gate.get('flags'), 'world': geo_gate.get('world'), 'snapshot': geo_gate.get('snapshot'), 'outcomesAfter': outcomes_after_geo, 'startsAfter': starts_after_geo})

        # =====================================================================
        # 8) #9 move 关闭：不产生 World 建议，geometry 独立保持，floor 正常
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(async () => {
              try {
                const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
                const c = mod.createUIWorldFeatureConsentConsumer();
                c.setMoveEnabled(false);
                c.dispose();
                await new Promise((res) => setTimeout(res, 25));
                window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
                window.__r4Gate.after = window.__petWorldMove ? window.__petWorldMove.getState() : null;
                window.__r4Gate.gateDoneAt = Date.now();
                window.__r4Gate.done = true;
              } catch (e) {
                window.__r4Gate.error = String(e);
                window.__r4Gate.done = true;
              }
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=5.0, interval=0.05)
        await asyncio.sleep(0.7)
        move_gate = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            gate: window.__r4Gate, probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            flags: h ? h.getFeatureFlags() : null,
            world: h ? h.getWorld() : null,
            snapshot: h ? h.getWorldSnapshot() : 'runtime-gone',
          };
        })()""")
        mg_gate = move_gate.get('gate') or {}
        mg_probe = move_gate.get('probe') or {}
        outcomes_after_move = [o for o in (mg_probe.get('outcomes') or []) if o.get('at', 0) >= mg_gate.get('gateDoneAt', 0)]
        starts_after_move = [s for s in (mg_probe.get('worldStarts') or []) if s.get('at', 0) >= mg_gate.get('gateDoneAt', 0)]
        check('ui_r4_09_move_off_no_world_suggestion',
            ready is not None and gate_done is True and mg_gate.get('error') is None
            and mg_gate.get('after') is not None
            and mg_gate.get('after', {}).get('hasPendingRefresh') is False
            and mg_gate.get('after', {}).get('moveEnabled') is False
            and mg_gate.get('after', {}).get('geometryEnabled') is True
            and move_gate.get('flags', {}).get('uiWorldGeometry') is True
            and move_gate.get('flags', {}).get('uiWorldMove') is False
            and len(mg_probe.get('refreshCalls') or []) == mg_gate.get('callsAtGate')
            and len(starts_after_move) == 0
            and (move_gate.get('snapshot') is None or move_gate.get('snapshot', {}).get('revision', 0) >= 1),
            {'ready': bool(ready), 'gate': mg_gate, 'flags': move_gate.get('flags'), 'snapshot': move_gate.get('snapshot'), 'outcomesAfter': outcomes_after_move, 'startsAfter': starts_after_move})

        # =====================================================================
        # 9) #10 / S5 UI：路由切换后旧请求不能复活旧目标
        # =====================================================================
        ready = await reload_ready()
        await stale_time_shift()
        await ev("""(()=>{
          window.__r4Gate = { done: false };
          window.__r4OnRefreshTicket = (ticket) => {
            window.__r4Gate.ticketRequestId = ticket.requestId;
            Promise.resolve().then(async () => {
              try {
                window.__r4Gate.before = window.__petWorldMove ? window.__petWorldMove.getState() : null;
                window.__r4Gate.beforePageEpoch = window.__petRuntime ? window.__petRuntime.getWorldSnapshot()?.pageEpoch : null;
                const router = (await import('/src/router/index.ts')).default;
                await router.push('/file');
                await new Promise((res) => setTimeout(res, 60));
                window.__r4Gate.callsAtGate = window.__r4Probe.refreshCalls.length;
                window.__r4Gate.after = window.__petWorldMove ? window.__petWorldMove.getState() : null;
                window.__r4Gate.host = window.__petRuntime ? window.__petRuntime.getWorld() : null;
                window.__r4Gate.snapshot = window.__petRuntime ? window.__petRuntime.getWorldSnapshot() : null;
                window.__r4Gate.gateDoneAt = Date.now();
                window.__r4Gate.done = true;
              } catch (e) {
                window.__r4Gate.error = String(e);
                window.__r4Gate.done = true;
              }
            });
          };
          return true;
        })()""")
        gate_done = await wait_expr("(()=>!!(window.__r4Gate && window.__r4Gate.done))()", timeout=6.0, interval=0.05)
        await asyncio.sleep(0.45)
        route_gate = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            gate: window.__r4Gate, probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            path: location.pathname,
            world: h ? h.getWorld() : null,
            snapshot: h ? h.getWorldSnapshot() : null,
          };
        })()""")
        rg_gate = route_gate.get('gate') or {}
        rg_probe = route_gate.get('probe') or {}
        outcomes_after_route = [o for o in (rg_probe.get('outcomes') or []) if o.get('at', 0) >= rg_gate.get('gateDoneAt', 0)]
        starts_after_route = [s for s in (rg_probe.get('worldStarts') or []) if s.get('at', 0) >= rg_gate.get('gateDoneAt', 0)]
        ticket_outcome = next((o for o in (rg_probe.get('outcomes') or []) if o.get('requestId') == rg_gate.get('ticketRequestId')), None)
        before_pe = rg_gate.get('beforePageEpoch') or 0
        snap_pe = (route_gate.get('snapshot') or {}).get('pageEpoch', 0)
        check('ui_r4_10_route_switch_old_request_no_revive',
            ready is not None and gate_done is True and rg_gate.get('error') is None
            and route_gate.get('path') == '/file'
            and rg_gate.get('after') is not None
            and rg_gate.get('after', {}).get('hasPendingRefresh') is False
            and rg_gate.get('after', {}).get('targetOwner') != 'world'
            and (rg_gate.get('after', {}).get('hasActiveWorldMove') is False)
            and len(rg_probe.get('refreshCalls') or []) == rg_gate.get('callsAtGate')
            and ticket_outcome is not None
            and ticket_outcome.get('status') == 'cancelled'
            and ticket_outcome.get('reason') == 'page-change'
            and route_gate.get('snapshot') is not None
            and snap_pe > before_pe
            and snap_pe >= 2
            and len(starts_after_route) == 0,
            {'ready': bool(ready), 'gate': rg_gate, 'path': route_gate.get('path'), 'snapshot': route_gate.get('snapshot'), 'ticketOutcome': ticket_outcome, 'outcomesAfter': outcomes_after_route, 'startsAfter': starts_after_route})

        # =====================================================================
        # 10) #12 reducedMotion：开启后不刷新、不产生 World 目标
        # =====================================================================
        ready = await reload_ready()
        await ev("(()=>{ window.__setReducedMotion(true); return true; })()")
        await asyncio.sleep(0.15)
        await stale_time_shift()
        await asyncio.sleep(2.4)
        rm = await ev("""(()=>{
          const h = window.__petRuntime;
          return {
            probe: window.__r4Probe,
            pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
            reducedMotion: window.__petReduceMotion.matches,
            flags: h ? h.getFeatureFlags() : null,
          };
        })()""")
        check('ui_r4_12_reduced_motion_no_refresh',
            ready is not None and rm.get('reducedMotion') is True
            and rm.get('pw', {}).get('reducedMotion') is True
            and rm.get('probe', {}).get('refreshCalls') == []
            and rm.get('probe', {}).get('outcomes') == []
            and rm.get('probe', {}).get('pendingSeen') is False
            and rm.get('pw', {}).get('targetOwner') == 'none'
            and rm.get('pw', {}).get('hasActiveWorldMove') is False
            and rm.get('probe', {}).get('worldStarts') == [],
            {'probe': rm.get('probe'), 'pw': rm.get('pw'), 'reducedMotion': rm.get('reducedMotion')})

        # =====================================================================
        # 11) #15 原有 floor 漫游不受影响（双开关关闭，几何快照关闭；floor 目标仍启动并移动）
        # =====================================================================
        ready = await reload_ready(flags=floor_flags)
        await ev("(()=>{ window.__r4Probe.worldStarts = []; window.__r4Probe.floorSeen = false; return true; })()")
        floor_wait = await wait_expr("(()=>{ const p=window.__r4Probe; const pw=window.__petWorldMove?window.__petWorldMove.getState():null; if(!pw) return null; if(pw.targetOwner==='floor' || p.floorSeen) return { pw, snap: window.__petRuntime.getWorldSnapshot(), flags: window.__petRuntime.getFeatureFlags(), probe: p }; return null; })()", timeout=5.0, interval=0.08)
        floor_pos1 = await ev("(()=>{ const p=document.querySelector('.pet'); const r=p.getBoundingClientRect(); return {x:+r.x.toFixed(2), y:+r.y.toFixed(2), state:p.getAttribute('data-state')}; })()")
        await asyncio.sleep(0.55)
        floor_pos2 = await ev("(()=>{ const h=window.__petRuntime; const p=document.querySelector('.pet'); const r=p.getBoundingClientRect(); const pw=window.__petWorldMove.getState(); return {x:+r.x.toFixed(2), y:+r.y.toFixed(2), state:p.getAttribute('data-state'), owner:pw.targetOwner, activeWorld:pw.hasActiveWorldMove, snap:h.getWorldSnapshot(), calls:window.__r4Probe.refreshCalls.length, floor:window.__r4Probe.floorSeen}; })()")
        moved_floor = floor_pos1 and floor_pos2 and (abs(floor_pos2.get('x', 0) - floor_pos1.get('x', 0)) > 0.5 or abs(floor_pos2.get('y', 0) - floor_pos1.get('y', 0)) > 0.5)
        check('ui_r4_15_floor_roaming_unaffected',
            ready is not None and floor_wait is not None
            and floor_wait.get('flags', {}).get('uiWorldGeometry') is False
            and floor_wait.get('flags', {}).get('uiWorldMove') is False
            and floor_wait.get('pw', {}).get('geometryEnabled') is False
            and floor_wait.get('pw', {}).get('moveEnabled') is False
            and floor_pos2.get('owner') == 'floor'
            and floor_pos2.get('activeWorld') is False
            and moved_floor is True
            and floor_pos2.get('calls') == 0,
            {'ready': bool(ready), 'floorWait': floor_wait, 'pos1': floor_pos1, 'pos2': floor_pos2, 'moved': moved_floor})

        # 页面健康检查
        health = await ev("({ unhandled: window.__unhandled || [], url: location.href })")
        check('ui_stage9_2_r4_no_unhandled_or_console_errors',
            len(excs) == 0 and len(errs) == 0 and len((health or {}).get('unhandled') or []) == 0,
            {'errs': errs[:8], 'excs': excs[:8], 'unhandled': (health or {}).get('unhandled')})

        result = {
            'ok': all(c['ok'] for c in checks),
            'total': len(checks),
            'failed': [c['name'] for c in checks if not c['ok']],
            'checks': checks,
            'console_errors': errs[:8],
            'exceptions': excs[:8],
        }
        json.dump(result, open(_RESULT_DIR / 'stage9_2_r4_ui_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        for c in checks:
            if not c['ok']:
                print('FAIL', c['name'], json.dumps(c['detail'], ensure_ascii=False)[:1600])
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
