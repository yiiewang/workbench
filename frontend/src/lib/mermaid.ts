// mermaid 按需加载（CDN）与渲染：文件预览（MarkdownPreview）与 AI 对话（AiMessage）共用。
// 只加载一次，失败后不再重试（避免每次渲染都打网络）；容器里没有 mermaid 代码块时连脚本都不下载。
// 刻意不引 npm 依赖：mermaid 全量 1 MB+，与「首屏不加载」的既有策略冲突。

const CDN = 'https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js'

let mermaidReady: boolean | null = null

/** 懒加载 mermaid，返回是否可用（失败时调用方保留源码块的普通展示） */
export function ensureMermaid(): Promise<boolean> {
  return new Promise((resolve) => {
    if (mermaidReady !== null) return resolve(mermaidReady)
    const s = document.createElement('script')
    s.src = CDN
    s.crossOrigin = 'anonymous'
    s.onload = () => {
      mermaidReady = true
      ;(window as any).mermaid?.initialize?.({ startOnLoad: false, theme: 'default' })
      resolve(true)
    }
    s.onerror = () => {
      mermaidReady = false
      console.warn('[mermaid] CDN 加载失败，mermaid 代码块按原文显示')
      resolve(false)
    }
    document.head.appendChild(s)
  })
}

/**
 * 渲染 root 内尚未处理的 mermaid 代码块（`.language-mermaid`）。
 * mermaid.run 会给节点打 data-processed，重复调用不会重绘已渲染的图。
 */
export async function renderMermaidIn(root: HTMLElement | null | undefined): Promise<void> {
  const nodes = root?.querySelectorAll<HTMLElement>('.language-mermaid:not([data-processed])')
  if (!nodes?.length) return
  if (!(await ensureMermaid())) return
  try {
    await (window as any).mermaid.run({ nodes, suppressErrors: true })
  } catch (e) {
    console.warn('[mermaid] render failed', e)
  }
}
