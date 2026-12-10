<script setup lang="ts">
// 全局站内信通知层：任何页面（/file /todo /admin …）右上角常驻弹出。
// 数据与轮询来自单例 composable；折叠=最新一条 + 堆叠边缘，展开=逐条处理。
import { onMounted, onUnmounted } from 'vue'
import { useInboxCenter } from '../../composables/useInboxCenter'

const {
  msgs, expanded, arriveId, unread,
  start, stop, open, reply, clear, readAll, cardClick,
  isFail, srcName, bodyText, timeText,
} = useInboxCenter()

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') expanded.value = false
}

/** 点通知层以外的任意位置 → 收起（不清除） */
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
      <div class="ntf-edge e2" :class="{ hide: expanded || msgs.length < 3 }"></div>
      <div class="ntf-edge e1" :class="{ hide: expanded || msgs.length < 2 }"></div>
      <div
        v-for="(m, i) in msgs" :key="m.id"
        class="ntf-card" :class="{ extra: i > 0, arrive: m.id === arriveId }"
        @click="cardClick(m)"
      >
        <div class="ntf-icon">W</div>
        <div class="ntf-main">
          <div class="ntf-row1">
            <span class="ntf-title">{{ m.subject }}</span>
            <span class="ntf-src" :class="isFail(m) ? 'fail' : (m.source === 'notify_user' ? 'notify' : 'job')">
              {{ isFail(m) ? '失败' : srcName(m) }}
            </span>
            <span class="ntf-time">{{ timeText(m) }}</span>
          </div>
          <div class="ntf-body">{{ bodyText(m) }}</div>
          <div class="ntf-acts">
            <button @click.stop="open(m)">打开</button>
            <button class="read" @click.stop="reply(m)">回复</button>
            <button @click.stop="clear(m)">清除</button>
          </div>
        </div>
        <button class="ntf-x" title="清除" @click.stop="clear(m)">×</button>
      </div>
      <button v-if="msgs.length > 1 && !expanded" class="ntf-more" @click="expanded = true">
        还有 {{ msgs.length - 1 }} 条通知
      </button>
      <div v-if="expanded" class="ntf-foot">
        <button @click="readAll">全部已读</button>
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
  --ntf-edge-bg: rgba(250, 251, 255, .94);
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
  --ntf-act-bg: rgba(16, 24, 45, .04);
  --ntf-act-line: rgba(16, 24, 45, .12);
}
@media (prefers-color-scheme: dark) {
  .ntf-global {
    --ntf-card-bg: rgba(28, 30, 44, .9);
    --ntf-card-bg-hover: rgba(34, 37, 54, .96);
    --ntf-edge-bg: rgba(31, 34, 50, .94);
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
    --ntf-act-bg: rgba(255, 255, 255, .05);
    --ntf-act-line: rgba(255, 255, 255, .12);
  }
}

/* 折叠态：底层露出的旧卡片边缘 */
.ntf-edge {
  position: absolute; left: 0; right: 0; border-radius: 18px;
  background: var(--ntf-edge-bg); border: 1px solid var(--ntf-line);
  box-shadow: 0 6px 18px rgba(15, 20, 40, .10);
  transition: all .28s ease;
}
.ntf-edge.e1 { top: calc(100% - 22px); height: 36px; transform: scale(.965); }
.ntf-edge.e2 { top: calc(100% - 12px); height: 20px; transform: scale(.93); opacity: .75; }
.ntf-edge.hide { opacity: 0; pointer-events: none; }

/* 单张通知卡片 */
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
/* 折叠态：只全显最新一条，其余交给堆叠边缘与计数 */
.ntf-stack:not(.expanded) .ntf-card.extra { display: none; }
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

/* 展开态：卡片下方逐条处理动作 */
.ntf-acts { display: none; gap: 6px; margin-top: 8px; }
.ntf-stack.expanded .ntf-acts { display: flex; }
.ntf-acts button {
  border: 1px solid var(--ntf-act-line); background: var(--ntf-act-bg);
  color: var(--ntf-body); font-size: 10px; padding: 3px 10px; border-radius: 8px; cursor: pointer;
}
.ntf-acts button:hover { border-color: rgba(124, 92, 255, .55); background: rgba(124, 92, 255, .16); color: #fff; }
.ntf-acts button.read { color: var(--ntf-chip-notify-fg); }
.ntf-acts button.read:hover { border-color: rgba(34, 211, 238, .5); background: rgba(34, 211, 238, .12); }

/* 折叠态「还有 N 条」pill：放在堆叠边缘下方，避免压字 */
.ntf-more {
  position: absolute; left: 50%; transform: translateX(-50%); bottom: -46px; z-index: 5;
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
.ntf-foot button:hover { background: var(--ntf-act-bg); color: var(--ntf-title); }
.ntf-foot .cnt { margin-left: auto; font-size: 9.5px; color: var(--ntf-meta); font-family: var(--dw-mono, ui-monospace, monospace); }

/* 移动端（≤900px）用独立 UI，通知层不显示，避免遮挡 */
@media (max-width: 900px) {
  .ntf-global { display: none; }
}
</style>
