<script setup lang="ts">
import IconButton from '../../components/ui/IconButton.vue'
// 移动端文件浏览：面包屑 + 目录/文件分组卡片（下钻导航，无管理操作）。
// 目录点击进入下级，文件点击跳预览页；路径由 query 驱动（可回退）。
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getTree } from '../../api/files'
import { formatSize, errMsg } from '../../lib/common'
import { fileTile } from './fileTile'

interface TreeItem { name: string; isDir: boolean; size?: number }

const route = useRoute()
const router = useRouter()

// 规范化当前目录路径（/ 开头）
const curPath = computed(() => {
  const p = String(route.query.path || '/')
  return '/' + p.replace(/^\/+/, '')
})

const dirs = ref<TreeItem[]>([])
const files = ref<TreeItem[]>([])
const loading = ref(true)
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  dirs.value = []
  files.value = []
  try {
    const data = await getTree(curPath.value)
    dirs.value = (data.dirs || []) as TreeItem[]
    files.value = (data.files || []) as TreeItem[]
  } catch (e: any) {
    loadError.value = errMsg(e, '加载失败')
  } finally {
    loading.value = false
  }
}

watch(curPath, load, { immediate: true })

// 面包屑：根 → 逐级目录
const crumbs = computed(() => {
  const parts = curPath.value.split('/').filter(Boolean)
  return parts.map((name, i) => ({ name, path: '/' + parts.slice(0, i + 1).join('/') }))
})

// 父目录（根目录时为空）
const parentPath = computed(() => {
  const p = curPath.value.replace(/\/+$/, '')
  if (!p || p === '/') return ''
  const i = p.lastIndexOf('/')
  return i <= 0 ? '/' : p.slice(0, i)
})

function childPath(name: string): string {
  return curPath.value === '/' ? '/' + name : curPath.value + '/' + name
}

function openDir(name: string) {
  router.push({ path: '/m/files', query: { path: childPath(name) } })
}

function openFile(name: string) {
  router.push({ path: '/m/file', query: { path: childPath(name) } })
}

// 顶栏返回：有上级回上级，已在根目录则回首页
function goBack() {
  if (parentPath.value) router.push({ path: '/m/files', query: { path: parentPath.value } })
  else router.push('/m')
}

function goCrumb(path: string) {
  router.push({ path: '/m/files', query: { path } })
}
</script>

<template>
<div class="m-page">
  <!-- 顶部：返回 + 标题 + 刷新 -->
  <header class="m-page-header">
    <IconButton plain label="返回" @click="goBack">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 18l-6-6 6-6"/></svg>
    </IconButton>
    <div class="m-page-title">文件</div>
    <IconButton plain label="刷新" @click="load">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
    </IconButton>
  </header>

  <div class="mf-body">
    <!-- 面包屑：根 → 各级目录 -->
    <div class="mf-crumbs">
      <a @click="goCrumb('/')">根目录</a>
      <template v-for="c in crumbs" :key="c.path">
        <span>/</span>
        <a :class="{ on: c.path === curPath }" @click="goCrumb(c.path)">{{ c.name }}</a>
      </template>
    </div>

    <div v-if="loading" class="m-page-empty">加载中…</div>
    <div v-else-if="loadError" class="m-page-empty is-error">{{ loadError }}</div>
    <div v-else-if="!dirs.length && !files.length" class="m-page-empty">空目录</div>
    <template v-else>
      <div v-if="dirs.length" class="mf-group">
        <div class="mf-group-title">目录 · {{ dirs.length }}</div>
        <div class="mf-card">
          <div v-for="d in dirs" :key="d.name" class="mf-row" @click="openDir(d.name)">
            <span class="mf-tile folder">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>
            </span>
            <div class="mf-main"><div class="mf-name">{{ d.name }}</div></div>
            <svg class="mf-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
          </div>
        </div>
      </div>

      <div v-if="files.length" class="mf-group">
        <div class="mf-group-title">文件 · {{ files.length }}</div>
        <div class="mf-card">
          <div v-for="f in files" :key="f.name" class="mf-row" @click="openFile(f.name)">
            <span class="mf-tile">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/></svg>
            </span>
            <div class="mf-main">
              <div class="mf-name">{{ f.name }}</div>
              <div class="mf-meta">{{ f.size ? formatSize(f.size) : '—' }}</div>
            </div>
            <span class="mf-type">{{ fileTile(f.name).text }}</span>
          </div>
        </div>
      </div>
    </template>
  </div>
</div>
</template>

<style scoped>
/* v2：系统原生口径——标题居中、无边框图标按钮、分组卡片 + 发丝线 */
.m-page-header { padding: var(--sp-1) var(--sp-3) var(--sp-2); }
.m-page-title { text-align: center; font-size: var(--fs-5); font-weight: var(--fw-semibold); letter-spacing: 0; }
.m-page-header :deep(.ui-icon-btn) { color: var(--c-accent); }
.m-page-header :deep(.ui-icon-btn svg) { width: 22px; height: 22px; }

.mf-body { padding: 0 0 var(--sp-5); }

.mf-crumbs {
  display: flex; align-items: center; gap: var(--sp-1); padding: 0 var(--sp-5) var(--sp-3);
  font-size: var(--fs-3); color: var(--c-text-mute); overflow-x: auto; white-space: nowrap; scrollbar-width: none;
}
.mf-crumbs::-webkit-scrollbar { display: none; }
.mf-crumbs a { color: var(--c-text-mute); text-decoration: none; cursor: pointer; }
.mf-crumbs a.on { color: var(--c-text-dim); font-weight: var(--fw-medium); }

.mf-group { margin: 0 0 var(--sp-5); }
.mf-group-title {
  padding: 0 var(--sp-5) var(--sp-2); font-size: var(--fs-2); font-weight: var(--fw-semibold); letter-spacing: .06em;
  color: var(--c-text-mute); text-transform: uppercase;
}
.mf-card { margin: 0 var(--sp-4); background: var(--skin-glass); border-radius: var(--r-xl); overflow: hidden; }
.mf-row {
  display: flex; align-items: center; gap: var(--sp-3); min-height: 50px; padding: var(--sp-2) var(--sp-4);
  position: relative; cursor: pointer;
}
.mf-row + .mf-row::before {
  content: ""; position: absolute; left: 60px; right: 0; top: 0; height: .5px; background: var(--c-border);
}
.mf-row:active { background: var(--c-bg-hover); }
.mf-tile {
  flex: none; width: 32px; height: 32px; border-radius: var(--r-md); background: var(--c-bg-hover);
  display: flex; align-items: center; justify-content: center; color: var(--c-text-dim);
}
.mf-tile svg { width: 18px; height: 18px; }
.mf-tile.folder { background: color-mix(in srgb, var(--c-accent) 10%, transparent); color: var(--c-accent); }
.mf-main { flex: 1; min-width: 0; }
.mf-name { font-size: var(--fs-4); line-height: 1.3; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mf-meta { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-mute); }
.mf-type { flex: none; font-size: var(--fs-1); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm); background: var(--c-bg-hover); color: var(--c-text-dim); }
.mf-chev { flex: none; width: 16px; height: 16px; color: var(--c-text-mute); opacity: .6; }
</style>
