<script setup lang="ts">
// 全局 ⌘K 快速搜索（对齐原型 02 home-top 搜索框的全局搜索入口）：
// 分四组检索——导航 / 文件（根目录）/ 任务 / AI 会话。
// 文件与任务数据由 HomeView 传入（首页已加载），会话打开时现拉一次。
// Enter 执行选中项，↑↓ 切换，Esc 关闭。
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import { canManageUsers, hasFeature } from '../../stores/auth'
import { listAISessions } from '../../api/ai'
import type { Task } from '../../api/tasks'
import { formatSize } from '../../lib/common'

const props = defineProps<{
  tasks: Task[]
  rootFiles: { name: string; size: number }[]
}>()
const emit = defineEmits<{ close: [] }>()

const router = useRouter()
const query = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

// 会话（打开时拉一次，失败降级为空）
const sessions = ref<{ id: number; title: string; updatedAt: string }[]>([])
onMounted(async () => {
  try {
    const data = await listAISessions()
    sessions.value = (data?.sessions || []).map(s => ({ id: s.id, title: s.title, updatedAt: s.updatedAt }))
  } catch { /* 会话拉取失败不影响其余搜索 */ }
  await nextTick()
  inputEl.value?.focus()
})

// ---------- 结果条目 ----------
interface QuickItem {
  key: string
  kind: 'nav' | 'file' | 'task' | 'session'
  title: string
  sub: string
  run: () => void
}

function openFile(name: string) {
  router.push({ path: '/file', hash: '#/' + encodeURIComponent(name) })
  emit('close')
}

function go(path: string) {
  router.push(path)
  emit('close')
}

const navItems = computed<QuickItem[]>(() => {
  const list: QuickItem[] = [{ key: 'nav-file', kind: 'nav', title: '文件浏览器', sub: '/file', run: () => go('/file') }]
  if (hasFeature('todo')) {
    list.push({ key: 'nav-todo', kind: 'nav', title: 'Todo 看板', sub: '/todo', run: () => go('/todo') })
    list.push({ key: 'nav-jobs', kind: 'nav', title: 'AI 定时任务', sub: '/jobs', run: () => go('/jobs') })
  }
  if (canManageUsers.value) {
    list.push({ key: 'nav-admin', kind: 'nav', title: '用户管理', sub: '/admin', run: () => go('/admin') })
  }
  return list
})

const fileItems = computed<QuickItem[]>(() =>
  props.rootFiles.map(f => ({
    key: 'file-' + f.name,
    kind: 'file' as const,
    title: f.name,
    sub: formatSize(f.size),
    run: () => openFile(f.name),
  })),
)

const taskItems = computed<QuickItem[]>(() =>
  props.tasks.map(t => ({
    key: 'task-' + t.id,
    kind: 'task' as const,
    title: t.title,
    sub: (t.status === 'done' ? '已完成' : t.status === 'progress' ? '进行中' : '待办') + (t.due ? ' · ' + t.due : ''),
    run: () => go('/todo'),
  })),
)

const sessionItems = computed<QuickItem[]>(() =>
  sessions.value.map(s => ({
    key: 'session-' + s.id,
    kind: 'session' as const,
    title: s.title,
    sub: s.updatedAt,
    run: () => {
      window.dispatchEvent(new CustomEvent('workbench:ai-open-session', { detail: { id: s.id } }))
      emit('close')
    },
  })),
)

const q = computed(() => query.value.trim().toLowerCase())

const groups = computed(() => {
  const match = (it: QuickItem) => !q.value || it.title.toLowerCase().includes(q.value)
  const g = [
    { label: '导航', items: navItems.value.filter(match) },
    { label: '文件', items: fileItems.value.filter(match).slice(0, 6) },
    { label: '任务', items: taskItems.value.filter(match).slice(0, 6) },
    { label: '会话', items: sessionItems.value.filter(match).slice(0, 6) },
  ]
  return g.filter(x => x.items.length)
})

const flatItems = computed(() => groups.value.flatMap(g => g.items))

const KIND_LABEL: Record<QuickItem['kind'], string> = {
  nav: '页面', file: '文件', task: '任务', session: '会话',
}

