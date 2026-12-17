<script setup lang="ts">
// 移动端 AI 对话页：全屏形态，核心逻辑复用 composables/useAIChat（与 PC 面板共用），
// 消息区样式复用全局 styles/ai-chat.css（类名与 PC 一致）。
import { ref, onMounted, provide } from 'vue'
import { useAIChat, aiChatKey } from '../../composables/useAIChat'
import { useStickyScroll } from '../../composables/useStickyScroll'
import FilePickerModal from '../../components/modal/FilePickerModal.vue'
import AiMessage from '../../components/ai/AiMessage.vue'
import AiSummary from '../../components/ai/AiSummary.vue'
import AiSettingsPopover from '../../components/ai/AiSettingsPopover.vue'
import AiApprovalBar from '../../components/ai/AiApprovalBar.vue'
import RagRefTooltip from '../../components/ai/RagRefTooltip.vue'
import IconButton from '../../components/ui/IconButton.vue'

const listEl = ref<HTMLElement | null>(null)
const { onStickScroll, scrollToBottom } = useStickyScroll(listEl)

const chat = useAIChat(scrollToBottom)
provide(aiChatKey, chat)
const {
  aiEnabled, currentModel, messages, input, streaming,
  gateways, modelSettings, updateModelSettings,
  pendingCtxFiles, showFilePicker,
  dbSessionId, streamingSessions, sessions, sessionsOpen, sessionsLoading,
  visibleMessages, hiddenCount, showMore,
  maybeRestoreLastSession,
  send, stopStreaming,
  removeCtxFile, onPickFiles,
  toggleSessions, loadSessions, loadSession, removeSession, clearChat, timeAgo,
  onInputKeydown,
} = chat

// 模型设置（网关 / 上下文 / 推理强度 / 深度思考 / 轮次 / 输出上限）：与 PC 同一个弹层
const settingsOpen = ref(false)
// 两个底部弹层互斥：打开设置时收起历史会话，反之亦然
function toggleSettings() {
  if (sessionsOpen.value) toggleSessions()
  settingsOpen.value = !settingsOpen.value
}
function openSessions() {
  settingsOpen.value = false
  toggleSessions()
}

// 进入页面即对话场景：自动接上最近会话
onMounted(() => {
  maybeRestoreLastSession()
})
</script>

