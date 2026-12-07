<script setup lang="ts">
// 页面头部统一外壳（原型 .topbar）：标题 + 说明 + 右侧操作区。
// 具体尺寸/字号收在 styles/desktop.css 的 .page-head，各页面不再各自维护一套。
defineProps<{
  title: string
  subtitle?: string
}>()
</script>

<template>
  <div class="page-head">
    <div class="ttl">{{ title }}</div>
    <div v-if="subtitle" class="crumbs" :title="subtitle">{{ subtitle }}</div>
    <!-- 操作区整体成组：窄屏（平板）空间不足时整组换行，而不是各自被压窄 -->
    <div class="acts"><slot /></div>
  </div>
</template>
