#!/usr/bin/env python3
"""Stage 10.3 自然序列核心契约测试（真实 Vite + 无头 Chrome，fetch mock）。"""

import asyncio, json, os, sys, tempfile, urllib.request
from pathlib import Path
import websockets

CHROME_PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 9535
BASE = sys.argv[2] if len(sys.argv) > 2 else 'http://127.0.0.1:4024'
RESULT_DIR = Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir())
RESULT_DIR.mkdir(parents=True, exist_ok=True)
RESULT_FILE = RESULT_DIR / 'stage10_3_natural_behavior_core_result.json'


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
        await cmd('Page.navigate', {'url': BASE + '/pet2d-lab.html?pet10_3-core-test=1'})
        await asyncio.sleep(1.5)

        checks = []

        def check(name, ok, detail=None):
            checks.append({'name': name, 'ok': bool(ok), 'detail': detail if detail is not None else {}})

        data = await ev("""(async()=>{
          const rules = await import('/src/pet2d/ai/PetLocalRules.ts');
          const policy = await import('/src/living-pet/behavior/PetBehaviorPolicy.ts');
          const proposal = await import('/src/living-pet/behavior/PetBehaviorProposal.ts');
          const coordinatorMod = await import('/src/living-pet/behavior/PetBehaviorCoordinator.ts');
          const { PetEventBus } = await import('/src/platform/events/bus.ts');
          const { PetFeatureFlags } = await import('/src/living-pet/runtime/FeatureFlags.ts');
          const { DEFAULT_PET_PERSONALITY } = await import('/src/pet2d/ai/PetPersonality.ts');
          const { PET_AI_FORBIDDEN_ACTIONS } = await import('/src/pet2d/ai/PetIntent.ts');
          class Storage {
            constructor(){ this.data = new Map(); }
            getItem(k){ return this.data.has(k) ? this.data.get(k) : null; }
            setItem(k,v){ this.data.set(k, String(v)); }
          }
          const flags = new PetFeatureFlags({ storage: new Storage() });
          for (const key of ['activity','businessEvents','behaviorPolicy']) flags.setFlag(key, true);
          const snapshot = { enabled: true, hostVisible: true, documentHidden: false, roam: true,
            reducedMotion: false, menuOpen: false, dragging: false, busy: false,
            state: 'idle', hasTarget: false, now: 1000 };
          const dayparts = [rules.toPetDaypart(4), rules.toPetDaypart(8), rules.toPetDaypart(14),
            rules.toPetDaypart(20), rules.toPetDaypart(NaN), rules.toPetDaypart(-1)];
          const weights = rules.getNaturalLocalWeights('morning', DEFAULT_PET_PERSONALITY.traits);
          const ranges = rules.getNaturalLocalWeightRanges(weights);
          const actionAt = (roll) => rules.chooseWeightedLocalDecision(weights, roll);
          const naturalConfig = proposal.DEFAULT_PET_BEHAVIOR_CONFIG;
          const candidate = { action: 'look', reasonCode: 'natural-sequence',
            sourceEventType: 'natural:sequence', source: 'activity', eventTimestamp: 1000, natural: true };
          const accepted = policy.evaluateNaturalSequence({ candidate,
            lastProposalAction: 'walk', weights, config: naturalConfig, petActionWeight: 0.62 });
          const repeated = policy.evaluateNaturalSequence({ candidate,
            lastProposalAction: 'look', weights, config: naturalConfig, petActionWeight: 0.62 });
          const eventCandidate = policy.deriveBehaviorCandidate({ kind: 'user-returned',
            activityKind: 'pointer', idleMs: 60000, timestamp: 1000 });
          let clock = 1000;
          let hour = 9;
          const state = { runtime: 'running', route: { routeName: 'home', routePath: '/' } };
          const bus = new PetEventBus();
          const coordinator = new coordinatorMod.PetBehaviorCoordinator({
            events: bus, flags, getRoute: () => state.route,
            getRuntimeState: () => state.runtime, now: () => clock,
            getNowHour: () => hour, traits: DEFAULT_PET_PERSONALITY.traits,
            random: () => 0.1,
          });
          const world = new (await import('/src/living-pet/world/UIWorldObserver.ts')).UIWorldObserver({
            events: bus, flags, getRoute: () => state.route,
            getRuntimeState: () => state.runtime, getPetEnabled: () => true,
          });
          const runtime = new (await import('/src/living-pet/runtime/PetRuntime.ts')).PetRuntime({
            events: bus, capabilities: [coordinator, world], now: () => clock,
          });
          runtime.start();
          bus.on('route:changed', () => {});
          bus.emit('route:changed', { fromRoutePath: '', routePath: '/file', timestamp: 900 });
          coordinator.sync();
          const before = coordinator.getDiagnostics();
          const beforeActive = before.active;
          const natural = coordinator.takeNaturalProposal(snapshot);
          const localA = coordinator.chooseNaturalLocalDecision();
          const localB = coordinator.chooseNaturalLocalDecision();
          const after = coordinator.getDiagnostics();
          const reduced = coordinator.takeNaturalProposal({ ...snapshot, reducedMotion: true });
          clock += 20000;
          hour = 14;
          state.route = { routeName: 'files', routePath: '/files' };
          state.runtime = 'paused';
          runtime.resume();
          state.runtime = 'running';
          const afterDaypart = coordinator.getDiagnostics().naturalSequence.daypart;
          coordinator.dispose();
          const afterDispose = coordinator.takeNaturalProposal(snapshot);
          return { dayparts, weights, ranges, beforeActive, afterActive: after.active, routeEligible: after.routeEligible, policyActive: after.behaviorPolicyEnabled,
            localA, localB,
            decisions: [actionAt(0.01), actionAt(0.7), actionAt(0.85), actionAt(0.99)],
            accepted: accepted.accepted === true && accepted.proposal.action === 'look'
              && accepted.proposal.priority === 'natural-sequence',
            repeatedReason: repeated.accepted === false ? repeated.reason : null,
            eventCandidate: eventCandidate && eventCandidate.action === 'look',
            before: before.naturalSequence,
            natural: natural && { action: natural.action, reason: natural.reasonCode, priority: natural.priority },
            after: after.naturalSequence,
            reduced: reduced === null,
            afterDaypart, afterDispose,
            actions: proposal.PET_BEHAVIOR_ACTIONS,
            forbidden: PET_AI_FORBIDDEN_ACTIONS };
        })()""")

        check('s103_daypart_buckets', data['dayparts'] == ['night', 'morning', 'afternoon', 'evening', 'night', 'night'], data['dayparts'])
        check('s103_coordinator_active_in_running_runtime', data['beforeActive'] is True, {'active': data['beforeActive']})
        check('s103_coordinator_diagnostic_fields', data['afterActive'] is True
          and data['routeEligible'] is True and data['policyActive'] is True,
          {'active': data['afterActive'], 'routeEligible': data['routeEligible'], 'policyActive': data['policyActive']})
        total = sum(data['weights'].values())
        check('s103_weights_normalized_and_bounded',
          abs(total - 1) < 1e-9 and all(v >= 0.05 for v in data['weights'].values()), data['weights'])
        r = data['ranges']
        check('s103_weight_ranges_monotonic', 0 < r['walkBelow'] < r['sitBelow'] < r['stretchBelow'] < 1, r)
        decisions = data['decisions']
        check('s103_weighted_choices_use_existing_local_actions',
          decisions[0]['type'] == 'walk' and decisions[1]['action'] == 'sit'
          and decisions[2]['action'] == 'stretch' and decisions[3]['action'] == 'groom', decisions)
        check('s103_natural_sequence_rejects_immediate_repeat', data['repeatedReason'] == 'repetition-limit', data['repeatedReason'])
        check('s103_natural_sequence_accepts_low_visibility_look', data['accepted'] and data['eventCandidate'], data)
        check('s103_coordinator_natural_proposal', bool(data['natural']) and data['natural']['action'] == 'look'
          and data['natural']['priority'] == 'natural-sequence', data['natural'])
        check('s103_coordinator_tracks_sequence', data['before']['daypart'] == 'morning'
          and data['after']['lastProposalAction'] == 'look'
          and data['after']['lastProposalAt'] == 1000,
          {'before': data['before'], 'after': data['after']})
        check('s103_reduced_motion_blocks_natural', data['reduced'] is True, {'reduced': data['reduced']})
        check('s103_daypart_transition_resets_repeat_guard', data['afterDaypart'] == 'afternoon', data['afterDaypart'])
        check('s103_dispose_blocks_natural_proposal', data['afterDispose'] is None, {'afterDispose': data['afterDispose']})
        check('s103_local_sequence_avoids_immediate_repeat', data['localA'] is not None and data['localB'] is not None
          and data['localA'] != data['localB'], {'localA': data['localA'], 'localB': data['localB']})
        check('s103_ai_forbidden_actions_unchanged',
          data['actions'] == ['look'] and all(action in data['forbidden']
            for action in ['sleep', 'drag', 'thrown', 'touch']), data)
        failed = [c['name'] for c in checks if not c['ok']]
        result = {'ok': len(failed) == 0 and len(checks) > 0, 'total': len(checks),
                  'failed': failed, 'checks': checks}
        json.dump(result, open(RESULT_FILE, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
        print('DONE stage10_3 ok=', result['ok'], 'total=', result['total'], 'failed=', result['failed'])
        for c in checks:
            if not c['ok']:
                print('FAIL', c['name'], json.dumps(c['detail'], ensure_ascii=False)[:1200])
        return result['ok']


async def main():
    for attempt in range(80):
        try:
            with urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json/version', timeout=0.5) as response:
                version = json.load(response)
            break
        except Exception:
            await asyncio.sleep(0.1)
    else:
        raise RuntimeError('Chrome DevTools endpoint unavailable')
    pages = [x for x in json.load(urllib.request.urlopen(f'http://127.0.0.1:{CHROME_PORT}/json')) if x['type'] == 'page']
    return await evaluate(pages[0]['webSocketDebuggerUrl'])


if __name__ == '__main__':
    sys.exit(0 if asyncio.run(main()) else 1)
