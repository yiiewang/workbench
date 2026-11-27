<script setup lang="ts">
// 移动端专属布局：全屏页面 + 底部导航（无侧栏/抽屉/tab 概念）。
// 功能做减法（友好展示）：首页 / 文件 / AI / Todo / 我的；
// 分享管理、用户管理等复杂功能在移动端不提供（PC 访问）。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { loggedIn, clearAuth } from '../../stores/auth'
import { resetIdentityScopedState } from '../../stores/identityReset'

const router = useRouter()
const route = useRoute()

// iOS 软键盘弹起时只压缩视觉视口（visualViewport），布局视口与 100vh/100dvh 都不变，
// 于是固定的整屏布局被顶偏、底部导航悬在半空、中间留白。
// 这里把应用壳钉到视觉视口上：高度取 vv.height、上边距取 vv.offsetTop（Safari 会平移视觉视口）。
const shellStyle = ref<Record<string, string>>({})
// 判定键盘已弹起的遮挡阈值（横屏键盘约 160px，留出余量避免地址栏抖动误判）
const KB_THRESHOLD = 100
let rafId = 0

function syncVisualViewport() {
  const vv = window.visualViewport
  if (!vv) return
  // 双指缩放时可视区变小属正常缩放手感，不参与布局，保持原来的满屏行为
  if (vv.scale > 1.05) {
    shellStyle.value = {}
    return
  }
  // 被遮挡高度：iOS 键盘只压缩视觉视口（innerHeight 不变），差值即键盘高度；
  // 安卓 Chrome 会同时压缩布局视口，差值为 0，交给 CSS 100% 即可，无需干预。
  const covered = window.innerHeight - vv.height - vv.offsetTop
  if (covered < KB_THRESHOLD) {
    shellStyle.value = {}
    return
  }
  shellStyle.value = {
    height: `${Math.round(vv.height)}px`,
    top: `${Math.round(vv.offsetTop)}px`,
  }
}

// resize/scroll 在键盘动画期间高频触发，合并到一帧里更新
function scheduleSync() {
  if (rafId) return
  rafId = requestAnimationFrame(() => {
    rafId = 0
    syncVisualViewport()
  })
}

onMounted(() => {
  const vv = window.visualViewport
  if (!vv) return
  syncVisualViewport()
  vv.addEventListener('resize', scheduleSync)
  vv.addEventListener('scroll', scheduleSync)
})

onBeforeUnmount(() => {
  const vv = window.visualViewport
  if (rafId) cancelAnimationFrame(rafId)
  vv?.removeEventListener('resize', scheduleSync)
  vv?.removeEventListener('scroll', scheduleSync)
})

