<script setup lang="ts">
// 审计日志：定时任务执行与通知投递的只读记录（docs/08）。
// 按组织隔离：组织管理员看全组织，普通成员只看自己的记录。
import { ref, onMounted } from 'vue'
import { listAudit, exportAudit, type AuditLog } from '../api/audit'
import { showToast, errMsg, formatDuration } from '../lib/common'
import PageTopbar from '../components/shell/PageTopbar.vue'

const logs = ref<AuditLog[]>([])
const loading = ref(false)
const exporting = ref(false)
const category = ref('')
const targetId = ref('')
const limit = ref(50)

async function reload() {
  loading.value = true
  try {
    const data = await listAudit({ category: category.value, id: targetId.value.trim(), limit: limit.value })
    logs.value = data?.logs || []
  } catch (e: any) {
    showToast('加载审计失败：' + errMsg(e, ''))
    logs.value = []
  } finally {
    loading.value = false
  }
}

async function exportCsv() {
  exporting.value = true
  try {
    const resp = await exportAudit({ category: category.value, id: targetId.value.trim(), limit: 5000 })
    if (!resp.ok) throw new Error('HTTP ' + resp.status)
    const blob = await resp.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'audit-' + new Date().toISOString().slice(0, 16).replace(/[-:T]/g, '') + '.csv'
    a.click()
    URL.revokeObjectURL(url)
  } catch (e: any) {
    showToast('导出失败：' + errMsg(e, ''))
  } finally {
    exporting.value = false
  }
}

const CATEGORY_LABEL: Record<string, string> = {
  auth: '认证', user: '用户', file: '文件', task: '任务',
  share: '分享', ai: 'AI', job: '定时任务', system: '系统',
}

function categoryLabel(c?: string): string {
  if (!c) return '未分类'
  return CATEGORY_LABEL[c] || c
}

// 行展开：detail 是 JSON（路由/字段名/错误），格式化后只读展示
const expandedId = ref(0)

function toggleDetail(id: number) {
  expandedId.value = expandedId.value === id ? 0 : id
}

