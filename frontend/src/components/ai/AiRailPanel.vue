<script setup lang="ts">
// 左栏：会话 / 索引状态 / 消息目录并排展示，不覆盖消息区。
// 会话数据与操作来自父级 provide 的 chat 实例（同一份状态），
// 索引面板的数据加载与分组留在 AiChat（切 tab 时由父级触发刷新）。
import { computed, inject } from 'vue'
import type { AIIndexStatus } from '../../api/ai'
import { aiChatKey } from '../../composables/useAIChat'
import { RAIL_TABS, type IndexGroup, type RailTab } from './rail'
import IconButton from '../ui/IconButton.vue'

const props = defineProps<{
  tab: RailTab
  theater: boolean
  activeToc: number
  indexData: AIIndexStatus | null
  indexLoading: boolean
  indexGroups: IndexGroup[]
  collapsedDirs: string[]
}>()
const emit = defineEmits<{
  selectTab: [tab: RailTab]
  refreshIndex: []
  toggleGroup: [dir: string]
  jump: [index: number]
}>()

const chat = inject(aiChatKey)!
const {
  sessions, sessionsLoading, dbSessionId, streamingSessions, visibleMessages,
  loadSessions, loadSession, removeSession, timeAgo,
} = chat

// 原型索引卡第三行「上次重建」：取文件级 indexedAt 的最近一次，不编造全量重建时间
const lastRebuilt = computed(() => {
  const times = (props.indexData?.items || []).map(it => it.indexedAt).filter(Boolean).sort()
  return times.length ? timeAgo(times[times.length - 1]) : '—'
})

// 会话按日期分组（原型 .lbl "今天" / "更早"）
const sessionGroups = computed(() => {
  const now = new Date()
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  const groups: { label: string; items: typeof sessions.value }[] = []
  let todayItems: typeof sessions.value = []
  let earlierItems: typeof sessions.value = []
  for (const s of sessions.value) {
    const t = new Date(s.updatedAt).getTime()
    if (t >= today) todayItems.push(s)
    else earlierItems.push(s)
  }
  if (todayItems.length) groups.push({ label: '今天', items: todayItems })
  if (earlierItems.length) groups.push({ label: '更早', items: earlierItems })
  return groups
})

function tocSummary(m: { role: string; content: string; toolCalls?: readonly unknown[] }): string {
  if (m.toolCalls?.length && !m.content) return `[工具调用 ×${m.toolCalls.length}]`
  const s = (m.content || '').replace(/\s+/g, ' ').trim()
  return s.slice(0, 60) + (s.length > 60 ? '…' : '') || '（空）'
}
</script>

