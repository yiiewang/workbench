<script setup lang="ts">
// 桌面宠物：全局悬浮层（统一 2D 桌宠，正式接入 Pet2D 引擎）。
// 分层：
// - PetLayer：唯一位置/物理/行为状态协调者 —— 启用开关、设置/菜单/音效、位置与位置记忆、
//   自主漫游、拖拽、抛掷重力与边界碰撞、AI 面板/FAB 避让、窗口尺寸适配。
// - Pet2D（controlled 受控模式）：素材加载、Canvas 渲染、动画播放/交叉淡入、朝向/视线/按压表现；
//   不创建内部行为机、不绑定指针监听、不控制位置，避免双重状态/位置控制。
// 历史：交互与物理逻辑保留自原 PetLayer；3D 引擎（Three.js/GLB/水豚/小熊旧引擎）已退役。
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { loggedIn } from '../../stores/auth'
import { openPetSettings, petSettingsOpen } from '../../composables/usePetUi'
import { playMeow, stopMeow } from '../../lib/petSound'
import ModalShell from '../ui/ModalShell.vue'
import Switch from '../ui/Switch.vue'
import Button from '../ui/Button.vue'
import Segmented from '../ui/Segmented.vue'
import Pet2D from '../../pet2d/components/Pet2D.vue'
import { PetAIController, DEFAULT_PET_AI_CONFIG } from '../../pet2d/ai/PetAIController'
import { PetIntentExecutor } from '../../pet2d/ai/PetIntentExecutor'
import type { PetAIProvider } from '../../pet2d/ai/PetAIProvider'
import { HttpPetAIProvider } from '../../pet2d/ai/HttpPetAIProvider'
import { choosePetLocalDecision } from '../../pet2d/ai/PetLocalRules'
import { createPetLayerAdapter } from '../../living-pet/adapter/PetLayerAdapter'
import { registerPetLayerAdapter } from '../../living-pet/adapter/registry'
import {
  createPetFeatureConsentConsumer,
  PET_FEATURE_CONSENT_KEYS,
  normalizePetVisualPlayfulnessState,
  type PetFeatureConsentKey,
  type PetFeatureConsentState,
  type PetVisualPlayfulnessState,
} from '../../living-pet/runtime/PetFeatureConsent'
import { chooseNaturalPetLocalDecision, takeNaturalPetBehaviorProposal, takePetBehaviorProposal } from '../../living-pet/behavior/PetBehaviorCoordinator'
import type { PetBehaviorHostSnapshot } from '../../living-pet/behavior/PetBehaviorProposal'
import {
  createUIWorldFeatureConsentConsumer,
  createUIWorldMoveConsumer,
  type UIWorldMoveRefreshOutcome,
  type UIWorldMoveSuggestion,
  type UIWorldFeatureFlagsState,
} from '../../living-pet/world/UIWorldMoveSuggestion'
import { DEFAULT_PET_PERSONALITY } from '../../pet2d/ai/PetPersonality'
import { isHostEligibleForPetAI, type PetAIHostSnapshot } from '../../pet2d/ai/PetContext'
import { usePetChat, type PetChatTrigger } from '../../composables/usePetChat'
import { AttentionObserver } from '../../living-pet/attention/AttentionObserver'
import { registerPetFocusSink, setPetFocus, clearPetFocusIfModule, getPetFocus } from '../../composables/usePetFocus'
import { activeTabPath } from '../../stores/indexStore'
import { listPetReactions, postPetAttention } from '../../api/pet'
import type { PetIntent } from '../../pet2d/ai/PetIntent'
import { CHARACTER_REGISTRY, DEFAULT_CHARACTER } from '../../pet2d/core/appConfig'
import type { CharacterMeta, PetBehavior, PetFacing } from '../../pet2d/core/types'

type PetState = 'idle' | 'walk' | 'run' | 'jump' | 'sit' | 'sleep' | 'stretch' | 'groom' | 'look' | 'paw' | 'think' | 'drag' | 'thrown' | 'touch' | 'puff' | 'pounce'
type PetMood = 'neutral' | 'happy' | 'worried' | 'sleepy' | 'love'

type PetVisualPlayfulnessIntensity = 'low' | 'medium' | 'high'

interface PetSettings {
  enabled: boolean
  roam: boolean
  muted: boolean
  /** 内置角色 id（frontend/src/pet2d/assets/<id>）；开发模式可为 local:<id> 本地临时角色 */
  character: string
  /** AI 自主思考开关（默认关闭；关闭后立即取消 AI 请求/定时器，完全使用本地规则） */
  aiEnabled: boolean
  /** 视觉恶作剧强度；默认 low，仍需独立 visualPlayfulness 开关开启才播放 */
  visualPlayfulnessIntensity: PetVisualPlayfulnessIntensity
}

interface PetCharacterOption {
  label: string
  value: string
}

interface LocalPetEntry {
  id: string
  displayName: string
  description?: string
  manifest: string
}

const STORAGE_KEY = 'wb-pet-settings'
const POSITION_KEY = 'wb-pet-position'
const LOCAL_CHARACTER_PREFIX = 'local:'
const PET_SIZE = 64
const PET_W = PET_SIZE
const PET_H = PET_SIZE
const VISUAL_COPY_RIGHT_MARGIN = 24
const SPEECH_VIEW_MARGIN = 12
const SPEECH_GAP = 8
const SPEECH_ARROW_INSET = 20
const SPEECH_BORDER_WIDTH = 1
const PET_CHAT_AI_PANEL_COOLDOWN_MS = 30_000
const PET_CHAT_IDLE_AFTER_MS = 120_000
const PET_CHAT_IDLE_COOLDOWN_MS = 300_000
const PET_CHAT_IDLE_CHECK_INTERVAL_MS = 30_000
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

// 旧语义状态 → Pet2D 标准行为状态（其余状态名与 Pet2D 标准行为一致）
const STATE_TO_PET2D: Partial<Record<PetState, PetBehavior>> = {
  pounce: 'jump',
  puff: 'idle',
  think: 'look',
  touch: 'paw',
}

function toPet2DBehavior(value: PetState): PetBehavior {
  return (STATE_TO_PET2D[value] ?? value) as PetBehavior
}

function isLocalCharacterId(value: string): boolean {
  return value.startsWith(LOCAL_CHARACTER_PREFIX)
}

/** 设置兼容：旧版角色 id（bear/capybara/cat 等）已退役，自动回退当前默认角色；生产环境的本地测试角色也回退默认。 */
function sanitizeCharacter(raw: unknown): string {
  const value = typeof raw === 'string' ? raw : ''
  if (!value) return DEFAULT_CHARACTER
  if (isLocalCharacterId(value)) return import.meta.env.DEV ? value : DEFAULT_CHARACTER
  return value in CHARACTER_REGISTRY ? value : DEFAULT_CHARACTER
}

function loadSettings(): PetSettings {
  const fallback: PetSettings = {
    enabled: false,
    roam: true,
    muted: false,
    character: DEFAULT_CHARACTER,
    aiEnabled: false,
    visualPlayfulnessIntensity: 'low',
  }
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as Partial<PetSettings> & { bearMigrated?: boolean }
    return {
      enabled: parsed.enabled === true,
      roam: parsed.roam !== false,
      muted: parsed.muted === true,
      character: sanitizeCharacter(parsed.character),
      aiEnabled: parsed.aiEnabled === true,
      visualPlayfulnessIntensity: parsed.visualPlayfulnessIntensity === 'high'
        ? 'high'
        : parsed.visualPlayfulnessIntensity === 'medium'
          ? 'medium'
          : 'low',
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
const bubbleAnchorEl = ref<HTMLDivElement | null>(null)
const menuEl = ref<HTMLDivElement | null>(null)
const pet2dRef = ref<InstanceType<typeof Pet2D> | null>(null)

const state = ref<PetState>('idle')
const mood = ref<PetMood>('neutral')
const pet2dReady = ref(false)
const pet2dError = ref<string | null>(null)
const pet2dLabel = ref('')
const speech = ref<{ text: string } | null>(null)
const speechLiveText = ref('')
const speechLayout = ref({ shiftX: 0, arrowX: 0, below: false })
const speechStyle = computed<Record<string, string>>(() => ({
  '--pet-speech-shift-x': `${speechLayout.value.shiftX}px`,
  '--pet-speech-arrow-x': speechMetrics.width > 0 ? `${speechLayout.value.arrowX}px` : '50%',
}))
const petHostStyle: Record<string, string> = { '--pet-size': `${PET_SIZE}px` }
const petChat = usePetChat()
const { active: petChatActive, lines: petChatLines, input: petChatInput, streaming: petChatStreaming } = petChat
const petChatControlsVisible = ref(false)
const petChatLatestPetLine = computed(() => [...petChatLines.value].reverse().find((line) => line.role === 'pet') || null)
const petChatDisplayText = computed(() => {
  const line = petChatLatestPetLine.value
  if (!line) return ''
  if (line.text) return line.text
  return line.pending ? '正在想…' : ''
})
const petChatErrorText = computed(() => petChatLatestPetLine.value?.error || '')
const petChatReplyPlaceholder = computed(() => {
  const text = (petChatLatestPetLine.value?.text || '').replace(/\s+/g, ' ').trim()
  if (!text) return '回复它…'
  const snippet = text.length > 12 ? text.slice(0, 12) + '…' : text
  return `关于“${snippet}”您想问什么`
})
const PET_CHAT_AUTO_HIDE_MS = 15_000
let petChatHideTimer: ReturnType<typeof setTimeout> | null = null
const visualCopy = ref<{ x: number; y: number; facing: PetFacing; behavior: PetBehavior; startedAt: number; durationMs: number } | null>(null)
let visualCopyGateAt = 0
const menuOpen = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const facing = ref<PetFacing | null>(null)
const lookX = ref(0)
const lookY = ref(0)
const pressed = ref(false)
const localPets = ref<LocalPetEntry[]>([])

const reducedMotionMedia = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-reduced-motion: reduce)')
  : null
const reduceMotion = ref(reducedMotionMedia?.matches === true)

const builtinCharacterOptions = computed<PetCharacterOption[]>(() => {
  const entries = Object.entries(CHARACTER_REGISTRY)
  if (entries.length === 0) return [{ label: DEFAULT_CHARACTER, value: DEFAULT_CHARACTER }]
  return entries.map(([id, entry]) => ({
    label: (entry.label || id).split(' · ')[0] || id,
    value: id,
  }))
})

const localPetMap = computed(() => new Map(localPets.value.map((pet) => [`${LOCAL_CHARACTER_PREFIX}${pet.id}`, pet])))

const characterOptions = computed<PetCharacterOption[]>(() => {
  const list = [...builtinCharacterOptions.value]
  if (import.meta.env.DEV) {
    for (const pet of localPets.value) {
      list.push({ label: `本地·${pet.displayName}`, value: `${LOCAL_CHARACTER_PREFIX}${pet.id}` })
    }
  }
  return list
})

const isLocalCharacter = computed(() => isLocalCharacterId(settings.character))
const currentCharacterLabel = computed(() => characterOptions.value.find((item) => item.value === settings.character)?.label || settings.character)
const characterDescription = computed(() => {
  if (isLocalCharacter.value) return '本地临时测试素材（仅开发验证，不入库、不打包）；正式发布前替换为原创 2D 素材。'
  const note = CHARACTER_REGISTRY[settings.character]?.note
  return note || '内置 2D 桌宠角色（Canvas 2D，Pet2D 引擎，manifest 驱动）。'
})

const pet2dBehavior = computed<PetBehavior>(() => toPet2DBehavior(state.value))

function setCharacter(value: string | number) {
  const next = String(value)
  if (characterOptions.value.some((item) => item.value === next)) {
    settings.character = next
  }
}

const moodLabel = computed(() => moodLabels[mood.value])
const menuSleepLabel = computed(() => state.value === 'sleep' ? '叫醒它' : '让它休息')
const menuSitLabel = computed(() => state.value === 'sit' ? '站起来' : '坐下')
const menuRoamLabel = computed(() => settings.roam ? '停止漫游' : '继续漫游')
const menuMuteLabel = computed(() => settings.muted ? '取消静音' : '静音')

// 高频位置数据放普通对象，避免每帧触发 Vue 响应式重渲染；位置唯一控制者为 PetLayer。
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

type TargetOwner = 'none' | 'floor' | 'world'
interface ActiveWorldMove {
  suggestion: UIWorldMoveSuggestion
  validatedRevision: number
  validatedCapturedAt: number
}
let targetOwner: TargetOwner = 'none'
let activeWorldMove: ActiveWorldMove | null = null

// 阶段 9.2B：独立只读 Consumer/Consent Port；PetLayer 不直接依赖 Host/UIWorldObserver/FeatureFlags。
const worldMovePort = createUIWorldMoveConsumer()
const worldFeatureConsentPort = createUIWorldFeatureConsentConsumer()
const petFeatureConsentPort = createPetFeatureConsentConsumer()
const worldGeometryEnabled = ref(false)
const worldMoveEnabled = ref(false)
const worldFeatureConsentAvailable = ref(false)
let unsubscribeWorldFeatureConsent: (() => void) | null = null
type PetFeatureConsentDraft = { -readonly [K in keyof PetFeatureConsentState]: PetFeatureConsentState[K] }
const petFeatureConsent = reactive<PetFeatureConsentDraft>({
  activity: false,
  businessEvents: false,
  behaviorPolicy: false,
  businessReminders: false,
  visualPlayfulness: false,
  attention: false,
})
const petFeatureConsentAvailable = ref(false)
let unsubscribePetFeatureConsent: (() => void) | null = null
const visualPlayfulness = computed(
  (): PetVisualPlayfulnessState => normalizePetVisualPlayfulnessState({
    enabled: petFeatureConsent.visualPlayfulness === true,
    intensity: settings.visualPlayfulnessIntensity,
  }),
)
const worldGeometryEnabledModel = computed<boolean>({
  get: () => worldGeometryEnabled.value,
  set: (value) => setWorldGeometryEnabled(value === true),
})
const worldMoveEnabledModel = computed<boolean>({
  get: () => worldMoveEnabled.value,
  set: (value) => setWorldMoveEnabled(value === true),
})
const activityEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.activity,
  set: (value) => setPetFeatureConsent('activity', value === true),
})
const businessEventsEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.businessEvents,
  set: (value) => setPetFeatureConsent('businessEvents', value === true),
})
const behaviorPolicyEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.behaviorPolicy,
  set: (value) => setPetFeatureConsent('behaviorPolicy', value === true),
})
const businessRemindersEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.businessReminders,
  set: (value) => setPetFeatureConsent('businessReminders', value === true),
})
const visualPlayfulnessEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.visualPlayfulness,
  set: (value) => setPetFeatureConsent('visualPlayfulness', value === true),
})
const attentionEnabledModel = computed<boolean>({
  get: () => petFeatureConsent.attention,
  set: (value) => setPetFeatureConsent('attention', value === true),
})
watch([activeTabPath, () => route.path], ([path, routePath]) => {
  if (!routePath.startsWith('/file')) {
    const cur = getPetFocus()
    if (cur && cur.module === 'file') clearPetFocusIfModule('file')
    return
  }
  const clean = String(path || '').trim().replace(/^\/+/, '')
  if (clean) setPetFocus({ module: 'file', objectType: 'file', objectId: clean, mode: 'view' })
  else setPetFocus({ module: 'file', objectType: 'none', objectId: '', mode: 'view' })
}, { immediate: true })

