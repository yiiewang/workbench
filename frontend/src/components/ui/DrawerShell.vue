<script setup lang="ts">
// 统一抽屉外壳：右侧滑出 + ESC 关闭 + 左边缘拖拽改宽。
// 与 ModalShell 同源（同一套 escStack / 层级），区别是不铺全屏蒙版——抽屉只是贴右侧的
// 面板，左半边页面仍可直接操作，适合「详情/预览」这类要长期开着比对的内容（邮件详情、运行日志等）。
//
// 用法：
//   <DrawerShell :title="x.subject" storage-key="wb-mail-drawer-w" @close="close">
//     <template #header>...</template>   <!-- 可选，替代默认标题区 -->
//     ...正文...
//   </DrawerShell>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { escStack } from '../../lib/modalEsc'

const props = withDefaults(defineProps<{
  title?: string
  /** 显式宽度（px）；不传则按 widthRatio × 视口宽计算 */
  width?: number
  /** 默认宽度占视口比例（0.3 = 30%），仅在没传 width、也没拖过时生效 */
  widthRatio?: number
  minWidth?: number
  maxWidth?: number
  /** 记住宽度的键（localStorage）；不传则不记忆，也不允许拖拽 */
  storageKey?: string
  /** ESC 关闭（默认 true） */
  escClose?: boolean
}>(), {
  width: 0,
  widthRatio: 0.3,
  minWidth: 320,
  maxWidth: 960,
  storageKey: '',
  escClose: true,
})

const emit = defineEmits<{ close: [] }>()

// ---- 出入场动效 ----
// 挂载后推到 open，CSS 从 translateX(100%) 过渡到 0；关闭时先退回再通知父级卸载，
// 否则组件直接卸载，退场动画根本没机会播（父级都是 v-if 挂的）。
const ANIM_MS = 240
const open = ref(false)
let closeTimer: ReturnType<typeof setTimeout> | null = null

function requestClose() {
  if (!open.value) return
  open.value = false
  closeTimer = setTimeout(() => emit('close'), ANIM_MS)
}

// ---- ESC：与弹窗共用层叠栈，只关最上层 ----
const escId = Symbol('drawer-esc')
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.escClose && escStack[escStack.length - 1] === escId) {
    requestClose()
  }
}
onMounted(() => {
  escStack.push(escId)
  window.addEventListener('keydown', onKeydown)
  // 下一帧再加 open：同一帧内加类，浏览器会把初始态与结束态合并，过渡不触发
  requestAnimationFrame(() => { open.value = true })
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  if (closeTimer) clearTimeout(closeTimer)
  const i = escStack.indexOf(escId)
  if (i >= 0) escStack.splice(i, 1)
})

// ---- 宽度：默认视口 30%，拖过之后按像素记住 ----
function clampWidth(n: number): number {
  const hardMax = Math.max(props.minWidth, Math.min(props.maxWidth, window.innerWidth - 80))
  return Math.min(hardMax, Math.max(props.minWidth, Math.round(n)))
}

// 视口宽做成响应式：没拖过时抽屉跟着窗口一起缩放（比例模式），拖过就固定像素
const viewportW = ref(typeof window === 'undefined' ? 1440 : window.innerWidth)
const savedPx = ref(0)
onMounted(() => {
  const onResize = () => { viewportW.value = window.innerWidth }
  window.addEventListener('resize', onResize)
  onUnmounted(() => window.removeEventListener('resize', onResize))

  if (!props.storageKey) return
  const saved = Number(localStorage.getItem(props.storageKey))
  if (Number.isFinite(saved) && saved > 0) savedPx.value = clampWidth(saved)
})

const width = computed(() => {
  if (savedPx.value) return clampWidth(savedPx.value)
  if (props.width) return clampWidth(props.width)
  return clampWidth(viewportW.value * props.widthRatio)
})

const resizable = computed(() => !!props.storageKey)
const dragging = ref(false)

