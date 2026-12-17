// ============================================================
// common.ts - workbench 前端共用工具函数（被主界面与看板共用）
// 由原 static/js/common.js 改造为 ES module：所有顶层声明加 export。
// ============================================================
import { showToast as toastShow } from '../composables/useToast'
import {
  beginBusinessAction,
  completeBusinessActionFailure,
  completeBusinessActionSuccess,
} from '../platform/events/business'

// 统一的 localStorage key
export const STORAGE_KEY_TOKEN = 'workbench_auth_token';
export const STORAGE_KEY_USER = 'workbench-current-user';
export const STORAGE_KEY_ORG = 'workbench-current-org';
export const STORAGE_KEY_FEATURES = 'workbench-current-features';

// ============================================================
// 认证工具
// ============================================================

/** 从 localStorage 读取 token */
export function getAuthToken() {
  return localStorage.getItem(STORAGE_KEY_TOKEN) || '';
}

/** 读取当前组织 id（localStorage 持久化，无则 null） */
export function getCurrentOrgId(): number | null {
  const v = localStorage.getItem(STORAGE_KEY_ORG);
  if (!v) return null;
  const n = Number(v);
  return Number.isFinite(n) && n > 0 ? n : null;
}

/** 持久化当前组织 id（null 表示清除） */
export function setCurrentOrgId(id: number | null) {
  if (id == null) localStorage.removeItem(STORAGE_KEY_ORG);
  else localStorage.setItem(STORAGE_KEY_ORG, String(id));
}

/** 读取当前组织启用的功能列表（localStorage 持久化，无则空数组） */
export function getFeatures(): string[] {
  try {
    const v = localStorage.getItem(STORAGE_KEY_FEATURES);
    if (!v) return [];
    const arr = JSON.parse(v);
    return Array.isArray(arr) ? arr : [];
  } catch {
    return [];
  }
}

/** 持久化当前组织启用的功能列表（null 表示清除） */
export function setFeatures(features: string[] | null) {
  if (features == null) localStorage.removeItem(STORAGE_KEY_FEATURES);
  else localStorage.setItem(STORAGE_KEY_FEATURES, JSON.stringify(features));
}

/** 获取请求头：Authorization（带 token 时）+ X-Org-Id（有当前组织时） */
export function authHeaders() {
  const headers: Record<string, string> = {};
  const token = getAuthToken();
  if (token) headers['Authorization'] = 'Bearer ' + token;
  const orgId = getCurrentOrgId();
  if (orgId) headers['X-Org-Id'] = String(orgId);
  return headers;
}

/** 带 token 的 fetch 包装 */
export function authFetch(url: string, opts: any = {}) {
  opts.headers = opts.headers || {};
  Object.assign(opts.headers, authHeaders());
  return fetch(url, opts);
}

/** 清除登录态 */
export function clearAuthState() {
  localStorage.removeItem(STORAGE_KEY_TOKEN);
  localStorage.removeItem(STORAGE_KEY_USER);
  localStorage.removeItem(STORAGE_KEY_ORG);
  localStorage.removeItem(STORAGE_KEY_FEATURES);
  // 分享密码缓存（share_pwd_<token>，创建分享时明文暂存）与登录身份无关，
  // 但登出时一并清掉，避免残留
  try {
    for (let i = localStorage.length - 1; i >= 0; i--) {
      const k = localStorage.key(i);
      if (k && k.startsWith('share_pwd_')) localStorage.removeItem(k);
    }
  } catch (_) { /* localStorage 不可用时忽略 */ }
}

/** 持久化登录态 */
export function saveAuthState(token: string, user: any) {
  localStorage.setItem(STORAGE_KEY_TOKEN, token);
  if (user) localStorage.setItem(STORAGE_KEY_USER, JSON.stringify(user));
}

/** 从 localStorage 恢复 user（离线兜底） */
export function restoreUser() {
  const saved = localStorage.getItem(STORAGE_KEY_USER);
  if (!saved) return null;
  try { return JSON.parse(saved); } catch (_) { return null; }
}

// ============================================================
// 标准响应信封 {code, msg, data} 解包
// ============================================================

// 业务状态码（与后端 internal/server/codes.go 保持一致，仅声明前端需要判断的码）
export const API_CODE = {
  OK:                 0,
  UNAUTHORIZED:       40101, // 需要登录
  INVALID_TOKEN:      40103, // token 无效或过期
  PASSWORD_NOT_SET:   40301, // 用户未设密码，引导 set-password
  PASSWORD_REQUIRED:  40304, // 分享需要密码
  INVALID_SHARE_PWD:  40305, // 分享密码错误
};

