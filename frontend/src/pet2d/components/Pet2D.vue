<script setup lang="ts">
// 独立 2D 桌宠组件：组合 SpriteLoader / AnimationPlayer / SpriteRenderer /
// PetBehaviorController / PetInteractionController，提供完整生命周期、页面隐藏暂停、
// 加载失败 fallback、重复绘制跳过、诊断计数与资源释放。
// 本组件不依赖业务模块，可单独在测试页使用，也可由正式 PetLayer 以 controlled 受控模式驱动渲染。
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { AnimationPlayer } from '../core/AnimationPlayer'
import { DEFAULT_CHARACTER, resolveBehaviorConfig } from '../core/appConfig'
import { SpriteLoader } from '../core/SpriteLoader'
import { SpriteRenderer } from '../core/SpriteRenderer'
import {
  PetBehaviorController,
  type BehaviorEvent,
  type BehaviorSnapshot,
} from '../behavior/PetBehaviorController'
import { PetInteractionController } from '../interaction/PetInteractionController'
import type {
  CharacterMeta,
  LoadedCharacter,
  Pet2DDiagnostics,
  Pet2DSnapshot,
  PetBehavior,
  PetFacing,
} from '../core/types'

type SourceState =
  | { kind: 'builtin'; id: string }
  | { kind: 'files'; manifestFile: File; sheetFile: File }
  | { kind: 'url'; url: string }

const props = withDefaults(
  defineProps<{
    /** 内置角色 id（src/pet2d/assets/<id>/manifest.json）；为空时用 config 默认角色 */
    character?: string
    /** 画布 CSS 逻辑尺寸（正方形） */
    size?: number
    /** 是否开启自主行为调度 */
    autonomous?: boolean
    /** 暂停：冻结动画、计时与自主行为 */
    paused?: boolean
    /** 无操作进入睡眠的时长（ms） */
    sleepAfterMs?: number
    /** 动画状态切换淡入时长（ms） */
    crossfadeMs?: number
    /** 覆盖系统 prefers-reduced-motion（未设置时跟随系统） */
    reducedMotion?: boolean
    /** 拖拽判定阈值（px） */
    dragThresholdPx?: number
    /** 鼠标靠近宠物外接矩形的感应半径（px），用于靠近时转头/张望；0 关闭 */
    proximityRadius?: number
    /** 受控模式：由宿主（如正式 PetLayer）驱动行为状态/朝向/视线/按压，内部不创建行为机与指针监听，避免双重控制 */
    controlled?: boolean
    /** 受控行为状态（controlled=true 时生效） */
    behavior?: PetBehavior
    /** 受控朝向；未设置时使用素材 defaultFacing */
    facing?: PetFacing
    /** 受控视线向量（-1..1） */
    lookX?: number
    lookY?: number
    /** 受控按压状态 */
    pressed?: boolean
    /** 是否自动加载默认内置角色；宿主自行控制加载时可设为 false */
    autoLoad?: boolean
  }>(),
  {
    character: '',
    size: 200,
    autonomous: true,
    paused: false,
    sleepAfterMs: 30_000,
    crossfadeMs: 140,
    reducedMotion: undefined,
    dragThresholdPx: 4,
    proximityRadius: 140,
    controlled: false,
    behavior: 'idle',
    facing: undefined,
    lookX: 0,
    lookY: 0,
    pressed: false,
    autoLoad: true,
  },
)

const emit = defineEmits<{
  (e: 'ready', meta: CharacterMeta): void
  (e: 'state', behavior: PetBehavior, snapshot: BehaviorSnapshot): void
  (e: 'error', message: string): void
  (e: 'dragstart'): void
  (e: 'drag', delta: { dx: number; dy: number }): void
  (e: 'dragend'): void
  (e: 'click'): void
  (e: 'doubleclick'): void
  (e: 'unload'): void
}>()

const rootEl = ref<HTMLDivElement | null>(null)
const canvasEl = ref<HTMLCanvasElement | null>(null)
const ready = ref(false)
const errorMessage = ref<string | null>(null)
const currentMeta = ref<CharacterMeta | null>(null)
const currentBehavior = ref<PetBehavior>('idle')
const dragging = ref(false)
const documentHidden = ref(false)
const systemReducedMotion = ref(false)

const rootStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
}))

let disposed = false
let generation = 0
let loader: SpriteLoader | null = null
let character: LoadedCharacter | null = null
let player: AnimationPlayer | null = null
let controller: PetBehaviorController | null = null
let renderer: SpriteRenderer | null = null
let interaction: PetInteractionController | null = null
let lastSource: SourceState | null = null
let lastSnapshot: BehaviorSnapshot | null = null
let lastBehavior: PetBehavior | null = null
let lastActionId = -1
let lastClipKey: string | null = null
let lastRenderSignature = ''
let fallbackActive = false
let clockMs = 0
let lastTs: number | null = null
let frameHandle = 0
let loopActive = false
let motionQuery: MediaQueryList | null = null
const pendingLoaders = new Set<SpriteLoader>()

const diag = {
  rafRequests: 0,
  rafTicks: 0,
  renderCalls: 0,
  skippedRenders: 0,
  fallbackRenders: 0,
  stopLoopCalls: 0,
  visibilityHiddenCount: 0,
  visibilityVisibleCount: 0,
  charactersLoaded: 0,
  charactersDisposed: 0,
  loadErrors: 0,
}

function buildDiagnostics(): Pet2DDiagnostics {
  return {
    ...diag,
    activeRaf: frameHandle !== 0,
    loopActive,
    pendingLoads: pendingLoaders.size,
    dpr: renderer?.dpr ?? 1,
    rendererSize: renderer?.size ?? props.size,
  }
}

function effectiveReducedMotion(): boolean {
  return props.reducedMotion ?? systemReducedMotion.value
}

function shouldRun(): boolean {
  return !disposed && ready.value && !props.paused && !documentHidden.value
}

function metaFromCharacter(ch: LoadedCharacter): CharacterMeta {
  return {
    id: ch.manifest.id,
    label: ch.label,
    displayName: ch.manifest.displayName,
    ...(ch.manifest.description ? { description: ch.manifest.description } : {}),
    ...(ch.manifest.source ? { source: ch.manifest.source } : {}),
    ...(ch.manifest.license ? { license: ch.manifest.license } : {}),
    external: ch.isExternal,
    clipCount: ch.clipCount,
    totalFrames: ch.totalFrames,
    totalBytes: ch.totalBytes,
    clipKeys: Object.keys(ch.clips),
    frameWidth: ch.frameWidth,
    frameHeight: ch.frameHeight,
  }
}

function emptyBehaviorSnapshot(): BehaviorSnapshot {
  return {
    behavior: 'idle',
    facing: 'left',
    since: 0,
    lookX: 0,
    lookY: 0,
    pressed: false,
    dragging: false,
    pointerInside: false,
    pointerNear: false,
    autonomous: props.autonomous,
    paused: props.paused,
    sleeping: false,
    transient: false,
    resumeBehavior: null,
    actionId: 0,
  }
}

function controlledBehavior(): PetBehavior {
  return props.behavior ?? 'idle'
}

function controlledFacing(): PetFacing {
  return props.facing ?? character?.defaultFacing ?? 'left'
}

function controlledSnapshot(): BehaviorSnapshot {
  const behavior = controlledBehavior()
  return {
    behavior,
    facing: controlledFacing(),
    since: 0,
    lookX: Math.max(-1, Math.min(1, props.lookX ?? 0)),
    lookY: Math.max(-1, Math.min(1, props.lookY ?? 0)),
    pressed: props.pressed === true,
    dragging: behavior === 'drag',
    pointerInside: false,
    pointerNear: false,
    autonomous: false,
    paused: props.paused,
    sleeping: behavior === 'sleep',
    transient: false,
    resumeBehavior: null,
    actionId: 0,
  }
}

function resolveClipKey(ch: LoadedCharacter, behavior: PetBehavior): string | null {
  const pick = (candidate: string | undefined): string | null => {
    if (!candidate) return null
    if (ch.clips[candidate]) return candidate
    const alias = ch.manifest.aliases?.[candidate]
    if (alias && ch.clips[alias]) return alias
    return null
  }
  return pick(behavior) ?? pick(ch.manifest.aliases?.[behavior]) ?? pick('idle') ?? Object.keys(ch.clips)[0] ?? null
}

