import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9532
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)

async def main():
    passed = False
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=60 * 1024 * 1024) as ws:
        i = 0
        errs, excs = [], []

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

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.navigate', {'url': BASE + '/pet2d-lab.html?stage9_2_r4-core-test=1'})
        await asyncio.sleep(1.6)
        js = (Path(__file__).resolve().parent / 'stage9_2_r4_core_test.js').read_text(encoding='utf-8')
        r = await cmd('Runtime.evaluate', {'expression': js, 'returnByValue': True, 'awaitPromise': True})
        if 'exceptionDetails' in r:
            print('EXC', json.dumps(r['exceptionDetails'], ensure_ascii=False)[:2000])
        else:
            val = r.get('result', {}).get('value')
            passed = (isinstance(val, dict) and val.get('ok') is True
                      and isinstance(val.get('total'), int) and val.get('total', 0) > 0
                      and val.get('failed', 0) == 0)
            print('STAGE9_2_R4_CORE ok=', val and val.get('ok'), 'total=', val and val.get('total'), 'failed=', val and val.get('failed'))
            for c in (val or {}).get('checks', []):
                if not c.get('ok'):
                    print('FAIL', c.get('name'), json.dumps(c.get('detail'), ensure_ascii=False)[:1800])
            if isinstance(val, dict):
                val = dict(val)
                val['console_errors'] = errs[:8]
                val['exceptions'] = excs[:8]
                json.dump(val, open(RESULT_DIR / 'stage9_2_r4_core_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('ERRS', errs[:8], 'EXCS', excs[:8])
    if not passed or errs or excs:
        print('RESULT FAIL')
        sys.exit(1)

asyncio.run(main())