/** 401 全局处理：清除登录态并跳转登录页（保留当前路径作为 redirect） */
export function handleUnauthorized() {
  clearAuthState();
  const current = window.location.pathname + window.location.search;
  if (!current.startsWith('/login')) {
    window.location.href = '/login?redirect=' + encodeURIComponent(current);
  }
}

/**
 * 统一 JSON API 调用：自动带 token、解包 {code,msg,data} 信封。
 * 成功返回 data（裸载荷）；失败抛 Error（附带 code/msg/status/data 字段）。
 * 仅用于返回 JSON 信封的 API 端点；原始文件流（text/blob）仍用 authFetch。
 *
 * opts.json 传对象时自动设置 POST + JSON 请求头 + 序列化请求体。
 * 401 全局拦截：token 过期/无效时自动清除认证并跳转登录页，
 * 各调用方无需重复处理 401。
 */
export async function apiCall(url: string, opts: any = {}) {
  const { json, ...init } = opts;
  if (json !== undefined) {
    init.method = init.method || 'POST';
    init.headers = { 'Content-Type': 'application/json', ...(init.headers || {}) };
    init.body = JSON.stringify(json);
  }
  // 中性业务事件桥：仅在已注册观察者且命中白名单路由模板时生效；
  // 只传白名单动作标识/状态等安全元数据，不读取请求体、响应体、headers、query 或错误文本。
  const actionHandle = beginBusinessAction(String(init.method || 'GET').toUpperCase(), url);
  try {
    const resp = await authFetch(url, init);
    // 401 全局拦截：跳转登录页（排除 /api/login、/api/me 自身，避免循环；
    // 排除 /api/share——分享需要密码/密码错误时后端也返回 401，应走下方业务码分支弹密码框而非跳登录）
    if (resp.status === 401 && !url.startsWith('/api/login') && !url.startsWith('/api/me') && !url.startsWith('/api/share')) {
      handleUnauthorized();
      const err: any = new Error('Unauthorized');
      err.status = 401;
      throw err;
    }
    let body: any = {};
    try { body = await resp.json(); } catch (_) { /* 非 JSON 响应 */ }
    if (!resp.ok || body.code !== API_CODE.OK) {
      const err: any = new Error(body.msg || `HTTP ${resp.status}`);
      err.code = body.code;
      err.msg = body.msg;
      err.status = resp.status;
      err.data = body.data;
      throw err;
    }
    completeBusinessActionSuccess(actionHandle, resp.status);
    return body.data;
  } catch (err: any) {
    const status = err && typeof err.status === 'number' ? err.status : 0;
    completeBusinessActionFailure(actionHandle, status, err);
    throw err;
  }
}

// ============================================================
// 通用工具函数
// ============================================================

/** HTML 转义 */
export function escapeHtml(str: any) {
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}

/** HTML 属性转义 */

/** 复制文本到剪贴板（带 fallback） */
export function copyToClipboard(text: string) {
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).catch(() => fallbackCopy(text));
  } else {
    fallbackCopy(text);
  }
}

function fallbackCopy(text: string) {
  const input = document.createElement('textarea');
  input.value = text;
  input.style.position = 'fixed';
  input.style.opacity = '0';
  document.body.appendChild(input);
  input.select();
  try { (document as any).execCommand('copy'); } catch(e) {}
  document.body.removeChild(input);
}

/** 格式化文件大小 */
export function formatSize(bytes: number) {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(1024));
  return (bytes / Math.pow(1024, i)).toFixed(i > 0 ? 1 : 0) + ' ' + units[i];
}

/** 格式化已用时长（毫秒 → 12s / 3m05s / 1h02m），用于运行中步骤本地走秒 */
export function formatElapsed(ms: number) {
  const total = Math.max(0, Math.round(ms / 1000));
  if (total < 60) return total + 's';
  const m = Math.floor(total / 60);
  if (m < 60) return m + 'm' + String(total % 60).padStart(2, '0') + 's';
  return Math.floor(m / 60) + 'h' + String(m % 60).padStart(2, '0') + 'm';
}

/** 格式化已完成耗时（毫秒 → 820ms / 2.4s / 2m28s）：秒级以下保留毫秒精度 */
export function formatDuration(ms: number) {
  if (ms < 1000) return Math.max(0, Math.round(ms)) + 'ms';
  if (ms < 10_000) return (ms / 1000).toFixed(1).replace(/\.0$/, '') + 's';
  return formatElapsed(ms);
}

/** Toast 提示：兼容旧调用入口，实现委托给 composables/useToast.ts + components/ui/Toast.vue */
export function showToast(msg: string) {
  toastShow(msg);
}

/** 从错误对象提取可展示消息：优先业务码 msg，其次 Error.message，最后兜底文案 */
export function errMsg(e: any, fallback = '操作失败'): string {
  return e?.msg || e?.message || fallback;
}

