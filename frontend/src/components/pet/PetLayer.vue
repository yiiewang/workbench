<script setup lang="ts">
// 桌面宠物 M1：全局悬浮层（Three.js + GLB 3D 渲染、全视口漫游、点击/拖拽/菜单交互、设置开关）。
// 行为与原型 frontend/prototype/pet.html 对齐；AI 自主思考留到 M2（POST /api/pet/think）。
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { loggedIn } from '../../stores/auth'
import ModalShell from '../ui/ModalShell.vue'
import Switch from '../ui/Switch.vue'
import Button from '../ui/Button.vue'
import { createPetEngine, type PetRenderer } from '../../lib/petEngine'
import petGlbUrl from '../../assets/pet/pet.glb?url'

type PetState = 'idle' | 'walk' | 'run' | 'jump' | 'think' | 'sleep' | 'drag' | 'thrown' | 'touch'
type PetMood = 'neutral' | 'happy' | 'worried' | 'sleepy' | 'love'

interface PetSettings {
  enabled: boolean
  roam: boolean
  muted: boolean
}

const STORAGE_KEY = 'wb-pet-settings'
const PET_W = 148
const PET_H = 154
const EDGE_PAD = 10
const TOP_SAFE = 84
const GRAVITY = 2400

const moodLabels: Record<PetMood, string> = {
  neutral: '平静',
  happy: '开心',
  worried: '担心',
  sleepy: '困倦',
  love: '亲昵',
}

const TOUCH_LINES = [
  '嗯？摸头会变聪明的。',
  '在的在的，我一直在这儿。',
  '嘿嘿，再摸一下也行。',
  '今天也要好好干活呀。',
  '咕噜咕噜…（蹭了蹭你）',
]
const LAND_LINES = ['晕了晕了…', '落地成功！', '下次轻点扔…']
const WAKE_LINES = ['嗯…我醒了。', '叫我干嘛，我在呢。']

function loadSettings(): PetSettings {
  const fallback: PetSettings = { enabled: false, roam: true, muted: false }
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as Partial<PetSettings>
    return {
      enabled: parsed.enabled === true,
      roam: parsed.roam !== false,
      muted: parsed.muted === true,
    }
  } catch {
    return fallback
  }
}

const route = useRoute()
const settings = reactive<PetSettings>(loadSettings())

const hostVisible = computed(() => loggedIn.value
  && !route.path.startsWith('/login')
  && !route.path.startsWith('/s/')
  && !route.path.startsWith('/m'))

const petEl = ref<HTMLDivElement | null>(null)
const canvasEl = ref<HTMLCanvasElement | null>(null)
const menuEl = ref<HTMLDivElement | null>(null)

const state = ref<PetState>('idle')
const mood = ref<PetMood>('neutral')
const facing = ref(-1)
const speech = ref<{ text: string; cls: string } | null>(null)
const menuOpen = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const settingsOpen = ref(false)
const engineFailed = ref(false)

const reduceMotion = typeof window !== 'undefined'
  && typeof window.matchMedia === 'function'
  && window.matchMedia('(prefers-reduced-motion: reduce)').matches

const moodLabel = computed(() => moodLabels[mood.value])
const menuSleepLabel = computed(() => state.value === 'sleep' ? '叫醒它' : '让它休息')
const menuRoamLabel = computed(() => settings.roam ? '停止漫游' : '继续漫游')
const menuMuteLabel = computed(() => settings.muted ? '取消静音' : '静音')

// 高频位置数据放普通对象，避免每帧触发 Vue 响应式重渲染
const pos = {
  x: 0,
  y: 0,
  vx: 0,
  vy: 0,
  target: null as { x: number; y: number } | null,
  speed: 0,
  dragging: false,
  dragMoved: false,
  dragStart: { x: 0, y: 0 },
  dragOffset: { x: 0, y: 0 },
  lastPointer: null as { x: number; y: number; t: number } | null,
  lastInteract: 0,
}

