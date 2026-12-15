<script setup lang="ts">
// 分享密码弹窗：叠在普通弹窗之上（layer=top）。
// 外壳（遮罩/层级/ESC）统一由 ModalShell 提供，本组件只保留输入交互。
import { ref, nextTick, watch } from 'vue'
import {
  sharePasswordVisible, sharePasswordError, submitSharePassword,
} from '../../composables/useShare'
import ModalShell from '../ui/ModalShell.vue'
import Input from '../ui/Input.vue'
import Button from '../ui/Button.vue'

const password = ref('')
const pwdInput = ref<any>(null)

watch(sharePasswordVisible, (v) => {
  if (!v) return
  password.value = ''
  nextTick(() => pwdInput.value?.focus())
})

function submit() {
  const pwd = password.value.trim()
  if (!pwd) return
  submitSharePassword(pwd)
}

function cancel() {
  submitSharePassword(null)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') submit()
}
</script>

<template>
  <ModalShell v-if="sharePasswordVisible" title="🔒 此分享需要密码" width="360px" layer="top" @close="cancel">
    <div v-if="sharePasswordError" class="error">{{ sharePasswordError }}</div>
    <Input
      ref="pwdInput"
      v-model="password"
      type="password"
      placeholder="请输入密码"
      @keydown="onKeydown"
    />
    <template #actions>
      <Button variant="secondary" @click="cancel">Cancel</Button>
      <Button variant="primary" @click="submit">确认</Button>
    </template>
  </ModalShell>
</template>

<style scoped>
.error { color: var(--c-err); font-size: var(--fs-2); margin-bottom: var(--sp-2); }
</style>
