<script setup lang="ts">
import Tag from '../ui/Tag.vue'
// Shares sidebar: reactive list of shares, no DOM manipulation
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'
import { sharesRevision } from '../../composables/useShare'
import { authToken } from '../../stores/auth'
import { showToast, copyToClipboard } from '../../lib/common'
import * as shareApi from '../../api/share'
import type { ShareItem } from '../../api/share'
import { confirmAction } from '../../lib/confirm'

const shares = ref<ShareItem[]>([])

// 创建/撤销分享后由 useShare 递增版本号，触发列表刷新
watch(sharesRevision, () => { loadShares() })

const shareCount = computed(() => shares.value.length)

// 向 layout 的 sidebar-header 注入分享数量 badge
const header = injectSidebarHeader()
watch(shareCount, (v) => {
  if (header) header.badge = v ? String(v) : ''
}, { immediate: true })

async function loadShares() {
  if (!authToken.value) return
  try {
    const data = await shareApi.listShares()
    shares.value = data.shares || []
  } catch (err) {
    console.error('load shares failed', err)
  }
}

function formatShareText(token: string, remark: string) {
  const url = window.location.origin + '/s/' + token
  let text = 'Link: ' + url
  try {
    const pwd = localStorage.getItem('share_pwd_' + token)
    if (pwd) text += '\nPassword: ' + pwd
  } catch {}
  if (remark) text += '\nRemark: ' + remark
  return text
}

function onCopyShare(token: string, remark: string) {
  copyToClipboard(formatShareText(token, remark))
  showToast('Link copied')
}

async function onDeleteShare(id: string) {
  const ok = await confirmAction({
    title: 'Revoke share',
    message: 'Revoke this share? The link will stop working immediately.',
    confirmText: 'Revoke',
    danger: true,
  })
  if (!ok) return
  try {
    await shareApi.deleteShare(id)
    showToast('Share revoked')
    loadShares()
  } catch (err: any) {
    showToast('Revoke failed: ' + (err.msg || err.message))
  }
}

// ---- 卡片信息（原型 .share-sitem）：有效期 / 访问量 / 是否用尽 ----
function expired(s: ShareItem): boolean {
  if (!s.expiresAt) return false
  const t = new Date(s.expiresAt).getTime()
  return !!t && t < Date.now()
}

function expiryText(s: ShareItem): string {
  if (!s.expiresAt) return '永久有效'
  const t = new Date(s.expiresAt).getTime()
  if (!t) return '永久有效'
  const days = Math.ceil((t - Date.now()) / 86400000)
  if (days < 0) return '已过期'
  if (days === 0) return '今天过期'
  return `${days} 天后过期`
}

function exhausted(s: ShareItem): boolean {
  return (s.maxAccessCount > 0 && s.accessCount >= s.maxAccessCount) || expired(s)
}

function accessText(s: ShareItem): string {
  return s.maxAccessCount > 0 ? `${s.accessCount} / ${s.maxAccessCount} 次` : `${s.accessCount} 次访问`
}

onMounted(() => {
  if (authToken.value) loadShares()
})

onUnmounted(() => {
  if (header) header.badge = ''
})
</script>

<template>
  <div v-if="!shares.length" class="share-empty">还没有分享链接</div>
  <div
    v-for="s in shares"
    :key="s.id"
    class="share-sitem"
    :class="{ exhausted: exhausted(s) }"
  >
    <div class="p" :title="s.resourcePath">{{ s.resourcePath }}</div>
    <div v-if="s.remark" class="rm" :title="s.remark">{{ s.remark }}</div>
    <div class="m">
      <Tag :tone="s.hasPassword ? 'info' : 'neutral'">{{ s.hasPassword ? '密码' : '无密码' }}</Tag>
      <Tag v-if="!exhausted(s)">{{ expiryText(s) }}</Tag>
      <Tag :tone="exhausted(s) ? 'err' : 'neutral'">
        {{ exhausted(s) ? '次数已用尽' : accessText(s) }}
      </Tag>
    </div>
    <div class="acts">
      <button class="act" type="button" @click="onCopyShare(s.token, s.remark)">复制链接</button>
      <button class="act warn" type="button" @click="onDeleteShare(s.id)">撤销</button>
    </div>
  </div>
</template>