let engine: PetRenderer | null = null
let engineLoading = false
let rafId = 0
let lastT = 0
let nextTimer: ReturnType<typeof setTimeout> | null = null
let speechTimer: ReturnType<typeof setTimeout> | null = null
let clickTimer: ReturnType<typeof setTimeout> | null = null
let touchTimer: ReturnType<typeof setTimeout> | null = null
let chatStubTimer: ReturnType<typeof setTimeout> | null = null
let busy = false

const rand = (a: number, b: number) => a + Math.random() * (b - a)
const clamp = (v: number, a: number, b: number) => Math.max(a, Math.min(b, v))
const pick = <T,>(arr: T[]): T => arr[Math.floor(Math.random() * arr.length)]

function bounds() {
  return {
    minX: EDGE_PAD,
    maxX: Math.max(EDGE_PAD, window.innerWidth - PET_W - EDGE_PAD),
    minY: TOP_SAFE,
    maxY: Math.max(TOP_SAFE, window.innerHeight - PET_H - EDGE_PAD),
  }
}

function applyTransform() {
  const el = petEl.value
  if (!el) return
  el.style.transform = `translate3d(${pos.x.toFixed(2)}px,${pos.y.toFixed(2)}px,0)`
}

function resetPosition() {
  const b = bounds()
  pos.x = clamp(window.innerWidth - PET_W - 90, b.minX, b.maxX)
  pos.y = b.maxY
  pos.target = null
  facing.value = -1
  applyTransform()
}

function showSpeech(text: string, ms = 3200) {
  if (settings.muted) return
  const cls = pos.x < 170 ? 'align-left' : pos.x > window.innerWidth - PET_W - 170 ? 'align-right' : ''
  speech.value = { text, cls }
  if (speechTimer) clearTimeout(speechTimer)
  speechTimer = setTimeout(() => {
    speech.value = null
    speechTimer = null
  }, ms)
}

function hideSpeech() {
  if (speechTimer) clearTimeout(speechTimer)
  speechTimer = null
  speech.value = null
}

function setState(next: PetState) {
  if (state.value !== next) state.value = next
}

function setMood(next: PetMood) {
  if (mood.value !== next) mood.value = next
}

function clearNextTimer() {
  if (nextTimer) clearTimeout(nextTimer)
  nextTimer = null
}

function scheduleNext() {
  clearNextTimer()
  if (!settings.enabled || !hostVisible.value) return
  nextTimer = setTimeout(() => {
    nextTimer = null
    if (!settings.enabled || !hostVisible.value || pos.dragging) return
    if (state.value === 'sleep') return
    if (state.value !== 'idle') return
    const idleFor = performance.now() - pos.lastInteract
    if (idleFor > 28000) {
      goSleep()
      return
    }
    if (!settings.roam || reduceMotion) {
      // 原地待机，稍后再判一次是否进入睡眠
      nextTimer = setTimeout(() => {
        nextTimer = null
        if (state.value === 'idle' && !pos.dragging) scheduleNext()
      }, 1800)
      return
    }
    const b = bounds()
    const full = Math.random() < 0.25
    const ty = full ? rand(b.minY, b.maxY) : rand(Math.max(b.minY, b.maxY - 130), b.maxY)
    startWalk(rand(b.minX, b.maxX), ty)
  }, rand(800, 1800))
}

function startWalk(tx: number, ty: number) {
  if (!settings.enabled || !settings.roam || reduceMotion) return
  const dist = Math.hypot(tx - pos.x, ty - pos.y)
  const running = dist > 420
  pos.target = { x: tx, y: ty }
  pos.speed = running ? 235 : 100
  setState(running ? 'run' : 'walk')
  setMood(running ? 'happy' : 'neutral')
}

function arrived() {
  pos.target = null
  setState('idle')
  if (mood.value !== 'sleepy') setMood('neutral')
  scheduleNext()
}

function wake() {
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') {
    setState('idle')
    setMood('neutral')
    showSpeech(pick(WAKE_LINES), 2400)
  }
}

function goSleep() {
  if (busy || pos.dragging) return
  pos.target = null
  setState('sleep')
  setMood('sleepy')
  hideSpeech()
}

