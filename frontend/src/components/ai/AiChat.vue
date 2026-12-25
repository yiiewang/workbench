<script setup lang="ts">
// PC 端 AI 对话浮动面板：核心对话逻辑在 composables/useAIChat（与移动端 MAI 共用），
// 本组件只保留面板形态特有部分：fab/开关、宽度拖拽、外部事件监听。
import { ref, computed, watch, onMounted, onUnmounted, provide } from 'vue'
import { setPetFocus, clearPetFocusIfModule } from '../../composables/usePetFocus'
import { loggedIn } from '../../stores/auth'
import { showToast, errMsg } from '../../lib/common'
import { hasOpenModal } from '../../lib/modalEsc'
import { getAIIndexStatus, type AIIndexStatus } from '../../api/ai'
import { useAIChat, aiChatKey } from '../../composables/useAIChat'
import { openPetSettings } from '../../composables/usePetUi'
import { useStickyScroll } from '../../composables/useStickyScroll'
import FilePickerModal from '../modal/FilePickerModal.vue'
import Tag from '../ui/Tag.vue'
import IconButton from '../ui/IconButton.vue'
import AiMessage from './AiMessage.vue'
import AiSummary from './AiSummary.vue'
import AiRailPanel from './AiRailPanel.vue'
import AiSettingsPopover from './AiSettingsPopover.vue'
import AiComposer from './AiComposer.vue'
import AiApprovalBar from './AiApprovalBar.vue'
import RagRefTooltip from './RagRefTooltip.vue'
import { type IndexGroup, type RailTab } from './rail'

const listEl = ref<HTMLElement | null>(null)
const { onStickScroll, scrollToBottom } = useStickyScroll(listEl)

// ---- 对话核心（composable）：整份实例 provide 给消息组件 ----
const chat = useAIChat(scrollToBottom)
// 模型设置：上下文长度只影响前端历史裁剪；输出上限/推理强度透传给上游
const settingsOpen = ref(false)
const modelSettings = chat.modelSettings
provide(aiChatKey, chat)
const {
  aiEnabled, currentModel, gateways, messages, input, streaming,
  pendingCtxFiles, showFilePicker,
  dbSessionId,
  visibleMessages, hiddenCount, showMore,
  maybeRestoreLastSession,
  send, stopStreaming, askWith,
  removeCtxFile, onPickFiles,
  loadSessions, loadSession, clearChat,
  onInputKeydown: onKeydown,
} = chat

// ---- 侧栏：会话 / 索引状态 / 消息目录三合一 ----
// 原型剧场态固定展示 212px 侧栏：tab 只切换内容，不收起（头部已无侧栏开关，
// 一旦收起就没有入口重新打开）。非剧场态由 toggleTheater 自动隐藏。
const railOpen = ref(false)
const railTab = ref<RailTab>('sessions')

function loadRailData(tab: RailTab) {
  if (tab === 'sessions') loadSessions()
  if (tab === 'index') loadIndexStatus()
}

function openRail(tab: RailTab) {
  railTab.value = tab
  railOpen.value = true
  loadRailData(tab)
}

// 会话首次落库后列表仍是空的（侧栏打开时不会重拉），补一次刷新
watch(dbSessionId, (id) => {
  if (id != null && railOpen.value && railTab.value === 'sessions') loadSessions()
})

// 索引状态数据（RAG 可视化：哪些文件已索引/失败）
const indexLoading = ref(false)
const indexData = ref<AIIndexStatus | null>(null)

async function loadIndexStatus() {
  indexLoading.value = true
  try {
    indexData.value = await getAIIndexStatus()
  } catch (e: any) {
    showToast('读取索引状态失败：' + (errMsg(e, '')))
  } finally {
    indexLoading.value = false
  }
}

// 明细按目录分组（后端已按 path 排序），目录只显示一次、组内只留文件名
const indexGroups = computed<IndexGroup[]>(() => {
  const groups: IndexGroup[] = []
  for (const it of indexData.value?.items ?? []) {
    const i = it.path.lastIndexOf('/')
    const dir = it.path.slice(0, i + 1)
    let g = groups[groups.length - 1]
    if (!g || g.dir !== dir) {
      g = { dir, rows: [], chunks: 0, errors: 0 }
      groups.push(g)
    }
    g.rows.push({ ...it, name: it.path.slice(i + 1) })
    g.chunks += it.chunkCount
    if (it.status !== 'ok') g.errors++
  }
  return groups
})

