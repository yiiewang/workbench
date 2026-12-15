<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { activeTabPath as storeActiveTabPath, storeGetTab, locateRequest, dsMode } from '../../stores/indexStore'
import { getTasksByFile, getOpenTasks, getTaskRevision, updateTask, type Task } from '../../api/tasks'
import { showToast, formatSize } from '../../lib/common'
import FileViewer from './FileViewer.vue'
import TaskPickerModal from '../modal/TaskPickerModal.vue'

const tabInfo = computed(() => {
  const path = storeActiveTabPath.value
  if (!path) return null
  return storeGetTab(path) || null
})

// 面包屑：按路径分段（原型 breadcrumb 的 workbench / a / b 结构）
const crumbs = computed(() => (storeActiveTabPath.value || '').split('/').filter(Boolean))

const LANG_LABEL: Record<string, string> = {
  go: 'Go', md: 'Markdown', markdown: 'Markdown', ts: 'TypeScript', tsx: 'TypeScript',
  js: 'JavaScript', jsx: 'JavaScript', json: 'JSON', yml: 'YAML', yaml: 'YAML',
  py: 'Python', sh: 'Shell', bash: 'Shell', css: 'CSS', html: 'HTML', htm: 'HTML',
  xml: 'XML', sql: 'SQL', toml: 'TOML', txt: 'Text',
}
const langLabel = computed(() => {
  const ext = tabInfo.value?.ext || ''
  return LANG_LABEL[ext] || (ext ? ext.toUpperCase() : 'Text')
})
const sizeText = computed(() => formatSize(metaBytes.value || tabInfo.value?.size || 0))

// 状态栏行数/字节：由 FileViewer 上报（媒体/二进制为 0，回落到 tab 记录的体积）
const metaLines = ref(0)
const metaBytes = ref(0)
watch(storeActiveTabPath, () => { metaLines.value = 0; metaBytes.value = 0 })

// 行定位（RAG 引用跳转）：定位请求命中当前 tab 时下发给 FileViewer → CodePreview
const activeLocate = computed(() => {
  const lr = locateRequest.value
  return lr && lr.path === storeActiveTabPath.value ? lr : null
})

// ============================================================
// 关联任务（todo ↔ file 联动）：当前文件被哪些任务引用
// ============================================================

const router = useRouter()
const relatedTasks = ref<Task[]>([])
const relatedLoading = ref(false)
// 状态栏上的悬框：悬停展开、移开关闭；关闭留 140ms 缓冲，
// 否则鼠标穿过「触发器 → 浮层」之间的空隙时浮层先消失，点不到里面的按钮
const relatedHover = ref(false)
let relatedCloseTimer = 0

function openRelated() {
  clearTimeout(relatedCloseTimer)
  relatedHover.value = true
}

function closeRelated() {
  clearTimeout(relatedCloseTimer)
  relatedCloseTimer = window.setTimeout(() => { relatedHover.value = false }, 140)
}

watch(storeActiveTabPath, async (path) => {
  relatedTasks.value = []
  clearTimeout(relatedCloseTimer)
  relatedHover.value = false
  // 只读分享页没有任务上下文，也不该带鉴权请求（会 401 触发全局跳登录）
  if (!path || dsMode.value === 'share') return
  relatedLoading.value = true
  try {
    const data = await getTasksByFile(path)
    relatedTasks.value = (data?.tasks || []) as Task[]
  } catch {
    relatedTasks.value = [] // 静默失败：面板只是辅助信息
  } finally {
    relatedLoading.value = false
  }
}, { immediate: true })

const statusLabel: Record<string, string> = { todo: '待办', progress: '进行中', done: '已完成' }

// 点击关联任务 → 跳转 todo 看板（TodoView 读 ?task= 自动打开编辑弹窗，关闭后回跳）
function gotoTask(task: Task) {
  router.push({ path: '/todo', query: { task: String(task.id) } })
}

// ============================================================
// 挂到任务：把当前文件加入已有任务的关联（反向建立关联）
// ============================================================

const showTaskPicker = ref(false)

async function refreshRelated() {
  const path = storeActiveTabPath.value
  if (!path || dsMode.value === 'share') return
  try {
    const data = await getTasksByFile(path)
    relatedTasks.value = (data?.tasks || []) as Task[]
  } catch { /* 静默 */ }
}