function touch() {
  if (busy) return
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  setState('touch')
  setMood('happy')
  showSpeech(pick(TOUCH_LINES))
  if (touchTimer) clearTimeout(touchTimer)
  touchTimer = setTimeout(() => {
    touchTimer = null
    if (!busy && !pos.dragging && state.value === 'touch') {
      setState('idle')
      setMood('neutral')
      scheduleNext()
    }
  }, 460)
}

function openChatStub() {
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  if (state.value === 'walk' || state.value === 'run') {
    pos.target = null
    setState('idle')
  }
  setMood('love')
  showSpeech('对话与自主思考会在 M2 接入，先单击摸头或者拖拽我吧。', 2800)
  if (chatStubTimer) clearTimeout(chatStubTimer)
  chatStubTimer = setTimeout(() => {
    chatStubTimer = null
    if (mood.value === 'love' && state.value !== 'sleep') setMood('neutral')
  }, 2000)
}

/* ---------- 指针交互 ---------- */
function onPointerDown(e: PointerEvent) {
  if (e.button !== 0) return
  e.preventDefault()
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  const el = petEl.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  pos.dragging = true
  pos.dragMoved = false
  busy = false
  pos.target = null
  pos.dragStart = { x: e.clientX, y: e.clientY }
  pos.dragOffset = { x: e.clientX - rect.left, y: e.clientY - rect.top }
  pos.lastPointer = { x: e.clientX, y: e.clientY, t: performance.now() }
  pos.vx = 0
  pos.vy = 0
  try {
    if (e.pointerId) el.setPointerCapture(e.pointerId)
  } catch { /* 忽略无效 pointerId */ }
  closeMenu()
}

function onPointerMove(e: PointerEvent) {
  if (!pos.dragging) return
  const dx = e.clientX - pos.dragStart.x
  const dy = e.clientY - pos.dragStart.y
  if (!pos.dragMoved && Math.hypot(dx, dy) > 5) {
    pos.dragMoved = true
    setState('drag')
    setMood('neutral')
    hideSpeech()
    clearNextTimer()
  }
  const t = performance.now()
  if (pos.lastPointer) {
    const dt = (t - pos.lastPointer.t) / 1000
    if (dt > 0.001) {
      pos.vx = (e.clientX - pos.lastPointer.x) / dt
      pos.vy = (e.clientY - pos.lastPointer.y) / dt
    }
  }
  pos.lastPointer = { x: e.clientX, y: e.clientY, t }
  pos.x = clamp(e.clientX - pos.dragOffset.x, -20, window.innerWidth - PET_W + 20)
  pos.y = clamp(e.clientY - pos.dragOffset.y, 12, window.innerHeight - PET_H + 10)
  applyTransform()
}

function onPointerUp() {
  if (!pos.dragging) return
  pos.dragging = false
  pos.lastInteract = performance.now()
  if (!pos.dragMoved) {
    if (clickTimer) {
      clearTimeout(clickTimer)
      clickTimer = null
      openChatStub()
    } else {
      clickTimer = setTimeout(() => {
        clickTimer = null
        touch()
      }, 220)
    }
    return
  }
  const speed = Math.hypot(pos.vx, pos.vy)
  if (speed > 260) {
    pos.vx = clamp(pos.vx, -1600, 1600)
    pos.vy = clamp(pos.vy, -1600, 1600)
    setState('thrown')
  } else if (pos.y < bounds().maxY - 40) {
    pos.vx = 0
    pos.vy = 200
    setState('thrown')
  } else {
    pos.y = bounds().maxY
    setState('idle')
    setMood('neutral')
    scheduleNext()
  }
}

function onPointerCancel() {
  if (!pos.dragging) return
  pos.dragging = false
  pos.y = bounds().maxY
  setState('idle')
  scheduleNext()
}

function onPetKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    touch()
  }
}

/* ---------- 右键菜单 ---------- */
function openMenu(cx: number, cy: number) {
  menuX.value = cx
  menuY.value = cy
  menuOpen.value = true
  nextTick(() => {
    const el = menuEl.value
    if (!el) return
    const rect = el.getBoundingClientRect()
    menuX.value = Math.max(8, Math.min(cx, window.innerWidth - rect.width - 8))
    menuY.value = Math.max(8, Math.min(cy, window.innerHeight - rect.height - 8))
  })
}

