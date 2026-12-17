// 动画时间轴播放器（Canvas 2D 桌宠，非均匀帧时长 / 循环与一次性 / 淡入淡出）。
// 时间轴查找与状态切换思路参考 Sprite Pet（MIT, Copyright (c) 2026 cixiangtao）的
// src/sprite-player.ts 与 src/behavior-machine.ts，针对 Workbench 多 Clip 资源格式适配重写。
// 详见 frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md。
import type {
  AnimationLayer,
  LoadedCharacter,
  Pet2DClipDefinition,
  ResolvedAnimationClip,
} from './types'

export interface AnimationPlayerOptions {
  /** 状态切换淡入时长 ms；0 表示硬切 */
  crossfadeMs?: number
}

interface Playhead {
  clipKey: string
  elapsedMs: number
}

/** 将 manifest 片段定义解析为包含逐帧时长的运行时片段。 */
export function resolveAnimationClip(key: string, def: Pet2DClipDefinition): ResolvedAnimationClip {
  if (!def || typeof def.file !== 'string' || !def.file) {
    throw new Error(`Clip "${key}" 缺少 file`)
  }
  if (!Number.isInteger(def.frames) || def.frames < 1) {
    throw new Error(`Clip "${key}" frames 必须为正整数`)
  }
  if (!Number.isInteger(def.cols) || def.cols < 1 || !Number.isInteger(def.rows) || def.rows < 1) {
    throw new Error(`Clip "${key}" cols/rows 必须为正整数`)
  }
  if (def.cols * def.rows < def.frames) {
    throw new Error(`Clip "${key}" 网格 ${def.cols}×${def.rows} 容量小于帧数 ${def.frames}`)
  }
  let frameDurations: number[]
  if (Array.isArray(def.durations)) {
    if (def.durations.length !== def.frames) {
      throw new Error(`Clip "${key}" durations 长度必须等于 frames (${def.frames})`)
    }
    frameDurations = def.durations.map((d, i) => {
      if (!Number.isFinite(d) || d <= 0) throw new Error(`Clip "${key}" durations[${i}] 非法`)
      return d
    })
  } else {
    if (typeof def.fps !== 'number' || !Number.isFinite(def.fps) || def.fps <= 0) {
      throw new Error(`Clip "${key}" 需要有效的 fps 或 durations`)
    }
    const frameMs = 1000 / def.fps
    frameDurations = Array.from({ length: def.frames }, () => frameMs)
  }
  const speed = def.speed === undefined ? 1 : def.speed
  if (!Number.isFinite(speed) || speed <= 0) throw new Error(`Clip "${key}" speed 必须为正数`)
  const row = def.row ?? 0
  if (!Number.isInteger(row) || row < 0 || row >= def.rows) {
    throw new Error(`Clip "${key}" row=${row} 超出图集行数 ${def.rows}`)
  }
  const totalDurationMs = frameDurations.reduce((sum, d) => sum + d, 0)
  return {
    key,
    file: def.file,
    frames: def.frames,
    cols: def.cols,
    rows: def.rows,
    loop: def.loop !== false,
    speed,
    ...(def.fallback ? { fallback: def.fallback } : {}),
    frameDurations,
    totalDurationMs,
    startIndex: row * def.cols,
    ...(def.bytes === undefined ? {} : { bytes: def.bytes }),
  }
}

/**
 * 按累计帧时长定位当前帧，支持非均匀帧时长。
 * @returns 0-based 帧索引
 */
export function getFrameIndexAt(clip: ResolvedAnimationClip, elapsedMs: number): number {
  const total = clip.totalDurationMs
  if (total <= 0) return 0
  let playhead: number
  if (clip.loop) {
    playhead = ((elapsedMs % total) + total) % total
  } else {
    playhead = Math.max(0, Math.min(elapsedMs, total - Number.EPSILON))
  }
  let cursor = 0
  for (let i = 0; i < clip.frameDurations.length; i++) {
    cursor += clip.frameDurations[i]
    if (playhead < cursor) return i
  }
  return clip.frames - 1
}

export interface PlayerSnapshot {
  clipKey: string | null
  frameIndex: number
  frameCount: number
  elapsedMs: number
  totalDurationMs: number
  loop: boolean
  speed: number
  fading: boolean
  layers: AnimationLayer[]
}

export class AnimationPlayer {
  readonly #clips: Record<string, ResolvedAnimationClip>
  readonly #crossfadeMs: number
  #current: Playhead | null = null
  #previous: Playhead | null = null
  #fadeElapsedMs = 0
  #completed = false

  constructor(character: Pick<LoadedCharacter, 'clips'>, options: AnimationPlayerOptions = {}) {
    this.#clips = character.clips
    this.#crossfadeMs = Math.max(0, options.crossfadeMs ?? 140)
  }

  get currentClipKey(): string | null {
    return this.#current?.clipKey ?? null
  }

  get isFading(): boolean {
    return this.#previous !== null && this.#fadeElapsedMs < this.#crossfadeMs
  }

