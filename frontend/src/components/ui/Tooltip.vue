<script setup lang="ts">
// 悬停 / 焦点提示：纯 CSS 触发，不挂全局监听；content 为空或 disabled 时不显示。
withDefaults(defineProps<{
  content?: string
  placement?: 'top' | 'bottom' | 'left' | 'right'
  disabled?: boolean
}>(), {
  content: '',
  placement: 'top',
  disabled: false,
})
</script>

<template>
  <span class="ui-tooltip-wrap" :class="[`ui-tooltip--${placement}`, { 'is-disabled': disabled || !content }]">
    <slot />
    <span v-if="content && !disabled" class="ui-tooltip-bubble" role="tooltip">{{ content }}</span>
  </span>
</template>

<style scoped>
.ui-tooltip-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
}
.ui-tooltip-bubble {
  position: absolute;
  z-index: var(--z-context-menu);
  width: max-content;
  max-width: 260px;
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
  background: var(--c-text);
  color: var(--c-bg-screen);
  font-size: var(--fs-1);
  line-height: 1.5;
  white-space: normal;
  word-break: break-word;
  box-shadow: var(--sh-card);
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transition: opacity var(--dur-fast), visibility var(--dur-fast);
}
.ui-tooltip-wrap:hover .ui-tooltip-bubble,
.ui-tooltip-wrap:focus-within .ui-tooltip-bubble {
  opacity: 1;
  visibility: visible;
}
.ui-tooltip--top .ui-tooltip-bubble {
  bottom: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
}
.ui-tooltip--bottom .ui-tooltip-bubble {
  top: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
}
.ui-tooltip--left .ui-tooltip-bubble {
  right: calc(100% + 6px);
  top: 50%;
  transform: translateY(-50%);
}
.ui-tooltip--right .ui-tooltip-bubble {
  left: calc(100% + 6px);
  top: 50%;
  transform: translateY(-50%);
}
@media (prefers-reduced-motion: reduce) {
  .ui-tooltip-bubble { transition: none; }
}
</style>
