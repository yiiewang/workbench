// 语义行为状态机（框架无关、无 DOM 依赖、可注入随机数保证确定性）。
// 设计继承自 Sprite Pet 的 PetBehaviorMachine（MIT, Copyright (c) 2026 cixiangtao）：
// - 事件驱动 + 时间推进
// - 指针 hover / near / click / drag / 睡眠 / 自主行为调度
// - 单一瞬时计时器（无 setTimeout / setInterval，从根源避免多个定时任务并发）
// 优先级：drag > 一次性动作(click/jump/paw/stretch) > hover(pointerInside) > near(pointerNear) >
//         resume(一次性动作结束后恢复原循环状态) > sleep > autonomous > idle
// 详见 frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md。
import { resolveBehaviorConfig } from '../core/appConfig'
import type {
  AutonomousBehaviorEntry,
  BehaviorConfig,
  PetBehavior,
  PetFacing,
} from '../core/types'

export interface BehaviorSnapshot {
  behavior: PetBehavior
  facing: PetFacing
  /** 当前行为开始时的单调时间戳（ms） */
  since: number
  lookX: number
  lookY: number
  pressed: boolean
  dragging: boolean
  pointerInside: boolean
  /** 鼠标是否处于宠物附近（用于靠近时转头/张望） */
  pointerNear: boolean
  autonomous: boolean
  paused: boolean
  sleeping: boolean
  /** 是否处于有时限的瞬时/自主/手动行为中 */
  transient: boolean
  /** 正在播放的一次性动作结束后计划恢复的循环行为（无则为 null） */
  resumeBehavior: PetBehavior | null
  /** 每次启动新的瞬时行为（含重复点击/动作覆盖）时递增，用于宿主重启同一 Clip 的播放 */
  actionId: number
}

export type BehaviorEvent =
  | { type: 'pointer-enter' }
  | { type: 'pointer-leave' }
  | { type: 'pointer-move'; lookX: number; lookY: number; velocityX?: number }
  | { type: 'pointer-near'; lookX: number; lookY: number; velocityX?: number }
  | { type: 'pointer-far' }
  | { type: 'pointer-down' }
  | { type: 'pointer-up' }
  | { type: 'click'; durationMs?: number }
  | { type: 'double-click'; durationMs?: number }
  | { type: 'drag-start'; facing?: PetFacing }
  | { type: 'drag-end' }
  | { type: 'trigger'; behavior: PetBehavior; durationMs?: number }
  | { type: 'clip-finished' }
  | { type: 'activity' }

export interface BehaviorControllerOptions {
  config?: Partial<BehaviorConfig>
  random?: () => number
  startedAt?: number
  facing?: PetFacing
  autonomous?: boolean
  paused?: boolean
}

const clampUnit = (value: number): number => Math.max(-1, Math.min(1, value))

/** 内置兜底的一次性行为（即使配置遗漏也会按一次性处理）。 */
const ONE_SHOT_FALLBACK: readonly PetBehavior[] = ['jump', 'paw', 'stretch', 'click']

/** 一次性动作结束后可恢复的循环行为（sleep 不恢复，点击/唤醒应保持醒来）。 */
const RESUME_BEHAVIORS: ReadonlySet<PetBehavior> = new Set<PetBehavior>([
  'idle',
  'walk',
  'run',
  'sit',
  'groom',
  'look',
])

interface ResumeState {
  behavior: PetBehavior
  until: number
}

export class PetBehaviorController {
  #config: BehaviorConfig
  readonly #random: () => number
  #behavior: PetBehavior = 'idle'
  #since: number
  #facing: PetFacing
  #lookX = 0
  #lookY = 0
  #pressed = false
  #dragging = false
  #pointerInside = false
  #pointerNear = false
  #autonomous: boolean
  #paused: boolean
  #pausedAt = 0
  #lastInteractionAt: number
  #transientUntil: number | undefined
  #resume: ResumeState | null = null
  #nextAutonomousAt: number
  #actionId = 0
  #now: number