<template>
<div class="m-ai">
  <!-- 未配置提示 -->
  <div v-if="!aiEnabled" class="mai-empty">
    <div class="mai-empty-icon">✦</div>
    <div class="mai-empty-title">AI 未配置</div>
    <div class="mai-empty-desc">请在服务端 config.yaml 设置 ai.api_key 后使用</div>
  </div>

  <template v-else>
    <!-- 顶部 -->
    <header class="mai-header">
      <div class="mai-head-grow">
        <div class="mai-title">AI 助手</div>
        <div v-if="currentModel" class="mai-model"><i></i>{{ currentModel }}</div>
      </div>
      <div class="mai-actions">
        <IconButton plain label="模型设置" :active="settingsOpen" @click="toggleSettings">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.9.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/></svg>
        </IconButton>
        <IconButton plain label="历史会话" :active="sessionsOpen" @click="openSessions">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
        </IconButton>
        <IconButton plain label="新对话" @click="clearChat">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M5 12h14"/></svg>
        </IconButton>
      </div>
    </header>

    <!-- 会话抽屉：左侧滑入 + 遮罩，消息区始终可见（与 PC 窄屏下的覆盖式 rail 一致） -->
    <div v-if="sessionsOpen" class="mai-mask" @click="toggleSessions"></div>
    <aside v-if="sessionsOpen" class="mai-sheet">
      <div class="mai-sheet-grabber"></div>
      <div class="mai-sessions-head">
        <span>历史会话</span>
        <div class="mai-drawer-actions">
          <IconButton plain label="刷新" @click="loadSessions">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
          </IconButton>
          <IconButton plain label="关闭" @click="toggleSessions">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
          </IconButton>
        </div>
      </div>
      <div class="mai-sessions-list">
        <div v-if="sessionsLoading && !sessions.length" class="mai-sessions-empty">加载中…</div>
        <div v-else-if="!sessions.length" class="mai-sessions-empty">暂无历史会话</div>
        <div
          v-for="s in sessions"
          :key="s.id"
          class="mai-session-item"
          :class="{ current: s.id === dbSessionId }"
          :title="s.title"
          @click="loadSession(s.id)"
        >
          <div class="mai-session-title">{{ s.title || '新对话' }}</div>
          <div class="mai-session-meta">
            <span>{{ timeAgo(s.updatedAt) }}</span>
            <span v-if="s.id === dbSessionId" class="mai-session-tag">当前</span>
            <span v-if="streamingSessions.has(s.id)" class="mai-session-generating"><i></i>生成中</span>
            <span v-if="s.pendingApprovals" class="mai-session-pending">待确认 {{ s.pendingApprovals }}</span>
            <button class="mai-session-del" title="删除会话" @click="removeSession(s.id, $event)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/></svg>
            </button>
          </div>
        </div>
      </div>
    </aside>

    <!-- 模型设置：与历史会话同一个底部弹层形态，内部复用 PC 的设置面板 -->
    <div v-if="settingsOpen" class="mai-mask" @click="settingsOpen = false"></div>
    <aside v-if="settingsOpen" class="mai-sheet mai-settings">
      <div class="mai-sheet-grabber"></div>
      <div class="mai-sessions-head">
        <span>模型设置</span>
        <IconButton plain label="关闭" @click="settingsOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </IconButton>
      </div>
      <div class="mai-settings-body">
        <AiSettingsPopover :gateways="gateways" :settings="modelSettings" @change="updateModelSettings" />
      </div>
    </aside>

    <!-- 消息列表（消息区结构与样式复用全局 ai-chat.css 类；摘要条是列表内的 sticky 首项） -->
    <div ref="listEl" class="mai-list" @scroll.passive="onStickScroll">
      <AiSummary />

      <div v-if="messages.length === 0" class="mai-hello">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
        </svg>
        <div>有问题尽管问，输入 @ 可引用文件</div>
      </div>

      <button v-if="hiddenCount" class="ai-load-more" @click="showMore">
        加载更早的 {{ hiddenCount }} 条消息
      </button>
      <AiMessage v-for="(m, i) in visibleMessages" :key="i" :message="m" :index="i" />
    </div>

    <!-- 待确认审批：固定在输入区上方，卡片滚出视口也能确认 -->
    <AiApprovalBar />

    <!-- 输入区 -->
    <div class="mai-input-wrap">
      <div class="mai-input">
        <!-- 输入区工具栏：引用文件入口 + 已选文件 chips（与 PC 面板同一入口语义） -->
        <div class="mai-input-tools">
          <button class="mai-chip" title="引用文件（也可直接输入 @）" @click="showFilePicker = true">
            <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2">
              <path d="M3 1h6l5 5v9H3V1z"/><path d="M9 1v5h5"/>
            </svg>
            @ 引用文件
          </button>
          <span v-for="p in pendingCtxFiles" :key="p" class="mai-ctx-chip" :title="p">
            <span class="mai-ctx-name">{{ p.split('/').pop() || p }}</span>
            <button class="mai-ctx-remove" @click="removeCtxFile(p)">&times;</button>
          </span>
        </div>
        <div class="mai-input-row">
          <textarea
            v-model="input"
            rows="1"
            placeholder="发送消息，输入 @ 引用文件"
            @keydown="onInputKeydown"
          ></textarea>
          <button v-if="streaming" class="mai-send stop" title="停止" @click="stopStreaming">
            <svg viewBox="0 0 24 24" fill="currentColor"><rect x="7" y="7" width="10" height="10" rx="2"/></svg>
          </button>
          <button v-else class="mai-send" :disabled="!input.trim()" title="发送" @click="send">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 19V5M5 12l7-7 7 7"/>
            </svg>
          </button>
        </div>
      </div>
    </div>

    <!-- @ 文件引用选择器 -->
    <FilePickerModal
      v-if="showFilePicker"
      title="引用文件"
      @confirm="onPickFiles"
      @close="showFilePicker = false"
    />

    <!-- RAG 引用编号悬浮预览（移动端触屏无 hover，仍支持触控笔/鼠标场景） -->
    <RagRefTooltip />
  </template>