function stopLoop(): void {
  if (frameHandle) {
    cancelAnimationFrame(frameHandle)
    frameHandle = 0
    diag.stopLoopCalls += 1
  }
  loopActive = false
  lastTs = null
}

function scheduleFrame(): void {
  if (disposed || frameHandle || !shouldRun()) return
  loopActive = true
  diag.rafRequests += 1
  frameHandle = requestAnimationFrame(frame)
}

function syncLoop(): void {
  if (shouldRun()) scheduleFrame()
  else stopLoop()
}

function syncPlayback(snap: BehaviorSnapshot, force = false): void {
  if (!character || !player) return
  const behavior = snap.behavior
  const clipKey = resolveClipKey(character, behavior)
  if (!clipKey) return
  const behaviorChanged = behavior !== lastBehavior
  const actionChanged = snap.actionId !== lastActionId
  if (clipKey !== lastClipKey || behaviorChanged || actionChanged || force) {
    player.play(clipKey, { restart: behaviorChanged || actionChanged || force })
    lastClipKey = clipKey
    lastActionId = snap.actionId
  }
  if (behaviorChanged) {
    lastBehavior = behavior
    currentBehavior.value = behavior
    emit('state', behavior, snap)
  }
}

function renderNow(force = false): void {
  if (!character || !renderer || !player) return
  if (!props.controlled && !controller) return
  const snap = props.controlled ? controlledSnapshot() : (lastSnapshot ?? controller?.snapshot ?? emptyBehaviorSnapshot())
  const reduced = effectiveReducedMotion()
  const layers = player.getLayers(reduced)
  // 仅当实际可见帧/淡入透明度/朝向/视线/按压/尺寸变化时才重绘，降低空闲与低帧率动画的绘制开销
  const signature =
    `${character.manifest.id}|${props.size}|${reduced ? 1 : 0}|${snap.facing}|` +
    `${snap.lookX.toFixed(3)}|${snap.lookY.toFixed(3)}|${snap.pressed ? 1 : 0}|` +
    layers.map((layer) => `${layer.clipKey}:${layer.frameIndex}:${layer.alpha.toFixed(3)}`).join(',')
  if (!force && signature === lastRenderSignature) {
    diag.skippedRenders += 1
    return
  }
  lastRenderSignature = signature
  fallbackActive = false
  diag.renderCalls += 1
  renderer.render(
    character,
    layers,
    { facing: snap.facing, lookX: snap.lookX, lookY: snap.lookY, pressed: snap.pressed },
    { reducedMotion: reduced },
  )
}

function renderFallbackNow(): void {
  if (!renderer) return
  lastRenderSignature = 'fallback'
  fallbackActive = true
  diag.fallbackRenders += 1
  diag.renderCalls += 1
  renderer.renderFallback('素材加载失败')
}

function advanceSimulation(dtMs: number): void {
  if (!player || !character) return
  clockMs += dtMs
  if (props.controlled) {
    // 受控模式：语义状态由宿主（PetLayer）驱动，这里只推进动画时间轴；
    // 一次性 Clip 播完后若 manifest 声明了 fallback 且宿主尚未切换行为，则自动淡入 fallback Clip（否则停驻末帧）。
    player.advance(dtMs)
    if (player.takeCompleted()) {
      const currentKey = player.currentClipKey
      const clip = currentKey ? character.clips[currentKey] : undefined
      const fallbackKey = clip?.fallback
      if (fallbackKey && character.clips[fallbackKey] && fallbackKey !== currentKey) {
        player.play(fallbackKey, { crossfadeMs: props.crossfadeMs })
        lastClipKey = fallbackKey
      }
    }
    return
  }
  if (!controller) return
  let snap = controller.tick(clockMs)
  lastSnapshot = snap
  syncPlayback(snap)
  player.advance(dtMs)
  if (player.takeCompleted()) {
    snap = controller.dispatch({ type: 'clip-finished' }, clockMs)
    lastSnapshot = snap
    syncPlayback(snap)
  }
}

function frame(ts: number): void {
  frameHandle = 0
  loopActive = false
  if (!shouldRun() || !character || !player || !renderer || (!props.controlled && !controller)) return
  diag.rafTicks += 1
  if (lastTs === null) lastTs = ts
  const dt = Math.max(0, Math.min(100, ts - lastTs))
  lastTs = ts
  advanceSimulation(dt)
  renderNow()
  if (shouldRun()) scheduleFrame()
}

