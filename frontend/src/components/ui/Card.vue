<script setup lang="ts">
// 卡片外壳：标题 / 工具区 / 内容 / 底部插槽；表面与边框全部取语义令牌。
withDefaults(defineProps<{
  title?: string
  /** 根元素标签（默认 section，可用 article / div 等） */
  as?: string
}>(), {
  as: 'section',
})
</script>

<template>
  <component :is="as" class="ui-card">
    <header v-if="title || $slots.header || $slots.actions" class="ui-card-head">
      <slot name="header">
        <div class="ui-card-title">{{ title }}</div>
      </slot>
      <div v-if="$slots.actions" class="ui-card-actions">
        <slot name="actions" />
      </div>
    </header>
    <div class="ui-card-body">
      <slot />
    </div>
    <footer v-if="$slots.footer" class="ui-card-foot">
      <slot name="footer" />
    </footer>
  </component>
</template>

<style scoped>
.ui-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--c-bg-raised);
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  overflow: hidden;
}
.ui-card-head {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-3) var(--sp-4);
  border-bottom: 1px solid var(--c-border-soft);
}
.ui-card-title {
  flex: 1;
  min-width: 0;
  font-size: var(--fs-4);
  font-weight: var(--fw-semibold);
  color: var(--c-text);
}
.ui-card-actions {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--sp-2);
}
.ui-card-body {
  flex: 1;
  min-height: 0;
  padding: var(--sp-4);
}
.ui-card-foot {
  flex: none;
  padding: var(--sp-3) var(--sp-4);
  border-top: 1px solid var(--c-border-soft);
  background: var(--c-bg-sunken);
}
</style>