function closeMenu() {
  menuOpen.value = false
}

function onContextMenu(e: MouseEvent) {
  e.preventDefault()
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  openMenu(e.clientX, e.clientY)
}

function closePet() {
  closeMenu()
  hideSpeech()
  clearNextTimer()
  pos.target = null
  pos.dragging = false
  setState('idle')
  setMood('neutral')
  settings.enabled = false
}

function onMenuAction(action: string) {
  closeMenu()
  if (action === 'touch') {
    touch()
  } else if (action === 'sleep') {
    if (state.value === 'sleep') wake()
    else goSleep()
  } else if (action === 'roam') {
    settings.roam = !settings.roam
    if (!settings.roam && pos.target) {
      pos.target = null
      if (state.value === 'walk' || state.value === 'run') setState('idle')
    }
    if (settings.roam) scheduleNext()
  } else if (action === 'mute') {
    settings.muted = !settings.muted
    if (settings.muted) hideSpeech()
  } else if (action === 'settings') {
    settingsOpen.value = true
  } else if (action === 'close') {
    closePet()
  }
}

function onGlobalPointerDown(e: PointerEvent) {
  if (!menuOpen.value) return
  const target = e.target as Node | null
  if (menuEl.value && target && menuEl.value.contains(target)) return
  closeMenu()
}

function onGlobalKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && menuOpen.value) closeMenu()
}

/* ---------- 3D 引擎 ---------- */
async function ensureEngine() {
  if (engine || engineLoading || engineFailed.value) return
  await nextTick()
  const canvas = canvasEl.value
  if (!canvas) return
  engineLoading = true
  try {
    engine = await createPetEngine(canvas, petGlbUrl)
  } catch (err) {
    console.warn('[pet] 3D 引擎初始化失败，降级为平面角色', err)
    engineFailed.value = true
  } finally {
    engineLoading = false
  }
}

/* ---------- 主循环 ---------- */
function loop(now: number) {
  rafId = requestAnimationFrame(loop)
  const dt = Math.min(0.05, (now - lastT) / 1000)
  lastT = now
  if (!hostVisible.value || !settings.enabled) return
  if (!lastT) lastT = now

  if (pos.dragging) {
    // 位置在 pointermove 中更新
  } else if (state.value === 'thrown') {
    pos.vy += GRAVITY * dt
    pos.x += pos.vx * dt
    pos.y += pos.vy * dt
    const b = bounds()
    if (pos.x < b.minX) {
      pos.x = b.minX
      pos.vx = Math.abs(pos.vx) * 0.55
    }
    if (pos.x > b.maxX) {
      pos.x = b.maxX
      pos.vx = -Math.abs(pos.vx) * 0.55
    }
    if (pos.y < 8) {
      pos.y = 8
      pos.vy = Math.abs(pos.vy) * 0.45
    }
    if (pos.y >= b.maxY) {
      pos.y = b.maxY
      if (Math.abs(pos.vy) > 220) {
        pos.vy = -pos.vy * 0.36
        pos.vx *= 0.72
      } else {
        pos.vy = 0
        pos.vx = 0
        pos.lastInteract = performance.now()
        setState('idle')
        setMood('neutral')
        if (Math.random() < 0.45) showSpeech(pick(LAND_LINES), 2400)
        scheduleNext()
      }
    }
  } else if (pos.target && (state.value === 'walk' || state.value === 'run')) {
    const dx = pos.target.x - pos.x
    const dy = pos.target.y - pos.y
    const dist = Math.hypot(dx, dy)
    const step = pos.speed * dt
    if (Math.abs(dx) > 4) {
      const next = dx >= 0 ? 1 : -1
      if (facing.value !== next) facing.value = next
    }
    if (dist <= step + 2) {
      pos.x = pos.target.x
      pos.y = pos.target.y
      arrived()
    } else {
      pos.x += dx / dist * step
      pos.y += dy / dist * step
    }
  } else if (state.value === 'idle' && !nextTimer && !pos.target) {
    scheduleNext()
  }

  applyTransform()
  if (engine && engine.ok) engine.render(state.value, now / 1000, facing.value, mood.value)
}