// 底部导航定义：AI 居中做成悬浮球，左右各两项
const navsLeft = [
  { to: '/m', label: '首页', exact: true, icon: '<path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M9 22V12h6v10"/>' },
  { to: '/m/files', label: '文件', icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>' },
]
const navsRight = [
  { to: '/m/todo', label: '待办', icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>' },
  { to: '/m/profile', label: '我的', icon: '<path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>' },
]
const aiActive = computed(() => route.path.startsWith('/m/ai'))

function doLogout() {
  clearAuth()
  resetIdentityScopedState()
  router.push('/login')
}
</script>

<template>
<div class="m-app" :style="shellStyle">
  <!-- 极光背景：固定外壳内的装饰层，不参与交互 -->
  <div class="m-aurora" aria-hidden="true"><i></i><i></i><i></i><i></i></div>

  <!-- 页面区 -->
  <main class="m-main">
    <RouterView />
  </main>

  <!-- 底部导航：悬浮玻璃胶囊，AI 居中悬浮球 -->
  <nav v-if="loggedIn" class="m-tabbar">
    <RouterLink
      v-for="n in navsLeft"
      :key="n.to"
      :to="n.to"
      class="m-tab"
      :exact-active-class="n.exact ? 'active' : undefined"
      active-class="active"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="n.icon"></svg>
      <span>{{ n.label }}</span>
    </RouterLink>

    <RouterLink to="/m/ai" class="m-tab-ai" :class="{ active: aiActive }" title="AI 助手">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/></svg>
    </RouterLink>

    <RouterLink
      v-for="n in navsRight"
      :key="n.to"
      :to="n.to"
      class="m-tab"
      active-class="active"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="n.icon"></svg>
      <span>{{ n.label }}</span>
    </RouterLink>
  </nav>

  <!-- 未登录兜底（正常会被路由守卫拦截到 /login） -->
  <nav v-else class="m-tabbar solo">
    <button class="m-tab" @click="doLogout">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4M10 17l5-5-5-5M15 12H3"/></svg>
      <span>登录</span>
    </button>
  </nav>
</div>
</template>

<style scoped>
.m-app {
  /* 固定定位脱离文档流：iOS 聚焦输入框会滚动布局视口，只有 fixed 外壳配合
     visualViewport 给出的内联 height/top 才能始终贴合当前可视区（见脚本 syncVisualViewport） */
  position: fixed;
  left: 0;
  right: 0;
  top: 0;
  height: 100%;
  padding-top: env(safe-area-inset-top, 0px);
  display: flex;
  flex-direction: column;
  background: var(--bg);
}
/* 极光背景层：紫/青/粉三团模糊光斑，给玻璃卡片提供色彩底 */
.m-aurora {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 0;
}
.m-aurora i {
  position: absolute;
  display: block;
  border-radius: 50%;
  filter: blur(64px);
}
.m-aurora i:nth-child(1) { width: 360px; height: 360px; top: -90px; left: -90px; background: #6d4dff; opacity: .5; }
.m-aurora i:nth-child(2) { width: 320px; height: 320px; bottom: 40px; right: -110px; background: #1fb6d8; opacity: .3; }
.m-aurora i:nth-child(3) { width: 300px; height: 300px; bottom: -110px; left: -40px; background: #ff4d9d; opacity: .22; }
.m-aurora i:nth-child(4) { width: 220px; height: 220px; top: 240px; right: -60px; background: #7c5cff; opacity: .2; }

.m-main {
  position: relative;
  z-index: 1;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
}
/* 底部导航：悬浮玻璃胶囊（AI 居中悬浮球），留出安全区 */
.m-tabbar {
  position: relative;
  z-index: 2;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-around;
  height: 66px;
  margin: 0 14px calc(12px + env(safe-area-inset-bottom, 0px));
  padding: 0 4px;
  border-radius: 24px;
  background: rgba(16, 18, 30, .72);
  border: 1px solid rgba(255, 255, 255, .1);
  -webkit-backdrop-filter: blur(26px) saturate(150%);
  backdrop-filter: blur(26px) saturate(150%);
  box-shadow: 0 14px 34px rgba(0, 0, 0, .5), 0 0 24px rgba(124, 92, 255, .12);
}
.m-tabbar.solo { justify-content: center; }
.m-tabbar.solo .m-tab { flex: none; padding: 0 20px; }
.m-tab {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  height: 100%;
  color: var(--text-muted);
  text-decoration: none;
  font-size: 9.5px;
  border: none;
  background: none;
  cursor: pointer;
  padding: 0;
}
.m-tab svg { width: 21px; height: 21px; }
.m-tab.active { color: #fff; }
.m-tab.active svg { filter: drop-shadow(0 0 9px rgba(124, 92, 255, .85)); }
.m-tab-ai {
  flex: none;
  width: 56px;
  height: 56px;
  margin-top: -24px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  background: var(--grad);
  box-shadow: 0 10px 26px rgba(124, 92, 255, .55), 0 0 0 5px rgba(10, 11, 19, .9);
}
.m-tab-ai svg { width: 26px; height: 26px; }
.m-tab-ai.active {
  box-shadow: 0 10px 26px rgba(124, 92, 255, .7), 0 0 0 5px rgba(10, 11, 19, .9), 0 0 34px rgba(34, 211, 238, .5);
}
</style>