/** JSON 美化输出（对象/数组展示用） */
export function prettyJson(v: any): string {
  return JSON.stringify(v, null, 2);
}

/** base64 解码为 Uint8Array */
export function base64ToBytes(b64: string) {
  const binary = atob(b64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
  return bytes;
}

/** base64 → 文本字符串 */
// 图片不走二进制卡片（有独立预览分支），不要加入此表
const BINARY_EXTS = [
  // 压缩包 / 打包产物
  'zip','tar','gz','tgz','rar','7z','bz2','xz','zst','lz4','cab','iso','dmg','jar','war','apk','ipa',
  // 可执行 / 库 / 目标文件
  'exe','dll','so','dylib','bin','elf','o','obj','a','lib','class','pyc','pyo','wasm','node','pdb','msi',
  // 字体
  'ttf','otf','woff','woff2','eot',
  // 二进制文档 / 媒体 / 数据库
  'pdf','doc','docx','xls','xlsx','ppt','pptx','odt','ods',
  'mp3','wav','flac','ogg','m4a','aac','mp4','mov','avi','mkv','webm',
  'db','sqlite','sqlite3','dat','pkl','npy','npz','onnx',
];

/** 判断扩展名是否为二进制文件（无扩展名的二进制靠内容嗅探，见 looksBinary） */
export function isBinaryExt(ext: string) {
  return BINARY_EXTS.includes(String(ext || '').toLowerCase());
}

/**
 * 内容嗅探：判断一段字节是否为二进制（用于无扩展名 / 未知扩展名的文件）。
 * 规则（只看前 8KB，避免大文件全量读取）：
 *   1. 出现 NUL 字节 → 二进制（ELF/PE 等可执行文件特征）
 *   2. 控制字符占比 > 2% → 二进制
 *   3. 不是合法 UTF-8（stream 模式，忽略末尾被截断的多字节字符）→ 二进制
 */
export function looksBinary(bytes: Uint8Array) {
  if (!bytes || bytes.length === 0) return false;
  const sample = bytes.length > 8192 ? bytes.subarray(0, 8192) : bytes;
  let control = 0;
  for (let i = 0; i < sample.length; i++) {
    const b = sample[i];
    if (b === 0) return true;
    if (b < 0x20 && b !== 0x09 && b !== 0x0a && b !== 0x0d && b !== 0x0c) control++;
  }
  if (control / sample.length > 0.02) return true;
  try {
    new TextDecoder('utf-8', { fatal: true }).decode(sample, { stream: true });
  } catch {
    return true;
  }
  return false;
}

/** 判断扩展名是否为图片 */
export function isImageExt(ext: string) {
  return ['png','jpg','jpeg','gif','svg','webp','ico'].includes(ext);
}

// 可在浏览器内直接播放的媒体类型 → 标准 MIME。
// 后端 contentType() 对媒体扩展名一律返回 application/octet-stream，而 <video>/<audio>
// 是严格按 MIME 判定能否播放的（不像 <img> 会嗅探字节），所以前端必须自己带上正确类型。
const MEDIA_MIME: Record<string, string> = {
  mp4: 'video/mp4', m4v: 'video/mp4', mov: 'video/quicktime',
  webm: 'video/webm', ogv: 'video/ogg', mkv: 'video/x-matroska',
  mp3: 'audio/mpeg', m4a: 'audio/mp4', aac: 'audio/aac',
  wav: 'audio/wav', ogg: 'audio/ogg', oga: 'audio/ogg', flac: 'audio/flac',
};

const VIDEO_EXTS = ['mp4','m4v','mov','webm','ogv','mkv'];
const AUDIO_EXTS = ['mp3','m4a','aac','wav','ogg','oga','flac'];

/** 判断扩展名是否为可直接播放的视频 */
export function isVideoExt(ext: string) {
  return VIDEO_EXTS.includes(String(ext || '').toLowerCase());
}

/** 判断扩展名是否为可直接播放的音频 */
export function isAudioExt(ext: string) {
  return AUDIO_EXTS.includes(String(ext || '').toLowerCase());
}

/** 媒体扩展名 → MIME；非媒体返回 '' */
export function mediaMime(ext: string) {
  return MEDIA_MIME[String(ext || '').toLowerCase()] || '';
}

/** 从文件路径提取扩展名（不含点号，小写）；无扩展名返回 ''（不会把整个文件名当扩展名） */
export function extFromPath(path: string) {
  const name = baseName(path);
  const i = name.lastIndexOf('.');
  if (i <= 0) return '';
  return name.slice(i + 1).toLowerCase();
}

/** 从文件路径提取文件名 */
export function baseName(path: string) {
  return String(path || '').split('/').pop() || 'file';
}