const collapsedDirs = ref<string[]>([])
function toggleIndexGroup(dir: string) {
  collapsedDirs.value = collapsedDirs.value.includes(dir)
    ? collapsedDirs.value.filter(d => d !== dir)
    : [...collapsedDirs.value, dir]
}

// ---- 面板特有：开关 / 自动恢复 ----
const panelOpen = ref(false)

// 仅在对话面板打开时上报 AI 会话焦点；面板常驻挂载于布局，关闭时清空避免其它页面误报
watch([dbSessionId, panelOpen], ([id, open]) => {
  if (!open) { clearPetFocusIfModule('ai-chat'); return }
  if (id != null && Number(id) > 0) setPetFocus({ module: 'ai-chat', objectType: 'ai-session', objectId: String(id), mode: 'view' })
  else setPetFocus({ module: 'ai-chat', objectType: 'none', objectId: '', mode: 'view' })
}, { immediate: true })
onUnmounted(() => { clearPetFocusIfModule('ai-chat') })

// 面板打开事件：供桌宠感知“AI 面板已打开”并主动跑近聊天（仅 UI 生命周期事件，不改对话能力）
watch(panelOpen, (open) => {
  if (open) window.dispatchEvent(new CustomEvent('workbench:ai-panel-opened'))
})

// 剧场模式：面板脱离 fab 锚定，视口居中放大（宽 ~1100px、高 ~85vh），
// Esc 或再点按钮退出；移动端不提供（面板本就近乎全宽）
const theater = ref(false)
const isMobile = ref(window.innerWidth <= 900)

function onWindowResize() {
  isMobile.value = window.innerWidth <= 900
  if (isMobile.value) theater.value = false
}
window.addEventListener('resize', onWindowResize)

function toggleTheater() {
  theater.value = !theater.value
  // 剧场态：自动展开侧栏（会话 + 索引摘要）；退出剧场：自动收起侧栏
  if (theater.value) {
    railOpen.value = true
    railTab.value = 'sessions'
    loadRailData('sessions')
    loadIndexStatus()
  } else {
    railOpen.value = false
  }
  scrollToBottom()
}

// ESC 分层处理：弹窗 > 剧场模式 > 侧栏 > 收起面板。
// 弹窗由 ModalShell 自己响应，这里必须让路，避免一次按键同时关弹窗又收面板。
function onEsc(e: KeyboardEvent) {
  if (e.key !== 'Escape' || hasOpenModal()) return
  if (theater.value) {
    theater.value = false
    return
  }
  if (railOpen.value) {
    railOpen.value = false
    return
  }
  if (panelOpen.value) panelOpen.value = false
}
window.addEventListener('keydown', onEsc)

function togglePanel() {
  panelOpen.value = !panelOpen.value
  if (panelOpen.value) {
    maybeRestoreLastSession()
    scrollToBottom()
  }
}

// ---- 外部事件（TabBar「AI 摘要」/ 底部导航 AI 入口） ----
async function onExternalAsk(e: Event) {
  const { files, question } = (e as CustomEvent).detail || {}
  if (!loggedIn.value || !aiEnabled.value) return
  panelOpen.value = true
  await askWith(Array.isArray(files) ? files : [], question || '')
}

/** 外部预填（站内信「回复」）：打开面板并写入输入框，不自动发送 */
function onExternalPrefill(e: Event) {
  const { text } = (e as CustomEvent).detail || {}
  if (!loggedIn.value) return
  railOpen.value = false
  panelOpen.value = true
  input.value = String(text || '')
}

function onExternalOpen() {
  if (!loggedIn.value) return
  if (!aiEnabled.value) {
    showToast('AI 未配置，请在服务端设置 ai.api_key')
    return
  }
  railOpen.value = false
  panelOpen.value = true
  scrollToBottom()
}

// 外部打开指定会话（QuickSearchModal 搜索结果）：打开面板并载入该会话
async function onExternalOpenSession(e: Event) {
  const id = (e as CustomEvent).detail?.id
  if (typeof id !== 'number') return
  if (!loggedIn.value) return
  if (!aiEnabled.value) {
    showToast('AI 未配置，请在服务端设置 ai.api_key')
    return
  }
  railOpen.value = false
  panelOpen.value = true
  await loadSession(id)
}

