// Stage 10.1A-2 Mode A Vite 运行时守卫（Node --import preload）。
// 仅测试使用：
// - 校验冻结清单/文件/树/清单摘要哈希；
// - fs 读取白名单（frontend + runRoot），写白名单（runRoot + frontend/node_modules）；
// - 拦截未授权子进程/Worker/外网连接；
// - ESM loader 阻断 allowlist 之外的 import（含动态 import）；
// - fs.watch 覆盖清单父目录 + inotify fdinfo 覆盖核验 + 看门狗心跳/事件/校验超时/溢出检测；
// - 违规写入 sentinel 与状态文件并退出 Vite。

import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';

const origFs = {
  readFileSync: fs.readFileSync.bind(fs),
  writeFileSync: fs.writeFileSync.bind(fs),
  appendFileSync: fs.appendFileSync.bind(fs),
  renameSync: fs.renameSync.bind(fs),
  existsSync: fs.existsSync.bind(fs),
  readdirSync: fs.readdirSync.bind(fs),
  lstatSync: fs.lstatSync.bind(fs),
  statSync: fs.statSync.bind(fs),
  readlinkSync: fs.readlinkSync.bind(fs),
  watch: fs.watch.bind(fs),
  realpathSync: fs.realpathSync.bind(fs),
  mkdirSync: fs.mkdirSync.bind(fs),
};

const require = createRequire(import.meta.url);
const cp = require('node:child_process');
const wt = require('node:worker_threads');
const http = require('node:http');
const https = require('node:https');
const net = require('node:net');
const tls = require('node:tls');
const modBuiltin = require('node:module');
const fsPromises = require('node:fs/promises');

const RUN_ID = process.env.WB_E2E_RUN_ID || '';
const ROLE = process.env.WB_E2E_ROLE || '';
const MANIFEST_FILE = process.env.WB_E2E_VITE_MANIFEST || '';
const STATE_FILE = process.env.WB_E2E_GUARD_STATE_FILE || '';
const GUARD_LOG = process.env.WB_E2E_GUARD_LOG || '';
const GUARD_FILE = process.env.WB_E2E_GUARD_FILE || '';
const GUARD_LOADER = process.env.WB_E2E_GUARD_LOADER || '';
const EXPECTED_CONFIG_DIGEST = process.env.WB_E2E_VITE_CONFIG_DIGEST || '';
const VIOLATION_SENTINEL = STATE_FILE ? `${STATE_FILE}.violation` : '';

function parseAllowedRoots() {
  try {
    const parsed = JSON.parse(process.env.WB_E2E_GUARD_ALLOWED_ROOTS || '[]');
    if (!Array.isArray(parsed) || parsed.length === 0) return { read: [], write: [] };
    const read = [];
    const write = [];
    for (const raw of parsed) {
      const resolved = path.resolve(String(raw));
      let real = resolved;
      try {
        real = origFs.realpathSync(resolved);
      } catch {
        // keep resolved
      }
      for (const root of new Set([resolved, real])) {
        read.push(root);
        const nm = path.join(root, 'node_modules');
        if (origFs.existsSync(nm)) write.push(nm);
        else write.push(root);
      }
    }
    return { read, write };
  } catch {
    return { read: [], write: [] };
  }
}

const ALLOWED = parseAllowedRoots();

const state = {
  guardStatus: 'starting',
  violations: [],
  watcherHeartbeat: Date.now(),
  watchdogHeartbeat: Date.now(),
  watcherSeq: 0,
  coverage: [],
  inotifyFds: 0,
  inotifyWatches: 0,
  watcherCoverageComplete: false,
  verifyDurationMs: 0,
  eventLatencyMs: 0,
  esbuildSpawns: 0,
  workerCreates: 0,
  startedAt: new Date().toISOString(),
  pid: process.pid,
};

function logGuard(line) {
  if (!GUARD_LOG) return;
  try {
    origFs.appendFileSync(GUARD_LOG, `${new Date().toISOString()} ${line}\n`, { mode: 0o600 });
  } catch {
    // ignore log write failures
  }
}

function writeStateSync() {
  if (!STATE_FILE || !wt.isMainThread) return;
  try {
    const tmp = `${STATE_FILE}.tmp`;
    origFs.writeFileSync(tmp, JSON.stringify(state), { mode: 0o600 });
    origFs.renameSync(tmp, STATE_FILE);
  } catch {
    // 写状态失败按致命处理
    process.exit(1);
  }
}

