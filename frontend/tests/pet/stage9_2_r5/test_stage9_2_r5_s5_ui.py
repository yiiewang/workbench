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


def stats_at(snapshot, index):
    arr = (snapshot or {}).get('allStats') or []
    if 0 <= index < len(arr):
        return arr[index]
    return {}


async def main():
    page = R5Page(9535, 'S5')
    await page.connect()
    try:
        # ============================================================
        # 场景 A：关闭后重新打开（Provider A -> close -> Provider B -> reopen）
        # ============================================================
        ready = await page.navigate_ready()
        install_a = await page.ev(
            "window.__r5InstallSpyProvider('normal', "
            + json.dumps({'startId': 2001, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000})
            + ")"
        )
        opened = await page.open_settings_from_pet()
        pending_a = await page.wait_pending(timeout=6.0, min_requests=1, request_id=2001)
        req_a = pending_a['requestId'] if pending_a else 2001
        pending_before_close = await page.ev("window.__r5Snapshot()")

        closed_switch = await page.click_switch('启用桌面宠物')
        await asyncio.sleep(0.08)
        closed_state = await page.ev("""(()=>({
          snapshot: window.__r5Snapshot(),
          petExists: !!document.querySelector('.pet'),
          launcher: !!document.querySelector('.pet-launcher'),
          worldActive: window.__petRuntime ? window.__petRuntime.getWorld().active : null,
          storedSettings: localStorage.getItem('wb-pet-settings'),
        }))()""")
        raf_before_closed_wait = closed_state['snapshot']['rafCount']
        await asyncio.sleep(0.14)
        closed_after_wait = await page.ev("window.__r5Snapshot()")
        a_stats_closed = stats_at(closed_after_wait, 0)
        page.check('r5_s5_close_reopen_a_cancelled_on_close',
            ready is not None and opened.get('error') is None and pending_a is not None
            and closed_switch.get('error') is None and closed_switch.get('after') == 'false'
            and closed_state['snapshot']['pw'].get('hasPendingRefresh') is False
            and closed_state['snapshot']['pw'].get('pendingRefreshRequestId') is None
            and closed_state['snapshot']['pw'].get('targetOwner') == 'none'
            and closed_state['snapshot']['pw'].get('hasActiveWorldMove') is False
            and closed_state['snapshot']['pw'].get('state') not in ('walk', 'run')
            and closed_state['petExists'] is False
            and closed_state['worldActive'] is False
            and a_stats_closed.get('resolveCalls') == 0
            and a_stats_closed.get('takeCalls') == 0
            and a_stats_closed.get('validateCalls') == 0
            and closed_after_wait['rafCount'] == raf_before_closed_wait,
            {
                'ready': ready is not None, 'opened': opened, 'pendingBeforeClose': pending_before_close,
                'closedSwitch': closed_switch, 'closedState': closed_state, 'closedAfterWait': closed_after_wait,
                'providerA': a_stats_closed,
            })

        install_b = await page.ev(
            "window.__r5InstallSpyProvider('normal', "
            + json.dumps({'startId': 2002, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000})
            + ")"
        )
        reopened_switch = await page.click_switch('启用桌面宠物')
        pending_b = await page.wait_pending(timeout=7.0, min_requests=1, request_id=2002)
        req_b = pending_b['requestId'] if pending_b else 2002
        settings_closed = await page.close_settings()
        pending_b_after_close_settings = await page.ev("window.__r5Snapshot()")
        page.check('r5_s5_close_reopen_reopen_creates_b_pending',
            reopened_switch.get('error') is None and reopened_switch.get('after') == 'true'
            and pending_b is not None and pending_b['requestId'] == req_b
            and pending_b['snapshot']['pw'].get('hasPendingRefresh') is True
            and pending_b['snapshot']['pw'].get('pendingRefreshRequestId') == req_b
            and stats_at(pending_b['snapshot'], 0).get('requestCount') == 1
            and stats_at(pending_b['snapshot'], 0).get('resolveCalls') == 0
            and stats_at(pending_b['snapshot'], 0).get('takeCalls') == 0
            and stats_at(pending_b['snapshot'], 1).get('requestCount') == 1
            and stats_at(pending_b['snapshot'], 1).get('requestIds') == [req_b]
            and pending_b_after_close_settings['pw'].get('hasPendingRefresh') is True
            and pending_b_after_close_settings['pw'].get('pendingRefreshRequestId') == req_b,
            {
                'installA': install_a, 'installB': install_b, 'reopenSwitch': reopened_switch,
                'pendingB': pending_b, 'settingsClosed': settings_closed,
                'afterCloseSettings': pending_b_after_close_settings,
            })

        before_a_release = await page.ev("window.__r5Snapshot()")
        micro_a = await page.ev(
            f"window.__r5Resolve({req_a}, {json.dumps([{'status':'refreshed','requestId':req_a}])})"
        )
        raf_before_a_wait = micro_a['after']['rafCount']
        await asyncio.sleep(0.09)
        after_a_wait = await page.ev("window.__r5Snapshot()")
        b_stats_after_a = stats_at(micro_a['after'], 1)
        a_stats_after_a = stats_at(micro_a['after'], 0)
        page.check('r5_s5_close_reopen_late_a_does_not_affect_b',
            micro_a['before']['pw'].get('hasPendingRefresh') is True
            and micro_a['before']['pw'].get('pendingRefreshRequestId') == req_b
            and micro_a['after']['pw'].get('hasPendingRefresh') is True
            and micro_a['after']['pw'].get('pendingRefreshRequestId') == req_b
            and micro_a['after']['pw'].get('pendingRefreshOutcome') is None
            and movement_sig(before_a_release) == movement_sig(micro_a['after'])
            and movement_sig(before_a_release) == movement_sig(after_a_wait)
            and micro_a['after']['stats']['requestCount'] == 1
            and b_stats_after_a.get('requestCount') == 1
            and b_stats_after_a.get('takeCalls') == 0
            and b_stats_after_a.get('validateCalls') == 0
            and a_stats_after_a.get('resolveCalls') == 1
            and a_stats_after_a.get('takeCalls') == 0
            and a_stats_after_a.get('validateCalls') == 0
            and micro_a['spy']['timers'] == 0 and micro_a['spy']['rafs'] == 0
            and after_a_wait['rafCount'] > raf_before_a_wait,
            {
                'reqA': req_a, 'reqB': req_b, 'beforeARelease': before_a_release,
                'microA': micro_a, 'afterAWait': after_a_wait,
                'providerAAfter': a_stats_after_a, 'providerBAfter': b_stats_after_a,
            })

        micro_b = await page.ev(
            f"window.__r5Resolve({req_b}, {json.dumps([{'status':'refreshed','requestId':req_b}])})"
        )
        frames_b = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled_b = await page.ev("window.__r5Snapshot()")
        page.check('r5_s5_close_reopen_b_consumes_own_completion',
            micro_b['before']['pw'].get('hasPendingRefresh') is True
            and micro_b['after']['pw'].get('hasPendingRefresh') is True
            and micro_b['after']['pw'].get('pendingRefreshOutcome') == 'refreshed'
            and movement_sig(micro_b['before']) == movement_sig(micro_b['after'])
            and micro_b['spy']['timers'] == 0 and micro_b['spy']['rafs'] == 0
            and frames_b['pw'].get('hasPendingRefresh') is False
            and frames_b['pw'].get('targetOwner') == 'world'
            and frames_b['pw'].get('hasActiveWorldMove') is True
            and stats_at(frames_b, 1).get('takeCalls') == 1
            and stats_at(frames_b, 1).get('validateCalls') >= 1
            and stats_at(frames_b, 1).get('requestCount') == 1
            and stats_at(settled_b, 1).get('takeCalls') == 1
            and stats_at(settled_b, 0).get('takeCalls') == 0
            and stats_at(settled_b, 0).get('resolveCalls') == 1,
            {
                'reqA': req_a, 'reqB': req_b, 'microB': micro_b,
                'framesB': frames_b, 'settledB': settled_b,
            })

        # ============================================================
        # 场景 B：页面隐藏后恢复（同一 Provider，A pending -> hide -> show -> B）
        # ============================================================
        ready = await page.navigate_ready()
        install = await page.ev(
            "window.__r5InstallSpyProvider('normal', "
            + json.dumps({'startId': 3001, 'allowSuggestion': True, 'target': {'x': 400, 'y': 250}, 'expiresMs': 6000})
            + ")"
        )
        pending_a = await page.wait_pending(timeout=6.0, min_requests=1, request_id=3001)
        req_a = pending_a['requestId'] if pending_a else 3001
        hidden_now = await page.ev("""(()=>{
          Object.defineProperty(document, 'hidden', { configurable: true, get: () => true });
          Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
          document.dispatchEvent(new Event('visibilitychange'));
          return window.__r5Snapshot();
        })()""")
        raf_hidden_base = hidden_now['rafCount']
        await asyncio.sleep(0.14)
        hidden_after_wait = await page.ev("window.__r5Snapshot()")
        stats_hidden = stats_at(hidden_after_wait, 0)
        page.check('r5_s5_hidden_recover_a_cancelled_on_hide',
            ready is not None and pending_a is not None
            and hidden_now['docHidden'] is True
            and hidden_now['pw'].get('hasPendingRefresh') is False
            and hidden_now['pw'].get('pendingRefreshRequestId') is None
            and hidden_now['pw'].get('targetOwner') == 'none'
            and hidden_now['pw'].get('hasActiveWorldMove') is False
            and hidden_now['pw'].get('state') not in ('walk', 'run')
            and stats_hidden.get('requestCount') == 1
            and stats_hidden.get('resolveCalls') == 0
            and stats_hidden.get('takeCalls') == 0
            and stats_hidden.get('validateCalls') == 0
            and hidden_after_wait['rafCount'] == raf_hidden_base,
            {
                'pendingBeforeHide': pending_a, 'hiddenNow': hidden_now,
                'hiddenAfterWait': hidden_after_wait, 'stats': stats_hidden,
            })

        restored = await page.ev("""(()=>{
          try { delete document.hidden } catch (e) {}
          try { delete document.visibilityState } catch (e) {}
          document.dispatchEvent(new Event('visibilitychange'));
          return { docHidden: document.hidden === true };
        })()""")
        pending_b = await page.wait_pending(timeout=7.0, min_requests=2, request_id=3002)
        req_b = pending_b['requestId'] if pending_b else 3002
        page.check('r5_s5_hidden_recover_resume_creates_b_pending',
            restored.get('docHidden') is False
            and pending_b is not None and pending_b['requestId'] == req_b
            and pending_b['snapshot']['pw'].get('hasPendingRefresh') is True
            and pending_b['snapshot']['pw'].get('pendingRefreshRequestId') == req_b
            and stats_at(pending_b['snapshot'], 0).get('requestCount') == 2
            and stats_at(pending_b['snapshot'], 0).get('requestIds') == [req_a, req_b]
            and stats_at(pending_b['snapshot'], 0).get('resolveCalls') == 0
            and stats_at(pending_b['snapshot'], 0).get('takeCalls') == 0,
            {'restored': restored, 'pendingB': pending_b})

        before_a_release = await page.ev("window.__r5Snapshot()")
        micro_a = await page.ev(
            f"window.__r5Resolve({req_a}, {json.dumps([{'status':'refreshed','requestId':req_a}])})"
        )
        raf_before_a_wait = micro_a['after']['rafCount']
        await asyncio.sleep(0.09)
        after_a_wait = await page.ev("window.__r5Snapshot()")
        stats_after_a = stats_at(micro_a['after'], 0)
        page.check('r5_s5_hidden_recover_late_a_does_not_affect_b',
            micro_a['before']['pw'].get('hasPendingRefresh') is True
            and micro_a['before']['pw'].get('pendingRefreshRequestId') == req_b
            and micro_a['after']['pw'].get('hasPendingRefresh') is True
            and micro_a['after']['pw'].get('pendingRefreshRequestId') == req_b
            and micro_a['after']['pw'].get('pendingRefreshOutcome') is None
            and movement_sig(before_a_release) == movement_sig(micro_a['after'])
            and movement_sig(before_a_release) == movement_sig(after_a_wait)
            and stats_after_a.get('requestCount') == 2
            and stats_after_a.get('resolveCalls') == 1
            and stats_after_a.get('takeCalls') == 0
            and stats_after_a.get('validateCalls') == 0
            and micro_a['spy']['timers'] == 0 and micro_a['spy']['rafs'] == 0
            and after_a_wait['rafCount'] > raf_before_a_wait,
            {
                'reqA': req_a, 'reqB': req_b, 'beforeARelease': before_a_release,
                'microA': micro_a, 'afterAWait': after_a_wait, 'statsAfterA': stats_after_a,
            })

        micro_b = await page.ev(
            f"window.__r5Resolve({req_b}, {json.dumps([{'status':'refreshed','requestId':req_b}])})"
        )
        frames_b = await page.wait_frames(2)
        await asyncio.sleep(0.12)
        settled_b = await page.ev("window.__r5Snapshot()")
        page.check('r5_s5_hidden_recover_b_consumes_own_completion',
            micro_b['before']['pw'].get('hasPendingRefresh') is True
            and micro_b['after']['pw'].get('hasPendingRefresh') is True
            and micro_b['after']['pw'].get('pendingRefreshOutcome') == 'refreshed'
            and movement_sig(micro_b['before']) == movement_sig(micro_b['after'])
            and micro_b['spy']['timers'] == 0 and micro_b['spy']['rafs'] == 0
            and frames_b['pw'].get('hasPendingRefresh') is False
            and frames_b['pw'].get('targetOwner') == 'world'
            and frames_b['pw'].get('hasActiveWorldMove') is True
            and stats_at(frames_b, 0).get('takeCalls') == 1
            and stats_at(frames_b, 0).get('validateCalls') >= 1
            and stats_at(frames_b, 0).get('requestCount') == 2
            and stats_at(settled_b, 0).get('resolveCalls') == 2
            and stats_at(settled_b, 0).get('takeCalls') == 1,
            {
                'reqA': req_a, 'reqB': req_b, 'microB': micro_b,
                'framesB': frames_b, 'settledB': settled_b,
            })

        unhandled = await page.ev("window.__unhandled || []")
        page.check('r5_s5_no_unhandled_or_console_errors',
            len(page.errs) == 0 and len(page.excs) == 0 and len(unhandled or []) == 0,
            {'console_errors': page.errs[:8], 'exceptions': page.excs[:8], 'unhandled': unhandled})
    finally:
        await page.close()

    passed = await page.write_result('stage9_2_r5_s5_ui_result.json')
    if not passed:
        print('RESULT FAIL')
        sys.exit(1)


if __name__ == '__main__':
    asyncio.run(main())
