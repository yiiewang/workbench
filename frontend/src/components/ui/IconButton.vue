<script setup lang="ts">
// 图标按钮：必须传 label（同时作为 title 与 aria-label），内联 SVG 走 currentColor。
withDefaults(defineProps<{
  label: string
  size?: 'sm' | 'md'
  disabled?: boolean
  active?: boolean
  /** 无边框透明形态（移动端顶栏 / 面板工具按钮） */
  plain?: boolean
}>(), {
  size: 'md',
  disabled: false,
  active: false,
  plain: false,
})
</script>

<template>
  <button
    class="ui-icon-btn"
    :class="[`ui-icon-btn--${size}`, { active, 'ui-icon-btn--plain': plain }]"
    type="button"
    :title="label"
    :aria-label="label"
    :aria-pressed="active || undefined"
    :disabled="disabled"
  >
    <slot />
  </button>
</template>

<style scoped>
.ui-icon-btn {
  width: 32px;
  height: 32px;
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: color-mix(in srgb, var(--c-text) 4.5%, transparent);
  color: var(--c-text-dim);
  cursor: pointer;
  transition: background var(--dur-fast), color var(--dur-fast), border-color var(--dur-fast);
}
.ui-icon-btn:hover:not(:disabled) {
  background: color-mix(in srgb, var(--c-text) 8%, transparent);
  border-color: color-mix(in srgb, var(--c-text) 18%, transparent);
  color: var(--c-text);
}
.ui-icon-btn--plain {
  border-color: transparent;
  background: transparent;
}
.ui-icon-btn--plain:hover:not(:disabled) {
  border-color: transparent;
  background: var(--c-bg-hover);
}
.ui-icon-btn.active {
  color: var(--c-accent-text);
  border-color: color-mix(in srgb, var(--c-accent) 35%, transparent);
  background: var(--c-accent-bg);
}
.ui-icon-btn:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--c-focus-ring);
}
.ui-icon-btn:disabled {
  opacity: .5;
  cursor: default;
}
.ui-icon-btn--sm {
  width: 24px;
  height: 24px;
  border-radius: var(--r-md);
}
.ui-icon-btn :slotted(svg) {
  width: var(--icon-16);
  height: var(--icon-16);
}
</style>