function dispatchToController(event: BehaviorEvent): void {
  if (props.controlled) return
  if (!controller || !ready.value) return
  lastSnapshot = controller.dispatch(event, clockMs)
  if (props.paused) return
  syncPlayback(lastSnapshot)
  renderNow()
}

function disposeCharacterResources(): void {
  stopLoop()
  if (character) diag.charactersDisposed += 1
  loader?.dispose()
  loader = null
  character?.dispose()
  character = null
  player?.reset()
  player = null
  controller = null
  lastSnapshot = null
  lastBehavior = null
  lastActionId = -1
  lastClipKey = null
  lastRenderSignature = ''
  fallbackActive = false
  clockMs = 0
  lastTs = null
  ready.value = false
  currentBehavior.value = 'idle'
  currentMeta.value = null
  errorMessage.value = null
  dragging.value = false
}

function applyLoaded(loaded: LoadedCharacter, source: SourceState): CharacterMeta {
  character = loaded
  lastSource = source
  lastBehavior = null
  lastActionId = -1
  lastClipKey = null
  lastRenderSignature = ''
  fallbackActive = false
  player = new AnimationPlayer(loaded, { crossfadeMs: props.crossfadeMs })
  clockMs = 0
  lastTs = null
  if (props.controlled) {
    controller = null
    lastBehavior = null
    lastActionId = -1
    lastClipKey = null
    lastSnapshot = controlledSnapshot()
    currentBehavior.value = lastSnapshot.behavior
  } else {
    controller = new PetBehaviorController({
      config: resolveBehaviorConfig({ sleepAfterMs: props.sleepAfterMs }),
      startedAt: 0,
      facing: loaded.defaultFacing,
      autonomous: props.autonomous,
      paused: props.paused,
    })
    lastSnapshot = controller.snapshot
    currentBehavior.value = lastSnapshot.behavior
  }
  const meta = metaFromCharacter(loaded)
  currentMeta.value = meta
  errorMessage.value = null
  ready.value = true
  diag.charactersLoaded += 1
  renderer?.resize(props.size)
  if (props.controlled) syncPlayback(controlledSnapshot(), true)
  else syncPlayback(lastSnapshot, true)
  renderNow(true)
  emit('ready', meta)
  syncLoop()
  return meta
}

async function loadFromSource(source: SourceState): Promise<CharacterMeta | null> {
  if (disposed) return null
  generation += 1
  const gen = generation
  errorMessage.value = null
  const nextLoader = new SpriteLoader()
  pendingLoaders.add(nextLoader)
  try {
    let loaded: LoadedCharacter
    if (source.kind === 'builtin') loaded = await nextLoader.loadCharacter(source.id)
    else if (source.kind === 'files') loaded = await nextLoader.loadCodexFiles(source.manifestFile, source.sheetFile)
    else loaded = await nextLoader.loadCodexFromUrl(source.url)
    pendingLoaders.delete(nextLoader)
    if (disposed || gen !== generation) {
      loaded.dispose()
      nextLoader.dispose()
      return null
    }
    // 只有新素材加载成功后才释放旧角色，避免切换失败导致桌宠消失
    disposeCharacterResources()
    loader = nextLoader
    return applyLoaded(loaded, source)
  } catch (err) {
    pendingLoaders.delete(nextLoader)
    nextLoader.dispose()
    if (disposed || gen !== generation) return null
    const message = err instanceof Error ? err.message : String(err)
    errorMessage.value = message
    diag.loadErrors += 1
    emit('error', message)
    if (!character || !ready.value) {
      // 初始加载失败：清理并绘制主题色矢量 fallback，避免空白破图
      ready.value = false
      currentMeta.value = null
      currentBehavior.value = 'idle'
      lastSnapshot = null
      lastSource = source
      stopLoop()
      renderFallbackNow()
    } else {
      // 切换角色失败：保留旧角色继续运行，仅显示错误提示
      syncLoop()
    }
    return null
  }
}

