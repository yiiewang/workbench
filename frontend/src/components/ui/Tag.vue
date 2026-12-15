<script setup lang="ts">
// 标签 / 胶囊：收编 .pill 及状态徽标；tone 映射语义令牌，dot 可带状态点。
withDefaults(defineProps<{
  tone?: 'neutral' | 'accent' | 'ok' | 'warn' | 'err' | 'info'
  dot?: boolean
}>(), {
  tone: 'neutral',
  dot: false,
})
</script>

<template>
  <span class="ui-tag" :class="`ui-tag--${tone}`">
    <span v-if="dot" class="ui-tag-dot" aria-hidden="true"></span>
    <slot />
  </span>
</template>

<style scoped>
.ui-tag {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  height: var(--tag-h);
  padding: 0 var(--sp-2);
  border-radius: var(--r-pill);
  border: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--c-text) 4%, transparent);
  font-size: var(--fs-1);
  line-height: 1;
  color: var(--c-text-dim);
  white-space: nowrap;
}
.ui-tag-dot {
  width: 5px;
  height: 5px;
  flex: none;
  border-radius: 50%;
  background: var(--tag-dot-color, currentColor);
}
.ui-tag--accent {
  color: var(--c-accent-text);
  border-color: color-mix(in srgb, var(--c-accent) 30%, transparent);
  background: var(--c-accent-bg);
}
.ui-tag--ok {
  color: var(--c-ok);
  border-color: color-mix(in srgb, var(--c-ok) 30%, transparent);
  background: var(--c-ok-bg);
}
.ui-tag--warn {
  color: var(--c-warn);
  border-color: color-mix(in srgb, var(--c-warn) 30%, transparent);
  background: var(--c-warn-bg);
}
.ui-tag--err {
  color: var(--c-err);
  border-color: color-mix(in srgb, var(--c-err) 32%, transparent);
  background: var(--c-err-bg);
}
.ui-tag--info {
  color: var(--c-info);
  border-color: color-mix(in srgb, var(--c-info) 30%, transparent);
  background: var(--c-info-bg);
}
</style>
