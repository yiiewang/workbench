import fs from 'node:fs';
import path from 'node:path';

/**
 * Stage 10.1A-2 Mode A 测试专用 Vite 代理守卫插件。
 * - 仅允许已声明的 /api -> 本次 Go 后端代理；配置被篡改时直接 503。
 * - /__e2e/vite-identity 仅校验 X-E2E-Nonce 存在且为 64 hex（不校验值、不回显）。
 * - 为经 Vite 代理的 /api/* 响应注入实例 token（由冻结配置中的 proxyRes 钩子完成）。
 */
export function makeE2EProxyPlugin(opts) {
  const {
    backendTarget,
    instanceToken,
    proxyRoutes,
    guardStateFile,
    startedAt,
  } = opts;
  const configDigest = process.env.WB_E2E_VITE_CONFIG_DIGEST || '';

  function readGuardState() {
    try {
      return JSON.parse(fs.readFileSync(guardStateFile, 'utf8'));
    } catch {
      return null;
    }
  }

  function proxyConfigValid(server) {
    const proxy = (server.config && server.config.server && server.config.server.proxy) || {};
    const keys = Object.keys(proxy);
    const entry = proxy['/api'];
    return (
      keys.length === 1 &&
      keys[0] === '/api' &&
      entry &&
      typeof entry === 'object' &&
      entry.target === backendTarget &&
      !entry.rewrite &&
      !entry.router &&
      !entry.bypass &&
      proxyRoutes.length === 1 &&
      proxyRoutes[0].prefix === '/api' &&
      proxyRoutes[0].target === backendTarget
    );
  }

  return {
    name: 'workbench-e2e-proxy-guard',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const rawUrl = req.url || '';
        const pathname = rawUrl.split('?')[0];

        if (pathname === '/__e2e/vite-identity') {
          const nonce = req.headers['x-e2e-nonce'];
          if (typeof nonce !== 'string' || !/^[0-9a-f]{64}$/.test(nonce)) {
            res.statusCode = 403;
            res.setHeader('Content-Type', 'application/json; charset=utf-8');
            res.end(JSON.stringify({ error: 'forbidden' }));
            return;
          }
          const guard = readGuardState();
          const guardOk = !!(guard && guard.guardStatus === 'ok' && Array.isArray(guard.violations) && guard.violations.length === 0);
          const body = {
            instanceToken,
            configDigest,
            proxyRoutes,
            guardStatus: guardOk ? 'ok' : 'violation',
            watcherHeartbeat: guard ? guard.watcherHeartbeat : 0,
            startedAt,
          };
          res.statusCode = 200;
          res.setHeader('Content-Type', 'application/json; charset=utf-8');
          res.setHeader('Cache-Control', 'no-store');
          res.end(JSON.stringify(body));
          return;
        }

        if (pathname === '/api' || pathname.startsWith('/api/')) {
          if (!proxyConfigValid(server)) {
            res.statusCode = 503;
            res.setHeader('Content-Type', 'application/json; charset=utf-8');
            res.end(JSON.stringify({ error: 'e2e proxy route mismatch' }));
            return;
          }
        }
        next();
      });
    },
  };
}
