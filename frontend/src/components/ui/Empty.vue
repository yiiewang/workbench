<script setup lang="ts">
// 空态：图标（可选）+ 标题 + 说明 + 动作插槽。
withDefaults(defineProps<{
  title?: string
  description?: string
  size?: 'sm' | 'md'
}>(), {
  title: '',
  description: '',
  size: 'md',
})
</script>

<template>
  <div class="ui-empty" :class="`ui-empty--${size}`" role="status">
    <div v-if="$slots.icon" class="ui-empty-icon" aria-hidden="true">
      <slot name="icon" />
    </div>
    <div v-if="title || $slots.default" class="ui-empty-title">
      <slot>{{ title }}</slot>
    </div>
    <div v-if="description" class="ui-empty-desc">{{ description }}</div>
    <div v-if="$slots.actions" class="ui-empty-actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.ui-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--sp-2);
  padding: var(--sp-7) var(--sp-4);
  text-align: center;
  color: var(--c-text-mute);
}
.ui-empty-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin-bottom: var(--sp-1);
  border-radius: var(--r-xl);
  border: 1px solid var(--c-border-soft);
  background: var(--c-bg-sunken);
  color: var(--c-text-mute);
}
.ui-empty-icon :slotted(svg) {
  width: var(--icon-20);
  height: var(--icon-20);
}
.ui-empty-title {
  font-size: var(--fs-4);
  font-weight: var(--fw-semibold);
  color: var(--c-text-dim);
}
.ui-empty-desc {
  max-width: 360px;
  font-size: var(--fs-2);
  line-height: var(--lh-base);
  color: var(--c-text-mute);
}
.ui-empty-actions {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  margin-top: var(--sp-2);
}
.ui-empty--sm {
  padding: var(--sp-5) var(--sp-3);
  gap: var(--sp-1);
}
.ui-empty--sm .ui-empty-title {
  font-size: var(--fs-2);
}
.ui-empty--sm .ui-empty-desc {
  font-size: var(--fs-1);
}
</style>
