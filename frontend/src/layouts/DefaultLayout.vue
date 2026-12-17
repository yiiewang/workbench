<script setup lang="ts">
// 应用外壳布局：activity-bar + sidebar + resizer + main。
// 仅包裹需要应用界面的路由；/login 等独立页面不走此布局。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { KeepAlivePageBoundary, getPageComponentCacheKey } from '../living-pet/awareness/KeepAlivePageBoundary'
import { dsMode, shareRootPath, activeTabPath } from '../stores/indexStore'
import { resetIdentityScopedState } from '../stores/identityReset'
import {
  loggedIn, currentUser, canManageUsers, clearAuth,
  orgs, currentOrgId, switchOrg, hasFeature,
} from '../stores/auth'
import { useSidebarResize } from '../composables/useSidebarResize'
import { useSidebarHeader } from '../composables/useSidebarHeader'
import { useInboxCenter } from '../composables/useInboxCenter'
import FileContextMenu from '../components/menu/FileContextMenu.vue'
import PromptModal from '../components/modal/PromptModal.vue'
import AiChat from '../components/ai/AiChat.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import Button from '../components/ui/Button.vue'
import ThemeSwitcher from '../components/shell/ThemeSwitcher.vue'

const {
  sidebarWidth, collapsed, resizerActive,
  onResizerMouseDown, toggle: toggleSidebar,
} = useSidebarResize()

const route = useRoute()
const router = useRouter()

// 侧栏统一 header/body 外壳（见 template 中 .sidebar-header / .sidebar-body）。
// header 状态由各侧栏组件注入后更新 badge（动态徽标）。
const header = useSidebarHeader()

// 侧栏标题：默认取自路由 meta.sidebarTitle；分享模式动态显示 SHARED: basename；
// /file 侧栏切到 MY SHARES Tab 时由 query 覆盖标题
const isSharesTab = computed(() => route.path === '/file' && route.query.tab === 'shares')

const sidebarTitle = computed(() => {
  if (dsMode.value === 'share') {
    const root = shareRootPath.value
    if (!root || root === '/') return 'SHARED'
    const basename = root.split('/').filter(Boolean).pop() || root
    return 'SHARED: ' + basename
  }
  if (isSharesTab.value) return 'MY SHARES'
  return (route.meta.sidebarTitle as string) || ''
})

// 未读数：与全局提示条、首页铃铛共用同一个单例，轮询只起一份
const { unread: inboxUnread } = useInboxCenter()

const isHomeActive = computed(() => route.path === '/')
// 审计已并入收件箱页的页签：/audit 仍算这个入口（旧链接会重定向）
const isInboxActive = computed(() => route.path === '/inbox' || route.path === '/audit')
const isExplorerActive = computed(() =>
  route.path === '/file' || route.path.startsWith('/s/')
)
const isTodoActive = computed(() => route.path === '/todo')
// 运行证据页（/runs/:id）归属定时任务，活动栏保持高亮
const isJobsActive = computed(() => route.path === '/jobs' || route.path === '/runs' || route.path.startsWith('/runs/'))

const isAdminActive = computed(() => route.path === '/admin')

// 首页（/）无侧栏：隐藏 sidebar/resizer/toggle，主区域占满
const hideSidebar = computed(() => route.meta.hideSidebar === true)
const sidebarHidden = computed(() =>
  hideSidebar.value || (dsMode.value === 'share' && !shareRootPath.value)
)

// 侧栏底部提示：文件树 / 分享列表 / 只读分享三种文案
const showSideNote = computed(() =>
  !sidebarHidden.value && (dsMode.value === 'share' || route.path === '/file')
)