<template>
  <aside class="ai-rail">
    <div class="ai-rail-tabs">
      <button
        v-for="t in RAIL_TABS"
        :key="t.id"
        class="ai-rail-tab"
        :class="{ active: tab === t.id }"
        @click="emit('selectTab', t.id)"
      >{{ t.label }}</button>
    </div>

    <div class="ai-rail-content">
      <!-- 历史会话 -->
      <template v-if="tab === 'sessions'">
        <div class="ai-rail-tools">
          <span>{{ sessions.length }} 个会话</span>
          <IconButton label="刷新" @click="loadSessions">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
          </IconButton>
        </div>
        <div class="ai-sessions-list">
          <div v-if="sessionsLoading && !sessions.length" class="ai-sessions-empty">加载中…</div>
          <div v-else-if="!sessions.length" class="ai-sessions-empty">暂无历史会话</div>
          <template v-for="g in sessionGroups" :key="g.label">
            <div class="ai-sessions-lbl">{{ g.label }}</div>
            <div
              v-for="s in g.items"
              :key="s.id"
              class="ai-session-item"
              :class="{ current: s.id === dbSessionId }"
              :title="s.title"
              @click="loadSession(s.id)"
            >
              <svg class="ai-session-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
              <div class="ai-session-info">
                <div class="ai-session-title">{{ s.title || '新对话' }}</div>
                <div class="ai-session-meta">
                  <span>{{ timeAgo(s.updatedAt) }}</span>
                  <span v-if="s.id === dbSessionId" class="ai-session-current-tag">当前</span>
                  <span v-if="streamingSessions.has(s.id)" class="ai-session-generating"><i></i>生成中</span>
                  <span v-if="s.pendingApprovals" class="ai-session-pending">待确认 {{ s.pendingApprovals }}</span>
                  <button class="ai-session-del" title="删除会话" @click="removeSession(s.id, $event)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/></svg>
                  </button>
                </div>
              </div>
            </div>
          </template>
        </div>
        <!-- 剧场态：会话栏底部常驻索引摘要（原型 .ap-index） -->
        <div v-if="theater && indexData" class="ai-index-card">
          <div class="ai-index-card-title">索引状态</div>
          <div class="ai-index-card-row"><span>已索引文件</span><b>{{ indexData.summary.files }}</b></div>
          <div class="ai-index-card-row"><span>失败 / 跳过</span><b class="bad">{{ indexData.summary.errors }}</b></div>
          <div class="ai-index-card-row"><span>上次重建</span><b>{{ lastRebuilt }}</b></div>
        </div>
      </template>

      <!-- 文件索引状态（RAG 可视化：哪些文件已索引/失败） -->
      <template v-else-if="tab === 'index'">
        <div class="ai-rail-tools">
          <span>文件索引状态</span>
          <IconButton label="刷新" @click="emit('refreshIndex')">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
          </IconButton>
        </div>
        <div v-if="indexData" class="ai-index-summary">
          <div class="ai-index-stat"><b>{{ indexData.summary.files }}</b><span>文件</span></div>
          <div class="ai-index-stat"><b>{{ indexData.summary.chunks }}</b><span>文本块</span></div>
          <div class="ai-index-stat" :class="{ bad: indexData.summary.errors > 0 }"><b>{{ indexData.summary.errors }}</b><span>失败</span></div>
        </div>
        <div class="ai-sessions-list ai-index-list">
          <div v-if="indexLoading && !indexData" class="ai-sessions-empty">加载中…</div>
          <div v-else-if="!indexData?.items?.length" class="ai-sessions-empty">
            暂无索引（上传文本文件或触发全量重建）
          </div>
          <template v-for="g in indexGroups" :key="g.dir">
            <button class="ai-index-group" :class="{ collapsed: collapsedDirs.includes(g.dir) }" @click="emit('toggleGroup', g.dir)">
              <span class="ai-index-chev">▾</span>
              <span class="ai-index-dir">{{ g.dir }}</span>
              <span class="ai-index-group-meta" :class="{ bad: g.errors > 0 }">{{ g.rows.length }} 个文件 · {{ g.chunks }} 块<span v-if="g.errors"> · {{ g.errors }} 失败</span></span>
            </button>
            <template v-if="!collapsedDirs.includes(g.dir)">
              <div
                v-for="it in g.rows"
                :key="it.path"
                class="ai-index-item"
                :class="{ error: it.status !== 'ok' }"
                :title="it.error ? it.path + '：' + it.error : it.path"
              >
                <span class="ai-index-dot-slot"><span v-if="it.status !== 'ok'" class="ai-index-dot"></span></span>
                <span class="ai-index-name">{{ it.name }}</span>
                <span v-if="it.status === 'ok'" class="ai-index-chunks"><b>{{ it.chunkCount }}</b> 块</span>
                <span v-else class="ai-index-fail">失败</span>
              </div>
            </template>
          </template>
        </div>
      </template>

      <!-- 消息目录：摘要直接列出，滚动时高亮当前条目 -->
      <template v-else>
        <div class="ai-rail-tools"><span>消息目录</span></div>
        <div class="ai-toc-list">
          <button
            v-for="(m, i) in visibleMessages"
            :key="'toc' + i"
            class="ai-toc-item"
            :class="{ active: i === activeToc }"
            @click="emit('jump', i)"
          >
            <span class="ai-toc-role" :class="m.role">{{ m.role === 'user' ? '问' : '答' }}</span>
            <span class="ai-toc-summary">{{ tocSummary(m) }}</span>
          </button>
          <div v-if="!visibleMessages.length" class="ai-sessions-empty">暂无消息</div>
        </div>
      </template>
    </div>
  </aside>
</template>