function onVisibilityChange(): void {
  const hidden = document.hidden
  if (hidden === documentHidden.value) return
  documentHidden.value = hidden
  if (hidden) {
    diag.visibilityHiddenCount += 1
    stopLoop()
  } else {
    diag.visibilityVisibleCount += 1
    lastTs = null
    syncLoop()
    if (ready.value) renderNow(true)
    else if (fallbackActive) renderFallbackNow()
  }
}

function onMotionPreferenceChange(event: MediaQueryListEvent): void {
  systemReducedMotion.value = event.matches
  if (ready.value) renderNow(true)
  else if (fallbackActive) renderFallbackNow()
}

function onKeydown(event: KeyboardEvent): void {
  if (props.controlled) return
  if (event.key !== 'Enter' && event.key !== ' ') return
  event.preventDefault()
  if (props.paused) return
  emit('click')
  dispatchToController({ type: 'click' })
}

/* ---------- 对外暴露 API（测试页 / 后续宿主使用） ---------- */
async function setCharacter(id: string): Promise<CharacterMeta | null> {
  return loadFromSource({ kind: 'builtin', id })
}

async function loadBuiltin(id: string): Promise<CharacterMeta | null> {
  return loadFromSource({ kind: 'builtin', id })
}

async function loadCodexFiles(manifestFile: File, sheetFile: File): Promise<CharacterMeta | null> {
  return loadFromSource({ kind: 'files', manifestFile, sheetFile })
}

async function loadCodexFromUrl(url: string): Promise<CharacterMeta | null> {
  return loadFromSource({ kind: 'url', url })
}

/** 释放当前角色资源并清空画布；保留最近一次加载来源以便 reload()。 */
function unload(): void {
  generation += 1
  for (const pending of pendingLoaders) pending.dispose()
  pendingLoaders.clear()
  disposeCharacterResources()
  renderer?.clear()
  fallbackActive = false
  lastRenderSignature = ''
  emit('unload')
}

/** 按最近一次来源重新加载（失败时返回 null 并通过 error 事件报告）。 */
async function reload(): Promise<CharacterMeta | null> {
  if (!lastSource) return loadFromSource({ kind: 'builtin', id: props.character || DEFAULT_CHARACTER })
  return loadFromSource(lastSource)
}

/** 手动触发语义行为（测试页按钮 / 宿主事件）。 */
function trigger(behavior: PetBehavior, durationMs?: number): void {
  if (props.controlled || !controller || !ready.value) return
  if (controller.snapshot.paused) return
  dispatchToController({
    type: 'trigger',
    behavior,
    ...(durationMs === undefined ? {} : { durationMs }),
  })
}

function wake(): void {
  if (props.controlled) return
  dispatchToController({ type: 'activity' })
}

function setFacing(facing: PetFacing): void {
  if (props.controlled || !controller) return
  lastSnapshot = controller.setFacing(facing)
  if (props.paused) return
  syncPlayback(lastSnapshot)
  renderNow()
}

function getLoadedMeta(): CharacterMeta | null {
  return currentMeta.value
}

function getBehaviorClipDurationMs(behavior: PetBehavior): number {
  if (!character) return 0
  const clipKey = resolveClipKey(character, behavior)
  const clip = clipKey ? character.clips[clipKey] : undefined
  if (!clip) return 0
  return clip.totalDurationMs / Math.max(0.01, clip.speed)
}

function getDiagnostics(): Pet2DDiagnostics {
  return buildDiagnostics()
}

