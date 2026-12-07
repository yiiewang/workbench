// 应用内确认弹窗：替代原生 window.confirm。
// 原生 confirm 走浏览器对话框（带站点来源、"不再提示" 勾选），样式与应用不一致，
// 移动端还会被浏览器降级成地址栏提示；这里统一用 ModalShell 渲染，语义仍是 Promise<boolean>。
import { reactive } from 'vue'

export interface ConfirmOptions {
  /** 标题，默认「确认操作」 */
  title?: string
  /** 正文（纯文本，支持换行） */
  message: string
  /** 确认按钮文案，默认「确定」 */
  confirmText?: string
  /** 取消按钮文案，默认「取消」 */
  cancelText?: string
  /** 危险操作：确认按钮用红色 */
  danger?: boolean
}

export const confirmState = reactive<ConfirmOptions & { open: boolean }>({
  open: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  cancelText: '取消',
  danger: false,
})

let resolver: ((ok: boolean) => void) | null = null

/**
 * 弹出确认框，返回用户是否确认。
 * 并发调用时旧的按「取消」收尾，避免 Promise 悬空（同时只显示一个）。
 */
export function confirmAction(opts: ConfirmOptions | string): Promise<boolean> {
  const next: ConfirmOptions = typeof opts === 'string' ? { message: opts } : opts
  resolver?.(false)
  return new Promise<boolean>((resolve) => {
    resolver = resolve
    confirmState.title = next.title ?? '确认操作'
    confirmState.message = next.message
    confirmState.confirmText = next.confirmText ?? '确定'
    confirmState.cancelText = next.cancelText ?? '取消'
    confirmState.danger = next.danger ?? false
    confirmState.open = true
  })
}

/** 关闭并回传结果（ConfirmHost 调用；遮罩/ESC/取消都走这里） */
export function settleConfirm(ok: boolean) {
  const r = resolver
  resolver = null
  confirmState.open = false
  r?.(ok)
}
