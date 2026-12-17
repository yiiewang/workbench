// 阶段 8.2：UI World 路由策略、显式白名单解析、永久排除与几何量化纯函数。
// 不读取文本/aria/title/输入值/业务属性内容；仅对显式安全标记元素读取固定标记属性。

import { isEligibleLivingPetRoute } from '../awareness/routeEligibility'
import {
  UIWORLD_ALLOWED_COLLECTION_ROLES,
  UIWORLD_LAYOUT_REGION_ID,
  UIWORLD_QUANTIZE_STEP,
  type UIWorldRect,
  type UIWorldRegionKind,
} from './UIWorldRegion'

/** 事件驱动刷新合并节流间隔（毫秒）。 */
export const UIWORLD_UPDATE_DELAY_MS = 100

/** 显式白名单/排除标记属性（遵循 V2.1 ADR-06 的 data-living-pet-world-* 前缀）。 */
export const UIWORLD_ATTR_ID = 'data-living-pet-world-id'
export const UIWORLD_ATTR_ROLE = 'data-living-pet-role'
export const UIWORLD_ATTR_SURFACE = 'data-living-pet-surface'
export const UIWORLD_ATTR_IGNORE = 'data-living-pet-ignore'
export const UIWORLD_ATTR_PRIVATE = 'data-living-pet-private'

export type UIWorldRouteMode = 'disabled' | 'layout-only' | 'whitelist'

export interface UIWorldValidatedMarker {
  readonly regionId: string
  readonly kind: UIWorldRegionKind
}

const REGION_ID_PATTERN = /^[a-z0-9][a-z0-9-]{0,31}$/

/** 永久排除选择器：优先级高于任何白名单标记；命中自身/祖先/后代均排除。 */
const PERMANENT_EXCLUDE_SELECTOR = [
  // 输入/编辑/交互控件与嵌入式敏感内容
  'input',
  'textarea',
  'select',
  'option',
  'button',
  'a',
  'iframe',
  'audio',
  'video',
  'object',
  'embed',
  'summary',
  '[contenteditable]',
  '[contenteditable="true"]',
  '[tabindex]',
  '[onclick]',
  '[onmousedown]',
  '[onpointerdown]',
  '[draggable="true"]',
  // 无障碍交互角色
  '[role="button"]',
  '[role="link"]',
  '[role="tab"]',
  '[role="menuitem"]',
  '[role="switch"]',
  '[role="checkbox"]',
  '[role="radio"]',
  '[role="textbox"]',
  '[role="combobox"]',
  '[role="listbox"]',
  '[role="option"]',
  '[role="slider"]',
  '[role="spinbutton"]',
  '[role="searchbox"]',
  // 显式排除标记
  `[${UIWORLD_ATTR_IGNORE}]`,
  `[${UIWORLD_ATTR_PRIVATE}]`,
  `[${UIWORLD_ATTR_ROLE}="ignore"]`,
  `[${UIWORLD_ATTR_ROLE}="opaque"]`,
  `[${UIWORLD_ATTR_ROLE}="private"]`,
  `[${UIWORLD_ATTR_ROLE}="interactive"]`,
  // 业务内容/内部定位标记（仅匹配存在性，不读取属性值）
  '[data-path]',
  '[data-line]',
  '[data-idx]',
  '[data-edge]',
  // AI 聊天/输入/面板
  '.ai-panel',
  '.ai-rail',
  '.ai-list',
  '.ai-msg',
  '.ai-md',
  '.ai-composer-area',
  '.ai-input',
  '.ai-dock-item',
  '.ai-fab',
  // 文件预览/编辑器/代码/Markdown/标签栏/侧栏
  '.editor-area',
  '.file-viewer',
  '.md-panel',
  '.md-panel-body',
  '.md-editor',
  '.md-split',
  '.sidebar',
  '.sidebar-body',
  '.sidebar-toggle',
  '.tab-bar',
  '.tab-bar-row',
  // 收件箱/审计/邮件/Drawer
  '.rec-page',
  '.rec-tabs',
  '.rec-body',
  '.inbox-pane',
  '.inb-filters',
  '.inb-body',
  '.inb-meta',
  '.inb-evi',
  '.drawer-host',
  '.drawer',
  '.drawer-body',
  // 弹层/浮层/通知/Pet 层
  '.modal-mask',
  '.modal-shell',
  '.pet-host',
  '.pet-layer',
  '.pet',
  '.pet-menu',
  '.pet-launcher',
  '.fab-dock',
  '.toast',
  '.notification-center',
  // 管理/任务/Pipeline/首页敏感业务区域
  '.admin-board',
  '.run-view',
  '.run-page',
  '.pipe-board',
  '.pipe-inspector',
  '.pipe-console',
  '.aijobs-page',
  '.runs-page',
  '.jw-page',
  '.ajl-page',
  '.td-board',
  '.td-col',
  '.td-card',
  '.home-bottom',
  '.file-row',
  '.todo-mini',
  '.profile-form',
  '.org-row',
  '.float-pill',
  // 已知可点击 div/链接样式（不读取文本/业务属性）
  '.activity-bar',
  '.activity-item',
  '.inbox-wrap',
  '.home-top .search',
  '.home-top .avatar',
  '.hero .prompt',
  '.feature-grid .feature',
  '.home-bottom .more',
].join(',')