function startResize(e: MouseEvent) {
  if (!resizable.value) return
  e.preventDefault()
  const startX = e.clientX
  const startW = width.value
  dragging.value = true
  const move = (ev: MouseEvent) => {
    // 抽屉贴右，向左拖 = 变宽
    savedPx.value = clampWidth(startW + (startX - ev.clientX))
  }
  const up = () => {
    dragging.value = false
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
    try {
      localStorage.setItem(props.storageKey, String(savedPx.value))
    } catch { /* 隐私模式忽略 */ }
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}
</script>

<template>
  <Teleport to="body">
    <div class="drawer-host" :class="{ open }">
      <aside class="drawer" :class="{ dragging }" :style="{ '--drawer-w': width + 'px' }">
        <!-- 左边缘拖拽条：只有传了 storageKey 才可调宽 -->
        <div
          v-if="resizable" class="drawer-resize" title="拖动调整宽度"
          @mousedown="startResize"
        ></div>

        <header class="drawer-head">
          <slot name="header">
            <div class="drawer-title">{{ title }}</div>
          </slot>
          <button class="drawer-close" type="button" title="关闭" @click="requestClose">×</button>
        </header>

        <div class="drawer-body">
          <slot />
        </div>

        <div v-if="$slots.actions" class="drawer-actions">
          <slot name="actions" />
        </div>
      </aside>
    </div>
  </Teleport>
</template>

<style scoped>
/* 宿主只负责定位与层叠：不铺底色、不吃点击（pointer-events: none），
   抽屉以外的地方照常可交互——这是「面板」而不是「蒙版弹窗」。 */
.drawer-host {
  position: fixed; inset: 0; z-index: var(--z-modal);
  pointer-events: none;
}
.drawer {
  position: absolute; top: 0; right: 0; bottom: 0;
  width: var(--drawer-w, 420px);
  max-width: 100vw;
  display: flex; flex-direction: column; min-height: 0;
  /* 抽屉被 teleport 到 body，脱离 .d-shell：用根级语义令牌。
     底色用不透明的 --c-bg-screen：--c-bg-raised 在暗色下是半透明叠色，
     整高抽屉用它当底会直接透出下面的表格。 */
  background: var(--c-bg-screen);
  border-left: 1px solid var(--c-border);
  box-shadow: var(--sh-drawer);
  color: var(--c-text);
  pointer-events: auto;
  /* 出场：从右侧滑入 + 轻微提亮；关闭时反向。缓动收尾慢一点，避免"啪"地贴边 */
  transform: translateX(100%);
  opacity: .4;
  transition:
    transform var(--dur-base) var(--ease-standard),
    opacity var(--dur-fast) ease;
  will-change: transform, opacity;
}
.drawer-host.open .drawer { transform: translateX(0); opacity: 1; }
/* 系统偏好减弱动效时只保留最终态 */
@media (prefers-reduced-motion: reduce) {
  .drawer { transition: none; transform: none; opacity: 1; }
}
/* 拖拽中禁用文本选中，避免整页高亮 */
.drawer.dragging { user-select: none; }

.drawer-resize {
  position: absolute; left: -3px; top: 0; bottom: 0; width: 7px;
  cursor: col-resize; z-index: var(--z-local-2);
}
.drawer-resize::after {
  content: ""; position: absolute; left: 3px; top: 50%; transform: translateY(-50%);
  width: 1px; height: 36px; border-radius: var(--r-sm); background: var(--c-border);
  transition: background var(--dur-fast) ease;
}
.drawer-resize:hover::after { background: var(--c-accent); }

.drawer-head {
  flex: none; display: flex; align-items: flex-start; gap: var(--sp-2);
  padding: var(--sp-3) var(--sp-4) var(--sp-3); border-bottom: 1px solid var(--c-border-soft);
}
.drawer-title {
  flex: 1; min-width: 0; font-size: var(--fs-3); font-weight: var(--fw-semibold); line-height: 1.5;
  word-break: break-word;
}
.drawer-close {
  flex: none; width: var(--ctl-sm); height: var(--ctl-sm); border-radius: var(--r-md);
  border: none; background: none; color: var(--c-text-mute);
  font-size: var(--fs-6); line-height: 1; cursor: pointer;
}
.drawer-close:hover { background: var(--c-bg-hover); color: var(--c-text); }

.drawer-body { flex: 1; min-height: 0; overflow: auto; padding: var(--sp-3) var(--sp-4) var(--sp-5); }
.drawer-actions {
  flex: none; display: flex; justify-content: flex-end; gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-4); border-top: 1px solid var(--c-border-soft);
}

/* 窄屏：抽屉铺满，拖拽无意义 */
@media (max-width: 900px) {
  .drawer { width: 100vw; }
  .drawer-resize { display: none; }
}
</style>