// 折叠按钮 left 位置：activity-bar(48px) + sidebar 宽度 - 按钮一半宽度(6px)。
// 分享模式无 activity-bar，偏移 0；折叠态 sidebar 宽度算 0。
// 下限钳制 0：分享模式折叠时算出 -6px，按钮左半边会被视口左缘裁掉。
// Rail 宽度与 styles/desktop.css 的 `.d-shell .activity-bar { width: 76px }` 保持一致
const ACTIVITY_BAR_W = 76
const TOGGLE_BTN_HALF = 6
const toggleBtnLeft = computed(() => {
  // 移动端 activity-bar 转底部导航（不占左侧），偏移 0；分享模式同
  const activityBarW = (dsMode.value === 'share' || isMobileLayout.value) ? 0 : ACTIVITY_BAR_W
  const sidebarW = collapsed.value ? 0 : sidebarWidth.value
  return Math.max(0, activityBarW + sidebarW - TOGGLE_BTN_HALF)
})

// AI 入口（移动端底部导航）：打开 AI 对话面板（AiChat 监听 workbench:ai-open）
function handleAiClick() {
  window.dispatchEvent(new CustomEvent('workbench:ai-open'))
}

// 移动端抽屉侧栏（≤900px，见 style.css media query）：打开时显示遮罩，点遮罩收起。
// 桌面端不受影响（isMobileLayout false 时遮罩不渲染）。
const isMobileLayout = ref(false)
let mobileMq: MediaQueryList | null = null
function onMobileMqChange() {
  isMobileLayout.value = !!mobileMq?.matches
}
// AiChat 通过 Teleport 挂到 #fab-dock；该节点由本组件渲染，父级挂载前尚不在文档里，
// 所以等 onMounted 之后再挂载 AiChat，否则 Teleport 目标解析失败，AI 入口不会出现。
const dockReady = ref(false)
onMounted(() => {
  dockReady.value = true
  if (typeof window.matchMedia === 'function') {
    mobileMq = window.matchMedia('(max-width: 900px)')
    onMobileMqChange()
    mobileMq.addEventListener('change', onMobileMqChange)
  }
})
onUnmounted(() => {
  mobileMq?.removeEventListener('change', onMobileMqChange)
})

// 选中文件（打开 tab）时收起移动端抽屉，让内容区可见
watch(activeTabPath, (p) => {
  if (isMobileLayout.value && p && !collapsed.value) toggleSidebar()
})

// 移动端点底部导航项时展开对应侧栏抽屉（折叠按钮已隐藏，这是抽屉的展开入口）。
// 只在抽屉收起时展开（已在浏览内容时不打扰），首页等无侧栏页面跳过。
function ensureMobileDrawer() {
  if (isMobileLayout.value && !sidebarHidden.value && collapsed.value) toggleSidebar()
}

function handleHomeClick() { router.push('/') }
function handleInboxClick() { router.push('/inbox'); ensureMobileDrawer() }
function handleExplorerClick() { router.push('/file'); ensureMobileDrawer() }
function handleTodoClick() { router.push('/todo'); ensureMobileDrawer() }
function handleJobsClick() { router.push('/jobs'); ensureMobileDrawer() }

function handleAdminClick() { router.push('/admin'); ensureMobileDrawer() }

const userInitial = computed(() => (currentUser.value?.userName || '?').charAt(0).toUpperCase())

// 用户信息弹窗显隐
const showUserMenu = ref(false)

// 已登录 → 点击用户图标弹出用户信息面板；未登录 → 跳登录页
function onUserClick() {
  if (loggedIn.value) {
    showUserMenu.value = true
  } else {
    router.push('/login?redirect=' + encodeURIComponent(route.fullPath))
  }
}

// 退出登录
function doLogout() {
  showUserMenu.value = false
  clearAuth()
  // 清理上一身份的内存单例（树缓存/tab/todo），防止换账号登录后残留
  resetIdentityScopedState()
  router.push('/login')
}

// 切换组织：更新本地组织上下文 + 功能集合
async function onSwitchOrg(orgId: number) {
  await switchOrg(orgId)
  // 组织切换 = 身份上下文变化：清理旧组织的树缓存/todo 状态
  resetIdentityScopedState()
  // 组织切换后回到文件浏览器（新组织的文件树需重新加载）
  if (route.path !== '/file') router.push('/file')
}
</script>

