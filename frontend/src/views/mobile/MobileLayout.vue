<script setup lang="ts">
// 移动端专属布局：全屏页面 + 底部导航（无侧栏/抽屉/tab 概念）。
// 功能做减法（友好展示）：首页 / 文件 / AI / Todo / 我的；
// 分享管理、用户管理等复杂功能在移动端不提供（PC 访问）。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { loggedIn, clearAuth } from '../../stores/auth'
import { resetIdentityScopedState } from '../../stores/identityReset'
import { useInboxCenter } from '../../composables/useInboxCenter'

// 未读角标：与桌面提示条 / 活动栏共用同一份轮询
const { unread: inboxUnread } = useInboxCenter()

const router = useRouter()
const route = useRoute()
// 预览页沉浸：不显示底部导航（与原型 v2 一致）
const immersive = computed(() => route.path === '/m/file' || route.path.startsWith('/m/file/'))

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

// 底部导航：平铺 6 项（收件箱随 P3 补齐），不做悬浮球与玻璃胶囊
const navs = [
  { to: '/m', label: '首页', exact: true, icon: '<path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M9 22V12h6v10"/>' },
  { to: '/m/files', label: '文件', icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>' },
  { to: '/m/inbox', label: '收件箱', icon: '<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.45 5.11L2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>' },
  { to: '/m/ai', label: 'AI', icon: '<path d="M12 3v3M12 18v3M3 12h3M18 12h3"/><circle cx="12" cy="12" r="4"/>' },
  { to: '/m/todo', label: '待办', icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>' },
  { to: '/m/profile', label: '我的', icon: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.6-6 8-6s8 2 8 6"/>' },
]

/** 收件箱 tab 的未读角标（其它 tab 不显示） */
function badgeOf(to: string): number {
  return to === '/m/inbox' ? inboxUnread.value : 0
}

function doLogout() {
  clearAuth()
  resetIdentityScopedState()
  router.push('/login')
}
</script>

<template>
<div class="m-app" :style="shellStyle">
  <!-- 页面区 -->
  <main class="m-main">
    <RouterView />
  </main>

  <!-- 底部导航：平铺 5 项，系统原生样式 -->
  <nav v-if="loggedIn && !immersive" class="m-tabbar">
    <RouterLink
      v-for="n in navs"
      :key="n.to"
      :to="n.to"
      class="m-tab"
      :exact-active-class="n.exact ? 'active' : undefined"
      active-class="active"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="n.icon"></svg>
      <span v-if="badgeOf(n.to)" class="m-tab-badge">{{ badgeOf(n.to) > 99 ? '99+' : badgeOf(n.to) }}</span>
      <span>{{ n.label }}</span>
    </RouterLink>
  </nav>

  <!-- 未登录兜底（正常会被路由守卫拦截到 /login） -->
  <nav v-else-if="!immersive" class="m-tabbar solo">
    <button class="m-tab" @click="doLogout">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4M10 17l5-5-5-5M15 12H3"/></svg>
      <span>登录</span>
    </button>
  </nav>

  <!-- 全局悬浮按钮区：与桌面 DefaultLayout 同 id，Markdown 目录等悬浮组件经 Teleport 挂到这里 -->
  <div id="fab-dock" class="fab-dock"></div>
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
  /* 顶部留出状态栏高度：有刘海/灵动岛时取系统安全区；
     桌面预览与安卓（env=0）兜底 12px——此前兜底 24px，加上页面自身内边距，
     内容离屏幕顶边太远（无刘海设备上那 24px 是纯空白）。 */
  padding-top: max(env(safe-area-inset-top, 0), var(--sp-3));
  display: flex;
  flex-direction: column;
  background: var(--c-bg-screen);
}
.m-main {
  position: relative;
  z-index: var(--z-local-1);
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  /* 移动端是手机版式：宽屏（平板/桌面预览）下标尺不跟着拉宽，居中收在手机宽度内，
     否则卡片与固定字号的文字比例会与原型明显不同 */
  width: 100%;
  max-width: 430px;
  margin: 0 auto;
}
/* 底部导航：平铺 5 项，细分隔线 + 安全区 */
.m-tabbar {
  position: relative;
  z-index: var(--z-local-2);
  flex-shrink: 0;
  display: flex;
  align-items: stretch;
  height: calc(50px + env(safe-area-inset-bottom, 0px));
  padding-bottom: env(safe-area-inset-bottom, 0);
  background: var(--skin-glass);
  border-top: 1px solid var(--c-border);
}
.m-tabbar.solo { justify-content: center; }
.m-tabbar.solo .m-tab { flex: none; padding: 0 var(--sp-6); }
.m-tab {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--sp-1);
  color: var(--c-text-mute);
  text-decoration: none;
  font-size: var(--fs-code);
  border: none;
  background: none;
  cursor: pointer;
  padding: var(--sp-1) 0 0;
}
.m-tab svg { width: 24px; height: 24px; }
.m-tab.active { color: var(--c-accent); }
.m-tab { position: relative; }
.m-tab-badge {
  position: absolute; top: 2px; left: 50%; margin-left: var(--sp-1);
  min-width: 15px; height: 15px; padding: 0 var(--sp-1); border-radius: var(--r-md);
  background: var(--c-accent-hot); color: var(--c-text-on-accent); font-size: var(--fs-code); line-height: 15px; text-align: center;
}

/* 悬浮按钮区：fixed 右下角，纵向堆叠，压在底部导航 / 预览页底部状态条之上 */
.fab-dock {
  position: fixed;
  right: 16px;
  bottom: calc(64px + env(safe-area-inset-bottom, 0px));
  z-index: var(--z-local-10);
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--sp-3);
  pointer-events: none; /* 容器不拦截点击，条目恢复 pointer-events */
}
.fab-dock > :deep(*) { pointer-events: auto; }
</style>
