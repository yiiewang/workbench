<script setup lang="ts">
// Recursive tree node component — replaces renderTree / expandNode DOM manipulation
import { computed } from 'vue'
import { dsMode, updateHash, openTabFn } from '../../stores/indexStore'
import { treeStore } from '../../composables/useTreeStore'
import { openFileContextMenu } from '../../composables/useContextMenu'
import type { TreeItem } from '../../composables/useTreeStore'

const props = defineProps<{ path: string; depth: number }>()

const expIcon = `<svg viewBox="0 0 16 16"><path d="M5.7 13.7L4.3 12.3 8.6 8 4.3 3.7 5.7 2.3l6 6-6 6z"/></svg>`
const spHtml = '<span class="spinner"></span>'

const items = computed<TreeItem[]>(() => treeStore.allChildren(props.path))

function isExpanded(itemPath: string): boolean {
  return treeStore.expanded.has(itemPath)
}

function getExt(name: string) { return ((name || '').split('.').pop() || '').toLowerCase() }

// 文件类型徽标（原型 .ftype）：短标签 + 配色，替代原来的整块 SVG 图标
const EXT_BADGE: Record<string, string> = {
  go: 'GO', md: 'MD', markdown: 'MD', yml: 'YML', yaml: 'YML', json: 'JSON', toml: 'CFG',
  ts: 'TS', tsx: 'TS', js: 'JS', jsx: 'JS', py: 'PY', sh: 'SH', bash: 'SH',
  css: 'CSS', html: 'HTML', htm: 'HTML', sql: 'SQL',
  png: 'IMG', jpg: 'IMG', jpeg: 'IMG', gif: 'IMG', svg: 'IMG', webp: 'IMG', ico: 'IMG',
  pdf: 'PDF', zip: 'ZIP', '7z': 'ZIP', rar: 'ZIP', gz: 'ZIP', tar: 'ZIP', tgz: 'ZIP',
  mp4: 'VID', mov: 'VID', mkv: 'VID', avi: 'VID', webm: 'VID',
  mp3: 'AUD', wav: 'AUD', flac: 'AUD', db: 'DB', sqlite: 'DB',
}

function badge(name: string): string {
  const ext = getExt(name)
  if (EXT_BADGE[ext]) return EXT_BADGE[ext]
  if (name.startsWith('.')) return 'DOT'
  return (ext || 'FILE').slice(0, 3).toUpperCase()
}

function ftypeClass(name: string): string {
  const ext = getExt(name)
  if (ext === 'go') return 'ft-go'
  if (['md', 'markdown'].includes(ext)) return 'ft-md'
  if (['yml', 'yaml', 'json', 'toml'].includes(ext)) return 'ft-yml'
  if (['png', 'jpg', 'jpeg', 'gif', 'svg', 'webp', 'ico', 'mp4', 'mov', 'mkv', 'avi', 'webm', 'mp3', 'wav', 'flac'].includes(ext)) return 'ft-img'
  return 'ft-other'
}

function childPath(name: string): string {
  return treeStore.childPath(props.path, name)
}

async function onDirClick(path: string) {
  if (treeStore.expanded.has(path)) {
    treeStore.toggle(path)
    return
  }
  try {
    await treeStore.loadDir(path)
    treeStore.expanded.add(path)
  } catch {
    return // load failed, don't update activePath
  }
  treeStore.activePath.value = path
  updateHash(path)
}

function onFileClick(path: string, item: TreeItem) {
  treeStore.activePath.value = path
  updateHash(path)
  if (openTabFn) openTabFn(path, item.name, getExt(item.name), item.size || 0)
}

function onContextmenu(path: string, item: TreeItem, e: MouseEvent) {
  if (dsMode.value === 'share') return
  treeStore.activePath.value = path
  openFileContextMenu(path, item.name, item.isDir, e.clientX, e.clientY)
}
</script>

<template>
  <template v-for="item in items" :key="item.name">
    <div class="tree-node">
    <div
      class="tree-row"
      :class="{ active: treeStore.activePath.value === childPath(item.name) }"
      :style="{ paddingLeft: `${8 + depth * 14}px` }"
      @click="item.isDir ? onDirClick(childPath(item.name)) : onFileClick(childPath(item.name), item)"
      @contextmenu.prevent="onContextmenu(childPath(item.name), item, $event)"
    >
      <span
        v-if="item.isDir"
        class="tw"
        :class="{ open: isExpanded(childPath(item.name)) }"
        v-html="treeStore.loading.has(childPath(item.name)) ? spHtml : expIcon"
      ></span>
      <span v-else class="tw"></span>
      <span class="ftype" :class="item.isDir ? 'ft-dir' : ftypeClass(item.name)">
        <svg
          v-if="item.isDir"
          class="ft-folder"
          viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"
        ><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>
        <template v-else>{{ badge(item.name) }}</template>
      </span>
      <span class="nm" :title="item.isLink ? `${item.name} (symlink)` : item.name">{{ item.name }}</span>
      <span v-if="item.isLink" class="ft-link" title="符号链接">↗</span>
      <span v-if="treeStore.activePath.value === childPath(item.name)" class="dot-live"></span>
    </div>

    <div v-if="item.isDir && isExpanded(childPath(item.name))" class="tree-children open">
      <TreeNode :path="childPath(item.name)" :depth="depth + 1" />
    </div>
  </div>
  </template>
</template>

