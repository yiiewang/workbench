// 独立 2D 桌宠测试页入口（Vite dev 访问 /pet2d-lab.html；不加入生产构建入口，不改 Go 静态路由）。
import { createApp } from 'vue'
import '../../styles/tokens/contract.css'
import '../../styles/tokens/scales.css'
import '../../styles/tokens/layout.css'
import '../../styles/tokens/components.css'
import '../../styles/themes/index.css'
import './lab.css'
import { initTheme } from '../../styles/themes/registry'
import LabApp from './LabApp.vue'

initTheme()
createApp(LabApp).mount('#app')
