// 不可换行的块级元素（表格 / 代码块 / mermaid）在窄容器里会被压扁：
// 表格用 display:block 会退化成三张匿名表（表头与内容列宽对不上），
// 代码块长行、宽图也会把消息列撑变形。这里在渲染后统一套一层横向滚动容器，
// 样式见 ai-chat.css 的 .ai-md-scroll：
//   - 容器负责滚动，块本体按 max-content 撑开（不再被压回容器宽）
//   - 相邻的 .ai-md-swipe 提示由 data-overflow 驱动：有溢出才出现，滚到最右自动消失
//
// 为什么在 HTML 字符串阶段做（而不是每个视图 patch 完再包）：
// AI 对话 / 收件箱 / 审计 / 运行视图都走 renderMarkdown，一处后处理即全站一致。

export const AI_MD_SCROLL = 'ai-md-scroll'
export const AI_MD_SWIPE = 'ai-md-swipe'

// 已绑定过 scroll / wheel 的节点：v-html 每次增量都会重建 DOM，
// 新节点需要重新绑定，旧节点交给 GC（WeakSet 不持有引用）。
const bound = new WeakSet<HTMLElement>()

/**
 * 给已渲染 HTML 里的 table / pre 套滚动容器 + 提示元素。
 * 只处理解析器已经闭合的块；没有 table/pre 时直接返回原串（流式增量里最常见）。
 */
export function wrapWideBlocks(html: string): string {
  if (!html || typeof DOMParser === 'undefined' || !/<(table|pre)[\s>]/i.test(html)) return html
  const doc = new DOMParser().parseFromString(html, 'text/html')
  doc.body.querySelectorAll<HTMLElement>('table, pre').forEach((block) => {
    // 重复调用（或上游已包过）直接跳过，避免嵌套出双层滚动条
    if (block.parentElement?.classList.contains(AI_MD_SCROLL)) return
    const wrap = doc.createElement('div')
    wrap.className = AI_MD_SCROLL
    wrap.dataset.kind = block.tagName === 'TABLE' ? 'table' : 'pre'
    // 键盘可达：聚焦后可以用方向键横向滚动
    wrap.tabIndex = 0
    block.parentElement?.insertBefore(wrap, block)
    wrap.appendChild(block)

    const hint = doc.createElement('span')
    hint.className = AI_MD_SWIPE
    hint.setAttribute('aria-hidden', 'true')
    wrap.after(hint)
  })
  return doc.body.innerHTML
}

/**
 * 刷新一个已挂载子树里的块状态：data-overflow（none/start/middle/end）
 * 决定边缘渐隐与「左右滑动」提示；滚到端点时提示自动消失。
 * 流式增量重建 DOM 后要重新调用（新节点没有 data-overflow）。
 */
export function enhanceMarkdownScroll(root: HTMLElement | null | undefined): void {
  root?.querySelectorAll<HTMLElement>(`.${AI_MD_SCROLL}`).forEach(syncOverflow)
}

function syncOverflow(el: HTMLElement): void {
  const max = el.scrollWidth - el.clientWidth
  const state = max <= 2
    ? 'none'
    : el.scrollLeft <= 1
      ? 'start'
      : el.scrollLeft >= max - 1
        ? 'end'
        : 'middle'
  if (el.dataset.overflow !== state) el.dataset.overflow = state
  if (bound.has(el)) return
  bound.add(el)
  el.addEventListener('scroll', () => syncOverflow(el), { passive: true })
  // 桌面端：Shift + 滚轮直接横向滚（触屏不接管，保留原生惯性）
  el.addEventListener('wheel', (e) => {
    if (!e.shiftKey || e.ctrlKey || e.metaKey) return
    if (el.scrollWidth <= el.clientWidth) return
    e.preventDefault()
    el.scrollLeft += e.deltaY || e.deltaX
  }, { passive: false })
}

/** 记住每个滚动容器的横向位置（v-html 重建前调用） */
export function captureScrollLeft(root: HTMLElement | null | undefined): number[] {
  const out: number[] = []
  root?.querySelectorAll<HTMLElement>(`.${AI_MD_SCROLL}`).forEach((el) => out.push(el.scrollLeft))
  return out
}

/** 还原横向位置并刷新溢出状态（v-html 重建后调用） */
export function restoreScrollLeft(root: HTMLElement | null | undefined, values: number[]): void {
  root?.querySelectorAll<HTMLElement>(`.${AI_MD_SCROLL}`).forEach((el, i) => {
    const left = values[i]
    if (left > 0 && el.scrollLeft !== left) el.scrollLeft = left
  })
  enhanceMarkdownScroll(root)
}
