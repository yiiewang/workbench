<script setup lang="ts">
// Pet2D Lab：独立 2D 桌宠测试台（仅 Vite dev 使用；不属于正式路由/业务页面）。
// 验证目标：Sprite Sheet 加载、Canvas 渲染、动画切换与淡入淡出、点击/拖动、
// 自主行为与漫游、页面隐藏恢复、资源加载/销毁、manifest 角色替换与本地 8×9 兼容包加载。
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import Pet2D from '../components/Pet2D.vue'
import { CHARACTER_REGISTRY, DEFAULT_CHARACTER } from '../core/appConfig'
import type { BehaviorSnapshot } from '../behavior/PetBehaviorController'
import type { CharacterMeta, Pet2DSnapshot, PetBehavior, PetFacing } from '../core/types'

const BEHAVIOR_LABELS: Record<string, string> = {
  idle: '待机',
  walk: '行走',
  run: '奔跑',
  jump: '跳跃',
  sit: '坐下',
  sleep: '睡觉',
  stretch: '伸懒腰',
  groom: '洗脸',
  look: '张望',
  click: '点击',
  paw: '伸爪',
  drag: '拖动',
  thrown: '抛掷',
}

const MANUAL_BEHAVIORS: PetBehavior[] = [
  'idle',
  'walk',
  'run',
  'jump',
  'sit',
  'sleep',
  'stretch',
  'groom',
  'look',
  'paw',
]

interface LocalPetEntry {
  id: string
  displayName: string
  description?: string
  manifest: string
}

const SLEEP_OPTIONS = [
  { value: 6000, label: '6 秒（快速测试睡眠）' },
  { value: 15000, label: '15 秒（测试）' },
  { value: 30000, label: '30 秒（默认）' },
]

const petRef = ref<InstanceType<typeof Pet2D> | null>(null)
const stageEl = ref<HTMLDivElement | null>(null)
const petMounted = ref(true)
const petSize = ref(240)
const initialCharacter = DEFAULT_CHARACTER

const builtinCharacters = (() => {
  const entries = Object.entries(CHARACTER_REGISTRY).map(([id, entry]) => ({
    id,
    label: entry.label || id,
  }))
  return entries.length > 0 ? entries : [{ id: DEFAULT_CHARACTER, label: DEFAULT_CHARACTER }]
})()

const selectedCharacter = ref(DEFAULT_CHARACTER)
const externalMeta = ref<CharacterMeta | null>(null)
const snapshot = ref<Pet2DSnapshot | null>(null)
const loading = ref(false)
const errorText = ref<string | null>(null)
const autonomous = ref(true)
const paused = ref(false)
const sleepAfterMs = ref(15000)

const manifestFile = ref<File | null>(null)
const sheetFile = ref<File | null>(null)
const localPets = ref<LocalPetEntry[]>([])

const eventLog = ref<string[]>([])
const pos = reactive({ x: 80, y: 80 })
const currentBehaviorRef = ref<PetBehavior>('idle')
const draggingRef = ref(false)

let moveDir = 1
let moveHandle = 0
let moveLast = 0
let pollTimer = 0

function clamp(v: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, v))
}

function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '—'
  if (bytes >= 1048576) return `${(bytes / 1048576).toFixed(2)} MB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${bytes} B`
}

function log(message: string): void {
  const now = new Date()
  const stamp = now.toLocaleTimeString('zh-CN', { hour12: false })
  eventLog.value = [`${stamp} ${message}`, ...eventLog.value].slice(0, 5)
}

function behaviorLabel(behavior: string): string {
  return BEHAVIOR_LABELS[behavior] || behavior
}

const petWrapStyle = computed(() => ({
  transform: `translate3d(${pos.x.toFixed(2)}px, ${pos.y.toFixed(2)}px, 0)`,
}))

const statusTone = computed(() => {
  if (errorText.value) return 'error'
  if (loading.value) return 'busy'
  if (!petMounted.value) return 'idle'
  if (snapshot.value?.ready) return 'ready'
  return 'idle'
})

const statusText = computed(() => {
  if (errorText.value) return `错误：${errorText.value}`
  if (loading.value) return '加载中…'
  if (!petMounted.value) return '组件已卸载（资源已释放）'
  if (snapshot.value?.ready) return `就绪 · ${snapshot.value.label}`
  return '未就绪'
})

const activeMeta = computed(() => snapshot.value?.meta ?? null)
const clipChip = computed(() => {
  const s = snapshot.value
  if (!s?.clipKey) return '无 Clip'
  return `${s.clipKey} · ${s.frameIndex + 1}/${s.frameCount}`
})

