<script setup lang="ts">
// 加载指示：统一旋转圆环，替代各页自写的 .spinner。
withDefaults(defineProps<{
  size?: 'sm' | 'md' | 'lg'
  label?: string
}>(), {
  size: 'md',
  label: '加载中',
})
</script>

<template>
  <span
    class="ui-spinner"
    :class="`ui-spinner--${size}`"
    role="status"
    :aria-label="label"
  ></span>
</template>

<style scoped>
.ui-spinner {
  display: inline-block;
  flex: none;
  width: var(--icon-16);
  height: var(--icon-16);
  border: 2px solid var(--c-border);
  border-top-color: var(--c-accent);
  border-radius: 50%;
  animation: ui-spin .6s linear infinite;
}
.ui-spinner--sm {
  width: var(--sp-3);
  height: var(--sp-3);
  border-width: 1.5px;
}
.ui-spinner--lg {
  width: var(--icon-24);
  height: var(--icon-24);
  border-width: 2.5px;
}
@keyframes ui-spin {
  to { transform: rotate(360deg); }
}
@media (prefers-reduced-motion: reduce) {
  .ui-spinner { animation-duration: 1.6s; }
}
</style>
