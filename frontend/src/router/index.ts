import { createRouter, createWebHistory } from 'vue-router'
import { loggedIn, canManageUsers } from '../stores/auth'
import IndexView from '../views/IndexView.vue'
import ExplorerSidebar from '../components/sidebar/ExplorerSidebar.vue'
import FileSidebar from '../components/sidebar/FileSidebar.vue'

// SPA 路由（嵌套布局）：
//   /login              → 独立页面（无布局），公开
//   /s/:token           → 分享预览（无布局守卫），公开
//   /                   → PC 功能首页（各功能入口卡片，无侧栏）
//   /file  /todo  /admin → PC 应用界面（DefaultLayout 包裹），需登录
//   /shares             → redirect /file?tab=shares（分享管理并入文件页侧栏 Tab）
//   /m/*                → 移动端专属 UI（MobileLayout + 独立页面，功能做减法）
//
// 设备分流：PC 路径 + 移动设备视口 → redirect /m 对应页；/m + 桌面 → redirect PC。
// 移动端与 PC 共用 api/stores/lib 与纯展示组件，仅视图层独立。
const router = createRouter({
  history: createWebHistory(),
  routes: [
    // 独立页面：不走 DefaultLayout
    {
      path: '/login',
      component: () => import('../views/LoginView.vue'),
      meta: { public: true },
    },
    // 移动端专属 UI（MobileLayout：底部导航 + 全屏页面，无侧栏/抽屉/tab 概念）
    {
      path: '/m',
      component: () => import('../views/mobile/MobileLayout.vue'),
      children: [
        { path: '', component: () => import('../views/mobile/MHome.vue') },
        { path: 'files', component: () => import('../views/mobile/MFiles.vue') },
        { path: 'file', component: () => import('../views/mobile/MFileView.vue') },
        { path: 'ai', component: () => import('../views/mobile/MAI.vue') },
        { path: 'todo', component: () => import('../views/mobile/MTodo.vue') },
        { path: 'inbox', component: () => import('../views/mobile/MInbox.vue') },
        { path: 'profile', component: () => import('../views/mobile/MProfile.vue') },
        // 分享访问（公开）：目录列表/文件预览统一，isDir=false 自动预览
        { path: 's/:token', component: () => import('../views/mobile/MShareView.vue'), meta: { public: true } },
        { path: 's/:token/:path(.*)*', component: () => import('../views/mobile/MShareView.vue'), meta: { public: true } },
      ],
    },
    // 应用界面：DefaultLayout 包裹，子路由用命名视图
    {
      path: '/',
      component: () => import('../layouts/DefaultLayout.vue'),
      children: [
        {
          // 功能首页：入口卡片聚合页，无侧栏（hideSidebar 由 DefaultLayout 识别）
          path: '',
          component: () => import('../views/HomeView.vue'),
          meta: { hideSidebar: true },
        },
        {
          path: 'file',
          components: { default: IndexView, sidebar: FileSidebar },
          meta: { sidebarTitle: 'EXPLORER' },
        },
        {
          // 旧入口：分享管理已并入 /file 侧栏 Tab，保留链接兼容
          path: 'shares',
          redirect: { path: '/file', query: { tab: 'shares' } },
        },
        {
          path: 'todo',
          components: {
            default: () => import('../views/TodoView.vue'),
            sidebar: () => import('../components/sidebar/TodoSidebar.vue'),
          },
          meta: { sidebarTitle: 'TASKS' },
        },
        {
          // 消息与记录：收件箱 / 审计日志 / 邮件记录三个页签（docs/10 §7）
          path: 'inbox',
          components: {
            default: () => import('../views/InboxView.vue'),
            sidebar: () => import('../components/sidebar/InboxSidebar.vue'),
          },
          meta: { sidebarTitle: 'INBOX' },
        },
        {
          path: 'jobs',
          components: {
            default: () => import('../views/AiJobsView.vue'),
            sidebar: () => import('../components/sidebar/AiJobsSidebar.vue'),
          },
          meta: { sidebarTitle: 'AI JOBS' },
        },
        {
          // 运行记录：左列表 + 中回放画布 + 右检查器（按原型「运行记录」模式）
          // ?run=<id> 选运行，?node=<stepId> 定位节点
          path: 'runs',
          components: {
            default: () => import('../views/PipelineRunsView.vue'),
            sidebar: () => import('../components/sidebar/AiJobsSidebar.vue'),
          },
          meta: { sidebarTitle: 'AI JOBS' },
        },
        {
          // 一次运行的独立证据面：收件箱 / 审计 / 邮件都深链到这里（docs/10）
          // ?node=<stepId> 定位节点，?from=msg&m=<id> 标记来源
          // 侧栏与 /jobs 共用任务列表：看运行结果时还能直接切到别的任务
          path: 'runs/:id',
          components: {
            default: () => import('../views/RunView.vue'),
            sidebar: () => import('../components/sidebar/AiJobsSidebar.vue'),
          },
          meta: { sidebarTitle: 'AI JOBS' },
        },
        {
          // 审计已并入收件箱页的页签（docs/10 §7）；旧链接保留跳转
          path: 'audit',
          redirect: { path: '/inbox', query: { tab: 'logs' } },
        },
        {
          path: 'admin',
          components: {
            default: () => import('../views/AdminView.vue'),
            sidebar: () => import('../components/sidebar/AdminSidebar.vue'),
          },
          meta: { requiresAdmin: true, sidebarTitle: 'USER MANAGEMENT' },
        },
        {
          path: 's/:token',
          components: { default: IndexView, sidebar: ExplorerSidebar },
          meta: { public: true },
        },
        {
          path: 's/:token/:path(.*)*',
          components: { default: IndexView, sidebar: ExplorerSidebar },
          meta: { public: true },
        },
      ],
    },
  ],
})