const clipInfo = computed(() => {
  const s = snapshot.value
  if (!s?.clipKey) return '—'
  return `${s.clipKey} · 第 ${s.frameIndex + 1}/${s.frameCount} 帧`
})

const playbackInfo = computed(() => {
  const s = snapshot.value
  if (!s?.clipKey) return '—'
  const loop = s.clipLoop ? '循环' : '一次性'
  const fade = s.fading ? '淡入中' : '稳定'
  return `${loop} · ×${s.clipSpeed.toFixed(2)} · ${fade}`
})

const lookInfo = computed(() => {
  const s = snapshot.value
  if (!s) return '—'
  return `${s.facing === 'left' ? '朝左' : '朝右'} · look(${s.lookX.toFixed(2)}, ${s.lookY.toFixed(2)})`
})

const runtimeInfo = computed(() => {
  const s = snapshot.value
  if (!s) return petMounted.value ? '等待初始化' : '已卸载'
  if (s.docHidden) return '页面隐藏（rAF 已暂停）'
  if (s.paused) return '手动暂停'
  if (!s.ready) return '未加载'
  return s.running ? '运行中' : '已停止'
})

const metaInfo = computed(() => {
  const m = activeMeta.value
  if (!m) return '—'
  const base = `${m.clipCount} Clips · ${m.totalFrames} 帧 · ${formatBytes(m.totalBytes)} · ${m.frameWidth}×${m.frameHeight}`
  return m.external ? `${base} · 本地 8×9 包` : base
})

const pointerInfo = computed(() => {
  const s = snapshot.value
  if (!s) return '—'
  const proximity = s.pointerInside ? '悬停' : s.pointerNear ? '靠近' : '远离'
  return `${proximity} · 按压 ${s.pressed ? '是' : '否'} · 恢复 ${s.resumeBehavior || '无'}`
})

const diagInfo = computed(() => {
  const d = snapshot.value?.diagnostics
  if (!d) return '—'
  return `rAF ${d.rafTicks}/${d.rafRequests} · 绘制 ${d.renderCalls} · 跳过 ${d.skippedRenders} · DPR ${d.dpr}`
})

const clipboardText = computed(() => {
  const s = snapshot.value
  if (!s) return '未加载'
  return `行为 ${behaviorLabel(s.behavior)} / 朝向 ${s.facing} / Clip ${s.clipKey ?? '无'} / 运行 ${s.running ? '是' : '否'} / 隐藏 ${s.docHidden ? '是' : '否'} / 靠近 ${s.pointerNear ? '是' : '否'} / fallback ${s.fallback ? '是' : '否'}`
})

function refreshSnapshot(): void {
  if (!petMounted.value) {
    snapshot.value = null
    return
  }
  snapshot.value = petRef.value?.getSnapshot() ?? null
}

function resetPosition(): void {
  const stage = stageEl.value
  if (!stage) return
  const maxX = Math.max(0, stage.clientWidth - petSize.value)
  const maxY = Math.max(0, stage.clientHeight - petSize.value)
  pos.x = Math.round(maxX * 0.45)
  pos.y = Math.round(maxY * 0.72)
}

function clampPosition(): void {
  const stage = stageEl.value
  if (!stage) return
  const maxX = Math.max(0, stage.clientWidth - petSize.value)
  const maxY = Math.max(0, stage.clientHeight - petSize.value)
  pos.x = clamp(pos.x, 0, maxX)
  pos.y = clamp(pos.y, 0, maxY)
}

/* ---------- Pet2D 事件 ---------- */
function onReady(meta: CharacterMeta): void {
  errorText.value = null
  externalMeta.value = meta.external ? meta : null
  selectedCharacter.value = meta.external ? '__external__' : meta.id
  log(`已加载「${meta.label}」：${meta.clipCount} Clips / ${meta.totalFrames} 帧 / ${formatBytes(meta.totalBytes)}`)
  refreshSnapshot()
}

function onState(behavior: PetBehavior, snap: BehaviorSnapshot): void {
  currentBehaviorRef.value = behavior
  if (behavior === 'walk' || behavior === 'run') {
    const maxX = Math.max(0, (stageEl.value?.clientWidth ?? petSize.value) - petSize.value)
    moveDir = pos.x > maxX / 2 ? -1 : 1
    const facing: PetFacing = moveDir > 0 ? 'right' : 'left'
    if (snap.facing !== facing) petRef.value?.setFacing(facing)
  }
  void snap
  log(`行为 → ${behaviorLabel(behavior)}`)
  refreshSnapshot()
}

