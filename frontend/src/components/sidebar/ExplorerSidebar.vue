<script setup lang="ts">
// Explorer sidebar: uses recursive TreeNode + reactive treeStore instead of DOM manipulation
//   - 浏览器模式（dsMode='browser'）：根节点是 /，侧栏展示完整文件系统
//   - 分享模式（dsMode='share'）：根节点是 shareRootPath（分享内容的实际路径），
//     侧栏只展示分享根范围内的内容，且 onMounted 不再触发 treeStore.loadDir('/')
//     （避免在 dsMode 切换前误用浏览器模式请求暴露完整目录）
import { onMounted, onBeforeUnmount, watch, computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { activeTabPath, dsMode, shareRootPath } from '../../stores/indexStore'
import { authToken } from '../../stores/auth'
import { treeStore } from '../../composables/useTreeStore'
import { openFileContextMenu } from '../../composables/useContextMenu'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'
import { showToast } from '../../lib/common'
import * as fileApi from '../../api/files'
import TreeNode from './TreeNode.vue'
import IconButton from '../ui/IconButton.vue'

// 浏览器模式：挂载时按需加载根目录；分享模式由 useIndexApp 在 initApp 中加载。
// 注意：不能用 dsMode==='share' 判断——ExplorerSidebar 是 IndexView 的兄弟子组件，
// 挂载先于 IndexView.onMounted（Ms 里才设置 dsMode='share'），会误触发 loadDir('/')
// 导致未登录访问分享页时 /api/tree 401 全局跳登录。改用路由判断，组件 setup 时即可读。
const route = useRoute()
onMounted(async () => {
  if (route.path.startsWith('/s/')) return
  if (!treeStore.dirCache.has('/')) {
    try {
      await treeStore.loadDir('/')
    } catch { /* auth not ready yet, will be handled by useIndexApp init */ }
  }
})

// 浏览器模式：切换 tab 时高亮对应文件；分享模式由 useIndexApp 处理高亮
watch(activeTabPath, (newPath) => {
  if (dsMode.value === 'share') return
  if (newPath && newPath !== treeStore.activePath.value) {
    treeStore.expandTo(newPath).catch(() => {})
  }
})

// 侧栏根路径：分享模式用 shareRootPath（可能为空 → 暂不渲染），浏览器模式用 /
const rootPath = computed<string | null>(() => {
  if (dsMode.value === 'share') {
    return shareRootPath.value || null
  }
  return '/'
})

// 侧栏头部徽标：根目录条目数（原型 side-head 的 128 位置）
const header = injectSidebarHeader()
const rootCount = computed(() => treeStore.allChildren('/').length)
watch(rootCount, (n) => { if (header) header.badge = n ? String(n) : '' }, { immediate: true })
onBeforeUnmount(() => { if (header) header.badge = '' })

// ---- 上传（仅浏览器模式）----
// 分享模式后端无写端点；ExplorerSidebar 挂载早于 dsMode 设置（见顶部注释），
// 用 dsMode + authToken 双条件把工具栏限制在已登录的浏览器模式。
const showToolbar = computed(() => dsMode.value === 'browser' && !!authToken.value)
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

// 上传目标目录：选中目录 → 自身；选中文件 → 父目录；未选中 → 根
function uploadTargetDir(): string {
  const ap = treeStore.activePath.value
  if (!ap) return '/'
  if (treeStore.dirCache.has(ap)) return ap
  const parent = ap.replace(/\/[^/]+$/, '')
  return parent || '/'
}

function onUploadClick() {
  if (uploading.value) return
  fileInput.value?.click()
}

async function onFilesPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = '' // 清空以允许重复选择同一文件
  if (!files.length) return
  const dir = uploadTargetDir()
  uploading.value = true
  try {
    const data = await fileApi.uploadFiles(dir, files)
    const uploaded = data.uploaded || []
    const skipped = data.skipped || []
    const hidden = data.hiddenNames || []
    if (!uploaded.length && !skipped.length) {
      showToast('No file uploaded')
      return
    }
    let msg = `Uploaded ${uploaded.length} file(s) to ${dir}`
    if (skipped.length) msg += `, skipped ${skipped.length}`
    if (hidden.length) msg += `; hidden by filter: ${hidden.join(', ')}`
    showToast(msg)
    await treeStore.refreshDir(dir)
  } catch (err: any) {
    showToast('Upload failed: ' + (err.msg || err.message))
  } finally {
    uploading.value = false
  }
}