// ============================================================
// 设备分流：PC ↔ 移动端（/m）路径映射
// ============================================================

// 移动设备判定：窄视口（与全局断点 900px 一致）；桌面窄窗口同样适合展示型布局
function isMobileViewport(): boolean {
  return typeof window !== 'undefined'
    && typeof window.matchMedia === 'function'
    && window.matchMedia('(max-width: 900px)').matches
}

// PC → 移动端路径映射（移动端砍掉的功能回移动首页）
const PC_TO_MOBILE: Record<string, string> = {
  '/': '/m',
  '/file': '/m/files',
  '/todo': '/m/todo',
  '/shares': '/m',
  '/admin': '/m',
  '/inbox': '/m/inbox',
  // 定时任务（编排/运行视图）只在 PC 提供：手机端不做半套适配，直接回首页
  '/jobs': '/m',
  // 审计页同理，窄屏回移动首页
  '/audit': '/m',
}
// 移动端 → PC 路径映射（桌面打开移动链接时回 PC 对应页）
const MOBILE_TO_PC: Record<string, string> = {
  '/m': '/',
  '/m/files': '/file',
  '/m/todo': '/todo',
  '/m/inbox': '/inbox',
  '/jobs': '/jobs',
  '/m/ai': '/',
  '/m/profile': '/',
}

// 路由守卫：设备分流 + 登录拦截。
// 登录页不分流（已自带适配）；分享页移动端有专属视图（/m/s/*）。
router.beforeEach((to) => {
  const mobile = isMobileViewport()
  // 分享页分流（带 token 的动态路径，前缀改写）
  if (mobile && to.path.startsWith('/s/')) {
    return { path: '/m' + to.path, replace: true }
  }
  if (!mobile && to.path.startsWith('/m/s/')) {
    return { path: to.path.slice(2), replace: true }
  }
  if (to.path !== '/login') {
    // 带参数的深链（/runs/:id）按前缀分流：移动端没有运行视图，回移动首页
    if (mobile && to.path.startsWith('/runs/')) return { path: '/m', replace: true }
    if (mobile && !to.path.startsWith('/m')) {
      const target = PC_TO_MOBILE[to.path]
      if (target) return { path: target, replace: true }
    }
    if (!mobile && to.path.startsWith('/m')) {
      const target = MOBILE_TO_PC[to.path]
      if (target) return { path: target, replace: true }
    }
  }
  if (to.meta.public) return true
  if (!loggedIn.value) return { path: '/login', query: { redirect: to.fullPath } }
  if (to.meta.requiresAdmin && !canManageUsers.value) return { path: '/' }
  return true
})

export default router