function onError(message: string): void {
  errorText.value = message
  log(`错误：${message}`)
  refreshSnapshot()
}

function onPetClick(): void {
  log('鼠标点击（伸爪）')
  refreshSnapshot()
}

function onPetDoubleClick(): void {
  log('鼠标双击（跳跃）')
  refreshSnapshot()
}

function onDragStart(): void {
  draggingRef.value = true
  log('开始拖动')
}

function onDrag(delta: { dx: number; dy: number }): void {
  const stage = stageEl.value
  if (!stage) return
  const maxX = Math.max(0, stage.clientWidth - petSize.value)
  const maxY = Math.max(0, stage.clientHeight - petSize.value)
  pos.x = clamp(pos.x + delta.dx, 0, maxX)
  pos.y = clamp(pos.y + delta.dy, 0, maxY)
}

function onDragEnd(): void {
  draggingRef.value = false
  log('拖动结束')
  refreshSnapshot()
}

function onUnload(): void {
  snapshot.value = null
  log('Pet2D 已卸载并释放资源')
}

/* ---------- 控制操作 ---------- */
function triggerBehavior(behavior: PetBehavior): void {
  if (!petRef.value || !petMounted.value) return
  petRef.value.trigger(behavior)
  refreshSnapshot()
}

function simulateClick(): void {
  if (!petRef.value || !petMounted.value || paused.value) return
  log('模拟点击（伸爪/click）')
  petRef.value.trigger('click')
  refreshSnapshot()
}

function onAutonomousChange(event: Event): void {
  autonomous.value = (event.target as HTMLInputElement).checked
  log(`自主行为：${autonomous.value ? '开启' : '关闭'}`)
}

function onPausedChange(event: Event): void {
  paused.value = (event.target as HTMLInputElement).checked
  log(`暂停：${paused.value ? '是' : '否'}`)
}

function onSleepChange(event: Event): void {
  sleepAfterMs.value = Number((event.target as HTMLSelectElement).value)
  log(`睡眠时长 → ${sleepAfterMs.value / 1000}s`)
}

async function onCharacterSelect(event: Event): Promise<void> {
  const value = (event.target as HTMLSelectElement).value
  if (value === '__external__') return
  if (!petRef.value || !petMounted.value) return
  loading.value = true
  errorText.value = null
  selectedCharacter.value = value
  log(`切换内置角色 → ${value}`)
  const meta = await petRef.value.setCharacter(value)
  loading.value = false
  if (meta) {
    externalMeta.value = null
    selectedCharacter.value = meta.id
  }
  refreshSnapshot()
}

function onManifestFile(event: Event): void {
  manifestFile.value = (event.target as HTMLInputElement).files?.[0] ?? null
}

function onSheetFile(event: Event): void {
  sheetFile.value = (event.target as HTMLInputElement).files?.[0] ?? null
}

async function fetchLocalPetIndex(): Promise<void> {
  if (!import.meta.env.DEV) return
  try {
    const res = await fetch('/pet2d-local/index.json', { cache: 'no-store' })
    if (!res.ok) return
    const data = (await res.json()) as { pets?: unknown }
    if (!Array.isArray(data.pets)) return
    localPets.value = data.pets
      .filter((item): item is LocalPetEntry => {
        if (typeof item !== 'object' || item === null) return false
        const rec = item as Record<string, unknown>
        return typeof rec.id === 'string' && typeof rec.displayName === 'string' && typeof rec.manifest === 'string'
      })
      .map((item) => ({
        id: item.id,
        displayName: item.displayName,
        ...(item.description ? { description: item.description } : {}),
        manifest: item.manifest,
      }))
  } catch {
    /* 本地未放置临时测试素材时静默忽略 */
  }
}

async function loadLocalPet(pet: LocalPetEntry): Promise<void> {
  if (!petRef.value || !petMounted.value || loading.value) return
  loading.value = true
  errorText.value = null
  log(`加载本地临时测试素材：${pet.displayName}（仅本地 dev）`)
  const meta = await petRef.value.loadCodexFromUrl(`/pet2d-local/${pet.manifest}`)
  loading.value = false
  if (meta) {
    externalMeta.value = meta
    selectedCharacter.value = '__external__'
    log(`已加载本地测试素材：${meta.label}`)
  } else {
    log('本地临时测试素材加载失败')
  }
  refreshSnapshot()
}