// ---- 根目录行：树本体只渲染子项，根目录无行则无法右键（移动到根/在根新建均无入口） ----
// 与普通目录行保持一致的视觉与展开/收起交互
const rootExpanded = ref(true)
const expIcon = `<svg viewBox="0 0 16 16"><path d="M5.7 13.7L4.3 12.3 8.6 8 4.3 3.7 5.7 2.3l6 6-6 6z"/></svg>`

// 与普通目录行一致：点击整行切换展开/收起；展开时选中根目录
function onRootRowClick() {
  if (rootExpanded.value) {
    rootExpanded.value = false
    return
  }
  rootExpanded.value = true
  treeStore.activePath.value = '/'
}

function onRootContextmenu(e: MouseEvent) {
  treeStore.activePath.value = '/'
  openFileContextMenu('/', '/', true, e.clientX, e.clientY)
}

// 刷新当前所在目录（选中文件则刷新其父目录）
async function onRefresh() {
  const ap = treeStore.activePath.value
  const dir = ap && treeStore.dirCache.has(ap) ? ap : (ap ? ap.replace(/\/[^/]+$/, '') || '/' : '/')
  try {
    await treeStore.refreshDir(dir)
  } catch (e: any) {
    showToast('刷新失败：' + (e?.msg || e?.message || ''))
  }
}

// ---- 收藏分区（占位）----
// 收藏数据无后端来源，写死两条假文件名（同原型 desktop-ui.html:1602-1612），
// 仅浏览器模式展示；纯展示无交互，接入真实收藏接口后替换。
const FAVORITE_FILES = ['02-functional-guide.md', 'runner.go']
const showFavorites = computed(() => dsMode.value === 'browser')
</script>

<template>
  <!-- 侧栏头部操作（上传 / 刷新）：注入 DefaultLayout 的 #sidebar-head-actions -->
  <Teleport v-if="rootPath && showToolbar" defer to="#sidebar-head-actions">
    <IconButton size="sm" :label="`上传到 ${uploadTargetDir()}`" :disabled="uploading" @click="onUploadClick">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 16V4M7 9l5-5 5 5"/><path d="M4 20h16"/>
      </svg>
    </IconButton>
    <IconButton size="sm" label="刷新" @click="onRefresh">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 4v5h-5"/>
      </svg>
    </IconButton>
    <input ref="fileInput" type="file" multiple hidden @change="onFilesPicked" />
  </Teleport>
  <template v-if="rootPath && showToolbar">
    <!-- 根目录行：提供右键入口（移动到根 / 在根目录新建文件夹） -->
    <div
      class="tree-row explorer-root"
      :class="{ active: treeStore.activePath.value === '/' }"
      @click="onRootRowClick"
      @contextmenu.prevent="onRootContextmenu"
    >
      <span class="tw" :class="{ open: rootExpanded }" v-html="expIcon"></span>
      <span class="ftype ft-dir">
        <svg class="ft-folder" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>
      </span>
      <span class="nm" title="/">/</span>
      <span v-if="treeStore.activePath.value === '/'" class="dot-live"></span>
    </div>
  </template>
  <TreeNode v-if="rootPath && rootExpanded" :path="rootPath" :depth="0" />
  <!-- 收藏分区（占位假数据，仅浏览器模式） -->
  <template v-if="rootPath && showFavorites">
    <div class="side-label exp-fav-label"><span>收藏</span><span>管理</span></div>
    <div v-for="f in FAVORITE_FILES" :key="f" class="tree-row exp-fav-row">
      <span class="tw"></span>
      <span class="ftype ft-dir">★</span>
      <span class="nm">{{ f }}</span>
    </div>
  </template>
</template>

<style scoped>
/* 侧栏 body 是纵向 flex 滚动容器，直系行项禁止被压缩（否则目录多时行高/边距会被挤小） */
.exp-fav-label { padding-top: var(--sp-4); flex-shrink: 0; }
.exp-fav-row { cursor: default; flex-shrink: 0; }
.exp-fav-row .ftype { color: var(--c-accent-warm); }
</style>