const attentionObserver = new AttentionObserver({
  enabled: () => petFeatureConsent.attention === true && settings.enabled === true && settings.muted !== true && settings.aiEnabled === true,
  getRoutePath: () => (typeof window !== 'undefined' ? window.location.pathname : ''),
  post: postPetAttention,
})
let petReactionPollTimer: ReturnType<typeof setInterval> | null = null
let petReactionFirstTimer: ReturnType<typeof setTimeout> | null = null
let petReactionPolling = false
async function pollPetReactions(): Promise<void> {
  if (petReactionPolling || !petLayerMounted || !settings.enabled || settings.muted || !settings.aiEnabled) return
  if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return
  if (petChatActive.value || petChatStreaming.value || petChatControlsVisible.value) return
  petReactionPolling = true
  try {
    const list = await listPetReactions()
    if (!list.length) return
    if (petChatActive.value || petChatStreaming.value || petChatControlsVisible.value) return
    const first = list.find((r) => r && typeof r.text === 'string' && r.text.trim())
    if (first) petChat.presentSuggestion(first.text)
  } catch { /* 拉取失败静默 */ } finally { petReactionPolling = false }
}
const visualIntensityOptions: { label: string; value: PetVisualPlayfulnessIntensity }[] = [
  { label: '低', value: 'low' },
  { label: '中', value: 'medium' },
  { label: '高', value: 'high' },
]
function setVisualIntensity(value: string | number): void {
  const next = value === 'high' || value === 'medium' ? value : 'low'
  settings.visualPlayfulnessIntensity = next
  clearVisualPlayfulness('intensity-changed')
}

let rafId = 0
let lastT = 0
let nextTimer: ReturnType<typeof setTimeout> | null = null
interface PendingWorldRefresh {
  readonly token: number
  readonly requestId: number
  outcome: UIWorldMoveRefreshOutcome | null
}
let pendingWorldRefresh: PendingWorldRefresh | null = null
let worldRefreshToken = 0
let speechLayoutRequest = 0
const speechMetrics = { width: 0, height: 0 }
let speechTimer: ReturnType<typeof setTimeout> | null = null
let pendingChatTrigger: PetChatTrigger | null = null
let lastAiPanelChatAt = Number.NEGATIVE_INFINITY
let lastIdleChatAt = Number.NEGATIVE_INFINITY
let lastIdleChatCheckAt = 0
let chatRequestInFlight = false
let clickTimer: ReturnType<typeof setTimeout> | null = null
let actionTimer: ReturnType<typeof setTimeout> | null = null
let wakeSpeechTimer: ReturnType<typeof setTimeout> | null = null
let posSaveTimer: ReturnType<typeof setTimeout> | null = null
let busy = false
let initializing = true
// 阶段 7.3：仅在 PetLayer 消费行为策略建议时短暂放行本地建议意图门卫；
// 不改变 AI 意图的 settings.aiEnabled 要求，也不绕过 PetIntentExecutor 白名单与宿主其他门卫。
let allowLocalBehaviorIntent = false
let lastSavedPos = { x: Number.NaN, y: Number.NaN }
const mouse = { x: -9999, y: -9999, inside: false }

const rand = (a: number, b: number) => a + Math.random() * (b - a)
const clamp = (v: number, a: number, b: number) => Math.max(a, Math.min(b, v))
const pick = <T,>(arr: T[]): T => arr[Math.floor(Math.random() * arr.length)]

/* ---------- 独立 AI 行为层（Mock 阶段；仅通过只读快照 + 窄端口与 PetLayer 通信） ---------- */
function getAIHostSnapshot(): PetAIHostSnapshot {
  const width = typeof window !== 'undefined' ? Math.max(1, window.innerWidth) : 1
  const centerX = pos.x + PET_W / 2
  const zone: PetAIHostSnapshot['zone'] = centerX < width * 0.33 ? 'left' : centerX > width * 0.67 ? 'right' : 'center'
  return {
    characterId: settings.character,
    characterLabel: currentCharacterLabel.value,
    state: state.value,
    mood: mood.value,
    enabled: settings.enabled,
    hostVisible: hostVisible.value,
    documentHidden: typeof document !== 'undefined' ? document.hidden : false,
    roam: settings.roam,
    reducedMotion: reduceMotion.value,
    menuOpen: menuOpen.value,
    dragging: pos.dragging,
    busy,
    idleMs: Math.max(0, performance.now() - pos.lastInteract),
    zone,
  }
}

/** 阶段 7.3：构造行为策略只读宿主快照（字段严格最少，不含坐标/ref/DOM/AI 内部状态）。 */
function getBehaviorHostSnapshot(): PetBehaviorHostSnapshot {
  const snap = getAIHostSnapshot()
  return {
    enabled: snap.enabled,
    hostVisible: snap.hostVisible,
    documentHidden: snap.documentHidden,
    roam: snap.roam,
    reducedMotion: snap.reducedMotion,
    menuOpen: snap.menuOpen,
    dragging: snap.dragging,
    busy: snap.busy,
    state: snap.state,
    hasTarget: !!pos.target,
    now: Date.now(),
  }
}

/** 宿主最终权限/状态校验（AI 意图执行前必须经过；拖动/一次性/菜单/隐藏/睡眠/关闭漫游等一票否决）。 */
function canExecutePetIntent(_intent: PetIntent): boolean {
  if (!settings.enabled) return false
  if (!settings.aiEnabled && !allowLocalBehaviorIntent) return false
  if (!isHostEligibleForPetAI(getAIHostSnapshot())) return false
  if (!settings.roam || reduceMotion.value) return false
  if (pos.dragging || menuOpen.value || busy) return false
  if (state.value !== 'idle' || pos.target) return false
  return true
}

/** 将已校验的 AI 意图交给现有受保护方法执行；不接收坐标/目标点，目标点由本地 safeTarget 决定。 */
function executePetIntent(intent: PetIntent): boolean {
  if (!canExecutePetIntent(intent)) return false
  const action = intent.action
  if (action === 'idle') {
    setState('idle')
    setMood('neutral')
    return true
  }
  if (action === 'walk' || action === 'run') {
    refreshObstacles(performance.now())
    const target = safeTarget()
    const dist = Math.hypot(target.x - pos.x, target.y - pos.y)
    if (!Number.isFinite(dist)) return false
    activeWorldMove = null
    targetOwner = 'floor'
    pos.target = { x: target.x, y: target.y }
    pos.speed = action === 'run' ? 235 : 100
    if (target.x !== pos.x) facing.value = target.x < pos.x ? 'left' : 'right'
    setState(action)
    setMood(action === 'run' ? 'happy' : 'neutral')
    return true
  }
  if (action === 'look') {
    const duration = Math.min(5000, Math.max(800, Math.round(intent.duration)))
    playAction('look', duration, undefined, false)
    return state.value === 'look'
  }
  if (action === 'sit' || action === 'groom') {
    const duration = Math.min(8000, Math.max(1500, Math.round(intent.duration)))
    playAction(action, duration, undefined, false)
    return state.value === action
  }
  if (action === 'stretch' || action === 'paw' || action === 'jump') {
    const fallback = action === 'stretch' ? 2333 : action === 'paw' ? 1000 : 1300
    playAction(action, actionDurationFor(action, fallback), undefined, false)
    return state.value === action
  }
  return false
}

const petAIExecutor = new PetIntentExecutor({
  canExecutePetIntent: (intent) => canExecutePetIntent(intent),
  executePetIntent: (intent) => executePetIntent(intent),
})
// 真实 AI 接入（阶段 6-3）：默认使用后端独立接口 POST /api/pet/think（复用现有 AI 网关，不接触 API Key）；
// 失败/超时/未登录/未配置时由控制器自动回退本地规则。DEV 下保留 window.__petAI.setProvider 供 Mock 测试注入。
const defaultPetAIProvider: PetAIProvider = new HttpPetAIProvider()
const aiController = new PetAIController({
  provider: defaultPetAIProvider,
  personality: DEFAULT_PET_PERSONALITY,
  config: DEFAULT_PET_AI_CONFIG,
})
aiController.setEnabled(settings.aiEnabled)

// 阶段 7.1：仅通过窄 Adapter 向 Runtime 暴露生命周期/只读可见性快照；
// 不暴露 ref/坐标/物理，最终位置/交互/AI 控制仍由 PetLayer 持有。
let petLayerMounted = false
const petLayerAdapter = createPetLayerAdapter({
  getSnapshot: () => ({
    mounted: petLayerMounted,
    hostVisible: hostVisible.value,
    enabled: settings.enabled,
    pageVisible: hostVisible.value && (typeof document === 'undefined' ? false : !document.hidden),
  }),
  onPause: () => {
    // Runtime 暂停时转接既有 AI suspend；不控制位置/物理/动画。
    aiController.suspend()
  },
  onResume: () => {
    // 与既有生命周期一致，恢复仅作用于已启用的 AI 控制器；物理/交互保持 PetLayer 自主。
    aiController.resume()
  },
})

if (import.meta.env.DEV && typeof window !== 'undefined') {
  ;(window as unknown as Record<string, unknown>).__petAI = {
    setProvider: (provider: PetAIProvider) => aiController.setProvider(provider),
    getStats: () => aiController.getStats(),
    getEmotion: () => aiController.getEmotion(),
  }
}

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
  const translate = `translate3d(${pos.x.toFixed(2)}px,${pos.y.toFixed(2)}px,0)`
  el.style.transform = translate
  const bubbleAnchor = bubbleAnchorEl.value
  if (bubbleAnchor) bubbleAnchor.style.transform = translate
  if (speech.value || petChatActive.value) updateSpeechLayout()
}

/* ---------- 位置记忆 ---------- */
function savePositionNow(): void {
  if (!settings.enabled) return
  const x = Math.round(pos.x * 100) / 100
  const y = Math.round(pos.y * 100) / 100
  if (x === lastSavedPos.x && y === lastSavedPos.y) return
  lastSavedPos = { x, y }
  try {
    localStorage.setItem(POSITION_KEY, JSON.stringify({ version: 1, x, y }))
  } catch {
    /* 忽略存储异常 */
  }
}

function scheduleSavePosition(): void {
  if (!settings.enabled || posSaveTimer) return
  posSaveTimer = setTimeout(() => {
    posSaveTimer = null
    savePositionNow()
  }, 400)
}

