// ============================================================
// 打印预览内容：把要打印的节点克隆进隐藏 iframe，连同页面样式一起写进去。
//
// 为什么不直接 window.print()：那样会把侧栏、tab 栏、按钮、状态栏全打出来，
// 且预览容器在屏幕上靠 height:100% + overflow:auto 撑开，打印时只出第一屏。
// 克隆到 iframe 后只保留正文，打印样式单独一套，不受屏幕布局与暗色主题影响。
// ============================================================

export interface PrintOptions {
  /** 打印页头标题（默认用 document.title） */
  title?: string
  /** 页头副标题：文件路径 / 打印时间等 */
  subtitle?: string
}

/**
 * 打印样式说明（docs/11-ui-design-system.md §3.4 / §8）：
 * 打印 iframe 会复制页面样式，但纸张必须固定浅色 —— 深色主题下屏幕令牌是浅色文字，
 * 直接打印到白纸会看不清。因此这里在 `:root` 重新赋值全部语义令牌为浅色值
 * （覆盖 prefers-color-scheme: dark），并在下方用打印专用布局覆盖屏幕容器约束。
 * 本文件属于打印输出层，颜色字面量与 `!important` 仅限此处，不随换肤变化；
 * 业务样式不得复制这种写法（门禁 check-ui-tokens.mjs 只放行主题与打印层）。
 */
const PRINT_CSS = `
@page { margin: 14mm; }
:root {
  color-scheme: light;
  --c-bg-page: #eaeef8; --c-bg-screen: #f7f8fd; --c-bg-raised: #ffffff; --c-bg-panel: #ffffff;
  --c-bg-sunken: rgba(16, 24, 45, .045); --c-bg-hover: rgba(16, 24, 45, .045); --c-bg-active: rgba(124, 92, 255, .12);
  --c-text: #101528; --c-text-dim: rgba(16, 21, 40, .68); --c-text-mute: rgba(16, 21, 40, .46);
  --c-text-on-accent: #ffffff;
  --c-border: rgba(16, 24, 45, .11); --c-border-soft: rgba(16, 24, 45, .07); --c-border-strong: rgba(124, 92, 255, .45);
  --c-accent: #7c5cff; --c-accent-text: #5b46c9; --c-accent-bg: rgba(124, 92, 255, .12);
  --c-accent-alt: #22d3ee; --c-accent-hot: #ff4d9d; --c-accent-warm: #ffb020;
  --c-ok: #0b7a55; --c-ok-bg: rgba(16, 185, 129, .14);
  --c-warn: #8a5a00; --c-warn-bg: rgba(255, 176, 32, .14);
  --c-err: #b3245c; --c-err-bg: rgba(236, 46, 116, .12);
  --c-info: #0e7490; --c-info-bg: rgba(34, 211, 238, .12);
  --c-overlay: rgba(223, 229, 243, .66); --c-focus-ring: rgba(124, 92, 255, .45);
  --c-code-text: #0d6b78; --c-code-body: #2c3a63;
  --md-text: rgba(16, 21, 40, .68); --md-head: #101528; --md-code: #0d6b78;
  --md-code-bg: rgba(34, 211, 238, .09); --md-code-line: rgba(34, 211, 238, .14); --md-pre-bg: rgba(16, 24, 45, .045);
  --hl-key: #5b46c9; --hl-fn: #0e7490; --hl-str: #8a5a00;
  --hl-num: #b3245c; --hl-com: rgba(16, 21, 40, .35); --hl-type: #0b7a55;
  --skin-code-bg: #f5f6f9; --skin-glass: #ffffff; --skin-glass-panel: #ffffff;
  --skin-header-bg: #ffffff; --skin-preview-bg: #ffffff;
}
html, body { margin: 0; padding: 0; background: #fff !important; }
body { color: #101528; font-size: 13px; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
.wb-print-head { margin: 0 0 14px; padding-bottom: 8px; border-bottom: 1px solid #d8dbe2; }
.wb-print-head h1 { margin: 0 0 4px; font-size: 18px; font-weight: 600; color: #101528; }
.wb-print-sub { font-size: 11px; color: #6b7280; word-break: break-all; }
/* 屏幕布局（height:100% + overflow:auto）在纸上会把内容裁成一屏，这里全部摊平 */
.wb-print .d-shell,
.wb-print .file-viewer,
.wb-print .md-panel,
.wb-print .md-panel-body,
.wb-print .md-split,
.wb-print .doc-scroll,
.wb-print .md-split .doc,
.wb-print .code-container,
.wb-print .code-body,
.wb-print .media-view,
.wb-print .file-detail {
  display: block !important;
  height: auto !important;
  max-height: none !important;
  min-height: 0 !important;
  overflow: visible !important;
  background: transparent !important;
}
.wb-print .d-shell { color: #101528 !important; }
/* 交互控件 / 目录（右侧常驻栏 + 悬浮面板）不进纸面 */
.wb-print .pv-actions,
.wb-print .md-fold-btn,
.wb-print .md-toc,
.wb-print .md-toc-fab,
.wb-print .md-toc-panel,
.wb-print .toc-pane,
.wb-print .ui-btn { display: none !important; }
/* 屏幕版正文限宽 730px 居中、外层再垫 40px 内边距，纸上会只剩窄窄一条；
   边距交给 @page，正文按纸面可用宽度满排 */
.wb-print .md-split,
.wb-print .doc-scroll,
.wb-print .doc,
.wb-print .markdown-body,
.wb-print .markdown-body:not(.markdown-body-compact) {
  width: auto !important;
  max-width: none !important;
  margin: 0 !important;
  padding: 0 !important;
}
/* 表格滚动容器在纸上没有滚动条：解除限高与裁剪，长表交给分页。
   容器也要 avoid，否则盒体留在页尾画出一个空框、table 被推去下一页 */
.wb-print .md-table-scroll {
  max-height: none !important;
  overflow: visible !important;
  background-image: none !important;
  break-inside: avoid;
  page-break-inside: avoid;
}
/* 满排后一行字数变多：正文字号上调一档、行距略收，标题层级跟着拉开 */
.wb-print .markdown-body:not(.markdown-body-compact) { font-size: 12.5px !important; }
.wb-print .markdown-body:not(.markdown-body-compact) p,
.wb-print .markdown-body:not(.markdown-body-compact) li {
  font-size: 12.5px !important;
  line-height: 1.85 !important;
}
.wb-print .markdown-body:not(.markdown-body-compact) h2 { font-size: 16.5px !important; }
.wb-print .markdown-body:not(.markdown-body-compact) h3 { font-size: 14px !important; }
.wb-print .markdown-body:not(.markdown-body-compact) table { font-size: 11px !important; }
.wb-print .markdown-body:not(.markdown-body-compact) pre { font-size: 11px !important; }
/* 图片等比放进版面，不被屏幕上的 max-height:100% 截断 */
.wb-print img { max-width: 100% !important; max-height: none !important; height: auto !important; }
/* 代码长行折行打，避免右侧被裁掉 */
.wb-print pre { white-space: pre-wrap !important; word-break: break-word; }
.wb-print table { width: auto !important; max-width: 100% !important; }
/* 分页：标题不与正文分家，表格 / 代码块 / 图不跨页 */
.wb-print h1, .wb-print h2, .wb-print h3, .wb-print h4 { break-after: avoid-page; page-break-after: avoid; }
.wb-print pre, .wb-print table, .wb-print blockquote, .wb-print img, .wb-print svg {
  break-inside: avoid; page-break-inside: avoid;
}
`

