<script setup lang="ts">
// 单行输入框：外观对齐原 .form-input（边框 / 聚焦环 / mono / readonly）。
import { ref } from 'vue'

withDefaults(defineProps<{
  modelValue?: string | number
  type?: string
  placeholder?: string
  readonly?: boolean
  disabled?: boolean
  mono?: boolean
}>(), {
  modelValue: '',
  type: 'text',
  readonly: false,
  disabled: false,
  mono: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const el = ref<HTMLInputElement | null>(null)

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLInputElement).value)
}

// 供父组件通过 ref 聚焦 / 全选（替代原 el-input 的实例方法）
defineExpose({
  focus: () => el.value?.focus(),
  select: () => el.value?.select(),
})
</script>

<template>
  <input
    ref="el"
    class="ui-input"
    :class="{ 'is-mono': mono }"
    :type="type"
    :value="modelValue"
    :placeholder="placeholder"
    :readonly="readonly"
    :disabled="disabled"
    @input="onInput"
  >
</template>

<style scoped>
.ui-input {
  box-sizing: border-box;
  padding: var(--sp-2) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  font-family: inherit;
  font-size: var(--fs-2);
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
  transition: border-color var(--dur-fast), box-shadow var(--dur-fast);
}
.ui-input::placeholder {
  color: var(--c-text-mute);
}
.ui-input:hover:not(:disabled):not(:focus) {
  border-color: color-mix(in srgb, var(--c-text) 18%, transparent);
}
.ui-input:focus {
  outline: none;
  border-color: var(--c-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--c-accent) 14%, transparent);
}
.ui-input[readonly] {
  background: color-mix(in srgb, var(--c-text) 5%, transparent);
  color: var(--c-text-dim);
}
.ui-input:disabled {
  opacity: .55;
  cursor: not-allowed;
}
.ui-input.is-mono {
  font-family: var(--font-mono);
}
</style>