function readSavedPosition(): { x: number; y: number } | null {
  try {
    const raw = localStorage.getItem(POSITION_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as { x?: unknown; y?: unknown }
    if (
      typeof parsed.x !== 'number'
      || typeof parsed.y !== 'number'
      || !Number.isFinite(parsed.x)
      || !Number.isFinite(parsed.y)
    ) {
      return null
    }
    return { x: parsed.x, y: parsed.y }
  } catch {
    return null
  }
}

function clampPosition(): void {
  const b = bounds()
  pos.x = clamp(pos.x, b.minX, b.maxX)
  pos.y = clamp(pos.y, b.minY, b.maxY)
  if (pos.target && targetOwner !== 'world') {
    pos.target.x = clamp(pos.target.x, b.minX, b.maxX)
    pos.target.y = clamp(pos.target.y, b.minY, b.maxY)
  }
}

function resetPosition(): void {
  refreshObstacles(performance.now(), true)
  const b = bounds()
  const preferred = { x: clamp(window.innerWidth * 0.36, b.minX, b.maxX), y: b.maxY }
  const spot = intersects(preferred.x, preferred.y) ? safeTarget() : preferred
  pos.x = spot.x
  pos.y = spot.y
  clearPosTarget()
  applyTransform()
  savePositionNow()
}

function restorePosition(): void {
  refreshObstacles(performance.now(), true)
  const saved = readSavedPosition()
  if (!saved) {
    resetPosition()
    return
  }
  const b = bounds()
  pos.x = clamp(saved.x, b.minX, b.maxX)
  pos.y = clamp(saved.y, b.minY, b.maxY)
  clearPosTarget()
  if (intersects(pos.x, pos.y)) {
    const spot = safeTarget()
    pos.x = spot.x
    pos.y = spot.y
  }
  applyTransform()
  savePositionNow()
}

/* ---------- 障碍/AI 面板避让 ---------- */
interface ObstacleRect { left: number; top: number; right: number; bottom: number }
let obstacles: ObstacleRect[] = []
let obstacleTs = 0
let lastAvoidSpeech = -Infinity

// AI 对话面板 / 右下角 FAB 区 / 移动端抽屉等避让区域（200ms 刷新一次）
function refreshObstacles(now: number, force = false) {
  if (!force && now - obstacleTs < 200) return
  obstacleTs = now
  const rects: ObstacleRect[] = []
  document.querySelectorAll('.ai-panel, #fab-dock').forEach((el) => {
    if (!(el instanceof HTMLElement)) return
    const cs = getComputedStyle(el)
    if (cs.display === 'none' || cs.visibility === 'hidden') return
    const r = el.getBoundingClientRect()
    if (r.width <= 0 || r.height <= 0) return
    rects.push({ left: r.left - 8, top: r.top - 8, right: r.right + 8, bottom: r.bottom + 8 })
  })
  obstacles = rects
}

function intersects(posX: number, posY: number) {
  const right = posX + PET_W
  const bottom = posY + PET_H
  return obstacles.some((o) => posX < o.right && right > o.left && posY < o.bottom && bottom > o.top)
}

function safeTarget() {
  const b = bounds()
  for (let i = 0; i < 28; i++) {
    const x = rand(b.minX, b.maxX)
    const full = Math.random() < 0.25
    const y = full ? rand(b.minY, b.maxY) : rand(Math.max(b.minY, b.maxY - 130), b.maxY)
    if (!intersects(x, y)) return { x, y }
  }
  for (let x = b.minX; x <= b.maxX; x += 48) {
    if (!intersects(x, b.maxY)) return { x, y: b.maxY }
  }
  return { x: b.minX, y: b.maxY }
}

// 宠物落在避让区内时，推到最近的空白位置
function nudgeOutOfObstacles(): boolean {
  if (!intersects(pos.x, pos.y)) return false
  const b = bounds()
  const candidates: { x: number; y: number }[] = []
  for (const o of obstacles) {
    candidates.push({ x: o.left - PET_W - 2, y: pos.y })
    candidates.push({ x: o.right + 2, y: pos.y })
    candidates.push({ x: pos.x, y: o.top - PET_H - 2 })
    candidates.push({ x: pos.x, y: o.bottom + 2 })
  }
  let best: { x: number; y: number; d: number } | null = null
  for (const c of candidates) {
    const x = clamp(c.x, b.minX, b.maxX)
    const y = clamp(c.y, b.minY, b.maxY)
    if (intersects(x, y)) continue
    const d = Math.hypot(x - pos.x, y - pos.y)
    if (!best || d < best.d) best = { x, y, d }
  }
  if (best) {
    pos.x = best.x
    pos.y = best.y
  } else {
    const fallback = safeTarget()
    pos.x = fallback.x
    pos.y = fallback.y
  }
  clearPosTarget()
  if (state.value === 'walk' || state.value === 'run') {
    setState('idle')
    scheduleNext()
  }
  return true
}

/* ---------- 阶段 9.2B：世界移动目标所有权/消费/校验 ---------- */
let lastWorldMoveEvent: { type: 'start' | 'cancel' | 'invalid'; reason: string; at: number } | null = null

function clearPosTarget(): void {
  pos.target = null
  activeWorldMove = null
  targetOwner = 'none'
}

/** 清除按需刷新 pending；必须无条件调用（包括 cancelWorldMove 无 world 目标的早退路径）。 */
function invalidateWorldRefreshPending(): void {
  worldRefreshToken += 1
  if (pendingWorldRefresh) pendingWorldRefresh = null
}

function cancelWorldMove(reason = 'cancel'): boolean {
  invalidateWorldRefreshPending()
  const hadWorld = activeWorldMove !== null || targetOwner === 'world'
  if (!hadWorld) return false
  activeWorldMove = null
  if (pos.target) pos.target = null
  targetOwner = 'none'
  if (state.value === 'walk' || state.value === 'run') {
    setState('idle')
    setMood('neutral')
  }
  lastWorldMoveEvent = { type: 'cancel', reason, at: Date.now() }
  return true
}

function refreshWorldFeatureConsentState(): UIWorldFeatureFlagsState {
  const stateValue = worldFeatureConsentPort.getState()
  worldFeatureConsentAvailable.value = worldFeatureConsentPort.isAvailable()
  worldGeometryEnabled.value = stateValue.geometryEnabled === true
  worldMoveEnabled.value = stateValue.moveEnabled === true
  return stateValue
}

function handleWorldFeatureConsentChange(stateValue: UIWorldFeatureFlagsState): void {
  worldGeometryEnabled.value = stateValue.geometryEnabled === true
  worldMoveEnabled.value = stateValue.moveEnabled === true
  if (!worldGeometryEnabled.value || !worldMoveEnabled.value) {
    cancelWorldMove('feature-disabled')
  }
}

function setWorldGeometryEnabled(enabled: boolean): void {
  worldFeatureConsentPort.setGeometryEnabled(enabled === true)
  refreshWorldFeatureConsentState()
  if (!worldGeometryEnabled.value) cancelWorldMove('geometry-disabled')
}

function setWorldMoveEnabled(enabled: boolean): void {
  worldFeatureConsentPort.setMoveEnabled(enabled === true)
  refreshWorldFeatureConsentState()
  if (!worldMoveEnabled.value) cancelWorldMove('move-disabled')
}

function initWorldFeatureConsent(): void {
  refreshWorldFeatureConsentState()
  if (!unsubscribeWorldFeatureConsent && worldFeatureConsentPort.isAvailable()) {
    unsubscribeWorldFeatureConsent = worldFeatureConsentPort.subscribe((stateValue) => {
      handleWorldFeatureConsentChange(stateValue)
    })
  }
}

function refreshPetFeatureConsentState(): PetFeatureConsentState {
  const stateValue = petFeatureConsentPort.getState()
  petFeatureConsentAvailable.value = petFeatureConsentPort.isAvailable()
  for (const feature of PET_FEATURE_CONSENT_KEYS) {
    petFeatureConsent[feature] = stateValue[feature] === true
  }
  if (visualPlayfulness.value.enabled !== true) clearVisualPlayfulness('feature-disabled')
  return stateValue
}

function setPetFeatureConsent(feature: PetFeatureConsentKey, enabled: boolean): void {
  petFeatureConsentPort.setFlag(feature, enabled === true)
  refreshPetFeatureConsentState()
}

function initPetFeatureConsent(): void {
  refreshPetFeatureConsentState()
  if (!unsubscribePetFeatureConsent && petFeatureConsentPort.isAvailable()) {
    unsubscribePetFeatureConsent = petFeatureConsentPort.subscribe((stateValue) => {
      for (const feature of PET_FEATURE_CONSENT_KEYS) {
        petFeatureConsent[feature] = stateValue[feature] === true
      }
      refreshPetFeatureConsentState()
    })
  }
}

function disposePetFeatureConsent(): void {
  if (unsubscribePetFeatureConsent) {
    try {
      unsubscribePetFeatureConsent()
    } catch {
      // 取消订阅异常隔离
    }
    unsubscribePetFeatureConsent = null
  }
  petFeatureConsentPort.dispose()
}

function disposeWorldFeatureConsent(): void {
  if (unsubscribeWorldFeatureConsent) {
    try {
      unsubscribeWorldFeatureConsent()
    } catch {
      // 取消订阅异常隔离
    }
    unsubscribeWorldFeatureConsent = null
  }
  worldFeatureConsentPort.dispose()
  worldMovePort.dispose()
}

function isWorldMoveEligible(): boolean {
  return petLayerMounted
    && settings.enabled
    && settings.roam
    && !reduceMotion.value
    && hostVisible.value
    && typeof document !== 'undefined' && !document.hidden
    && !pos.dragging
    && !menuOpen.value
    && !busy
    && state.value === 'idle'
    && !pos.target
    && targetOwner === 'none'
    && worldGeometryEnabled.value
    && worldMoveEnabled.value
}

function isTargetWithinBounds(x: number, y: number): boolean {
  if (!Number.isFinite(x) || !Number.isFinite(y)) return false
  const b = bounds()
  return x >= b.minX && x <= b.maxX && y >= b.minY && y <= b.maxY
}

function fallbackFloorWalk(): void {
  refreshObstacles(performance.now())
  const target = safeTarget()
  startWalk(target.x, target.y)
}

function beginWorldRefreshPending(requestId: number, completion: Promise<UIWorldMoveRefreshOutcome>): boolean {
  if (!shouldLoop() || pendingWorldRefresh) return false
  worldRefreshToken += 1
  const token = worldRefreshToken
  pendingWorldRefresh = { token, requestId, outcome: null }
  try {
    completion.then(
      (outcome) => {
        if (!petLayerMounted) return
        const current = pendingWorldRefresh
        if (!current || current.token !== token) return
        current.outcome = outcome && typeof outcome === 'object'
          ? outcome
          : { status: 'failed', requestId, reason: 'error' }
      },
      () => {
        if (!petLayerMounted) return
        const current = pendingWorldRefresh
        if (!current || current.token !== token) return
        current.outcome = { status: 'failed', requestId, reason: 'error' }
      },
    )
  } catch {
    pendingWorldRefresh = null
    return false
  }
  // P-LOOP：仅复用现有唯一 loop，确保其在有效运行条件下活动；不新建第二 rAF。
  syncLoop()
  return pendingWorldRefresh !== null
}

function startLocalWalkDecision(): void {
  if (!worldGeometryEnabled.value || !worldMoveEnabled.value || !isWorldMoveEligible()) {
    fallbackFloorWalk()
    return
  }
  const decision = worldMovePort.requestRefreshIfStale({ now: Date.now() })
  if (decision.status === 'refresh') {
    if (beginWorldRefreshPending(decision.requestId, decision.completion)) return
    if (pendingWorldRefresh || !shouldLoop() || !isWorldMoveEligible()) return
    fallbackFloorWalk()
    return
  }
  if (decision.status === 'fresh' && tryStartWorldMoveSuggestion()) return
  fallbackFloorWalk()
}

function tryStartWorldMoveSuggestion(): boolean {
  if (!worldGeometryEnabled.value || !worldMoveEnabled.value) return false
  if (!isWorldMoveEligible()) return false
  const now = Date.now()
  const suggestion = worldMovePort.takeSuggestion({
    now,
    petWidth: PET_W,
    petHeight: PET_H,
    padding: EDGE_PAD,
  })
  if (!suggestion) return false
  const finalNow = Date.now()
  const validation = worldMovePort.validateSuggestion(suggestion, {
    mode: 'start',
    now: finalNow,
    petWidth: PET_W,
    petHeight: PET_H,
    padding: EDGE_PAD,
  })
  if (!validation.ok) return false
  const target = suggestion.target
  if (!isTargetWithinBounds(target.x, target.y)) return false
  refreshObstacles(performance.now(), true)
  if (intersects(target.x, target.y)) return false
  const dist = Math.hypot(target.x - pos.x, target.y - pos.y)
  const running = dist > 420
  const speed = running ? 235 : 100
  const remaining = suggestion.expiresAt - finalNow
  if (!(remaining > 0) || (dist / speed) * 1000 > remaining) return false
  activeWorldMove = {
    suggestion,
    validatedRevision: validation.revision,
    validatedCapturedAt: validation.capturedAt,
  }
  if (!startWalk(target.x, target.y, 'world')) {
    clearPosTarget()
    return false
  }
  if (targetOwner !== 'world' || !activeWorldMove || !pos.target
    || (state.value !== 'walk' && state.value !== 'run')) {
    clearPosTarget()
    return false
  }
  lastWorldMoveEvent = { type: 'start', reason: 'world', at: Date.now() }
  return true
}

/** 返回 null 表示有效；返回字符串表示失效原因（调用方先清理旧目标再决定回退）。 */
function validateActiveWorldMove(): string | null {
  if (!activeWorldMove || targetOwner !== 'world' || !pos.target) return 'missing-active-world-target'
  if (!worldGeometryEnabled.value || !worldMoveEnabled.value) return 'feature-disabled'
  if (!settings.enabled || !settings.roam || reduceMotion.value || !hostVisible.value
    || (typeof document !== 'undefined' && document.hidden) || pos.dragging || menuOpen.value || busy) {
    return 'user-or-lifecycle-gate'
  }
  if (state.value !== 'walk' && state.value !== 'run') return 'state-not-moving'
  const now = Date.now()
  const result = worldMovePort.validateSuggestion(activeWorldMove.suggestion, {
    mode: 'move',
    acceptedRevision: activeWorldMove.validatedRevision,
    now,
    petWidth: PET_W,
    petHeight: PET_H,
    padding: EDGE_PAD,
  })
  if (!result.ok) return result.reason
  const target = activeWorldMove.suggestion.target
  if (!isTargetWithinBounds(target.x, target.y)) return 'target-outside-bounds'
  if (intersects(target.x, target.y)) return 'target-intersects-obstacle'
  activeWorldMove.validatedRevision = result.revision
  activeWorldMove.validatedCapturedAt = result.capturedAt
  return null
}

if (import.meta.env.DEV && typeof window !== 'undefined') {
  ;(window as unknown as Record<string, unknown>).__petWorldMove = {
    getState: () => ({
      targetOwner,
      hasTarget: !!pos.target,
      hasActiveWorldMove: !!activeWorldMove,
      validatedRevision: activeWorldMove?.validatedRevision ?? null,
      validatedCapturedAt: activeWorldMove?.validatedCapturedAt ?? null,
      geometryEnabled: worldGeometryEnabled.value,
      moveEnabled: worldMoveEnabled.value,
      consentAvailable: worldFeatureConsentAvailable.value,
      reducedMotion: reduceMotion.value,
      state: state.value,
      pos: { x: pos.x, y: pos.y },
      target: pos.target ? { x: pos.target.x, y: pos.target.y } : null,
      lastEvent: lastWorldMoveEvent,
      hasPendingRefresh: pendingWorldRefresh !== null,
      pendingRefreshRequestId: pendingWorldRefresh?.requestId ?? null,
      pendingRefreshOutcome: pendingWorldRefresh?.outcome?.status ?? null,
    }),
  }
}

/* ---------- 气泡与状态 ---------- */
function resetSpeechLayout() {
  speechLayout.value = { shiftX: 0, arrowX: 0, below: false }
  speechMetrics.width = 0
  speechMetrics.height = 0
}

function updateSpeechLayout() {
  if (!speech.value && !petChatActive.value) return
  const bubbleW = speechMetrics.width
  const bubbleH = speechMetrics.height
  if (bubbleW <= 0 || bubbleH <= 0) return
  const innerWidth = window.innerWidth
  const innerHeight = window.innerHeight
  const centerX = pos.x + PET_W / 2
  const petBottom = pos.y + PET_H
  const idealLeft = centerX - bubbleW / 2
  const maxLeft = Math.max(SPEECH_VIEW_MARGIN, innerWidth - SPEECH_VIEW_MARGIN - bubbleW)
  const clampedLeft = clamp(idealLeft, SPEECH_VIEW_MARGIN, maxLeft)
  const shiftX = clampedLeft - idealLeft
  const arrowX = clamp(
    centerX - clampedLeft - SPEECH_BORDER_WIDTH,
    SPEECH_ARROW_INSET,
    Math.max(SPEECH_ARROW_INSET, bubbleW - 2 * SPEECH_BORDER_WIDTH - SPEECH_ARROW_INSET),
  )
  const needAbove = bubbleH + SPEECH_GAP + SPEECH_VIEW_MARGIN
  const spaceAbove = pos.y
  const spaceBelow = innerHeight - petBottom
  const below = spaceAbove < needAbove && (spaceBelow >= needAbove || spaceBelow > spaceAbove)
  speechLayout.value = { shiftX, arrowX, below }
}

function scheduleSpeechMeasure() {
  const text = speech.value?.text ?? null
  if (!text && !petChatActive.value) return
  const requestId = ++speechLayoutRequest
  void (async () => {
    await nextTick()
    if (requestId !== speechLayoutRequest) return
    if (!speech.value && !petChatActive.value) return
    if (text !== null && (!speech.value || speech.value.text !== text)) return
    const el = bubbleAnchorEl.value?.querySelector('.pet-speech') as HTMLElement | null
    if (!el) return
    const rect = el.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return
    speechMetrics.width = rect.width
    speechMetrics.height = rect.height
    updateSpeechLayout()
  })()
}

function showSpeech(text: string, ms = 3200) {
  if (settings.muted || petChatActive.value) return
  if (speechTimer) clearTimeout(speechTimer)
  speechLayoutRequest += 1
  resetSpeechLayout()
  speech.value = { text }
  // 同文案再次触发时先清空再于 nextTick 写回，确保 live region DOM 文本发生变化
  speechLiveText.value = ''
  void nextTick(() => {
    if (speech.value?.text === text) speechLiveText.value = text
  })
  scheduleSpeechMeasure()
  speechTimer = setTimeout(() => {
    speech.value = null
    speechLiveText.value = ''
    speechTimer = null
    speechLayoutRequest += 1
    resetSpeechLayout()
  }, ms)
}

function hideSpeech() {
  if (speechTimer) clearTimeout(speechTimer)
  speechTimer = null
  speechLayoutRequest += 1
  speech.value = null
  speechLiveText.value = ''
  resetSpeechLayout()
}

/* ---------- 桌宠主动聊天（气泡内对话） ---------- */
function cancelPendingChatApproach(): void {
  if (pendingChatTrigger === null) return
  pendingChatTrigger = null
}

function clearPetChatHideTimer(): void {
  if (petChatHideTimer) {
    clearTimeout(petChatHideTimer)
    petChatHideTimer = null
  }
}

function schedulePetChatAutoHide(): void {
  clearPetChatHideTimer()
  if (!petChatActive.value || petChatStreaming.value || petChatControlsVisible.value) return
  petChatHideTimer = setTimeout(() => {
    petChatHideTimer = null
    if (petChatActive.value && !petChatStreaming.value && !petChatControlsVisible.value) closePetChat()
  }, PET_CHAT_AUTO_HIDE_MS)
}

function setPetChatControlsVisible(visible: boolean): void {
  if (petChatControlsVisible.value === visible) return
  petChatControlsVisible.value = visible
  if (visible) clearPetChatHideTimer()
  else schedulePetChatAutoHide()
}

function onPetChatPointerEnter(): void {
  setPetChatControlsVisible(true)
}

function onPetChatPointerLeave(e: PointerEvent): void {
  const root = e.currentTarget as HTMLElement | null
  const active = document.activeElement
  if (root && active && root.contains(active)) return
  setPetChatControlsVisible(false)
}

function onPetChatFocusIn(): void {
  setPetChatControlsVisible(true)
}

function onPetChatFocusOut(e: FocusEvent): void {
  const root = e.currentTarget as HTMLElement | null
  const next = e.relatedTarget as Node | null
  if (root && next && root.contains(next)) return
  setPetChatControlsVisible(false)
}

function closePetChat(): void {
  pendingChatTrigger = null
  petChatControlsVisible.value = false
  clearPetChatHideTimer()
  petChat.close()
  speechLayoutRequest += 1
  resetSpeechLayout()
  speechLiveText.value = ''
}

function openPetChat(trigger: PetChatTrigger): void {
  if (!petLayerMounted || !settings.enabled || !hostVisible.value) return
  pendingChatTrigger = null
  petChatControlsVisible.value = false
  clearPetChatHideTimer()
  hideSpeech()
  speechLayoutRequest += 1
  resetSpeechLayout()
  void petChat.startConversation(trigger, { characterLabel: currentCharacterLabel.value }).then((ok) => {
    if (!petLayerMounted || !hostVisible.value) return
    if (!ok) {
      if (trigger === 'manual' && !settings.muted) showSpeech('AI 助手暂时不可用，稍后再聊吧。', 2600)
      return
    }
    void nextTick(() => { if (petChatActive.value) scheduleSpeechMeasure() })
  })
}

function chatApproachTarget(trigger: PetChatTrigger): { x: number; y: number } {
  const b = bounds()
  let tx = pos.x
  let ty = pos.y
  let placed = false
  if (trigger === 'ai-panel') {
    const panel = document.querySelector('.ai-panel') as HTMLElement | null
    if (panel) {
      const r = panel.getBoundingClientRect()
      if (r.width > 0 && r.height > 0) {
        tx = r.left - PET_W - 16
        ty = Math.min(r.bottom - PET_H - 16, b.maxY)
        if (tx < b.minX) tx = clamp(r.left + 16, b.minX, b.maxX)
        placed = true
      }
    }
  }
  if (!placed) {
    if (mouse.inside) {
      tx = mouse.x - PET_W / 2
      ty = mouse.y - PET_H / 2
    } else {
      tx = window.innerWidth / 2 - PET_W / 2
      ty = window.innerHeight * 0.62 - PET_H / 2
    }
  }
  tx = clamp(tx, b.minX, b.maxX)
  ty = clamp(ty, b.minY, b.maxY)
  refreshObstacles(performance.now(), true)
  if (intersects(tx, ty)) {
    const spot = safeTarget()
    tx = spot.x
    ty = spot.y
  }
  return { x: tx, y: ty }
}

function startChatApproach(tx: number, ty: number): boolean {
  if (!settings.enabled || !hostVisible.value || reduceMotion.value || document.hidden) return false
  cancelWorldMove('pet-chat')
  clearNextTimer()
  clearClickTimer()
  clearActionTimer()
  clearPosTarget()
  busy = false
  const dist = Math.hypot(tx - pos.x, ty - pos.y)
  const running = dist > 300
  targetOwner = 'none'
  pos.target = { x: tx, y: ty }
  pos.speed = running ? 235 : 150
  if (tx !== pos.x) facing.value = tx < pos.x ? 'left' : 'right'
  setState(running ? 'run' : 'walk')
  setMood('happy')
  syncLoop()
  return true
}

async function requestPetChat(trigger: PetChatTrigger): Promise<boolean> {
  if (!petLayerMounted || !settings.enabled || !hostVisible.value || document.hidden || pos.dragging) return false
  if (trigger !== 'manual' && settings.muted) return false
  if (petChatActive.value || petChatStreaming.value || chatRequestInFlight) return false
  const now = performance.now()
  if (trigger === 'ai-panel') {
    if (now - lastAiPanelChatAt < PET_CHAT_AI_PANEL_COOLDOWN_MS) return false
  } else if (trigger === 'idle') {
    if (now - lastIdleChatAt < PET_CHAT_IDLE_COOLDOWN_MS) return false
    if (now - pos.lastInteract < PET_CHAT_IDLE_AFTER_MS) return false
  }
  chatRequestInFlight = true
  try {
    const available = await petChat.checkAIAvailable()
    if (!available) {
      if (trigger === 'manual' && !settings.muted) showSpeech('AI 助手暂时不可用，稍后再聊吧。', 2600)
      return false
    }
    if (trigger === 'ai-panel') lastAiPanelChatAt = performance.now()
    if (trigger === 'idle') lastIdleChatAt = performance.now()
    if (state.value === 'sleep') wake({ speak: false })
    closeMenu()
    if (state.value !== 'idle') {
      clearActionTimer()
      busy = false
      setState('idle')
      setMood('neutral')
    }
    const target = chatApproachTarget(trigger)
    const dist = Math.hypot(target.x - pos.x, target.y - pos.y)
    if (reduceMotion.value || dist < 56) {
      openPetChat(trigger)
      return true
    }
    pendingChatTrigger = trigger
    if (startChatApproach(target.x, target.y)) return true
    pendingChatTrigger = null
    openPetChat(trigger)
    return true
  } finally {
    chatRequestInFlight = false
  }
}

function onAIPanelOpened(): void {
  if (!settings.enabled || !hostVisible.value) return
  void requestPetChat('ai-panel')
}

function sendPetChatReply(): void {
  void petChat.sendReply()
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

function clearClickTimer() {
  if (clickTimer) clearTimeout(clickTimer)
  clickTimer = null
}

function clearActionTimer() {
  if (actionTimer) clearTimeout(actionTimer)
  actionTimer = null
}

function clearWakeSpeechTimer() {
  if (wakeSpeechTimer) clearTimeout(wakeSpeechTimer)
  wakeSpeechTimer = null
}

/** 结束当前一次性动作并释放 busy，用于新的用户操作/菜单指令抢占（避免旧计时器迟到覆盖新状态） */
function resetTransientAction() {
  clearActionTimer()
  busy = false
}

/** 路由/登录态隐藏宿主时：清理交互与临时动作，保持位置，回到稳定的 idle（不控制位置之外的状态机） */
function resetInteractionState() {
  clearClickTimer()
  clearActionTimer()
  clearWakeSpeechTimer()
  busy = false
  cancelWorldMove('reset-interaction')
  clearPosTarget()
  pos.dragging = false
  pos.dragMoved = false
  pos.vx = 0
  pos.vy = 0
  pressed.value = false
  lookX.value = 0
  lookY.value = 0
  setState('idle')
  setMood('neutral')
}

function suspendForHostHidden() {
  cancelWorldMove('host-hidden')
  aiController.suspend()
  closeMenu()
  closePetChat()
  hideSpeech()
  clearNextTimer()
  stopLoop()
  stopMeow()
  suspendPetState()
  if (petSettingsOpen.value) petSettingsOpen.value = false
  savePositionNow()
}

function suspendPetState() {
  resetInteractionState()
  pet2dReady.value = false
  pet2dError.value = null
}

/* ---------- 自主漫游 / 停留 / 睡眠 ---------- */
function actionDurationFor(next: PetState, fallbackMs: number): number {
  const clipMs = pet2dRef.value?.getBehaviorClipDurationMs(toPet2DBehavior(next)) ?? 0
  return clipMs > 0 ? Math.max(400, clipMs) : fallbackMs
}

function scheduleNext() {
  clearNextTimer()
  if (!petLayerMounted || pendingWorldRefresh || !settings.enabled || !hostVisible.value || document.hidden) return
  nextTimer = setTimeout(() => {
    nextTimer = null
    if (!petLayerMounted || pendingWorldRefresh || !settings.enabled || !hostVisible.value || pos.dragging || document.hidden) return
    if (state.value === 'sleep') return
    if (state.value !== 'idle') return
    const idleFor = performance.now() - pos.lastInteract
    if (idleFor > 28000) {
      goSleep()
      return
    }
    if (!settings.roam || reduceMotion.value) {
      // 原地待机，稍后再判一次是否进入睡眠
      nextTimer = setTimeout(() => {
        nextTimer = null
        if (petLayerMounted && state.value === 'idle' && !pos.dragging && !document.hidden) scheduleNext()
      }, 1800)
      return
    }
    // 自主行为唯一调度入口：先消费 AI 已就绪的合法意图；无则严格走本地规则（原概率 62/16/11/11）。
    // AI 请求由控制器异步发起，不在此处等待；AI 关闭/不可用/失败/无效/冷却时全部由本地规则接管。
    if (settings.aiEnabled) {
      const aiIntent = aiController.nextAutonomousIntent(getAIHostSnapshot())
      if (aiIntent) {
        const result = petAIExecutor.execute(aiIntent)
        if (result.executed) {
          aiController.notifyIntentExecuted(aiIntent)
          triggerVisualPlayfulness('ai', facing.value ?? 'right')
          if (aiIntent.action === 'idle') scheduleNext()
          return
        }
        if (result.reason === 'blocked_by_host' || result.reason === 'host_rejected' || result.reason === 'host_error') {
          aiController.notifyIntentRejected(aiIntent, result.reason)
        }
      }
    }
    // 阶段 7.3/10.3：事件或自然序列建议只在调度边界消费，低于 AI 就绪意图、高于原本地随机规则。
    // 不依赖 settings.aiEnabled，最终仍经 PetIntentExecutor 白名单与宿主门卫校验，不新增调度器。
    const behaviorProposal = takePetBehaviorProposal(getBehaviorHostSnapshot())
    const proposal = behaviorProposal ?? takeNaturalPetBehaviorProposal(getBehaviorHostSnapshot())
    if (proposal) {
      const behaviorIntent: PetIntent = {
        action: proposal.action,
        reason: proposal.reasonCode,
        priority: 'low',
        duration: proposal.durationMs,
        interruptible: true,
      }
      allowLocalBehaviorIntent = true
      try {
        if (petAIExecutor.execute(behaviorIntent).executed) return
      } finally {
        allowLocalBehaviorIntent = false
      }
    }
    const localDecision = chooseNaturalPetLocalDecision() ?? choosePetLocalDecision(Math.random())
    if (localDecision.type === 'walk') {
      startLocalWalkDecision()
    } else if (localDecision.action === 'sit') {
      playAction('sit', rand(3200, 4800), undefined, false)
    } else if (localDecision.action === 'stretch') {
      playAction('stretch', actionDurationFor('stretch', 2333), undefined, false)
    } else {
      playAction('groom', actionDurationFor('groom', 2600), undefined, false)
    }
  }, rand(800, 1800))
}

function startWalk(tx: number, ty: number, owner: TargetOwner = 'floor'): boolean {
  if (!settings.enabled || !settings.roam || reduceMotion.value) return false
  const dist = Math.hypot(tx - pos.x, ty - pos.y)
  const running = dist > 420
  if (owner !== 'world') activeWorldMove = null
  targetOwner = owner
  pos.target = { x: tx, y: ty }
  pos.speed = running ? 235 : 100
  if (tx !== pos.x) facing.value = tx < pos.x ? 'left' : 'right'
  setState(running ? 'run' : 'walk')
  setMood(running ? 'happy' : 'neutral')
  return true
}

function arrived() {
  clearPosTarget()
  setState('idle')
  if (mood.value !== 'sleepy') setMood('neutral')
  savePositionNow()
  if (pendingChatTrigger) {
    const trigger = pendingChatTrigger
    pendingChatTrigger = null
    openPetChat(trigger)
    return
  }
  scheduleNext()
}

function wake(options: { speak?: boolean } = {}): boolean {
  pos.lastInteract = performance.now()
  if (state.value !== 'sleep') return false
  aiController.notifyInteraction('wake')
  // 慢慢醒来：先切 Idle（Pet2D 0.14s 交叉淡入）；仅当仍停留在 idle 时才补一句醒来气泡，避免覆盖后续动作气泡
  setState('idle')
  setMood('neutral')
  clearWakeSpeechTimer()
  if (options.speak !== false && !settings.muted) {
    wakeSpeechTimer = setTimeout(() => {
      wakeSpeechTimer = null
      if (settings.enabled && hostVisible.value && state.value === 'idle' && !settings.muted) {
        showSpeech(pick(WAKE_LINES), 2400)
      }
    }, 420)
  }
  return true
}

function goSleep() {
  if (busy || pos.dragging) return
  invalidateWorldRefreshPending()
  aiController.invalidateContext('sleep')
  closeMenu()
  clearNextTimer()
  clearPosTarget()
  setState('sleep')
  setMood('sleepy')
  hideSpeech()
}

function touch() {
  if (busy || pos.dragging) return
  // AI 面板打开时单击桌宠直接发起聊天（不显示普通“摸头”气泡）；保持双击跳起等其它交互不变
  if (!settings.muted && !petChatActive.value && !petChatStreaming.value && !pendingChatTrigger
    && document.querySelector('.ai-panel')) {
    pos.lastInteract = performance.now()
    void requestPetChat('manual')
    return
  }
  invalidateWorldRefreshPending()
  aiController.notifyInteraction('click')
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  clearNextTimer()
  clearPosTarget()
  busy = true
  setState('paw')
  setMood('happy')
  showSpeech(pick(TOUCH_LINES))
  playMeow(settings.muted)
  clearActionTimer()
  actionTimer = setTimeout(() => {
    actionTimer = null
    busy = false
    if (state.value === 'paw' && !pos.dragging) {
      setState('idle')
      setMood('neutral')
      scheduleNext()
    }
  }, actionDurationFor('paw', 1000))
}

function playAction(next: PetState, duration: number, say?: string, recordActivity = true) {
  if (busy || pos.dragging) return
  invalidateWorldRefreshPending()
  // 睡眠中触发动作：静默唤醒（不额外排醒来气泡，避免覆盖动作自己的气泡）
  if (state.value === 'sleep') wake({ speak: false })
  // 自主行为（记录活动=false）不重置用户无操作睡眠计时；仅用户交互/菜单动作刷新
  if (recordActivity) pos.lastInteract = performance.now()
  clearNextTimer()
  clearPosTarget()
  busy = true
  setState(next)
  if (next === 'puff') setMood('worried')
  else setMood('happy')
  if (say) showSpeech(say, 1600)
  clearActionTimer()
  actionTimer = setTimeout(() => {
    actionTimer = null
    busy = false
    if (state.value === next) {
      setState('idle')
      setMood('neutral')
      scheduleNext()
    }
  }, Math.max(200, duration))
}

function doJump() { playAction('jump', actionDurationFor('jump', 1300)) }
function doPounce() { playAction('pounce', actionDurationFor('pounce', 1300)) }
function doSit() {
  if (state.value === 'sit') {
    clearActionTimer()
    busy = false
    setState('idle')
    setMood('neutral')
    scheduleNext()
    return
  }
  resetTransientAction()
  playAction('sit', 4200)
}
function doStretch() { playAction('stretch', actionDurationFor('stretch', 2333)) }
function doGroom() { playAction('groom', actionDurationFor('groom', 2600)) }
function doPuff() {
  resetTransientAction()
  playAction('puff', 1400, '喵——！')
}

function happyJump() {
  if (pos.dragging) return
  aiController.notifyInteraction('double-click')
  triggerVisualPlayfulness('celebrate', facing.value ?? 'right')
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake({ speak: false })
  if (state.value === 'walk' || state.value === 'run') {
    clearPosTarget()
    setState('idle')
  }
  playMeow(settings.muted)
  playAction('jump', actionDurationFor('jump', 1300), pick(['喵！好开心～', '跳一个！', '嘿嘿，再双击一次？']))
}

/* ---------- 指针交互（位置/拖拽/抛掷唯一入口） ---------- */
function onPointerDown(e: PointerEvent) {
  if (e.button !== 0) return
  e.preventDefault()
  clearVisualPlayfulness('pointer-down')
  // 用户按下立即失效 AI 旧上下文、取消在途请求并丢弃待执行意图；后续 click/drag-end 按 debounce 重新触发。
  cancelWorldMove('user-drag')
  aiController.invalidateContext('pointer-down')
  pos.lastInteract = performance.now()
  if (state.value === 'sleep') wake()
  const el = petEl.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  pos.dragging = true
  pos.dragMoved = false
  resetTransientAction()
  clearPosTarget()
  clearNextTimer()
  pos.dragStart = { x: e.clientX, y: e.clientY }
  pos.dragOffset = { x: e.clientX - rect.left, y: e.clientY - rect.top }
  pos.lastPointer = { x: e.clientX, y: e.clientY, t: performance.now() }
  pos.vx = 0
  pos.vy = 0
  pressed.value = true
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
    aiController.invalidateContext('drag-start')
    clearClickTimer()
    clearNextTimer()
    pressed.value = false
    cancelPendingChatApproach()
    closePetChat()
    hideSpeech()
    setState('drag')
    setMood('neutral')
    if (dx !== 0) facing.value = dx < 0 ? 'left' : 'right'
  }
  const t = performance.now()
  if (pos.lastPointer) {
    const dt = (t - pos.lastPointer.t) / 1000
    if (dt > 0.001) {
      const pvx = (e.clientX - pos.lastPointer.x) / dt
      const pvy = (e.clientY - pos.lastPointer.y) / dt
      pos.vx = pvx
      pos.vy = pvy
      if (pos.dragMoved && Math.abs(pvx) > 30) facing.value = pvx < 0 ? 'left' : 'right'
    }
  }
  pos.lastPointer = { x: e.clientX, y: e.clientY, t }
  pos.x = clamp(e.clientX - pos.dragOffset.x, -20, window.innerWidth - PET_W + 20)
  pos.y = clamp(e.clientY - pos.dragOffset.y, 12, window.innerHeight - PET_H + 10)
  applyTransform()
  scheduleSavePosition()
}

function onPointerUp() {
  if (!pos.dragging) return
  pos.dragging = false
  pos.lastInteract = performance.now()
  pressed.value = false
  if (!pos.dragMoved) {
    if (pendingChatTrigger) {
      const trigger = pendingChatTrigger
      pendingChatTrigger = null
      clearClickTimer()
      clearPosTarget()
      setState('idle')
      setMood('neutral')
      openPetChat(trigger)
      return
    }
    if (clickTimer) {
      clearClickTimer()
      happyJump()
    } else {
      clickTimer = setTimeout(() => {
        clickTimer = null
        if (!pos.dragging) touch()
      }, 220)
    }
    return
  }
  const speed = Math.hypot(pos.vx, pos.vy)
  if (speed > 260) {
    pos.vx = clamp(pos.vx, -1600, 1600)
    pos.vy = clamp(pos.vy, -1600, 1600)
    setState('thrown')
    if (Math.abs(pos.vx) > 40) facing.value = pos.vx < 0 ? 'left' : 'right'
  } else if (pos.y < bounds().maxY - 40) {
    pos.vx = 0
    pos.vy = 200
    setState('thrown')
  } else {
    pos.y = bounds().maxY
    applyTransform()
    setState('idle')
    setMood('neutral')
    savePositionNow()
    scheduleNext()
  }
  aiController.notifyInteraction('drag-end')
  scheduleSavePosition()
}

function onPointerCancel() {
  if (!pos.dragging) return
  pos.dragging = false
  pos.dragMoved = false
  pos.vx = 0
  pos.vy = 0
  pressed.value = false
  aiController.invalidateContext('pointer-cancel')
  clearClickTimer()
  resetTransientAction()
  clampPosition()
  applyTransform()
  setState('idle')
  setMood('neutral')
  savePositionNow()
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
  clearVisualPlayfulness('menu-open')
  cancelWorldMove('menu-open')
  // 右键仅打开菜单，不自动唤醒：睡眠时菜单显示“叫醒它”，避免菜单显示与实际状态不一致。
  // 选择“叫醒它”或其他动作时才真正唤醒宠物；关闭菜单则保持原状态。
  aiController.invalidateContext('menu-open')
  pos.lastInteract = performance.now()
  openMenu(e.clientX, e.clientY)
}

function closePet() {
  cancelWorldMove('pet-disabled')
  closeMenu()
  hideSpeech()
  clearNextTimer()
  stopMeow()
  resetInteractionState()
  savePositionNow()
  settings.enabled = false
}

function onMenuAction(action: string) {
  closeMenu()
  if (action === 'touch') {
    resetTransientAction()
    touch()
  } else if (action === 'jump') {
    resetTransientAction()
    doJump()
  } else if (action === 'pounce') {
    resetTransientAction()
    doPounce()
  } else if (action === 'sit') {
    doSit()
  } else if (action === 'stretch') {
    resetTransientAction()
    doStretch()
  } else if (action === 'groom') {
    resetTransientAction()
    doGroom()
  } else if (action === 'puff') {
    resetTransientAction()
    doPuff()
  } else if (action === 'sleep') {
    if (state.value === 'sleep') wake()
    else {
      resetTransientAction()
      goSleep()
    }
  } else if (action === 'roam') {
    settings.roam = !settings.roam
  } else if (action === 'mute') {
    settings.muted = !settings.muted
    if (settings.muted) {
      hideSpeech()
      stopMeow()
    }
  } else if (action === 'settings') {
    openPetSettings()
  } else if (action === 'chat') {
    void requestPetChat('manual')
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
  if (e.key !== 'Escape') return
  if (menuOpen.value) closeMenu()
  else if (petChatActive.value) closePetChat()
}

function onGlobalPointerMove(e: PointerEvent) {
  mouse.x = e.clientX
  mouse.y = e.clientY
  mouse.inside = true
}

function onGlobalPointerLeave() {
  mouse.inside = false
}

/* ---------- Pet2D 受控模式桥接 ---------- */
function onPet2DReady(meta: CharacterMeta): void {
  pet2dReady.value = true
  pet2dError.value = null
  pet2dLabel.value = meta.label
}

function onPet2DError(message: string): void {
  pet2dError.value = message
  const snap = pet2dRef.value?.getSnapshot()
  pet2dReady.value = snap?.ready === true
  console.warn('[pet] 2D 桌宠素材加载失败：', message)
}

async function loadSelectedCharacter(): Promise<void> {
  const comp = pet2dRef.value
  if (!comp || !settings.enabled || !hostVisible.value) return
  pet2dError.value = null
  facing.value = null
  const value = settings.character
  // 本地临时测试角色仅在开发服务器可用；生产构建彻底移除本地加载分支
  const local = import.meta.env.DEV ? localPetMap.value.get(value) : undefined
  if (local) {
    await comp.loadCodexFromUrl(`/pet2d-local/${local.manifest}`)
  } else {
    const id = value in CHARACTER_REGISTRY ? value : DEFAULT_CHARACTER
    if (settings.character !== id) {
      settings.character = id
      return
    }
    await comp.setCharacter(id)
  }
}

async function fetchLocalCharacters(): Promise<void> {
  if (!import.meta.env.DEV) return
  try {
    const res = await fetch('/pet2d-local/index.json', { cache: 'no-store' })
    if (!res.ok) return
    const data = (await res.json()) as { pets?: unknown }
    if (!Array.isArray(data.pets)) return
    const entries: LocalPetEntry[] = []
    for (const item of data.pets) {
      if (typeof item !== 'object' || item === null) continue
      const rec = item as Record<string, unknown>
      if (typeof rec.id !== 'string' || typeof rec.displayName !== 'string' || typeof rec.manifest !== 'string') continue
      if (rec.id in CHARACTER_REGISTRY) continue
      entries.push({
        id: rec.id,
        displayName: rec.displayName,
        manifest: rec.manifest,
        ...(typeof rec.description === 'string' ? { description: rec.description } : {}),
      })
    }
    localPets.value = entries
  } catch {
    /* 本地未配置临时素材时静默忽略 */
  }
}

/* ---------- 主循环（唯一位置/物理循环） ---------- */
function shouldLoop(): boolean {
  return petLayerMounted && !document.hidden && hostVisible.value && settings.enabled
}

function startLoop(): void {
  if (rafId || !shouldLoop()) return
  lastT = 0
  rafId = requestAnimationFrame(loop)
}

function stopLoop(): void {
  invalidateWorldRefreshPending()
  if (rafId) {
    cancelAnimationFrame(rafId)
    rafId = 0
  }
  lastT = 0
}

function syncLoop(): void {
  if (shouldLoop()) startLoop()
  else stopLoop()
}

function setLook(x: number, y: number): void {
  const nx = Math.round(clamp(x, -1, 1) * 1000) / 1000
  const ny = Math.round(clamp(y, -1, 1) * 1000) / 1000
  if (Math.abs(lookX.value - nx) > 0.002) lookX.value = nx
  if (Math.abs(lookY.value - ny) > 0.002) lookY.value = ny
}

function clearVisualPlayfulness(_reason: string): void {
  if (visualCopy.value !== null) visualCopy.value = null
  visualCopyGateAt = 0
}

function canPlayVisualPlayfulness(): boolean {
  return petLayerMounted
    && settings.enabled
    && hostVisible.value
    && settings.roam
    && !document.hidden
    && !reduceMotion.value
    && !pos.dragging
    && !menuOpen.value
    && visualPlayfulness.value.enabled
}

function visualCopyMaxX(): number {
  return Math.max(4, window.innerWidth - PET_SIZE - VISUAL_COPY_RIGHT_MARGIN)
}

function triggerVisualPlayfulness(kind: 'celebrate' | 'notice' | 'local' | 'ai', sourceFacing: PetFacing = facing.value ?? 'right'): void {
  if (!canPlayVisualPlayfulness()) return
  const now = performance.now()
  if (now < visualCopyGateAt) return
  const intensity = visualPlayfulness.value.intensity
  const durationMs = kind === 'celebrate' ? (intensity === 'high' ? 1800 : intensity === 'medium' ? 1400 : 1000) : (intensity === 'high' ? 1400 : intensity === 'medium' ? 1100 : 800)
  const gapMs = intensity === 'low' ? 9000 : intensity === 'medium' ? 6000 : 4000
  visualCopyGateAt = now + durationMs + gapMs
  const behavior: PetBehavior = kind === 'celebrate' ? 'jump' : 'look'
  visualCopy.value = {
    x: clamp(pos.x + PET_W + 8, 4, visualCopyMaxX()),
    y: clamp(pos.y - 10, TOP_SAFE, Math.max(TOP_SAFE, window.innerHeight - PET_H - EDGE_PAD)),
    facing: sourceFacing === 'left' ? 'right' : 'left',
    behavior,
    startedAt: now,
    durationMs,
  }
}

function updateVisualPlayfulness(now: number): void {
  const active = visualCopy.value
  if (!active) return
  if (!canPlayVisualPlayfulness() || now - active.startedAt >= active.durationMs) {
    clearVisualPlayfulness('finished')
    return
  }
  const progress = Math.min(1, (now - active.startedAt) / active.durationMs)
  const arc = Math.sin(progress * Math.PI) * (visualPlayfulness.value.intensity === 'high' ? 18 : visualPlayfulness.value.intensity === 'medium' ? 12 : 7)
  visualCopy.value = {
    ...active,
    x: clamp(active.x + arc * 0.35, 4, visualCopyMaxX()),
    y: clamp(active.y - arc, TOP_SAFE, Math.max(TOP_SAFE, window.innerHeight - PET_H - EDGE_PAD)),
  }
}

function loop(now: number) {
  rafId = 0
  if (!shouldLoop()) {
    stopLoop()
    return
  }
  if (!lastT) lastT = now
  const dt = Math.min(0.05, Math.max(0, (now - lastT) / 1000))
  lastT = now
  refreshObstacles(now)
  updateVisualPlayfulness(now)

  let skipIdleSchedule = false
  if (pendingWorldRefresh) {
    skipIdleSchedule = true
    const pending = pendingWorldRefresh
    if (pending.outcome !== null) {
      // 先清空 pending，再执行动作，保证同一 outcome 只能消费一次且不可重入。
      pendingWorldRefresh = null
      if (petLayerMounted && pending.token === worldRefreshToken && pending.outcome) {
        const outcome = pending.outcome
        if (isWorldMoveEligible()) {
          if (outcome.status === 'refreshed') {
            if (!tryStartWorldMoveSuggestion()) fallbackFloorWalk()
          } else if (outcome.status === 'failed') {
            fallbackFloorWalk()
          }
          // cancelled/superseded：只清 pending，不调用 Provider/startWalk/scheduleNext
        }
      }
    }
  }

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
        savePositionNow()
        scheduleNext()
      }
    }
  } else if (pos.target && (state.value === 'walk' || state.value === 'run')) {
    const worldInvalidReason = (activeWorldMove || targetOwner === 'world') ? validateActiveWorldMove() : null
    if (worldInvalidReason) {
      lastWorldMoveEvent = { type: 'invalid', reason: worldInvalidReason, at: Date.now() }
      cancelWorldMove(worldInvalidReason)
      if (settings.enabled && settings.roam && !reduceMotion.value && hostVisible.value
        && !document.hidden && !pos.dragging && !pos.target && !nextTimer) {
        scheduleNext()
      }
    } else {
      const dx = pos.target.x - pos.x
      const dy = pos.target.y - pos.y
      const dist = Math.hypot(dx, dy)
      const step = pos.speed * dt
      if (Math.abs(dx) > 1) facing.value = dx < 0 ? 'left' : 'right'
      if (dist <= step + 2) {
        pos.x = pos.target.x
        pos.y = pos.target.y
        arrived()
      } else {
        pos.x += dx / dist * step
        pos.y += dy / dist * step
      }
    }
  } else if (state.value === 'idle' && !nextTimer && !pos.target && !pendingWorldRefresh && !skipIdleSchedule) {
    scheduleNext()
  }

  // 避让 AI 对话面板 / FAB 区：拖拽与抛飞中暂不强制，落点后再让位
  if (!pos.dragging && state.value !== 'thrown' && nudgeOutOfObstacles()) {
    if (!settings.muted && now - lastAvoidSpeech > 12000) {
      lastAvoidSpeech = now
      showSpeech('我挪一下，不挡你聊天。', 2400)
    }
    savePositionNow()
  }

  // 定时主动聊天：复用既有 rAF 主循环做轻量节流检查，不新增调度器
  if (petLayerMounted && settings.enabled && hostVisible.value && !document.hidden && !settings.muted
    && !petChatActive.value && !pendingChatTrigger && !pos.dragging && !menuOpen.value && !busy
    && !pos.target && !pendingWorldRefresh && now - lastIdleChatCheckAt >= PET_CHAT_IDLE_CHECK_INTERVAL_MS) {
    lastIdleChatCheckAt = now
    if ((state.value === 'idle' || state.value === 'sleep')
      && performance.now() - pos.lastInteract >= PET_CHAT_IDLE_AFTER_MS
      && now - lastIdleChatAt >= PET_CHAT_IDLE_COOLDOWN_MS) {
      void requestPetChat('idle')
    }
  }

  // 鼠标靠近：Look 状态 + 视线偏移 / 朝向（Pet2D 负责绘制倾斜与视线）
  let gx = 0
  let gy = 0
  const el = petEl.value
  if (el && mouse.inside) {
    const r = el.getBoundingClientRect()
    const cx = r.left + r.width / 2
    const cy = r.top + r.height / 2
    const mdx = mouse.x - cx
    const mdy = mouse.y - cy
    const mdist = Math.hypot(mdx, mdy)
    if (mdist < 360) {
      gx = clamp(mdx / 250, -1, 1)
      gy = clamp(mdy / 190, -1, 1)
    }
    if (!pos.dragging && !busy && !petChatActive.value) {
      if (state.value === 'idle' && mdist < 230) {
        invalidateWorldRefreshPending()
        clearNextTimer()
        setState('look')
        if (Math.abs(mdx) > 14) facing.value = mdx < 0 ? 'left' : 'right'
      } else if (state.value === 'look') {
        if (mdist > 360) {
          setState('idle')
          scheduleNext()
        } else if (mdist > 8 && Math.abs(mdx) > 14) {
          facing.value = mdx < 0 ? 'left' : 'right'
        }
      }
    }
  } else if (state.value === 'look' && !busy && !petChatActive.value) {
    // 悬停 look 在鼠标离开后恢复 idle；但 AI 发起的定时 look（busy=true）必须保持到动作计时结束
    setState('idle')
    scheduleNext()
  }
  setLook(gx, gy)

  applyTransform()
  if (Math.abs(pos.x - lastSavedPos.x) > 0.5 || Math.abs(pos.y - lastSavedPos.y) > 0.5) {
    scheduleSavePosition()
  }
  if (shouldLoop()) rafId = requestAnimationFrame(loop)
}