<template>
<div class="d-shell">
  <div class="d-body">
<!-- Activity Bar（桌面竖条 / 移动端底部导航） -->
<div v-show="dsMode !== 'share'" class="activity-bar">
  <div class="rail-logo">W</div>
  <div class="activity-item" :class="{ active: isHomeActive }" title="功能首页" @click="handleHomeClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M9 22V12h6v10"/></svg>
    <span class="activity-label">首页</span>
  </div>
  <div v-if="hasFeature('file')" class="activity-item" :class="{ active: isExplorerActive }" title="文件浏览器" @click="handleExplorerClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
    <span class="activity-label">文件</span>
  </div>
  <div v-if="hasFeature('todo')" class="activity-item" :class="{ active: isTodoActive }" title="Todo 看板" @click="handleTodoClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/></svg>
    <span class="activity-label">Todo</span>
  </div>
  <div v-if="loggedIn" class="activity-item" :class="{ active: isJobsActive }" title="定时任务" @click="handleJobsClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 3"/></svg>
    <span class="activity-label">定时</span>
  </div>
  <!-- 收件箱放在「定时」之后：与原「审计」入口同一位置，保持活动栏顺序不变 -->
  <div v-if="loggedIn" class="activity-item inbox-only" :class="{ active: isInboxActive }" title="收件箱" @click="handleInboxClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.45 5.11L2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>
    <span v-if="inboxUnread" class="activity-badge">{{ inboxUnread > 99 ? '99+' : inboxUnread }}</span>
    <span class="activity-label">收件箱</span>
  </div>
  <div v-if="canManageUsers" class="activity-item" :class="{ active: isAdminActive }" title="用户管理" @click="handleAdminClick">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>
    <span class="activity-label">管理</span>
  </div>
  <!-- AI 入口：仅移动端显示（桌面端用右下角悬浮按钮），点击打开 AI 对话面板 -->
  <div
    v-if="loggedIn"
    class="activity-item activity-ai mobile-only"
    title="AI 助手"
    @click="handleAiClick"
  >
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
      <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9z"/>
    </svg>
    <span class="activity-label">AI</span>
  </div>
  <div class="activity-divider"></div>
  <!-- 用户图标：已登录显示头像（点击弹出用户信息），未登录显示登录图标（跳转登录页） -->
  <div class="activity-item activity-user" :title="loggedIn ? currentUser?.userName : '登录'" @click="onUserClick">
    <svg v-if="!loggedIn" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
      <circle cx="12" cy="7" r="4"/>
    </svg>
    <div v-else class="user-badge">{{ (currentUser?.userName || '?').charAt(0).toUpperCase() }}</div>
    <span class="activity-label">{{ loggedIn ? '我的' : '登录' }}</span>
  </div>
</div>

<!-- 移动端抽屉遮罩：≤900px 且抽屉展开时显示，点击收起（桌面端 isMobileLayout=false 不渲染） -->
<div
  v-if="isMobileLayout && !collapsed && !sidebarHidden"
  class="sidebar-mask"
  @click="toggleSidebar"
></div>

