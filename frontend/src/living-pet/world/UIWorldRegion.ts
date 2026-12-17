// 阶段 8.2：UI 世界几何区域最小类型（纯类型/常量，无 DOM/Vue/AI/行为依赖）。
// 区域只承载已授权安全区域的脱敏几何；不保存文本、业务属性、DOM 节点或 DOMRect 对象。

/** 允许采集的安全区域类别（来自显式白名单标记）。 */
export const UIWORLD_ALLOWED_COLLECTION_ROLES = ['surface', 'card', 'panel', 'container'] as const

export type UIWorldRegionKind = (typeof UIWORLD_ALLOWED_COLLECTION_ROLES)[number]

/** 仅可见或部分可见的授权区域会进入快照；完全不可见/被裁剪掉的区域不输出。 */
export type UIWorldClipState = 'visible' | 'partial'

/** 8px 量化后的视口/client CSS px 矩形；纯数字对象，非 DOMRect。 */
export interface UIWorldRect {
  readonly x: number
  readonly y: number
  readonly width: number
  readonly height: number
}

/** 对外快照中的最小区域描述。 */
export interface UIWorldRegion {
  readonly regionId: string
  readonly kind: string
  readonly rect: UIWorldRect
  readonly clipState: string
}

/** 布局壳安全标记 ID（DefaultLayout .main），仅用于 contentArea 布局边界，不进入 regions。 */
export const UIWORLD_LAYOUT_REGION_ID = 'layout-main-content' as const

/** 坐标尺寸量化步长（CSS px）。 */
export const UIWORLD_QUANTIZE_STEP = 8

/** 单份快照最多包含的授权区域数量。 */
export const UIWORLD_MAX_REGIONS = 32