/* ---------- 窗口/页面可见性/位置持久化 ---------- */
function onWindowResize(): void {
  cancelWorldMove('resize')
  refreshObstacles(performance.now(), true)
  clampPosition()
  if (intersects(pos.x, pos.y)) nudgeOutOfObstacles()
  applyTransform()
  if (speech.value) scheduleSpeechMeasure()
  savePositionNow()
}

function onVisibilityChange(): void {
  if (document.hidden) {
    cancelWorldMove('document-hidden')
    aiController.suspend()
    stopLoop()
    clearNextTimer()
    // 页面隐藏时若正处于拖动中，及时收尾为 idle，避免恢复后停在 drag 状态
    if (pos.dragging) {
      pos.dragging = false
      pos.dragMoved = false
      pos.vx = 0
      pos.vy = 0
      pressed.value = false
      clampPosition()
      applyTransform()
      setState('idle')
      setMood('neutral')
    }
    savePositionNow()
  } else {
    lastT = 0
    if (settings.enabled && hostVisible.value) {
      if (settings.aiEnabled) aiController.resume()
      syncLoop()
      if (state.value === 'idle' && !nextTimer && !pos.target) scheduleNext()
    }
  }
}

function onPageHide(): void {
  cancelWorldMove('page-hide')
  aiController.suspend()
  savePositionNow()
}