function getSnapshot(): Pet2DSnapshot {
  const b = props.controlled ? controlledSnapshot() : (lastSnapshot ?? controller?.snapshot ?? emptyBehaviorSnapshot())
  const reduced = effectiveReducedMotion()
  const p = player?.getSnapshot(reduced)
  const clip = player?.currentClipKey ? character?.clips[player.currentClipKey] : undefined
  return {
    ready: ready.value,
    characterId: character?.manifest.id ?? null,
    label: currentMeta.value?.label ?? '',
    external: character?.isExternal ?? false,
    behavior: b.behavior,
    facing: b.facing,
    clipKey: p?.clipKey ?? lastClipKey,
    frameIndex: p?.frameIndex ?? 0,
    frameCount: p?.frameCount ?? 0,
    frameDurationsMs: clip ? [...clip.frameDurations] : [],
    clipElapsedMs: p?.elapsedMs ?? 0,
    clipTotalMs: p?.totalDurationMs ?? 0,
    clipLoop: p?.loop ?? false,
    clipSpeed: p?.speed ?? 1,
    fading: p?.fading ?? false,
    layers: p?.layers ?? [],
    running: loopActive && shouldRun(),
    paused: props.paused,
    docHidden: documentHidden.value,
    autonomous: b.autonomous,
    dragging: b.dragging,
    pointerInside: b.pointerInside,
    pointerNear: b.pointerNear,
    pressed: b.pressed,
    lookX: b.lookX,
    lookY: b.lookY,
    resumeBehavior: b.resumeBehavior,
    sleepAfterMs: controller?.config.sleepAfterMs ?? props.sleepAfterMs,
    crossfadeMs: props.crossfadeMs,
    fallback: fallbackActive,
    error: errorMessage.value,
    meta: currentMeta.value ? { ...currentMeta.value, clipKeys: [...currentMeta.value.clipKeys] } : null,
    diagnostics: buildDiagnostics(),
  }
}

defineExpose({
  setCharacter,
  loadBuiltin,
  loadCodexFiles,
  loadCodexFromUrl,
  unload,
  reload,
  trigger,
  wake,
  setFacing,
  getLoadedMeta,
  getSnapshot,
  getDiagnostics,
  getBehaviorClipDurationMs,
})

/* ---------- 生命周期与响应式监听 ---------- */
watch(
  () => props.behavior,
  () => {
    if (!props.controlled || !ready.value) return
    syncPlayback(controlledSnapshot(), false)
    renderNow()
  },
)

watch(
  () => [props.facing, props.lookX, props.lookY, props.pressed] as const,
  () => {
    if (!props.controlled || !ready.value) return
    renderNow()
  },
)

watch(
  () => props.character,
  (next) => {
    if (disposed || next === '') return
    const currentId = character?.manifest.id
    if (character && !character.isExternal && currentId === next) return
    void loadFromSource({ kind: 'builtin', id: next })
  },
)

watch(
  () => props.size,
  (next) => {
    renderer?.resize(next)
    if (ready.value) renderNow(true)
    else if (fallbackActive) renderFallbackNow()
  },
)

watch(
  () => props.autonomous,
  (next) => {
    if (!controller) return
    lastSnapshot = controller.setAutonomous(next, clockMs)
    renderNow()
  },
)

watch(
  () => props.paused,
  (next) => {
    if (controller) {
      lastSnapshot = controller.setPaused(next, clockMs)
      if (!next) {
        lastSnapshot = controller.tick(clockMs)
        syncPlayback(lastSnapshot)
      }
    }
    if (next) {
      stopLoop()
    } else {
      lastTs = null
      syncLoop()
      if (ready.value) renderNow(true)
      else if (fallbackActive) renderFallbackNow()
    }
  },
)

watch(
  () => props.sleepAfterMs,
  (next) => {
    controller?.setSleepAfterMs(next)
  },
)

watch(
  () => props.reducedMotion,
  () => {
    if (ready.value) renderNow(true)
    else if (fallbackActive) renderFallbackNow()
  },
)

