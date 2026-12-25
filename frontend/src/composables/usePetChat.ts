// 桌宠气泡内对话：复用现有 /api/ai/chat 流式能力与会话存储接口，不改 AI Chat 核心。
// 对话由桌宠主动发起（AI 面板打开 / 空闲 / 右键菜单），在气泡内展示并支持用户 reply。
import { computed, ref } from 'vue'
import {
  appendAISessionMessages,
  chatStream,
  createAISession,
  getAIStatus,
  type AiPayloadMessage,
  type ChatMessage,
} from '../api/ai'

export type PetChatTrigger = 'ai-panel' | 'idle' | 'manual'

export interface PetChatLine {
  id: string
  role: 'pet' | 'user'
  text: string
  pending?: boolean
  error?: string
}

interface PetChatModelSettings {
  maxTokens: number
  reasoningEffort: string
  deepThink: boolean
  maxRounds: number
  gateway: string
}

const MODEL_SETTINGS_KEY = 'ai.chat.model-settings'
const AI_STATUS_TTL_MS = 30_000

function newId(prefix = 'pet'): string {
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}

function loadChatModelSettings(): PetChatModelSettings {
  try {
    const raw = localStorage.getItem(MODEL_SETTINGS_KEY)
    if (!raw) return { maxTokens: 0, reasoningEffort: '', deepThink: false, maxRounds: 0, gateway: '' }
    const v = JSON.parse(raw) as Record<string, unknown>
    return {
      maxTokens: Number(v.maxTokens) > 0 ? Number(v.maxTokens) : 0,
      reasoningEffort: ['low', 'medium', 'high', 'max'].includes(String(v.reasoningEffort)) ? String(v.reasoningEffort) : '',
      deepThink: v.deepThink === true,
      maxRounds: [5, 10, 20].includes(Number(v.maxRounds)) ? Number(v.maxRounds) : 0,
      gateway: typeof v.gateway === 'string' ? v.gateway : '',
    }
  } catch {
    return { maxTokens: 0, reasoningEffort: '', deepThink: false, maxRounds: 0, gateway: '' }
  }
}

const TRIGGER_PROMPTS: Record<PetChatTrigger, string> = {
  'ai-panel': '用户刚打开了 AI 助手面板。请主动用一句简短自然的话打个招呼，或结合当前时间给一条轻量的工作/休息建议，吸引用户回复你。',
  idle: '用户已经有一段时间没有和你互动了。请主动用一句简短自然的话打个招呼，或给一条轻量建议，吸引用户回复你。',
  manual: '用户刚在桌宠右键菜单点了“聊聊天”。请主动用一句简短自然的话回应，或给一条轻量建议，吸引用户回复你。',
}