function writeSentinel(kind, detail) {
  if (!VIOLATION_SENTINEL) return;
  try {
    origFs.writeFileSync(
      VIOLATION_SENTINEL,
      JSON.stringify({ kind, detail: String(detail).slice(0, 300), at: new Date().toISOString() }),
      { mode: 0o600 },
    );
  } catch {
    // ignore
  }
}

function violation(kind, detail) {
  state.violations.push({ kind, detail: String(detail).slice(0, 300), at: new Date().toISOString() });
  state.guardStatus = 'violation';
  writeSentinel(kind, detail);
  writeStateSync();
  logGuard(`VIOLATION ${kind} ${detail}`);
  try {
    process.stderr.write(`[vite-runtime-guard] VIOLATION ${kind}: ${detail}\n`);
  } catch {
    // ignore
  }
  process.exit(1);
}

function isLoopbackHost(host) {
  if (host === undefined || host === null || host === '') return true;
  const h = String(host).toLowerCase().replace(/^\[|\]$/g, '');
  return h === '127.0.0.1' || h === 'localhost' || h === '::1';
}

function hostFromOptions(args) {
  const first = args[0];
  if (typeof first === 'string' || first instanceof URL) {
    try {
      return new URL(String(first)).hostname;
    } catch {
      return '';
    }
  }
  let opts = null;
  if (first && typeof first === 'object') opts = first;
  else if (args[1] && typeof args[1] === 'object') opts = args[1];
  if (!opts) return 'localhost';
  if (typeof opts.hostname === 'string') return opts.hostname;
  if (typeof opts.host === 'string') {
    const h = opts.host;
    const idx = h.lastIndexOf(':');
    if (h.startsWith('[') && h.endsWith(']')) return h.slice(1, -1);
    if (idx > 0 && h.indexOf(':') === idx) return h.slice(0, idx);
    return h;
  }
  if (opts.path) return 'localhost';
  return 'localhost';
}

function isAllowedEsbuild(cmd, args, needPing) {
  const cmdStr = String(cmd || '');
  const base = path.basename(cmdStr).toLowerCase();
  const arr = Array.isArray(args) ? args.map(String) : [];
  const looksEsbuild = base === 'esbuild' || base.startsWith('esbuild') || cmdStr.includes('/esbuild') || cmdStr.includes('/@esbuild/');
  if (!looksEsbuild) return false;
  const hasService = arr.some((a) => a.includes('--service=0.21.5'));
  const hasPing = arr.some((a) => a === '--ping');
  return hasService && (!needPing || hasPing);
}

function realPathForCheck(p) {
  let resolved = path.resolve(p);
  try {
    resolved = origFs.realpathSync(resolved);
  } catch {
    try {
      const dir = origFs.realpathSync(path.dirname(resolved));
      resolved = path.join(dir, path.basename(resolved));
    } catch {
      // keep resolved
    }
  }
  return resolved;
}

function isWithin(realPath, roots) {
  return roots.some((root) => realPath === root || realPath.startsWith(root + path.sep));
}

const FS_SPECIAL_READ = [
  '/dev/null',
  '/dev/urandom',
  '/dev/random',
  '/etc/localtime',
  '/proc/version',
  '/proc/cpuinfo',
  '/proc/meminfo',
  '/proc/self',
  `/proc/${process.pid}`,
];

function checkFsPath(kind, api, rawPath) {
  if (typeof rawPath === 'number') return;
  let str = null;
  if (typeof rawPath === 'string') str = rawPath;
  else if (rawPath instanceof URL) {
    if (rawPath.protocol !== 'file:') {
      violation('fs_blocked', `${kind} ${api}: non-file URL ${rawPath.protocol}`);
    }
    str = decodeURIComponent(rawPath.pathname);
  } else if (Buffer.isBuffer(rawPath)) str = rawPath.toString('utf8');
  else if (rawPath && typeof rawPath === 'object' && typeof rawPath.href === 'string') str = rawPath.href;
  if (!str) return;
  const real = realPathForCheck(str);
  if (isWithin(real, ALLOWED.read)) return;
  if (kind === 'read') {
    for (const special of FS_SPECIAL_READ) {
      if (real === special || real.startsWith(special + path.sep)) return;
    }
  }
  if (kind === 'write' && isWithin(real, ALLOWED.write)) return;
  if (kind === 'probe') {
    // Node 包解析会沿父目录探测不存在的可选依赖与祖先目录；仅放行不存在路径或目录的元数据探测，已存在文件仍拒绝。
    try {
      const st = origFs.lstatSync(str);
      if (st.isDirectory()) return;
      violation('fs_blocked', `${kind} ${api}: ${real}`);
    } catch (err) {
      if (err && (err.code === 'ENOENT' || err.code === 'ENOTDIR')) return;
      violation('fs_blocked', `${kind} ${api}: ${real}`);
    }
  }
  violation('fs_blocked', `${kind} ${api}: ${real}`);
}

