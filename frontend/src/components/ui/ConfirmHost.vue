<script setup lang="ts">
// 全局确认弹窗宿主：由 lib/confirm.ts 的 confirmAction() 驱动，App.vue 挂一次。
// 样式复用 ModalShell（遮罩/ESC/移动端抽屉都走同一套），保持与应用内其它弹窗一致。
import ModalShell from './ModalShell.vue'
import Button from './Button.vue'
import { confirmState, settleConfirm } from '../../lib/confirm'
</script>

<template>
  <ModalShell
    v-if="confirmState.open"
    :title="confirmState.title"
    width="360px"
    @close="settleConfirm(false)"
  >
    <p class="confirm-msg">{{ confirmState.message }}</p>
    <template #actions>
      <Button variant="secondary" @click="settleConfirm(false)">{{ confirmState.cancelText }}</Button>
      <Button
        :variant="confirmState.danger ? 'danger' : 'primary'"
        @click="settleConfirm(true)"
      >{{ confirmState.confirmText }}</Button>
    </template>
  </ModalShell>
</template>

<style scoped>
.confirm-msg {
  margin: 0;
  font-size: var(--fs-3);
  line-height: 1.75;
  color: var(--c-text);
  white-space: pre-line;
  word-break: break-word;
}
</style>