<div class="sidebar" :style="{ '--sb-w': sidebarWidth + 'px' }" :class="{ collapsed: collapsed, resizing: resizerActive }" v-show="!sidebarHidden">
  <div class="sidebar-header">
    <span class="sidebar-title">{{ sidebarTitle }}</span>
    <span v-if="header.badge" class="sidebar-badge">{{ header.badge }}</span>
    <span v-else-if="dsMode === 'share'" class="sidebar-badge">只读</span>
    <span class="spacer"></span>
    <!-- 侧栏头部操作区：各侧栏组件通过 Teleport 注入图标按钮（如上传 / 刷新） -->
    <div id="sidebar-head-actions" class="sidebar-head-actions"></div>
    <!-- 移动端抽屉关闭按钮：桌面隐藏（桌面用悬浮 toggle），仅抽屉展开时显示 -->
    <button class="sidebar-close" title="Close sidebar" @click="toggleSidebar">&times;</button>
  </div>
  <div class="sidebar-body">
    <RouterView name="sidebar" />
  </div>
  <!-- 侧栏底部提示（原型 04 / 06 / 07 side-foot）：不参与内容滚动 -->
  <div v-if="showSideNote" class="side-foot">
    <div v-if="dsMode === 'share'" class="side-note readonly">只读访问 · 不含上传 / 右键 / AI</div>
    <div v-else-if="isSharesTab" class="side-note">密码错误 5 次 / 5 分钟限流<br>撤销链接立即失效，不可恢复</div>
    <div v-else class="side-note">右键文件可 分享 / 重命名 / 删除</div>
  </div>
</div>
<div
  v-if="!collapsed && !sidebarHidden"
  class="resizer"
  :class="{ active: resizerActive }"
  @mousedown="onResizerMouseDown"
></div>
<!-- 悬浮折叠/展开按钮：作为 #app 子元素绝对定位，避免被 sidebar overflow:hidden 裁剪。
     left = sidebar 宽度（折叠态 0）+ activity-bar 偏移（48px，分享模式无 activity-bar 为 0） -->
<button
  v-if="!sidebarHidden"
  class="sidebar-toggle"
  :class="{ collapsed: collapsed }"
  :style="{ left: toggleBtnLeft + 'px' }"
  @click="toggleSidebar"
  :title="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
>
  <svg width="6" height="10" viewBox="0 0 6 10" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
    <path :d="collapsed ? 'M1 1L5 5L1 9' : 'M5 1L1 5L5 9'" />
  </svg>
</button>

<!-- 全局悬浮按钮区（fab-dock）：右下角统一容器，悬浮组件（Markdown 目录、AI 助手）
     通过 Teleport 挂入，由 dock 统一布局叠放，组件间互不感知。
     必须位于 .main 之前：RouterView 内组件初始挂载时 Teleport 目标需已存在 -->
<div id="fab-dock" class="fab-dock"></div>

<!-- 几何布局边界标记：仅布局壳，不包含内部内容采集授权；内部区域仍需显式安全标记 -->
<div class="main" data-living-pet-world-id="layout-main-content" data-living-pet-role="container">
  <RouterView v-slot="{ Component, route: pageRoute }">
    <KeepAlive>
      <KeepAlivePageBoundary
        v-if="Component"
        :key="getPageComponentCacheKey(Component)"
        :component="Component"
        :route="pageRoute"
      />
    </KeepAlive>
  </RouterView>
</div>
  </div>

