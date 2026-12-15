<script setup lang="ts">
// 移动端"我的"页：用户卡片 + 账户信息（通知邮箱行内编辑）+ 组织切换 + 退出登录。
// 统计数字来自现有接口（根目录条目 / AI 会话 / 任务），失败只显示占位。
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { currentUser, clearAuth, orgs, currentOrgId, switchOrg } from '../../stores/auth'
import { resetIdentityScopedState } from '../../stores/identityReset'
import { showToast, errMsg } from '../../lib/common'
import { updateMyEmail } from '../../api/auth'
import { getTree } from '../../api/files'
import { getTasks } from '../../api/tasks'
import { listAISessions } from '../../api/ai'
import Button from '../../components/ui/Button.vue'

const router = useRouter()

const roleLabel: Record<string, string> = {
  admin: '管理员',
  org_admin: '组织管理员',
  user: '成员',
}

const initial = computed(() => (currentUser.value?.userName || '?').charAt(0).toUpperCase())
const email = computed(() => (currentUser.value as any)?.email || '')

// ---- 概览统计 ----
const stats = ref({ files: 0, sessions: 0, tasks: 0 })

onMounted(async () => {
  const [tree, list, sessions] = await Promise.allSettled([
    getTree('/'),
    getTasks(),
    listAISessions(),
  ])

  if (tree.status === 'fulfilled' && tree.value) {
    const dirs = Array.isArray(tree.value.dirs) ? tree.value.dirs : []
    const files = Array.isArray(tree.value.files) ? tree.value.files : []
    stats.value.files = dirs.length + files.length
  }

  if (list.status === 'fulfilled' && list.value) {
    const data: any = list.value
    const u = data?.orgs?.[String(currentUser.value?.orgId)]?.[String(currentUser.value?.userId)]
    const tasks = Array.isArray(u?.tasks) ? u.tasks : (Array.isArray(data?.tasks) ? data.tasks : [])
    stats.value.tasks = tasks.length
  }

  if (sessions.status === 'fulfilled' && sessions.value) {
    stats.value.sessions = Array.isArray(sessions.value.sessions) ? sessions.value.sessions.length : 0
  }
})

// ---- 通知邮箱（任务到期提醒投递目标）----
const emailEditing = ref(false)
const emailInput = ref('')

function startEmailEdit() {
  if (emailEditing.value) return
  emailInput.value = email.value
  emailEditing.value = true
}

async function saveEmail() {
  const value = emailInput.value.trim()
  try {
    await updateMyEmail(value)
    if (currentUser.value) (currentUser.value as any).email = value
    emailEditing.value = false
    showToast(value ? '邮箱已更新' : '已清空邮箱（不再接收提醒）')
  } catch (e: any) {
    showToast(errMsg(e, '保存失败'))
  }
}

async function onSwitchOrg(orgId: number) {
  if (orgId === currentOrgId.value) return
  try {
    await switchOrg(orgId)
    resetIdentityScopedState()
    showToast('已切换组织')
    router.push('/m')
  } catch {
    showToast('切换失败')
  }
}

function doLogout() {
  clearAuth()
  resetIdentityScopedState()
  router.push('/login')
}
</script>

<template>
<div class="m-profile">
  <header class="m-page-header">
    <div class="m-page-title">我的</div>
  </header>

  <!-- 用户卡片 -->
  <div class="m-user-card">
    <div class="m-p-row">
      <div class="m-avatar">{{ initial }}</div>
      <div class="m-user-meta">
        <div class="m-user-name">{{ currentUser?.userName }}</div>
        <div class="m-user-org">{{ currentUser?.orgName }}</div>
        <span class="m-role-tag">{{ roleLabel[currentUser?.role || 'user'] || currentUser?.role }}</span>
      </div>
    </div>
    <div class="m-stats">
      <div class="m-stat"><b>{{ stats.files }}</b><span>文件</span></div>
      <div class="m-stat"><b>{{ stats.sessions }}</b><span>AI 会话</span></div>
      <div class="m-stat"><b>{{ stats.tasks }}</b><span>任务</span></div>
    </div>
  </div>

  <!-- 账户 -->
  <div class="m-sec"><span class="m-sec-t">账户</span></div>
  <div class="m-card-list">
    <div class="m-set-row">
      <div class="m-set-tx">用户 ID<small>用于接口鉴权与日志</small></div>
      <span class="m-set-val">{{ currentUser?.userId }}</span>
    </div>
    <div class="m-set-row">
      <div class="m-set-tx">组织 ID<small>当前组织</small></div>
      <span class="m-set-val">{{ currentUser?.orgId }}</span>
    </div>
    <div class="m-set-row is-clickable" @click="startEmailEdit">
      <div class="m-set-tx">通知邮箱<small>任务到期提醒投递到此</small></div>
      <span class="m-set-val">{{ email || '未设置' }}</span>
    </div>
    <!-- 行内编辑：输入框 + 取消 / 保存（单行） -->
    <div v-if="emailEditing" class="m-inline-edit">
      <input
        v-model="emailInput"
        type="email"
        inputmode="email"
        placeholder="you@example.com"
        class="m-inline-input"
      />
      <div class="m-inline-btns">
        <Button size="sm" variant="secondary" @click="emailEditing = false">取消</Button>
        <Button size="sm" variant="primary" @click="saveEmail">保存</Button>
      </div>
    </div>
  </div>

  <!-- 组织 -->
  <div class="m-sec"><span class="m-sec-t">组织</span><span class="m-sec-n">{{ orgs.length }}</span></div>
  <div class="m-card-list">
    <div
      v-for="o in orgs"
      :key="o.orgId"
      class="m-set-row is-clickable"
      :class="{ active: o.orgId === currentOrgId }"
      @click="onSwitchOrg(o.orgId)"
    >
      <div class="m-set-tx">{{ o.orgName }}<small>{{ roleLabel[o.role] || o.role }}</small></div>
      <span class="m-set-val" :class="{ check: o.orgId === currentOrgId }">{{ o.orgId === currentOrgId ? '✓' : '›' }}</span>
    </div>
    <div v-if="!orgs.length" class="m-page-empty">暂无组织信息</div>
  </div>

  <div class="m-logout-wrap">
    <Button variant="danger-ghost" size="lg" @click="doLogout">退出登录</Button>
  </div>
