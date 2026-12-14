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
  z-index: var(--z-notify, 950);
  display: flex; flex-direction: column; align-items: flex-end;
  pointer-events: none; /* 空白区域不挡页面点击，卡片自身恢复 */
}
.ntf-stack { position: relative; width: 100%; pointer-events: auto; }

/* ===== 主题令牌（跟随系统明暗） ===== */
.ntf-global {
  --ntf-card-bg: rgba(255, 255, 255, .92);
  --ntf-card-bg-hover: rgba(255, 255, 255, .99);
  --ntf-line: rgba(16, 24, 45, .10);
  --ntf-shadow: 0 14px 36px rgba(15, 20, 40, .16);
  --ntf-title: #101528;
  --ntf-body: rgba(16, 21, 40, .62);
  --ntf-meta: rgba(16, 21, 40, .45);
  --ntf-chip-job-fg: #5b46c9;
  --ntf-chip-job-bg: rgba(124, 92, 255, .10);
  --ntf-chip-job-bd: rgba(124, 92, 255, .30);
  --ntf-chip-notify-fg: #0d6b78;
  --ntf-chip-notify-bg: rgba(34, 211, 238, .12);
  --ntf-chip-notify-bd: rgba(34, 211, 238, .38);
  --ntf-chip-fail-fg: #b3245c;
  --ntf-chip-fail-bg: rgba(255, 77, 157, .10);
  --ntf-chip-fail-bd: rgba(255, 77, 157, .35);
  --ntf-x-bg: rgba(16, 24, 45, .10);
  --ntf-x-fg: rgba(16, 21, 40, .75);
  --ntf-x-bg-hover: rgba(16, 24, 45, .18);
  --ntf-pill-bg: rgba(255, 255, 255, .92);
  --ntf-pill-fg: rgba(16, 21, 40, .66);
}
@media (prefers-color-scheme: dark) {
  .ntf-global {
    --ntf-card-bg: rgba(28, 30, 44, .9);
    --ntf-card-bg-hover: rgba(34, 37, 54, .96);
    --ntf-line: rgba(255, 255, 255, .12);
    --ntf-shadow: 0 14px 36px rgba(0, 0, 0, .5);
    --ntf-title: #f2f4fa;
    --ntf-body: rgba(230, 233, 242, .72);
    --ntf-meta: rgba(230, 233, 242, .45);
    --ntf-chip-job-fg: #cabfff;
    --ntf-chip-job-bg: rgba(124, 92, 255, .16);
    --ntf-chip-job-bd: rgba(124, 92, 255, .30);
    --ntf-chip-notify-fg: #a9ecf7;
    --ntf-chip-notify-bg: rgba(34, 211, 238, .12);
    --ntf-chip-notify-bd: rgba(34, 211, 238, .28);
    --ntf-chip-fail-fg: #ffb3c8;
    --ntf-chip-fail-bg: rgba(255, 77, 157, .14);
    --ntf-chip-fail-bd: rgba(255, 77, 157, .32);
    --ntf-x-bg: rgba(255, 255, 255, .14);
    --ntf-x-fg: rgba(255, 255, 255, .85);
    --ntf-x-bg-hover: rgba(255, 255, 255, .26);
    --ntf-pill-bg: rgba(20, 22, 34, .9);
    --ntf-pill-fg: rgba(230, 233, 242, .7);
  }
}

/* 提示条本体 */
.ntf-card {
  position: relative; width: 100%; display: flex; gap: 10px; padding: 11px 12px;
  border-radius: 18px; border: 1px solid var(--ntf-line);
  background: var(--ntf-card-bg);
  backdrop-filter: blur(22px) saturate(1.35);
  -webkit-backdrop-filter: blur(22px) saturate(1.35);
  box-shadow: var(--ntf-shadow);
  cursor: pointer; overflow: hidden;
  transition: background .15s ease;
}
.ntf-card:hover { background: var(--ntf-card-bg-hover); }
.ntf-card + .ntf-card { margin-top: 8px; }
@keyframes ntfIn { from { transform: translateX(130%); opacity: 0; } to { transform: none; opacity: 1; } }
.ntf-card.arrive { animation: ntfIn .45s cubic-bezier(.22, .9, .36, 1.05); }

