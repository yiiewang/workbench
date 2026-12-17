import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve, extname, sep } from 'path'
import { createReadStream, existsSync, statSync } from 'fs'

// 仅开发服务器：从 gitignore 的 frontend/.local/sprite-pet-pets/ 提供本地临时 8×9 素材，
// 供 pet2d-lab.html 本地验证使用。apply: 'serve' 保证不会进入生产构建或 dist。
function pet2dLocalAssets(): Plugin {
  const baseDir = resolve(__dirname, '.local/sprite-pet-pets')
  const mime: Record<string, string> = {
    '.json': 'application/json; charset=utf-8',
    '.webp': 'image/webp',
    '.png': 'image/png',
    '.jpg': 'image/jpeg',
    '.jpeg': 'image/jpeg',
    '.svg': 'image/svg+xml',
  }
  return {
    name: 'pet2d-local-assets',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const rawUrl = req.url || ''
        if (!rawUrl.startsWith('/pet2d-local/')) return next()
        let rel: string
        try {
          rel = decodeURIComponent(rawUrl.slice('/pet2d-local/'.length).split('?')[0])
        } catch {
          res.statusCode = 400
          res.end('Bad Request')
          return
        }
        const filePath = resolve(baseDir, rel)
        if (filePath !== baseDir && !filePath.startsWith(baseDir + sep)) {
          res.statusCode = 403
          res.end('Forbidden')
          return
        }
        if (!existsSync(filePath) || !statSync(filePath).isFile()) {
          res.statusCode = 404
          res.end('Not Found')
          return
        }
        res.setHeader('Content-Type', mime[extname(filePath).toLowerCase()] || 'application/octet-stream')
        res.setHeader('Cache-Control', 'no-store')
        createReadStream(filePath).pipe(res)
      })
    },
  }
}

// Vite 单页应用构建配置：
//   - 入口 index.html → 主界面（Vue Router 接管所有路由）
//   - 产物输出到 dist，由 Go 端 //go:embed 嵌入二进制
// base: '/' 让产物以绝对路径 /assets/... 引用，Go 端 isUIAsset 放行 assets/ 前缀
const API_TARGET = process.env.VITE_API_TARGET || 'http://localhost:8001'

export default defineConfig({
  plugins: [vue(), pet2dLocalAssets()],
  base: '/',
  resolve: {
    alias: {
      vue: 'vue/dist/vue.esm-bundler.js',
    },
  },
  server: {
    host: '0.0.0.0',
    port: 4000,
    proxy: {
      // 所有后端 API 统一 /api 前缀，代理到 Go 后端
      '/api':          { target: API_TARGET, changeOrigin: true },
      // /s/{token} 分享页面由 SPA 路由处理（router /s/:token），不代理到 Go 后端：
      //   - 开发模式：Vite 提供 dev index.html + /@vite/client，资源正常加载
      //   - 生产模式：Go 二进制从 embed 提供 built index.html + assets，自洽
      //   - 若代理 /s/ 到 Go，Go 返回 built index.html（引用 /assets/*.css），
      //     但浏览器向 Vite 请求这些 hashed assets 时 Vite 无此文件，
      //     回退返回 index.html（text/html）→ MIME 类型不匹配 "text/html" != "text/css"
      // 分享数据仍通过 /api/share/{token} 获取（已代理）
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        index: resolve(__dirname, 'index.html'),
      },
      output: {
        manualChunks: {
          vue: ['vue'],
          'element-plus': ['element-plus'],
          marked: ['marked'],
          'highlight.js': ['highlight.js'],
          'spark-md5': ['spark-md5'],
        },
      },
    },
  },
})
