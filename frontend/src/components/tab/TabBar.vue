<script setup lang="ts">
import { computed } from 'vue'
import {
  openTabs as storeOpenTabs,
  activeTabPath as storeActiveTabPath,
  storeSetActiveTab,
  storeRemoveTab,
  storeGetTab,
  dsMode,
} from '../../stores/indexStore'
import { dataSource } from '../../composables/useEditor'
import { showToast } from '../../lib/common'
import { printElement } from '../../lib/print'
import { openShareModal } from '../../composables/useShare'
import { treeStore } from '../../composables/useTreeStore'

const tabs = computed<[string, { name: string; ext: string; size: number }][]>(() =>
  Array.from(storeOpenTabs.entries())
)

// tab 前的类型徽标（与侧栏 ftype 同一套短标签）
const EXT_BADGE: Record<string, string> = {
  go: 'GO', md: 'MD', markdown: 'MD', yml: 'YML', yaml: 'YML', json: 'JSON', toml: 'CFG',
  ts: 'TS', tsx: 'TS', js: 'JS', jsx: 'JS', py: 'PY', sh: 'SH', css: 'CSS', html: 'HTML',
  sql: 'SQL', png: 'IMG', jpg: 'IMG', jpeg: 'IMG', gif: 'IMG', svg: 'IMG', pdf: 'PDF',
  zip: 'ZIP', mp4: 'VID', mp3: 'AUD',
}
function ftBadge(ext: string): string {
  return EXT_BADGE[ext] || (ext || 'FILE').slice(0, 3).toUpperCase()
}
function ftClass(ext: string): string {
  if (ext === 'go') return 'ft-go'
  if (['md', 'markdown'].includes(ext)) return 'ft-md'
  if (['yml', 'yaml', 'json', 'toml'].includes(ext)) return 'ft-yml'
  if (['html', 'htm'].includes(ext)) return 'ft-html'
  if (['png', 'jpg', 'jpeg', 'gif', 'svg', 'webp', 'ico', 'mp4', 'mov', 'mkv', 'mp3', 'wav'].includes(ext)) return 'ft-img'
  return 'ft-other'
}

// 当前激活 tab 是否为 markdown 文件（决定 AI 摘要按钮显隐）
const isMarkdownActive = computed(() =>
  ['md', 'markdown'].includes(storeGetTab(storeActiveTabPath.value)?.ext || ''),
)

// AI 摘要：打开 AI 面板并自动引用当前文档提问（AiChat 监听 workbench:ai-ask）
function onAiSummarize() {
  const path = storeActiveTabPath.value
  if (!path) return
  window.dispatchEvent(new CustomEvent('workbench:ai-ask', {
    detail: { files: [path], question: '请总结这份文档的核心内容，按要点列出' },
  }))
}

// 点击 tab → 激活
function onTabClick(path: string) {
  storeSetActiveTab(path)
}

// 点击 × → 关闭
function onTabClose(path: string, e: Event) {
  e.stopPropagation()
  storeRemoveTab(path)
  if (storeActiveTabPath.value === path) {
    const remaining = tabs.value
    if (remaining.length > 0) {
      storeSetActiveTab(remaining[remaining.length - 1][0])
    } else {
      storeSetActiveTab('')
    }
  }
}

// 创建分享链接（分享模式下隐藏：分享页不能再创建分享）
function onShareClick() {
  if (!storeActiveTabPath.value) return
  const dirData = treeStore.dirCache.get(storeActiveTabPath.value)
  openShareModal(dirData ? 'dir' : 'file')
}

// 打印当前激活的文件预览：只打正文，不带侧栏 / tab 栏 / 按钮（见 lib/print.ts）
function onPrintActive() {
  const path = storeActiveTabPath.value
  if (!path) return
  const info = storeGetTab(path)
  // EditorArea 只渲染当前激活 tab 的预览；查不到说明当前不是文件预览
  const el = document.querySelector('.file-viewer') as HTMLElement | null
  if (!el) {
    showToast('当前页面没有可打印的预览')
    return
  }
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const stamp = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
  const ok = printElement(el, {
    title: info?.name || path.split('/').pop() || '文件预览',
    subtitle: `${path} · 打印于 ${stamp}`,
  })
  if (!ok) showToast('当前浏览器不支持打印预览')
}

