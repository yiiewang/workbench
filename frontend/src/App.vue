<script setup lang="ts">
// App 根组件：仅包含全局元素（toast + RouterView + 全局弹窗 + 全局通知层）。
// 布局由子路由的 layout 组件决定（DefaultLayout 或无布局的独立页面如 LoginView）。
import ShareModal from './components/modal/ShareModal.vue'
import SharePasswordModal from './components/modal/SharePasswordModal.vue'
import ConfirmHost from './components/ui/ConfirmHost.vue'
import Toast from './components/ui/Toast.vue'
import NotificationCenter from './components/shell/NotificationCenter.vue'
import PetLayer from './components/pet/PetLayer.vue'
</script>

<template>
<Toast />
<RouterView />
<ShareModal />
<SharePasswordModal />
<ConfirmHost />
<!-- 全局站内信通知：任何页面右上角常驻弹出 -->
<NotificationCenter />
<!-- 桌面宠物：全局悬浮层（M1，默认关闭） -->
<PetLayer />
</template>

<style>
.form-required { color: var(--c-err); }
</style>
