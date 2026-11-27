<script setup lang="ts">
// 移动端首页：问候 + AI Hero 卡 + 功能入口宫格（文件/待办/定时任务）
import { computed } from 'vue'
import { loggedIn, currentUser } from '../../stores/auth'

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '夜深了'
  if (h < 12) return '早上好'
  if (h < 18) return '下午好'
  return '晚上好'
})

const initial = computed(() => (currentUser.value?.userName || '?').charAt(0).toUpperCase())

const entries = [
  {
    to: '/m/files',
    title: '文件',
    desc: '浏览与预览',
    tone: 'c',
    icon: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
  },
  {
    to: '/m/todo',
    title: '待办任务',
    desc: '进度与日程',
    tone: 'v',
    icon: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
  },
  {
    to: '/jobs',
    title: 'AI 定时任务',
    desc: '到点让 AI 自动执行并邮件送达',
    tone: 'y',
    icon: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 3"/>',
    wide: true,
  },
]
</script>

<template>
<div class="m-home">
  <!-- 问候区 -->
  <div class="m-greet">
    <div class="m-avatar">{{ initial }}</div>
    <div class="m-greet-meta">
      <div class="m-hi">{{ loggedIn ? greeting + '，' + (currentUser?.userName || '') : '未登录' }}</div>
      <div class="m-org">{{ currentUser?.orgName || '登录后查看组织信息' }}</div>
    </div>
  </div>

  <!-- AI Hero -->
  <RouterLink to="/m/ai" class="m-hero">
    <span class="m-hero-tag"><i class="m-dot"></i>AI 助手</span>
    <div class="m-hero-title">让 AI 读你的代码</div>
    <div class="m-hero-desc">对话、@ 引用文件、定时任务</div>
    <span class="m-hero-cta">开始对话
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
    </span>
    <span class="m-hero-orb"></span>
  </RouterLink>

  <!-- 功能入口 -->
  <div class="m-grid">
    <RouterLink v-for="e in entries" :key="e.to" :to="e.to" class="m-entry" :class="{ wide: e.wide }">
      <span class="m-entry-icon" :class="e.tone">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" v-html="e.icon"></svg>
      </span>
      <div class="m-entry-main">
        <div class="m-entry-title">{{ e.title }}</div>
        <div class="m-entry-desc">{{ e.desc }}</div>
      </div>
    </RouterLink>
  </div>

  <div v-if="!loggedIn" class="m-login-hint">
    <RouterLink to="/login" class="m-login-link">登录后使用完整功能</RouterLink>
  </div>
</div>
</template>

<style scoped>
.m-home {
  padding: 8px 16px 24px;
  max-width: 640px;
  margin: 0 auto;
}

/* 问候 */
.m-greet { display: flex; align-items: center; gap: 12px; padding: 6px 2px 18px; }
.m-avatar {
  width: 46px;
  height: 46px;
  border-radius: 16px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(150deg, #8b6cff, #22d3ee);
  box-shadow: 0 8px 20px rgba(124, 92, 255, .4);
}
.m-greet-meta { min-width: 0; }
.m-hi { font-size: 17px; font-weight: 600; color: var(--text); }
.m-org { font-size: 11.5px; color: var(--text-dim); margin-top: 3px; }

/* AI Hero 卡 */
.m-hero {
  position: relative;
  display: block;
  overflow: hidden;
  padding: 18px;
  border-radius: 24px;
  text-decoration: none;
  background: linear-gradient(155deg, rgba(124, 92, 255, .34), rgba(34, 211, 238, .14) 58%, rgba(255, 255, 255, .05));
  border: 1px solid rgba(255, 255, 255, .16);
  box-shadow: 0 18px 40px rgba(76, 52, 180, .35);
}
.m-hero::after {
  content: "";
  position: absolute;
  width: 180px;
  height: 180px;
  right: -50px;
  top: -60px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(34, 211, 238, .6), transparent 68%);
  filter: blur(12px);
}
.m-hero-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 10.5px;
  color: #e6dcff;
}
.m-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 0 8px rgba(255, 255, 255, .9);
}
.m-hero-title {
  font-size: 21px;
  font-weight: 700;
  color: #fff;
  margin: 12px 0 6px;
  letter-spacing: .2px;
}
.m-hero-desc {
  font-size: 11.5px;
  line-height: 1.5;
  color: rgba(238, 241, 255, .72);
  max-width: 210px;
}
.m-hero-cta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 14px;
  height: 34px;
  padding: 0 15px;
  border-radius: 17px;
  font-size: 12px;
  font-weight: 600;
  color: #14101f;
  background: #fff;
}
.m-hero-cta svg { width: 12px; height: 12px; }
.m-hero-orb {
  position: absolute;
  right: 16px;
  bottom: 14px;
  width: 62px;
  height: 62px;
  border-radius: 50%;
  background: radial-gradient(circle at 32% 30%, #fff, #a99bff 42%, #22d3ee 100%);
  box-shadow: 0 0 30px rgba(124, 92, 255, .8);
}

/* 功能宫格 */
.m-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; margin-top: 12px; }
.m-entry {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 13px;
  border-radius: 18px;
  text-decoration: none;
  background: var(--glass);
  border: 1px solid var(--border);
}
.m-entry.wide { grid-column: span 2; }
.m-entry:active { border-color: var(--accent); }
.m-entry-icon {
  width: 32px;
  height: 32px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #a5eeff;
  background: rgba(34, 211, 238, .18);
}
.m-entry-icon.v { color: #c9bcff; background: rgba(124, 92, 255, .22); }
.m-entry-icon.y { color: #ffd894; background: rgba(255, 176, 32, .18); }
.m-entry-icon svg { width: 17px; height: 17px; }
.m-entry-main { min-width: 0; }
.m-entry-title { font-size: 13px; font-weight: 600; color: var(--text); }
.m-entry-desc { font-size: 10.5px; color: var(--text-muted); margin-top: 3px; }

.m-login-hint { margin-top: 24px; text-align: center; font-size: 13px; }
.m-login-link { color: var(--accent); text-decoration: none; }
</style>
