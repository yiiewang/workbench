<script setup lang="ts">
// 审计日志 / 邮件记录：只读查询，按组织隔离（管理员看全组织，成员只看自己的）。
// 邮件记录来自 mail_logs：每封真实投递的收件人/抄送/正文与投递结果（mail_logs 由 notify 写入）。
// 本组件是 /inbox 页的「审计日志 / 邮件记录」两个页签的内容（不带头部与页签栏），
// 刷新 / 导出由外层页面通过 defineExpose 调用。
import { computed, ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { listAudit, exportAudit, type AuditLog } from '../../api/audit'
import { listMail, getMail, exportMail, type MailLog } from '../../api/mail'
import { showToast, errMsg, formatDuration } from '../../lib/common'
import { renderMarkdown } from '../../lib/markdownRenderer'
import DrawerShell from '../ui/DrawerShell.vue'

const router = useRouter()

const props = defineProps<{
  /** 外层页签选中的子视图 */
  pane: 'audit' | 'mail'
}>()

const tab = ref<'audit' | 'mail'>(props.pane)
watch(() => props.pane, (next) => {
  if (tab.value === next) return
  tab.value = next
  if (next === 'mail' && !mailLoaded.value) reloadMails()
  if (next === 'audit' && !logs.value.length) reload()
})

/** 外层页面顶栏按这个值决定「刷新」按钮是否置灰 */
const busy = computed(() => (tab.value === 'audit' ? loading.value : mailLoading.value))
function reloadCurrent() {
  if (tab.value === 'audit') reload()
  else reloadMails()
}

// ---- 审计日志 ----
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
    const resp = tab.value === 'mail'
      ? await exportMail({ source: mailSource.value, status: mailStatus.value, q: mailQ.value.trim(), from: mailFrom.value, to: mailTo.value, limit: 5000 })
      : await exportAudit({ category: category.value, id: targetId.value.trim(), limit: 5000 })
    if (!resp.ok) throw new Error('HTTP ' + resp.status)
    const blob = await resp.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = (tab.value === 'mail' ? 'mail-' : 'audit-') + new Date().toISOString().slice(0, 16).replace(/[-:T]/g, '') + '.csv'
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

// 行展开：detail 是 JSON（路由/字段名/错误），结构化展示 + 原始 JSON 折叠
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

/** detail 的键值对（只处理对象；数组/标量退回原始 JSON） */
function detailPairs(raw?: string): { k: string; v: string }[] {
  if (!raw) return []
  try {
    const obj = JSON.parse(raw)
    if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return []
    return Object.entries(obj).map(([k, v]) => ({
      k,
      v: typeof v === 'string' ? v : JSON.stringify(v),
    }))
  } catch {
    return []
  }
}

function statusClass(s?: string): string {
  if (!s) return ''
  if (s === 'ok' || s === '200' || s === '201' || s === 'allow' || s === 'allow-session' || s === 'sent') return 'ok'
  if (s === 'running' || s === 'queued' || s.startsWith('2')) return 'run'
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

// ---- 邮件记录 ----
const mails = ref<MailLog[]>([])
const mailLoading = ref(false)
const mailLoaded = ref(false)
const mailSource = ref('')
const mailStatus = ref('')
const mailQ = ref('')
const mailFrom = ref('')
const mailTo = ref('')
const mailLimit = ref(50)
const mailOffset = ref(0)
const mailTotal = ref(0)
const mailHasMore = ref(false)

const mailDetail = ref<MailLog | null>(null)
const mailDetailLoading = ref(false)

async function reloadMails() {
  mailLoading.value = true
  try {
    const data = await listMail({
      source: mailSource.value, status: mailStatus.value, q: mailQ.value.trim(),
      from: mailFrom.value, to: mailTo.value,
      limit: mailLimit.value, offset: mailOffset.value,
    })
    mails.value = data?.mails || []
    mailTotal.value = data?.total || 0
    mailHasMore.value = !!data?.hasMore
    mailLoaded.value = true
  } catch (e: any) {
    showToast('加载邮件记录失败：' + errMsg(e, ''))
    mails.value = []
  } finally {
    mailLoading.value = false
  }
}

/** 筛选条件变化：回到第一页重查 */
function applyMailFilter() {
  mailOffset.value = 0
  reloadMails()
}

function mailPage(dir: 1 | -1) {
  const next = mailOffset.value + dir * mailLimit.value
  if (next < 0) return
  if (dir > 0 && !mailHasMore.value) return
  mailOffset.value = next
  reloadMails()
}

const SOURCE_LABEL: Record<string, string> = {
  'task.due': '任务到期',
  'task.reminder': '任务提醒',
  'job.run': '定时任务',
  'tool.send_email': 'AI 发信',
  'tool.notify_user': 'AI 通知',
}

const STATUS_LABEL: Record<string, string> = {
  queued: '投递中',
  sent: '已发送',
  failed: '失败',
}

function sourceLabel(s?: string): string {
  if (!s) return '—'
  return SOURCE_LABEL[s] || s
}

function mailStatusLabel(s?: string): string {
  if (!s) return '—'
  return STATUS_LABEL[s] || s
}

async function openMail(m: MailLog) {
  mailDetail.value = m
  mailDetailLoading.value = true
  try {
    const data = await getMail(m.id)
    if (data?.mail) mailDetail.value = data.mail
  } catch (e: any) {
    showToast('加载邮件详情失败：' + errMsg(e, ''))
  } finally {
    mailDetailLoading.value = false
  }
}

function closeMailDetail() {
  mailDetail.value = null
}

/** 邮件正文是 markdown（AI 排版前/工具输出都是 md）：抽屉里按渲染结果展示 */
const mailBodyHtml = computed(() =>
  renderMarkdown(mailDetail.value?.body || mailDetail.value?.bodyPreview || ''))

/** 关联跳转：任务 → Todo 定位，定时任务 → 任务详情 */
function openRelated(m: MailLog) {
  if (!m.relatedId) return
  if (m.relatedType === 'task') router.push({ path: '/todo', query: { task: m.relatedId } })
  else if (m.relatedType === 'job') router.push({ path: '/jobs', query: { id: m.relatedId } })
}

// 只加载当前页签的数据：从「邮件记录」直接进来时不必先拉一遍审计
onMounted(() => {
  if (props.pane === 'audit') reload()
  else if (!mailLoaded.value) reloadMails()
})

// 外层页面（/inbox 页签容器）通过 ref 调用：顶栏只保留一组刷新 / 导出按钮
defineExpose({ busy, reloadCurrent, exportCsv })
</script>

<template>
  <div class="audit-page">
    <div class="audit-body">
    <!-- 审计日志 -->
    <template v-if="tab === 'audit'">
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

      <div class="data-card">
        <table class="data-table">
          <thead>
            <tr>
              <th class="c-time">时间</th><th class="c-cat">分类</th><th>动作</th>
              <th class="c-target">目标</th><th class="c-trigger">触发</th>
              <th class="c-status">状态</th><th class="c-dur">耗时</th>
              <th class="c-chan">渠道</th><th class="c-user">用户</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="l in logs" :key="l.id">
              <tr class="data-row" :class="{ open: expandedId === l.id }" @click="toggleDetail(l.id)">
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
              <tr v-if="expandedId === l.id" class="data-detail">
                <td colspan="9">
                  <div class="audit-detail-box">
                    <div v-if="detailPairs(l.detail).length" class="audit-kv">
                      <div v-for="p in detailPairs(l.detail)" :key="p.k" class="audit-kv-row">
                        <span class="audit-kv-k">{{ p.k }}</span>
                        <span class="audit-kv-v">{{ p.v }}</span>
                      </div>
                    </div>
                    <details v-if="l.detail" class="audit-raw">
                      <summary>原始 JSON</summary>
                      <pre>{{ prettyDetail(l.detail) }}</pre>
                    </details>
                    <div v-else class="audit-no-detail">（无 detail）</div>
                  </div>
                </td>
              </tr>
            </template>
            <tr v-if="!logs.length && !loading">
              <td colspan="9" class="data-empty">暂无审计记录<br /><span>写操作、AI 工具调用与审批会写入这里</span></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 邮件记录 -->
    <template v-else>
      <div class="audit-filters">
        <select v-model="mailSource" class="form-input audit-select" @change="applyMailFilter">
          <option value="">全部来源</option>
          <option value="task.due">任务到期</option>
          <option value="task.reminder">任务提醒</option>
          <option value="job.run">定时任务</option>
          <option value="tool.send_email">AI 发信</option>
          <option value="tool.notify_user">AI 通知</option>
        </select>
        <select v-model="mailStatus" class="form-input audit-select" @change="applyMailFilter">
          <option value="">全部状态</option>
          <option value="queued">投递中</option>
          <option value="sent">已发送</option>
          <option value="failed">失败</option>
        </select>
        <input v-model="mailQ" class="form-input audit-input" placeholder="主题 / 收件人关键词" @keyup.enter="applyMailFilter" />
        <input v-model="mailFrom" type="date" class="form-input audit-date" title="起始时间" @change="applyMailFilter" />
        <input v-model="mailTo" type="date" class="form-input audit-date" title="结束时间" @change="applyMailFilter" />
        <button class="btn" type="button" @click="applyMailFilter">查询</button>
        <span class="spacer"></span>
        <span class="audit-count">{{ mailTotal }} 封</span>
      </div>

      <div class="data-card">
        <table class="data-table">
          <thead>
            <tr><th class="c-time">时间</th><th class="c-src">来源</th><th class="c-to">收件人</th><th class="c-cc">抄送</th><th>主题</th><th class="c-status">状态</th><th class="c-rel">关联</th><th class="c-user">用户</th></tr>
          </thead>
          <tbody>
            <tr v-for="m in mails" :key="m.id" class="data-row" @click="openMail(m)">
              <td class="mono">{{ m.ts }}</td>
              <td><span class="audit-cat mail">{{ sourceLabel(m.source) }}</span></td>
              <td class="mail-to" :title="m.to">{{ m.to }}</td>
              <td class="mono">{{ m.cc?.length ? m.cc.length + ' 人' : '—' }}</td>
              <td class="mail-subject" :title="m.subject">{{ m.subject }}</td>
              <td><span class="audit-status" :class="statusClass(m.status)">{{ mailStatusLabel(m.status) }}</span></td>
              <td class="mail-related" :title="m.relatedLabel || m.relatedId">
                {{ m.relatedLabel || (m.relatedType ? m.relatedType + (m.relatedId ? ' #' + shortId(m.relatedId) : '') : '—') }}
              </td>
              <td :title="m.userId ? 'user #' + m.userId : ''">{{ m.userName || '—' }}</td>
            </tr>
            <tr v-if="!mails.length && !mailLoading">
              <td colspan="8" class="data-empty">暂无邮件记录<br /><span>Todo 提醒、定时任务结果与工具发信会写入这里</span></td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="mail-pager">
        <button class="btn" type="button" :disabled="mailOffset <= 0 || mailLoading" @click="mailPage(-1)">上一页</button>
        <span class="audit-count">第 {{ Math.floor(mailOffset / mailLimit) + 1 }} 页 · 共 {{ mailTotal }} 封</span>
        <button class="btn" type="button" :disabled="!mailHasMore || mailLoading" @click="mailPage(1)">下一页</button>
      </div>
    </template>
    </div>

    <!-- 邮件详情抽屉：全局 DrawerShell（可拖宽、ESC 关闭、正文按 markdown 渲染） -->
    <DrawerShell
      v-if="mailDetail"
      :title="mailDetail.subject"
      storage-key="wb-mail-drawer-w"
      @close="closeMailDetail"
    >
      <div class="mail-meta">
        <span class="audit-status" :class="statusClass(mailDetail.status)">{{ mailStatusLabel(mailDetail.status) }}</span>
        <span class="audit-cat mail">{{ sourceLabel(mailDetail.source) }}</span>
        <button v-if="mailDetail.relatedId" class="mail-link" type="button" @click="openRelated(mailDetail)">
          查看{{ mailDetail.relatedType === 'job' ? '定时任务' : mailDetail.relatedType === 'task' ? '任务' : '关联' }} →
        </button>
      </div>
      <div class="mail-kv"><span>收件人</span><b>{{ mailDetail.to }}</b></div>
      <div class="mail-kv">
        <span>抄送</span>
        <b v-if="mailDetail.cc?.length" class="mail-cc">
          <i v-for="c in mailDetail.cc" :key="c">{{ c }}</i>
        </b>
        <b v-else>—</b>
      </div>
      <div class="mail-kv"><span>入队时间</span><b>{{ mailDetail.ts }}</b></div>
      <div v-if="mailDetail.sentAt" class="mail-kv"><span>发送成功</span><b>{{ mailDetail.sentAt }}</b></div>
      <div v-if="mailDetail.userName" class="mail-kv"><span>归属用户</span><b>{{ mailDetail.userName }}</b></div>
      <div v-if="mailDetail.relatedLabel" class="mail-kv"><span>关联</span><b>{{ mailDetail.relatedLabel }}</b></div>
      <div v-if="mailDetail.error" class="mail-error">{{ mailDetail.error }}</div>

      <div class="mail-body-title">正文<span v-if="mailDetailLoading">（加载中…）</span></div>
      <div v-if="mailBodyHtml" class="mail-body ai-md" v-html="mailBodyHtml"></div>
      <div v-else class="mail-body mail-empty">（无正文）</div>
    </DrawerShell>
  </div>
</template>

<style scoped>
.audit-page { height: 100%; box-sizing: border-box; display: flex; flex-direction: column; min-height: 0; }
/* 作为 /inbox 的页签内容：页签栏由外层页面提供，这里只留内容区 */
.audit-body { flex: 1; min-height: 0; display: flex; flex-direction: column; gap: 14px; padding: var(--dw-page-y) var(--dw-page-x); }
.audit-filters { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.audit-filters .spacer { flex: 1; }
/* 控件外观走公共 .form-input，这里只收窄到工具条高度 */
.audit-filters .form-input { height: 30px; padding: 0 9px; font-size: 11px; }
.audit-input { min-width: 200px; }
.audit-date { width: 132px; }
.audit-count { font-size: 10px; color: var(--dw-mute); }
/* 骨架（卡片 / 表头 / 行 hover / 展开行）走全局 .data-card / .data-table，这里只定列宽 */
.data-table .c-time { width: 132px; }
.data-table .c-cat { width: 80px; }
.data-table .c-target { width: 240px; }
.data-table .c-trigger { width: 88px; }
.data-table .c-status { width: 76px; }
.data-table .c-dur { width: 72px; }
.data-table .c-chan { width: 110px; }
.data-table .c-user { width: 90px; }
.data-table .c-src { width: 92px; }
.data-table .c-to { width: 200px; }
.data-table .c-cc { width: 56px; }
.data-table .c-rel { width: 180px; }
/* 展开块：上外边距 + 自身底色，跟上一行之间留出可见空隙 */
.audit-detail-box {
  margin-top: 10px; padding: 8px 10px; border-radius: 8px;
  background: rgba(var(--dw-w), .04); border: 1px solid var(--dw-line-soft);
}
.audit-kv { display: flex; flex-direction: column; gap: 4px; }
.audit-kv-row { display: flex; gap: 10px; font-size: 10.5px; line-height: 1.6; }
.audit-kv-k { flex: none; width: 120px; color: var(--dw-mute); font-family: var(--dw-mono); }
.audit-kv-v { min-width: 0; color: var(--dw-dim); white-space: pre-wrap; word-break: break-all; }
.audit-raw { margin-top: 6px; }
.audit-raw summary { cursor: pointer; font-size: 10px; color: var(--dw-mute); }
.audit-raw pre {
  margin: 6px 0 0; padding: 8px 10px; border-radius: 8px; overflow-x: auto;
  font-family: var(--dw-mono); font-size: 10px; line-height: 1.6; color: var(--dw-dim);
  background: rgba(var(--dw-w), .03); border: 1px solid var(--dw-line-soft);
  white-space: pre-wrap; word-break: break-all;
}
.audit-no-detail { font-size: 10px; color: var(--dw-mute); }
/* 目标列：快照名单行省略（会话标题可能整句），id 弱化跟在后面，全量名走 title 悬停 */
.audit-target { max-width: 280px; }
.audit-target-name {
  display: inline-block; max-width: 200px; overflow: hidden; text-overflow: ellipsis;
  white-space: nowrap; vertical-align: bottom;
}
.audit-target-type { font-family: var(--dw-mono); font-size: 10px; color: var(--dw-dim); }
.audit-target-id { margin-left: 6px; opacity: .7; }
/* 状态与分类都是短标签：整块不断行，宽度不够时挤别列而不是把「已发送」折成两行 */
.audit-status {
  display: inline-block; padding: 1px 7px; border-radius: 8px;
  border: 1px solid var(--dw-line); font-size: 9.5px; color: var(--dw-mute);
  white-space: nowrap;
}
.audit-status.ok { color: var(--dw-ok); border-color: rgba(52, 211, 153, .35); }
.audit-status.run { color: var(--dw-warn); border-color: rgba(251, 191, 36, .35); }
.audit-status.err { color: var(--dw-p); border-color: rgba(255, 77, 157, .35); }
/* 分类标签：AI / 定时任务 / 任务 用不同色相，其余统一弱化 */
.audit-cat {
  display: inline-block; padding: 1px 7px; border-radius: 7px; font-size: 9.5px;
  color: var(--dw-mute); border: 1px solid var(--dw-line);
  white-space: nowrap;
}
.audit-cat.ai { color: var(--dw-accent-text); border-color: rgba(124, 92, 255, .35); }
.audit-cat.job { color: var(--dw-code); border-color: rgba(34, 211, 238, .35); }
.audit-cat.task { color: var(--dw-ok); border-color: rgba(52, 211, 153, .3); }
.audit-cat.auth { color: var(--dw-warn); border-color: rgba(255, 176, 32, .3); }
.audit-cat.mail { color: var(--dw-warn); border-color: rgba(255, 176, 32, .3); }
/* 邮件列表 */
.mail-to { max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mail-subject { max-width: 320px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mail-related { max-width: 180px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--dw-dim); }
.mail-pager { display: flex; align-items: center; gap: 10px; justify-content: flex-end; }
/* 详情内容：外壳（遮罩 / 宽度拖拽 / 关闭）由全局 DrawerShell 提供 */
.mail-meta { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; flex-wrap: wrap; }
.mail-link { border: none; background: transparent; color: var(--dw-accent-text, #c9bcff); cursor: pointer; font-size: 10px; padding: 0; }
.mail-kv { display: flex; gap: 10px; font-size: 10.5px; line-height: 1.7; padding: 2px 0; }
.mail-kv > span { flex: none; width: 62px; color: var(--dw-mute); }
.mail-kv > b { min-width: 0; font-weight: 500; color: var(--dw-text); word-break: break-all; }
.mail-cc { display: flex; flex-wrap: wrap; gap: 4px; font-weight: 400; }
.mail-cc i {
  font-style: normal; padding: 1px 7px; border-radius: 6px; font-size: 10px;
  background: rgba(124, 92, 255, .10); border: 1px solid rgba(124, 92, 255, .35); color: var(--dw-accent-text, #c9bcff);
}
.mail-error {
  margin-top: 4px; padding: 7px 9px; border-radius: 8px; font-size: 10px; line-height: 1.6;
  color: var(--dw-p); background: rgba(255, 77, 157, .10); border: 1px solid rgba(255, 77, 157, .35);
  white-space: pre-wrap; word-break: break-all;
}
.mail-body-title { margin-top: 14px; font-size: 10px; color: var(--dw-mute); }
/* 正文是 markdown：排版走全局 .ai-md（标题 / 表格 / 代码块），这里只做浅底容器 */
.mail-body {
  margin-top: 6px; padding: 10px 12px; border-radius: 10px;
  font-size: 12px; line-height: 1.8; color: var(--dw-dim);
  background: rgba(var(--dw-w), .03); border: 1px solid var(--dw-line-soft);
  word-break: break-word;
}
.mail-empty { color: var(--dw-mute); }
</style>
