<script setup lang="ts">
// 分段切换：替代 .td-seg / 侧栏分段导航等按钮组；受控 modelValue。
type SegmentedOption = {
  label: string
  value: string | number
  disabled?: boolean
  /** 可选计数角标（筛选类分段） */
  badge?: string | number
}

withDefaults(defineProps<{
  modelValue?: string | number
  options: SegmentedOption[]
  size?: 'sm' | 'md'
  /** 通栏等分（移动端筛选 / 侧栏分段） */
  block?: boolean
}>(), {
  modelValue: undefined,
  size: 'md',
  block: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
}>()
</script>

<template>
  <div
    class="ui-segmented"
    :class="[`ui-segmented--${size}`, { 'ui-segmented--block': block }]"
    role="group"
  >
    <button
      v-for="o in options"
      :key="String(o.value)"
      class="ui-segmented-item"
      :class="{ on: o.value === modelValue }"
      type="button"
      :disabled="o.disabled"
      :aria-pressed="o.value === modelValue"
      @click="emit('update:modelValue', o.value)"
    >
      <span>{{ o.label }}</span>
      <span v-if="o.badge !== undefined" class="ui-segmented-badge">{{ o.badge }}</span>
    </button>
  </div>
</template>

<style scoped>
.ui-segmented {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  padding: var(--sp-1);
  flex: none;
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: color-mix(in srgb, var(--c-text) 4.5%, transparent);
}
.ui-segmented-item {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  padding: var(--sp-2) var(--sp-3);
  border: none;
  border-radius: var(--r-md);
  background: none;
  font-family: inherit;
  font-size: var(--fs-1);
  line-height: 1.3;
  color: var(--c-text-mute);
  cursor: pointer;
  white-space: nowrap;
  transition: background var(--dur-fast), color var(--dur-fast);
}
.ui-segmented-item:hover:not(:disabled):not(.on) {
  color: var(--c-text);
}
.ui-segmented-item.on {
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-accent) 28%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c-accent) 42%, transparent);
}
.ui-segmented-item:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--c-focus-ring);
}
.ui-segmented-item:disabled {
  opacity: .45;
  cursor: not-allowed;
}
.ui-segmented--sm .ui-segmented-item {
  padding: var(--sp-1) var(--sp-2);
  font-size: var(--fs-1);
}
.ui-segmented-badge {
  font-family: var(--font-mono);
  font-size: var(--fs-code);
  line-height: 1.4;
  padding: 0 var(--sp-1);
  border-radius: var(--r-md);
  background: var(--c-bg-sunken);
  color: var(--c-text-mute);
}
.ui-segmented-item.on .ui-segmented-badge {
  background: var(--c-bg-active);
  color: var(--c-accent);
}
.ui-segmented--block {
  display: flex;
  width: 100%;
}
.ui-segmented--block .ui-segmented-item {
  flex: 1;
}
</style>