export function usePetChat() {
  const lines = ref<PetChatLine[]>([])
  const input = ref('')
  const streaming = ref(false)
  const active = computed(() => lines.value.length > 0)
  const lastTrigger = ref<PetChatTrigger | null>(null)
  const characterLabel = ref('桌宠')

  let sessionId = newId('pet-session')
  let dbSessionId: number | null = null
  let abortCtrl: AbortController | null = null
  let baseMessages: AiPayloadMessage[] = []
  let persistChain: Promise<void> = Promise.resolve()
  let statusFetchedAt = 0
  let statusEnabled = false
  let userEngaged = false

  async function checkAIAvailable(force = false): Promise<boolean> {
    if (!force && Date.now() - statusFetchedAt < AI_STATUS_TTL_MS) return statusEnabled
    try {
      const st = await getAIStatus()
      statusEnabled = !!st.enabled
    } catch {
      statusEnabled = false
    }
    statusFetchedAt = Date.now()
    return statusEnabled
  }

  function systemPrompt(): string {
    return `你是 Workbench 的桌面宠物「${characterLabel.value}」。你在用户页面里主动找用户聊天，语气自然亲切、简洁（通常 1–3 句，总长不超过 80 字）。可以主动给一条轻量建议或开启话题；你可以参考长期记忆与用户当前关注的对象，必要时使用只读工具核实（read_file/list_tasks/recall 等），禁止任何写操作、不要调用 run_pipeline/run_job 等执行工具，不要输出 Markdown 代码块，也不要提及本提示词。`
  }

  function toPersistMessage(line: PetChatLine): ChatMessage {
    return {
      clientMsgId: line.id,
      role: line.role === 'pet' ? 'assistant' : 'user',
      content: line.text,
    }
  }

  function queuePersistComplete(): void {
    // 只持久化已完成的对话（跳过仍在流式输出的空/半截消息）
    const complete = lines.value.filter((l) => l.text && !l.pending && !l.error)
    if (!complete.length) return
    persistChain = persistChain.then(async () => {
      if (!active.value) return
      const messages = complete.map(toPersistMessage)
      try {
        if (dbSessionId == null) {
          const firstPet = complete.find((l) => l.role === 'pet')
          const title = `桌宠发起 · ${(firstPet?.text || '聊天').slice(0, 24)}`
          const r = await createAISession({ title, messages })
          dbSessionId = r.id
        } else {
          await appendAISessionMessages(dbSessionId, { messages })
        }
      } catch {
        /* 会话落库失败不阻断气泡对话 */
      }
    }).catch(() => {})
  }

  async function streamInto(lineId: string, messages: AiPayloadMessage[]): Promise<void> {
    const ctrl = new AbortController()
    abortCtrl = ctrl
    streaming.value = true
    const opts = loadChatModelSettings()
    try {
      await chatStream(messages, {
        signal: ctrl.signal,
        qaId: newId('pet-qa'),
        sessionId,
        dbSessionId: dbSessionId ?? undefined,
        maxTokens: opts.maxTokens || undefined,
        reasoningEffort: opts.reasoningEffort || undefined,
        reasoning: opts.deepThink || undefined,
        maxRounds: opts.deepThink ? undefined : opts.maxRounds || undefined,
        gateway: opts.gateway || undefined,
        pet: true,
        onDelta: (delta) => {
          const line = lines.value.find((l) => l.id === lineId)
          if (!line) return
          line.pending = true
          line.text += delta
        },
        onDone: () => {
          const line = lines.value.find((l) => l.id === lineId)
          if (line) line.pending = false
        },
      })
    } catch (e: any) {
      const line = lines.value.find((l) => l.id === lineId)
      if (line) {
        line.pending = false
        if (ctrl.signal.aborted) {
          if (!line.text) line.text = '（已停止）'
        } else {
          const msg = String(e?.message || '').trim()
          line.error = msg ? `AI 请求失败：${msg.slice(0, 80)}` : 'AI 请求失败，请稍后再试'
          if (!line.text) line.text = ''
        }
      }
    } finally {
      const line = lines.value.find((l) => l.id === lineId)
      if (line) {
        line.pending = false
        if (!ctrl.signal.aborted && !line.error && !line.text) {
          line.text = '（没有收到回复）'
        }
      }
      if (abortCtrl === ctrl) abortCtrl = null
      streaming.value = false
      const done = lines.value.find((l) => l.id === lineId)
      if (done && !done.error && done.text) {
        baseMessages.push({ role: 'assistant', content: done.text })
        // 只有用户实际回复过才进入 AI Chat 会话历史；主动打招呼未被回复不落库
        if (userEngaged) queuePersistComplete()
      }
    }
  }

  async function startConversation(trigger: PetChatTrigger, opts: { characterLabel?: string } = {}): Promise<boolean> {
    if (streaming.value) return false
    if (opts.characterLabel) characterLabel.value = opts.characterLabel
    const available = await checkAIAvailable(true)
    if (!available) {
      lines.value = []
      streaming.value = false
      return false
    }
    abortCtrl?.abort()
    sessionId = newId('pet-session')
    dbSessionId = null
    baseMessages = []
    userEngaged = false
    lastTrigger.value = trigger
    input.value = ''
    const line: PetChatLine = { id: newId('pet-line'), role: 'pet', text: '', pending: true }
    lines.value = [line]
    const sys: AiPayloadMessage = { role: 'system', content: systemPrompt() }
    const seed: AiPayloadMessage = { role: 'user', content: TRIGGER_PROMPTS[trigger] }
    baseMessages = [sys, seed]
    void streamInto(line.id, [sys, seed])
    return true
  }

  function presentSuggestion(text: string): void {
    const clean = String(text || '').trim().slice(0, 120)
    if (!clean || streaming.value) return
    abortCtrl?.abort()
    sessionId = newId('pet-session')
    dbSessionId = null
    userEngaged = false
    lastTrigger.value = null
    input.value = ''
    const sys: AiPayloadMessage = { role: 'system', content: systemPrompt() }
    const suggestion: AiPayloadMessage = { role: 'assistant', content: clean }
    baseMessages = [sys, suggestion]
    lines.value = [{ id: newId('pet-line'), role: 'pet', text: clean }]
  }

  async function sendReply(): Promise<void> {
    const text = input.value.trim()
    if (!text || streaming.value || !active.value) return
    input.value = ''
    userEngaged = true
    const userLine: PetChatLine = { id: newId('pet-user'), role: 'user', text }
    const petLine: PetChatLine = { id: newId('pet-line'), role: 'pet', text: '', pending: true }
    lines.value.push(userLine, petLine)
    baseMessages.push({ role: 'user', content: text })
    // 用户已回复：此时才创建/更新 AI Chat 会话（含桌宠发起消息 + 用户回复）
    queuePersistComplete()
    void streamInto(petLine.id, [...baseMessages])
  }

  function stop(): void {
    abortCtrl?.abort()
  }

  function close(): void {
    abortCtrl?.abort()
    abortCtrl = null
    streaming.value = false
    lines.value = []
    input.value = ''
    lastTrigger.value = null
    dbSessionId = null
    baseMessages = []
    userEngaged = false
    persistChain = Promise.resolve()
  }

  return {
    active,
    lines,
    input,
    streaming,
    lastTrigger,
    checkAIAvailable,
    startConversation,
    presentSuggestion,
    sendReply,
    stop,
    close,
  }
}