<!-- 用户信息弹窗：点击活动栏底部头像弹出，展示账号信息 + 退出登录（外壳统一 ModalShell） -->
<ModalShell v-if="showUserMenu" title="Account" width="380px" @close="showUserMenu = false">
  <template #header>
    <div>
      <div class="acc-h-t">Account</div>
      <div class="acc-h-s">账号信息、组织切换与退出登录</div>
    </div>
  </template>

  <div class="acc-profile">
    <div class="acc-avatar">{{ userInitial }}</div>
    <div class="acc-meta">
      <div class="acc-name">{{ currentUser?.userName }}</div>
      <div class="acc-org">{{ currentUser?.orgName || '个人工作区' }}</div>
    </div>
    <span class="role" :class="currentUser?.role">{{ currentUser?.role }}</span>
  </div>

  <!-- 组织切换器：多组织用户可切换当前组织上下文 -->
  <div v-if="orgs.length > 1" class="fld">
    <label>Organizations · 切换组织</label>
    <div class="org-list">
      <div
        v-for="o in orgs"
        :key="o.orgId"
        class="org-row"
        :class="{ on: o.orgId === currentOrgId }"
        @click="onSwitchOrg(o.orgId)"
      >
        <span class="n">{{ o.orgName }}</span>
        <span class="r">{{ o.role }}</span>
        <span class="tick">{{ o.orgId === currentOrgId ? '✓' : '' }}</span>
      </div>
    </div>
    <div class="hint">切换组织会重载文件树、Todo 与 AI 会话上下文。</div>
  </div>

  <ThemeSwitcher />

  <div class="kv-list">
    <div class="kv"><span>User ID</span><b>{{ currentUser?.userId }}</b></div>
    <div class="kv"><span>Org ID</span><b>{{ currentUser?.orgId }}</b></div>
    <div class="kv"><span>Role</span><b>{{ currentUser?.role }}</b></div>
    <div class="kv"><span>通知邮箱</span><b>{{ currentUser?.email || '—' }}</b></div>
  </div>

  <template #actions>
    <button class="acc-logout" @click="doLogout">退出登录</button>
    <span class="acc-actions-spacer"></span>
    <Button @click="showUserMenu = false">关闭</Button>
  </template>
</ModalShell>

<!-- 文件树右键菜单 + 新建/重命名输入弹窗（全局单例，浏览器与分享模式共用挂载点；分享模式不触发） -->
<FileContextMenu />
<PromptModal />

<!-- 全局 AI 对话面板（分享模式不显示；未配置 ai 段时组件内部自动隐藏） -->
<AiChat v-if="dockReady && dsMode !== 'share'" />
</div>
</template>

<style scoped>
/* 侧栏统一 header/body 外壳（各侧栏组件只填充 body 内容） */
.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-4);
  font-size: var(--fs-1);
  font-weight: var(--fw-semibold);
  letter-spacing: 0.5px;
  color: var(--c-text-dim);
  text-transform: uppercase;
  flex-shrink: 0;
}
.sidebar-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sidebar-header .spacer { flex: 1; }
.sidebar-head-actions { display: flex; align-items: center; gap: var(--sp-1); }
.sidebar-badge {
  font-size: var(--fs-code);
  font-weight: var(--fw-regular);
  color: var(--c-text-mute);
  background: var(--skin-code-bg);
  border-radius: var(--r-lg);
  padding: 0 var(--sp-2);
  line-height: 1.6;
  flex-shrink: 0;
}
/* 移动端抽屉关闭按钮：桌面隐藏；≤900px 抽屉展开时显示在 header 右侧 */
.sidebar-close {
  display: none;
  margin-left: auto;
  border: none;
  background: none;
  color: var(--c-text-dim);
  font-size: var(--fs-6);
  line-height: 1;
  cursor: pointer;
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
}
.sidebar-close:hover { background: var(--c-bg-hover); color: var(--c-text); }
@media (max-width: 900px) {
  .sidebar:not(.collapsed) .sidebar-close { display: inline-flex; }
}
.sidebar-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  scrollbar-width: none;
}
.sidebar-body::-webkit-scrollbar {
  display: none;
}

.activity-user { margin-top: auto; }
.user-badge { width:24px; height:24px; border-radius:50%; background:var(--c-accent); color:var(--c-text-on-accent); display:flex; align-items:center; justify-content:center; font-size: var(--fs-2); font-weight: var(--fw-semibold); }

/* 全局悬浮按钮区：fixed 右下角，纵向堆叠；条目自定 order 决定叠放位（小值在上） */
.fab-dock {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: var(--z-fab-dock);
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--sp-3);
  pointer-events: none; /* 容器本身不拦截点击，条目恢复 pointer-events */
}
.fab-dock > :deep(*) { pointer-events: auto; }
@media (max-width: 900px) {
  /* 上移避开底部导航（56px + 间距）；AI fab 移动端隐藏，dock 内仅剩 Markdown 目录 */
  .fab-dock { right: 12px; bottom: calc(68px + env(safe-area-inset-bottom, 0px)); }
}

