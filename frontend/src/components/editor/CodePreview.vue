<script setup lang="ts">
// 代码文件预览（VSCode 风格）：行号槽 + highlight.js 语法高亮 + 可折叠代码块
//
// 折叠规则（与 VSCode 默认一致）：
//   1. 缩进：某行的下一个非空行缩进更大 → 该行到本缩进块最后一行构成可折叠区（嵌套天然成立）
//   2. #region / #endregion：按栈配对，跨缩进层级显式分组
// 超大文件（>512KB 或 >5000 行）降级为整段 <pre>，避免生成上万行 DOM 卡死页面。
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { highlightLines, langForExt, type CodeToken } from '../../lib/highlighter'
import { copyToClipboard, showToast } from '../../lib/common'
import { useEditorActionsHost } from '../../composables/useEditorActionsHost'
import Button from '../ui/Button.vue'

// locate：外部定位请求（RAG 引用跳转等）。seq 递增保证"同文件同一行重复点击"
// 也能触发 watch（对象引用变化）；line 为 1-based 行号
export interface LocateTarget {
  line: number
  seq: number
}

const props = defineProps<{ text: string; ext: string; locate?: LocateTarget | null }>()

const MAX_BYTES = 512 * 1024
const MAX_LINES = 5000
const TAB_WIDTH = 4

const lang = computed(() => langForExt(props.ext))
const actionsHost = useEditorActionsHost()
const rawText = computed(() => String(props.text || '').replace(/\r\n?/g, '\n'))
const rawLines = computed(() => rawText.value.split('\n'))
const tooLarge = computed(() => rawText.value.length > MAX_BYTES || rawLines.value.length > MAX_LINES)
const tokenLines = computed(() => (tooLarge.value ? [] : highlightLines(rawText.value, lang.value)))

function indentOf(line: string) {
  let w = 0
  for (const ch of line) {
    if (ch === ' ') w += 1
    else if (ch === '\t') w += TAB_WIDTH
    else break
  }
  return w
}

function isBlank(line: string) { return line.trim() === '' }

