<script setup lang="ts">
// 全局 Toast 唯一实现：固定顶部居中、反色表面、2s 自动消失（状态见 composables/useToast.ts）。
import { useToast } from '../../composables/useToast'

const { state } = useToast()
</script>

<template>
  <div
    class="toast"
    :class="[`toast--${state.kind}`, { show: state.visible }]"
    role="status"
    aria-live="polite"
  >{{ state.message }}</div>
</template>

<style scoped>
.toast {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%) translateY(-20px);
  background: var(--toast-bg);
  color: var(--toast-fg);
  padding: var(--sp-2) var(--sp-5);
  border-radius: var(--r-sm);
  font-size: var(--fs-3);
  box-shadow: var(--sh-toast);
  opacity: 0;
  transition: opacity 0.2s, transform 0.2s;
  z-index: var(--z-toast);
  pointer-events: none;
}
.toast.show {
  opacity: 1;
  transform: translateX(-50%) translateY(0);
}
@media (prefers-reduced-motion: reduce) {
  .toast { transition: none; }
}
</style>