// TaskPickerModal 确认后的落地：把当前文件追加到所选任务的 files（逐条 PATCH，乐观锁）
async function onPicked(taskIds: string[]) {
  const path = storeActiveTabPath.value
  if (!path || !taskIds.length) return
  const { tasks: openList } = await getOpenTasks()
  const targets = (openList || []).filter(t => taskIds.includes(String(t.id)))
  let ok = 0
  let revision = 0
  try {
    revision = (await getTaskRevision()).revision
  } catch { /* 拿不到版本号则放弃 */ }
  if (!revision) { showToast('关联失败，请重试'); return }
  for (const t of targets) {
    if ((t.files || []).includes(path)) { ok++; continue }
    try {
      const data: any = await updateTask({ ...t, files: [...(t.files || []), path] }, revision)
      if (typeof data?.revision === 'number') revision = data.revision
      ok++
    } catch (e) {
      console.error('[related] link task failed', e)
    }
  }
  showToast(ok ? `已关联到 ${ok} 个任务` : '关联失败，请重试')
  refreshRelated()
}

// markdown 内本地文件链接拦截 → hash 路由跳转
function onEditorClick(e: MouseEvent) {
  const a = (e.target as HTMLElement).closest('a')
  if (!a) return
  // 下载链接（二进制/压缩包卡片）不是 markdown 内链，不能被下面的跳转逻辑 preventDefault 掉
  if (a.hasAttribute('download')) return
  const href = a.getAttribute('href')
  if (!href) return
  if (/^(https?:|mailto:|tel:|#|blob:|data:)/i.test(href)) return

  e.preventDefault()
  const [linkPath, linkAnchor] = href.split('#')
  const baseDir = storeActiveTabPath.value
    ? storeActiveTabPath.value.replace(/\/[^/]+$/, '')
    : ''
  let resolved = linkPath
  if (!linkPath.startsWith('/')) {
    const parts = (baseDir + '/' + linkPath).split('/')
    const stack: string[] = []
    for (const p of parts) {
      if (p === '' || p === '.') continue
      if (p === '..') stack.pop()
      else stack.push(p)
    }
    resolved = '/' + stack.join('/')
  }
  window.location.hash = '#' + resolved + (linkAnchor ? '#' + linkAnchor : '')
}
</script>

<template>
  <div class="editor-area" id="editorArea" @click="onEditorClick">
    <!-- 面包屑：路径分段 + 文件类型（原型 04 / 05 的 editor 顶栏） -->
    <div v-if="tabInfo" class="breadcrumb">
      <span class="crumb-root">workbench</span>
      <template v-for="(c, i) in crumbs" :key="c + i">
        <span class="crumb-sep">/</span>
        <span :class="{ 'crumb-cur': i === crumbs.length - 1 }">{{ c }}</span>
      </template>
      <span class="spacer"></span>
      <!-- 预览操作按钮挂载点：文件预览组件把 Copy / Wrap / 树视图等 Teleport 到这里 -->
      <span id="editor-actions" class="crumb-actions"></span>
      <span class="crumb-pill">{{ langLabel }}</span>
    </div>

    <FileViewer
      v-if="tabInfo"
      :path="storeActiveTabPath"
      :name="tabInfo.name"
      :ext="tabInfo.ext"
      :size="tabInfo.size"
      :locate="activeLocate"
      :related-count="dsMode === 'share' ? undefined : relatedTasks.length"
      @meta="metaLines = $event.lines; metaBytes = $event.bytes"
    />
    <div v-else class="editor-empty">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6z"/><path d="M14 2v6h6"/><path d="M16 13H8"/><path d="M16 17H8"/><path d="M10 9H8"/></svg>
      <span>Select a file from the Explorer to preview</span>
    </div>

    <!-- 状态栏（原型 statusbar）：预览来源 + 编码 / 体积 -->
    <div v-if="tabInfo" class="statusbar">
      <span>{{ dsMode === 'share' ? '只读访问' : '⎇ root' }}</span>
      <span>{{ langLabel }}</span>
      <span v-if="metaLines">{{ metaLines }} lines</span>
      <span>UTF-8</span>
      <span class="spacer"></span>
      <!-- 关联任务：从原来的整条横栏收进状态栏，悬停/点击展开浮层 -->
      <div
        v-if="dsMode !== 'share'"
        class="sb-related"
        :class="{ on: relatedTasks.length }"
        @mouseenter="openRelated"
        @mouseleave="closeRelated"
      >
        <span class="sb-dot"></span>
        关联任务 {{ relatedLoading ? '…' : relatedTasks.length }}
        <div v-if="relatedHover" class="sb-pop" @click.stop @mouseenter="openRelated" @mouseleave="closeRelated">
          <div class="sb-pop-head">
            <span class="sb-pop-title">关联任务 {{ relatedTasks.length }}</span>
            <button type="button" class="rt-extract-btn" @click.stop="showTaskPicker = true">＋ 挂到任务</button>
          </div>
          <div class="sb-pop-list">
            <div
              v-for="t in relatedTasks"
              :key="t.id"
              class="related-task-item"
              :class="t.status"
              :title="t.title"
              @click="gotoTask(t)"
            >
              <span class="rt-status">{{ statusLabel[t.status] || t.status }}</span>
              <span class="rt-title">{{ t.title }}</span>
              <span v-if="t.due" class="rt-due">{{ t.due }}</span>
            </div>
            <div v-if="!relatedLoading && !relatedTasks.length" class="rt-empty">
              暂无关联任务，点「挂到任务」建立关联
            </div>
          </div>
        </div>
      </div>
      <span class="sb-live"><i></i>只读预览</span>
      <span>{{ sizeText }}</span>
    </div>

    <!-- 挂到任务选择器（反向建立关联） -->
    <TaskPickerModal
      v-if="showTaskPicker"
      :file-path="storeActiveTabPath"
      :linked-ids="relatedTasks.map(t => String(t.id))"
      @confirm="onPicked"
      @close="showTaskPicker = false"
    />
  </div>
</template>

<style scoped>
/* 关联任务：状态栏项 + 悬框（todo ↔ file 联动） */
.sb-related {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: var(--sp-2);
  padding: 0 var(--sp-2);
  margin: 0 calc(var(--sp-1) * -1);
  border-radius: var(--r-sm);
  cursor: default;
  white-space: nowrap;
}
.sb-related:hover { background: var(--c-bg-hover); }
.sb-dot {
  width: 5px; height: 5px; border-radius: 50%;
  background: var(--c-text-mute); flex: none;
}
.sb-related.on .sb-dot { background: var(--c-accent); }
.sb-pop {
  position: absolute;
  right: 0;
  bottom: calc(100% + 8px);
  z-index: var(--z-local-40);
  width: 320px;
  padding: var(--sp-2);
  border-radius: var(--r-lg);
  border: 1px solid var(--c-border);
  background: var(--c-bg-panel);
  box-shadow: var(--sh-modal);
  cursor: default;
  white-space: normal;
}
/* 覆盖浮层与状态栏之间的 8px 空隙，避免鼠标经过时触发 mouseleave */
.sb-pop::before { content: ''; position: absolute; left: 0; right: 0; bottom: -8px; height: 8px; }
.sb-pop-head {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-1) var(--sp-1) var(--sp-2);
}
.sb-pop-title { flex: 1; font-size: var(--fs-1); font-weight: var(--fw-semibold); color: var(--c-text); }
.sb-pop-list { display: flex; flex-direction: column; gap: var(--sp-1); max-height: 260px; overflow: auto; }
.related-task-item {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
  cursor: pointer;
  background: var(--c-bg-screen);
  border: 1px solid var(--c-border);
  transition: border-color .15s;
}
.related-task-item:hover { border-color: var(--c-accent); }
.rt-status {
  flex-shrink: 0;
  font-size: var(--fs-code);
  border-radius: var(--r-sm);
  padding: var(--sp-1) var(--sp-1);
  background: var(--skin-code-bg);
  color: var(--c-text-dim);
}
.related-task-item.progress .rt-status { color: var(--c-warn); background: var(--c-warn-bg); }
.related-task-item.done .rt-status { color: var(--c-ok); background: var(--c-ok-bg); }
.rt-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--c-text);
}
.rt-due { flex-shrink: 0; font-size: var(--fs-code); color: var(--c-text-dim); }
.rt-empty { padding: var(--sp-2) var(--sp-2); font-size: var(--fs-1); color: var(--c-text-mute); }

/* AI 提炼任务按钮 */
.rt-extract-btn {
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: var(--c-bg-screen);
  color: var(--c-accent);
  font-size: var(--fs-code);
  font-weight: var(--fw-medium);
  text-transform: none;
  letter-spacing: 0;
  padding: var(--sp-1) var(--sp-2);
  cursor: pointer;
  transition: border-color .15s;
}
.rt-extract-btn:hover { border-color: var(--c-accent); }
.rt-extract-btn:disabled { opacity: .6; cursor: default; }
</style>