async function loadLocalCodexPack(): Promise<void> {
  if (!petRef.value || !petMounted.value || !manifestFile.value || !sheetFile.value) return
  loading.value = true
  errorText.value = null
  log('加载本地 8×9 包（仅浏览器内存，不复制到项目）…')
  const meta = await petRef.value.loadCodexFiles(manifestFile.value, sheetFile.value)
  loading.value = false
  if (meta) {
    externalMeta.value = meta
    selectedCharacter.value = '__external__'
    log(`已加载本地 8×9 包：${meta.label}（仅本地验证）`)
  } else {
    log('本地 8×9 包加载失败')
  }
  refreshSnapshot()
}

async function reloadPet(): Promise<void> {
  if (!petRef.value || !petMounted.value) return
  loading.value = true
  errorText.value = null
  log('释放并重新加载当前来源…')
  const meta = await petRef.value.reload()
  loading.value = false
  if (meta) {
    externalMeta.value = meta.external ? meta : null
    selectedCharacter.value = meta.external ? '__external__' : meta.id
    log(`重新加载完成：${meta.label}`)
  } else {
    log('重新加载失败')
  }
  refreshSnapshot()
}

function unmountPet(): void {
  petMounted.value = false
  draggingRef.value = false
  externalMeta.value = null
  selectedCharacter.value = DEFAULT_CHARACTER
  errorText.value = null
  snapshot.value = null
  currentBehaviorRef.value = 'idle'
  log('手动卸载 Pet2D 组件')
}

async function mountPet(): Promise<void> {
  petMounted.value = true
  selectedCharacter.value = DEFAULT_CHARACTER
  errorText.value = null
  log('重新挂载 Pet2D 组件（默认角色）')
  await nextTick()
  resetPosition()
}

/* ---------- 测试台自主漫游（仅测试舞台：模块自身不依赖此逻辑） ---------- */
function moveTick(ts: number): void {
  moveHandle = requestAnimationFrame(moveTick)
  if (moveLast === 0) moveLast = ts
  const dt = Math.min(0.05, Math.max(0, (ts - moveLast) / 1000))
  moveLast = ts
  if (!petMounted.value || paused.value || document.hidden || draggingRef.value) return
  const behavior = currentBehaviorRef.value
  if (behavior !== 'walk' && behavior !== 'run') return
  const stage = stageEl.value
  if (!stage) return
  const maxX = Math.max(0, stage.clientWidth - petSize.value)
  const speed = behavior === 'run' ? 155 : 72
  let nextX = pos.x + moveDir * speed * dt
  if (nextX <= 0) {
    nextX = 0
    moveDir = 1
    petRef.value?.setFacing('right')
  } else if (nextX >= maxX) {
    nextX = maxX
    moveDir = -1
    petRef.value?.setFacing('left')
  }
  pos.x = nextX
}

function onWindowResize(): void {
  clampPosition()
}

onMounted(async () => {
  await nextTick()
  resetPosition()
  moveLast = 0
  moveHandle = requestAnimationFrame(moveTick)
  pollTimer = window.setInterval(refreshSnapshot, 120)
  window.addEventListener('resize', onWindowResize)
  void fetchLocalPetIndex()
  // 只读调试句柄：供自动化冒烟测试读取实时快照（不参与业务逻辑）
  ;(
    window as unknown as {
      __pet2dLab?: {
        getSnapshot: () => Pet2DSnapshot | null
        getPet: () => InstanceType<typeof Pet2D> | null
        getDiagnostics: () => ReturnType<InstanceType<typeof Pet2D>['getDiagnostics']> | null
      }
    }
  ).__pet2dLab = {
    getSnapshot: () => petRef.value?.getSnapshot() ?? null,
    getPet: () => petRef.value,
    getDiagnostics: () => petRef.value?.getDiagnostics() ?? null,
  }
  log('Pet2D Lab 已启动')
})

onUnmounted(() => {
  if (moveHandle) cancelAnimationFrame(moveHandle)
  if (pollTimer) window.clearInterval(pollTimer)
  window.removeEventListener('resize', onWindowResize)
  delete (window as unknown as { __pet2dLab?: unknown }).__pet2dLab
})
</script>