/** 校验稳定的安全区域 ID：仅静态 slug，不接受 route/文本/业务 ID。 */
export function isValidUIWorldRegionId(value: unknown): value is string {
  if (typeof value !== 'string') return false
  if (value === UIWORLD_LAYOUT_REGION_ID) return false
  return REGION_ID_PATTERN.test(value)
}

export function isAllowedUIWorldCollectionRole(value: unknown): value is UIWorldRegionKind {
  return typeof value === 'string'
    && (UIWORLD_ALLOWED_COLLECTION_ROLES as readonly string[]).includes(value)
}

/** 依据 RouteObserver 脱敏路由模板解析采集策略；未知路由默认 disabled。 */
export function resolveUIWorldRouteMode(routePath: string): UIWorldRouteMode {
  if (typeof routePath !== 'string' || routePath.length === 0) return 'disabled'
  // 复用现有 V1 路由资格机制（已排除 /login、/s/*、/m*、/__unmatched__）
  if (!isEligibleLivingPetRoute(routePath)) return 'disabled'
  if (routePath === '/') return 'whitelist'
  if (routePath === '/file' || routePath === '/todo') return 'layout-only'
  if (
    routePath === '/inbox'
    || routePath === '/admin'
    || routePath === '/jobs'
    || routePath === '/runs'
    || routePath === '/runs/:id'
  ) {
    return 'disabled'
  }
  return 'disabled'
}

/** 检查元素自身/祖先/后代是否命中任何永久排除规则；异常时按排除处理。 */
export function isPermanentlyExcludedElement(element: Element): boolean {
  try {
    if (element.matches(PERMANENT_EXCLUDE_SELECTOR)) return true
    if (element.closest(PERMANENT_EXCLUDE_SELECTOR)) return true
    if (element.querySelector(PERMANENT_EXCLUDE_SELECTOR)) return true
    return false
  } catch {
    // 选择器匹配异常或异常 DOM 结构默认排除
    return true
  }
}

/**
 * 解析显式白名单标记：
 * 1) 先做永久排除/taint 检查，排除元素完全不读取标记属性也不测量几何；
 * 2) 再读取固定安全标记属性并校验 ID/role；
 * 3) 任何冲突/未知 role/非法 ID 默认排除。
 */
export function parseUIWorldMarker(element: Element): UIWorldValidatedMarker | null {
  if (isPermanentlyExcludedElement(element)) return null

  const regionId = element.getAttribute(UIWORLD_ATTR_ID)
  if (!isValidUIWorldRegionId(regionId)) return null

  let role = element.getAttribute(UIWORLD_ATTR_ROLE)
  if (role === null && element.getAttribute(UIWORLD_ATTR_SURFACE) === 'true') {
    role = 'surface'
  }
  if (!isAllowedUIWorldCollectionRole(role)) return null

  return { regionId, kind: role }
}

/** 两个纯数字矩形求交集；无有效交集返回 null。 */
export function intersectUIWorldRects(a: UIWorldRect, b: UIWorldRect): UIWorldRect | null {
  const left = Math.max(a.x, b.x)
  const top = Math.max(a.y, b.y)
  const right = Math.min(a.x + a.width, b.x + b.width)
  const bottom = Math.min(a.y + a.height, b.y + b.height)
  const width = right - left
  const height = bottom - top
  if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) return null
  return { x: left, y: top, width, height }
}

/** 按 8px 网格向下量化；宽高不足 8px 返回 null（不输出极小/无意义区域）。 */
export function quantizeUIWorldRect(rect: UIWorldRect): UIWorldRect | null {
  if (!rect || !Number.isFinite(rect.x) || !Number.isFinite(rect.y)) return null
  if (!Number.isFinite(rect.width) || !Number.isFinite(rect.height)) return null
  const x = Math.max(0, Math.floor(rect.x / UIWORLD_QUANTIZE_STEP) * UIWORLD_QUANTIZE_STEP)
  const y = Math.max(0, Math.floor(rect.y / UIWORLD_QUANTIZE_STEP) * UIWORLD_QUANTIZE_STEP)
  const width = Math.floor(rect.width / UIWORLD_QUANTIZE_STEP) * UIWORLD_QUANTIZE_STEP
  const height = Math.floor(rect.height / UIWORLD_QUANTIZE_STEP) * UIWORLD_QUANTIZE_STEP
  if (width <= 0 || height <= 0) return null
  return { x, y, width, height }
}

/** 判断原始矩形是否超出裁剪边界（用于 visible/partial 状态）。 */
export function isUIWorldRectClipped(raw: UIWorldRect, bounds: UIWorldRect): boolean {
  const epsilon = 0.5
  if (raw.x < bounds.x - epsilon) return true
  if (raw.y < bounds.y - epsilon) return true
  if (raw.x + raw.width > bounds.x + bounds.width + epsilon) return true
  if (raw.y + raw.height > bounds.y + bounds.height + epsilon) return true
  return false
}
