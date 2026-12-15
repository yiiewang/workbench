<script setup lang="ts">
// 通用输入弹窗：新建文件夹/重命名共用。
// window.openPrompt 由 lib/promptModal.ts 包装（同 ShareModal 注册模式）。
// 外壳（遮罩/层级/关闭）统一由 ModalShell 提供；输入与按钮用基础组件 Input / Button。
import { ref, nextTick, watch } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import Input from '../ui/Input.vue'
import Button from '../ui/Button.vue'

const visible = ref(false)
const title = ref('')
const value = ref('')
const inputEl = ref<any>(null)

let onOk: ((v: string) => void) | null = null

;(window as any).openPrompt = (opts: { title: string; initial?: string }, cb: (v: string) => void) => {
  title.value = opts.title
  value.value = opts.initial || ''
  onOk = cb
  visible.value = true
  nextTick(() => { inputEl.value?.focus?.() })
}

watch(visible, v => { if (!v) onOk = null })

function close() { visible.value = false }

function submit() {
  const v = value.value.trim()
  if (!v) return
  const cb = onOk
  close() // 先关再回调，回调自行处理错误提示
  cb?.(v)
}
</script>

<template>
  <ModalShell v-if="visible" :title="title" width="380px" @close="close">
    <Input ref="inputEl" v-model="value" @keyup.enter="submit" />
    <template #actions>
      <Button variant="secondary" @click="close">Cancel</Button>
      <Button variant="primary" @click="submit">OK</Button>
    </template>
  </ModalShell>
</template>
