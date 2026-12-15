// 主题注册表与持久化（docs/11-ui-design-system.md §5.1 / M5）
// 切换主题只改 <html data-theme> 与 data-color-scheme，业务代码不感知主题名。
import { auroraThemeMeta } from './aurora/meta'
import { slateThemeMeta } from './slate/meta'

export const THEMES = [auroraThemeMeta, slateThemeMeta] as const

export type ThemeId = (typeof THEMES)[number]['id']
export type ColorSchemePref = 'auto' | 'light' | 'dark'

const THEME_KEY = 'wb:theme'
const SCHEME_KEY = 'wb:color-scheme'

function isThemeId(v: string | null): v is ThemeId {
  return !!v && THEMES.some(t => t.id === v)
}

export function getStoredTheme(): ThemeId {
  try {
    const v = localStorage.getItem(THEME_KEY)
    if (isThemeId(v)) return v
  } catch { /* 隐私模式忽略 */ }
  return 'aurora'
}

export function getStoredScheme(): ColorSchemePref {
  try {
    const v = localStorage.getItem(SCHEME_KEY)
    if (v === 'light' || v === 'dark' || v === 'auto') return v
  } catch { /* 隐私模式忽略 */ }
  return 'auto'
}

/** 应用并（默认）持久化主题 / 明暗偏好；只改 <html> 属性，触发 CSS 级联热切。 */
export function applyTheme(theme: ThemeId, scheme: ColorSchemePref, persist = true): void {
  const root = document.documentElement
  root.dataset.theme = theme
  root.dataset.colorScheme = scheme
  if (!persist) return
  try {
    localStorage.setItem(THEME_KEY, theme)
    localStorage.setItem(SCHEME_KEY, scheme)
  } catch { /* 隐私模式忽略 */ }
}

/** 启动时恢复持久化主题；index.html 默认 data-theme="aurora" data-color-scheme="auto"。 */
export function initTheme(): void {
  applyTheme(getStoredTheme(), getStoredScheme(), false)
}
