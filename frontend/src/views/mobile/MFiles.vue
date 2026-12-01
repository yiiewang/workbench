<script setup lang="ts">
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
    <button class="m-back-btn" title="返回" @click="goBack">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 18l-6-6 6-6"/></svg>
    </button>
    <div class="m-page-title">文件</div>
    <button class="m-icon-btn" title="刷新" @click="load">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4M21 3v6h-6"/></svg>
    </button>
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
    <div v-else class="mf-cards">
      <div v-if="dirs.length" class="m-card-list">
        <div class="m-dir-head">目录 · {{ dirs.length }}</div>
        <div v-for="d in dirs" :key="d.name" class="m-row" @click="openDir(d.name)">
          <span class="m-tile p"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg></span>
          <div class="m-row-meta"><div class="m-row-nm">{{ d.name }}</div></div>
          <svg class="m-row-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
        </div>
      </div>
      <div v-if="files.length" class="m-card-list">
        <div class="m-dir-head">文件 · {{ files.length }}</div>
        <div v-for="f in files" :key="f.name" class="m-row" @click="openFile(f.name)">
          <span class="m-tile" :class="fileTile(f.name).tone">{{ fileTile(f.name).text }}</span>
          <div class="m-row-meta">
            <div class="m-row-nm">{{ f.name }}</div>
            <div class="m-row-sub">{{ f.size ? formatSize(f.size) : '—' }}</div>
          </div>
          <svg class="m-row-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
        </div>
      </div>
    </div>
  </div>
</div>
</template>

<style scoped>
.mf-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 4px 18px 20px;
  -webkit-overflow-scrolling: touch;
}

.mf-crumbs {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 10px 2px 0;
  font-size: 11px;
  color: var(--text-muted);
  overflow-x: auto;
  white-space: nowrap;
  scrollbar-width: none;
}
.mf-crumbs::-webkit-scrollbar { display: none; }
.mf-crumbs a { color: var(--text-muted); text-decoration: none; cursor: pointer; }
.mf-crumbs a.on { color: var(--text-dim); font-weight: 500; }
.mf-crumbs span { color: rgba(22, 25, 34, .3); }

.mf-cards { display: flex; flex-direction: column; gap: 10px; margin-top: 10px; }
</style>
