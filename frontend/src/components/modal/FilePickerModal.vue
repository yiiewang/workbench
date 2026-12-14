<script setup lang="ts">
// 通用文件选择器弹窗：懒加载目录树（同 ExplorerSidebar 的 /api/tree 接口逻辑，
// 但状态自管理——不触碰全局 treeStore，避免与文件浏览器侧栏互相污染）。
// 支持多选文件、上传到当前目录（上传成功后自动选中），供任务关联文件等场景复用。
import { computed, reactive, ref, onMounted } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import { getTree, uploadFiles } from '../../api/files'
import { showToast, errMsg } from '../../lib/common'

interface PickerItem {
  name: string
  isDir: boolean
  size?: number
}

const props = withDefaults(defineProps<{
  title?: string
  /** 多选（默认）；单选时点击文件即替换选中 */
  multiple?: boolean
  /** 初始选中路径 */
  initialSelected?: string[]
}>(), {
  title: '选择文件',
  multiple: true,
  initialSelected: () => [],
})

const emit = defineEmits<{ close: []; confirm: [paths: string[]] }>()

// ---- 树状态（懒加载） ----
const children = reactive(new Map<string, PickerItem[]>())
const expanded = reactive(new Set<string>(['/']))
const loading = reactive(new Set<string>())
// 当前目录（上传目标）：最近展开的目录，初始根
const currentDir = ref('/')

const selected = reactive(new Set<string>(props.initialSelected))

async function loadDir(path: string): Promise<void> {
  if (children.has(path) || loading.has(path)) return
  loading.add(path)
  try {
    const data = await getTree(path)
    children.set(path, [...(data.dirs || []), ...(data.files || [])] as PickerItem[])
  } catch (e) {
    showToast('目录加载失败')
    children.set(path, []) // 失败置空防止重入死循环
  } finally {
    loading.delete(path)
  }
}

onMounted(() => { loadDir('/') })

function childPath(dir: string, name: string): string {
  return dir === '/' ? '/' + name : dir + '/' + name
}

async function onRowClick(item: PickerItem, path: string) {
  if (item.isDir) {
    if (expanded.has(path)) {
      expanded.delete(path)
    } else {
      await loadDir(path)
      expanded.add(path)
      currentDir.value = path
    }
    return
  }
  // 文件：多选 toggle / 单选替换
  if (props.multiple) {
    if (selected.has(path)) selected.delete(path)
    else selected.add(path)
  } else {
    selected.clear()
    selected.add(path)
  }
}

// ---- 扁平渲染行（DFS 展开，免递归组件） ----
interface Row {
  item: PickerItem
  path: string
  depth: number
}

const rows = computed<Row[]>(() => {
  const out: Row[] = []
  const walk = (dir: string, depth: number) => {
    const items = children.get(dir)
    if (!items) return
    for (const it of items) {
      const p = childPath(dir, it.name)
      out.push({ item: it, path: p, depth })
      if (it.isDir && expanded.has(p)) walk(p, depth + 1)
    }
  }
  walk('/', 0)
  return out
})

const selectedList = computed(() => [...selected])

// ---- 上传到当前目录 ----
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

function triggerUpload() {
  fileInput.value?.click()
}

async function onFilesChosen(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = '' // 允许重复选择同一文件
  if (!files.length) return
  uploading.value = true
  try {
    const data: any = await uploadFiles(currentDir.value, files)
    const uploaded: string[] = (data?.uploaded || []).map((u: any) => u.name)
    // 刷新当前目录并自动选中新上传的文件
    children.delete(currentDir.value)
    await loadDir(currentDir.value)
    for (const name of uploaded) {
      selected.add(childPath(currentDir.value, name))
    }
    const skipped = (data?.skipped || []).length
    showToast(uploaded.length
      ? `已上传 ${uploaded.length} 个文件${skipped ? `，跳过 ${skipped} 个` : ''}`
      : '上传失败或全部跳过')
  } catch (err: any) {
    showToast('上传失败：' + (errMsg(err, '')))
  } finally {
    uploading.value = false
  }
}

function confirm() {
  if (!selected.size) {
    showToast('请先选择文件')
    return
  }
  emit('confirm', [...selected])
}

// 简版图标（不依赖 ExplorerSidebar 的图标集）
const FOLDER_ICON = '<svg viewBox="0 0 16 16" width="14" height="14"><path d="M1.5 3h4l1 1h7v9h-12V3z" fill="currentColor"/></svg>'
const FILE_ICON = '<svg viewBox="0 0 16 16" width="14" height="14"><path d="M3 1h6l5 5v9H3V1z" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M9 1v5h5" fill="none" stroke="currentColor" stroke-width="1.2"/></svg>'
</script>

