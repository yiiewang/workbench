<script setup lang="ts">
// 全局站内信「通知面」：任何页面右上角的一条提示，不承担回顾与处置。
// 收件箱在 /inbox（列表 + 详情 + 归档），这里只做三件事：
// 告诉你来了新的、让你一键过去、让你暂时别再看到这一条。
import { computed, onMounted, onUnmounted } from 'vue'
import { useInboxCenter } from '../../composables/useInboxCenter'

const {
  msgs, expanded, arriveId, unread,
  start, stop, goInbox, dismiss,
  isFail, srcName, bodyText, timeText,
} = useInboxCenter()

const latest = computed(() => msgs.value[0])
/** 展开态最多列 5 条：再多就属于收件箱的活 */
const preview = computed(() => msgs.value.slice(0, 5))

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') expanded.value = false
}

/** 点提示层以外的任意位置 → 收起（不清除） */
function onDocClick(e: MouseEvent) {
  if (!expanded.value) return
  const t = e.target as HTMLElement | null
  if (t && t.closest('.ntf-global')) return
  expanded.value = false
}

onMounted(() => {
  start()
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('click', onDocClick)
})
onUnmounted(() => {
  stop()
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('click', onDocClick)
})
</script>

<template>
  <div v-if="msgs.length" class="ntf-global">
    <div class="ntf-stack" :class="{ expanded }">
      <!-- 折叠态：只有最新一条，点它去收件箱定位 -->
      <div
        v-if="latest" class="ntf-card" :class="{ arrive: latest.id === arriveId }"
        @click="goInbox(latest)"
      >
        <div class="ntf-icon">W</div>
        <div class="ntf-main">
          <div class="ntf-row1">
            <span class="ntf-title">{{ latest.subject }}</span>
            <span class="ntf-src" :class="isFail(latest) ? 'fail' : (latest.source === 'notify_user' ? 'notify' : 'job')">
              {{ isFail(latest) ? '失败' : srcName(latest) }}
            </span>
            <span class="ntf-time">{{ timeText(latest) }}</span>
          </div>
          <div class="ntf-body">{{ bodyText(latest) }}</div>
        </div>
        <button class="ntf-x" title="不再提示" @click.stop="dismiss(latest)">×</button>
      </div>

      <!-- 展开态：最近几条一行一条，点哪条就去收件箱看哪条 -->
      <template v-else>
        <div
          v-for="m in preview" :key="m.id"
          class="ntf-card ntf-row" :class="{ arrive: m.id === arriveId }"
          @click="goInbox(m)"
        >
          <span class="ntf-dot" :class="{ fail: isFail(m) }"></span>
          <div class="ntf-main">
            <div class="ntf-row1">
              <span class="ntf-title">{{ m.subject }}</span>
              <span class="ntf-time">{{ timeText(m) }}</span>
            </div>
            <div class="ntf-body">{{ bodyText(m) }}</div>
          </div>
          <button class="ntf-x" title="不再提示" @click.stop="dismiss(m)">×</button>
        </div>
      </template>

      <button v-if="msgs.length > 1 && !expanded" class="ntf-more" @click="expanded = true">
        还有 {{ msgs.length - 1 }} 条未读
      </button>
      <div v-if="expanded" class="ntf-foot">
        <button @click="goInbox()">打开收件箱</button>
        <button @click="expanded = false">收起</button>
        <span class="cnt">{{ unread }} 未读</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 全局层：盖在页面之上、弹窗（--z-modal 1000）之下；移动端用独立 UI，不显示 */
.ntf-global {
  position: fixed; top: 14px; right: 18px; width: 372px;
  z-index: var(--z-notify);
  display: flex; flex-direction: column; align-items: flex-end;
  pointer-events: none; /* 空白区域不挡页面点击，卡片自身恢复 */
}
.ntf-stack { position: relative; width: 100%; pointer-events: auto; }
/* 展开态正文不再截断，整列可能超出视口：限高并允许内部滚动 */
.ntf-stack.expanded { max-height: calc(100vh - 48px); overflow-y: auto; }

/* 主题令牌（--ntf-*）见 styles/themes/aurora/skin.css，随主题明暗切换 */

/* 提示条本体 */
.ntf-card {
  position: relative; width: 100%; display: flex; gap: var(--sp-2); padding: var(--sp-3) var(--sp-3);
  border-radius: var(--r-xl); border: 1px solid var(--ntf-line);
  background: var(--ntf-card-bg);
  backdrop-filter: blur(22px) saturate(1.35);
  -webkit-backdrop-filter: blur(22px) saturate(1.35);
  box-shadow: var(--ntf-shadow);
  cursor: pointer; overflow: hidden;
  transition: background .15s ease;
}
.ntf-card:hover { background: var(--ntf-card-bg-hover); }
.ntf-card + .ntf-card { margin-top: var(--sp-2); }
@keyframes ntfIn { from { transform: translateX(130%); opacity: 0; } to { transform: none; opacity: 1; } }
.ntf-card.arrive { animation: ntfIn .45s cubic-bezier(.22, .9, .36, 1.05); }