<template>
  <div class="lab">
    <header class="lab-top">
      <div class="lab-title">
        <span class="lab-badge">LAB</span>
        <div>
          <h1>Pet2D Lab</h1>
          <p class="lab-subtitle">独立 2D 桌宠测试台 · 不改正式 PetLayer / Go 后端</p>
        </div>
      </div>
      <div class="lab-status" :class="`is-${statusTone}`" role="status">{{ statusText }}</div>
    </header>

    <main class="lab-grid">
      <section class="lab-stage-card" aria-label="桌宠测试舞台">
        <div class="lab-stage-head">
          <div>
            <strong class="lab-active-name">{{ activeMeta?.label || '尚未加载角色' }}</strong>
            <span class="lab-subtitle">
              {{
                activeMeta?.external
                  ? '本地 8×9 兼容包 · 仅内存验证，不写入项目/构建'
                  : activeMeta?.source || '三花小猫（assets/calico-cat）'
              }}
            </span>
          </div>
          <div class="lab-chips">
            <span class="lab-chip">{{ behaviorLabel(snapshot?.behavior || 'idle') }}</span>
            <span class="lab-chip">{{ clipChip }}</span>
          </div>
        </div>

        <div ref="stageEl" class="lab-stage">
          <div v-if="!petMounted" class="lab-stage-empty">Pet2D 组件已卸载，画布与资源已释放</div>
          <div v-else class="lab-pet-wrap" :style="petWrapStyle">
            <Pet2D
              ref="petRef"
              :character="initialCharacter"
              :size="petSize"
              :autonomous="autonomous"
              :paused="paused"
              :sleep-after-ms="sleepAfterMs"
              :crossfade-ms="140"
              @ready="onReady"
              @state="onState"
              @error="onError"
              @click="onPetClick"
              @doubleclick="onPetDoubleClick"
              @dragstart="onDragStart"
              @drag="onDrag"
              @dragend="onDragEnd"
              @unload="onUnload"
            />
          </div>
          <div class="lab-stage-hint">测试舞台 · 悬停张望 / 单击伸爪 / 双击跳跃 / 按住拖动</div>
        </div>

        <div class="lab-triggers" role="group" aria-label="手动触发动作">
          <button
            v-for="key in MANUAL_BEHAVIORS"
            :key="key"
            type="button"
            class="lab-btn"
            :class="{ 'is-active': snapshot?.behavior === key }"
            :disabled="!snapshot?.ready || paused || loading"
            @click="triggerBehavior(key)"
          >
            {{ behaviorLabel(key) }}
          </button>
        </div>
      </section>

      <aside class="lab-panel" aria-label="调试与设置">
        <section class="lab-card">
          <h2>角色与素材</h2>
          <div class="lab-field">
            <label for="pet2d-character">内置角色（manifest 独立替换）</label>
            <select
              id="pet2d-character"
              class="lab-select"
              :value="selectedCharacter"
              :disabled="!petMounted || loading"
              @change="onCharacterSelect"
            >
              <option v-for="c in builtinCharacters" :key="c.id" :value="c.id">{{ c.label }}</option>
              <option v-if="externalMeta" value="__external__">{{ externalMeta.label }}</option>
            </select>
            <p class="lab-note">
              新增角色只需在 <code>src/pet2d/assets/&lt;id&gt;/</code> 放入 manifest 与图集，无需修改引擎。
            </p>
          </div>

          <div v-if="localPets.length" class="lab-field">
            <label>本地临时测试素材（gitignore · 仅开发服务器）</label>
            <div class="lab-triggers">
              <button
                v-for="p in localPets"
                :key="p.id"
                type="button"
                class="lab-btn"
                :class="{ 'is-active': snapshot?.external && snapshot?.characterId === p.id }"
                :disabled="loading || !petMounted"
                :title="p.description || p.displayName"
                @click="loadLocalPet(p)"
              >
                {{ p.displayName }}
              </button>
            </div>
            <p class="lab-note">
              来自 frontend/.local/sprite-pet-pets/（已被 .gitignore 排除，不进入版本控制与生产构建）；仅作本地非公开技术验证，正式发布前替换为原创素材。
            </p>
          </div>

          <div class="lab-field">
            <label>本地临时加载 Sprite Pet / Codex 8×9 包（仅内存）</label>
            <div class="lab-file-row">
              <label class="lab-file">
                <span>{{ manifestFile ? manifestFile.name : '选择 pet.json' }}</span>
                <input type="file" accept=".json,application/json" @change="onManifestFile" />
              </label>
              <label class="lab-file">
                <span>{{ sheetFile ? sheetFile.name : '选择 spritesheet.webp' }}</span>
                <input type="file" accept="image/webp,image/png,image/*" @change="onSheetFile" />
              </label>
            </div>
            <button
              type="button"
              class="lab-btn lab-btn--primary"
              :disabled="!manifestFile || !sheetFile || loading || !petMounted"
              @click="loadLocalCodexPack"
            >
              加载到测试台（仅本地内存）
            </button>
            <p class="lab-note">
              第三方宠物文件仅限本地非公开开发验证；本功能只读取本地 File 到内存，不复制、不提交、不打包，请勿公开分发或商用。
            </p>
          </div>

          <div class="lab-row-actions">
            <button type="button" class="lab-btn" :disabled="!petMounted || loading" @click="reloadPet">
              释放并重新加载
            </button>
            <button type="button" class="lab-btn" :disabled="!petMounted" @click="unmountPet">
              卸载组件
            </button>
            <button type="button" class="lab-btn" :disabled="petMounted || loading" @click="mountPet">
              重新挂载
            </button>
          </div>
        </section>

        <section class="lab-card">
          <h2>行为控制</h2>
          <div class="lab-switch-row">
            <label class="lab-check">
              <input type="checkbox" :checked="autonomous" @change="onAutonomousChange" />
              <span>自主行为</span>
            </label>
            <label class="lab-check">
              <input type="checkbox" :checked="paused" @change="onPausedChange" />
              <span>暂停动画与计时</span>
            </label>
          </div>
          <div class="lab-field">
            <label for="pet2d-sleep">无操作进入睡眠时长</label>
            <select id="pet2d-sleep" class="lab-select" :value="sleepAfterMs" @change="onSleepChange">
              <option v-for="opt in SLEEP_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </div>
          <div class="lab-triggers">
            <button type="button" class="lab-btn" :disabled="!snapshot?.ready || loading || paused" @click="simulateClick">
              模拟点击（click → 伸爪）
            </button>
            <button type="button" class="lab-btn" :disabled="!snapshot?.ready || loading || paused" @click="triggerBehavior('jump')">
              模拟双击（跳跃）
            </button>
          </div>
          <p class="lab-note">
            自主行为开启后，会按配置随机进入行走、奔跑、坐下、洗脸、张望、待机；鼠标悬停时进入张望，无操作达到睡眠时长后睡觉，任意交互唤醒。
          </p>
        </section>

        <section class="lab-card">
          <h2>实时调试信息</h2>
          <dl class="lab-kv">
            <div>
              <dt>行为 / 朝向</dt>
              <dd>{{ behaviorLabel(snapshot?.behavior || 'idle') }} · {{ lookInfo }}</dd>
            </div>
            <div>
              <dt>Clip / 帧</dt>
              <dd>{{ clipInfo }}</dd>
            </div>
            <div>
              <dt>播放</dt>
              <dd>{{ playbackInfo }}</dd>
            </div>
            <div>
              <dt>运行状态</dt>
              <dd>{{ runtimeInfo }}</dd>
            </div>
            <div>
              <dt>页面隐藏</dt>
              <dd>{{ snapshot?.docHidden ? '是（rAF 已暂停）' : '否' }}</dd>
            </div>
            <div>
              <dt>自主 / 拖动 / 按压</dt>
              <dd>
                {{ snapshot?.autonomous ? '开' : '关' }} / {{ snapshot?.dragging ? '是' : '否' }} /
                {{ snapshot?.pressed ? '是' : '否' }}
              </dd>
            </div>
            <div>
              <dt>指针 / 一次性恢复</dt>
              <dd>{{ pointerInfo }}</dd>
            </div>
            <div>
              <dt>渲染诊断</dt>
              <dd>{{ diagInfo }}</dd>
            </div>
            <div>
              <dt>Fallback / 资源</dt>
              <dd>
                {{ snapshot?.fallback ? '占位图显示中' : '正常' }} · 加载
                {{ snapshot?.diagnostics.charactersLoaded ?? 0 }} / 释放
                {{ snapshot?.diagnostics.charactersDisposed ?? 0 }} / 失败
                {{ snapshot?.diagnostics.loadErrors ?? 0 }}
              </dd>
            </div>
            <div>
              <dt>角色统计</dt>
              <dd>{{ metaInfo }}</dd>
            </div>
            <div>
              <dt>休眠 / 淡入</dt>
              <dd>{{ (snapshot?.sleepAfterMs ?? sleepAfterMs) / 1000 }}s / {{ snapshot?.crossfadeMs ?? 140 }}ms</dd>
            </div>
          </dl>
          <p class="lab-one-line" :title="clipboardText">{{ clipboardText }}</p>
        </section>

        <section class="lab-card">
          <h2>阶段事件</h2>
          <ul class="lab-log">
            <li v-for="(line, idx) in eventLog" :key="idx">{{ line }}</li>
            <li v-if="eventLog.length === 0" class="lab-log-empty">暂无事件</li>
          </ul>
        </section>
      </aside>
    </main>

    <footer class="lab-footer">
      独立测试页：仅通过 Vite 开发服务器访问 <code>/pet2d-lab.html</code>，不加入正式路由与生产构建入口；
      仓库默认角色为三花小猫（assets/calico-cat，依据用户参考图制作）；本地临时素材位于 gitignore 目录，不进入版本控制与生产构建。
    </footer>
  </div>
