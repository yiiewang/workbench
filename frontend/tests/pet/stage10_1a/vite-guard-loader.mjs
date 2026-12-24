// Stage 10.1A-2 Mode A ESM loader hook（仅测试使用）。
// 由 vite-runtime-guard.mjs 通过 module.register 注册：
// - 只允许 node: 内置与 allowlist 根目录（frontend 与 runRoot）内的 file: 导入；
// - 任何越界导入、外部 URL、data: 导入记录 violation sentinel 并拒绝。

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

function resolveRoot(raw) {
  const resolved = path.resolve(String(raw));
  try {
    return fs.realpathSync(resolved);
  } catch {
    return resolved;
  }
}

const ALLOWED_ROOTS = (() => {
  try {
    const parsed = JSON.parse(process.env.WB_E2E_GUARD_ALLOWED_ROOTS || '[]');
    if (!Array.isArray(parsed)) return [];
    const roots = new Set();
    for (const raw of parsed) {
      const text = String(raw);
      roots.add(path.resolve(text));
      roots.add(resolveRoot(text));
    }
    return Array.from(roots);
  } catch {
    return [];
  }
})();
const STATE_FILE = process.env.WB_E2E_GUARD_STATE_FILE || '';
const GUARD_LOG = process.env.WB_E2E_GUARD_LOG || '';
const realpathCache = new Map();

function recordViolation(kind, detail) {
  const text = `${new Date().toISOString()} VIOLATION ${kind} ${String(detail).slice(0, 300)}\n`;
  try {
    if (GUARD_LOG) fs.appendFileSync(GUARD_LOG, text, { mode: 0o600 });
  } catch {
    // ignore
  }
  try {
    if (STATE_FILE) {
      fs.writeFileSync(
        `${STATE_FILE}.violation`,
        JSON.stringify({ kind, detail: String(detail).slice(0, 300), at: new Date().toISOString() }),
        { mode: 0o600 },
      );
    }
  } catch {
    // ignore
  }
}

function realPathOf(filePath) {
  const cached = realpathCache.get(filePath);
  if (cached) return cached;
  let real = path.resolve(filePath);
  try {
    real = fs.realpathSync(real);
  } catch {
    // 不存在的路径按解析结果判断
  }
  realpathCache.set(filePath, real);
  return real;
}

function withinAllowedRoots(filePath) {
  if (!ALLOWED_ROOTS.length) return false;
  const real = realPathOf(filePath);
  return ALLOWED_ROOTS.some((root) => real === root || real.startsWith(root + path.sep));
}

export async function resolve(specifier, context, nextResolve) {
  if (specifier.startsWith('node:')) {
    return nextResolve(specifier, context);
  }
  const result = await nextResolve(specifier, context);
  const url = result && result.url;
  if (typeof url !== 'string') {
    recordViolation('import_blocked', `${specifier} -> ${String(url)}`);
    throw new Error(`[vite-runtime-guard] import_blocked: ${specifier}`);
  }
  if (url.startsWith('node:')) return result;
  if (url.startsWith('file:')) {
    const filePath = fileURLToPath(url);
    if (withinAllowedRoots(filePath)) return result;
    recordViolation('import_blocked', `${specifier} -> ${filePath}`);
    throw new Error(`[vite-runtime-guard] import_blocked: ${filePath}`);
  }
  recordViolation('import_blocked', `${specifier} -> ${url}`);
  throw new Error(`[vite-runtime-guard] import_blocked: ${url}`);
}

export async function load(url, context, nextLoad) {
  if (url.startsWith('file:')) {
    const filePath = fileURLToPath(url);
    if (!withinAllowedRoots(filePath)) {
      recordViolation('import_blocked', url);
      throw new Error(`[vite-runtime-guard] import_blocked: ${url}`);
    }
  }
  return nextLoad(url, context);
}