function prettyDetail(raw?: string): string {
  if (!raw) return '（无 detail）'
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

function statusClass(s?: string): string {
  if (!s) return ''
  if (s === 'ok' || s === '200' || s === '201' || s === 'allow' || s === 'allow-session') return 'ok'
  if (s === 'running' || s.startsWith('2')) return 'run'
  if (s === 'deny') return 'err'
  if (/^\d+$/.test(s)) return 'err'
  return 'err'
}

// 目标列：优先显示写入时快照的可读名（任务名 / 任务标题 / 会话标题 / 用户名），
// 后缀弱化 id 便于复制去筛选；000013 之前的老记录没有快照，退回 "type #id"。
function shortId(id: string): string {
  // uuid 与任务 id（ai-<时间戳>-<hash>）都靠头尾区分，掐中间比只留前缀更好认
  if (id.length <= 14) return id
  return id.slice(0, 8) + '…' + id.slice(-4)
}

function targetTitle(l: AuditLog): string {
  const idRef = [l.targetType, l.targetId ? '#' + l.targetId : ''].filter(Boolean).join(' ')
  return [l.targetLabel, idRef].filter(Boolean).join(' · ')
}

function actionLabel(l: AuditLog): string {
  switch (l.action) {
    case 'job.run.start': return '任务开始'
    case 'job.run.finish': return '任务结束'
    case 'notify.email': return '邮件投递'
    case 'notify.inbox': return '站内信'
    case 'ai.approval': return '工具审批 · ' + (l.status || '')
    default: break
  }
  if (l.action.startsWith('tool.')) return '工具 · ' + l.action.slice(5)
  if (l.action.startsWith('http.')) {
    const rest = l.action.slice(5)
    const sp = rest.indexOf(' ')
    const method = sp > 0 ? rest.slice(0, sp).toUpperCase() : 'HTTP'
    let path = sp > 0 ? rest.slice(sp + 1) : ''
    // 000013 之前的记录把方法写了两遍（"put PUT /api/..."），展示时去掉重复前缀
    if (path.toUpperCase().startsWith(method + ' ')) path = path.slice(method.length + 1)
    return method + ' ' + path
  }
  return l.action
}

onMounted(reload)
</script>

<template>
  <div class="audit-page">
    <PageTopbar title="审计日志" subtitle="定时任务执行与通知投递的只读记录 · 按组织隔离">
      <button class="btn" :disabled="loading" @click="reload">{{ loading ? '加载中…' : '刷新' }}</button>
      <button class="btn btn-primary" :disabled="exporting" @click="exportCsv">{{ exporting ? '导出中…' : '导出 CSV' }}</button>
    </PageTopbar>

    <div class="audit-body">
    <div class="audit-filters">
      <select v-model="category" class="form-input audit-select" @change="reload">
        <option value="">全部类型</option>
        <option value="auth">认证</option>
        <option value="user">用户</option>
        <option value="file">文件</option>
        <option value="task">任务</option>
        <option value="share">分享</option>
        <option value="ai">AI</option>
        <option value="job">定时任务</option>
        <option value="system">系统</option>
      </select>
      <input v-model="targetId" class="form-input audit-input" placeholder="目标 ID（如任务 id，留空=全部）" @keyup.enter="reload" />
      <select v-model.number="limit" class="form-input audit-select" @change="reload">
        <option :value="50">50 条</option>
        <option :value="100">100 条</option>
        <option :value="200">200 条</option>
      </select>
      <span class="spacer"></span>
      <span class="audit-count">{{ logs.length }} 条</span>
    </div>

    <div class="audit-card">
      <table class="audit-table">
        <thead>
          <tr>
            <th>时间</th><th>分类</th><th>动作</th><th>目标</th><th>触发</th>
            <th>状态</th><th>耗时</th><th>渠道</th><th>用户</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="l in logs" :key="l.id">
            <tr class="audit-row" :class="{ open: expandedId === l.id }" @click="toggleDetail(l.id)">
              <td class="mono">{{ l.ts }}</td>
              <td><span class="audit-cat" :class="l.category">{{ categoryLabel(l.category) }}</span></td>
              <td :title="l.action">{{ actionLabel(l) }}</td>
              <td class="audit-target" :title="targetTitle(l)">
                <span v-if="l.targetLabel" class="audit-target-name">{{ l.targetLabel }}</span>
                <span v-else class="audit-target-type">{{ l.targetType || '—' }}</span>
                <span v-if="l.targetId" class="mono audit-target-id">#{{ shortId(l.targetId) }}</span>
              </td>
              <td>{{ l.trigger || '—' }}</td>
              <td>
                <span class="audit-status" :class="statusClass(l.status)">{{ l.status || '—' }}</span>
              </td>
              <td class="mono">{{ l.durationMs ? formatDuration(l.durationMs) : '—' }}</td>
              <td class="mono">{{ l.channels || '—' }}</td>
              <td :title="l.userId ? 'user #' + l.userId : ''">{{ l.userName || '—' }}</td>
            </tr>
            <tr v-if="expandedId === l.id" class="audit-detail-row">
              <td colspan="9"><pre>{{ prettyDetail(l.detail) }}</pre></td>
            </tr>
          </template>
          <tr v-if="!logs.length && !loading">
            <td colspan="9" class="audit-empty">暂无审计记录<br /><span>写操作、AI 工具调用与审批会写入这里</span></td>
          </tr>
        </tbody>
      </table>
    </div>
    </div>
  </div>
</template>

<style scoped>
.audit-page { height: 100%; box-sizing: border-box; display: flex; flex-direction: column; min-height: 0; }
.audit-body { flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 14px; padding: var(--dw-page-y) var(--dw-page-x); }
.audit-filters { display: flex; align-items: center; gap: 8px; }
.audit-filters .spacer { flex: 1; }
/* 控件外观走公共 .form-input，这里只收窄到工具条高度 */
.audit-filters .form-input { height: 30px; padding: 0 9px; font-size: 11px; }
.audit-input { min-width: 240px; }
.audit-count { font-size: 10px; color: var(--dw-mute); }
.audit-card {
  flex: 1; min-height: 0; overflow: auto; border-radius: 18px;
  border: 1px solid var(--dw-line); background: var(--dw-card);
}
.audit-table { width: 100%; border-collapse: collapse; font-size: 11px; }
.audit-table th {
  position: sticky; top: 0; z-index: 1; text-align: left; font-weight: 600;
  padding: 9px 12px; color: var(--dw-mute); background: var(--dw-card);
  border-bottom: 1px solid var(--dw-line);
}
.audit-table td { padding: 8px 12px; border-bottom: 1px solid var(--dw-line-soft); color: var(--dw-text); }
.audit-table tbody tr:hover td { background: rgba(var(--dw-w), .03); }
/* 行可点开 detail（只读 JSON） */
.audit-row { cursor: pointer; }
.audit-row.open td { background: rgba(var(--dw-w), .05); }
.audit-detail-row td { background: rgba(0, 0, 0, .18); padding: 0 12px 10px; }
.audit-detail-row pre {
  margin: 0; padding: 8px 10px; border-radius: 8px; overflow-x: auto;
  font-family: var(--dw-mono); font-size: 10px; line-height: 1.6; color: var(--dw-dim);
  background: rgba(var(--dw-w), .03); border: 1px solid var(--dw-line-soft);
  white-space: pre-wrap; word-break: break-all;
}
.audit-table .mono { font-family: var(--dw-mono); font-size: 10px; color: var(--dw-dim); }
/* 目标列：快照名单行省略（会话标题可能整句），id 弱化跟在后面，全量名走 title 悬停 */
.audit-target { max-width: 280px; }
.audit-target-name {
  display: inline-block; max-width: 200px; overflow: hidden; text-overflow: ellipsis;
  white-space: nowrap; vertical-align: bottom;
}
.audit-target-type { font-family: var(--dw-mono); font-size: 10px; color: var(--dw-dim); }
.audit-target-id { margin-left: 6px; opacity: .7; }
.audit-status { padding: 1px 7px; border-radius: 8px; border: 1px solid var(--dw-line); font-size: 9.5px; color: var(--dw-mute); }
.audit-status.ok { color: var(--dw-ok); border-color: rgba(52, 211, 153, .35); }
.audit-status.run { color: #fbbf24; border-color: rgba(251, 191, 36, .35); }
.audit-status.err { color: var(--dw-p); border-color: rgba(255, 77, 157, .35); }
/* 分类标签：AI / 定时任务 / 任务 用不同色相，其余统一弱化 */
.audit-cat {
  display: inline-block; padding: 1px 7px; border-radius: 7px; font-size: 9.5px;
  color: var(--dw-mute); border: 1px solid var(--dw-line);
}
.audit-cat.ai { color: #c9bcff; border-color: rgba(124, 92, 255, .35); }
.audit-cat.job { color: #8ff0ff; border-color: rgba(34, 211, 238, .35); }
.audit-cat.task { color: #a5ffd8; border-color: rgba(52, 211, 153, .3); }
.audit-cat.auth { color: #ffd0a8; border-color: rgba(255, 176, 32, .3); }
.audit-empty { text-align: center; padding: 42px 0; color: var(--dw-mute); line-height: 1.9; }
.audit-empty span { font-size: 10px; opacity: .8; }
</style>