</template>

<style scoped>
.lab {
  min-height: 100vh;
  padding: var(--sp-5);
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
}

.lab-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-4);
  flex-wrap: wrap;
}

.lab-title {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  min-width: 0;
}

.lab-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  font-size: var(--fs-1);
  font-weight: var(--fw-bold);
  letter-spacing: 0.08em;
}

.lab-title h1 {
  margin: 0;
  font-size: var(--fs-7);
  font-weight: var(--fw-bold);
  line-height: 1.25;
}

.lab-subtitle {
  display: block;
  margin-top: var(--sp-1);
  color: var(--c-text-mute);
  font-size: var(--fs-1);
  font-weight: var(--fw-regular);
}

.lab-status {
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-pill);
  background: var(--c-bg-raised);
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  font-weight: var(--fw-medium);
  max-width: 100%;
}

.lab-status.is-ready {
  border-color: var(--c-ok);
  background: var(--c-ok-bg);
  color: var(--c-ok);
}

.lab-status.is-busy {
  border-color: var(--c-info);
  background: var(--c-info-bg);
  color: var(--c-info);
}

.lab-status.is-error {
  border-color: var(--c-err);
  background: var(--c-err-bg);
  color: var(--c-err);
}

.lab-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(300px, 370px);
  gap: var(--sp-4);
  align-items: start;
}

