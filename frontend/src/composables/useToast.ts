// 全局 Toast 状态：单例（components/ui/Toast.vue 在 App.vue 挂一次）。
// 新代码用 useToast()；旧代码的 lib/common.ts showToast 委托到这里，保持同一实现。
import { reactive } from 'vue'

export type ToastKind = 'info' | 'ok' | 'err'

export const toastState = reactive<{
  message: string
  kind: ToastKind
  visible: boolean
}>({
  message: '',
  kind: 'info',
  visible: false,
})

let toastTimer: ReturnType<typeof setTimeout> | null = null

/** 显示一条 Toast；duration 默认 2000ms，与旧 showToast 行为一致 */
export function showToast(msg: string, duration = 2000, kind: ToastKind = 'info') {
  toastState.message = msg
  toastState.kind = kind
  toastState.visible = true
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toastState.visible = false
    toastTimer = null
  }, duration)
}

export function useToast() {
  return { state: toastState, showToast }
}