function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, c => (
    { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' } as Record<string, string>
  )[c])
}

/**
 * 打印一个 DOM 节点（通常是 `.file-viewer`）。
 * 返回 false 表示当前环境无法打印（调用方可以给个提示）。
 */
export function printElement(el: HTMLElement | null, opts: PrintOptions = {}): boolean {
  if (!el || typeof document === 'undefined' || !document.body) return false

  const frame = document.createElement('iframe')
  frame.setAttribute('aria-hidden', 'true')
  frame.style.cssText = 'position:fixed;right:0;bottom:0;width:0;height:0;border:0;visibility:hidden'
  document.body.appendChild(frame)
  const doc = frame.contentDocument
  const win = frame.contentWindow
  if (!doc || !win) {
    frame.remove()
    return false
  }

  // 复制页面样式：生产是打包后的 <link>，开发态是 vite 注入的 <style>
  const styles = [...document.querySelectorAll('link[rel="stylesheet"], style')]
    .map(n => n.outerHTML)
    .join('\n')
  const title = opts.title || document.title || '打印'
  const head = `<header class="wb-print-head"><h1>${escapeHtml(title)}</h1>` +
    (opts.subtitle ? `<div class="wb-print-sub">${escapeHtml(opts.subtitle)}</div>` : '') +
    '</header>'

  doc.open()
  doc.write(
    '<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">' +
    `<title>${escapeHtml(title)}</title>${styles}<style>${PRINT_CSS}</style></head>` +
    // .d-shell 是文档样式的作用域前缀（`.d-shell .markdown-body ...`），克隆内容必须包在里面
    `<body><main class="wb-print"><div class="d-shell">${head}${el.outerHTML}</div></main></body></html>`,
  )
  doc.close()

  const done = () => {
    try {
      win.focus()
      win.print()
    } finally {
      // 打印对话框是同步的；留一点余量再摘 iframe，避免部分浏览器打印空白
      window.setTimeout(() => frame.remove(), 1500)
    }
  }
  const waitImages = () => {
    const pending = [...doc.images].filter(img => !img.complete)
    if (!pending.length) {
      window.setTimeout(done, 60)
      return
    }
    Promise.all(pending.map(img => new Promise<void>(resolve => {
      img.addEventListener('load', () => resolve(), { once: true })
      img.addEventListener('error', () => resolve(), { once: true })
    }))).then(() => window.setTimeout(done, 60))
  }
  // document.write 后同源文档已就绪，等图片解码完再呼出打印，否则图片可能缺一块
  window.setTimeout(waitImages, 60)
  return true
}