function wrapFsFunction(target, name, kind) {
  const original = target[name];
  if (typeof original !== 'function') return;
  const wrapped = function guardedFs(...args) {
    if (args.length > 0) checkFsPath(kind, name, args[0]);
    return original.apply(this, args);
  };
  if (typeof original.native === 'function') {
    const origNative = original.native;
    wrapped.native = function guardedNative(...args) {
      if (args.length > 0) checkFsPath(kind, `${name}.native`, args[0]);
      return origNative.apply(this, args);
    };
  }
  for (const key of Object.keys(original)) {
    if (key in wrapped) continue;
    try {
      wrapped[key] = original[key];
    } catch {
      // ignore non-copyable properties
    }
  }
  target[name] = wrapped;
}

function installFsGuard() {
  if (!ALLOWED.read.length) {
    violation('guard_misconfigured', 'WB_E2E_GUARD_ALLOWED_ROOTS missing');
  }
  const readFns = [
    'readFile',
    'readFileSync',
    'createReadStream',
    'open',
    'openSync',
    'readdir',
    'readdirSync',
    'realpath',
    'realpathSync',
    'readlink',
    'readlinkSync',
    'watch',
    'watchFile',
  ];
  const writeFns = [
    'writeFile',
    'writeFileSync',
    'appendFile',
    'appendFileSync',
    'createWriteStream',
    'mkdir',
    'mkdirSync',
    'rm',
    'rmSync',
    'unlink',
    'unlinkSync',
    'rename',
    'renameSync',
    'copyFile',
    'copyFileSync',
    'chmod',
    'chmodSync',
    'truncate',
    'truncateSync',
  ];
  const probeFns = ['stat', 'statSync', 'lstat', 'lstatSync', 'access', 'accessSync', 'existsSync'];
  for (const name of readFns) wrapFsFunction(fs, name, 'read');
  for (const name of probeFns) wrapFsFunction(fs, name, 'probe');
  for (const name of writeFns) wrapFsFunction(fs, name, 'write');
  const promRead = ['readFile', 'open', 'readdir', 'realpath', 'readlink', 'watch'];
  const promProbe = ['stat', 'lstat', 'access'];
  const promWrite = ['writeFile', 'appendFile', 'mkdir', 'rm', 'unlink', 'rename', 'copyFile', 'chmod', 'truncate'];
  if (fsPromises) {
    for (const name of promRead) wrapFsFunction(fsPromises, name, 'read');
    for (const name of promProbe) wrapFsFunction(fsPromises, name, 'probe');
    for (const name of promWrite) wrapFsFunction(fsPromises, name, 'write');
  }
  const promises = fs.promises;
  if (promises && promises !== fsPromises) {
    for (const name of promRead) wrapFsFunction(promises, name, 'read');
    for (const name of promProbe) wrapFsFunction(promises, name, 'probe');
    for (const name of promWrite) wrapFsFunction(promises, name, 'write');
  }
}

function registerLoader() {
  if (!GUARD_LOADER) {
    violation('loader_unavailable', 'WB_E2E_GUARD_LOADER not set');
  }
  if (typeof modBuiltin.register !== 'function') {
    violation('loader_unavailable', 'node:module register unavailable');
  }
  try {
    modBuiltin.register(pathToFileURL(GUARD_LOADER).href, pathToFileURL(import.meta.filename || GUARD_FILE).href);
  } catch (err) {
    violation('loader_unavailable', err && err.message);
  }
}

