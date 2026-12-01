// 移动端文件类型徽标：短标签 + 配色（与原型一致，MHome / MFiles / MShareView 共用）
const CODE_EXTS = ['go', 'ts', 'tsx', 'js', 'jsx', 'py', 'java', 'rs', 'sh', 'bash', 'c', 'cpp', 'h']
const DOC_EXTS = ['md', 'markdown', 'txt', 'doc', 'docx']
const CONF_EXTS = ['json', 'yaml', 'yml', 'toml', 'ini', 'conf', 'xml']
const IMG_EXTS = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'ico']

export interface FileTile { text: string; tone: 'c' | 'v' | 'y' | 'p' }

export function fileTile(name: string): FileTile {
  const ext = (name.split('.').pop() || '').toLowerCase()
  if (!name.includes('.')) return { text: 'FILE', tone: 'y' }
  if (ext === 'pdf') return { text: 'PDF', tone: 'c' }
  if (CODE_EXTS.includes(ext)) return { text: ext.toUpperCase().slice(0, 3), tone: 'c' }
  if (DOC_EXTS.includes(ext)) return { text: ext === 'markdown' ? 'MD' : ext.toUpperCase().slice(0, 3), tone: 'v' }
  if (CONF_EXTS.includes(ext)) return { text: ext === 'json' ? 'JSON' : 'YML', tone: 'y' }
  if (IMG_EXTS.includes(ext)) return { text: 'IMG', tone: 'p' }
  return { text: ext.toUpperCase().slice(0, 3), tone: 'y' }
}
