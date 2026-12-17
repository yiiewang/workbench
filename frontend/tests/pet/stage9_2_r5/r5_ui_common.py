import asyncio, json, os, sys, tempfile, time, urllib.request
from pathlib import Path
import websockets

MOCK = r"""
(() => {
  try {
    if (!localStorage.getItem('workbench_auth_token')) localStorage.setItem('workbench_auth_token','test-token');
    if (!localStorage.getItem('workbench-current-user')) localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    if (!localStorage.getItem('workbench-current-org')) localStorage.setItem('workbench-current-org','1');
    if (!localStorage.getItem('wb-pet-settings')) localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
    if (!localStorage.getItem('wb-pet-feature-flags')) localStorage.setItem('wb-pet-feature-flags', JSON.stringify({version:1, flags:{activity:false,businessEvents:false,behaviorPolicy:false,uiWorldGeometry:true,uiWorldMove:true}}));
    if (!localStorage.getItem('wb-pet-position')) localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:80, y:120}));
  } catch (e) {}
  Math.random = () => 0.5;
  window.__unhandled = [];
  window.addEventListener('unhandledrejection', (e) => { window.__unhandled.push(String(e.reason && (e.reason.stack || e.reason.message) || e.reason)); e.preventDefault(); });
  window.addEventListener('error', (e) => { window.__unhandled.push(String(e.error && (e.error.stack || e.error.message) || e.message)); });
  window.__r5Probe = { rafCount: 0 };
  window.__r5Spy = { active: false, timers: 0, rafs: 0 };
  const origSetTimeout = window.setTimeout.bind(window);
  window.setTimeout = function(fn, delay, ...args) {
    if (window.__r5Spy && window.__r5Spy.active) window.__r5Spy.timers += 1;
    return origSetTimeout(fn, delay, ...args);
  };
  const origRaf = window.requestAnimationFrame.bind(window);
  window.requestAnimationFrame = function(fn) {
    window.__r5Probe.rafCount += 1;
    if (window.__r5Spy && window.__r5Spy.active) window.__r5Spy.rafs += 1;
    return origRaf(fn);
  };
  const origMatchMedia = window.matchMedia ? window.matchMedia.bind(window) : null;
  window.matchMedia = (query) => {
    if (String(query).includes('prefers-reduced-motion')) {
      return {
        media: query,
        get matches() { return false; },
        addEventListener() {},
        removeEventListener() {},
        addListener() {},
        removeListener() {},
      };
    }
    if (origMatchMedia) return origMatchMedia(query);
    return { media: query, matches: false, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {} };
  };
  if (window.fetch && !window.fetch.__r5Mocked) {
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
    mocked.__r5Mocked = true;
    window.fetch = mocked;
  }

  window.__r5AllStats = [];
  window.__r5InstallSpyProvider = async (mode, opts) => {
    opts = opts || {};
    const mod = await import('/src/living-pet/world/UIWorldMoveSuggestion.ts');
    const stats = {
      mode: mode || 'normal',
      requests: [],
      requestIdSeq: typeof opts.startId === 'number' ? opts.startId : 1000,
      takeCalls: 0,
      validateCalls: 0,
      completionThenCalls: 0,
      thenAttachCalls: 0,
      resolveCalls: 0,
      upstreamResolveCalls: 0,
      deferreds: {},
      allowSuggestion: opts.allowSuggestion !== false,
      validateOk: opts.validateOk !== false,
      suggestionTarget: opts.target || { x: 400, y: 250 },
      suggestionExpiresMs: opts.expiresMs || 6000,
      installedAt: Date.now(),
    };
    const makeSuggestion = (request) => {
      const now = Date.now();
      const target = stats.suggestionTarget;
      return {
        schemaVersion: 1,
        kind: 'single-target',
        target: { x: target.x, y: target.y },
        sourcePageEpoch: 1,
        sourceRevision: 1,
        sourceCapturedAt: now - 100,
        createdAt: now - 100,
        expiresAt: now + stats.suggestionExpiresMs,
      };
    };
    const makeDeferred = (requestId) => {
      let resolveFn;
      let rejectFn;
      const raw = new Promise((resolve, reject) => { resolveFn = resolve; rejectFn = reject; });
      const origThen = raw.then.bind(raw);
      raw.then = function(onFulfilled, onRejected) {
        stats.completionThenCalls += 1;
        return origThen(onFulfilled, onRejected);
      };
      const entry = {
        requestId,
        promise: raw,
        resolved: false,
        resolve(outcome) {
          if (entry.resolved) return;
          entry.resolved = true;
          stats.resolveCalls += 1;
          resolveFn(outcome);
        },
        reject(error) { rejectFn(error); },
      };
      stats.deferreds[requestId] = entry;
      return entry;
    };
    const provider = {
      takeSuggestion(request) {
        stats.takeCalls += 1;
        if (!stats.allowSuggestion) return null;
        return makeSuggestion(request);
      },
      validateSuggestion(suggestion, request) {
        stats.validateCalls += 1;
        if (!stats.validateOk) return { ok: false, reason: 'no-provider' };
        return { ok: true, revision: 1, pageEpoch: 1, capturedAt: Date.now(), revalidated: false };
      },
      requestRefreshIfStale(request) {
        const requestId = stats.requestIdSeq;
        stats.requestIdSeq += 1;
        stats.requests.push({ requestId, at: Date.now(), now: request && request.now });
        if (stats.mode === 'duplicate-thenable') {
          const completion = {
            then(onFulfilled, onRejected) {
              stats.thenAttachCalls += 1;
              stats.upstreamResolve = onFulfilled;
              stats.upstreamReject = onRejected;
              return undefined;
            },
          };
          return { status: 'refresh', coalesced: false, requestId, completion };
        }
        const entry = makeDeferred(requestId);
        return { status: 'refresh', coalesced: false, requestId, completion: entry.promise };
      },
    };
    const reg = mod.registerUIWorldMoveSuggestionProvider(provider);
    stats.reg = reg;
    stats.provider = provider;
    window.__r5AllStats.push(stats);
    window.__r5Stats = stats;
    return { ok: reg.ok, statsIndex: window.__r5AllStats.length - 1, startId: stats.requestIdSeq, mode: stats.mode };
  };

  window.__r5Snapshot = () => {
    const current = window.__r5Stats || null;
    const pw = window.__petWorldMove ? window.__petWorldMove.getState() : null;
    const summarize = (s) => ({
      mode: s.mode,
      requestCount: s.requests.length,
      requestIds: s.requests.map((r) => r.requestId),
      lastRequestId: s.requests.length ? s.requests[s.requests.length - 1].requestId : null,
      takeCalls: s.takeCalls,
      validateCalls: s.validateCalls,
      completionThenCalls: s.completionThenCalls,
      thenAttachCalls: s.thenAttachCalls,
      resolveCalls: s.resolveCalls,
      upstreamResolveCalls: s.upstreamResolveCalls,
      upstreamAttached: typeof s.upstreamResolve === 'function',
      deferredResolved: Object.keys(s.deferreds).map((id) => ({ id: Number(id), resolved: s.deferreds[id].resolved })),
    });
    return {
      pw,
      rafCount: window.__r5Probe ? window.__r5Probe.rafCount : null,
      docHidden: document.hidden === true,
      stats: current ? summarize(current) : null,
      allStats: (window.__r5AllStats || []).map(summarize),
    };
  };

  window.__r5Resolve = async (requestId, outcomes) => {
    const list = Array.isArray(outcomes) ? outcomes : [outcomes];
    const all = window.__r5AllStats || [];
    let targetStats = null;
    let targetEntry = null;
    let duplicateStats = null;
    for (let i = all.length - 1; i >= 0; i -= 1) {
      const s = all[i];
      if (s.mode === 'duplicate-thenable' && typeof s.upstreamResolve === 'function') duplicateStats = s;
      if (s.deferreds && s.deferreds[requestId]) { targetStats = s; targetEntry = s.deferreds[requestId]; break; }
    }
    const spy = window.__r5Spy;
    spy.active = true;
    spy.timers = 0;
    spy.rafs = 0;
    const before = window.__r5Snapshot();
    try {
      if (duplicateStats && !targetEntry) {
        for (const outcome of list) {
          duplicateStats.upstreamResolveCalls += 1;
          duplicateStats.upstreamResolve(outcome);
        }
      } else {
        if (!targetEntry) throw new Error('no deferred for requestId ' + requestId);
        targetEntry.resolve(list[0]);
      }
      for (let i = 0; i < 24; i += 1) await Promise.resolve();
      const after = window.__r5Snapshot();
      return { before, after, spy: { timers: spy.timers, rafs: spy.rafs } };
    } finally {
      spy.active = false;
    }
  };
})();
"""