function handleReducedMotionChange(event?: MediaQueryListEvent): void {
  const next = typeof event?.matches === 'boolean'
    ? event.matches
    : (reducedMotionMedia?.matches === true)
  const changed = reduceMotion.value !== next
  reduceMotion.value = next
  if (!changed) return
  if (next) {
    cancelWorldMove('reduced-motion')
    if (pos.target) clearPosTarget()
    if (state.value === 'walk' || state.value === 'run') {
      setState('idle')
      setMood('neutral')
    }
    clearNextTimer()
  } else if (settings.enabled && hostVisible.value && !document.hidden
    && state.value === 'idle' && !pos.target && !nextTimer) {
    scheduleNext()
  }
}

function addReducedMotionListener(): void {
  if (!reducedMotionMedia) return
  if (typeof reducedMotionMedia.addEventListener === 'function') {
    reducedMotionMedia.addEventListener('change', handleReducedMotionChange)
  } else if (typeof reducedMotionMedia.addListener === 'function') {
    reducedMotionMedia.addListener(handleReducedMotionChange)
  }
}

function removeReducedMotionListener(): void {
  if (!reducedMotionMedia) return
  if (typeof reducedMotionMedia.removeEventListener === 'function') {
    reducedMotionMedia.removeEventListener('change', handleReducedMotionChange)
  } else if (typeof reducedMotionMedia.removeListener === 'function') {
    reducedMotionMedia.removeListener(handleReducedMotionChange)
  }
}

