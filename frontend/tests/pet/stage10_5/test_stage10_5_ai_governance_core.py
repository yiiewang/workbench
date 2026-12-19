#!/usr/bin/env python3
"""Stage 10.5 AI 建议治理核心契约测试（真实 Vite + 无头 Chrome）。"""

import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9537
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4026'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)
RESULT_FILE = RESULT_DIR / 'stage10_5_ai_governance_core_result.json'


async def evaluate(ws_url):
    async with websockets.connect(ws_url, max_size=60 * 1024 * 1024) as ws:
        seq = 0

        async def ev(expr):
            nonlocal seq
            seq += 1
            message_id = seq
            await ws.send(json.dumps({'id': message_id, 'method': 'Runtime.evaluate',
                'params': {'expression': expr, 'awaitPromise': True, 'returnByValue': True}}))
            while True:
                response = json.loads(await ws.recv())
                if response.get('id') == message_id:
                    result = response.get('result', {})
                    if 'exceptionDetails' in result:
                        raise RuntimeError(result['exceptionDetails'])
                    return result.get('result', {}).get('value')

        async def cmd(method, params=None):
            nonlocal seq
            seq += 1
            message_id = seq
            await ws.send(json.dumps({'id': message_id, 'method': method, 'params': params or {}}))
            while True:
                response = json.loads(await ws.recv())
                if response.get('id') == message_id:
                    return response.get('result', {})

        await cmd('Page.enable')
        await cmd('Page.navigate', {'url': BASE + '/pet2d-lab.html?pet10_5-core-test=1'})
        await asyncio.sleep(1.5)

        checks = []

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

        data = await ev("""(async()=>{
          const controllerMod = await import('/src/pet2d/ai/PetAIController.ts');
          const intentMod = await import('/src/pet2d/ai/PetIntent.ts');
          const execMod = await import('/src/pet2d/ai/PetIntentExecutor.ts');
          const cfg = { regularIntervalMinMs: 0, regularIntervalMaxMs: 0, minRequestIntervalMs: 0,
            interactionDebounceMs: 0, requestTimeoutMs: 10, cacheTtlMs: 1000,
            proactiveCooldownMs: 0, failureBackoffMs: [1], maxResponseChars: 2048,
            maxReasonLength: 120, minDurationMs: 400, maxDurationMs: 10000 };
          const snapshot = { enabled: true, hostVisible: true, documentHidden: false, roam: true,
            reducedMotion: false, menuOpen: false, dragging: false, busy: false, state: 'idle',
            characterId: 'calico-cat', characterLabel: 'Calico Cat', mood: 'calm', idleMs: 0, zone: 'center' };
          const valid = { action:'sit', reason:'governance', priority:'low', duration:1000, interruptible:true };
          const allowed = intentMod.PET_AI_ALLOWED_ACTIONS.join(',');
          const forbidden = intentMod.PET_AI_FORBIDDEN_ACTIONS.join(',');
          const validParse = intentMod.parseAndValidatePetIntent(valid).ok;
          const sleepParse = intentMod.parseAndValidatePetIntent({ ...valid, action:'sleep' });
          const coordParse = intentMod.parseAndValidatePetIntent({ ...valid, x: 10, y: 20 });
          let calls = 0;
          let resolveFn = null;
          const provider = { id:'test', think: () => { calls++; return new Promise(resolve => { resolveFn = resolve; }); } };
          let clock = 1000;
          const realSetTimeout = setTimeout;
          const realClearTimeout = clearTimeout;
          const pendingTimers = new Map();
          let timerSeq = 0;
          const fakeSetTimeout = (fn, ms) => {
            const id = ++timerSeq;
            pendingTimers.set(id, { at: clock + ms, fn });
            return id;
          };
          const fakeClearTimeout = (id) => { pendingTimers.delete(id); };
          const fireDueTimers = () => {
            const due = [...pendingTimers.entries()].filter(([, t]) => t.at <= clock).sort((a, b) => a[1].at - b[1].at);
            for (const [id, timer] of due) {
              if (!pendingTimers.has(id)) continue;
              pendingTimers.delete(id);
              timer.fn();
            }
          };
          globalThis.setTimeout = fakeSetTimeout;
          globalThis.clearTimeout = fakeClearTimeout;
          const c = new controllerMod.PetAIController({ provider, config: cfg, now: () => clock, random: () => 0 });
          c.setEnabled(true);
          const first = c.nextAutonomousIntent(snapshot);
          const second = c.nextAutonomousIntent(snapshot);
          const inFlight = c.getStats().inFlight;
          clock = 1000 + cfg.requestTimeoutMs + 1;
          fireDueTimers();
          await Promise.resolve(); await Promise.resolve();
          const timedOut = c.getStats();
          clock = 1000 + 60_000;
          fireDueTimers();
          c.nextAutonomousIntent(snapshot);
          resolveFn(valid);
          await Promise.resolve(); await Promise.resolve();
          const cached = c.nextAutonomousIntent(snapshot);
          const afterConsume = c.nextAutonomousIntent(snapshot);
          const beforeReject = c.getStats();
          c.notifyIntentRejected(cached, 'host_rejected');
          resolveFn(valid);
          await Promise.resolve(); await Promise.resolve();
          c.nextAutonomousIntent(snapshot);
          await Promise.resolve(); await Promise.resolve();
          const afterReject = c.getStats();
          clock += 10 * 60_000;
          resolveFn(valid);
          await Promise.resolve(); await Promise.resolve();
          const afterCooldown = c.nextAutonomousIntent(snapshot);
          const executor = new execMod.PetIntentExecutor({ canExecutePetIntent: () => false, executePetIntent: () => true });
          const execBlocked = executor.execute(valid);
          const cooldownMs = execMod.getPetIntentRejectionCooldownMs('host_rejected');
          c.dispose();
          globalThis.setTimeout = realSetTimeout;
          globalThis.clearTimeout = realClearTimeout;
          const afterDispose = c.getStats();
          return { allowed, forbidden, validParse,
            sleepReason: sleepParse.ok ? null : sleepParse.reason,
            coordReason: coordParse.ok ? null : coordParse.reason,
            first, second, inFlight, timedOut: { requests: timedOut.stats.requests, timeouts: timedOut.stats.timeouts, inFlight: timedOut.inFlight },
            cached: cached && cached.action, afterConsume,
            calls, beforeReject: beforeReject.stats.rejections,
            afterReject: { rejections: afterReject.stats.rejections, cooldown: Object.keys(afterReject.rejectionCooldowns) },
            afterCooldown: afterCooldown && afterCooldown.action,
            execBlocked, cooldownMs, afterDispose };
        })()""")

        check('s105_whitelist_unchanged',
          data['allowed'] == 'idle,look,walk,run,sit,groom,stretch,paw,jump'
          and data['forbidden'] == 'drag,thrown,touch,puff,pounce,sleep', data)
        check('s105_schema_rejects_sleep_and_coordinates',
          data['validParse'] is True and data['sleepReason'] == 'forbidden_action'
          and data['coordReason'] == 'unknown_field', data)
        check('s105_single_flight', data['first'] is None and data['second'] is None
          and data['inFlight'] is True and data['calls'] == 3
          and data['timedOut'] == {'requests': 1, 'timeouts': 1, 'inFlight': False}, data)
        check('s105_cache_consumed_once', data['cached'] == 'sit' and data['afterConsume'] is None, data)
        check('s105_rejection_cooldown_applied',
          data['beforeReject'] == 0 and data['afterReject']['rejections'] == 1
          and data['afterReject']['cooldown'] == ['sit'] and data['afterCooldown'] is None, data)
        check('s105_executor_blocks_before_host_execute',
          data['execBlocked']['executed'] is False and data['execBlocked']['reason'] == 'blocked_by_host', data)
        check('s105_rejection_cooldown_policy', data['cooldownMs'] == 600000, data['cooldownMs'])
        check('s105_dispose_clears_state',
          data['afterDispose']['disposed'] is True and data['afterDispose']['inFlight'] is False
          and data['afterDispose']['cache'] is None and data['afterDispose']['rejectionCooldowns'] == {}, data['afterDispose'])

        return {'ok': all(c['ok'] for c in checks), 'total': len(checks),
                'failed': sum(1 for c in checks if not c['ok']), 'checks': checks}


async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    data = await evaluate(pages[0]['webSocketDebuggerUrl'])
    RESULT_FILE.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding='utf-8')
    print('STAGE10_5_CORE ok=', data['ok'], 'total=', data['total'], 'failed=', data['failed'])
    for item in data['checks']:
        if not item['ok']:
            print('FAIL', item['name'], json.dumps(item['detail'], ensure_ascii=False)[:1500])
    return 0 if data['ok'] else 1


if __name__ == '__main__':
    sys.exit(asyncio.run(main()))
