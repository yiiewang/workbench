<script setup lang="ts">
// 下拉选择：原生 select 的统一样式包装（无 Element Plus 依赖）。
// 传 options 时按原始类型回传值（支持 number）；不传时渲染默认插槽里的 <option>，回传字符串。
type SelectOption = {
  label: string
  value: string | number
  disabled?: boolean
}

const props = withDefaults(defineProps<{
  modelValue?: string | number
  options?: SelectOption[]
  placeholder?: string
  disabled?: boolean
  size?: 'sm' | 'md'
}>(), {
  options: undefined,
  placeholder: '',
  disabled: false,
  size: 'md',
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
  change: [value: string | number]
}>()

function currentValue(): string {
  if (props.modelValue === undefined || props.modelValue === null) return ''
  return String(props.modelValue)
}

function onChange(e: Event) {
  const raw = (e.target as HTMLSelectElement).value
  const found = props.options?.find(o => String(o.value) === raw)
  const value = found ? found.value : raw
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

<template>
  <span class="ui-select-wrap" :class="`ui-select-wrap--${size}`">
    <select
      class="ui-select"
      :value="currentValue()"
      :disabled="disabled"
      @change="onChange"
    >
      <option v-if="placeholder" value="" disabled>{{ placeholder }}</option>
      <template v-if="options">
        <option
          v-for="o in options"
          :key="String(o.value)"
          :value="String(o.value)"
          :disabled="o.disabled"
        >{{ o.label }}</option>
      </template>
      <slot v-else />
    </select>
  </span>
</template>

<style scoped>
.ui-select-wrap {
  position: relative;
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
}
.ui-select-wrap::after {
  content: "";
  position: absolute;
  right: 11px;
  top: 50%;
  margin-top: calc(var(--sp-1) * -1);
  border: 4px solid transparent;
  border-top-color: var(--c-text-mute);
  pointer-events: none;
}
.ui-select {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  appearance: none;
  -webkit-appearance: none;
  padding: var(--sp-2) var(--sp-6) var(--sp-2) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  font-family: inherit;
  font-size: var(--fs-2);
  line-height: 1.4;
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
  cursor: pointer;
  transition: border-color var(--dur-fast), box-shadow var(--dur-fast);
}
.ui-select:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--c-text) 18%, transparent);
}
.ui-select:focus {
  outline: none;
  border-color: var(--c-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--c-accent) 14%, transparent);
}
.ui-select:disabled {
  opacity: .55;
  cursor: not-allowed;
}
.ui-select-wrap--sm .ui-select {
  padding: var(--sp-1) var(--sp-6) var(--sp-1) var(--sp-2);
  font-size: var(--fs-1);
  border-radius: var(--r-sm);
}
</style>