</div>
</template>

<style scoped>
.m-profile {
  padding: 0 0 var(--sp-6);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.m-page-header { padding: var(--sp-1) var(--sp-3) var(--sp-2); }
.m-page-title { text-align: center; font-size: var(--fs-5); font-weight: var(--fw-semibold); }

/* 用户卡片：素卡，无渐变 */
.m-user-card {
  margin: 0 var(--sp-4);
  padding: var(--sp-4);
  border-radius: var(--r-xl);
  background: var(--skin-glass);
}
.m-p-row { display: flex; align-items: center; gap: var(--sp-3); }
.m-avatar {
  width: 52px; height: 52px; border-radius: 50%; flex-shrink: 0;
  background: color-mix(in srgb, var(--c-accent) 12%, transparent); color: var(--c-accent);
  display: flex; align-items: center; justify-content: center;
  font-size: var(--fs-7); font-weight: var(--fw-bold);
}
.m-user-meta { min-width: 0; }
.m-user-name { font-size: var(--fs-5); font-weight: var(--fw-semibold); color: var(--c-text); }
.m-user-org { font-size: var(--fs-2); color: var(--c-text-mute); margin: var(--sp-1) 0 var(--sp-2); }
.m-role-tag {
  display: inline-block; font-size: var(--fs-1); padding: var(--sp-1) var(--sp-2); border-radius: var(--r-sm);
  background: var(--c-bg-hover); color: var(--c-text-dim);
}

/* 统计行：贴在用户卡底部，用发丝线分隔 */
.m-stats { display: flex; margin-top: var(--sp-3); padding-top: var(--sp-3); border-top: .5px solid var(--c-border); }
.m-stat { flex: 1; text-align: center; }
.m-stat + .m-stat { border-left: .5px solid var(--c-border); }
.m-stat b { display: block; font-size: var(--fs-5); font-weight: var(--fw-semibold); color: var(--c-text); }
.m-stat span { font-size: var(--fs-1); color: var(--c-text-mute); }

/* 分组标题 / 卡片 */
.m-sec { display: flex; align-items: center; gap: var(--sp-2); margin: var(--sp-2) var(--sp-5) calc(var(--sp-1) * -1); }
.m-sec-t { font-size: var(--fs-2); font-weight: var(--fw-semibold); letter-spacing: .06em; color: var(--c-text-mute); text-transform: uppercase; }
.m-sec-n { font-size: var(--fs-1); color: var(--c-text-mute); border: 0; background: none; padding: 0; }

.m-card-list { margin: 0 var(--sp-4); background: var(--skin-glass); border-radius: var(--r-xl); overflow: hidden; }

/* 设置行 */
.m-set-row {
  display: flex; align-items: center; gap: var(--sp-3); padding: var(--sp-3) var(--sp-4); position: relative;
}
.m-set-row + .m-set-row::before {
  content: ""; position: absolute; left: 16px; right: 0; top: 0; height: .5px; background: var(--c-border);
}
.m-set-row.is-clickable { cursor: pointer; }
.m-set-row.is-clickable:active { background: var(--c-bg-hover); }
.m-set-row.active .m-set-tx { color: var(--c-text); }
.m-set-tx { flex: 1; min-width: 0; font-size: var(--fs-4); color: var(--c-text); }
.m-set-tx small { display: block; font-size: var(--fs-2); color: var(--c-text-mute); margin-top: var(--sp-1); }
.m-set-val {
  font-size: var(--fs-3); color: var(--c-text-mute); max-width: 45%;
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.m-set-val.check { color: var(--c-accent); font-size: var(--fs-4); font-weight: var(--fw-bold); }

/* 邮箱行内编辑 */
.m-inline-edit { display: flex; align-items: center; gap: var(--sp-2); padding: 0 var(--sp-4) var(--sp-3); }
.m-inline-input {
  flex: 1; min-width: 0; height: 38px; padding: 0 var(--sp-3);
  border: .5px solid var(--c-border); border-radius: var(--r-lg);
  background: var(--c-bg-screen); color: var(--c-text); font-size: var(--fs-5); outline: none;
}
.m-inline-input:focus { border-color: var(--c-accent); }
.m-inline-btns { display: flex; gap: var(--sp-2); }

.m-logout-wrap { margin: var(--sp-2) var(--sp-4) 0; }
.m-logout-wrap :deep(.ui-btn) { width: 100%; height: 50px; border-radius: var(--r-xl); font-size: var(--fs-4); }
</style>