/* ---------- 设置保存与联动 ---------- */
let saveReady = false
watch(settings, () => {
  if (!saveReady) return
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings))
  } catch { /* 忽略存储异常 */ }
}, { deep: true })

watch(() => settings.enabled, (enabled) => {
  if (!saveReady) return
  if (enabled) {
    resetPosition()
    pos.lastInteract = performance.now()
    ensureEngine()
    scheduleNext()
  } else {
    clearNextTimer()
    closeMenu()
    hideSpeech()
    pos.target = null
    pos.dragging = false
    setState('idle')
    setMood('neutral')
  }
})

watch(() => settings.roam, (roam) => {
  if (!roam && pos.target) {
    pos.target = null
    if (state.value === 'walk' || state.value === 'run') setState('idle')
  }
  if (roam && settings.enabled) scheduleNext()
})

watch(() => settings.muted, (muted) => {
  if (muted) hideSpeech()
})

watch(hostVisible, (visible) => {
  if (!visible) {
    closeMenu()
    hideSpeech()
  } else if (settings.enabled) {
    ensureEngine()
    scheduleNext()
  }
})

onMounted(() => {
  saveReady = true
  pos.lastInteract = performance.now()
  window.addEventListener('pointerdown', onGlobalPointerDown, true)
  window.addEventListener('keydown', onGlobalKeydown)
  if (settings.enabled && hostVisible.value) {
    nextTick(() => {
      resetPosition()
      ensureEngine()
      scheduleNext()
    })
  }
  rafId = requestAnimationFrame(loop)
})

onUnmounted(() => {
  cancelAnimationFrame(rafId)
  clearNextTimer()
  if (speechTimer) clearTimeout(speechTimer)
  if (clickTimer) clearTimeout(clickTimer)
  if (touchTimer) clearTimeout(touchTimer)
  if (chatStubTimer) clearTimeout(chatStubTimer)
  window.removeEventListener('pointerdown', onGlobalPointerDown, true)
  window.removeEventListener('keydown', onGlobalKeydown)
  engine?.dispose()
  engine = null
})
</script>

