<script setup lang="ts">
// 多行输入框：与 Input 同一套外观，纵向可拉伸。
withDefaults(defineProps<{
  modelValue?: string
  placeholder?: string
  rows?: number
  readonly?: boolean
  disabled?: boolean
  mono?: boolean
}>(), {
  modelValue: '',
  rows: 3,
  readonly: false,
  disabled: false,
  mono: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
}
</script>

<template>
  <textarea
    class="ui-textarea"
    :class="{ 'is-mono': mono }"
    :rows="rows"
    :value="modelValue"
    :placeholder="placeholder"
    :readonly="readonly"
    :disabled="disabled"
    @input="onInput"
  ></textarea>
</template>

<style scoped>
.ui-textarea {
  box-sizing: border-box;
  padding: var(--sp-2) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  font-family: inherit;
  font-size: var(--fs-2);
  line-height: var(--lh-base);
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
  resize: vertical;
  transition: border-color var(--dur-fast), box-shadow var(--dur-fast);
}
.ui-textarea::placeholder {
  color: var(--c-text-mute);
}
.ui-textarea:focus {
  outline: none;
  border-color: var(--c-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--c-accent) 14%, transparent);
}
.ui-textarea[readonly] {
  background: color-mix(in srgb, var(--c-text) 5%, transparent);
  color: var(--c-text-dim);
}
.ui-textarea:disabled {
  opacity: .55;
  cursor: not-allowed;
}
.ui-textarea.is-mono {
  font-family: var(--font-mono);
}
</style>
