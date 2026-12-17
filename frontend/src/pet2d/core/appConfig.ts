import rawConfig from '../config/manifest.json'
import type { BehaviorConfig, CharacterRegistryEntry, Pet2DAppConfig } from './types'

/** pet2d 全局配置（config/manifest.json）：默认角色、角色注册与自主行为时序。 */
export const PET2D_APP_CONFIG = rawConfig as unknown as Pet2DAppConfig

export const DEFAULT_CHARACTER = PET2D_APP_CONFIG.defaultCharacter || 'calico-cat'

export const CHARACTER_REGISTRY: Record<string, CharacterRegistryEntry> = PET2D_APP_CONFIG.characters || {}

export const DEFAULT_BEHAVIOR_CONFIG: BehaviorConfig = {
  sleepAfterMs: 30_000,
  autonomousIntervalMs: [4500, 9000],
  autonomousBehaviors: [
    { behavior: 'walk', minMs: 2400, maxMs: 4200 },
    { behavior: 'run', minMs: 1400, maxMs: 2400 },
    { behavior: 'sit', minMs: 2600, maxMs: 4200 },
    { behavior: 'groom', minMs: 2400, maxMs: 3800 },
    { behavior: 'look', minMs: 1800, maxMs: 3000 },
    { behavior: 'idle', minMs: 1500, maxMs: 2600 },
  ],
  hoverBehavior: 'look',
  nearBehavior: 'look',
  clickBehavior: 'click',
  doubleClickBehavior: 'jump',
  oneShotBehaviors: ['jump', 'paw', 'stretch', 'click'],
  transientDurationMs: {
    idle: 2000,
    walk: 3200,
    run: 2000,
    jump: 1400,
    sit: 3200,
    sleep: 6000,
    stretch: 2500,
    groom: 2600,
    look: 2500,
    click: 1100,
    paw: 1100,
    drag: 1500,
    thrown: 1500,
  },
}

/** 合并 config/manifest.json 与调用方覆盖项，得到完整行为配置。 */
export function resolveBehaviorConfig(
  overrides: Partial<BehaviorConfig> & { sleepAfterMs?: number } = {},
): BehaviorConfig {
  const base = PET2D_APP_CONFIG.behavior || {}
  const mergedTransient: Partial<Record<string, number>> = {
    ...DEFAULT_BEHAVIOR_CONFIG.transientDurationMs,
    ...(base.transientDurationMs || {}),
    ...(overrides.transientDurationMs || {}),
  }
  const autonomous = overrides.autonomousBehaviors ?? base.autonomousBehaviors ?? DEFAULT_BEHAVIOR_CONFIG.autonomousBehaviors
  const interval = overrides.autonomousIntervalMs ?? base.autonomousIntervalMs ?? DEFAULT_BEHAVIOR_CONFIG.autonomousIntervalMs
  const oneShot = overrides.oneShotBehaviors ?? base.oneShotBehaviors ?? DEFAULT_BEHAVIOR_CONFIG.oneShotBehaviors
  const sleepAfterMs = overrides.sleepAfterMs ?? base.sleepAfterMs ?? DEFAULT_BEHAVIOR_CONFIG.sleepAfterMs
  return {
    sleepAfterMs: Math.max(1000, sleepAfterMs),
    autonomousIntervalMs: [Math.max(500, interval[0]), Math.max(500, interval[1])],
    autonomousBehaviors: autonomous.map((item) => ({ ...item })),
    hoverBehavior: overrides.hoverBehavior ?? base.hoverBehavior ?? DEFAULT_BEHAVIOR_CONFIG.hoverBehavior,
    nearBehavior: overrides.nearBehavior ?? base.nearBehavior ?? DEFAULT_BEHAVIOR_CONFIG.nearBehavior,
    clickBehavior: overrides.clickBehavior ?? base.clickBehavior ?? DEFAULT_BEHAVIOR_CONFIG.clickBehavior,
    doubleClickBehavior:
      overrides.doubleClickBehavior ?? base.doubleClickBehavior ?? DEFAULT_BEHAVIOR_CONFIG.doubleClickBehavior,
    oneShotBehaviors: [...oneShot],
    transientDurationMs: mergedTransient as BehaviorConfig['transientDurationMs'],
  }
}
