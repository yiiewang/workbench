<script setup lang="ts">
// 开关：role="switch"，受控 modelValue；尺寸与视觉承接桌面弹窗 .switch（30×17）。
withDefaults(defineProps<{
  modelValue?: boolean
  disabled?: boolean
  /** 无障碍名称（无可见 label 时必传） */
  label?: string
}>(), {
  modelValue: false,
  disabled: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()
</script>

<template>
  <button
    class="ui-switch"
    :class="{ on: modelValue }"
    type="button"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    @click="emit('update:modelValue', !modelValue)"
  >
    <span class="ui-switch-thumb" aria-hidden="true"></span>
  </button>
</template>

<style scoped>
.ui-switch {
  position: relative;
  flex: none;
  width: 30px;
  height: 17px;
  padding: 0;
  border: none;
  border-radius: var(--r-pill);
  background: color-mix(in srgb, var(--c-text) 14%, transparent);
  cursor: pointer;
  transition: background var(--dur-fast), box-shadow var(--dur-fast);
}
.ui-switch::after {
  content: "";
  position: absolute;
  top: 2px;
  left: 2px;
  width: 13px;
  height: 13px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--c-text) 75%, transparent);
  transition: left var(--dur-fast), background var(--dur-fast);
}
.ui-switch.on {
  background: var(--c-accent);
  box-shadow: 0 0 12px color-mix(in srgb, var(--c-accent) 50%, transparent);
}
.ui-switch.on::after {
  left: 15px;
  background: var(--c-text-on-accent);
}
.ui-switch:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--c-focus-ring);
}
.ui-switch:disabled {
  opacity: .55;
  cursor: not-allowed;
}
@media (prefers-reduced-motion: reduce) {
  .ui-switch,
  .ui-switch::after { transition: none; }
}
</style>