.ntf-icon {
  flex: none; width: 36px; height: 36px; border-radius: var(--r-lg); margin-top: var(--sp-1);
  background: var(--skin-grad);
  display: grid; place-items: center; font-weight: var(--fw-bold); font-size: var(--fs-4); color: var(--c-text-on-accent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c-text-on-accent) 22%, transparent);
}
.ntf-main { flex: 1; min-width: 0; }
.ntf-row1 { display: flex; align-items: baseline; gap: var(--sp-2); }
.ntf-title {
  flex: 1; min-width: 0; font-size: var(--fs-2); font-weight: var(--fw-semibold); color: var(--ntf-title);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.ntf-time { flex: none; font-size: var(--fs-code); color: var(--ntf-meta); font-family: var(--font-mono); }
.ntf-src { flex: none; font-size: var(--fs-code); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm); line-height: 15px; }
.ntf-src.job { color: var(--ntf-chip-job-fg); background: var(--ntf-chip-job-bg); border: 1px solid var(--ntf-chip-job-bd); }
.ntf-src.notify { color: var(--ntf-chip-notify-fg); background: var(--ntf-chip-notify-bg); border: 1px solid var(--ntf-chip-notify-bd); }
.ntf-src.fail { color: var(--ntf-chip-fail-fg); background: var(--ntf-chip-fail-bg); border: 1px solid var(--ntf-chip-fail-bd); }
.ntf-body {
  margin-top: var(--sp-1); font-size: var(--fs-1); line-height: 1.55; color: var(--ntf-body);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
/* 折叠态：悬停即预览全文，读得下再决定要不要点过去 */
.ntf-card:hover .ntf-body {
  display: block; -webkit-line-clamp: unset; overflow: visible;
}
.ntf-x {
  position: absolute; top: 7px; right: 7px; width: 18px; height: 18px; border-radius: 50%;
  border: none; cursor: pointer; opacity: .55; transition: opacity .15s ease;
  background: var(--ntf-x-bg); color: var(--ntf-x-fg);
  font-size: var(--fs-1); line-height: 18px; text-align: center; padding: 0;
}
.ntf-card:hover .ntf-x { opacity: 1; }
.ntf-x:hover { background: var(--ntf-x-bg-hover); }

/* 展开态每一行：小圆点代替图标，密度更高 */
.ntf-row { align-items: flex-start; padding: var(--sp-2) var(--sp-3) var(--sp-2) var(--sp-2); }
/* 展开态已是回顾场景，正文不再截断 */
.ntf-row .ntf-body { display: block; -webkit-line-clamp: unset; overflow: visible; }
.ntf-dot {
  flex: none; width: 7px; height: 7px; margin-top: var(--sp-2); border-radius: 50%;
  background: var(--ntf-chip-job-fg);
}
.ntf-dot.fail { background: var(--ntf-chip-fail-fg); }

/* 折叠态「还有 N 条」pill */
.ntf-more {
  position: absolute; left: 50%; transform: translateX(-50%); bottom: -34px; z-index: var(--z-local-5);
  border: 1px solid var(--ntf-line); border-radius: var(--r-pill);
  background: var(--ntf-pill-bg);
  backdrop-filter: blur(10px);
  color: var(--ntf-pill-fg); font-size: var(--fs-code); padding: var(--sp-1) var(--sp-3);
  cursor: pointer; white-space: nowrap;
  box-shadow: var(--ntf-pill-shadow);
}
.ntf-more:hover {
  color: var(--ntf-title);
  border-color: color-mix(in srgb, var(--c-accent) 55%, transparent);
}

/* 展开态底部操作条 */
.ntf-foot {
  display: flex; margin-top: var(--sp-2); width: 100%;
  border-radius: var(--r-xl); border: 1px solid var(--ntf-line);
  background: var(--ntf-pill-bg); backdrop-filter: blur(14px);
  padding: var(--sp-2) var(--sp-2); gap: var(--sp-2); align-items: center;
  box-shadow: var(--ntf-foot-shadow);
}
.ntf-foot button {
  border: none; background: none; cursor: pointer;
  font-size: var(--fs-code); color: var(--ntf-meta); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-md);
}
.ntf-foot button:hover {
  background: color-mix(in srgb, var(--c-accent) 14%, transparent);
  color: var(--ntf-title);
}
.ntf-foot .cnt { margin-left: auto; font-size: var(--fs-code); color: var(--ntf-meta); font-family: var(--font-mono); }

/* 移动端（≤900px）用独立 UI，通知层不显示，避免遮挡 */
@media (max-width: 900px) {
  .ntf-global { display: none; }
}
</style>