</div>
</template>
<style scoped>
.m-ai {
  position: relative;
  height: 100%;
  display: flex;
  flex-direction: column;
  max-width: 768px;
  margin: 0 auto;
  width: 100%;
  box-sizing: border-box;
}

/* 未配置 */
.mai-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--sp-2);
  color: var(--c-text-mute);
}
.mai-empty-icon { font-size: var(--fs-display-lg); opacity: .5; }
.mai-empty-title { font-size: var(--fs-5); font-weight: var(--fw-semibold); color: var(--c-text-dim); }
.mai-empty-desc { font-size: var(--fs-2); }

/* 顶部 */
.mai-header {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--sp-1) var(--sp-3) var(--sp-2);
  flex-shrink: 0;
  position: relative;
  z-index: var(--z-local-2);
}
.mai-head-grow { text-align: center; min-width: 0; }
.mai-title { font-size: var(--fs-5); font-weight: var(--fw-semibold); color: var(--c-text); }
.mai-model {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--sp-1);
  margin-top: var(--sp-1);
  font-size: var(--fs-2);
  color: var(--c-text-mute);
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mai-model i { width: 6px; height: 6px; border-radius: 50%; background: var(--c-ok); flex-shrink: 0; }
.mai-actions {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  display: flex;
  gap: var(--sp-1);
}
.mai-actions :deep(.ui-icon-btn),
.mai-sessions-head :deep(.ui-icon-btn) { color: var(--c-accent); }
.mai-actions :deep(.ui-icon-btn svg),
.mai-sessions-head :deep(.ui-icon-btn svg) { width: 22px; height: 22px; }

/* 历史会话：底部弹层（与待办详情、原型 v2 一致） */
.mai-mask {
  position: absolute;
  inset: 0;
  z-index: var(--z-local-8);
  background: var(--c-overlay);
}
.mai-sheet {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: var(--z-local-9);
  max-height: 72%;
  display: flex;
  flex-direction: column;
  background: var(--c-bg-screen);
  border-radius: var(--r-xl) var(--r-xl) 0 0;
  box-shadow: var(--sh-sheet);
  animation: mai-sheet-in .22s ease-out;
}
@keyframes mai-sheet-in {
  from { transform: translateY(100%); }
  to { transform: none; }
}
.mai-sheet-grabber {
  width: 36px; height: 5px; border-radius: var(--r-sm); background: var(--c-border);
  margin: var(--sp-2) auto var(--sp-1); flex-shrink: 0;
}
.mai-drawer-actions { display: flex; gap: var(--sp-1); }
.mai-settings-body { padding: 0 var(--sp-4) var(--sp-4); overflow-y: auto; }
.mai-sessions-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--sp-2) var(--sp-4) var(--sp-2);
  font-size: var(--fs-5);
  font-weight: var(--fw-semibold);
  color: var(--c-text);
}
.mai-sessions-list { flex: 1; min-height: 0; overflow: auto; padding: 0 0 var(--sp-5); }
.mai-sessions-empty { text-align: center; color: var(--c-text-mute); font-size: var(--fs-3); margin: var(--sp-6) 0; }
.mai-session-item {
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  margin: 0 var(--sp-4);
  padding: var(--sp-3) var(--sp-1);
  position: relative;
  cursor: pointer;
}
.mai-session-item + .mai-session-item { border-top: .5px solid var(--c-border); }
.mai-session-item.current .mai-session-title { color: var(--c-accent); }
.mai-session-title {
  font-size: var(--fs-4);
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mai-session-meta {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  font-size: var(--fs-2);
  color: var(--c-text-mute);
}
.mai-session-tag { color: var(--c-accent); font-size: var(--fs-1); }
.mai-session-generating { display: inline-flex; align-items: center; gap: var(--sp-1); color: var(--c-accent); font-size: var(--fs-1); }
.mai-session-generating i {
  width: 5px; height: 5px; border-radius: 50%; background: var(--c-accent);
  animation: mai-pulse 1.2s ease-in-out infinite;
}
@keyframes mai-pulse { 0%, 100% { opacity: .35; } 50% { opacity: 1; } }
/* 待确认审批：离开对话页后仍能在会话列表看到 */
.mai-session-pending { color: var(--c-warn); font-size: var(--fs-1); }
.mai-session-del {
  margin-left: auto;
  border: none;
  background: none;
  color: var(--c-text-mute);
  cursor: pointer;
  padding: var(--sp-1);
  border-radius: var(--r-sm);
  display: flex;
}
.mai-session-del:hover { color: var(--c-err); }
.mai-session-del svg { width: 14px; height: 14px; }

.mai-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden; /* 超宽代码块/表格不得横向溢出消息列 */
  padding: 0 var(--sp-4) var(--sp-3);
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
  border-radius: var(--r-xl);
}
.mai-hello {
  color: var(--c-text-mute);
  font-size: var(--fs-3);
  text-align: center;
  margin-top: var(--sp-7);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-2);
}
.mai-hello svg { width: 28px; height: 28px; opacity: .5; }

