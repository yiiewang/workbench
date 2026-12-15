// SPA 入口：创建 Vue 应用，挂载 App 根 + Router + ElementPlus
import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
// 设计系统加载顺序（docs/11-ui-design-system.md §2.3）：
// 令牌契约 → 刻度 / 骨架 → 主题（浅色 / 深色 / 移动分支 / 皮肤）
import './styles/tokens/contract.css'
import './styles/tokens/scales.css'
import './styles/tokens/layout.css'
import './styles/tokens/components.css'
import './styles/themes/index.css'
import './styles/style.css'
import './styles/todo.css'
import './styles/ai-chat.css'
import './styles/mobile.css'
// 桌面外壳与历史覆盖规则放最后
import './styles/desktop.css'
import { initTheme } from './styles/themes/registry'

// 恢复用户上次选择的主题 / 明暗偏好（默认 aurora + auto）
initTheme()

createApp(App).use(ElementPlus).use(router).mount('#app')