function installPatches() {
  const origSpawn = cp.spawn;
  cp.spawn = function guardedSpawn(cmd, args, options) {
    if (!isAllowedEsbuild(cmd, args, true)) {
      violation('spawn_blocked', `${cmd} ${Array.isArray(args) ? args.join(' ') : ''}`);
    }
    state.esbuildSpawns += 1;
    writeStateSync();
    return origSpawn.call(this, cmd, args, options);
  };

  const origSpawnSync = cp.spawnSync;
  cp.spawnSync = function guardedSpawnSync(cmd, args, options) {
    if (!isAllowedEsbuild(cmd, args, false)) {
      violation('spawnSync_blocked', `${cmd}`);
    }
    state.esbuildSpawns += 1;
    writeStateSync();
    return origSpawnSync.call(this, cmd, args, options);
  };

  for (const name of ['exec', 'execFile', 'execSync']) {
    cp[name] = function guardedExec(cmd) {
      violation(`${name}_blocked`, String(cmd));
    };
  }
  const origExecFileSync = cp.execFileSync;
  cp.execFileSync = function guardedExecFileSync(cmd, args, options) {
    if (!isAllowedEsbuild(cmd, args, false)) {
      violation('execFileSync_blocked', `${cmd}`);
    }
    state.esbuildSpawns += 1;
    writeStateSync();
    return origExecFileSync.call(this, cmd, args, options);
  };
  cp.fork = function guardedFork(modulePath) {
    violation('fork_blocked', String(modulePath));
  };

  const OrigWorker = wt.Worker;
  class GuardedWorker extends OrigWorker {
    constructor(filename, options = {}) {
      const stack = new Error().stack || '';
      const data = options && options.workerData;
      const allowed =
        String(filename).includes('/esbuild/') &&
        String(filename).endsWith('/esbuild/lib/main.js') &&
        data &&
        data.esbuildVersion === '0.21.5' &&
        stack.includes('esbuild/lib/main.js');
      if (!allowed) {
        violation('worker_blocked', String(filename));
      }
      const nextOpts = { ...options };
      if (GUARD_FILE) {
        const existing = Array.isArray(nextOpts.execArgv) ? nextOpts.execArgv.slice() : [];
        if (!existing.some((a) => String(a).includes(`--import=${GUARD_FILE}`))) {
          existing.push(`--import=${GUARD_FILE}`);
        }
        nextOpts.execArgv = existing;
      }
      super(filename, nextOpts);
      state.workerCreates += 1;
      writeStateSync();
    }
  }
  wt.Worker = GuardedWorker;

  function wrapHttp(obj, scheme) {
    const origRequest = obj.request;
    obj.request = function guardedRequest(...args) {
      const host = hostFromOptions(args);
      if (!isLoopbackHost(host)) {
        violation('outbound_http_blocked', `${scheme}://${host}`);
      }
      return origRequest.apply(this, args);
    };
    const origGet = obj.get;
    obj.get = function guardedGet(...args) {
      const host = hostFromOptions(args);
      if (!isLoopbackHost(host)) {
        violation('outbound_http_blocked', `${scheme}://${host}`);
      }
      return origGet.apply(this, args);
    };
  }
  wrapHttp(http, 'http');
  wrapHttp(https, 'https');

  const origNetConnect = net.connect;
  net.connect = function guardedConnect(...args) {
    const host = hostFromOptions(args);
    if (!isLoopbackHost(host)) {
      violation('outbound_net_blocked', String(host));
    }
    return origNetConnect.apply(this, args);
  };
  net.createConnection = net.connect;
  const origTlsConnect = tls.connect;
  tls.connect = function guardedTlsConnect(...args) {
    const host = hostFromOptions(args);
    if (!isLoopbackHost(host)) {
      violation('outbound_tls_blocked', String(host));
    }
    return origTlsConnect.apply(this, args);
  };

  if (typeof globalThis.fetch === 'function') {
    const origFetch = globalThis.fetch;
    globalThis.fetch = function guardedFetch(input, init) {
      let host = '';
      try {
        const u = typeof input === 'string' || input instanceof URL ? new URL(String(input)) : new URL(String(input.url));
        host = u.hostname;
      } catch {
        host = '';
      }
      if (!isLoopbackHost(host)) {
        violation('outbound_fetch_blocked', host);
      }
      return origFetch(input, init);
    };
  }

  installFsGuard();

  if (modBuiltin.syncBuiltinESMExports) {
    modBuiltin.syncBuiltinESMExports();
  }
}

function sha256File(file) {
  return crypto.createHash('sha256').update(origFs.readFileSync(file)).digest('hex');
}