/* ---------- 设置保存与联动 ---------- */
let saveReady = false
watch(settings, () => {
  if (!saveReady) return
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings))
  } catch { /* 忽略存储异常 */ }
}, { deep: true })

// 阶段 8.2-R1：桌宠启用状态变化仅以布尔值同步通知 Adapter，确保关闭即时门控；
// 初始状态由 Adapter 订阅时读取 getSnapshot().enabled 同步，不依赖此 watcher 首次触发。
watch(() => settings.enabled, (enabled) => {
  if (!enabled) cancelWorldMove('pet-disabled')
  petLayerAdapter.notifyEnabledChange(enabled)
}, { flush: 'sync' })

watch(() => settings.enabled, (enabled) => {
  if (!saveReady) return
  if (enabled) {
    void (async () => {
      await nextTick()
      if (!petLayerMounted) return
      if (!settings.enabled || !hostVisible.value) return
      restorePosition()
      pos.lastInteract = performance.now()
      pet2dError.value = null
      await loadSelectedCharacter()
      if (!petLayerMounted) return
      if (settings.aiEnabled) aiController.resume()
      scheduleNext()
      syncLoop()
    })()
  } else {
    aiController.suspend()
    clearNextTimer()
    closeMenu()
    hideSpeech()
    stopMeow()
    suspendPetState()
    pet2dLabel.value = ''
    stopLoop()
  }
})