.lab-stage-card,
.lab-card {
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--c-bg-raised);
  box-shadow: var(--sh-card);
}

.lab-stage-card {
  padding: var(--sp-4);
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}

.lab-stage-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--sp-3);
  flex-wrap: wrap;
}

.lab-active-name {
  display: block;
  font-size: var(--fs-5);
  font-weight: var(--fw-semibold);
}

.lab-chips {
  display: flex;
  gap: var(--sp-2);
  flex-wrap: wrap;
}

.lab-chip {
  display: inline-flex;
  align-items: center;
  padding: var(--sp-1) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  background: var(--c-bg-sunken);
  color: var(--c-text-dim);
  font-family: var(--font-mono);
  font-size: var(--fs-1);
}

.lab-stage {
  position: relative;
  overflow: hidden;
  height: clamp(400px, 58vh, 560px);
  border: 1px solid var(--c-border-soft);
  border-radius: var(--r-lg);
  background-color: var(--c-bg-screen);
  background-image: linear-gradient(
      45deg,
      color-mix(in srgb, var(--c-text) 5%, transparent) 25%,
      transparent 25%
    ),
    linear-gradient(
      -45deg,
      color-mix(in srgb, var(--c-text) 5%, transparent) 25%,
      transparent 25%
    ),
    linear-gradient(
      45deg,
      transparent 75%,
      color-mix(in srgb, var(--c-text) 5%, transparent) 75%
    ),
    linear-gradient(
      -45deg,
      transparent 75%,
      color-mix(in srgb, var(--c-text) 5%, transparent) 75%
    );
  background-size: 28px 28px;
  background-position: 0 0, 0 14px, 14px -14px, -14px 0;
  touch-action: none;
}

.lab-stage::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 1px;
  background: var(--c-border-soft);
  pointer-events: none;
}

.lab-stage-empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--c-text-mute);
  font-size: var(--fs-2);
  text-align: center;
  padding: var(--sp-4);
}

.lab-pet-wrap {
  position: absolute;
  left: 0;
  top: 0;
  will-change: transform;
}

.lab-stage-hint {
  position: absolute;
  right: var(--sp-3);
  bottom: var(--sp-2);
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--c-bg-raised) 82%, transparent);
  color: var(--c-text-mute);
  font-size: var(--fs-1);
  pointer-events: none;
}