/* 用户信息弹窗内容（Account） */
.acc-h-t { font-size: var(--fs-4); font-weight: var(--fw-semibold); }
.acc-h-s { font-size: var(--fs-code); color: var(--c-text-mute); margin-top: var(--sp-1); line-height: 1.6; }
.acc-profile { display: flex; align-items: center; gap: var(--sp-3); }
.acc-avatar {
  width: 46px; height: 46px; border-radius: var(--r-xl); flex: none;
  display: flex; align-items: center; justify-content: center;
  font-size: var(--fs-6); font-weight: var(--fw-bold); color: var(--skin-avatar-fg);
  background: var(--skin-avatar-grad);
  box-shadow: var(--skin-avatar-shadow);
}
.acc-meta { flex: 1; min-width: 0; }
.acc-name { font-size: var(--fs-4); font-weight: var(--fw-semibold); color: var(--c-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.acc-org { font-size: var(--fs-code); color: var(--c-text-mute); margin-top: var(--sp-1); }

.role {
  display: inline-flex; align-items: center; height: 20px; padding: 0 var(--sp-2); border-radius: var(--r-md);
  font-size: var(--fs-code); width: fit-content; flex: none;
}
.role.admin {
  color: var(--c-err); background: var(--c-err-bg);
  border: 1px solid color-mix(in srgb, var(--c-err) 26%, transparent);
}
.role.org_admin {
  color: var(--c-warn); background: var(--c-warn-bg);
  border: 1px solid color-mix(in srgb, var(--c-warn) 24%, transparent);
}
.role.user {
  color: var(--c-text-dim); background: color-mix(in srgb, var(--c-text) 5%, transparent);
  border: 1px solid var(--c-border);
}

/* 组织列表 */
.fld { margin-top: var(--sp-4); }
.fld > label {
  display: block; font-size: var(--fs-code); letter-spacing: .08em; text-transform: uppercase;
  color: var(--c-text-mute); margin-bottom: var(--sp-2);
}
.org-list { display: flex; flex-direction: column; gap: var(--sp-1); margin-top: var(--sp-1); }
.org-row {
  display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-2); border-radius: var(--r-lg);
  font-size: var(--fs-1); color: var(--c-text-dim); border: 1px solid transparent; cursor: pointer;
  transition: background .15s, border-color .15s;
}
.org-row:hover { background: color-mix(in srgb, var(--c-text) 4%, transparent); }
.org-row.on {
  color: var(--c-text);
  background: color-mix(in srgb, var(--c-accent) 14%, transparent);
  border-color: color-mix(in srgb, var(--c-accent) 30%, transparent);
}
.org-row .n { flex: 1; }
.org-row .r { font-size: var(--fs-code); color: var(--c-text-mute); }
.org-row .tick {
  width: 14px; height: 14px; border-radius: 50%; border: 1px solid var(--c-border);
  display: flex; align-items: center; justify-content: center; font-size: var(--fs-code); color: var(--c-text-on-accent);
}
.org-row.on .tick { background: var(--c-accent); border-color: transparent; }
.fld .hint { font-size: var(--fs-code); color: var(--c-text-mute); line-height: 1.65; margin-top: var(--sp-2); }

.kv-list { border-top: 1px solid var(--c-border-soft); margin-top: var(--sp-3); padding-top: var(--sp-2); }
.kv { display: flex; justify-content: space-between; padding: var(--sp-1) 0; font-size: var(--fs-code); }
.kv span { color: var(--c-text-mute); }
.kv b { color: var(--c-text-dim); font-weight: var(--fw-medium); font-family: var(--font-mono); font-size: var(--fs-code); }

.acc-logout {
  border: none; background: none; padding: 0; cursor: pointer;
  font-size: var(--fs-code); color: var(--c-err);
}
.acc-actions-spacer { flex: 1; }
</style>