onMounted(() => {
  disposed = false
  diag.rafRequests = 0
  diag.rafTicks = 0
  diag.renderCalls = 0
  diag.skippedRenders = 0
  diag.fallbackRenders = 0
  diag.stopLoopCalls = 0
  diag.visibilityHiddenCount = 0
  diag.visibilityVisibleCount = 0
  diag.charactersLoaded = 0
  diag.charactersDisposed = 0
  diag.loadErrors = 0

  const canvas = canvasEl.value
  const root = rootEl.value
  if (!canvas || !root) {
    errorMessage.value = 'Pet2D 初始化失败：缺少 canvas/root 元素'
    emit('error', errorMessage.value)
    return
  }
  renderer = new SpriteRenderer(canvas, { size: props.size })
  documentHidden.value = document.hidden

  if (typeof window.matchMedia === 'function') {
    motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    systemReducedMotion.value = motionQuery.matches
    motionQuery.addEventListener('change', onMotionPreferenceChange)
  }
  document.addEventListener('visibilitychange', onVisibilityChange)

  if (!props.controlled) {
    interaction = new PetInteractionController(
      root,
      {
        onEnter: () => dispatchToController({ type: 'pointer-enter' }),
        onLeave: () => dispatchToController({ type: 'pointer-leave' }),
        onLook: (look, velocityX) =>
          dispatchToController({ type: 'pointer-move', lookX: look.x, lookY: look.y, velocityX }),
        onNearLook: (look, velocityX) =>
          dispatchToController({ type: 'pointer-near', lookX: look.x, lookY: look.y, velocityX }),
        onNearLeave: () => dispatchToController({ type: 'pointer-far' }),
        onDown: () => dispatchToController({ type: 'pointer-down' }),
        onUp: () => dispatchToController({ type: 'pointer-up' }),
        onClick: () => {
          emit('click')
          dispatchToController({ type: 'click' })
        },
        onDoubleClick: () => {
          emit('doubleclick')
          dispatchToController({ type: 'double-click' })
        },
        onDragStart: (facing) => {
          dragging.value = true
          emit('dragstart')
          dispatchToController({ type: 'drag-start', ...(facing ? { facing } : {}) })
        },
        onDragMove: (delta) => emit('drag', delta),
        onDragEnd: () => {
          dragging.value = false
          dispatchToController({ type: 'drag-end' })
          emit('dragend')
        },
      },
      {
        dragThresholdPx: props.dragThresholdPx,
        doubleClickMs: 280,
        proximityRadius: props.proximityRadius,
      },
    )
    interaction.attach()
  }

  if (props.autoLoad) {
    const initial: SourceState = { kind: 'builtin', id: props.character || DEFAULT_CHARACTER }
    void loadFromSource(initial)
  }
})

onUnmounted(() => {
  disposed = true
  generation += 1
  stopLoop()
  document.removeEventListener('visibilitychange', onVisibilityChange)
  if (motionQuery) {
    motionQuery.removeEventListener('change', onMotionPreferenceChange)
    motionQuery = null
  }
  for (const pending of pendingLoaders) pending.dispose()
  pendingLoaders.clear()
  interaction?.destroy()
  interaction = null
  disposeCharacterResources()
  renderer?.destroy()
  renderer = null
  loader = null
  player = null
  character = null
  controller = null
  lastSnapshot = null
})
</script>

<template>
  <div
    ref="rootEl"
    class="pet2d"
    :class="{ 'pet2d--controlled': controlled }"
    :style="rootStyle"
    :data-behavior="currentBehavior"
    :data-character="currentMeta?.id || ''"
    :data-dragging="dragging ? 'true' : 'false'"
    :data-ready="ready ? 'true' : 'false'"
    :data-fallback="fallbackActive ? 'true' : 'false'"
    :data-controlled="controlled ? 'true' : 'false'"
    :role="controlled ? undefined : 'button'"
    :tabindex="controlled ? undefined : 0"
    :aria-label="controlled ? undefined : `${currentMeta?.label || '2D 桌宠'}：点击互动，按住拖动，回车伸爪`"
    :aria-hidden="controlled ? 'true' : undefined"
    :aria-busy="controlled ? undefined : (!ready && !errorMessage)"
    @keydown="onKeydown"
  >
    <canvas ref="canvasEl" class="pet2d__canvas" aria-hidden="true" />
    <span v-if="errorMessage" class="pet2d__error" role="alert">{{ errorMessage }}</span>
  </div>
</template>

<style scoped>
.pet2d {
  position: relative;
  display: inline-block;
  line-height: 0;
  touch-action: none;
  user-select: none;
  -webkit-user-select: none;
  cursor: grab;
  outline: none;
}

.pet2d[data-dragging='true'] {
  cursor: grabbing;
}

.pet2d--controlled {
  pointer-events: none;
  cursor: default;
}

.pet2d:focus-visible {
  outline: 2px solid var(--c-accent);
  outline-offset: var(--sp-1);
  border-radius: var(--r-lg);
}

.pet2d__canvas {
  display: block;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.pet2d__error {
  position: absolute;
  left: 50%;
  bottom: 0;
  transform: translateX(-50%);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-md);
  background: var(--c-err-bg);
  color: var(--c-err);
  font-size: var(--fs-1);
  line-height: 1.4;
  pointer-events: none;
}
</style>