SET_STATE_TEMPLATE = """(()=>{
  try {
    localStorage.setItem('workbench_auth_token','test-token');
    localStorage.setItem('workbench-current-user', JSON.stringify({userId:1,orgId:1,userName:'tester',nickname:'Tester',orgName:'Test Org',role:'admin',isPlatformAdmin:true,email:'tester@example.com'}));
    localStorage.setItem('workbench-current-org','1');
    localStorage.setItem('wb-pet-settings', JSON.stringify({enabled:true, roam:true, muted:true, character:'calico-cat', aiEnabled:false}));
    localStorage.setItem('wb-pet-feature-flags', JSON.stringify(%s));
    localStorage.setItem('wb-pet-position', JSON.stringify({version:1, x:80, y:120}));
    return true;
  } catch (e) { return String(e); }
})()"""

DEFAULT_FLAGS_JSON = json.dumps({'version': 1, 'flags': {
    'activity': False, 'businessEvents': False, 'behaviorPolicy': False,
    'uiWorldGeometry': True, 'uiWorldMove': True,
}})

READY_EXPR = """(async()=>{
  const h = window.__petRuntime;
  if (!h) return null;
  const a = h.getAdapter();
  const sn = h.getWorldSnapshot();
  const pet = document.querySelector('.pet');
  if (!(h.getState() === 'running' && a && a.mounted && sn && pet && pet.getAttribute('data-ready') === 'true')) return null;
  return {
    flags: h.getFeatureFlags(),
    snapshot: { revision: sn.revision, pageEpoch: sn.pageEpoch, capturedAt: sn.capturedAt },
    pw: window.__petWorldMove ? window.__petWorldMove.getState() : null,
    url: location.pathname,
  };
})()"""


