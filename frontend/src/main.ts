// SPA 入口：创建 Vue 应用，挂载 App 根 + Router + ElementPlus
import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import './styles/style.css'
import './styles/todo.css'
import './styles/ai-chat.css'
import './styles/mobile.css'
// 桌面主题层必须最后引入：它重映射通用令牌（--bg/--text/...）并叠加桌面外壳样式
import './styles/desktop.css'

createApp(App).use(ElementPlus).use(router).mount('#app')