// 起始行号 → 折叠区最后一行行号
const foldRanges = computed(() => {
  const lines = rawLines.value
  const map = new Map<number, number>()

  for (let i = 0; i < lines.length; i++) {
    if (isBlank(lines[i])) continue
    const ind = indentOf(lines[i])
    let j = i + 1
    while (j < lines.length && isBlank(lines[j])) j++
    if (j >= lines.length) continue
    if (indentOf(lines[j]) <= ind) continue
    let end = j
    for (let k = j + 1; k < lines.length; k++) {
      if (isBlank(lines[k])) continue
      if (indentOf(lines[k]) <= ind) break
      end = k
    }
    if (end > i) map.set(i, end)
  }

  const stack: number[] = []
  const regionStart = /^\s*(?:\/\/|#|--|;)?\s*#region\b/
  lines.forEach((line, i) => {
    if (regionStart.test(line)) stack.push(i)
    else if (/#endregion\b/.test(line) && stack.length) map.set(stack.pop() as number, i)
  })

  return map
})

const collapsed = ref<Set<number>>(new Set())
watch(() => props.text, () => collapsed.value.clear())

interface Row {
  kind: 'line' | 'fold'
  n: number
  tokens: CodeToken[]
  foldable: boolean
  isCollapsed: boolean
  count: number
}

const rows = computed<Row[]>(() => {
  if (tooLarge.value) return []
  const lines = tokenLines.value
  const folds = foldRanges.value
  const out: Row[] = []
  for (let i = 0; i < lines.length; i++) {
    const foldable = folds.has(i)
    const isCollapsed = foldable && collapsed.value.has(i)
    out.push({ kind: 'line', n: i, tokens: lines[i], foldable, isCollapsed, count: 0 })
    if (isCollapsed) {
      const end = folds.get(i) as number
      out.push({ kind: 'fold', n: i, tokens: [], foldable: false, isCollapsed: true, count: end - i })
      i = end
    }
  }
  return out
})

function toggle(n: number) {
  if (collapsed.value.has(n)) collapsed.value.delete(n)
  else collapsed.value.add(n)
}

function collapseAll() {
  const next = new Set<number>()
  foldRanges.value.forEach((_, start) => next.add(start))
  collapsed.value = next
}

function expandAll() { collapsed.value.clear() }

function onCopy() {
  if (rawText.value) { copyToClipboard(rawText.value); showToast('Code copied to clipboard') }
}

const wrap = ref(false)

// ---- 外部行定位（RAG 引用跳转）----
const bodyEl = ref<HTMLElement | null>(null)
let flashTimer = 0

async function locateTo(target: LocateTarget) {
  const n = Math.floor(target.line)
  if (!n || n < 1 || tooLarge.value) return
  // 目标行可能被折叠隐藏：展开覆盖它的折叠区（foldRanges 键为 0-based 起始行）
  const row0 = n - 1
  let expanded = false
  for (const [start, end] of foldRanges.value) {
    if (start < row0 && row0 <= end && collapsed.value.has(start)) {
      collapsed.value.delete(start)
      expanded = true
    }
  }
  if (expanded) await nextTick()
  const body = bodyEl.value
  const rowEl = body?.querySelector(`[data-line="${n}"]`)
  if (!body || !rowEl) return // 行尚不存在（内容未加载/超大降级）：pendingLocate 保留待重试
  pendingLocate = null
  // 只滚代码容器自身（scrollIntoView 会连带滚动外层页面）：
  // 目标行滚到容器视口中部
  const bodyRect = body.getBoundingClientRect()
  const rowRect = rowEl.getBoundingClientRect()
  body.scrollTop += rowRect.top - bodyRect.top - body.clientHeight / 2 + rowRect.height / 2
  rowEl.classList.add('is-located')
  clearTimeout(flashTimer)
  flashTimer = window.setTimeout(() => rowEl.classList.remove('is-located'), 2200)
}

onBeforeUnmount(() => clearTimeout(flashTimer))
// 定位请求粘性：请求到达时文件内容可能还没加载完（FileViewer 异步拉取），
// 找不到目标行则保留 pending，内容就绪（text 变化）后重试；
// locate 变 null（切换 tab / 定位目标换了文件）时丢弃 pending，
// 防止旧文件的定位请求错误落到新文件上
let pendingLocate: LocateTarget | null = null
watch(() => props.locate, (t) => {
  if (t && t.line > 0) { pendingLocate = t; locateTo(t) }
  else pendingLocate = null
}, { immediate: true })
watch(() => props.text, () => { if (pendingLocate) locateTo(pendingLocate) })
</script>

<template>
  <div class="code-container">
    <!-- 操作按钮：桌面挂到面包屑行右侧（#editor-actions），移动端就地渲染 -->
    <Teleport :to="actionsHost ?? '#editor-actions'" :disabled="!actionsHost">
      <div class="pv-actions">
        <slot name="actions" />
        <Button size="sm" @click="onCopy">Copy</Button>
        <Button size="sm" @click="collapseAll">Collapse all</Button>
        <Button size="sm" @click="expandAll">Expand all</Button>
        <Button size="sm" :variant="wrap ? 'primary' : 'default'" :aria-pressed="wrap" @click="wrap = !wrap">Wrap</Button>
      </div>
    </Teleport>

    <pre v-if="tooLarge" class="code-plain">{{ rawText }}</pre>

    <div v-else class="code-body" ref="bodyEl" :class="{ 'is-wrap': wrap }">
      <div v-for="row in rows" :key="row.kind + '-' + row.n" class="code-row" :data-line="row.kind === 'line' ? row.n + 1 : undefined">
        <template v-if="row.kind === 'line'">
          <span class="code-gutter">
            <span class="fold-toggle" :class="{ 'is-hidden': !row.foldable }"
              @click="row.foldable && toggle(row.n)">{{ row.isCollapsed ? '▸' : '▾' }}</span>
            <span class="code-ln">{{ row.n + 1 }}</span>
          </span>
          <code class="code-line"><span v-for="(t, i) in row.tokens" :key="i" :class="t.cls">{{ t.text }}</span></code>
        </template>
        <template v-else>
          <span class="code-gutter"><span class="fold-toggle" @click="toggle(row.n)">▸</span></span>
          <span class="code-fold-hint" @click="toggle(row.n)">⋯ {{ row.count }} line{{ row.count > 1 ? 's' : '' }} hidden</span>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.code-container { display: flex; flex-direction: column; height: 100%; overflow: hidden; }
/* 仅移动端（没有面包屑容器、Teleport 未生效）出现在容器内的情形 */
.code-container > .pv-actions {
  padding: var(--sp-1) var(--sp-3) var(--sp-2); border-bottom: 1px solid var(--c-border);
  background: var(--skin-header-bg);
}

.code-body {
  flex: 1; overflow: auto; padding: var(--sp-1) 0;
  background: var(--skin-preview-bg);
  font-family: var(--font-mono); font-size: var(--fs-3); line-height: 1.5;
}
.code-row { display: flex; white-space: pre; }
.code-body.is-wrap .code-row { white-space: pre-wrap; word-break: break-all; }

/* 行号槽：横向滚动时固定在左侧 */
.code-gutter {
  position: sticky; left: 0; z-index: var(--z-local-1);
  display: flex; justify-content: flex-end; align-items: flex-start; gap: var(--sp-1);
  flex-shrink: 0; width: 64px; padding-right: var(--sp-2);
  background: var(--skin-preview-bg);
  color: var(--c-text-mute); user-select: none; text-align: right;
}
.fold-toggle { width: 12px; cursor: pointer; color: var(--c-text); opacity: 0.75; }
.fold-toggle:hover { opacity: 1; color: var(--c-accent); }
.fold-toggle.is-hidden { visibility: hidden; }
.code-ln { min-width: 24px; }

.code-line { flex: 1; min-height: 1.5em; padding: 0 var(--sp-3) 0 var(--sp-3); color: var(--c-text); }
.code-fold-hint {
  cursor: pointer; color: var(--c-text-dim); font-size: var(--fs-2);
  background: var(--skin-code-bg); border: 1px solid var(--c-border);
  border-radius: var(--r-sm); padding: 0 var(--sp-2);
}
.code-fold-hint:hover { color: var(--c-accent); }

.code-plain {
  margin: 0; padding: var(--sp-4) var(--sp-6); flex: 1; overflow: auto;
  white-space: pre-wrap; word-break: break-all;
  font-size: var(--fs-3); font-family: var(--font-mono);
}

/* 外部行定位高亮（RAG 引用跳转）：短暂闪烁定位行 */
.code-row.is-located { animation: locate-flash 2.2s ease; }
@keyframes locate-flash {
  0%, 55% { background: color-mix(in srgb, var(--c-warn) 28%, transparent); }
  100% { background: transparent; }
}
</style>