<style scoped>
/* 容器 .ai-rail 的网格定位、容器查询与移动端抽屉样式留在 AiChat.vue（根元素共享作用域） */
.ai-rail-tabs {
  display: flex;
  flex-shrink: 0;
  gap: var(--sp-1);
  padding: 0 var(--sp-2);
  border-bottom: 1px solid var(--c-border);
}
.ai-rail-tab {
  flex: 1;
  border: none;
  border-bottom: 2px solid transparent;
  background: none;
  padding: var(--sp-2) var(--sp-1);
  font-size: var(--fs-1);
  color: var(--c-text-dim);
  cursor: pointer;
}
.ai-rail-tab:hover { color: var(--c-text); }
.ai-rail-tab.active { color: var(--c-accent); border-bottom-color: var(--c-accent); }
.ai-rail-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.ai-rail-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-2) var(--sp-1) var(--sp-2);
  font-size: var(--fs-code);
  color: var(--c-text-mute);
}
.ai-rail-foot {
  flex-shrink: 0;
  padding: var(--sp-2) var(--sp-2);
  border-top: 1px solid var(--c-border);
}
.ai-rail-view {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  width: 100%;
  border: none;
  border-radius: var(--r-sm);
  background: none;
  color: var(--c-text-dim);
  font-size: var(--fs-1);
  padding: var(--sp-1) var(--sp-2);
  cursor: pointer;
}
.ai-rail-view:hover { background: var(--c-bg-hover); color: var(--c-text); }
.ai-rail-view.active { color: var(--c-accent); }
.ai-rail-view svg { width: 13px; height: 13px; }

