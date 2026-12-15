<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import TabBar from '../components/tab/TabBar.vue'
import Tag from '../components/ui/Tag.vue'
import EditorArea from '../components/editor/EditorArea.vue'
import { dsMode, shareMeta } from '../stores/indexStore'
import { authToken as storeAuthToken } from '../stores/auth'
import { treeStore } from '../composables/useTreeStore'
import { setupIndexApp, exitShareMode } from '../composables/useIndexApp'

const route = useRoute()
setupIndexApp()

// 路由切换：从分享页 /s/:token 切回浏览器路由时重置分享状态并恢复 explore
watch(() => route.path, (path) => {
  if (dsMode.value === 'share' && !path.startsWith('/s/')) {
    exitShareMode()
    if (path === '/file' && storeAuthToken.value) {
      treeStore.loadDir('/').catch(() => {})
    }
    return
  }
}, { flush: 'post' })

// 只读访问页（原型 07）：分享元信息展示在标签栏之上
function formatDateTime(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const expiresLabel = computed(() => formatDateTime(shareMeta.value?.expiresAt || ''))
const bannerText = computed(() => {
  const meta = shareMeta.value
  if (!meta) return ''
  const head = meta.hasPassword ? '此链接已通过密码校验' : '此链接为只读访问'
  return expiresLabel.value ? `${head}，有效期至 ${expiresLabel.value}` : `${head}，长期有效`
})

const accessLabel = computed(() => {
  const meta = shareMeta.value
  if (!meta) return ''
  return meta.maxAccessCount > 0
    ? `访问次数 ${meta.accessCount} / ${meta.maxAccessCount}`
    : `访问次数 ${meta.accessCount}`
})
</script>

<template>
  <!-- 只读分享页顶部信息条（原型 07）：分享对象 + 链接状态 -->
  <div v-if="shareMeta" class="share-hero">
    <div class="ic">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
        <path v-if="shareMeta.isDir" d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>
        <template v-else><path d="M6 2h8l5 5v15H6z"/><path d="M14 2v5h5"/></template>
      </svg>
    </div>
    <div>
      <div class="n">{{ shareMeta.name }}</div>
      <div class="s">{{ shareMeta.isDir ? `${shareMeta.itemCount} 个文件` : '单文件' }} · 只读</div>
    </div>
    <span class="spacer"></span>
    <Tag v-if="shareMeta.hasPassword" tone="info">密码已验证</Tag>
    <Tag>无需登录</Tag>
  </div>
  <div v-if="shareMeta" class="share-banner">
    <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
      <rect x="4" y="10" width="16" height="10" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/>
    </svg>
    <span>{{ bannerText }}</span>
    <span class="spacer"></span>
    <span>{{ accessLabel }}</span>
  </div>

  <!-- Tab 栏（含右上角 Share / Download 操作组） -->
  <TabBar />

  <EditorArea />
</template>
