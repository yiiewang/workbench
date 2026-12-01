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
        <button class="m-btn-s" @click="emailEditing = false">取消</button>
        <button class="m-btn-s pri" @click="saveEmail">保存</button>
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

  <button class="m-logout" @click="doLogout">退出登录</button>
</div>
</template>

<style scoped>
.m-profile {
  padding: 10px 18px 20px;
  max-width: 640px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* 用户卡片 */
.m-user-card {
  position: relative;
  overflow: hidden;
  padding: 18px;
  border-radius: 24px;
  background: linear-gradient(150deg, rgba(120, 140, 175, .20), #ffffff 62%);
  border: 1px solid rgba(22, 25, 34, .07);
  box-shadow: 0 10px 30px rgba(22, 25, 34, .08);
  margin-bottom: 2px;
}
.m-p-row { display: flex; align-items: center; gap: 12px; }
.m-avatar {
  width: 52px;
  height: 52px;
  border-radius: 18px;
  background: radial-gradient(circle at 30% 25%, #ffffff, #dde3ec 55%, #b3bfd0);
  color: #16181f;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 700;
  flex-shrink: 0;
}
.m-user-meta { min-width: 0; }
.m-user-name { font-size: 17px; font-weight: 700; color: var(--text); }
.m-user-org { font-size: 11px; color: var(--text-dim); margin: 4px 0 7px; }
.m-role-tag {
  display: inline-block;
  font-size: 10.5px;
  color: var(--text-dim);
  background: rgba(255, 255, 255, .70);
  border: 1px solid rgba(22, 25, 34, .10);
  border-radius: 9px;
  padding: 1px 8px;
}

.m-stats { display: flex; gap: 8px; margin-top: 12px; }
.m-stat {
  flex: 1;
  padding: 9px 10px;
  border-radius: 14px;
  background: rgba(255, 255, 255, .70);
  border: 1px solid rgba(22, 25, 34, .05);
}
.m-stat b { display: block; font-size: 15px; color: var(--text); }
.m-stat span { font-size: 9.5px; color: var(--text-muted); }

/* 设置行 */
.m-set-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 14px;
}
.m-set-row + .m-set-row { border-top: 1px solid rgba(22, 25, 34, .06); }
.m-set-row.is-clickable { cursor: pointer; }
.m-set-row.is-clickable:active { background: var(--hover); }
.m-set-row.active .m-set-tx { color: var(--text); }
.m-set-tx { flex: 1; min-width: 0; font-size: 12.5px; color: var(--text); }
.m-set-tx small { display: block; font-size: 10.5px; color: var(--text-muted); margin-top: 3px; }
.m-set-val {
  font-size: 11px;
  color: var(--text-muted);
  max-width: 42%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.m-set-val.check { color: var(--accent); font-size: 13px; font-weight: 700; }

/* 邮箱行内编辑 */
.m-inline-edit {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 14px 13px;
}
.m-inline-input {
  flex: 1;
  min-width: 0;
  height: 38px;
  padding: 0 12px;
  border: 1px solid rgba(92, 117, 151, .35);
  border-radius: 12px;
  background: #ffffff;
  color: var(--text-dim);
  font-size: 12.5px;
  outline: none;
}
.m-inline-input:focus { border-color: rgba(92, 117, 151, .7); }
.m-inline-btns { display: flex; gap: 6px; }
.m-btn-s {
  padding: 6px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: #ffffff;
  color: var(--text-dim);
  font-size: 11.5px;
  cursor: pointer;
}
.m-btn-s.pri { background: #1b1f28; color: #ffffff; border-color: transparent; }

.m-logout {
  margin-top: 2px;
  height: 42px;
  border: 1px solid rgba(138, 106, 116, .34);
  background: rgba(138, 106, 116, .10);
  color: #8a4f5f;
  border-radius: 16px;
  font-size: 12.5px;
  cursor: pointer;
}
.m-logout:active { background: rgba(138, 106, 116, .16); }
</style>
