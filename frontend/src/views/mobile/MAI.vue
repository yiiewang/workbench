<script setup lang="ts">
// 移动端 AI 对话页：全屏形态，核心逻辑复用 composables/useAIChat（与 PC 面板共用），
// 消息区样式复用全局 styles/ai-chat.css（类名与 PC 一致）。
import { ref, onMounted, provide } from 'vue'
import { useAIChat, aiChatKey } from '../../composables/useAIChat'
import { useStickyScroll } from '../../composables/useStickyScroll'
import FilePickerModal from '../../components/modal/FilePickerModal.vue'
import AiMessage from '../../components/ai/AiMessage.vue'
import AiSummary from '../../components/ai/AiSummary.vue'
import RagRefTooltip from '../../components/ai/RagRefTooltip.vue'

const listEl = ref<HTMLElement | null>(null)
const { onStickScroll, scrollToBottom } = useStickyScroll(listEl)

const chat = useAIChat(scrollToBottom)
provide(aiChatKey, chat)
const {
  aiEnabled, aiModel, messages, input, streaming,
  pendingCtxFiles, showFilePicker,
  dbSessionId, streamingSessions, sessions, sessionsOpen, sessionsLoading,
  visibleMessages, hiddenCount, showMore,
  maybeRestoreLastSession,
  send, stopStreaming,
  removeCtxFile, onPickFiles,
  toggleSessions, loadSessions, loadSession, removeSession, clearChat, timeAgo,
  onInputKeydown,
} = chat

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
      <span class="mai-title">AI 助手</span>
      <span v-if="aiModel" class="mai-model">{{ aiModel }}</span>
      <div class="mai-actions">
        <button class="mai-icon-btn" :class="{ active: sessionsOpen }" title="历史会话" @click="toggleSessions">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
        </button>
        <button class="mai-icon-btn" title="新对话" @click="clearChat">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M5 12h14"/></svg>
        </button>
      </div>
    </header>

    <!-- 会话抽屉：左侧滑入 + 遮罩，消息区始终可见（与 PC 窄屏下的覆盖式 rail 一致） -->
    <div v-if="sessionsOpen" class="mai-mask" @click="toggleSessions"></div>
    <aside v-if="sessionsOpen" class="mai-drawer">
      <div class="mai-sessions-head">
        <span>历史会话</span>
        <div class="mai-drawer-actions">
          <button class="mai-icon-btn" title="刷新" @click="loadSessions">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
          </button>
          <button class="mai-icon-btn" title="关闭" @click="toggleSessions">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
          </button>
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
            <button class="mai-session-del" title="删除会话" @click="removeSession(s.id, $event)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/></svg>
            </button>
          </div>
        </div>
      </div>
    </aside>

    <!-- 消息列表（消息区结构与样式复用全局 ai-chat.css 类） -->
    <div ref="listEl" class="mai-list" @scroll.passive="onStickScroll">
      <div v-if="messages.length === 0" class="mai-hello">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
        </svg>
        <div>有问题尽管问，输入 @ 可引用文件</div>
      </div>

      <button v-if="hiddenCount" class="ai-load-more" @click="showMore">
        加载更早的 {{ hiddenCount }} 条消息
      </button>
      <AiSummary />
      <AiMessage v-for="(m, i) in visibleMessages" :key="i" :message="m" :index="i" />
    </div>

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
  gap: 8px;
  color: var(--text-muted);
}
.mai-empty-icon { font-size: 36px; opacity: .5; }
.mai-empty-title { font-size: 16px; font-weight: 600; color: var(--text-dim); }
.mai-empty-desc { font-size: 12px; }

