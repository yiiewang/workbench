<script setup lang="ts">
// 基础按钮：全系统唯一按钮实现（docs/11-ui-design-system.md §4）
// 变体：default / primary / secondary / ghost / danger / danger-ghost；尺寸：sm(26) / md(34) / lg(40)
withDefaults(defineProps<{
  variant?: 'default' | 'primary' | 'secondary' | 'ghost' | 'danger' | 'danger-ghost'
  size?: 'sm' | 'md' | 'lg'
  disabled?: boolean
  loading?: boolean
  type?: 'button' | 'submit' | 'reset'
}>(), {
  variant: 'default',
  size: 'md',
  disabled: false,
  loading: false,
  type: 'button',
})
</script>

<template>
  <button
    class="ui-btn"
    :class="[`ui-btn--${variant}`, `ui-btn--${size}`, { 'is-loading': loading }]"
    :type="type"
    :disabled="disabled || loading"
    :aria-busy="loading || undefined"
  >
    <span v-if="loading" class="ui-btn-spinner" aria-hidden="true"></span>
    <slot name="icon" />
    <slot />
  </button>
</template>

<style scoped>
.ui-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--sp-2);
  height: var(--ctl-md);
  padding: 0 var(--sp-4);
  border-radius: var(--r-lg);
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  font-family: inherit;
  line-height: 1;
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-text) 6%, transparent);
  border: 1px solid var(--c-border);
  cursor: pointer;
  white-space: nowrap;
  transition: background var(--dur-fast), border-color var(--dur-fast), color var(--dur-fast), filter var(--dur-fast);
}
.ui-btn:hover:not(:disabled) {
  background: color-mix(in srgb, var(--c-text) 10%, transparent);
  border-color: color-mix(in srgb, var(--c-text) 18%, transparent);
}
.ui-btn:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--c-focus-ring);
}
.ui-btn:disabled {
  opacity: .55;
  cursor: not-allowed;
}
.ui-btn :slotted(svg) {
  width: var(--icon-16);
  height: var(--icon-16);
  flex: none;
}

.ui-btn--sm {
  height: var(--ctl-sm);
  padding: 0 var(--sp-3);
  border-radius: var(--r-md);
  font-size: var(--fs-1);
}
.ui-btn--lg {
  height: var(--ctl-lg);
  padding: 0 var(--sp-4);
  font-size: var(--fs-3);
}

.ui-btn--primary {
  background: var(--c-accent);
  border-color: transparent;
  color: var(--c-text-on-accent);
  box-shadow: 0 8px 20px color-mix(in srgb, var(--c-accent) 30%, transparent);
}
.ui-btn--primary:hover:not(:disabled) {
  background: var(--c-accent);
  border-color: transparent;
  filter: brightness(1.06);
}

.ui-btn--secondary,
.ui-btn--ghost {
  background: transparent;
}

.ui-btn--danger {
  background: var(--c-err-bg);
  border-color: color-mix(in srgb, var(--c-err) 30%, transparent);
  color: var(--c-err);
}
.ui-btn--danger:hover:not(:disabled) {
  background: color-mix(in srgb, var(--c-err) 20%, transparent);
  border-color: color-mix(in srgb, var(--c-err) 45%, transparent);
}

.ui-btn--danger-ghost {
  background: transparent;
  border-color: color-mix(in srgb, var(--c-err) 30%, transparent);
  color: var(--c-err);
}
.ui-btn--danger-ghost:hover:not(:disabled) {
  background: var(--c-err-bg);
  border-color: color-mix(in srgb, var(--c-err) 45%, transparent);
}

.ui-btn-spinner {
  width: 12px;
  height: 12px;
  flex: none;
  border: 2px solid currentColor;
  border-right-color: transparent;
  border-radius: 50%;
  animation: ui-btn-spin .7s linear infinite;
}
@keyframes ui-btn-spin {
  to { transform: rotate(360deg); }
}
@media (prefers-reduced-motion: reduce) {
  .ui-btn { transition: none; }
  .ui-btn-spinner { animation: none; }
}
</style>