watch(() => settings.character, () => {
  if (!saveReady || initializing || !settings.enabled || !hostVisible.value) return
  cancelWorldMove('character-change')
  aiController.invalidateContext('character-change')
  closePetChat()
  hideSpeech()
  clearClickTimer()
  resetTransientAction()
  clearPosTarget()
  pressed.value = false
  if (state.value !== 'idle' && state.value !== 'sleep') setState('idle')
  void loadSelectedCharacter()
})

watch(() => settings.roam, (roam) => {
  if (!roam) {
    cancelWorldMove('roam-off')
    aiController.invalidateContext('roam-off')
    clearNextTimer()
    if (pos.target) {
      clearPosTarget()
      if (state.value === 'walk' || state.value === 'run') setState('idle')
    }
    return
  }
  if (roam && settings.enabled && hostVisible.value) {
    if (settings.aiEnabled) aiController.resume()
    scheduleNext()
  }
})

watch(() => settings.muted, (muted) => {
  if (muted) {
    closePetChat()
    hideSpeech()
    stopMeow()
  }
})

watch(() => settings.aiEnabled, (enabled) => {
  aiController.setEnabled(enabled)
  if (enabled && settings.enabled && hostVisible.value && !document.hidden) {
    aiController.resume()
  }
})

watch(hostVisible, (visible) => {
  if (!visible) {
    // 路由切换/登出/登录页：暂停并清理交互、临时动作与设置弹窗，保留位置与设置，回到稳定 idle
    suspendForHostHidden()
  } else if (settings.enabled) {
    void (async () => {
      await nextTick()
      if (!petLayerMounted) return
      if (!hostVisible.value || !settings.enabled) return
      clampPosition()
      applyTransform()
      await loadSelectedCharacter()
      if (!petLayerMounted) return
      if (settings.aiEnabled) aiController.resume()
      scheduleNext()
      syncLoop()
    })()
  }
})

watch(() => route.fullPath, () => {
  cancelWorldMove('route-change')
  closePetChat()
})

watch(
  () => `${petChatControlsVisible.value ? 1 : 0}|${petChatStreaming.value ? 1 : 0}|` + petChatLines.value.map((l) => `${l.id}:${l.role}:${l.text.length}:${l.pending ? 1 : 0}:${l.error || ''}`).join('|'),
  () => {
    if (!petChatActive.value) {
      speechLayoutRequest += 1
      resetSpeechLayout()
      clearPetChatHideTimer()
      return
    }
    const lastPet = [...petChatLines.value].reverse().find((l) => l.role === 'pet')
    if (lastPet?.text) {
      speechLiveText.value = ''
      void nextTick(() => {
        if (petChatActive.value && lastPet.text) speechLiveText.value = lastPet.text
      })
    }
    if (!petChatStreaming.value && !petChatControlsVisible.value) schedulePetChatAutoHide()
    if (petChatStreaming.value) clearPetChatHideTimer()
    scheduleSpeechMeasure()
  },
  { flush: 'post' },
)

onMounted(() => {
  petLayerMounted = true
  registerPetLayerAdapter(petLayerAdapter)
  initWorldFeatureConsent()
  initPetFeatureConsent()
  registerPetFocusSink((focus) => attentionObserver.updateFocus(focus))
  attentionObserver.start()
  petReactionFirstTimer = setTimeout(() => { void pollPetReactions() }, 3000)
  petReactionPollTimer = setInterval(() => { void pollPetReactions() }, 20000)
  addReducedMotionListener()
  saveReady = true
  // 启动时把清洗后的设置（旧角色 id 统一回退当前默认角色）写回，保证旧设置一次性迁移并落盘
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings))
  } catch { /* 忽略存储异常 */ }
  pos.lastInteract = performance.now()
  window.addEventListener('pointerdown', onGlobalPointerDown, true)
  window.addEventListener('pointermove', onGlobalPointerMove, true)
  window.addEventListener('pointerleave', onGlobalPointerLeave)
  window.addEventListener('keydown', onGlobalKeydown)
  window.addEventListener('resize', onWindowResize)
  window.addEventListener('pagehide', onPageHide)
  window.addEventListener('workbench:ai-panel-opened', onAIPanelOpened)
  document.addEventListener('visibilitychange', onVisibilityChange)

  void (async () => {
    if (import.meta.env.DEV) {
      await fetchLocalCharacters()
      if (!petLayerMounted) return
      if (isLocalCharacterId(settings.character) && !localPetMap.value.has(settings.character)) {
        settings.character = DEFAULT_CHARACTER
      }
    }
    if (settings.enabled && hostVisible.value) {
      await nextTick()
      if (!petLayerMounted) return
      if (settings.enabled && hostVisible.value) {
        restorePosition()
        pos.lastInteract = performance.now()
        await loadSelectedCharacter()
        if (!petLayerMounted) return
        if (settings.aiEnabled) aiController.resume()
        scheduleNext()
        syncLoop()
      }
    }
    initializing = false
  })()
})

