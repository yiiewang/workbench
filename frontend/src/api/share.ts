// 分享相关 API
import { apiCall } from '../lib/common'

export interface CreateShareBody {
  resourcePath: string
  resourceType: 'file' | 'dir'
  maxAccessCount: number
  password: string
  remark: string
  effectiveAt: string
  expiresAt: string
}

export interface ShareItem {
  id: string
  token: string
  resourcePath: string
  resourceType: 'file' | 'dir'
  hasPassword: boolean
  maxAccessCount: number
  accessCount: number
  expiresAt: string
  remark: string
  createdAt: string
}

/** 分享访问响应：目录分享给 dirs/files，文件分享给文件元信息与内容；字段按资源类型出现 */
export interface ShareData {
  resourcePath?: string
  resourceType?: 'file' | 'dir'
  isDir?: boolean
  dirs?: { name: string }[]
  files?: { name: string; size?: number }[]
  fileName?: string
  ext?: string
  size?: number
  contentType?: string
  content?: string
  isBinary?: boolean
  // 分享元信息（只读访问页顶部信息条用）
  accessCount?: number
  maxAccessCount?: number
  expiresAt?: string
  effectiveAt?: string
  hasPassword?: boolean
  remark?: string
}

// 创建分享（POST /api/share）
export async function createShare(body: CreateShareBody): Promise<{ token: string }> {
  return apiCall('/api/share', {
    method: 'POST',
    json: body,
  })
}

// 列出我的分享（GET /api/share）
export async function listShares(): Promise<{ shares: ShareItem[] }> {
  return apiCall('/api/share')
}

// 删除分享（DELETE /api/share/{id}）
export async function deleteShare(id: string) {
  return apiCall(`/api/share/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

// 本次访问的标识：同一标签页内保持不变，刷新/新标签页算新一次访问。
// 后端按 token + 该 id 去重，只对一次访问的首个请求累加 access_count，
// 否则同一次浏览里的目录下钻、内容加载会把次数刷爆（max=1 时直接打不开）。
function shareVisitId(token: string): string {
  const key = 'workbench-share-visit:' + token
  try {
    let v = sessionStorage.getItem(key)
    if (!v) {
      v = globalThis.crypto?.randomUUID?.()
        ?? `${Date.now()}-${Math.random().toString(16).slice(2)}`
      sessionStorage.setItem(key, v)
    }
    return v
  } catch {
    return ''
  }
}

// 访问分享数据（GET/POST /api/share/{token}）
//   GET  — 获取目录列表或文件元信息
//   POST — 获取文件内容（带密码时用 POST）
export async function getShareData(token: string, path?: string, password?: string): Promise<ShareData> {
  let url = `/api/share/${encodeURIComponent(token)}`
  if (path) url += `?path=${encodeURIComponent(path)}`
  const visit = shareVisitId(token)
  const opts: RequestInit = visit ? { headers: { 'X-Share-Visit': visit } } : {}
  if (password) {
    opts.method = 'POST'
    opts.headers = { 'Content-Type': 'application/json', ...(visit ? { 'X-Share-Visit': visit } : {}) }
    opts.body = JSON.stringify({ password })
  }
  return apiCall(url, opts)
}