/* 上下文摘要：消息列表内的 sticky 首项，固定在聊天区最上沿，消息从其下滚过。
   不使用负 top / 负 margin：那会把内容盒顶边上移，滚动时露出消息卡被截断的文字 */
.m-ai :deep(.ai-summary) {
  position: sticky;
  top: 0;
  z-index: var(--z-local-6);
  flex-shrink: 0;
  margin: 0;
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--c-border);
  /* border-radius: var(--r-xl); */
  background: var(--skin-glass);
  font-size: var(--fs-code);
  color: var(--c-text-dim);
}
/* 展开时与下方浮层拼成一张卡：上圆角、去掉接缝，圆角交给浮层底部 */
.m-ai :deep(.ai-summary[open]) {
  border-bottom: none;
  /* border-radius: var(--r-xl) var(--r-xl) 0 0; */
}
/* 展开内容浮在消息之上，不占列表布局高度（不挤压聊天内容） */
.m-ai :deep(.ai-summary-body) {
  position: absolute;
  top: 100%;
  left: -1px;
  right: -1px;
  margin-top: 0;
  max-height: 34vh;
  overflow-y: auto;
  padding: var(--sp-2) var(--sp-3) var(--sp-3);
  border: 1px solid var(--c-border);
  border-top: none;
  /* border-radius: 0 0 var(--r-xl) var(--r-xl); */
  background: var(--skin-glass);
  box-shadow: var(--sh-modal);
}

