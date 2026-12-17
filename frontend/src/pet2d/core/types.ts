// Workbench 独立 2D 桌宠模块（pet2d）公共类型。
// 设计目标：素材/动画数据（manifest）与行为/渲染逻辑解耦，角色可通过 assets/<id>/manifest.json 独立替换。

export const PET_BEHAVIORS = [
  'idle',
  'walk',
  'run',
  'jump',
  'sit',
  'sleep',
  'stretch',
  'groom',
  'look',
  'click',
  'paw',
  'drag',
  'thrown',
] as const

export type PetBehavior = (typeof PET_BEHAVIORS)[number]

export type PetFacing = 'left' | 'right'

export interface Pet2DClipDefinition {
  /** 图集文件名（相对角色目录） */
  file: string
  /** 帧数 */
  frames: number
  /** 图集列数 */
  cols: number
  /** 图集行数 */
  rows: number
  /** 固定帧率（与 durations 二选一） */
  fps?: number
  /** 逐帧显示时长 ms（非均匀时间轴；优先级高于 fps） */
  durations?: number[]
  /** 是否循环 */
  loop: boolean
  /** 播放速度倍率（默认 1） */
  speed?: number
  /** 多行图集中的行起点（Codex/Sprite Pet 8×9 图集使用；单 Clip 图集省略） */
  row?: number
  /** 播放结束后可回退的 Clip key（可选） */
  fallback?: string
  /** 元信息（不影响播放） */
  duration?: number
  width?: number
  height?: number
  bytes?: number
}

export interface Pet2DManifest {
  version: number
  id: string
  displayName: string
  description?: string
  source?: string
  license?: string
  /** 单帧像素尺寸；可为正方形单值或 [宽, 高] */
  frameSize: number | [number, number]
  /** 素材默认朝向（渲染器仅在 facing 与默认朝向不同时水平翻转） */
  defaultFacing?: PetFacing
  /** 语义行为 -> Clip key 别名（如 click -> paw） */
  aliases?: Record<string, string>
  clips: Record<string, Pet2DClipDefinition>
  /** 可选：素材总体积（字节） */
  totalBytes?: number
}

/** 校验并归一化后的动画片段（供 AnimationPlayer / SpriteRenderer 消费） */
export interface ResolvedAnimationClip {
  key: string
  file: string
  frames: number
  cols: number
  rows: number
  loop: boolean
  speed: number
  fallback?: string
  /** 每帧精确时长 ms */
  frameDurations: number[]
  totalDurationMs: number
  /** 该 Clip 在图集中的首帧索引（多行图集按 row * cols 计算） */
  startIndex: number
  bytes?: number
}

export interface LoadedCharacter {
  manifest: Pet2DManifest
  label: string
  sourceLabel: string
  isExternal: boolean
  frameWidth: number
  frameHeight: number
  defaultFacing: PetFacing
  clips: Record<string, ResolvedAnimationClip>
  images: Map<string, HTMLImageElement>
  clipCount: number
  totalFrames: number
  totalBytes: number
  /** 释放图片/对象 URL 与内部引用（幂等） */
  dispose: () => void
}

export interface CharacterRegistryEntry {
  label: string
  note?: string
}

export interface CharacterRegistry {
  version: number
  defaultCharacter: string
  characters: Record<string, CharacterRegistryEntry>
}

export interface AutonomousBehaviorEntry {
  behavior: PetBehavior
  minMs: number
  maxMs: number
  weight?: number
}

export interface BehaviorConfig {
  sleepAfterMs: number
  autonomousIntervalMs: readonly [number, number]
  autonomousBehaviors: readonly AutonomousBehaviorEntry[]
  /** 鼠标悬停在宠物上时的行为（默认 look） */
  hoverBehavior: PetBehavior
  /** 鼠标靠近但未悬停在宠物上时的行为（默认 look） */
  nearBehavior: PetBehavior
  clickBehavior: PetBehavior
  doubleClickBehavior: PetBehavior
  oneShotBehaviors: readonly PetBehavior[]
  transientDurationMs: Partial<Record<PetBehavior, number>>
}

export interface Pet2DAppConfig {
  version: number
  defaultCharacter: string
  characters: Record<string, CharacterRegistryEntry>
  behavior: Partial<BehaviorConfig> & {
    transientDurationMs?: Partial<Record<PetBehavior, number>>
  }
}

export interface AnimationLayer {
  clipKey: string
  frameIndex: number
  /** 0..1，多层叠加时用于淡入过渡 */
  alpha: number
}

export interface CharacterMeta {
  id: string
  label: string
  displayName: string
  description?: string
  source?: string
  license?: string
  external: boolean
  clipCount: number
  totalFrames: number
  totalBytes: number
  clipKeys: string[]
  frameWidth: number
  frameHeight: number
}

export interface Pet2DDiagnostics {
  /** 实际调用 requestAnimationFrame 的次数 */
  rafRequests: number
  /** rAF 回调执行次数 */
  rafTicks: number
  /** Canvas 实际绘制次数（含 fallback） */
  renderCalls: number
  /** 因图层/视线等签名未变化而跳过的重复绘制次数 */
  skippedRenders: number
  /** 加载失败时绘制 fallback 占位图的次数 */
  fallbackRenders: number
  /** 停止 rAF 循环的次数 */
  stopLoopCalls: number
  /** 页面隐藏暂停次数 */
  visibilityHiddenCount: number
  /** 页面恢复次数 */
  visibilityVisibleCount: number
  /** 成功加载角色次数 */
  charactersLoaded: number
  /** 释放旧角色资源次数 */
  charactersDisposed: number
  /** 加载失败次数（含保持旧角色的失败切换） */
  loadErrors: number
  /** 是否持有未执行的 rAF */
  activeRaf: boolean
  /** 逻辑循环是否处于运行状态 */
  loopActive: boolean
  /** 尚未完成的加载请求数量 */
  pendingLoads: number
  /** 当前 Canvas 设备像素比（上限 2） */
  dpr: number
  /** 当前 Canvas CSS 逻辑尺寸 */
  rendererSize: number
}

export interface Pet2DSnapshot {
  ready: boolean
  characterId: string | null
  label: string
  external: boolean
  behavior: PetBehavior
  facing: PetFacing
  clipKey: string | null
  frameIndex: number
  frameCount: number
  frameDurationsMs: number[]
  clipElapsedMs: number
  clipTotalMs: number
  clipLoop: boolean
  clipSpeed: number
  fading: boolean
  layers: AnimationLayer[]
  running: boolean
  paused: boolean
  docHidden: boolean
  autonomous: boolean
  dragging: boolean
  pointerInside: boolean
  pointerNear: boolean
  pressed: boolean
  lookX: number
  lookY: number
  resumeBehavior: PetBehavior | null
  sleepAfterMs: number
  crossfadeMs: number
  fallback: boolean
  error: string | null
  meta: CharacterMeta | null
  diagnostics: Pet2DDiagnostics
}