  constructor(options: BehaviorControllerOptions = {}) {
    this.#config = this.#normalizeConfig(options.config ?? {})
    this.#random = options.random ?? Math.random
    const startedAt = options.startedAt ?? 0
    this.#now = startedAt
    this.#since = startedAt
    this.#lastInteractionAt = startedAt
    this.#facing = options.facing ?? 'left'
    this.#autonomous = options.autonomous !== false
    this.#paused = options.paused === true
    this.#pausedAt = this.#paused ? startedAt : 0
    this.#nextAutonomousAt = this.#scheduleNextAutonomous(startedAt)
  }

  #normalizeConfig(partial: Partial<BehaviorConfig>): BehaviorConfig {
    const base = resolveBehaviorConfig(partial)
    return {
      ...base,
      autonomousIntervalMs: [Math.max(500, base.autonomousIntervalMs[0]), Math.max(500, base.autonomousIntervalMs[1])],
      transientDurationMs: { ...base.transientDurationMs },
    }
  }

  get config(): Readonly<BehaviorConfig> {
    return this.#config
  }

  /** 应用一个外部/宿主事件并推进到当前时刻。 */
  dispatch(event: BehaviorEvent, now: number): BehaviorSnapshot {
    this.#now = now
    if (this.#paused) {
      // 暂停时保持行为/计时冻结，但继续同步指针位置标志，确保恢复时状态正确
      switch (event.type) {
        case 'pointer-enter':
          this.#pointerInside = true
          break
        case 'pointer-leave':
          this.#pointerInside = false
          if (!this.#pointerNear) {
            this.#lookX = 0
            this.#lookY = 0
          }
          break
        case 'pointer-move':
          this.#lookX = clampUnit(event.lookX)
          this.#lookY = clampUnit(event.lookY)
          if (event.velocityX !== undefined && Math.abs(event.velocityX) > 0.01) {
            this.#facing = event.velocityX < 0 ? 'left' : 'right'
          }
          break
        case 'pointer-near':
          this.#pointerNear = true
          this.#lookX = clampUnit(event.lookX)
          this.#lookY = clampUnit(event.lookY)
          if (event.velocityX !== undefined && Math.abs(event.velocityX) > 0.01) {
            this.#facing = event.velocityX < 0 ? 'left' : 'right'
          }
          break
        case 'pointer-far':
          this.#pointerNear = false
          if (!this.#pointerInside) {
            this.#lookX = 0
            this.#lookY = 0
          }
          break
        case 'pointer-down':
          this.#pressed = true
          break
        case 'pointer-up':
          this.#pressed = false
          break
        default:
          break
      }
      return this.#snapshot(now)
    }

    switch (event.type) {
      case 'pointer-enter':
        this.#pointerInside = true
        this.#recordActivity(now)
        break
      case 'pointer-leave':
        this.#pointerInside = false
        if (!this.#pointerNear) {
          this.#lookX = 0
          this.#lookY = 0
        }
        break
      case 'pointer-move':
        this.#lookX = clampUnit(event.lookX)
        this.#lookY = clampUnit(event.lookY)
        if (event.velocityX !== undefined && Math.abs(event.velocityX) > 0.01) {
          this.#facing = event.velocityX < 0 ? 'left' : 'right'
        }
        this.#recordActivity(now)
        break
      case 'pointer-near': {
        const wasNear = this.#pointerNear
        this.#pointerNear = true
        this.#lookX = clampUnit(event.lookX)
        this.#lookY = clampUnit(event.lookY)
        if (event.velocityX !== undefined && Math.abs(event.velocityX) > 0.01) {
          this.#facing = event.velocityX < 0 ? 'left' : 'right'
        }
        if (!wasNear) this.#recordActivity(now)
        break
      }
      case 'pointer-far':
        this.#pointerNear = false
        if (!this.#pointerInside) {
          this.#lookX = 0
          this.#lookY = 0
        }
        this.#recordActivity(now)
        break
      case 'pointer-down':
        this.#pressed = true
        this.#recordActivity(now)
        break
      case 'pointer-up':
        this.#pressed = false
        this.#recordActivity(now)
        break
      case 'click':
        if (!this.#dragging) {
          this.#startTransient(this.#config.clickBehavior, now, event.durationMs)
        }
        this.#recordActivity(now)
        break
      case 'double-click':
        if (!this.#dragging) {
          this.#startTransient(this.#config.doubleClickBehavior, now, event.durationMs)
        }
        this.#recordActivity(now)
        break
      case 'drag-start':
        this.#dragging = true
        if (event.facing) this.#facing = event.facing
        this.#transientUntil = undefined
        this.#resume = null
        this.#recordActivity(now)
        this.#transition('drag', now)
        break
      case 'drag-end':
        this.#dragging = false
        this.#pressed = false
        this.#recordActivity(now)
        break
      case 'trigger':
        this.#startTransient(event.behavior, now, event.durationMs)
        this.#recordActivity(now)
        break
      case 'clip-finished':
        // 一次性 Clip 播放完毕时提前结束对应瞬时行为；循环 Clip 不会触发该事件
        if (!this.#dragging && this.#transientUntil !== undefined && this.#isOneShot(this.#behavior)) {
          this.#transientUntil = undefined
        }
        break
      case 'activity':
        this.#recordActivity(now)
        break
    }
    return this.tick(now)
  }

  /** 推进自主行为/睡眠/瞬时行为计时，并返回最新快照。 */
  tick(now: number): BehaviorSnapshot {
    this.#now = now
    if (this.#paused) return this.#snapshot(now)

    if (this.#dragging) return this.#transition('drag', now)

    if (this.#transientUntil !== undefined) {
      if (now < this.#transientUntil) {
        // 鼠标悬停在宠物上时优先打断定时/自主循环行为（walk/sit/idle 等），立即看向鼠标；
        // 正在播放的点击/跳跃/伸爪等一次性动作仍先播放完。
        if (this.#pointerInside && !this.#isOneShot(this.#behavior)) {
          this.#transientUntil = undefined
          this.#resume = null
        } else {
          return this.#snapshot(now)
        }
      } else {
        this.#transientUntil = undefined
      }
    }

    if (this.#pointerInside) {
      this.#resume = null
      return this.#transition(this.#config.hoverBehavior, now)
    }
    if (this.#pointerNear) {
      this.#resume = null
      return this.#transition(this.#config.nearBehavior, now)
    }

    // 一次性动作结束后，如原循环状态仍在有效期内则恢复（“恢复原状态”）
    if (this.#resume) {
      const resume = this.#resume
      this.#resume = null
      if (now < resume.until) {
        this.#transientUntil = resume.until
        return this.#transition(resume.behavior, now)
      }
    }

    if (now - this.#lastInteractionAt >= this.#config.sleepAfterMs) {
      return this.#transition('sleep', now)
    }

    if (
      this.#autonomous &&
      now >= this.#nextAutonomousAt &&
      this.#config.autonomousBehaviors.length > 0
    ) {
      const entry = this.#pickAutonomous()
      if (entry) {
        const duration = entry.minMs + (entry.maxMs - entry.minMs) * this.#random()
        this.#startTransient(entry.behavior, now, duration)
      }
      this.#nextAutonomousAt = this.#scheduleNextAutonomous(now)
      return this.#snapshot(now)
    }

    return this.#transition('idle', now)
  }

  /** 手动触发语义行为（测试页按钮 / 外部事件）。 */
  trigger(behavior: PetBehavior, now: number, durationMs?: number): BehaviorSnapshot {
    return this.dispatch({ type: 'trigger', behavior, ...(durationMs === undefined ? {} : { durationMs }) }, now)
  }

  setAutonomous(enabled: boolean, now: number): BehaviorSnapshot {
    this.#now = now
    this.#autonomous = enabled
    if (enabled) this.#nextAutonomousAt = this.#scheduleNextAutonomous(now)
    return this.#snapshot(now)
  }

  setPaused(paused: boolean, now: number): BehaviorSnapshot {
    this.#now = now
    if (paused === this.#paused) return this.#snapshot(now)
    if (paused) {
      this.#paused = true
      this.#pausedAt = now
    } else {
      const delta = Math.max(0, now - this.#pausedAt)
      this.#since += delta
      this.#lastInteractionAt += delta
      this.#nextAutonomousAt += delta
      if (this.#transientUntil !== undefined) this.#transientUntil += delta
      if (this.#resume) this.#resume = { behavior: this.#resume.behavior, until: this.#resume.until + delta }
      this.#paused = false
    }
    return this.#snapshot(now)
  }

  setFacing(facing: PetFacing): BehaviorSnapshot {
    this.#facing = facing
    return this.#snapshot(this.#now)
  }

  setSleepAfterMs(ms: number): void {
    if (!Number.isFinite(ms)) return
    this.#config = { ...this.#config, sleepAfterMs: Math.max(1000, ms) }
  }

  /** 唤醒/重置无操作计时（不改变正在进行的瞬时行为）。 */
  wake(now: number): BehaviorSnapshot {
    return this.dispatch({ type: 'activity' }, now)
  }

  get snapshot(): BehaviorSnapshot {
    return this.#snapshot(this.#now)
  }

  #isOneShot(behavior: PetBehavior): boolean {
    if (this.#config.oneShotBehaviors.includes(behavior)) return true
    return ONE_SHOT_FALLBACK.includes(behavior)
  }

  #recordActivity(now: number): void {
    this.#lastInteractionAt = now
    this.#nextAutonomousAt = this.#scheduleNextAutonomous(now)
  }

  #scheduleNextAutonomous(now: number): number {
    const [minRaw, maxRaw] = this.#config.autonomousIntervalMs
    const minimum = Math.max(0, Math.min(minRaw, maxRaw))
    const maximum = Math.max(minimum, Math.max(minRaw, maxRaw))
    return now + minimum + (maximum - minimum) * this.#random()
  }

  #pickAutonomous(): AutonomousBehaviorEntry | undefined {
    const list = this.#config.autonomousBehaviors.filter((item) => item.maxMs > 0)
    if (list.length === 0) return undefined
    const totalWeight = list.reduce((sum, item) => sum + (item.weight && item.weight > 0 ? item.weight : 1), 0)
    let cursor = this.#random() * totalWeight
    for (const item of list) {
      cursor -= item.weight && item.weight > 0 ? item.weight : 1
      if (cursor <= 0) return item
    }
    return list[list.length - 1]
  }

  #startTransient(behavior: PetBehavior, now: number, durationMs?: number): void {
    this.#actionId += 1
    const fallbackDuration = this.#config.transientDurationMs[behavior] ?? 1500
    const duration = Math.max(0, durationMs ?? fallbackDuration)
    if (this.#isOneShot(behavior)) {
      // 保存被一次性动作打断的循环状态（连续两个一次性动作时保留最初保存的 resume）
      if (!this.#isOneShot(this.#behavior)) {
        if (this.#transientUntil !== undefined && RESUME_BEHAVIORS.has(this.#behavior)) {
          this.#resume = { behavior: this.#behavior, until: this.#transientUntil }
        } else {
          this.#resume = null
        }
      }
    } else {
      this.#resume = null
    }
    this.#transientUntil = now + duration
    this.#transition(behavior, now)
  }

  #transition(behavior: PetBehavior, now: number): BehaviorSnapshot {
    if (behavior !== this.#behavior) {
      this.#behavior = behavior
      this.#since = now
    }
    return this.#snapshot(now)
  }

  #snapshot(now: number): BehaviorSnapshot {
    return {
      behavior: this.#behavior,
      facing: this.#facing,
      since: this.#since,
      lookX: this.#lookX,
      lookY: this.#lookY,
      pressed: this.#pressed,
      dragging: this.#dragging,
      pointerInside: this.#pointerInside,
      pointerNear: this.#pointerNear,
      autonomous: this.#autonomous,
      paused: this.#paused,
      sleeping: this.#behavior === 'sleep' || now - this.#lastInteractionAt >= this.#config.sleepAfterMs,
      transient: this.#transientUntil !== undefined,
      resumeBehavior: this.#resume?.behavior ?? null,
      actionId: this.#actionId,
    }
  }
}
