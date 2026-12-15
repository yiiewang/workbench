<script setup lang="ts">
// 表单字段：label + 控件插槽 + hint / error 提示行。
defineProps<{
  label?: string
  hint?: string
  error?: string
  /** 与控件 id 关联（label for） */
  for?: string
}>()
</script>

<template>
  <div class="ui-field" :class="{ 'has-error': !!error }">
    <label v-if="label || $slots.label" class="ui-field-label" :for="$props.for">
      <slot name="label">{{ label }}</slot>
    </label>
    <div class="ui-field-control">
      <slot />
    </div>
    <div v-if="error" class="ui-field-error" role="alert">{{ error }}</div>
    <div v-else-if="hint" class="ui-field-hint">{{ hint }}</div>
  </div>
</template>

<style scoped>
.ui-field {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  min-width: 0;
}
.ui-field-label {
  font-size: var(--fs-1);
  font-weight: var(--fw-medium);
  color: var(--c-text-dim);
  line-height: 1.4;
}
.ui-field-control {
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.ui-field-hint,
.ui-field-error {
  font-size: var(--fs-1);
  line-height: 1.55;
}
.ui-field-hint {
  color: var(--c-text-mute);
}
.ui-field-error {
  color: var(--c-err);
}
</style>