class R5Page:
    def __init__(self, default_chrome_port, label):
        self.chrome_port = int(sys.argv[1]) if len(sys.argv) > 1 else default_chrome_port
        self.base = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
        self.label = label
        self.result_dir = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
        self.result_dir.mkdir(parents=True, exist_ok=True)
        self.checks = []
        self.unknowns = []
        self.errs = []
        self.excs = []
        self._seq = 0
        self.ws = None
        self.has_origin = False

    def check(self, name, ok, detail=None):
        self.checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

    async def connect(self):
        pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{self.chrome_port}/json')) if x['type'] == 'page']
        self.ws = await websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=60 * 1024 * 1024)
        await self.cmd('Runtime.enable')
        await self.cmd('Page.enable')
        await self.cmd('Page.addScriptToEvaluateOnNewDocument', {'source': MOCK})

    async def close(self):
        if self.ws is not None:
            try:
                await self.ws.close()
            except Exception:
                pass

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

    async def wait_expr(self, expression, timeout=10.0, interval=0.08):
        deadline = time.time() + timeout
        last = None
        while time.time() < deadline:
            last = await self.ev(expression)
            if last:
                return last
            await asyncio.sleep(interval)
        return last

    async def navigate_ready(self, timeout=18.0, flags_json=DEFAULT_FLAGS_JSON):
        if self.has_origin:
            await self.ev(SET_STATE_TEMPLATE % flags_json)
        await self.cmd('Page.navigate', {'url': self.base + '/'})
        self.has_origin = True
        ready = await self.wait_expr(READY_EXPR, timeout=timeout, interval=0.06)
        return ready

    async def wait_pending(self, timeout=6.0, min_requests=1, request_id=None):
        rid = 'null' if request_id is None else str(request_id)
        expr = f"""(()=>{{
          const s = window.__r5Stats;
          const pw = window.__petWorldMove ? window.__petWorldMove.getState() : null;
          if (!s || !pw || !pw.hasPendingRefresh || s.requests.length < {min_requests}) return null;
          const last = s.requests[s.requests.length - 1];
          if ({rid} !== null && last.requestId !== {rid}) return null;
          if (pw.pendingRefreshRequestId !== last.requestId) return null;
          return {{ requestId: last.requestId, snapshot: window.__r5Snapshot(), pw }};
        }})()"""
        return await self.wait_expr(expr, timeout=timeout, interval=0.05)

    async def open_settings_from_pet(self):
        return await self.ev("""(async()=>{
          const pet = document.querySelector('.pet');
          if (!pet) return { error: 'no-pet' };
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.x + 12, clientY: r.y + 12 }));
          await new Promise((res) => setTimeout(res, 35));
          const btn = Array.from(document.querySelectorAll('.pet-menu button')).find((b) => (b.textContent || '').trim() === '设置');
          if (!btn) return { error: 'no-settings-menu-button' };
          btn.click();
          await new Promise((res) => setTimeout(res, 55));
          return { error: null, open: !!document.querySelector('.pet-settings') };
        })()""")

    async def click_switch(self, label):
        return await self.ev(f"""(async()=>{{
          const sw = document.querySelector('.pet-settings button[role="switch"][aria-label={json.dumps(label)}]');
          if (!sw) return {{ error: 'no-switch' }};
          const before = sw.getAttribute('aria-checked');
          if (sw.disabled) return {{ error: 'disabled', before }};
          sw.click();
          await new Promise((res) => setTimeout(res, 50));
          return {{ error: null, before, after: sw.getAttribute('aria-checked') }};
        }})()""")

    async def close_settings(self):
        return await self.ev("""(async()=>{
          const btn = Array.from(document.querySelectorAll('.pet-settings ~ *, button')).find((b) => (b.textContent || '').trim() === '完成');
          if (btn) btn.click();
          await new Promise((res) => setTimeout(res, 40));
          return !document.querySelector('.pet-settings');
        })()""")

    async def wait_frames(self, count=2):
        return await self.ev(f"""(async()=>{{
          for (let i = 0; i < {count}; i += 1) await new Promise((r) => requestAnimationFrame(r));
          return window.__r5Snapshot();
        }})()""")

    def build_result(self):
        failed = [c['name'] for c in self.checks if not c['ok']]
        return {
            'ok': len(failed) == 0 and len(self.checks) > 0,
            'total': len(self.checks),
            'failed': failed,
            'checks': self.checks,
            'unknowns': self.unknowns,
            'console_errors': self.errs[:8],
            'exceptions': self.excs[:8],
        }

    async def write_result(self, filename):
        result = self.build_result()
        json.dump(result, open(self.result_dir / filename, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE', self.label, 'ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        for c in self.checks:
            if not c['ok']:
                print('FAIL', c['name'], json.dumps(c['detail'], ensure_ascii=False)[:2200])
        print('ERRS', self.errs[:8], 'EXCS', self.excs[:8])
        return result['ok'] and not result['console_errors'] and not result['exceptions']