/* 顶部 */
.mai-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, .06);
  flex-shrink: 0;
  background: rgba(10, 11, 19, .72);
  -webkit-backdrop-filter: blur(18px) saturate(140%);
  backdrop-filter: blur(18px) saturate(140%);
  position: relative;
  z-index: 2;
}
.mai-title { font-size: 17px; font-weight: 700; color: var(--text); }
.mai-model {
  font-size: 10px;
  color: #cdf3ff;
  background: rgba(34, 211, 238, .12);
  border: 1px solid rgba(34, 211, 238, .3);
  border-radius: 9px;
  padding: 1px 8px;
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mai-actions { margin-left: auto; display: flex; gap: 2px; }
.mai-icon-btn {
  border: none;
  background: none;
  color: var(--text-dim);
  cursor: pointer;
  padding: 6px;
  border-radius: 6px;
  display: flex;
}
.mai-icon-btn:hover, .mai-icon-btn.active { background: var(--hover); color: var(--accent); }
.mai-icon-btn svg { width: 18px; height: 18px; }

/* 会话抽屉：左侧滑入 + 遮罩，不替换消息区 */
.mai-mask {
  position: absolute;
  inset: 0;
  z-index: 8;
  background: rgba(0, 0, 0, .32);
}
.mai-drawer {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  z-index: 9;
  width: min(280px, 82%);
  display: flex;
  flex-direction: column;
  background: var(--sidebar-bg);
  border-right: 1px solid var(--border);
  box-shadow: 6px 0 24px rgba(0, 0, 0, .18);
  animation: mai-drawer-in .18s ease-out;
}
@keyframes mai-drawer-in {
  from { transform: translateX(-100%); }
  to { transform: none; }
}
.mai-drawer-actions { display: flex; gap: 2px; }
.mai-sessions-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px 4px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-dim);
}
.mai-sessions-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 6px 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.mai-sessions-empty { text-align: center; color: var(--text-muted); font-size: 13px; margin-top: 24px; }
.mai-session-item {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg);
  cursor: pointer;
}
.mai-session-item.current { border-color: var(--accent); background: var(--active, #e4e6f1); }
.mai-session-title {
  font-size: 14px;
  color: var(--text);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mai-session-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  font-size: 11px;
  color: var(--text-muted);
}
.mai-session-tag { color: var(--accent); border: 1px solid var(--accent); border-radius: 8px; padding: 0 5px; }
.mai-session-generating {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--accent);
  border: 1px solid var(--accent);
  border-radius: 8px;
  padding: 0 5px;
}
.mai-session-generating i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--accent);
  animation: mai-generating-pulse 1s ease-in-out infinite;
}
@keyframes mai-generating-pulse {
  0%, 100% { opacity: .25; }
  50% { opacity: 1; }
}
.mai-session-del {
  margin-left: auto;
  border: none;
  background: none;
  color: var(--text-dim);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  display: flex;
}
.mai-session-del:hover { background: #fde8ea; color: #cf222e; }
.mai-session-del svg { width: 13px; height: 13px; }

/* 消息列表容器（消息本身用全局 ai-chat.css 类） */
.mai-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.mai-hello {
  color: var(--text-muted);
  font-size: 13px;
  text-align: center;
  margin-top: 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.mai-hello svg { width: 28px; height: 28px; opacity: .5; }

/* 输入区：悬浮玻璃输入框，底部渐变遮住消息滚动 */
.mai-input-wrap {
  flex-shrink: 0;
  padding: 8px 12px 10px;
  background: linear-gradient(to top, rgba(10, 11, 19, .94) 55%, rgba(10, 11, 19, 0));
}
.mai-input {
  border: 1px solid rgba(124, 92, 255, .35);
  border-radius: 22px;
  padding: 10px 12px;
  background: rgba(16, 18, 30, .78);
  -webkit-backdrop-filter: blur(22px) saturate(150%);
  backdrop-filter: blur(22px) saturate(150%);
  box-shadow: 0 12px 30px rgba(0, 0, 0, .45), 0 0 22px rgba(124, 92, 255, .14);
  transition: border-color .15s, box-shadow .15s;
}
.mai-input:focus-within {
  border-color: rgba(124, 92, 255, .7);
  box-shadow: 0 12px 30px rgba(0, 0, 0, .45), 0 0 26px rgba(124, 92, 255, .28);
}
.mai-input-tools { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin-bottom: 6px; }
.mai-chip {
  display: inline-flex; align-items: center; gap: 4px;
  flex-shrink: 0;
  border: 1px solid var(--border); border-radius: 12px;
  background: transparent; color: var(--text-dim);
  font-size: 11px; padding: 3px 9px; cursor: pointer;
  white-space: nowrap;
}
.mai-chip svg { width: 12px; height: 12px; flex-shrink: 0; }
.mai-chip:hover, .mai-chip:active { color: var(--accent); border-color: var(--accent); }
.mai-ctx-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--code-bg);
  color: var(--text);
  font-size: 11px;
  padding: 2px 4px 2px 7px;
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
  color: var(--text-dim);
  font-size: 12px;
  line-height: 1;
  cursor: pointer;
}
.mai-ctx-remove:hover { background: #fde8ea; color: #cf222e; }
.mai-input-row { display: flex; align-items: center; gap: 8px; }
.mai-input-row textarea {
  flex: 1;
  resize: none;
  border: none;
  /* 单行时文字与 34px 圆形按钮中线对齐（按钮高/2 - 行高/2 ≈ 6px 顶部补偿） */
  padding: 6px 0 0;
  min-height: 34px;
  font-size: 14px;
  font-family: inherit;
  line-height: 1.55;
  background: transparent;
  color: var(--text);
  outline: none;
  max-height: 120px;
}
.mai-input-row textarea::placeholder { color: var(--text-muted); }
.mai-send {
  border: none;
  border-radius: 50%;
  background: var(--grad);
  color: #fff;
  cursor: pointer;
  width: 34px;
  height: 34px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  box-shadow: 0 8px 20px rgba(124, 92, 255, .45);
}
.mai-send svg { width: 16px; height: 16px; }
.mai-send:disabled { opacity: .35; cursor: default; box-shadow: none; }
.mai-send.stop { background: rgba(255, 255, 255, .16); box-shadow: none; }

/* 用户气泡：消息气泡样式在全局 ai-chat.css，移动端覆盖成渐变胶囊 */
.m-ai :deep(.ai-bubble.user) {
  background: var(--grad);
  border-radius: 18px 18px 6px 18px;
  padding: 10px 14px;
  box-shadow: 0 10px 24px rgba(124, 92, 255, .3);
}
</style>