<template>
  <div v-if="hostVisible" class="pet-host">
    <!-- 未启用：右下角入口 -->
    <button
      v-if="!settings.enabled"
      type="button"
      class="pet-launcher"
      aria-label="打开桌面伙伴设置"
      @click="settingsOpen = true"
    >
      <svg viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect x="4" y="6" width="12" height="10" rx="4" />
        <path d="M10 3v3M7 10.5h.5M12.5 10.5h.5M8 13.5h4" />
      </svg>
      <span>桌面伙伴</span>
    </button>

    <!-- 启用：宠物全局悬浮层 -->
    <div v-else class="pet-layer">
      <div
        ref="petEl"
        class="pet"
        :data-state="state"
        :data-mood="mood"
        role="button"
        tabindex="0"
        aria-label="桌面宠物：单击互动，双击对话，拖拽移动，右键打开菜单"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointercancel="onPointerCancel"
        @dblclick.prevent
        @contextmenu="onContextMenu"
        @keydown="onPetKeydown"
      >
        <div class="pet-shadow" aria-hidden="true"></div>
        <canvas
          ref="canvasEl"
          class="pet-canvas"
          :class="{ 'is-hidden': engineFailed }"
          width="296"
          height="296"
          aria-hidden="true"
        ></canvas>
        <svg
          v-if="engineFailed"
          class="pet-fallback"
          viewBox="0 0 120 120"
          aria-hidden="true"
        >
          <rect x="20" y="27" width="80" height="76" rx="28" fill="var(--c-accent-bg)" stroke="var(--c-border-strong)" stroke-width="2" />
          <rect x="32" y="42" width="56" height="42" rx="17" fill="var(--c-accent)" />
          <circle cx="48" cy="60" r="4.5" fill="var(--c-text-on-accent)" />
          <circle cx="72" cy="60" r="4.5" fill="var(--c-text-on-accent)" />
          <path d="M54 70q6 4 12 0" stroke="var(--c-text-on-accent)" stroke-width="2.4" fill="none" stroke-linecap="round" />
          <path d="M28 34l4-15 13 9zM92 34l-4-15-13 9z" fill="var(--c-accent-bg)" stroke="var(--c-border-strong)" stroke-width="2" stroke-linejoin="round" />
        </svg>
        <div v-if="speech" class="pet-speech" :class="speech.cls">{{ speech.text }}</div>
      </div>

      <div
        v-if="menuOpen"
        ref="menuEl"
        class="pet-menu"
        role="menu"
        :style="{ left: menuX + 'px', top: menuY + 'px' }"
        @pointerdown.stop
      >
        <button type="button" role="menuitem" @click="onMenuAction('touch')">摸摸头</button>
        <button type="button" role="menuitem" @click="onMenuAction('sleep')">{{ menuSleepLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('roam')">{{ menuRoamLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('mute')">{{ menuMuteLabel }}</button>
        <div class="pet-menu-sep" role="separator"></div>
        <button type="button" role="menuitem" @click="onMenuAction('settings')">设置</button>
        <button type="button" role="menuitem" class="is-danger" @click="onMenuAction('close')">关闭宠物</button>
      </div>
    </div>

    <ModalShell
      v-if="settingsOpen"
      title="桌面伙伴"
      width="420px"
      @close="settingsOpen = false"
    >
      <div class="pet-settings">
        <div class="pet-row">
          <div class="pet-row-text">
            <b>启用桌面宠物</b>
            <p>在页面内自由漫游的 3D 小伙伴（默认关闭）</p>
          </div>
          <Switch v-model="settings.enabled" label="启用桌面宠物" />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>允许自由漫游</b>
            <p>在视口内随机走动；关闭后待在原地</p>
          </div>
          <Switch v-model="settings.roam" label="允许自由漫游" />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>静音</b>
            <p>不显示文字气泡，动作与 3D 动画保留</p>
          </div>
          <Switch v-model="settings.muted" label="静音" />
        </div>
        <div class="pet-note">
          <span>当前状态：{{ state }} · {{ moodLabel }}</span>
          <span>M1 提供 Three.js + GLB 渲染、漫游与互动；AI 自主思考将在 M2 接入。</span>
        </div>
      </div>
      <template #actions>
        <Button @click="resetPosition">重置位置</Button>
        <Button variant="primary" @click="settingsOpen = false">完成</Button>
      </template>
    </ModalShell>
  </div>
</template>

<style scoped>
.pet-host {
  font-family: inherit;
}

/* ---------- 入口按钮 ---------- */
.pet-launcher {
  position: fixed;
  right: var(--sp-4);
  bottom: var(--sp-4);
  z-index: var(--z-pet);
  display: inline-flex;
  align-items: center;
  gap: var(--sp-2);
  height: var(--ctl-md);
  padding: 0 var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-pill);
  background: var(--c-bg-raised);
  color: var(--c-text-dim);
  font-family: inherit;
  font-size: var(--fs-2);
  font-weight: var(--fw-medium);
  box-shadow: var(--sh-card);
  cursor: pointer;
  transition: border-color var(--dur-fast), color var(--dur-fast), background var(--dur-fast);
}
.pet-launcher:hover {
  border-color: var(--c-border-strong);
  color: var(--c-text);
  background: var(--c-bg-hover);
}
.pet-launcher:focus-visible {
  outline: none;
  box-shadow: var(--sh-focus);
}

/* ---------- 全屏宠物层 ---------- */
.pet-layer {
  position: fixed;
  inset: 0;
  z-index: var(--z-pet);
  overflow: hidden;
  pointer-events: none;
}
.pet {
  position: absolute;
  left: 0;
  top: 0;
  width: 148px;
  height: 154px;
  pointer-events: auto;
  cursor: grab;
  user-select: none;
  touch-action: none;
  will-change: transform;
}
.pet:active {
  cursor: grabbing;
}
.pet:focus-visible {
  outline: none;
}
.pet-shadow {
  position: absolute;
  left: 50%;
  bottom: var(--sp-1);
  width: 84px;
  height: 18px;
  transform: translateX(-50%);
  border-radius: var(--r-pill);
  background: radial-gradient(closest-side, var(--c-backdrop-soft), transparent);
  opacity: .85;
  transition: transform var(--dur-fast), opacity var(--dur-fast);
}
.pet[data-state="thrown"] .pet-shadow,
.pet[data-state="drag"] .pet-shadow {
  transform: translateX(-50%) scale(.85);
  opacity: .65;
}
.pet-canvas {
  position: relative;
  display: block;
  width: 148px;
  height: 148px;
  filter: drop-shadow(0 8px 12px var(--c-backdrop-soft));
  animation: pet-bob 2.6s ease-in-out infinite;
}
.pet-canvas.is-hidden {
  display: none;
}
.pet[data-state="walk"] .pet-canvas,
.pet[data-state="run"] .pet-canvas {
  animation-duration: .5s;
}
.pet[data-state="sleep"] .pet-canvas {
  animation-duration: 3.4s;
}
.pet-fallback {
  display: block;
  width: 148px;
  height: 148px;
  animation: pet-bob 2.6s ease-in-out infinite;
}
@keyframes pet-bob {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-3px); }
}

