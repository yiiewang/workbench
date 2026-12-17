import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets


async def run_core(label, js_filename, result_filename, default_chrome_port):
    chrome_port = int(sys.argv[1]) if len(sys.argv) > 1 else default_chrome_port
    base = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4022'
    result_dir = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
    result_dir.mkdir(parents=True, exist_ok=True)

    passed = False
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{chrome_port}/json')) if x['type'] == 'page']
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
        await cmd('Page.navigate', {'url': base + '/pet2d-lab.html?stage9_2_r5-core-test=1'})
        await asyncio.sleep(1.6)
        js = (Path(__file__).resolve().parent / js_filename).read_text(encoding='utf-8')
        r = await cmd('Runtime.evaluate', {'expression': js, 'returnByValue': True, 'awaitPromise': True})
        if 'exceptionDetails' in r:
            print('EXC', json.dumps(r['exceptionDetails'], ensure_ascii=False)[:2000])
        else:
            val = r.get('result', {}).get('value')
            passed = (
                isinstance(val, dict)
                and val.get('ok') is True
                and isinstance(val.get('total'), int)
                and val.get('total', 0) > 0
                and val.get('failed', 0) == 0
            )
            print(label, 'ok=', val and val.get('ok'), 'total=', val and val.get('total'),
                  'failed=', val and val.get('failed'), 'unknowns=', len((val or {}).get('unknowns') or []))
            for c in (val or {}).get('checks', []):
                if not c.get('ok'):
                    print('FAIL', c.get('name'), json.dumps(c.get('detail'), ensure_ascii=False)[:2000])
            if isinstance(val, dict):
                val = dict(val)
                val['console_errors'] = errs[:8]
                val['exceptions'] = excs[:8]
                json.dump(val, open(result_dir / result_filename, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('ERRS', errs[:8], 'EXCS', excs[:8])
    if not passed or errs or excs:
        print('RESULT FAIL')
        sys.exit(1)