.ntf-icon {
  flex: none; width: 36px; height: 36px; border-radius: 10px; margin-top: 1px;
  background: linear-gradient(135deg, #7c5cff, #22d3ee);
  display: grid; place-items: center; font-weight: 800; font-size: 15px; color: #fff;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, .22);
}
.ntf-main { flex: 1; min-width: 0; }
.ntf-row1 { display: flex; align-items: baseline; gap: 8px; }
.ntf-title {
  flex: 1; min-width: 0; font-size: 12.5px; font-weight: 650; color: var(--ntf-title);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.ntf-time { flex: none; font-size: 10px; color: var(--ntf-meta); font-family: var(--dw-mono, ui-monospace, monospace); }
.ntf-src { flex: none; font-size: 9px; padding: 1px 6px; border-radius: 6px; line-height: 15px; }
.ntf-src.job { color: var(--ntf-chip-job-fg); background: var(--ntf-chip-job-bg); border: 1px solid var(--ntf-chip-job-bd); }
.ntf-src.notify { color: var(--ntf-chip-notify-fg); background: var(--ntf-chip-notify-bg); border: 1px solid var(--ntf-chip-notify-bd); }
.ntf-src.fail { color: var(--ntf-chip-fail-fg); background: var(--ntf-chip-fail-bg); border: 1px solid var(--ntf-chip-fail-bd); }
.ntf-body {
  margin-top: 3px; font-size: 11px; line-height: 1.55; color: var(--ntf-body);
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.ntf-x {
  position: absolute; top: 7px; right: 7px; width: 18px; height: 18px; border-radius: 50%;
  border: none; cursor: pointer; opacity: .55; transition: opacity .15s ease;
  background: var(--ntf-x-bg); color: var(--ntf-x-fg);
  font-size: 11px; line-height: 18px; text-align: center; padding: 0;
}
.ntf-card:hover .ntf-x { opacity: 1; }
.ntf-x:hover { background: var(--ntf-x-bg-hover); }

/* 展开态每一行：小圆点代替图标，密度更高 */
.ntf-row { align-items: flex-start; padding: 9px 12px 9px 10px; }
.ntf-dot {
  flex: none; width: 7px; height: 7px; margin-top: 6px; border-radius: 50%;
  background: var(--ntf-chip-job-fg);
}
.ntf-dot.fail { background: var(--ntf-chip-fail-fg); }

/* 折叠态「还有 N 条」pill */
.ntf-more {
  position: absolute; left: 50%; transform: translateX(-50%); bottom: -34px; z-index: 5;
  border: 1px solid var(--ntf-line); border-radius: 999px;
  background: var(--ntf-pill-bg);
  backdrop-filter: blur(10px);
  color: var(--ntf-pill-fg); font-size: 10.5px; padding: 4px 13px;
  cursor: pointer; white-space: nowrap;
  box-shadow: 0 6px 18px rgba(15, 20, 40, .12);
}
.ntf-more:hover { color: var(--ntf-title); border-color: rgba(124, 92, 255, .55); }

/* 展开态底部操作条 */
.ntf-foot {
  display: flex; margin-top: 8px; width: 100%;
  border-radius: 14px; border: 1px solid var(--ntf-line);
  background: var(--ntf-pill-bg); backdrop-filter: blur(14px);
  padding: 7px 10px; gap: 6px; align-items: center;
  box-shadow: 0 6px 18px rgba(15, 20, 40, .10);
}
.ntf-foot button {
  border: none; background: none; cursor: pointer;
  font-size: 10.5px; color: var(--ntf-meta); padding: 3px 8px; border-radius: 7px;
}
.ntf-foot button:hover { background: rgba(124, 92, 255, .14); color: var(--ntf-title); }
.ntf-foot .cnt { margin-left: auto; font-size: 9.5px; color: var(--ntf-meta); font-family: var(--dw-mono, ui-monospace, monospace); }

/* 移动端（≤900px）用独立 UI，通知层不显示，避免遮挡 */
@media (max-width: 900px) {
  .ntf-global { display: none; }
}
</style>
