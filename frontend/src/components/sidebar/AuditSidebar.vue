<script setup lang="ts">
// 审计页侧栏：只读说明与可见范围提示（docs/08）。
</script>

<template>
  <div class="audit-sidebar">
    <p class="audit-side-note">
      只读记录：覆盖登录、用户/文件/任务/分享等写操作，AI 工具调用与审批，以及定时任务执行。不提供修改与删除。
    </p>

    <div class="audit-side-section">采集口径</div>
    <ul class="audit-side-list">
      <li>写请求全部留痕；GET 只记导出</li>
      <li>不存请求体原文，只记字段名</li>
      <li>IP 只保留网段（IPv4 /24、IPv6 /48）</li>
    </ul>

    <div class="audit-side-section">保留策略</div>
    <ul class="audit-side-list">
      <li>审计日志保留 180 天，每天 04:30 清理</li>
      <li>站内信未归档留 200 条、归档留 2000 条</li>
    </ul>

    <div class="audit-side-section">可见范围</div>
    <p class="audit-side-note">组织管理员可查看全组织；普通成员仅自己的记录。</p>
  </div>
</template>

<style scoped>
.audit-sidebar { padding: var(--sp-3); display: flex; flex-direction: column; gap: var(--sp-2); }
.audit-side-note { margin: 0; font-size: var(--fs-code); line-height: 1.8; color: var(--c-text-dim); padding: 0 var(--sp-1); }
.audit-side-section {
  margin-top: var(--sp-1); padding-top: var(--sp-2); border-top: 1px solid var(--c-border);
  font-size: var(--fs-code); letter-spacing: .1em; text-transform: uppercase; color: var(--c-text-dim);
}
.audit-side-list { margin: 0; padding-left: var(--sp-4); font-size: var(--fs-code); line-height: 1.9; color: var(--c-text-dim); }
</style>