// ---- 消息目录：左栏列表 + 跳转 + 滚动高亮同步 ----
const activeToc = ref(0)
let tocRaf = 0

function jumpTo(i: number) {
  listEl.value?.querySelector(`[data-idx="${i}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// 滚动同步：视口顶端可见的第一条消息 → activeToc（rAF 节流）
function onListScroll() {
  onStickScroll() // stick-to-bottom 状态维护（用户上滚暂停跟随）
  if (tocRaf) return
  tocRaf = requestAnimationFrame(() => {
    tocRaf = 0
    const list = listEl.value
    if (!list) return
    const listTop = list.getBoundingClientRect().top
    const threshold = listTop + 60
    let idx = 0
    list.querySelectorAll<HTMLElement>('[data-idx]').forEach(n => {
      if (n.getBoundingClientRect().top <= threshold) {
        idx = Number(n.getAttribute('data-idx')) || 0
      }
    })
    activeToc.value = idx
  })
}

onMounted(() => {
  window.addEventListener('workbench:ai-ask', onExternalAsk as EventListener)
  window.addEventListener('workbench:ai-prefill', onExternalPrefill)
  window.addEventListener('workbench:ai-open', onExternalOpen)
  window.addEventListener('workbench:ai-open-session', onExternalOpenSession as EventListener)
})
onUnmounted(() => {
  window.removeEventListener('workbench:ai-ask', onExternalAsk as EventListener)
  window.removeEventListener('workbench:ai-prefill', onExternalPrefill)
  window.removeEventListener('workbench:ai-open', onExternalOpen)
  window.removeEventListener('workbench:ai-open-session', onExternalOpenSession as EventListener)
  window.removeEventListener('resize', onWindowResize)
  window.removeEventListener('keydown', onEsc)
  if (tocRaf) cancelAnimationFrame(tocRaf)
})

// ---- 面板宽度拖拽（左缘），localStorage 持久化 ----
const PANEL_W_KEY = 'workbench-ai-panel-width'
function clampW(w: number): number {
  if (!Number.isFinite(w) || w <= 0) return 440
  return Math.min(720, Math.max(320, Math.round(w)))
}
const panelWidth = ref(clampW(Number(localStorage.getItem(PANEL_W_KEY))))
const resizing = ref(false)

function onResizeStart(e: MouseEvent) {
  if (window.innerWidth <= 768) return // 移动端固定宽度
  resizing.value = true
  const onMove = (ev: MouseEvent) => {
    panelWidth.value = clampW(window.innerWidth - ev.clientX - 20)
  }
  const onUp = () => {
    resizing.value = false
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onUp)
    try { localStorage.setItem(PANEL_W_KEY, String(panelWidth.value)) } catch { /* 忽略隐私模式 */ }
  }
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
  e.preventDefault()
}
</script>

<template>
<!-- 剧场模式背景：模糊的布局骨架，营造面板浮于工作区之上的层次感 -->
<Teleport v-if="panelOpen && theater" to="body">
  <div class="ai-stage-bg" aria-hidden="true">
    <div class="ai-bg-rail"></div>
    <div class="ai-bg-side">
      <i style="width:60%"></i><i style="width:80%"></i><i style="width:70%"></i><i style="width:85%"></i><i style="width:55%"></i><i style="width:75%"></i>
    </div>
    <div class="ai-bg-main">
      <i style="width:42%"></i><i style="width:70%"></i><i style="width:64%"></i><i style="width:78%"></i><i style="width:38%"></i>
    </div>
  </div>
</Teleport>
<!-- 悬浮按钮统一挂到全局 fab-dock 容器（见 DefaultLayout），与 Markdown 目录等互不感知 -->
<Teleport to="#fab-dock">
  <!-- 未登录 / AI 未配置时不渲染任何入口 -->
  <div v-if="loggedIn && aiEnabled" class="ai-dock-item">
    <!-- 浮动按钮 -->
    <button class="ai-fab" :class="{ open: panelOpen }" title="AI 助手" @click="togglePanel">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
        <path d="M19 15l.9 2.1L22 18l-2.1.9L19 21l-.9-2.1L16 18l2.1-.9z"/>
      </svg>
    </button>

    <!-- 对话面板：锚定在按钮上方；剧场模式 = 视口居中大面板 -->
    <div v-if="panelOpen" class="ai-panel" :class="{ theater }" :style="theater ? undefined : { '--ai-panel-w': panelWidth + 'px' }">
      <!-- 左缘拖拽调宽 -->
      <div class="ai-resizer" :class="{ active: resizing }" @mousedown="onResizeStart"></div>

      <div class="ai-header">
        <div class="ai-title-wrap">
          <span class="ai-orb"></span>
          <div class="ai-title-text">
            <span class="ai-title">AI 助手</span>
            <span class="ai-subtitle">{{ currentModel || 'gpt-4o' }} · Agent 工具已开启 · 后台运行可恢复</span>
          </div>
        </div>
        <div class="ai-header-actions">
          <Tag tone="info" dot class="ai-theater-status">{{ streaming ? '流式生成中' : '就绪' }}</Tag>
          <IconButton v-if="!isMobile" label="桌面宠物设置" @click="openPetSettings">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
              <rect x="4" y="7" width="16" height="12" rx="5"/>
              <path d="M12 3v4M9 12h.01M15 12h.01M9.5 15.5c1.5 1 3.5 1 5 0"/>
            </svg>
          </IconButton>
          <IconButton
            v-if="!isMobile"
            :label="theater ? '退出剧场模式' : '剧场模式'"
            :active="theater"
            @click="toggleTheater"
          >
            <svg v-if="!theater" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 3H5a2 2 0 0 0-2 2v3M16 3h3a2 2 0 0 1 2 2v3M16 21h3a2 2 0 0 0 2-2v-3M8 21H5a2 2 0 0 1-2-2v-3"/>
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 3v3a2 2 0 0 1-2 2H3M16 3v3a2 2 0 0 0 2 2h3M16 21v-3a2 2 0 0 1 2-2h3M8 21v-3a2 2 0 0 0-2-2H3"/>
            </svg>
          </IconButton>
          <IconButton label="新对话" @click="clearChat">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 5v14M5 12h14"/>
            </svg>
          </IconButton>
          <IconButton label="收起" @click="panelOpen = false">
            <svg v-if="!theater" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
              <path d="M6 9l6 6 6-6"/>
            </svg>
            <!-- 剧场模式用 SVG 叉号：与其它图标按钮同一套盒子，避免文字基线导致不水平对齐 -->
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
              <path d="M6 6l12 12M18 6L6 18"/>
            </svg>
          </IconButton>
        </div>
      </div>

      <div class="ai-body">
        <!-- 左栏：会话 / 索引状态 / 消息目录并排展示，不再覆盖消息区 -->
        <AiRailPanel
          v-if="railOpen"
          :tab="railTab"
          :theater="theater"
          :active-toc="activeToc"
          :index-data="indexData"
          :index-loading="indexLoading"
          :index-groups="indexGroups"
          :collapsed-dirs="collapsedDirs"
          @select-tab="openRail"
          @refresh-index="loadIndexStatus"
          @toggle-group="toggleIndexGroup"
          @jump="jumpTo"
        />

        <!-- 右区：消息流（grid 第二列），侧栏打开时始终可见 -->
        <div ref="listEl" class="ai-list" @scroll.passive="onListScroll">
          <button v-if="hiddenCount" class="ai-load-more" @click="showMore">
            加载更早的 {{ hiddenCount }} 条消息
          </button>

          <div v-if="messages.length === 0" class="ai-empty">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
            </svg>
            <div>有问题尽管问，Enter 发送</div>
          </div>

          <AiSummary />
          <AiMessage v-for="(m, i) in visibleMessages" :key="i" :message="m" :index="i" />
        </div>
      </div>

      <!-- 输入卡片：与 header / body 并列（原型 ap > ap-head + ap-body + ap-input） -->
      <div class="ai-composer-area">
        <!-- 待确认审批：固定在输入区上方，卡片滚出视口也能确认 -->
        <AiApprovalBar />
        <!-- 模型设置弹层：由输入区模型 pill 触发，向上浮出 -->
        <AiSettingsPopover
          v-if="settingsOpen"
          :gateways="gateways"
          :settings="modelSettings"
          @change="chat.updateModelSettings"
        />
        <AiComposer
          v-model="input"
          :pending-files="pendingCtxFiles"
          :streaming="streaming"
          :model="currentModel"
          :settings-open="settingsOpen"
          @keydown="onKeydown"
          @remove-file="removeCtxFile"
          @pick-file="showFilePicker = true"
          @send="send"
          @stop="stopStreaming"
          @open-settings="settingsOpen = !settingsOpen"
        />
      </div>
    </div>
  </div>
</Teleport>

<!-- @ 文件引用选择器 -->
<FilePickerModal
  v-if="loggedIn && aiEnabled && showFilePicker"
  title="引用文件"
  @confirm="onPickFiles"
  @close="showFilePicker = false"
/>

<!-- RAG 引用编号悬浮预览（全局委托，body teleport） -->
<RagRefTooltip />
</template>

<style scoped>
/* dock 条目：相对定位供面板锚定；order 控制叠放位（AI 在上、目录在下） */
.ai-dock-item {
  position: relative;
  order: 10;
}

/* 剧场模式模糊背景（原型 .stage-bg）：布局骨架模糊后营造层次感。
   --dw-w 浅色为深墨、暗色为白，骨架色随主题一处切换 */
.ai-stage-bg {
  position: fixed;
  inset: 0;
  z-index: var(--z-local-1499);
  display: grid;
  grid-template-columns: 76px 250px minmax(0, 1fr);
  opacity: .5;
  filter: blur(2px);
  pointer-events: none;
}
.ai-bg-rail {
  border-right: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--c-text) 2%, transparent);
}
.ai-bg-side {
  border-right: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--c-text) 1.2%, transparent);
  padding: var(--sp-4) var(--sp-3);
}
.ai-bg-side i {
  display: block;
  height: 9px;
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--c-text) 7%, transparent);
  margin: var(--sp-3) 0;
}
.ai-bg-main { padding: var(--sp-6); }
.ai-bg-main i {
  display: block;
  height: 11px;
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--c-text) 5.5%, transparent);
  margin: var(--sp-3) 0;
}

/* 浮动按钮（与目录按钮 .md-toc-fab 同尺寸 38px） */
.ai-fab {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: none;
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: var(--sh-modal);
  transition: transform .15s, background .15s;
}
.ai-fab:hover { transform: scale(1.06); }
.ai-fab.open { background: var(--c-text-dim); }
.ai-fab svg { width: 18px; height: 18px; }

/* 对话面板：锚定在 dock 条目（按钮）上方 */
.ai-panel {
  position: absolute;
  right: 0;
  bottom: calc(100% + 10px);
  width: var(--ai-panel-w, 440px);
  max-width: calc(100vw - 40px);
  height: min(600px, calc(100vh - 130px));
  display: flex;
  flex-direction: column;
  background: var(--c-bg-screen);
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  box-shadow: var(--sh-panel);
  overflow: hidden;
}

/* 剧场模式：脱离 fab 锚定，视口居中放大（不遮挡整个屏幕，背景仍可见）。
   不用 transform 居中：position:fixed + transform 会新建合成层，面板内流式
   动态插入内容时 Chrome 的命中区域不会跟着更新，表现为按钮点不动、resize
   重排后才可点。改用 inset:0 + margin:auto，居中同样成立且无合成层副作用。 */
.ai-panel.theater {
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(1100px, calc(100vw - 80px));
  height: min(820px, calc(100vh - 60px));
  z-index: var(--z-local-1500);
}
.ai-panel.theater .ai-resizer { display: none; }

/* ---- 侧栏：会话 / 索引状态 / 消息目录，与消息区并排 ---- */
.ai-body {
  flex: 1;
  min-height: 0;
  position: relative;
  container-type: inline-size;
  display: grid;
  grid-template-columns: auto 1fr;
  /* 行高必须由面板高度决定：auto 行会被左栏内容（几百条索引记录）撑到上千 px，
     列表自身的 overflow 就永远不触发，内容会溢出到面板外 */
  grid-template-rows: minmax(0, 1fr);
}
.ai-rail {
  grid-column: 1;
  grid-row: 1;
  min-height: 0;
  /* 固定 px 宽度：auto 轨道据此定宽，不随内容撑开；窄面板下改覆盖式 */
  width: 216px;
  max-width: 216px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--c-bg-panel);
  border-right: 1px solid var(--c-border);
}
/* 左缘拖拽调宽：默认隐形细条，hover/拖拽时淡显居中线 */
.ai-resizer {
  position: absolute;
  left: -3px;
  top: 0;
  bottom: 0;
  width: 8px;
  cursor: col-resize;
  z-index: var(--z-local-3);
  background: transparent;
}
.ai-resizer::after {
  content: '';
  position: absolute;
  left: 3px;
  top: 0;
  bottom: 0;
  width: 2px;
  border-radius: var(--r-sm);
  background: transparent;
  transition: background .15s;
}
.ai-resizer:hover::after,
.ai-resizer.active::after {
  background: var(--c-accent);
  opacity: .55;
}

/* 头部 */
.ai-header {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-3);
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg-panel);
  flex-shrink: 0;
}
/* 输入区容器：给模型设置弹层提供定位上下文（相对输入区向上浮出） */
.ai-composer-area {
  position: relative;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}
/* 模型设置弹层 */
.ai-settings {
  position: absolute;
  bottom: calc(100% + 8px);
  right: 22px;
  z-index: var(--z-local-30);
  width: 260px;
  padding: var(--sp-2);
  border-radius: var(--r-lg);
  background: var(--c-bg-screen);
  border: 1px solid var(--c-border);
  box-shadow: var(--sh-panel);
}
.ai-title-wrap { display: flex; align-items: center; gap: var(--sp-2); min-width: 0; }
.ai-title-text { display: flex; flex-direction: column; gap: var(--sp-1); min-width: 0; }
.ai-title { font-size: var(--fs-3); font-weight: var(--fw-semibold); color: var(--c-text); }
.ai-subtitle {
  max-width: 340px; font-size: var(--fs-code); color: var(--c-text-mute);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.ai-orb {
  width: 28px; height: 28px; flex: none; border-radius: 50%;
  background: var(--skin-ai-grad);
  box-shadow: 0 0 0 4px var(--c-accent-bg), 0 4px 12px color-mix(in srgb, var(--c-accent) 30%, transparent);
}
.ai-theater-status {
  margin-right: var(--sp-1); height: 21px; padding: 0 var(--sp-2); border-radius: var(--r-lg);
  display: inline-flex; align-items: center; gap: var(--sp-1); font-size: var(--fs-code);
  color: var(--c-text-dim); border: 1px solid var(--c-border);
  background: var(--skin-code-bg);
}
.ai-theater-status :deep(.ui-tag-dot) {
  width: 5px; height: 5px; background: var(--c-accent);
}
.ai-header-actions { display: flex; gap: var(--sp-1); }

/* 消息列表（grid 第二列） */
.ai-list {
  grid-column: 2;
  grid-row: 1;
  min-height: 0;
  overflow-y: auto;
  padding: var(--sp-3);
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}
.ai-empty {
  color: var(--c-text-mute);
  font-size: var(--fs-2);
  text-align: center;
  margin-top: var(--sp-6);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-2);
}
.ai-empty svg { width: 28px; height: 28px; opacity: .5; }

/* 输入区：卡片式（无边框 textarea 融入卡片，底部工具行），flex 子元素 */
.ai-input {
  margin: var(--sp-2) var(--sp-3) var(--sp-3);
  padding: var(--sp-2) var(--sp-3) var(--sp-2);
  border: 1px solid color-mix(in srgb, var(--c-accent) 20%, transparent);
  border-radius: var(--r-xl);
  background: var(--c-bg-screen);
  flex-shrink: 0;
  transition: border-color .15s;
}
.ai-input:focus-within { border-color: var(--c-accent); }
/* 面板被拖到过窄时：侧栏退化为覆盖式抽屉，不与消息区争宽度 */
@container (max-width: 460px) {
  .ai-rail {
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    z-index: var(--z-local-4);
    width: min(260px, 78%);
    box-shadow: var(--sh-modal);
  }
}

/* 移动端：面板近乎占满宽度（锚定 dock 条目右缘，dock 距视口右缘 12px），禁拖拽；
   fab 按钮隐藏（底部导航已有 AI 入口），面板经 dock 条目仍可锚定显示 */
@media (max-width: 900px) {
  .ai-panel:not(.theater) { width: calc(100vw - 24px); }
  .ai-resizer { display: none; }
  .ai-fab { display: none; }
  .ai-dock-item { width: 0; height: 0; }
  .ai-rail {
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    z-index: var(--z-local-4);
    width: min(260px, 78%);
    box-shadow: var(--sh-modal);
  }
}
</style>