// 下载当前激活 tab 的文件（浏览器模式 / 分享模式均走 dataSource）
async function onDownloadActive() {
  const path = storeActiveTabPath.value
  if (!path) return
  const info = storeGetTab(path)
  try {
    const file = await dataSource.getFile(path)
    const blob = await file.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = info?.name || path.split('/').pop() || 'file'
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 5000)
  } catch (err: any) {
    showToast('Download failed: ' + (err.msg || err.message))
  }
}
</script>

<template>
  <div class="tab-bar-row">
    <div class="tab-bar">
      <div
        v-for="[path, info] in tabs"
        :key="path"
        class="tab"
        :class="{ active: storeActiveTabPath === path }"
        :data-path="path"
        @click="onTabClick(path)"
      >
        <span class="tab-ftype" :class="ftClass(info.ext)">{{ ftBadge(info.ext) }}</span>
        <span class="tab-name">{{ info.name }}</span>
        <span class="tab-close" title="Close" @click="onTabClose(path, $event)">&times;</span>
      </div>
    </div>

    <!-- 右上角操作组：flex 右对齐，成员隐藏时剩余按钮自动贴右 -->
    <div class="tab-actions">
      <span v-if="storeActiveTabPath" class="tab-status"><span class="dot"></span>只读</span>
      <!-- AI 摘要：仅 markdown 文件显示（分享模式隐藏） -->
      <div
        v-show="isMarkdownActive && dsMode !== 'share'"
        class="tab-ai-summary"
        title="AI 总结当前文档"
        @click="onAiSummarize"
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
        </svg>
        <span>AI 摘要</span>
      </div>
      <div
        v-show="storeActiveTabPath && dsMode !== 'share'"
        class="tab-share"
        title="Create share link"
        @click="onShareClick"
      >
        <svg width="14" height="14" viewBox="0 0 16 16"><path d="M11 2.5a1.5 1.5 0 11-3 0 1.5 1.5 0 013 0zm-.98 4.3l1.19.88-4.42 5.64-1.21-.91 4.44-5.61zM5.5 8a1.5 1.5 0 100-3 1.5 1.5 0 000 3zm8 5.5a1.5 1.5 0 11-3 0 1.5 1.5 0 013 0z" fill="currentColor"/></svg>
        <span>Share</span>
      </div>
      <div
        v-show="storeActiveTabPath && dsMode !== 'share'"
        class="tab-print"
        title="打印当前文件（只打正文）"
        @click="onPrintActive"
      >
        <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
          <path d="M4.5 6V1.5h7V6" />
          <path d="M4.5 12H3.2A1.7 1.7 0 011.5 10.3V7.7A1.7 1.7 0 013.2 6h9.6a1.7 1.7 0 011.7 1.7v2.6a1.7 1.7 0 01-1.7 1.7H11.5" />
          <rect x="4.5" y="9.5" width="7" height="5" rx="1" />
        </svg>
        <span>Print</span>
      </div>
      <div
        v-show="storeActiveTabPath"
        class="tab-download"
        title="Download this file"
        @click="onDownloadActive"
      >
        <svg width="14" height="14" viewBox="0 0 16 16"><path d="M8 1a.5.5 0 01.5.5v7.793l2.146-2.147a.5.5 0 01.708.708l-3 3a.5.5 0 01-.708 0l-3-3a.5.5 0 11.708-.708L7.5 9.293V1.5A.5.5 0 018 1zM2 13.5a.5.5 0 01.5-.5h11a.5.5 0 010 1h-11a.5.5 0 01-.5-.5z" fill="currentColor"/></svg>
        <span>Download</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tab-bar-row {
  display: flex;
  align-items: stretch;
  flex-shrink: 0;
  background: var(--skin-header-bg);
  border-bottom: 1px solid var(--c-border-soft);
}

.tab-actions {
  display: flex;
  align-items: stretch;
  flex-shrink: 0;
}
</style>
