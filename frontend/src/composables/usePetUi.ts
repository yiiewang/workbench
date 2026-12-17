// 桌面宠物全局 UI 桥：AI 对话头部 / 入口按钮等外部位置统一打开同一份设置弹窗。
import { ref } from 'vue'

export const petSettingsOpen = ref(false)

export function openPetSettings() {
  petSettingsOpen.value = true
}

export function closePetSettings() {
  petSettingsOpen.value = false
}