  /**
   * 切换当前 Clip。重复调用同一 Clip 默认不重置进度；restart=true 强制从头播放。
   * 动画切换采用“旧帧继续显示 + 新帧淡入”的交叉淡入，避免生硬跳变。
   */
  play(clipKey: string, options: { restart?: boolean; crossfadeMs?: number } = {}): void {
    const clip = this.#clips[clipKey]
    if (!clip) throw new Error(`未知动画片段：${clipKey}`)
    if (this.#current?.clipKey === clipKey && !options.restart) return

    const fade = options.crossfadeMs ?? this.#crossfadeMs
    if (this.#current && this.#current.clipKey !== clipKey && fade > 0) {
      this.#previous = { ...this.#current }
      this.#fadeElapsedMs = 0
    } else {
      this.#previous = null
      this.#fadeElapsedMs = 0
    }
    this.#current = { clipKey, elapsedMs: 0 }
    this.#completed = false
  }

  /** 推进当前 Clip 与淡入进度。一次性 Clip 播放完后停驻末帧并标记 completed。 */
  advance(deltaMs: number): void {
    if (!this.#current) return
    const dt = Math.max(0, deltaMs)

    if (this.#previous) {
      const prevClip = this.#clips[this.#previous.clipKey]
      if (prevClip) {
        const next = this.#previous.elapsedMs + dt * prevClip.speed
        this.#previous.elapsedMs = prevClip.loop
          ? ((next % prevClip.totalDurationMs) + prevClip.totalDurationMs) % prevClip.totalDurationMs
          : Math.min(next, Math.max(0, prevClip.totalDurationMs - Number.EPSILON))
      }
      this.#fadeElapsedMs += dt
      if (this.#fadeElapsedMs >= this.#crossfadeMs) this.#previous = null
    }

    const clip = this.#clips[this.#current.clipKey]
    if (!clip) return
    const next = this.#current.elapsedMs + dt * clip.speed
    if (clip.loop) {
      this.#current.elapsedMs =
        ((next % clip.totalDurationMs) + clip.totalDurationMs) % clip.totalDurationMs
      return
    }
    if (next >= clip.totalDurationMs) {
      this.#current.elapsedMs = Math.max(0, clip.totalDurationMs - Number.EPSILON)
      this.#completed = true
    } else {
      this.#current.elapsedMs = next
    }
  }

  /** 消费“一次性 Clip 已播放完毕”事件（每次完成只返回一次 true）。 */
  takeCompleted(): boolean {
    if (!this.#completed) return false
    this.#completed = false
    return true
  }

  /** 返回当前应绘制的图层（含淡入中的上一 Clip 帧）；reducedMotion 时禁用交叉淡入。 */
  getLayers(reducedMotion = false): AnimationLayer[] {
    if (!this.#current) return []
    const currentClip = this.#clips[this.#current.clipKey]
    if (!currentClip) return []
    const layers: AnimationLayer[] = []
    if (this.#previous && !reducedMotion && this.#crossfadeMs > 0) {
      const prevClip = this.#clips[this.#previous.clipKey]
      if (prevClip) {
        layers.push({
          clipKey: this.#previous.clipKey,
          frameIndex: getFrameIndexAt(prevClip, this.#previous.elapsedMs),
          alpha: 1,
        })
        const progress = Math.max(0, Math.min(1, this.#fadeElapsedMs / this.#crossfadeMs))
        layers.push({
          clipKey: currentClip.key,
          frameIndex: getFrameIndexAt(currentClip, this.#current.elapsedMs),
          alpha: progress,
        })
        return layers
      }
    }
    layers.push({
      clipKey: currentClip.key,
      frameIndex: getFrameIndexAt(currentClip, this.#current.elapsedMs),
      alpha: 1,
    })
    return layers
  }

  getSnapshot(reducedMotion = false): PlayerSnapshot {
    const key = this.#current?.clipKey ?? null
    if (!this.#current || !key) {
      return {
        clipKey: null,
        frameIndex: 0,
        frameCount: 0,
        elapsedMs: 0,
        totalDurationMs: 0,
        loop: false,
        speed: 1,
        fading: false,
        layers: [],
      }
    }
    const clip = this.#clips[key]
    return {
      clipKey: key,
      frameIndex: clip ? getFrameIndexAt(clip, this.#current.elapsedMs) : 0,
      frameCount: clip?.frames ?? 0,
      elapsedMs: this.#current.elapsedMs,
      totalDurationMs: clip?.totalDurationMs ?? 0,
      loop: clip?.loop ?? false,
      speed: clip?.speed ?? 1,
      fading: this.isFading,
      layers: this.getLayers(reducedMotion),
    }
  }

  /** 清空播放状态（不释放图片，图片由 LoadedCharacter 管理）。 */
  reset(): void {
    this.#current = null
    this.#previous = null
    this.#fadeElapsedMs = 0
    this.#completed = false
  }
}