onUnmounted(() => {
  petLayerMounted = false
  invalidateWorldRefreshPending()
  cancelWorldMove('unmounted')
  pendingChatTrigger = null
  clearPetChatHideTimer()
  petChat.close()
  if (petReactionFirstTimer) clearTimeout(petReactionFirstTimer)
  petReactionFirstTimer = null
  if (petReactionPollTimer) clearInterval(petReactionPollTimer)
  petReactionPollTimer = null
  registerPetFocusSink(null)
  attentionObserver.stop()
  clearPosTarget()
  disposeWorldFeatureConsent()
  disposePetFeatureConsent()
  removeReducedMotionListener()
  petLayerAdapter.dispose()
  aiController.dispose()
  if (import.meta.env.DEV && typeof window !== 'undefined') {
    delete (window as unknown as Record<string, unknown>).__petAI
    delete (window as unknown as Record<string, unknown>).__petWorldMove
  }
  stopLoop()
  clearNextTimer()
  clearClickTimer()
  clearActionTimer()
  clearWakeSpeechTimer()
  if (speechTimer) {
    clearTimeout(speechTimer)
    speechTimer = null
  }
  speechLayoutRequest += 1
  if (posSaveTimer) {
    clearTimeout(posSaveTimer)
    posSaveTimer = null
  }
  stopMeow()
  savePositionNow()
  window.removeEventListener('pointerdown', onGlobalPointerDown, true)
  window.removeEventListener('pointermove', onGlobalPointerMove, true)
  window.removeEventListener('pointerleave', onGlobalPointerLeave)
  window.removeEventListener('keydown', onGlobalKeydown)
  window.removeEventListener('resize', onWindowResize)
  window.removeEventListener('pagehide', onPageHide)
  window.removeEventListener('workbench:ai-panel-opened', onAIPanelOpened)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <div v-if="hostVisible" class="pet-host" :style="petHostStyle">
    <div class="pet-live-region" role="status" aria-live="polite" aria-atomic="true">{{ speechLiveText }}</div>
    <!-- 未启用：右下角入口 -->
    <button
      v-if="!settings.enabled"
      type="button"
      class="pet-launcher"
      aria-label="打开桌面伙伴设置"
      @click="openPetSettings"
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
        :data-character="settings.character"
        :data-ready="pet2dReady ? 'true' : 'false'"
        role="button"
        tabindex="0"
        aria-label="桌面宠物：单击互动，双击开心跳，拖拽移动，右键打开菜单"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointercancel="onPointerCancel"
        @dblclick.prevent
        @contextmenu="onContextMenu"
        @keydown="onPetKeydown"
      >
        <div class="pet-shadow" aria-hidden="true"></div>
        <Pet2D
          ref="pet2dRef"
          class="pet-canvas"
          :size="PET_SIZE"
          :auto-load="false"
          controlled
          :behavior="pet2dBehavior"
          :facing="facing ?? undefined"
          :look-x="lookX"
          :look-y="lookY"
          :pressed="pressed"
          :reduced-motion="reduceMotion"
          @ready="onPet2DReady"
          @error="onPet2DError"
        />

      </div>

      <div
        v-if="visualCopy"
        class="pet-visual-copy"
        aria-hidden="true"
        :data-visual-kind="visualCopy.behavior"
        :style="{ left: visualCopy.x + 'px', top: visualCopy.y + 'px' }"
      >
        <Pet2D
          class="pet-visual-copy-canvas"
          :size="PET_SIZE"
          controlled
          :behavior="visualCopy.behavior"
          :facing="visualCopy.facing"
          :look-x="0"
          :look-y="0"
          :pressed="false"
          :reduced-motion="true"
        />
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
        <button type="button" role="menuitem" @click="onMenuAction('jump')">跳一下</button>
        <button type="button" role="menuitem" @click="onMenuAction('pounce')">扑一下</button>
        <button type="button" role="menuitem" @click="onMenuAction('sit')">{{ menuSitLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('stretch')">伸懒腰</button>
        <button type="button" role="menuitem" @click="onMenuAction('groom')">洗脸</button>
        <button type="button" role="menuitem" @click="onMenuAction('puff')">炸毛</button>
        <button type="button" role="menuitem" @click="onMenuAction('sleep')">{{ menuSleepLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('roam')">{{ menuRoamLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('mute')">{{ menuMuteLabel }}</button>
        <button type="button" role="menuitem" @click="onMenuAction('chat')">聊聊天</button>
        <div class="pet-menu-sep" role="separator"></div>
        <button type="button" role="menuitem" @click="onMenuAction('settings')">设置</button>
        <button type="button" role="menuitem" class="is-danger" @click="onMenuAction('close')">关闭宠物</button>
      </div>
    </div>

    <!-- 气泡独立浮层：高于 AI 面板/FAB（--z-pet-bubble），避免被右侧对话面板遮挡；桌宠本体仍保持原层级 -->
    <Teleport to="body">
      <div
        v-if="hostVisible"
        ref="bubbleAnchorEl"
        class="pet-bubble-anchor"
        :style="petHostStyle"
      >
        <div
          v-if="petChatActive"
          class="pet-speech is-chat"
          :class="{ 'is-below': speechLayout.below, 'show-reply': petChatControlsVisible }"
          :style="speechStyle"
          role="dialog"
          aria-label="桌宠消息"
          @pointerdown.stop
          @click.stop
          @pointerenter="onPetChatPointerEnter"
          @pointerleave="onPetChatPointerLeave"
          @focusin="onPetChatFocusIn"
          @focusout="onPetChatFocusOut"
        >
          <div class="pet-chat-message" aria-live="polite">{{ petChatDisplayText }}<span v-if="petChatStreaming && petChatDisplayText" class="pet-chat-caret" aria-hidden="true">▍</span></div>
          <div v-if="petChatErrorText" class="pet-chat-error">{{ petChatErrorText }}</div>
          <form v-if="petChatControlsVisible" class="pet-chat-reply" @submit.prevent="sendPetChatReply">
            <input
              v-model="petChatInput"
              class="pet-chat-reply-input"
              type="text"
              :placeholder="petChatReplyPlaceholder"
              aria-label="回复桌宠"
              :disabled="petChatStreaming"
              @keydown.stop
              @keydown.esc.stop="closePetChat"
            />
            <button v-if="petChatStreaming" type="button" class="pet-chat-reply-send" title="停止生成" aria-label="停止生成" @click="petChat.stop()">
              <svg viewBox="0 0 20 20" width="12" height="12" fill="currentColor" aria-hidden="true"><rect x="5" y="5" width="10" height="10" rx="2" /></svg>
            </button>
            <button v-else type="submit" class="pet-chat-reply-send" :disabled="!petChatInput.trim()" title="发送" aria-label="发送">
              <svg viewBox="0 0 20 20" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 15V5M5.5 9.5L10 5l4.5 4.5" /></svg>
            </button>
          </form>
        </div>
        <div
          v-else-if="speech"
          class="pet-speech"
          :class="{ 'is-below': speechLayout.below }"
          :style="speechStyle"
          aria-hidden="true"
        >{{ speech.text }}</div>
      </div>
    </Teleport>

    <ModalShell
      v-if="petSettingsOpen"
      title="桌面伙伴"
      width="420px"
      @close="petSettingsOpen = false"
    >
      <div class="pet-settings">
        <div class="pet-row">
          <div class="pet-row-text">
            <b>启用桌面宠物</b>
            <p>在页面内自由漫游的 2D 小伙伴（默认关闭）</p>
          </div>
          <Switch v-model="settings.enabled" label="启用桌面宠物" />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>角色</b>
            <p>{{ characterDescription }}</p>
          </div>
          <Segmented
            :model-value="settings.character"
            :options="characterOptions"
            size="sm"
            @update:model-value="setCharacter"
          />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>允许自由漫游</b>
            <p>在视口内随机走动；关闭后待在原地</p>
          </div>
          <Switch v-model="settings.roam" label="允许自由漫游" />
        </div>
        <div class="pet-settings-group" role="group" aria-label="感知与行为建议">
          <div class="pet-settings-group-title">感知与行为建议</div>
          <p class="pet-settings-group-note">独立开关默认关闭；只使用脱敏事件类型，不读取页面文本、表单或输入内容。</p>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>活动感知</b>
              <p>识别粗略活跃、空闲与返回状态；不记录按键、坐标或目标元素</p>
            </div>
            <Switch
              v-model="activityEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="活动感知"
            />
          </div>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>业务界面信号</b>
              <p>只接收现有白名单界面事件与任务执行状态；不读取业务正文</p>
            </div>
            <Switch
              v-model="businessEventsEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="业务界面信号"
            />
          </div>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>行为建议策略</b>
              <p>允许桌宠基于已开启的感知提出有限的本地动作建议；由桌宠统一决定是否执行</p>
            </div>
            <Switch
              v-model="behaviorPolicyEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="行为建议策略"
            />
          </div>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>业务提醒</b>
              <p>仅允许任务成功等匿名结果触发低频提醒；关闭后不生成业务结果表达</p>
            </div>
            <Switch
              v-model="businessRemindersEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="业务提醒"
            />
          </div>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>主动关注</b>
              <p>仅上报当前查看/编辑对象的指针与停留时长，不读取正文/输入内容；敏感页面自动跳过</p>
            </div>
            <Switch
              v-model="attentionEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="主动关注"
            />
          </div>
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>页面几何感知</b>
            <p>允许桌宠读取当前页面内容区的脱敏布局几何（仅布局边界，沿用现有白名单，不读取文本、表单或业务数据）；默认关闭。</p>
          </div>
          <Switch
            v-model="worldGeometryEnabledModel"
            :disabled="!worldFeatureConsentAvailable"
            label="页面几何感知"
          />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>内容区自主移动</b>
            <p>允许桌宠在当前页面内容区域内选择单个安全目标移动；不读取文本/业务数据，不扩大几何采集，需同时开启“页面几何感知”；默认关闭。</p>
          </div>
          <Switch
            v-model="worldMoveEnabledModel"
            :disabled="!worldFeatureConsentAvailable"
            label="内容区自主移动"
          />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>AI 自主思考</b>
            <p>开启后由 AI 结合桌宠状态与时间决定行为；不可用或失败时自动使用本地规则（默认关闭）</p>
          </div>
          <Switch v-model="settings.aiEnabled" label="AI 自主思考" />
        </div>
        <div class="pet-row">
          <div class="pet-row-text">
            <b>静音</b>
            <p>不显示文字气泡与猫叫，动作与 2D 动画保留</p>
          </div>
          <Switch v-model="settings.muted" label="静音" />
        </div>
        <div class="pet-settings-group" role="group" aria-label="视觉表现">
          <div class="pet-settings-group-title">视觉表现</div>
          <p class="pet-settings-group-note">视觉副本只在桌宠自己的浮层内绘制；不改动页面内容，不拦截点击。</p>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>视觉恶作剧</b>
              <p>允许轻量视觉副本跟随桌宠做短暂表现；默认关闭</p>
            </div>
            <Switch
              v-model="visualPlayfulnessEnabledModel"
              :disabled="!petFeatureConsentAvailable"
              label="视觉恶作剧"
            />
          </div>
          <div class="pet-row">
            <div class="pet-row-text">
              <b>表现强度</b>
              <p>控制视觉副本的持续时间与间隔；减少动态效果开启时不播放</p>
            </div>
            <Segmented
              :model-value="settings.visualPlayfulnessIntensity"
              :options="visualIntensityOptions"
              size="sm"
              @update:model-value="setVisualIntensity"
            />
          </div>
        </div>
        <div class="pet-note">
          <span>当前状态：{{ state }} · {{ moodLabel }} · 角色：{{ currentCharacterLabel }}</span>
          <span>Canvas 2D 精灵动画（Pet2D 引擎）；AI 自主思考开启后由 AI 决策，失败时自动回退本地规则。</span>
          <span v-if="worldMoveEnabled && !worldGeometryEnabled">内容区自主移动需要同时开启“页面几何感知”后才会生效；未开启时仍使用原有漫游。</span>
          <span v-if="isLocalCharacter">本地临时测试素材，仅开发验证，不入库、不打包。</span>
        </div>
      </div>
      <template #actions>
        <Button @click="resetPosition">重置位置</Button>
        <Button variant="primary" @click="petSettingsOpen = false">完成</Button>
      </template>
    </ModalShell>
  </div>
</template>

<style scoped>
.pet-host {
  position: relative;
  font-family: inherit;
}

.pet-bubble-anchor {
  position: fixed;
  left: 0;
  top: 0;
  width: var(--pet-size);
  height: var(--pet-size);
  z-index: var(--z-pet-bubble);
  pointer-events: none;
  will-change: transform;
}

.pet-live-region {
  position: absolute;
  top: 0;
  left: 0;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
  border: 0;
  pointer-events: none;
}

/* ---------- 入口按钮 ---------- */
.pet-launcher {
  position: fixed;
  /* 避开右下角 FAB dock（桌面 #fab-dock 为 right:18px/bottom:38px 且随 TOC 动态叠放）；点击设置仍可从 AI 对话头部进入 */
  right: calc(var(--sp-4) + var(--sp-7) + var(--sp-3));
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
  font-size: var(--fs-3);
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
  width: var(--pet-size);
  height: var(--pet-size);
  z-index: var(--z-local-2);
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
  outline: 2px solid var(--c-focus-ring);
  outline-offset: 4px;
  border-radius: var(--r-xl);
}
.pet-shadow {
  position: absolute;
  left: 50%;
  bottom: var(--sp-1);
  width: calc(var(--pet-size) * 0.5);
  height: 6px;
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
  width: var(--pet-size);
  height: var(--pet-size);
  filter: drop-shadow(0 2px 3px var(--c-backdrop-soft));
}
.pet-visual-copy {
  position: absolute;
  width: var(--pet-size);
  height: var(--pet-size);
  pointer-events: none;
  opacity: .72;
  z-index: var(--z-local-1);
  filter: drop-shadow(0 3px 5px var(--c-backdrop-soft));
}
.pet-visual-copy-canvas {
  display: block;
  width: var(--pet-size);
  height: var(--pet-size);
  pointer-events: none;
}

/* 气泡 */
.pet-speech {
  position: absolute;
  left: 50%;
  bottom: calc(100% + var(--sp-2));
  width: max-content;
  min-width: 48px;
  max-width: min(280px, calc(100vw - 32px));
  height: auto;
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--c-bg-raised);
  color: var(--c-text);
  font-size: var(--fs-3);
  line-height: var(--lh-base);
  white-space: normal;
  overflow-wrap: anywhere;
  word-break: normal;
  line-break: strict;
  text-align: left;
  box-shadow: var(--sh-card);
  pointer-events: none;
  z-index: var(--z-local-3);
  transform: translateX(calc(-50% + var(--pet-speech-shift-x, 0px)));
  animation: pet-speech-fade var(--dur-fast) var(--ease-out);
}
.pet-speech.is-below {
  bottom: auto;
  top: calc(100% + var(--sp-2));
}
.pet-speech::after {
  content: "";
  position: absolute;
  left: var(--pet-speech-arrow-x, 50%);
  bottom: -5px;
  width: 8px;
  height: 8px;
  transform: translateX(-50%) rotate(45deg);
  border-right: 1px solid var(--c-border);
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg-raised);
}
.pet-speech.is-below::after {
  top: -5px;
  bottom: auto;
  border-right: none;
  border-bottom: none;
  border-left: 1px solid var(--c-border);
  border-top: 1px solid var(--c-border);
}
@keyframes pet-speech-fade {
  from { opacity: 0; }
  to { opacity: 1; }
}
.pet-speech.is-chat {
  width: max-content;
  min-width: 200px;
  max-width: min(320px, calc(100vw - 32px));
  padding: var(--sp-3) var(--sp-4);
  pointer-events: auto;
  z-index: var(--z-local-4);
  box-shadow: var(--sh-popover);
}
.pet-chat-message {
  color: var(--c-text);
  font-size: var(--fs-3);
  line-height: var(--lh-base);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.pet-chat-caret {
  color: var(--c-text-mute);
  animation: pet-chat-blink 1s steps(1) infinite;
}
@keyframes pet-chat-blink {
  50% { opacity: 0; }
}
.pet-chat-error {
  margin-top: var(--sp-1);
  color: var(--c-err);
  font-size: var(--fs-1);
  line-height: var(--lh-base);
}
.pet-chat-reply {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  margin-top: var(--sp-2);
  padding: var(--sp-1) var(--sp-1) var(--sp-1) var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-pill);
  background: var(--c-bg-raised);
  box-shadow: var(--sh-card);
  min-width: 240px;
}
.pet-chat-reply:focus-within {
  border-color: var(--c-accent);
}
.pet-chat-reply-input {
  flex: 1;
  min-width: 0;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--c-text);
  font-family: inherit;
  font-size: var(--fs-2);
  line-height: var(--lh-base);
  outline: none;
}
.pet-chat-reply-input::placeholder {
  color: var(--c-text-mute);
}
.pet-chat-reply-send {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 28px;
  height: 28px;
  padding: 0;
  border: none;
  border-radius: var(--r-pill);
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  cursor: pointer;
  transition: opacity var(--dur-fast), transform var(--dur-fast);
}
.pet-chat-reply-send:hover:not(:disabled) {
  transform: translateY(-1px);
}
.pet-chat-reply-send:disabled {
  background: var(--c-bg-sunken);
  color: var(--c-text-mute);
  cursor: default;
}

/* 右键菜单 */
.pet-menu {
  position: fixed;
  z-index: var(--z-context-menu);
  min-width: 172px;
  max-height: calc(100vh - 16px);
  overflow-y: auto;
  overscroll-behavior: contain;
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
  min-height: 30px;
  padding: var(--sp-1) var(--sp-2);
  border: none;
  border-radius: var(--r-sm);
  background: transparent;
  color: var(--c-text);
  font-family: inherit;
  font-size: var(--fs-3);
  line-height: var(--lh-tight);
  text-align: left;
  cursor: pointer;
}
.pet-menu button:hover {
  background: var(--c-bg-hover);
}
.pet-menu button:focus-visible {
  outline: none;
  box-shadow: var(--sh-focus);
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
.pet-settings-group {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
  padding: var(--sp-3) var(--sp-4);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
}
.pet-settings-group-title {
  color: var(--c-text);
  font-size: var(--fs-3);
  font-weight: var(--fw-medium);
}
.pet-settings-group-note {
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
  font-size: var(--fs-2);
  line-height: var(--lh-base);
}

@media (prefers-reduced-motion: reduce) {
  .pet-canvas,
  .pet-shadow,
  .pet-launcher,
  .pet-speech,
  .pet-chat-caret {
    animation: none;
    transition: none;
  }
}
</style>
