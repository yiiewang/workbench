<script setup lang="ts">
// 移动端文件预览：复用 PC 端 FileViewer（markdown/代码/媒体/图片全类型预览），
// 加返回栏；markdown 内链拦截后仍走移动预览路由。
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { baseName, extFromPath, formatSize, copyToClipboard, showToast } from '../../lib/common'
import FileViewer from '../../components/editor/FileViewer.vue'
import IconButton from '../../components/ui/IconButton.vue'

const route = useRoute()
const router = useRouter()

const filePath = computed(() => {
  const p = String(route.query.path || '')
  return '/' + p.replace(/^\/+/, '')
})
const fileName = computed(() => baseName(filePath.value))
const fileExt = computed(() => extFromPath(fileName.value))

// 底部状态条：语言 / 行数 / 体积（FileViewer 上报），与桌面状态栏同一口径
const metaLines = ref(0)
const metaBytes = ref(0)
const metaText = ref('')

function copyContent() {
  if (!metaText.value) return
  copyToClipboard(metaText.value)
  showToast('内容已复制')
}
const LANG_LABEL: Record<string, string> = {
  go: 'Go', md: 'Markdown', markdown: 'Markdown', ts: 'TypeScript', tsx: 'TypeScript',
  js: 'JavaScript', jsx: 'JavaScript', json: 'JSON', yml: 'YAML', yaml: 'YAML',
  py: 'Python', sh: 'Shell', bash: 'Shell', css: 'CSS', html: 'HTML', htm: 'HTML',
  xml: 'XML', sql: 'SQL', toml: 'TOML', txt: 'Text',
}
const langLabel = computed(() => LANG_LABEL[fileExt.value] || (fileExt.value ? fileExt.value.toUpperCase() : 'Text'))

// RAG 引用跳转的行定位（query.line，AI 引用卡片 push 而来）
const locate = computed(() => {
  const line = Number(route.query.line) || 0
  return line > 0 ? { line, seq: 1 } : null
})

// markdown 内本地文件链接拦截 → 移动端预览路由（同 EditorArea 逻辑的移动版）
function onContentClick(e: MouseEvent) {
  const a = (e.target as HTMLElement).closest('a')
  if (!a) return
  if (a.hasAttribute('download')) return
  const href = a.getAttribute('href')
  if (!href) return
  if (/^(https?:|mailto:|tel:|#|blob:|data:)/i.test(href)) return

  e.preventDefault()
  const [linkPath, linkAnchor] = href.split('#')
  const baseDir = filePath.value.replace(/\/[^/]+$/, '')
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
  router.push({ path: '/m/file', query: { path: resolved }, hash: linkAnchor ? '#' + linkAnchor : undefined })
}
</script>

<template>
<div class="m-page wide">
  <header class="m-page-header">
    <IconButton plain label="返回" @click="router.back()">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 18l-6-6 6-6"/></svg>
    </IconButton>
    <div class="m-page-title sm" :title="filePath">{{ fileName }}</div>
    <span class="mv-ro">只读</span>
  </header>

  <div class="mv-body" @click="onContentClick">
    <FileViewer :path="filePath" :name="fileName" :ext="fileExt" :size="0" :locate="locate"
      @meta="metaLines = $event.lines; metaBytes = $event.bytes; metaText = $event.text" />
  </div>

  <div v-if="metaLines" class="mv-bar">
    <span>{{ langLabel }}</span>
    <span class="mv-sep">·</span>
    <span>{{ metaLines }} 行</span>
    <span class="mv-sep">·</span>
    <span>{{ formatSize(metaBytes) }}</span>
    <button class="mv-copy" @click="copyContent">Copy</button>
  </div>
</div>
</template>

<style scoped>
/* 宽内容页（预览类）超出公共 640px 限宽 */
.m-page.wide { max-width: 768px; }

/* 顶栏：更窄的一条（36px），返回 + 居中文件名 + 只读徽标 */
.m-page-header {
  padding: 0 var(--sp-2); height: 36px;
  display: grid; grid-template-columns: 32px 1fr 56px; align-items: center;
}
.m-page-header :deep(.ui-icon-btn) { color: var(--c-accent); }
.m-page-header :deep(.ui-icon-btn svg) { width: 20px; height: 20px; }
.m-page-title { text-align: center; font-size: var(--fs-4); font-weight: var(--fw-semibold); }
.mv-ro { justify-self: end; font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm); background: var(--c-bg-hover); color: var(--c-text-dim); }

.mv-body {
  flex: 1;
  min-height: 0;
  overflow: hidden; /* FileViewer 内部自行滚动 */
  background: var(--skin-glass);
}

/* 底部状态条：与桌面状态栏同口径 */
.mv-bar {
  flex: none; display: flex; align-items: center; gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-4) calc(var(--sp-2) + env(safe-area-inset-bottom, 0));
  font-size: var(--fs-1); color: var(--c-text-mute);
  background: var(--c-bg-screen); border-top: .5px solid var(--c-border);
}
.mv-sep { color: var(--c-text-mute); opacity: .5; }
.mv-copy { margin-left: auto; border: 0; background: none; padding: 0; font-size: var(--fs-2); color: var(--c-accent); font-weight: var(--fw-medium); }

/* 预览页不显示桌面端那排 pv-actions（Copy/Wrap 已在底栏） */
.mv-body :deep(.pv-actions) { display: none; }
</style>