.lab-triggers {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
}

.lab-btn {
  appearance: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  background: var(--c-bg-raised);
  color: var(--c-text-dim);
  padding: var(--sp-2) var(--sp-3);
  font-size: var(--fs-2);
  font-weight: var(--fw-medium);
  line-height: 1.3;
  cursor: pointer;
  transition: border-color var(--dur-fast), color var(--dur-fast), background var(--dur-fast);
}

.lab-btn:hover:not(:disabled) {
  border-color: var(--c-border-strong);
  color: var(--c-text);
  background: var(--c-bg-hover);
}

.lab-btn:focus-visible {
  outline: 2px solid var(--c-accent);
  outline-offset: var(--sp-1);
}

.lab-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.lab-btn.is-active {
  border-color: var(--c-accent);
  background: var(--c-accent-bg);
  color: var(--c-accent-text);
}

.lab-btn--primary {
  border-color: var(--c-accent);
  background: var(--c-accent);
  color: var(--c-text-on-accent);
}

.lab-btn--primary:hover:not(:disabled) {
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  border-color: var(--c-accent);
  opacity: 0.92;
}

.lab-panel {
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
}

.lab-card {
  padding: var(--sp-4);
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}

.lab-card h2 {
  margin: 0;
  color: var(--c-text-mute);
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.lab-field {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.lab-field > label {
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  font-weight: var(--fw-medium);
}

.lab-select {
  width: 100%;
  appearance: none;
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  padding: var(--sp-2) var(--sp-3);
  background: var(--c-bg-screen);
  color: var(--c-text);
  font-size: var(--fs-2);
  outline: none;
  cursor: pointer;
}

.lab-select:focus-visible {
  border-color: var(--c-accent);
  box-shadow: 0 0 0 2px var(--c-focus-ring);
}

.lab-file-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
}

.lab-file {
  position: relative;
  overflow: hidden;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  border: 1px dashed var(--c-border-strong);
  border-radius: var(--r-md);
  padding: var(--sp-2) var(--sp-3);
  background: var(--c-bg-sunken);
  color: var(--c-text-dim);
  font-size: var(--fs-1);
  cursor: pointer;
}

.lab-file span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 150px;
}

.lab-file:hover {
  border-color: var(--c-accent);
  color: var(--c-text);
}

.lab-file input {
  position: absolute;
  inset: 0;
  opacity: 0;
  cursor: pointer;
}

.lab-row-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
}

.lab-switch-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-4);
}

.lab-check {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-2);
  color: var(--c-text);
  font-size: var(--fs-2);
  cursor: pointer;
}

.lab-check input {
  accent-color: var(--c-accent);
}

.lab-note {
  margin: 0;
  color: var(--c-text-mute);
  font-size: var(--fs-1);
  line-height: 1.6;
}

.lab-note code,
.lab-footer code {
  font-family: var(--font-mono);
  font-size: var(--fs-code);
  color: var(--c-code-text);
  background: var(--c-bg-sunken);
  border-radius: var(--r-sm);
  padding: 0 var(--sp-1);
}

.lab-kv {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.lab-kv > div {
  display: flex;
  justify-content: space-between;
  gap: var(--sp-3);
  padding-bottom: var(--sp-2);
  border-bottom: 1px solid var(--c-border-soft);
}

.lab-kv > div:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.lab-kv dt {
  flex: 0 0 auto;
  color: var(--c-text-mute);
  font-size: var(--fs-1);
}

.lab-kv dd {
  margin: 0;
  color: var(--c-text);
  font-size: var(--fs-2);
  text-align: right;
  word-break: break-word;
}

.lab-one-line {
  margin: 0;
  padding: var(--sp-2);
  border-radius: var(--r-md);
  background: var(--c-bg-sunken);
  color: var(--c-text-dim);
  font-family: var(--font-mono);
  font-size: var(--fs-1);
  line-height: 1.55;
  word-break: break-word;
}

.lab-log {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  color: var(--c-text-dim);
  font-size: var(--fs-1);
  line-height: 1.55;
}

.lab-log-empty {
  color: var(--c-text-mute);
}

.lab-footer {
  color: var(--c-text-mute);
  font-size: var(--fs-1);
  line-height: 1.6;
  text-align: center;
  padding: var(--sp-2) var(--sp-3);
}

@media (max-width: 960px) {
  .lab {
    padding: var(--sp-3);
  }

  .lab-grid {
    grid-template-columns: 1fr;
  }
}
</style>