/* 气泡 */
.pet-speech {
  position: absolute;
  left: 50%;
  bottom: calc(100% - 2px);
  transform: translateX(-50%);
  min-width: 56px;
  max-width: 230px;
  padding: var(--sp-1) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: var(--c-bg-raised);
  color: var(--c-text);
  font-size: var(--fs-1);
  line-height: var(--lh-base);
  box-shadow: var(--sh-card);
  pointer-events: none;
  z-index: var(--z-local-3);
}
.pet-speech.align-left {
  transform: translateX(-14%);
}
.pet-speech.align-right {
  transform: translateX(-86%);
}
.pet-speech::after {
  content: "";
  position: absolute;
  left: 50%;
  bottom: -5px;
  width: 8px;
  height: 8px;
  transform: translateX(-50%) rotate(45deg);
  border-right: 1px solid var(--c-border);
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg-raised);
}

/* 右键菜单 */
.pet-menu {
  position: fixed;
  z-index: var(--z-context-menu);
  min-width: 158px;
  padding: var(--sp-1);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: var(--c-bg-raised);
  box-shadow: var(--sh-popover);
  pointer-events: auto;
}
.pet-menu button {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  width: 100%;
  padding: var(--sp-1) var(--sp-2);
  border: none;
  border-radius: var(--r-sm);
  background: transparent;
  color: var(--c-text);
  font-family: inherit;
  font-size: var(--fs-2);
  text-align: left;
  cursor: pointer;
}
.pet-menu button:hover {
  background: var(--c-bg-hover);
}
.pet-menu button.is-danger {
  color: var(--c-err);
}
.pet-menu-sep {
  height: 1px;
  margin: var(--sp-1) var(--sp-2);
  background: var(--c-border-soft);
}

/* 设置弹窗 */
.pet-settings {
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
}
.pet-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--sp-4);
}
.pet-row-text {
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  min-width: 0;
}
.pet-row-text b {
  color: var(--c-text);
  font-size: var(--fs-3);
  font-weight: var(--fw-medium);
}
.pet-row-text p {
  margin: 0;
  color: var(--c-text-mute);
  font-size: var(--fs-2);
  line-height: var(--lh-base);
}
.pet-note {
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  padding: var(--sp-2) var(--sp-3);
  border-radius: var(--r-md);
  background: var(--c-bg-sunken);
  color: var(--c-text-mute);
  font-size: var(--fs-1);
  line-height: var(--lh-base);
}

@media (prefers-reduced-motion: reduce) {
  .pet-canvas,
  .pet-fallback,
  .pet-shadow,
  .pet-launcher {
    animation: none;
    transition: none;
  }
}
</style>