/* 输入区：悬浮玻璃输入框，底部渐变遮住消息滚动 */
.mai-input-wrap { flex-shrink: 0; padding: var(--sp-2) var(--sp-3) var(--sp-2); }
.mai-input {
  border: .5px solid var(--c-border);
  border-radius: var(--r-xl);
  padding: var(--sp-2) var(--sp-3);
  background: var(--skin-glass);
  transition: border-color .15s;
}
.mai-input:focus-within { border-color: var(--c-accent); }
.mai-input-tools { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-2); margin-bottom: var(--sp-2); }
.mai-chip {
  display: inline-flex; align-items: center; gap: var(--sp-1);
  flex-shrink: 0;
  border: 1px solid var(--c-border); border-radius: var(--r-xl);
  background: transparent; color: var(--c-text-dim);
  font-size: var(--fs-1); padding: var(--sp-1) var(--sp-2); cursor: pointer;
  white-space: nowrap;
}
.mai-chip svg { width: 12px; height: 12px; flex-shrink: 0; }
.mai-chip:hover, .mai-chip:active { color: var(--c-accent); border-color: var(--c-accent); }
.mai-ctx-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  max-width: 100%;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--skin-code-bg);
  color: var(--c-text);
  font-size: var(--fs-1);
  padding: var(--sp-1) var(--sp-1) var(--sp-1) var(--sp-2);
}
.mai-ctx-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 140px;
}
.mai-ctx-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  flex-shrink: 0;
  border: none;
  border-radius: 50%;
  background: none;
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  line-height: 1;
  cursor: pointer;
}
.mai-ctx-remove:hover { background: var(--c-err-bg); color: var(--c-err); }
.mai-input-row { display: flex; align-items: center; gap: var(--sp-2); }
.mai-input-row textarea {
  flex: 1;
  resize: none;
  border: none;
  /* 单行时文字与 34px 圆形按钮中线对齐（按钮高/2 - 行高/2 ≈ 6px 顶部补偿） */
  padding: var(--sp-2) 0 0;
  min-height: 34px;
  font-size: var(--fs-4);
  font-family: inherit;
  line-height: 1.55;
  background: transparent;
  color: var(--c-text);
  outline: none;
  max-height: 120px;
}
.mai-input-row textarea::placeholder { color: var(--c-text-mute); }
.mai-send {
  border: none;
  border-radius: 50%;
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  cursor: pointer;
  width: 34px;
  height: 34px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.mai-send svg { width: 16px; height: 16px; }
.mai-send:disabled { opacity: .35; cursor: default; }
.mai-send.stop { background: var(--c-bg-hover); color: var(--c-text-dim); }

/* 消息：与原型一致——不放头像；用户侧渐变胶囊，助手侧整体包一张玻璃卡，
   元信息（操作/引用/token）作为卡内页脚。样式源在全局 ai-chat.css，这里移动端覆盖。 */
.m-ai :deep(.ai-avatar) { display: none; }
.m-ai :deep(.ai-msg.assistant .ai-msg-col) {
  width: 100%;
  padding: var(--sp-3) var(--sp-4);
  border-radius: var(--r-xl);
  background: var(--skin-glass);
  border: 1px solid var(--c-border);
  box-shadow: var(--sh-soft);
  overflow: hidden; /* 卡内滚动，超宽代码块/表格不撑破消息列 */
}
.m-ai :deep(.ai-msg.assistant .ai-md) { overflow-wrap: anywhere; }
/* 宽表 / 长代码：横向滚动交给统一容器（.ai-md-scroll）。
   不能再给 pre / table 限 max-width:100%——那会把 max-content 的宽度压回容器宽，
   宽表又变回挤成一团、表头与内容列错位。 */
.m-ai :deep(.ai-md-scroll) { margin: var(--sp-2) 0; }
/* 细滚动条，避免默认粗条压在卡内 */
.m-ai :deep(.ai-md-scroll)::-webkit-scrollbar { height: 6px; }
.m-ai :deep(.ai-md-scroll)::-webkit-scrollbar-track { background: transparent; }
.m-ai :deep(.ai-md-scroll)::-webkit-scrollbar-thumb {
  background: var(--c-bg-hover);
  border-radius: var(--r-sm);
}
.m-ai :deep(.ai-msg.assistant .ai-meta) {
  margin-top: var(--sp-2);
  padding-top: var(--sp-2);
  border-top: 1px solid var(--c-border);
}
.m-ai :deep(.ai-msg-actions) { opacity: .5; }
.m-ai :deep(.ai-bubble.user) {
  max-width: 80%;
  background: var(--c-accent);
  color: var(--c-text-on-accent);
  border-radius: var(--r-xl) var(--r-xl) var(--r-sm) var(--r-xl);
  padding: var(--sp-2) var(--sp-3);
  box-shadow: none;
}
/* mark 高亮：浅底上用标准浅黄底 + 深色字 */
.m-ai :deep(.ai-md mark) {
  background: color-mix(in srgb, var(--c-warn) 55%, transparent);
  color: var(--c-text);
}
</style>
