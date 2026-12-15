// UI 设计系统门禁（docs/11-ui-design-system.md §7.2 / M4）
// 检查项：
//   1. 业务代码与全局样式中禁止硬编码颜色（hex / rgb / rgba）；令牌与主题文件（styles/tokens、styles/themes）豁免
//   2. 业务代码禁止直接使用 Element Plus（<el-*> / :deep(.el-*)）；仅允许在 components/ui/ 内
//   3. .vue 模板禁止再使用已下线的 legacy 全局控件类
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'

const ROOT = new URL('../src', import.meta.url).pathname
const errors = []
const rel = (p) => relative(ROOT, p).split(sep).join('/')

const COLOR_RE = /#[0-9a-fA-F]{3,8}(?![0-9a-zA-Z_-])|\brgba?\s*\(/g
const LEGACY_CLASSES = new Set(['btn', 'btn-primary', 'btn-secondary', 'btn-ghost', 'btn-danger', 'btn-danger-ghost', 'icon-btn', 'pill', 'form-input', 'switch', 'data-card', 'data-table', 'data-row', 'data-detail', 'data-empty'])

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walk(p, out)
    else out.push(p)
  }
  return out
}

const files = walk(ROOT)
for (const file of files) {
  const r = rel(file)
  const text = readFileSync(file, 'utf8')
  const isVue = file.endsWith('.vue')
  const isCss = file.endsWith('.css')
  if (!isVue && !isCss) continue
  const inUi = r.startsWith('components/ui/')
  const isTokenOrTheme = r.startsWith('styles/tokens/') || r.startsWith('styles/themes/')

  if (!isTokenOrTheme) {
    const lines = text.split('\n')
    lines.forEach((line, i) => {
      const m = COLOR_RE.exec(line)
      COLOR_RE.lastIndex = 0
      if (m) errors.push(`${r}:${i + 1} 硬编码颜色「${m[0]}」→ 请改用语义令牌或 color-mix()`)
    })
  }

  if (!isTokenOrTheme) {
    const lines = text.split('\n')
    lines.forEach((line, i) => {
      const code = line.replace(/\/\*.*?\*\//g, '').replace(/^\s*\/\/.*/, '')
      if (/font-size\s*:[^;]*[0-9.]+px/.test(code)) {
        errors.push(`${r}:${i + 1} 字号硬编码 px → 请使用 --fs-* / --fs-code / --fs-display-* 令牌`)
      }
      if (/font-weight\s*:\s*[0-9]{3}\b/.test(code)) {
        errors.push(`${r}:${i + 1} 字重硬编码数字 → 请使用 --fw-* 令牌`)
      }
      if (/border-radius\s*:[^;{}]*[0-9.]+px/.test(code)) {
        errors.push(`${r}:${i + 1} 圆角硬编码 px → 请使用 --r-* / --modal-sheet-r 令牌`)
      }
      if (/\bfont\s*:[^;{}]*[0-9.]+px/.test(code)) {
        errors.push(`${r}:${i + 1} font 简写硬编码字号 px → 请拆分或使用 --fs-* 令牌`)
      }
      if (/(?<![\w-])(?:padding|margin|gap|row-gap|column-gap)(?:-[a-z-]+)?\s*:[^;{}]*[0-9.]+px/.test(code)) {
        errors.push(`${r}:${i + 1} 间距硬编码 px → 请使用 --sp-* / --sp-lg-* 令牌`)
      }
      if (/z-index\s*:\s*-?\d+/.test(code)) {
        errors.push(`${r}:${i + 1} 裸 z-index → 请使用 --z-* 全局层叠或 --z-local-* L2 局部层叠令牌`)
      }
      if (/!important/.test(code)) {
        errors.push(`${r}:${i + 1} 禁止 !important（仅允许 themes/*/element.css 与 lib/print.ts 打印层）`)
      }
      const ff = code.match(/font-family\s*:\s*([^;]+)/)
      if (ff && !/^(?:var\(|inherit\b|initial\b|unset\b|revert\b)/.test(ff[1].trim())) {
        errors.push(`${r}:${i + 1} font-family 硬编码 → 请使用 --font-sans / --font-mono 或 inherit`)
      }
    })
  }

  if (isVue) {
    // Element Plus 只允许 UI 包装组件内直接引用
    if (!inUi && /<el-[a-z-]+|:deep\(\.el-|::v-deep\(\.el-/.test(text)) {
      errors.push(`${r} 直接使用 Element Plus（<el-*> / :deep(.el-*)）→ 请经 components/ui/ 包装组件`)
    }
    // 已下线 legacy 全局控件类
    const tmpl = text.split('</template>')[0] || ''
    for (const m of tmpl.matchAll(/<[a-zA-Z][\w-]*[^>]*?\bclass="([^"]*)"/g)) {
      const tokens = m[1].split(/\s+/)
      for (const t of tokens) {
        if (LEGACY_CLASSES.has(t) && r !== 'components/ui/DataTable.vue') {
          errors.push(`${r} 使用已下线 legacy 类「.${t}」→ 请改用 components/ui/ 基础组件`)
        }
      }
    }
  }
}

// 主题完整性（docs/11-ui-design-system.md §7.2 / §5.2）：
// contract.css 声明的全部 --c-* 颜色令牌必须被每个主题的 light.css / dark.css 赋值。
const contractText = readFileSync(join(ROOT, 'styles/tokens/contract.css'), 'utf8')
const requiredColorTokens = [...new Set([...contractText.matchAll(/--c-[a-z0-9-]+/g)].map(m => m[0]))].sort()
const themesRoot = join(ROOT, 'styles/themes')
for (const name of readdirSync(themesRoot)) {
  const dir = join(themesRoot, name)
  if (!statSync(dir).isDirectory()) continue
  for (const kind of ['light.css', 'dark.css']) {
    const p = join(dir, kind)
    if (!existsSync(p)) {
      errors.push(`themes/${name} 缺少 ${kind}（主题必须提供完整明暗两套色板）`)
      continue
    }
    const text = readFileSync(p, 'utf8')
    const defined = new Set([...text.matchAll(/(--c-[a-z0-9-]+)\s*:/g)].map(m => m[1]))
    const missing = requiredColorTokens.filter(t => !defined.has(t))
    if (missing.length) {
      errors.push(`主题 ${name}/${kind} 缺少 L1 颜色令牌（${missing.length}）：${missing.join(', ')}`)
    }
  }
}

if (errors.length) {
  console.error(`UI 设计系统门禁未通过（${errors.length} 项）：`)
  for (const e of errors) console.error('  - ' + e)
  process.exit(1)
}
console.log('UI 设计系统门禁通过：无硬编码颜色、无业务侧 Element Plus 直引、无 legacy 控件类')
