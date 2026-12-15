<script setup lang="ts">
// 点击触发浮层：Teleport 到 body + fixed 定位（避免被父级 overflow 裁剪），点外部 / Esc 关闭。
import { nextTick, onUnmounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  modelValue?: boolean
  placement?: 'bottom-start' | 'bottom-end' | 'top-start' | 'top-end'
  /** 浮层内容是否自带内边距（默认 true 提供统一内边距） */
  padded?: boolean
}>(), {
  modelValue: false,
  placement: 'bottom-start',
  padded: true,
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const GAP = 6

const triggerEl = ref<HTMLElement | null>(null)
const panelEl = ref<HTMLElement | null>(null)
const pos = ref({ left: 0, top: 0 })

function updatePosition() {
  const r = triggerEl.value?.getBoundingClientRect()
  if (!r) return
  const below = props.placement.startsWith('bottom')
  const alignEnd = props.placement.endsWith('end')
  const panelW = panelEl.value?.offsetWidth || 0
  const panelH = panelEl.value?.offsetHeight || 0
  let left = alignEnd ? r.right - panelW : r.left
  left = Math.min(Math.max(8, left), window.innerWidth - panelW - 8)
  const top = below ? r.bottom + GAP : Math.max(8, r.top - panelH - GAP)
  pos.value = { left, top }
}

function toggle() {
  emit('update:modelValue', !props.modelValue)
}

async function syncPosition() {
  await nextTick()
  updatePosition()
  // 面板挂载后尺寸可能变化，再定位一次
  requestAnimationFrame(updatePosition)
}

function onDocPointerDown(e: MouseEvent) {
  const target = e.target as Node | null
  if (!target) return
  if (triggerEl.value?.contains(target) || panelEl.value?.contains(target)) return
  emit('update:modelValue', false)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('update:modelValue', false)
}

function bind() {
  document.addEventListener('mousedown', onDocPointerDown, true)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', updatePosition)
  window.addEventListener('scroll', updatePosition, true)
}

function unbind() {
  document.removeEventListener('mousedown', onDocPointerDown, true)
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', updatePosition)
  window.removeEventListener('scroll', updatePosition, true)
}

watch(() => props.modelValue, (open) => {
  if (open) {
    bind()
    void syncPosition()
  } else {
    unbind()
  }
}, { immediate: true })

onUnmounted(unbind)
</script>

<template>
  <span ref="triggerEl" class="ui-popover-trigger" @click="toggle">
    <slot />
    <Teleport to="body">
      <div
        v-if="modelValue"
        ref="panelEl"
        class="ui-popover"
        :class="{ 'ui-popover--padded': padded }"
        :style="{ left: pos.left + 'px', top: pos.top + 'px' }"
        role="dialog"
      >
        <slot name="content" />
      </div>
    </Teleport>
  </span>
</template>

<style scoped>
.ui-popover-trigger {
  display: inline-flex;
}
.ui-popover {
  position: fixed;
  z-index: var(--z-context-menu);
  max-width: min(320px, calc(100vw - 16px));
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--c-bg-panel);
  color: var(--c-text);
  box-shadow: var(--sh-panel);
}
.ui-popover--padded {
  padding: var(--sp-2);
}
</style>
