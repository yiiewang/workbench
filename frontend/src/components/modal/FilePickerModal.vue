<script setup lang="ts">
// 通用文件选择器弹窗：懒加载目录树（同 ExplorerSidebar 的 /api/tree 接口逻辑，
// 但状态自管理——不触碰全局 treeStore，避免与文件浏览器侧栏互相污染）。
// 支持多选文件、上传到当前目录（上传成功后自动选中），供任务关联文件等场景复用。
import { computed, reactive, ref, onMounted } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import IconButton from '../ui/IconButton.vue'
import Button from '../ui/Button.vue'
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
        <IconButton label="关闭" @click="emit('close')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>
        </IconButton>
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
          <Button variant="secondary" @click="emit('close')">取消</Button>
          <Button variant="primary" :disabled="!selectedList.length" @click="confirm">确定</Button>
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
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--c-text) 18%, transparent);
  margin: var(--sp-2) auto var(--sp-1);
  flex-shrink: 0;
}
.fp-head {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-4) var(--sp-3);
  border-bottom: 1px solid var(--c-border-soft);
  flex-shrink: 0;
}
.fp-title {
  flex: 1;
  font-size: var(--fs-4);
  font-weight: var(--fw-bold);
  line-height: 1.45;
  color: var(--c-text);
}

.fp-body {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
  padding: var(--sp-3) var(--sp-4) var(--sp-6);
  min-height: 0;
}
.fp-toolbar { display: flex; align-items: center; gap: var(--sp-2); }
.fp-cwd {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: var(--sp-2);
  font-size: var(--fs-code);
  color: var(--c-text-mute);
}
.fp-cwd-path {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--font-mono);
  font-size: var(--fs-1);
  color: var(--c-text-dim);
}
.fp-upload {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  flex-shrink: 0;
  height: 26px;
  padding: 0 var(--sp-2);
  border: 1px solid color-mix(in srgb, var(--c-accent) 30%, transparent);
  border-radius: var(--r-pill);
  background: color-mix(in srgb, var(--c-accent) 9%, transparent);
  color: var(--c-accent-text);
  font-size: var(--fs-code);
  cursor: pointer;
}
.fp-upload svg { width: 12px; height: 12px; flex-shrink: 0; }
.fp-upload:disabled { opacity: .55; cursor: default; }

.fp-list {
  border: 1px solid var(--c-border-soft);
  border-radius: var(--r-xl);
  background: var(--c-bg-panel);
  padding: var(--sp-1);
  max-height: 320px;
  overflow-y: auto;
}
.fp-empty { padding: var(--sp-5); text-align: center; font-size: var(--fs-2); color: var(--c-text-mute); }
.fp-row {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-lg);
  font-size: var(--fs-3);
  color: var(--c-text);
  cursor: pointer;
}
.fp-row:hover { background: color-mix(in srgb, var(--c-text) 4%, transparent); }
.fp-row.dir .fp-name { font-weight: var(--fw-medium); }
.fp-row.selected { background: var(--c-accent-bg); }
.fp-icon { display: flex; flex-shrink: 0; color: var(--c-text-mute); }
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
  border: 1px solid color-mix(in srgb, var(--c-text) 18%, transparent);
  border-radius: 50%;
  color: transparent;
}
.fp-tick.on {
  border-color: var(--c-accent);
  background: var(--c-accent);
  color: var(--c-text-on-accent);
}
.fp-tick svg { width: 10px; height: 10px; }

.fp-foot { display: flex; align-items: center; gap: var(--sp-2); }
.fp-count { margin-right: auto; font-size: var(--fs-code); color: var(--c-text-mute); }

/* PC：沿用普通弹窗的标题行（无把手），内容靠弹窗自身内边距留白 */
@media (min-width: 901px) {
  .fp-handle { display: none; }
  .fp-head { padding: 0 0 var(--sp-3); }
  .fp-body { padding: var(--sp-4) 0 0; }
}

/* 移动端：抽屉内触屏热区加大，树占剩余高度 */
@media (max-width: 900px) {
  .fp-row { padding: var(--sp-3) var(--sp-2); font-size: var(--fs-3); }
  .fp-list { max-height: calc(100dvh - 330px); }
}
</style>