function hashTree(root) {
  const hash = crypto.createHash('sha256');
  function walk(rel) {
    const absDir = rel ? path.join(root, rel) : root;
    const entries = origFs.readdirSync(absDir).slice().sort();
    for (const name of entries) {
      const relPath = rel ? `${rel}/${name}` : name;
      const absPath = path.join(root, relPath);
      const st = origFs.lstatSync(absPath);
      if (st.isSymbolicLink()) {
        const target = origFs.readlinkSync(absPath);
        hash.update(`L\0${relPath}\0${target}\n`);
      } else if (st.isDirectory()) {
        hash.update(`D\0${relPath}\n`);
        walk(relPath);
      } else if (st.isFile()) {
        const fh = crypto.createHash('sha256').update(origFs.readFileSync(absPath)).digest('hex');
        hash.update(`F\0${relPath}\0${fh}\n`);
      } else {
        hash.update(`O\0${relPath}\0${st.mode}\n`);
      }
    }
  }
  walk('');
  return hash.digest('hex');
}

function loadManifest() {
  if (!MANIFEST_FILE) violation('manifest_missing', 'WB_E2E_VITE_MANIFEST not set');
  let raw;
  try {
    raw = origFs.readFileSync(MANIFEST_FILE);
  } catch (err) {
    violation('manifest_missing', err && err.message);
  }
  if (EXPECTED_CONFIG_DIGEST) {
    const digest = crypto.createHash('sha256').update(raw).digest('hex');
    if (digest !== EXPECTED_CONFIG_DIGEST) {
      violation('config_changed', `manifest digest mismatch: ${digest}`);
    }
  }
  try {
    return JSON.parse(raw.toString('utf8'));
  } catch (err) {
    violation('manifest_invalid', err && err.message);
  }
}

let manifest = null;
let watchers = [];
let verifyTimer = null;
let pendingEventAt = 0;
let lastTickAt = Date.now();
let tickCount = 0;
const expectedDirInodes = new Set();

function verifyManifestFiles() {
  let mismatch = null;
  const started = Date.now();
  if (EXPECTED_CONFIG_DIGEST) {
    try {
      const manifestHash = crypto.createHash('sha256').update(origFs.readFileSync(MANIFEST_FILE)).digest('hex');
      if (manifestHash !== EXPECTED_CONFIG_DIGEST) {
        mismatch = 'manifest digest mismatch during verify';
      }
    } catch (err) {
      mismatch = `manifest read failed: ${err && err.message}`;
    }
  }
  if (!mismatch) {
    for (const f of manifest.files || []) {
      if (f.exists === false) {
        if (origFs.existsSync(f.path)) {
          mismatch = `absent file appeared: ${f.path}`;
          break;
        }
        continue;
      }
      try {
        const hash = sha256File(f.path);
        if (hash !== f.sha256) {
          mismatch = `hash mismatch: ${f.path}`;
          break;
        }
      } catch (err) {
        mismatch = `read failed: ${f.path}: ${err && err.message}`;
        break;
      }
    }
  }
  if (!mismatch) {
    for (const t of manifest.trees || []) {
      try {
        const hash = hashTree(t.path);
        if (hash !== t.sha256) {
          mismatch = `tree hash mismatch: ${t.path}`;
          break;
        }
      } catch (err) {
        mismatch = `tree read failed: ${t.path}: ${err && err.message}`;
        break;
      }
    }
  }
  if (mismatch) violation('config_changed', mismatch);
  state.verifyDurationMs = Date.now() - started;
  if (state.verifyDurationMs > 1500) {
    violation('watcher_verify_timeout', `verify took ${state.verifyDurationMs}ms`);
  }
}

