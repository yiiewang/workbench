import { onMounted, ref } from 'vue'

// 桌面端把预览操作按钮挂到面包屑行右侧的 #editor-actions 容器里（原型：编辑器不再单独占一行工具栏）；
// 移动端没有这个容器，Teleport 的 disabled 会让按钮就地渲染。
export function useEditorActionsHost() {
  const host = ref<HTMLElement | null>(null)
  onMounted(() => {
    host.value = document.getElementById('editor-actions')
  })
  return host
}
