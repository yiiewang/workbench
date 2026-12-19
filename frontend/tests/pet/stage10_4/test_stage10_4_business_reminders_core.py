#!/usr/bin/env python3
"""Stage 10.4 业务提醒核心契约测试（真实 Vite + 无头 Chrome，fetch mock）。"""

import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9536
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4025'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)
RESULT_FILE = RESULT_DIR / 'stage10_4_business_reminders_core_result.json'


async def evaluate(ws_url):
    async with websockets.connect(ws_url, max_size=60 * 1024 * 1024) as ws:
        seq = 0

        async def ev(expr):
            nonlocal seq
            seq += 1
            message_id = seq
            await ws.send(json.dumps({
                'id': message_id,
                'method': 'Runtime.evaluate',
                'params': {'expression': expr, 'awaitPromise': True, 'returnByValue': True},
            }))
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
        await cmd('Page.navigate', {'url': BASE + '/pet2d-lab.html?pet10_4-core-test=1'})
        await asyncio.sleep(1.5)

        checks = []

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

        data = await ev("""(async()=>{
          const types = await import('/src/platform/events/types.ts');
          const business = await import('/src/platform/events/business.ts');
          const flagsMod = await import('/src/living-pet/runtime/FeatureFlags.ts');
          const policy = await import('/src/living-pet/behavior/PetBehaviorPolicy.ts');
          const proposalMod = await import('/src/living-pet/behavior/PetBehaviorProposal.ts');
          const consentMod = await import('/src/living-pet/runtime/PetFeatureConsent.ts');
          const { PetBehaviorCoordinator } = await import('/src/living-pet/behavior/PetBehaviorCoordinator.ts');
          const { PetEventBus } = await import('/src/platform/events/bus.ts');
          class Storage { constructor(init){ this.data = new Map(Object.entries(init||{})); }
            getItem(k){ return this.data.has(k) ? this.data.get(k) : null; }
            setItem(k,v){ this.data.set(k, String(v)); } }
          const defaults = new flagsMod.PetFeatureFlags({ storage: new Storage() });
          const oldV1 = new flagsMod.PetFeatureFlags({ storage: new Storage({
            [flagsMod.PET_FEATURE_STORAGE_KEY]: JSON.stringify({version:1,flags:{activity:true,businessEvents:true,behaviorPolicy:true,uiWorldGeometry:true,uiWorldMove:true}})
          }) });
          const corrupt = new flagsMod.PetFeatureFlags({ storage: new Storage({
            [flagsMod.PET_FEATURE_STORAGE_KEY]: '{bad json'
          }) });
          const flags = new flagsMod.PetFeatureFlags({ storage: new Storage() });
          for (const key of ['activity','businessEvents','behaviorPolicy','businessReminders']) flags.setFlag(key, true);
          let clock = 1000;
          const state = { runtime: 'running', route: { routeName: 'home', routePath: '/' } };
          const bus = new PetEventBus();
          const coordinator = new PetBehaviorCoordinator({ events: bus, flags,
            getRoute: () => state.route, getRuntimeState: () => state.runtime, now: () => clock });
          const runtime = new (await import('/src/living-pet/runtime/PetRuntime.ts')).PetRuntime({
            events: bus, capabilities: [coordinator], now: () => clock });
          runtime.start();
          const snapshot = { enabled: true, hostVisible: true, documentHidden: false, roam: true,
            reducedMotion: false, menuOpen: false, dragging: false, busy: false,
            state: 'idle', hasTarget: false, now: clock };
          const started = { requestId:'biz-10', actionKey:'job.run', method:'POST',
            routeTemplate:'/api/jobs/:id/run', timestamp:clock };
          const succeeded = { requestId:'biz-11', actionKey:'job.run', status:200,
            durationMs:12, timestamp:clock };
          const failed = { requestId:'biz-12', actionKey:'job.run', status:500,
            errorCategory:'server', durationMs:12, timestamp:clock };
          const terminalBus = new PetEventBus();
          const terminalCoordinator = new PetBehaviorCoordinator({ events: terminalBus, flags,
            getRoute: () => state.route, getRuntimeState: () => state.runtime, now: () => clock });
          terminalCoordinator.sync();
          terminalBus.emit('business:action-started', { ...started, requestId:'biz-20' });
          terminalBus.emit('business:action-failed', { ...failed, requestId:'biz-20' });
          const terminalContextSnapshot = terminalCoordinator.getContextSnapshot();
          terminalCoordinator.dispose();
          const successCandidate = policy.deriveBehaviorCandidate(
            policy.normalizeBehaviorEvent('business:action-succeeded', succeeded));
          const failedCandidate = policy.deriveBehaviorCandidate(
            policy.normalizeBehaviorEvent('business:action-failed', failed));
          const unauthorized = policy.evaluateBehaviorProposal({ candidate:successCandidate,
            availability:{activity:true,businessEvents:true,businessReminders:false},
            pending:null, cooldown:policy.createInitialBehaviorCooldownState(), now:clock,
            nextProposalSequence:1, config:proposalMod.DEFAULT_PET_BEHAVIOR_CONFIG });
          const reminderCooldown = policy.evaluateBehaviorProposal({ candidate:successCandidate,
            availability:{activity:true,businessEvents:true,businessReminders:true},
            pending:null, cooldown:{...policy.createInitialBehaviorCooldownState(), lastBusinessReminderAt:clock-1000},
            now:clock, nextProposalSequence:1, config:proposalMod.DEFAULT_PET_BEHAVIOR_CONFIG });
          bus.emit('business:action-started', started);
          bus.emit('business:action-failed', failed);
          const afterFailed = coordinator.takeProposal(snapshot);
          bus.emit('business:action-succeeded', succeeded);
          const afterSuccess = coordinator.takeProposal(snapshot);
              const diagnostics = coordinator.getDiagnostics();
          flags.setFlag('businessReminders', false);
          bus.emit('business:action-succeeded', { ...succeeded, requestId:'biz-13', timestamp:clock+1000 });
          const afterMuted = coordinator.takeProposal({ ...snapshot, now:clock+1000 });
          const unauth = business.resolveBusinessAction('GET','/api/jobs/1/run');
          const match = business.resolveBusinessAction('POST','/api/jobs/secret-id/run?token=x');
          const allFlags = types.PET_FEATURE_KEYS.join(',');
          const consentKeys = consentMod.PET_FEATURE_CONSENT_KEYS.join(',');
          coordinator.dispose();
          return { allFlags, consentKeys,
            defaultFalse: defaults.getFlag('businessReminders') === false,
            oldV1False: oldV1.getFlag('businessReminders') === false,
            corruptFalse: corrupt.getFlag('businessReminders') === false,
            successReason: successCandidate && successCandidate.reasonCode,
            failedCandidate: failedCandidate,
            unauthorizedReason: unauthorized.accepted === false ? unauthorized.reason : null,
            reminderCooldownReason: reminderCooldown.accepted === false ? reminderCooldown.reason : null,
            afterFailed, afterSuccess: afterSuccess && { action:afterSuccess.action, reason:afterSuccess.reasonCode,
              sourceEventType:afterSuccess.sourceEventType }, afterMuted,
            contextBusiness: terminalContextSnapshot.business, diagnosticsReminders:diagnostics.sourceBusinessRemindersEnabled,
            unauth, match, actions:proposalMod.PET_BEHAVIOR_ACTIONS };
        })()""")

        check('s104_feature_key_and_consent_added',
          data['allFlags'] == 'activity,businessEvents,behaviorPolicy,businessReminders,uiWorldGeometry,uiWorldMove,visualPlayfulness'
          and data['consentKeys'] == 'activity,businessEvents,behaviorPolicy,businessReminders,visualPlayfulness', data)
        check('s104_default_old_and_corrupt_all_off',
          data['defaultFalse'] and data['oldV1False'] and data['corruptFalse'], data)
        check('s104_success_candidate_low_visibility',
          data['successReason'] == 'job-run-succeeded' and data['failedCandidate'] is None, data)
        check('s104_reminder_flag_gates_proposal', data['unauthorizedReason'] == 'unauthorized-source', data)
        check('s104_independent_reminder_cooldown', data['reminderCooldownReason'] == 'business-reminder-cooldown', data)
        check('s104_started_failed_no_visible_proposal', data['afterFailed'] is None, data['afterFailed'])
        check('s104_success_creates_single_look_proposal',
          data['afterSuccess'] is not None and data['afterSuccess']['action'] == 'look'
          and data['afterSuccess']['reason'] == 'job-run-succeeded'
          and data['afterSuccess']['sourceEventType'] == 'business:action-succeeded', data['afterSuccess'])
        check('s104_muting_blocks_visible_proposal', data['afterMuted'] is None, data['afterMuted'])
        check('s104_business_context_has_no_sensitive_fields',
          sorted(data['contextBusiness'].keys()) == ['inFlightCount','lastActionKey','lastErrorCategory',
            'lastOutcome','lastOutcomeAt','lastStatusClass'], data['contextBusiness'])
        check('s104_whitelist_still_job_run_only',
          data['unauth'] is None and data['match'] == {'actionKey':'job.run','method':'POST',
            'routeTemplate':'/api/jobs/:id/run'}, {'unauth':data['unauth'],'match':data['match']})
        check('s104_ai_action_whitelist_unchanged', data['actions'] == ['look'], data['actions'])

        return {'ok': all(c['ok'] for c in checks), 'total': len(checks),
                'failed': sum(1 for c in checks if not c['ok']), 'checks': checks}


async def main():
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    data = await evaluate(pages[0]['webSocketDebuggerUrl'])
    RESULT_FILE.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding='utf-8')
    print('STAGE10_4_CORE ok=', data['ok'], 'total=', data['total'], 'failed=', data['failed'])
    for item in data['checks']:
        if not item['ok']:
            print('FAIL', item['name'], json.dumps(item['detail'], ensure_ascii=False)[:1500])
    return 0 if data['ok'] else 1


if __name__ == '__main__':
    sys.exit(asyncio.run(main()))
