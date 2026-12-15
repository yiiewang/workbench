<script setup lang="ts">
// 右下角悬浮目录：点图标展开标题列表，点击即定位（fixed 定位，不占正文宽度）
// 目录两种形态：
//   fab  —— 右下角悬浮按钮 + 展开面板（空间小的场景，默认）
//   pane —— 常驻右侧目录栏（文件预览，对应桌面原型 05 的 .toc-pane）
import { ref, onMounted, onUnmounted, onActivated, onDeactivated } from 'vue'
import { scrollToId, type MdHeading } from '../../lib/markdownFold'

const props = withDefaults(
  defineProps<{
    outline: MdHeading[]
    root: HTMLElement | null
    variant?: 'fab' | 'pane'
    /** 关联任务数（真实数据，来自任务 ↔ 文件关联）；仅 pane 形态的统计块使用 */
    relatedCount?: number
  }>(),
  { variant: 'fab' }
)

const open = ref(false)
const activeId = ref('')

// KeepAlive 失活时隐藏：所属页面（IndexView 等）被缓存不卸载，
// Teleport 到 fab-dock 的按钮会残留到其他路由，需按激活态显隐
const activated = ref(true)
onActivated(() => { activated.value = true })
onDeactivated(() => {
  activated.value = false
  open.value = false
})

function toggle() {
  open.value = !open.value
}

function findEl(id: string): HTMLElement | null {
  // 只在预览容器内查找，避免与其它预览区的同名标题 id 冲突
  return props.root ? props.root.querySelector<HTMLElement>(`[id="${CSS.escape(id)}"]`) : null
}

function goTo(h: MdHeading) {
  // scrollToId 会先展开目标所在的折叠区，再平滑滚动
  if (!scrollToId(props.root, h.id)) return
  activeId.value = h.id
  open.value = false
}

function onDocClick(e: MouseEvent) {
  const t = e.target as HTMLElement | null
  if (!t?.closest('.md-toc')) open.value = false
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') open.value = false
}

// 滚动时高亮当前标题：capture 阶段监听，任何祖先滚动容器都能收到
function onScroll() {
  const list = props.outline
  if (!list.length) return
  let current = list[0].id
  for (const h of list) {
    const el = findEl(h.id)
    if (!el) continue
    if (el.getBoundingClientRect().top <= 80) current = h.id
    else break
  }
  activeId.value = current
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKey)
  window.addEventListener('scroll', onScroll, true)
  window.addEventListener('resize', onScroll)
  onScroll()
})

onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKey)
  window.removeEventListener('scroll', onScroll, true)
  window.removeEventListener('resize', onScroll)
})
</script>

<template>
  <!-- 悬浮按钮统一挂到全局 fab-dock 容器（见 DefaultLayout），布局与避让由 dock 负责 -->
  <Teleport v-if="variant === 'fab'" to="#fab-dock">
    <div v-if="activated && outline.length" class="md-toc">
      <button
        class="md-toc-fab"
        :class="{ active: open }"
        type="button"
        title="目录"
        aria-label="目录"
        @click.stop="toggle"
      >
        <svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round">
          <path d="M2.5 4h11M2.5 8h11M2.5 12h7" />
        </svg>
      </button>

      <div v-show="open" class="md-toc-panel" @click.stop>
        <div class="md-toc-head">目录</div>
        <div class="md-toc-list">
          <a
            v-for="(h, i) in outline"
            :key="h.id + '-' + i"
            class="md-toc-item"
            :class="[`lv-${h.level}`, { active: h.id === activeId }]"
            :href="`#${h.id}`"
            :title="h.text"
            @click.prevent="goTo(h)"
          >{{ h.text }}</a>
        </div>
      </div>
    </div>
  </Teleport>

  <!-- 常驻目录栏：跟随滚动高亮当前章节 -->
  <aside v-else class="toc-pane">
    <div class="lbl">On this page</div>
    <a
      v-for="(h, i) in outline"
      :key="h.id + '-' + i"
      class="toc-item"
      :class="[`lv-${h.level}`, { on: h.id === activeId }]"
      :href="`#${h.id}`"
      :title="h.text"
      @click.prevent="goTo(h)"
    >{{ h.text }}</a>
    <!-- 统计块（原型 .toc-stat）：关联任务为真实数据；引用来源暂无数据源，占位展示 -->
    <div class="toc-stat">
      <div class="l">Linked</div>
      <div class="v">关联任务 {{ props.relatedCount || 0 }} 项 · 引用来源 3 处</div>
    </div>
  </aside>
</template>

<style scoped>
/* dock 条目：相对定位供面板锚定；order 控制在 dock 中的叠放位（AI 按钮在上） */
.md-toc {
  position: relative;
  order: 20;
}

.md-toc-fab {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: 1px solid var(--c-border);
  background: var(--c-bg-screen);
  color: var(--c-text-dim);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: var(--sh-card);
}

.md-toc-fab:hover,
.md-toc-fab.active {
  color: var(--c-accent);
  border-color: var(--c-accent);
}

.md-toc-panel {
  position: absolute;
  right: 0;
  bottom: calc(100% + 10px);
  width: 280px;
  max-width: calc(100vw - 48px);
  max-height: 50vh;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-bg-screen);
  box-shadow: var(--sh-modal);
  overflow: hidden;
}

.md-toc-head {
  padding: var(--sp-2) var(--sp-3);
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  color: var(--c-text-dim);
  border-bottom: 1px solid var(--c-border);
  background: var(--skin-header-bg);
}

.md-toc-list {
  overflow-y: auto;
  padding: var(--sp-2) 0;
}

.md-toc-item {
  display: block;
  padding: var(--sp-1) var(--sp-3);
  font-size: var(--fs-2);
  line-height: 1.5;
  color: var(--c-text);
  text-decoration: none;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.md-toc-item:hover {
  background: var(--c-bg-hover);
}

.md-toc-item.active {
  color: var(--c-accent);
  font-weight: var(--fw-semibold);
  background: var(--c-bg-active);
}

.md-toc-item.lv-1 { padding-left: var(--sp-3); }
.md-toc-item.lv-2 { padding-left: var(--sp-6); }
.md-toc-item.lv-3 { padding-left: var(--sp-7); }
.md-toc-item.lv-4 { padding-left: var(--sp-lg-1); }
.md-toc-item.lv-5 { padding-left: var(--sp-lg-3); }
.md-toc-item.lv-6 { padding-left: var(--sp-lg-4); }
</style>