<template>
  <ModalShell sheet width="480px" @close="emit('close')">
    <div class="fp-sheet">
      <div class="fp-handle"></div>
      <div class="fp-head">
        <div class="fp-title">{{ title }}</div>
        <button class="fp-close" title="关闭" @click="emit('close')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </button>
      </div>

      <div class="fp-body">
        <!-- 当前目录（上传目标）+ 上传入口 -->
        <div class="fp-toolbar">
          <span class="fp-cwd" :title="currentDir">
            <span class="fp-cwd-label">当前目录</span>
            <span class="fp-cwd-path">{{ currentDir }}</span>
          </span>
          <button class="fp-upload" :disabled="uploading" @click="triggerUpload">
            <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 11V2.5M4.8 5.7 8 2.5l3.2 3.2M2.5 10.5v2.2h11v-2.2"/>
            </svg>
            {{ uploading ? '上传中…' : '上传到当前目录' }}
          </button>
          <input
            ref="fileInput"
            type="file"
            multiple
            style="display: none"
            @change="onFilesChosen"
          >
        </div>

        <!-- 目录树（懒加载，扁平渲染） -->
        <div class="fp-list">
          <div v-if="!rows.length" class="fp-empty">加载中…</div>
          <div
            v-for="row in rows"
            :key="row.path"
            class="fp-row"
            :class="{ dir: row.item.isDir, selected: !row.item.isDir && selected.has(row.path) }"
            :style="{ paddingLeft: 10 + row.depth * 16 + 'px' }"
            :title="row.path"
            @click="onRowClick(row.item, row.path)"
          >
            <span class="fp-icon" v-html="row.item.isDir ? FOLDER_ICON : FILE_ICON"></span>
            <span class="fp-name">{{ row.item.name }}</span>
            <span
              v-if="!row.item.isDir"
              class="fp-tick"
              :class="{ on: selected.has(row.path) }"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12.5l5 5L20 6.5"/></svg>
            </span>
          </div>
        </div>

        <div class="fp-foot">
          <span class="fp-count">已选 {{ selectedList.length }} 个</span>
          <button class="fp-btn" @click="emit('close')">取消</button>
          <button class="fp-btn primary" :disabled="!selectedList.length" @click="confirm">确定</button>
        </div>
      </div>
    </div>
  </ModalShell>
</template>

<style scoped>
/* 与任务详情抽屉同一套形态：把手 + 标题行 + 分区卡片 + 底部按钮 */
.fp-sheet { display: flex; flex-direction: column; min-height: 0; }
.fp-handle {
  width: 38px;
  height: 4px;
  border-radius: 2px;
  background: rgba(22, 25, 34, .18);
  margin: 10px auto 2px;
  flex-shrink: 0;
}
.fp-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px 16px 12px;
  border-bottom: 1px solid rgba(22, 25, 34, .06);
  flex-shrink: 0;
}
.fp-title {
  flex: 1;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.45;
  color: var(--text);
}
.fp-close {
  width: 30px;
  height: 30px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 10px;
  background: none;
  color: var(--text-dim);
  cursor: pointer;
}
.fp-close:hover { background: rgba(22, 25, 34, .06); }
.fp-close svg { width: 15px; height: 15px; }

.fp-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px 24px;
  min-height: 0;
}
.fp-toolbar { display: flex; align-items: center; gap: 8px; }
.fp-cwd {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-size: 10.5px;
  color: var(--text-muted);
}
.fp-cwd-path {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--mono, monospace);
  font-size: 11px;
  color: var(--text-dim);
}
.fp-upload {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
  height: 26px;
  padding: 0 10px;
  border: 1px solid rgba(92, 117, 151, .30);
  border-radius: 13px;
  background: rgba(92, 117, 151, .09);
  color: var(--dw-accent-text);
  font-size: 10.5px;
  cursor: pointer;
}
.fp-upload svg { width: 12px; height: 12px; flex-shrink: 0; }
.fp-upload:disabled { opacity: .55; cursor: default; }

.fp-list {
  border: 1px solid rgba(22, 25, 34, .06);
  border-radius: 14px;
  background: var(--glass, #fff);
  padding: 4px;
  max-height: 320px;
  overflow-y: auto;
}
.fp-empty { padding: 20px; text-align: center; font-size: 12px; color: var(--text-muted); }
.fp-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border-radius: 10px;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
}
.fp-row:hover { background: rgba(22, 25, 34, .04); }
.fp-row.dir .fp-name { font-weight: 500; }
.fp-row.selected { background: rgba(92, 117, 151, .10); }
.fp-icon { display: flex; flex-shrink: 0; color: rgba(79, 103, 133, .75); }
.fp-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.fp-tick {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(22, 25, 34, .18);
  border-radius: 50%;
  color: transparent;
}
.fp-tick.on { border-color: #4f6785; background: #4f6785; color: #fff; }
.fp-tick svg { width: 10px; height: 10px; }

.fp-foot { display: flex; align-items: center; gap: 8px; }
.fp-count { margin-right: auto; font-size: 10.5px; color: var(--text-muted); }
.fp-btn {
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--glass, #fff);
  color: var(--text);
  font-size: 12.5px;
  padding: 9px 18px;
  cursor: pointer;
}
.fp-btn.primary { border-color: #1b1f28; background: #1b1f28; color: #fff; }
.fp-btn:disabled { opacity: .45; cursor: default; }

/* PC：沿用普通弹窗的标题行（无把手），内容靠弹窗自身内边距留白 */
@media (min-width: 901px) {
  .fp-handle { display: none; }
  .fp-head { padding: 0 0 12px; }
  .fp-body { padding: 16px 0 0; }
}

/* 移动端：抽屉内触屏热区加大，树占剩余高度 */
@media (max-width: 900px) {
  .fp-row { padding: 11px 10px; font-size: 13.5px; }
  .fp-list { max-height: calc(100dvh - 330px); }
}
</style>