function inspectInotify() {
  const observed = new Set();
  let fdCount = 0;
  let watchCount = 0;
  let fdNames = [];
  try {
    fdNames = origFs.readdirSync('/proc/self/fd');
  } catch (err) {
    violation('watcher_unavailable', `read /proc/self/fd: ${err && err.message}`);
  }
  for (const name of fdNames) {
    if (!/^\d+$/.test(name)) continue;
    let target = '';
    try {
      target = origFs.readlinkSync(`/proc/self/fd/${name}`);
    } catch {
      continue;
    }
    if (!target.includes('inotify')) continue;
    fdCount += 1;
    let info = '';
    try {
      info = origFs.readFileSync(`/proc/self/fdinfo/${name}`, 'utf8');
    } catch (err) {
      violation('watcher_unavailable', `read fdinfo ${name}: ${err && err.message}`);
    }
    for (const line of info.split('\n')) {
      const m = line.match(/^inotify wd:\S+ ino:([0-9a-fA-F]+) /);
      if (m) {
        watchCount += 1;
        observed.add(String(parseInt(m[1], 16)));
      }
    }
  }
  state.inotifyFds = fdCount;
  state.inotifyWatches = watchCount;
  const missing = [];
  for (const ino of expectedDirInodes) {
    if (!observed.has(ino)) missing.push(ino);
  }
  state.watcherCoverageComplete = fdCount > 0 && missing.length === 0;
  if (fdCount === 0) {
    violation('watcher_unavailable', 'no inotify fd found');
  }
  if (missing.length > 0) {
    violation('watcher_coverage_incomplete', `missing inodes=${missing.join(',')}`);
  }
}

function checkSentinel() {
  if (!VIOLATION_SENTINEL) return;
  if (origFs.existsSync(VIOLATION_SENTINEL)) {
    let detail = '';
    try {
      detail = origFs.readFileSync(VIOLATION_SENTINEL, 'utf8').slice(0, 300);
    } catch {
      detail = 'sentinel present';
    }
    violation('external_violation', detail);
  }
}

function scheduleVerify() {
  if (verifyTimer) {
    if (!pendingEventAt) pendingEventAt = Date.now();
    return;
  }
  if (!pendingEventAt) pendingEventAt = Date.now();
  verifyTimer = setTimeout(() => {
    verifyTimer = null;
    const now = Date.now();
    state.eventLatencyMs = now - pendingEventAt;
    pendingEventAt = 0;
    if (state.eventLatencyMs > 1000) {
      violation('watcher_event_timeout', `event processing latency ${state.eventLatencyMs}ms`);
    }
    state.watcherSeq += 1;
    verifyManifestFiles();
    state.watcherHeartbeat = Date.now();
    writeStateSync();
  }, 25);
}

function startMainGuard() {
  installPatches();
  registerLoader();
  manifest = loadManifest();
  verifyManifestFiles();

  const parents = Array.isArray(manifest.parents) ? manifest.parents : [];
  for (const dir of parents) {
    try {
      expectedDirInodes.add(String(origFs.statSync(dir).ino));
    } catch (err) {
      violation('watcher_unavailable', `stat ${dir}: ${err && err.message}`);
    }
    let watcher;
    try {
      watcher = origFs.watch(dir, { persistent: true }, () => scheduleVerify());
    } catch (err) {
      violation('watcher_unavailable', `${dir}: ${err && err.message}`);
    }
    watcher.on('error', (err) => violation('watcher_error', `${dir}: ${err && err.message}`));
    watcher.on('close', () => violation('watcher_closed', dir));
    if (typeof watcher.unref === 'function') watcher.unref();
    watchers.push(watcher);
  }
  state.coverage = parents.slice();
  inspectInotify();
  state.guardStatus = 'ok';
  const now = Date.now();
  state.watcherHeartbeat = now;
  state.watchdogHeartbeat = now;
  lastTickAt = now;
  writeStateSync();
  logGuard(
    `guard ready files=${(manifest.files || []).length} trees=${(manifest.trees || []).length} dirs=${parents.length} inotifyFds=${state.inotifyFds}`,
  );

  const watchdog = setInterval(() => {
    const now = Date.now();
    if (now - lastTickAt > 1200) {
      violation('watcher_stalled', `watchdog tick late by ${now - lastTickAt}ms`);
    }
    lastTickAt = now;
    tickCount += 1;
    checkSentinel();
    inspectInotify();
    state.watchdogHeartbeat = now;
    if (tickCount % 4 === 0) {
      verifyManifestFiles();
      state.watcherHeartbeat = Date.now();
    } else if (tickCount % 2 === 0) {
      state.watcherHeartbeat = Date.now();
    }
    writeStateSync();
  }, 250);
  if (typeof watchdog.unref === 'function') watchdog.unref();
}

if (wt.isMainThread) {
  startMainGuard();
} else {
  // Worker（esbuild service）内安装拦截补丁与 loader；不启动 watcher/不写主状态。
  installPatches();
  registerLoader();
}
