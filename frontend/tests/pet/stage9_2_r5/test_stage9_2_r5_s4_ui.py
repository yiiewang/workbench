import asyncio, json, sys
sys.dont_write_bytecode = True
from r5_ui_common import R5Page


def movement_sig(snapshot):
    pw = (snapshot or {}).get('pw') or {}
    return {
        'targetOwner': pw.get('targetOwner'),
        'hasTarget': pw.get('hasTarget'),
        'hasActiveWorldMove': pw.get('hasActiveWorldMove'),
        'state': pw.get('state'),
        'pos': pw.get('pos'),
        'target': pw.get('target'),
    }


async def main():
    page = R5Page(9534, 'S4')
    await page.connect()
    try:
        async def begin_scenario(mode='normal', opts=None, start_id=1100, timeout=5.0):
            ready = await page.navigate_ready()
            install = await page.ev(
                f"window.__r5InstallSpyProvider({json.dumps(mode)}, {json.dumps(opts or {})})"
            )
            pending = await page.wait_pending(timeout=timeout, min_requests=1)
            return ready, install, pending

        # 1) refreshed outcome
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1101, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1101
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'refreshed','requestId':request_id}])})"
        )
        after_frames = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled = await page.ev("window.__r5Snapshot()")
        micro_ok = (
            micro['after']['pw'].get('hasPendingRefresh') is True
            and micro['after']['pw'].get('pendingRefreshOutcome') == 'refreshed'
            and micro['after']['pw'].get('pendingRefreshRequestId') == request_id
            and movement_sig(micro['before']) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['after']['stats']['resolveCalls'] == 1
            and micro['after']['stats']['completionThenCalls'] >= 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
        )
        consumed_ok = (
            after_frames['pw'].get('hasPendingRefresh') is False
            and after_frames['pw'].get('targetOwner') == 'world'
            and after_frames['pw'].get('hasActiveWorldMove') is True
            and after_frames['pw'].get('state') in ('walk', 'run')
            and after_frames['stats']['takeCalls'] == 1
            and after_frames['stats']['validateCalls'] >= 1
            and after_frames['stats']['requestCount'] == 1
            and settled['stats']['requestCount'] == 1
            and settled['stats']['takeCalls'] == 1
        )
        page.check('r5_s4_refreshed_outcome_no_direct_schedule',
            ready is not None and pending is not None and micro_ok and consumed_ok,
            {
                'requestId': request_id, 'pendingBefore': pending,
                'micro': micro, 'afterFrames': after_frames, 'settled': settled,
                'microOk': micro_ok, 'consumedOk': consumed_ok,
            })

        # 2) failed outcome
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1102, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1102
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'failed','requestId':request_id,'reason':'error'}])})"
        )
        after_frames = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled = await page.ev("window.__r5Snapshot()")
        micro_ok = (
            micro['after']['pw'].get('hasPendingRefresh') is True
            and micro['after']['pw'].get('pendingRefreshOutcome') == 'failed'
            and movement_sig(micro['before']) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
        )
        consumed_ok = (
            after_frames['pw'].get('hasPendingRefresh') is False
            and after_frames['pw'].get('targetOwner') == 'floor'
            and after_frames['pw'].get('hasActiveWorldMove') is False
            and after_frames['stats']['takeCalls'] == 0
            and after_frames['stats']['validateCalls'] == 0
            and after_frames['stats']['requestCount'] == 1
            and settled['stats']['requestCount'] == 1
        )
        page.check('r5_s4_failed_outcome_no_direct_schedule',
            ready is not None and pending is not None and micro_ok and consumed_ok,
            {
                'requestId': request_id, 'micro': micro, 'afterFrames': after_frames, 'settled': settled,
                'microOk': micro_ok, 'consumedOk': consumed_ok,
            })

        # 3) cancelled outcome
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1103, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1103
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'cancelled','requestId':request_id,'reason':'teardown'}])})"
        )
        after_frames = await page.wait_frames(2)
        await asyncio.sleep(0.25)
        settled = await page.ev("window.__r5Snapshot()")
        micro_ok = (
            micro['after']['pw'].get('hasPendingRefresh') is True
            and micro['after']['pw'].get('pendingRefreshOutcome') == 'cancelled'
            and movement_sig(micro['before']) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
        )
        consumed_ok = (
            after_frames['pw'].get('hasPendingRefresh') is False
            and after_frames['pw'].get('pendingRefreshOutcome') is None
            and after_frames['pw'].get('targetOwner') == 'none'
            and after_frames['pw'].get('hasActiveWorldMove') is False
            and after_frames['stats']['takeCalls'] == 0
            and after_frames['stats']['validateCalls'] == 0
            and after_frames['stats']['requestCount'] == 1
            and settled['stats']['requestCount'] == 1
            and settled['pw'].get('targetOwner') == 'none'
            and settled['pw'].get('hasActiveWorldMove') is False
        )
        page.check('r5_s4_cancelled_outcome_no_direct_schedule',
            ready is not None and pending is not None and micro_ok and consumed_ok,
            {
                'requestId': request_id, 'micro': micro, 'afterFrames': after_frames, 'settled': settled,
                'microOk': micro_ok, 'consumedOk': consumed_ok,
            })

        # 4) superseded / token invalidated before late completion
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1104, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1104
        invalidated = await page.ev("""(()=>{
          const pet = document.querySelector('.pet');
          const r = pet.getBoundingClientRect();
          pet.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true, button: 0, pointerId: 9, clientX: r.x + 10, clientY: r.y + 10 }));
          return window.__r5Snapshot();
        })()""")
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'refreshed','requestId':request_id}])})"
        )
        await asyncio.sleep(0.25)
        settled = await page.ev("window.__r5Snapshot()")
        page.check('r5_s4_superseded_completion_ignored',
            ready is not None and pending is not None
            and invalidated['pw'].get('hasPendingRefresh') is False
            and invalidated['pw'].get('pendingRefreshRequestId') is None
            and micro['after']['pw'].get('hasPendingRefresh') is False
            and micro['after']['pw'].get('pendingRefreshOutcome') is None
            and movement_sig(invalidated) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
            and settled['pw'].get('targetOwner') == 'none'
            and settled['stats']['requestCount'] == 1
            and settled['stats']['takeCalls'] == 0,
            {
                'requestId': request_id, 'invalidated': invalidated, 'micro': micro, 'settled': settled,
            })

        # 5) duplicate completion (thenable resolves three times with different outcomes)
        ready, install, pending = await begin_scenario(
            'duplicate-thenable', {'startId': 1105, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1105
        await page.wait_expr("(()=>{ const s=window.__r5Stats; const pw=window.__petWorldMove?.getState(); return !!(s && typeof s.upstreamResolve==='function' && pw && pw.hasPendingRefresh) })()", timeout=3.0)
        outcomes = [
            {'status': 'refreshed', 'requestId': request_id},
            {'status': 'failed', 'requestId': request_id, 'reason': 'error'},
            {'status': 'cancelled', 'requestId': request_id, 'reason': 'teardown'},
        ]
        micro = await page.ev(f"window.__r5Resolve(null, {json.dumps(outcomes)})")
        after_frames = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled = await page.ev("window.__r5Snapshot()")
        micro_ok = (
            micro['after']['pw'].get('hasPendingRefresh') is True
            and micro['after']['pw'].get('pendingRefreshOutcome') == 'refreshed'
            and movement_sig(micro['before']) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['after']['stats']['thenAttachCalls'] == 1
            and micro['after']['stats']['upstreamResolveCalls'] == 3
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
        )
        consumed_ok = (
            after_frames['pw'].get('hasPendingRefresh') is False
            and after_frames['pw'].get('targetOwner') == 'world'
            and after_frames['pw'].get('hasActiveWorldMove') is True
            and after_frames['stats']['takeCalls'] == 1
            and after_frames['stats']['validateCalls'] >= 1
            and after_frames['stats']['requestCount'] == 1
            and settled['stats']['takeCalls'] == 1
            and settled['stats']['requestCount'] == 1
        )
        page.check('r5_s4_duplicate_completion_consumed_once',
            ready is not None and pending is not None and micro_ok and consumed_ok,
            {
                'requestId': request_id, 'outcomesAttempted': len(outcomes),
                'micro': micro, 'afterFrames': after_frames, 'settled': settled,
                'microOk': micro_ok, 'consumedOk': consumed_ok,
            })

        # 6) delayed completion (pending across multiple loop frames, then consumed once)
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1106, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1106
        delayed = await page.ev("""(async()=>{
          for (let i = 0; i < 5; i += 1) await new Promise((r) => requestAnimationFrame(r));
          return window.__r5Snapshot();
        })()""")
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'refreshed','requestId':request_id}])})"
        )
        after_frames = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled = await page.ev("window.__r5Snapshot()")
        delayed_ok = (
            delayed['pw'].get('hasPendingRefresh') is True
            and delayed['pw'].get('pendingRefreshOutcome') is None
            and delayed['pw'].get('targetOwner') == 'none'
            and delayed['stats']['takeCalls'] == 0
            and delayed['stats']['validateCalls'] == 0
            and delayed['stats']['requestCount'] == 1
        )
        micro_ok = (
            micro['after']['pw'].get('hasPendingRefresh') is True
            and micro['after']['pw'].get('pendingRefreshOutcome') == 'refreshed'
            and movement_sig(micro['before']) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
        )
        consumed_ok = (
            after_frames['pw'].get('hasPendingRefresh') is False
            and after_frames['pw'].get('targetOwner') == 'world'
            and after_frames['pw'].get('hasActiveWorldMove') is True
            and after_frames['stats']['takeCalls'] == 1
            and after_frames['stats']['validateCalls'] >= 1
            and after_frames['stats']['requestCount'] == 1
            and settled['stats']['takeCalls'] == 1
        )
        page.check('r5_s4_delayed_completion_consumed_once',
            ready is not None and pending is not None and delayed_ok and micro_ok and consumed_ok,
            {
                'requestId': request_id, 'pendingBefore': pending, 'delayedFramesSnapshot': delayed,
                'micro': micro, 'afterFrames': after_frames, 'settled': settled,
                'delayedOk': delayed_ok, 'microOk': micro_ok, 'consumedOk': consumed_ok,
            })

        # 7) completion races lifecycle cancel (document hidden)
        ready, install, pending = await begin_scenario(
            'normal', {'startId': 1107, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000}
        )
        request_id = pending['requestId'] if pending else 1107
        hidden_before = await page.ev("""(()=>{
          Object.defineProperty(document, 'hidden', { configurable: true, get: () => true });
          Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
          document.dispatchEvent(new Event('visibilitychange'));
          return window.__r5Snapshot();
        })()""")
        micro = await page.ev(
            f"window.__r5Resolve({request_id}, {json.dumps([{'status':'refreshed','requestId':request_id}])})"
        )
        await asyncio.sleep(0.18)
        settled = await page.ev("window.__r5Snapshot()")
        page.check('r5_s4_lifecycle_cancel_race_no_resurrect',
            ready is not None and pending is not None
            and hidden_before['docHidden'] is True
            and hidden_before['pw'].get('hasPendingRefresh') is False
            and hidden_before['pw'].get('targetOwner') == 'none'
            and micro['after']['pw'].get('hasPendingRefresh') is False
            and micro['after']['pw'].get('pendingRefreshOutcome') is None
            and movement_sig(hidden_before) == movement_sig(micro['after'])
            and micro['after']['stats']['takeCalls'] == 0
            and micro['after']['stats']['validateCalls'] == 0
            and micro['after']['stats']['requestCount'] == 1
            and micro['spy']['timers'] == 0 and micro['spy']['rafs'] == 0
            and settled['pw'].get('hasPendingRefresh') is False
            and settled['pw'].get('targetOwner') == 'none'
            and settled['stats']['takeCalls'] == 0
            and settled['stats']['requestCount'] == 1,
            {
                'requestId': request_id, 'hiddenBefore': hidden_before, 'micro': micro, 'settled': settled,
            })
        await page.ev("(()=>{ try { delete document.hidden } catch(e) {} try { delete document.visibilityState } catch(e) {} document.dispatchEvent(new Event('visibilitychange')); return true; })()")

        unhandled = await page.ev("window.__unhandled || []")
        page.check('r5_s4_no_unhandled_or_console_errors',
            len(page.errs) == 0 and len(page.excs) == 0 and len(unhandled or []) == 0,
            {'console_errors': page.errs[:8], 'exceptions': page.excs[:8], 'unhandled': unhandled})
    finally:
        await page.close()

    passed = await page.write_result('stage9_2_r5_s4_ui_result.json')
    if not passed:
        print('RESULT FAIL')
        sys.exit(1)


if __name__ == '__main__':
    asyncio.run(main())