/* 目录列表：摘要常显，滚动时高亮当前消息 */
.ai-toc-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
  padding: var(--sp-1) var(--sp-2) var(--sp-2);
}
.ai-toc-item {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  width: 100%;
  border: none;
  border-radius: var(--r-sm);
  background: none;
  padding: var(--sp-1) var(--sp-2);
  font-size: var(--fs-1);
  line-height: 1.45;
  color: var(--c-text-dim);
  text-align: left;
  cursor: pointer;
}
.ai-toc-item:hover { background: var(--c-bg-hover); color: var(--c-text); }
.ai-toc-item.active { background: var(--c-bg-active); color: var(--c-text); }
.ai-toc-role {
  flex: none;
  width: 16px;
  height: 16px;
  border-radius: var(--r-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--fs-code);
  background: var(--skin-code-bg);
  color: var(--c-text-dim);
}
.ai-toc-role.user { background: var(--c-accent); color: var(--c-text-on-accent); }
.ai-toc-summary {
  min-width: 0;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

/* 会话 / 索引状态列表（侧栏内容区，窄栏适配） */
.ai-index-summary {
  display: flex; flex: none; gap: var(--sp-2); padding: var(--sp-2) var(--sp-2) var(--sp-2);
  border-bottom: 1px solid var(--c-border);
}
.ai-index-stat {
  flex: 1; min-width: 0; display: flex; flex-direction: column; gap: var(--sp-1);
  padding: var(--sp-1) var(--sp-2); border: 1px solid var(--c-border); border-radius: var(--r-sm);
  background: var(--skin-code-bg);
}
.ai-index-stat b {
  font-size: var(--fs-3); font-weight: var(--fw-semibold); line-height: 1.2; color: var(--c-text);
  font-variant-numeric: tabular-nums; white-space: nowrap;
}
.ai-index-stat span {
  max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  font-size: var(--fs-code); color: var(--c-text-dim);
}
.ai-index-stat.bad b { color: var(--c-err); }

.ai-sessions-list.ai-index-list { gap: 0; }
.ai-index-group {
  position: sticky; top: 0; z-index: var(--z-local-1);
  flex: none; display: flex; align-items: center; gap: var(--sp-2);
  width: 100%; height: 20px; margin-top: var(--sp-1); padding: 0 var(--sp-2) 0 var(--sp-1);
  border: none; border-bottom: 1px solid var(--c-border); border-radius: 0;
  background: var(--c-bg-screen); color: var(--c-text-dim);
  font-family: var(--font-mono); font-size: var(--fs-code);
  text-align: left; cursor: pointer;
}
.ai-index-group:first-child { margin-top: 0; }
.ai-index-group:hover { color: var(--c-text); }
.ai-index-chev {
  flex: none; width: 9px; font-size: var(--fs-code); line-height: 1;
  color: var(--c-text-mute); transition: transform .12s;
}
.ai-index-group.collapsed .ai-index-chev { transform: rotate(-90deg); }
.ai-index-dir {
  flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.ai-index-group-meta {
  flex: none; font-family: inherit; font-size: var(--fs-code); color: var(--c-text-mute);
}
.ai-index-group-meta.bad { color: var(--c-err); }

.ai-index-item {
  flex: none; display: flex; align-items: center; gap: var(--sp-2);
  height: 22px; padding: 0 var(--sp-2) 0 var(--sp-3); font-size: var(--fs-1); cursor: default;
}
.ai-index-item:hover { background: var(--skin-code-bg); }
.ai-index-dot-slot { flex: none; width: 7px; }
.ai-index-dot { display: block; width: 7px; height: 7px; border-radius: 50%; background: var(--c-err); }
.ai-index-name {
  flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  color: var(--c-text);
}
.ai-index-item.error .ai-index-name { color: var(--c-err); }
.ai-index-chunks {
  flex: none; font-size: var(--fs-code); color: var(--c-text-mute); font-variant-numeric: tabular-nums;
}
.ai-index-chunks b { font-weight: var(--fw-medium); color: var(--c-text-dim); }
.ai-index-fail { flex: none; font-size: var(--fs-code); color: var(--c-err); }

.ai-sessions-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: var(--sp-2) var(--sp-2) var(--sp-2);
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
}
.ai-sessions-empty {
  text-align: center;
  color: var(--c-text-mute);
  font-size: var(--fs-2);
  margin-top: var(--sp-6);
}
/* 日期分组标签（原型 .lbl） */
.ai-sessions-lbl {
  font-size: var(--fs-code);
  letter-spacing: .12em;
  text-transform: uppercase;
  color: var(--c-text-mute);
  padding: var(--sp-2) var(--sp-2) var(--sp-1);
  flex: none;
}
.ai-session-item {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  /* 右侧留出删除按钮的位置（绝对定位），不跟状态徽标抢同一行宽度 */
  padding: var(--sp-2) var(--sp-6) var(--sp-2) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  background: var(--c-bg-screen);
  cursor: pointer;
  transition: border-color .15s;
}
.ai-session-item:hover { border-color: var(--c-accent); }
.ai-session-item.current { border-color: var(--c-accent); background: var(--c-bg-active); }
.ai-session-icon {
  width: 11px;
  height: 11px;
  flex: none;
  margin-top: var(--sp-1);
  color: var(--c-text-dim);
}
.ai-session-info {
  flex: 1;
  min-width: 0;
}
.ai-session-title {
  font-size: var(--fs-2);
  color: var(--c-text);
  font-weight: var(--fw-medium);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ai-session-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--sp-1) var(--sp-2);
  margin-top: var(--sp-1);
  font-size: var(--fs-code);
  line-height: 1.6;
  color: var(--c-text-mute);
}
/* 时间与状态徽标不能被压扁：窄栏（216px 侧栏）里整枚徽标换行，不把「当前」「生成中」竖排 */
.ai-session-meta > span {
  flex: none;
  white-space: nowrap;
}
.ai-session-current-tag {
  color: var(--c-accent);
  border: 1px solid var(--c-accent);
  border-radius: var(--r-md);
  padding: 0 var(--sp-2);
  line-height: 1.5;
}
.ai-session-generating {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  color: var(--c-accent);
  border: 1px solid var(--c-accent);
  border-radius: var(--r-md);
  padding: 0 var(--sp-2);
  line-height: 1.5;
}
.ai-session-generating i {
  flex: none;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--c-accent);
  animation: ai-generating-pulse 1s ease-in-out infinite;
}
@keyframes ai-generating-pulse {
  0%, 100% { opacity: .25; }
  50% { opacity: 1; }
}
/* 待确认审批：离开对话页后仍能在会话列表看到 */
.ai-session-pending {
  color: var(--c-warn);
  border: 1px solid var(--c-warn);
  border-radius: var(--r-md);
  padding: 0 var(--sp-2);
  line-height: 1.5;
}
/* 删除按钮放右上角（绝对定位）：状态徽标多的时候不跟它们挤同一行 */
.ai-session-del {
  position: absolute;
  top: 7px;
  right: 7px;
  border: none;
  background: none;
  color: var(--c-text-dim);
  cursor: pointer;
  padding: var(--sp-1);
  border-radius: var(--r-sm);
  display: flex;
}
.ai-session-del:hover { background: var(--c-err-bg); color: var(--c-err); }
.ai-session-del svg { width: 11px; height: 11px; }
</style>
