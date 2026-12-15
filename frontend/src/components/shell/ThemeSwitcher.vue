<script setup lang="ts">
// 主题切换入口：只改 <html data-theme / data-color-scheme>，热切主题与明暗偏好。
import { ref } from 'vue'
import Segmented from '../ui/Segmented.vue'
import {
  THEMES, applyTheme, getStoredTheme, getStoredScheme,
  type ThemeId, type ColorSchemePref,
} from '../../styles/themes/registry'

const theme = ref<ThemeId>(getStoredTheme())
const scheme = ref<ColorSchemePref>(getStoredScheme())

const themeOptions = THEMES.map(t => ({ label: t.name, value: t.id }))
const schemeOptions = [
  { label: '自动', value: 'auto' },
  { label: '浅色', value: 'light' },
  { label: '深色', value: 'dark' },
]

function onTheme(v: string | number) {
  theme.value = String(v) as ThemeId
  applyTheme(theme.value, scheme.value)
}
function onScheme(v: string | number) {
  scheme.value = String(v) as ColorSchemePref
  applyTheme(theme.value, scheme.value)
}
</script>

<template>
  <div class="theme-switcher">
    <div class="theme-row">
      <span class="theme-label">主题</span>
      <Segmented
        size="sm"
        :model-value="theme"
        :options="themeOptions"
        aria-label="主题"
        @update:model-value="onTheme"
      />
    </div>
    <div class="theme-row">
      <span class="theme-label">外观</span>
      <Segmented
        size="sm"
        :model-value="scheme"
        :options="schemeOptions"
        aria-label="外观"
        @update:model-value="onScheme"
      />
    </div>
  </div>
</template>

<style scoped>
.theme-switcher {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  margin-top: var(--sp-3);
  padding-top: var(--sp-3);
  border-top: 1px solid var(--c-border-soft);
}
.theme-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
}
.theme-label {
  font-size: var(--fs-1);
  color: var(--c-text-dim);
}
</style>