// 键盘选择：flatIndex 跨组连续
const active = ref(0)
watch(q, () => { active.value = 0 })
watch(flatItems, (list) => { if (active.value >= list.length) active.value = Math.max(0, list.length - 1) })

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    emit('close')
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (flatItems.value.length) active.value = (active.value + 1) % flatItems.value.length
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (flatItems.value.length) active.value = (active.value - 1 + flatItems.value.length) % flatItems.value.length
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    flatItems.value[active.value]?.run()
  }
}
</script>

<template>
  <div class="qs-mask" @click.self="emit('close')">
    <div class="qs-panel" @keydown="onKeydown">
      <div class="qs-input-row">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/></svg>
        <input
          ref="inputEl"
          v-model="query"
          class="qs-input"
          placeholder="搜索文件、任务、会话…"
          spellcheck="false"
        />
        <kbd>esc</kbd>
      </div>
      <div class="qs-body">
        <template v-if="flatItems.length">
          <div v-for="g in groups" :key="g.label" class="qs-group">
            <div class="qs-group-label">{{ g.label }}</div>
            <button
              v-for="it in g.items"
              :key="it.key"
              class="qs-item"
              :class="{ active: flatItems[active]?.key === it.key }"
              type="button"
              @mousemove="active = flatItems.findIndex(x => x.key === it.key)"
              @click="it.run()"
            >
              <span class="qs-kind" :class="it.kind">{{ KIND_LABEL[it.kind] }}</span>
              <span class="qs-title">{{ it.title }}</span>
              <span class="qs-sub">{{ it.sub }}</span>
            </button>
          </div>
        </template>
        <div v-else class="qs-empty">没有匹配「{{ query }}」的结果</div>
      </div>
      <div class="qs-foot">↑↓ 切换 · Enter 打开</div>
    </div>
  </div>
</template>

<style scoped>
.qs-mask {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  background: var(--c-overlay);
  -webkit-backdrop-filter: blur(4px);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 12vh;
}
.qs-panel {
  width: 560px;
  max-width: 92vw;
  max-height: 70vh;
  display: flex;
  flex-direction: column;
  background: var(--c-bg-panel);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  box-shadow: var(--sh-panel);
  overflow: hidden;
}
.qs-input-row {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-3) var(--sp-3);
  border-bottom: 1px solid var(--c-border);
  color: var(--c-text-dim);
}
.qs-input-row svg { width: 15px; height: 15px; flex-shrink: 0; }
.qs-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  font-size: var(--fs-3);
  color: var(--c-text);
}
.qs-input::placeholder { color: var(--c-text-mute); }
.qs-input-row kbd {
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  padding: var(--sp-1) var(--sp-1);
}
.qs-body { flex: 1; overflow: auto; padding: var(--sp-2) var(--sp-2) var(--sp-2); }
.qs-group-label {
  font-size: var(--fs-code);
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--c-text-mute);
  padding: var(--sp-2) var(--sp-2) var(--sp-1);
}
.qs-item {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  width: 100%;
  border: none;
  background: transparent;
  text-align: left;
  padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-sm);
  cursor: pointer;
  min-width: 0;
}
.qs-item.active { background: var(--skin-code-bg); }
.qs-kind {
  flex-shrink: 0;
  font-size: var(--fs-code);
  padding: var(--sp-1) var(--sp-1);
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  color: var(--c-text-dim);
}
.qs-kind.file {
  color: var(--c-code-text);
  border-color: color-mix(in srgb, var(--c-accent-alt) 35%, transparent);
}
.qs-kind.task {
  color: var(--c-accent-text);
  border-color: color-mix(in srgb, var(--c-accent) 35%, transparent);
}
.qs-kind.session {
  color: var(--c-err);
  border-color: color-mix(in srgb, var(--c-err) 35%, transparent);
}
.qs-title {
  flex: 1;
  min-width: 0;
  font-size: var(--fs-2);
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qs-sub {
  flex-shrink: 0;
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.qs-empty { padding: var(--sp-6) 0; text-align: center; font-size: var(--fs-2); color: var(--c-text-mute); }
.qs-foot {
  padding: var(--sp-2) var(--sp-3);
  border-top: 1px solid var(--c-border);
  font-size: var(--fs-code);
  color: var(--c-text-mute);
}
</style>
