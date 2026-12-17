import asyncio, json, os, sys, tempfile, urllib.request, websockets
from pathlib import Path

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9499
VITE_URL = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4020'
_RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
_RESULT_DIR.mkdir(parents=True, exist_ok=True)

async def main():
    test_passed = False
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    async with websockets.connect(pages[0]['webSocketDebuggerUrl'], max_size=40 * 1024 * 1024) as ws:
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
                    excs.append(str(e.get('exception', {}).get('description') or e.get('text'))[:300])
                if msg.get('method') == 'Runtime.consoleAPICalled':
                    t = msg['params'].get('type')
                    vals = [a.get('value') or a.get('description', '') for a in msg['params'].get('args', [])]
                    if t in ('error', 'warning'):
                        errs.append(t + ': ' + ' '.join(map(str, vals))[:300])
                if msg.get('id') == mid:
                    return msg.get('result', {})

        await cmd('Runtime.enable')
        await cmd('Page.enable')
        await cmd('Page.addScriptToEvaluateOnNewDocument', {
            'source': "window.__unhandled=[];window.addEventListener('unhandledrejection',e=>{window.__unhandled.push(String(e.reason&&e.reason.stack||e.reason));e.preventDefault();});"
        })
        await cmd('Page.navigate', {'url': VITE_URL + '/pet2d-lab.html?pet7-runtime-test=1'})
        await asyncio.sleep(1.5)
        js = (Path(__file__).resolve().parent / 'pet7_runtime_test.js').read_text(encoding='utf-8')
        r = await cmd('Runtime.evaluate', {'expression': js, 'returnByValue': True, 'awaitPromise': True})
        if 'exceptionDetails' in r:
            print('EXC', json.dumps(r['exceptionDetails'], ensure_ascii=False)[:1500])
        else:
            val = r.get('result', {}).get('value')
            test_passed = (isinstance(val, dict) and val.get('ok') is True
                           and isinstance(val.get('total'), int) and val.get('total', 0) > 0
                           and val.get('failed', 0) == 0)
            print('STAGE7_RUNTIME ok=', val and val.get('ok'), 'total=', val and val.get('total'), 'failed=', val and val.get('failed'))
            for c in (val or {}).get('checks', []):
                if not c.get('ok'):
                    print('FAIL', c.get('name'), json.dumps(c.get('detail'), ensure_ascii=False)[:900])
            json.dump(val, open(_RESULT_DIR / 'pet7_runtime_result.json', 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('ERRS', errs[:5], 'EXCS', excs[:5])
    if not test_passed:
        print('RESULT FAIL')
        sys.exit(1)

asyncio.run(main())
