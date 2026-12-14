<script setup lang="ts">
// Admin 用户管理主区：右侧用户看板（信息概览 + 统计卡片）
// 创建/编辑/重置密码/删除均通过弹窗操作
import { ref, computed, watch } from 'vue'
import { showToast, errMsg } from '../lib/common'
import * as adminApi from '../api/admin'
import type { UserOrgFeature } from '../api/admin'
import PageTopbar from '../components/shell/PageTopbar.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import {
  roles,
  users,
  selectedId,
  selectedUser,
  dashboard,
  loadAdminData,
  selectUser,
  clearSelectionIfDeleted,
  createVisible,
  openCreate,
  closeCreate,
} from '../stores/adminStore'
import { isAdmin, currentUser, refreshFeatures } from '../stores/auth'
import { confirmAction } from '../lib/confirm'

// ============ 成员功能配置（per-user-per-org） ============
// 功能标识 → 展示名（UI 全英文）
const featureLabels: Record<string, string> = {
  file: 'File Browser',
  share: 'Share',
  todo: 'Todo Board',
  admin: 'User Management',
}

// 功能行图标（同原型 16 ufeatures）：彩色圆角块 + 白描线图标
const featureIcons: Record<string, { bg: string; color: string; svg: string }> = {
  file: {
    bg: 'rgba(34,211,238,.16)', color: 'var(--dw-c)',
    svg: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
  },
  share: {
    bg: 'rgba(255,77,157,.14)', color: 'var(--dw-p)',
    svg: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="M8.6 13.5l6.8 4M15.4 6.5l-6.8 4"/>',
  },
  todo: {
    bg: 'rgba(124,92,255,.16)', color: 'var(--dw-v)',
    svg: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
  },
  admin: {
    bg: 'rgba(255,176,32,.14)', color: 'var(--dw-y)',
    svg: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
  },
}
const userFeatures = ref<UserOrgFeature[]>([])
const featuresLoading = ref(false)

// 选中用户变化时，加载该用户在当前组织的功能配置
watch(selectedUser, (u) => {
  if (u) {
    loadUserFeatures(u.id)
  } else {
    userFeatures.value = []
  }
})

async function loadUserFeatures(userId: number) {
  featuresLoading.value = true
  try {
    const data = await adminApi.listUserFeatures(userId)
    userFeatures.value = data.features || []
  } catch {
    userFeatures.value = []
  } finally {
    featuresLoading.value = false
  }
}

async function toggleFeature(code: string, enabled: boolean) {
  const u = selectedUser.value
  if (!u) return
  try {
    await adminApi.updateUserFeature(u.id, code, enabled)
    showToast(`${featureLabels[code] || code} ${enabled ? 'enabled' : 'disabled'}`)
    await loadUserFeatures(u.id)
    // 仅当配置的是当前登录用户自己时，才刷新全局功能集合（动态菜单即时生效）
    if (u.id === currentUser.value?.userId) {
      await refreshFeatures()
    }
  } catch (err: any) {
    showToast('Update failed: ' + errMsg(err))
    await loadUserFeatures(u.id) // 回滚本地状态
  }
}

// ============ 弹窗状态 ============
const editVisible = ref(false)
const pwdVisible = ref(false)
const saving = ref(false)
const deleting = ref(false)

// 新建表单
const createForm = ref({ org: '', name: '', nickname: '', password: '', roleId: 2, mobile: '', email: '' })
// 编辑表单
const editForm = ref({ name: '', nickname: '', mobile: '', email: '', roleId: 2 })
// 重置密码表单
const pwdForm = ref('')
// 启用禁用账户（邮箱联系人）：必须设密码；姓名可选（默认保留邮箱前缀）
const activateVisible = ref(false)
const activateForm = ref({ name: '', password: '' })

// 可选角色：org_admin 不能授予 admin 角色（id=1）
const selectableRoles = computed(() =>
  roles.value.filter((r) => isAdmin.value || r.id !== 1),
)

// 完成率（百分比，避免除零）
const doneRate = computed(() => {
  if (!dashboard.value || dashboard.value.totalTasks === 0) return 0
  return Math.round((dashboard.value.doneTasks / dashboard.value.totalTasks) * 100)
})

// ============ 右栏三卡（对齐原型 16，desktop-ui.html:3463-3483） ============
// 最近活动：无后端活动流数据源，写死四条假数据（同原型文案），占位待接入
const recentActivities = [
  { color: 'var(--dw-ok)', text: '完成「分享密码访问链路自测」', time: '今天 11:20' },
  { color: 'var(--dw-c)', text: '创建分享链接 /internal/pipeline', time: '今天 09:42' },
  { color: 'var(--dw-v)', text: '更新任务「定时任务失败重试策略梳理」', time: '昨天 18:40' },
  { color: 'rgba(255,255,255,.3)', text: '登录设备：Chrome · 上海', time: '2 小时前' },
]

// 账号状态：通知邮箱为真实数据；「状态」「待处理邀请」无数据源，占位写死
const accountEmail = computed(() => selectedUser.value?.email || '—')

// 组织概览（对齐原型 17 主区，desktop-ui.html:3527-3532）：Members / Admins 真实统计，
// Invites / Inactive 无数据源，占位 0
const orgStats = computed(() => [
  { num: users.value.length, label: 'Members', fake: false },
  { num: users.value.filter((u) => u.role === 'admin' || u.role === 'org_admin').length, label: 'Admins', fake: false },
  { num: 0, label: 'Invites', fake: true },
  { num: 0, label: 'Inactive', fake: true },
])

// ============ 新建 ============
// 打开新建弹窗时初始化表单（org 字段：admin 可跨 org，org_admin 锁定自己 org）
watch(createVisible, (v) => {
  if (!v) return
  createForm.value = {
    org: isAdmin.value ? '' : (currentUser.value?.orgName || ''),
    name: '',
    nickname: '',
    password: '',
    roleId: 2,
    mobile: '',
    email: '',
  }
})

// 进入页面时若无选中用户，默认选中第一个用户，保证 main 始终展示看板
watch(users, (list) => {
  if (selectedId.value == null && list.length > 0) {
    selectUser(list[0].id)
  }
}, { immediate: true })

async function submitCreate() {
  if (!createForm.value.org.trim() || !createForm.value.name.trim() || !createForm.value.password) {
    showToast('Org, name and password are required')
    return
  }
  saving.value = true
  try {
    const created = await adminApi.createUser({
      org: createForm.value.org.trim(),
      name: createForm.value.name.trim(),
      nickname: createForm.value.nickname.trim(),
      password: createForm.value.password,
      roleId: createForm.value.roleId,
      mobile: createForm.value.mobile.trim(),
      email: createForm.value.email.trim(),
    })
    showToast('User created')
    closeCreate()
    await loadAdminData()
    selectUser(created.id)
  } catch (err: any) {
    showToast('Create failed: ' + errMsg(err))
  } finally {
    saving.value = false
  }
}

// ============ 编辑 ============
function openEdit() {
  const u = selectedUser.value
  if (!u) return
  editForm.value = { name: u.name, nickname: (u as any).nickname || '', mobile: u.mobile || '', email: (u as any).email || '', roleId: u.roleId }
  editVisible.value = true
}

async function submitEdit() {
  const u = selectedUser.value
  if (!u) return
  if (!editForm.value.name.trim()) {
    showToast('Name is required')
    return
  }
  saving.value = true
  try {
    await adminApi.updateUser(u.id, {
      name: editForm.value.name.trim(),
      nickname: editForm.value.nickname.trim(),
      mobile: editForm.value.mobile.trim(),
      email: editForm.value.email.trim(),
      roleId: editForm.value.roleId,
    })
    showToast('User updated')
    editVisible.value = false
    await loadAdminData()
  } catch (err: any) {
    showToast('Update failed: ' + errMsg(err))
  } finally {
    saving.value = false
  }
}

// ============ 启用禁用账户（邮箱联系人） ============
function openActivate() {
  const u = selectedUser.value
  if (!u) return
  activateForm.value = { name: u.name, password: '' }
  activateVisible.value = true
}

async function submitActivate() {
  const u = selectedUser.value
  if (!u) return
  if (!activateForm.value.password) {
    showToast('启用需要设置密码')
    return
  }
  saving.value = true
  try {
    await adminApi.activateUser(u.id, {
      password: activateForm.value.password,
      name: activateForm.value.name.trim() || undefined,
    })
    showToast('用户已启用')
    activateVisible.value = false
    await loadAdminData()
  } catch (err: any) {
    showToast('启用失败：' + errMsg(err))
  } finally {
    saving.value = false
  }
}

// ============ 重置密码 ============
function openPwd() {
  if (!selectedUser.value) return
  pwdForm.value = ''
  pwdVisible.value = true
}

async function submitPwd() {
  const u = selectedUser.value
  if (!u) return
  if (!pwdForm.value) {
    showToast('Password is required')
    return
  }
  saving.value = true
  try {
    await adminApi.updateUser(u.id, { password: pwdForm.value })
    showToast('Password reset')
    pwdVisible.value = false
  } catch (err: any) {
    showToast('Reset failed: ' + errMsg(err))
  } finally {
    saving.value = false
  }
}

// ============ 删除 ============
async function onDelete() {
  const u = selectedUser.value
  if (!u) return
  const ok = await confirmAction({
    title: 'Delete user',
    message: `Delete user "${u.name}" (${u.orgName})? This cannot be undone.`,
    confirmText: 'Delete',
    danger: true,
  })
  if (!ok) return
  deleting.value = true
  try {
    await adminApi.deleteUser(u.id)
    showToast('User deleted')
    clearSelectionIfDeleted(u.id)
    await loadAdminData()
  } catch (err: any) {
    showToast('Delete failed: ' + errMsg(err))
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="admin-board">
    <!-- 顶栏（原型 topbar） -->
    <PageTopbar title="用户管理" :subtitle="`${currentUser?.orgName || '组织'} · ${users.length} 名成员`">
      <button class="btn btn-primary" @click="openCreate">＋ New User</button>
    </PageTopbar>

    <!-- 空状态（原型 17 主区：组织概览统计 + 占位提示卡） -->
    <div v-if="!selectedUser" class="empty-state">
      <div class="org-stats">
        <div v-for="s in orgStats" :key="s.label" class="stat-card">
          <div class="stat-num">{{ s.num }}</div>
          <div class="stat-label">{{ s.label }}<span v-if="s.fake" class="stat-fake" title="暂无数据源，占位展示">·占位</span></div>
        </div>
      </div>
      <div class="empty-card">Select a member or create a new user</div>
      <button class="btn btn-primary" @click="openCreate">+ New User</button>
    </div>

    <!-- 用户看板（原型 16）：左主卡（横排头部 + 统计 + 详情 + 功能开关）+ 右三卡列 -->
    <div v-else class="board">
      <div class="uboard">
        <div class="uboard-top">
          <div class="av">{{ selectedUser.name.charAt(0).toUpperCase() }}</div>
          <div class="ub-meta">
            <div class="ub-name">
              {{ selectedUser.nickname || selectedUser.name }}
              <span v-if="selectedUser.id === currentUser?.userId" class="you-tag">you</span>
            </div>
            <div class="ub-org">{{ selectedUser.orgName }}<template v-if="selectedUser.email"> · {{ selectedUser.email }}</template></div>
            <div class="ub-tags">
              <span v-if="selectedUser.disabled" class="role-tag">未激活</span>
              <span v-else class="role-tag" :class="selectedUser.role">{{ selectedUser.role }}</span>
            </div>
          </div>
          <span class="spacer"></span>
          <div class="ub-actions">
            <button v-if="selectedUser.disabled" class="btn btn-primary" @click="openActivate">启用</button>
            <button class="btn" @click="openEdit">编辑</button>
            <button class="btn" @click="openPwd">重置密码</button>
            <button class="btn btn-danger" :disabled="deleting" @click="onDelete">删除</button>
          </div>
        </div>

        <div class="stats-grid">
          <div class="stat-card">
            <div class="stat-num">{{ dashboard?.totalTasks ?? '—' }}</div>
            <div class="stat-label">Total Tasks</div>
          </div>
          <div class="stat-card">
            <div class="stat-num">{{ dashboard?.doneTasks ?? '—' }}</div>
            <div class="stat-label">Done Tasks</div>
          </div>
          <div class="stat-card">
            <div class="stat-num">{{ dashboard?.shareCount ?? '—' }}</div>
            <div class="stat-label">Shares</div>
          </div>
          <div class="stat-card">
            <div class="stat-num">{{ doneRate }}%</div>
            <div class="stat-label">Done Rate</div>
          </div>
        </div>

        <div class="detail-card">
          <div v-if="selectedUser.nickname" class="field-row"><span class="field-label">登录名</span><span class="field-value">{{ selectedUser.name }}</span></div>
          <div class="field-row"><span class="field-label">User ID</span><span class="field-value">{{ selectedUser.id }}</span></div>
          <div class="field-row"><span class="field-label">Org ID</span><span class="field-value">{{ selectedUser.orgId }}</span></div>
          <div class="field-row"><span class="field-label">Mobile</span><span class="field-value">{{ selectedUser.mobile || '—' }}</span></div>
          <div class="field-row"><span class="field-label">Created</span><span class="field-value">{{ selectedUser.createdAt }}</span></div>
        </div>

        <!-- 成员功能配置：当前选中用户在当前组织的功能开关（owner/admin 与平台 admin 可操作） -->
        <div class="features-panel">
          <div class="features-header">
            <span class="features-title">Member Features</span>
            <span class="features-sub">当前组织内的功能开关 · 仅 owner / admin 可操作</span>
          </div>
          <div v-if="featuresLoading" class="features-empty">Loading…</div>
          <div v-else class="features-list">
            <div v-for="f in userFeatures" :key="f.featureCode" class="feature-item">
              <span
                class="feature-icon"
                :style="{ background: featureIcons[f.featureCode]?.bg, color: featureIcons[f.featureCode]?.color }"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" v-html="featureIcons[f.featureCode]?.svg" />
              </span>
              <div class="feature-info">
                <div class="feature-name">{{ featureLabels[f.featureCode] || f.featureCode }}</div>
                <div class="feature-code">{{ f.featureCode }}</div>
              </div>
              <label class="switch">
                <input
                  type="checkbox"
                  :checked="f.enabled"
                  @change="toggleFeature(f.featureCode, ($event.target as HTMLInputElement).checked)"
                />
                <span class="slider"></span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <!-- 右栏三卡（原型 16）：最近活动（占位）+ 账号状态 + 权限提示 -->
      <div class="board-aside">
        <div class="aside-card aside-activity">
          <div class="aside-head"><span>最近活动</span><span class="aside-more">全部</span></div>
          <div v-for="(a, i) in recentActivities" :key="i" class="ua-item">
            <i :style="{ background: a.color }"></i>
            <div>
              <div class="ua-text">{{ a.text }}</div>
              <b class="ua-time">{{ a.time }}</b>
            </div>
          </div>
        </div>
        <div class="aside-card">
          <div class="aside-label">账号状态</div>
          <div class="aside-row"><span>状态</span><b class="aside-active">active</b></div>
          <div class="aside-row"><span>通知邮箱</span><b class="aside-email" :title="accountEmail">{{ accountEmail }}</b></div>
          <div class="aside-row"><span>待处理邀请</span><b>0</b></div>
        </div>
        <div class="aside-card">
          <div class="aside-label">权限提示</div>
          <div class="aside-note">平台 admin 可跨组织管理全部用户；org_admin 仅能管理本组织成员，且不能授予 admin 角色。</div>
        </div>
      </div>
    </div>

    <!-- 新建用户弹窗 -->
    <ModalShell v-if="createVisible" title="新建用户" width="400px" @close="closeCreate()">
          <div class="form-row">
            <label class="form-label">组织</label>
            <input v-model="createForm.org" class="form-input" :readonly="!isAdmin" placeholder="组织名" />
          </div>
          <div class="form-row">
            <label class="form-label">姓名</label>
            <input v-model="createForm.name" class="form-input" placeholder="登录名（全局唯一）" />
          </div>
          <div class="form-row">
            <label class="form-label">昵称</label>
            <input v-model="createForm.nickname" class="form-input" placeholder="可选，显示用，留空则显示姓名" maxlength="24" />
          </div>
          <div class="form-row">
            <label class="form-label">初始密码</label>
            <input v-model="createForm.password" type="password" class="form-input" />
          </div>
          <div class="form-row">
            <label class="form-label">角色</label>
            <select v-model="createForm.roleId" class="form-input">
              <option v-for="r in selectableRoles" :key="r.id" :value="r.id">{{ r.name }}</option>
            </select>
          </div>
          <div class="form-row">
            <label class="form-label">手机号</label>
            <input v-model="createForm.mobile" class="form-input" placeholder="可选" />
          </div>
          <div class="form-row">
            <label class="form-label">通知邮箱</label>
            <input v-model="createForm.email" class="form-input" placeholder="接收任务提醒" />
          </div>
      <template #actions>
        <button class="btn" @click="closeCreate()">取消</button>
        <button class="btn btn-primary" :disabled="saving" @click="submitCreate">创建用户</button>
      </template>
    </ModalShell>

    <!-- 启用禁用账户（邮箱联系人）：补密码后转为正常账户 -->
    <ModalShell v-if="activateVisible" :title="`启用用户：${selectedUser?.nickname || selectedUser?.name || ''}`" width="400px" @close="activateVisible = false">
          <div class="form-row">
            <label class="form-label">姓名</label>
            <input v-model="activateForm.name" class="form-input" placeholder="登录名（默认沿用邮箱前缀）" />
          </div>
          <div class="form-row">
            <label class="form-label">初始密码</label>
            <input v-model="activateForm.password" type="password" class="form-input" placeholder="必填，启用后可登录" />
          </div>
      <template #actions>
        <button class="btn" @click="activateVisible = false">取消</button>
        <button class="btn btn-primary" :disabled="saving" @click="submitActivate">启用</button>
      </template>
    </ModalShell>

    <!-- 编辑用户弹窗 -->
    <ModalShell v-if="editVisible" :title="`编辑用户：${selectedUser?.nickname || selectedUser?.name || ''}`" width="400px" @close="editVisible = false">
          <div class="form-row">
            <label class="form-label">姓名</label>
            <input v-model="editForm.name" class="form-input" placeholder="登录名（全局唯一）" />
          </div>
          <div class="form-row">
            <label class="form-label">昵称</label>
            <input v-model="editForm.nickname" class="form-input" placeholder="可选，留空则显示姓名" maxlength="24" />
          </div>
          <div class="form-row">
            <label class="form-label">手机号</label>
            <input v-model="editForm.mobile" class="form-input" placeholder="可选" />
          </div>
          <div class="form-row">
            <label class="form-label">通知邮箱</label>
            <input v-model="editForm.email" class="form-input" placeholder="接收任务提醒" />
          </div>
          <div class="form-row">
            <label class="form-label">角色</label>
            <select v-model="editForm.roleId" class="form-input">
              <option v-for="r in selectableRoles" :key="r.id" :value="r.id">{{ r.name }}</option>
            </select>
          </div>
      <template #actions>
        <button class="btn" @click="editVisible = false">取消</button>
        <button class="btn btn-primary" :disabled="saving" @click="submitEdit">保存</button>
      </template>
    </ModalShell>

    <!-- 重置密码弹窗 -->
    <ModalShell v-if="pwdVisible" :title="`Reset Password — ${selectedUser?.name || ''}`" width="400px" @close="pwdVisible = false">
          <div class="form-row">
            <label class="form-label">新密码</label>
            <input v-model="pwdForm" type="password" class="form-input" />
          </div>
      <template #actions>
        <button class="btn" @click="pwdVisible = false">取消</button>
        <button class="btn btn-primary" :disabled="saving" @click="submitPwd">重置</button>
      </template>
    </ModalShell>
  </div>
</template>

<style scoped>
/* 页面骨架（padding / 滚动 / flex 列）由 styles/desktop.css 的 .d-shell .admin-board 统一提供 */

/* 成员功能配置面板 */
.features-panel {
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg);
  padding: 12px 16px;
}
.features-header {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 10px;
}
.features-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}
.features-sub {
  font-size: 11px;
  color: var(--text-dim);
}
.features-empty {
  font-size: 12px;
  color: var(--text-muted);
  padding: 4px 0;
}
.features-list {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
}
.feature-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
}
.feature-icon {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
}
.feature-icon svg { width: 16px; height: 16px; }
.feature-info { flex: 1; min-width: 0; }
.feature-name {
  font-size: 12px;
  font-weight: 500;
  color: var(--text);
}
.feature-code {
  font-size: 10px;
  color: var(--text-muted);
  font-family: var(--mono, monospace);
  margin-top: 1px;
}

/* 开关 */
.switch {
  position: relative;
  display: inline-block;
  width: 34px;
  height: 18px;
  flex-shrink: 0;
}
.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}
.slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 18px;
  transition: 0.2s;
}
.slider::before {
  content: '';
  position: absolute;
  height: 12px;
  width: 12px;
  left: 2px;
  bottom: 2px;
  background: #fff;
  border-radius: 50%;
  transition: 0.2s;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
}
.switch input:checked + .slider {
  background: var(--accent);
  border-color: var(--accent);
}
.switch input:checked + .slider::before {
  transform: translateX(16px);
}

/* 空状态 */
.empty-state {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--text-muted);
}
.empty-icon { font-size: 32px; opacity: 0.4; }
.empty-title { font-size: 14px; font-weight: 500; color: var(--text-dim); }
.empty-hint { font-size: 12px; margin-bottom: 8px; }

/* 看板（原型 16）：左主卡 uboard + 右三卡列，gap:0 用 padding+border 分隔 */
.board {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 0;
  width: 100%;
  align-items: start;
}

/* 左主卡：横排头部 + 统计 + 详情 + 功能开关，纵向堆叠 */
.uboard {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
  min-width: 0;
  padding-right: 18px;
  border-right: 1px solid var(--border);
}
.uboard-top {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 2px 0 4px;
}
.av {
  width: 56px;
  height: 56px;
  border-radius: 18px;
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  font-weight: 700;
  color: #0d0f18;
  background: linear-gradient(145deg, #c9bcff, var(--dw-c));
  box-shadow: 0 10px 26px rgba(124, 92, 255, 0.35);
}
.ub-meta { min-width: 0; }
.ub-name {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
  display: flex;
  align-items: baseline;
  gap: 6px;
}
.you-tag {
  font-size: 10px;
  color: var(--text-muted);
  font-style: italic;
  font-weight: 400;
}
.ub-org {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 3px;
}
.ub-tags {
  display: flex;
  gap: 6px;
  margin-top: 7px;
}
.ub-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}

/* 角色标签 */
.role-tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 500;
}
.role-tag.admin { background: rgba(255, 77, 157, .12); color: var(--dw-err); }
.role-tag.org_admin { background: rgba(255, 176, 32, .14); color: var(--dw-warn); }
.role-tag.user { background: var(--code-bg); color: var(--text-dim); }

/* 统计卡片 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}
.stat-card {
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg);
  text-align: left;
}
.stat-num {
  font-size: 22px;
  font-weight: 700;
  color: var(--text);
  line-height: 1.2;
}
.stat-label {
  font-size: 10.5px;
  color: var(--text-dim);
  margin-top: 6px;
}

/* 详细信息 */
.detail-card {
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg);
  padding: 6px 18px;
}

/* 右栏三卡（最近活动 / 账号状态 / 权限提示） */
.board-aside {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  padding-left: 18px;
}
.aside-card {
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg);
  padding: 12px 14px;
}
.aside-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
  margin-bottom: 8px;
}
.aside-more { font-size: 11px; font-weight: 400; color: var(--text-muted); }
.ua-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 5px 0;
}
.ua-item i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  margin-top: 5px;
  flex-shrink: 0;
}
.ua-text { font-size: 11.5px; color: var(--text-dim); line-height: 1.4; }
.ua-time { font-size: 10px; font-weight: 400; color: var(--text-muted); margin-top: 1px; }
.aside-label {
  font-size: 9px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--text-muted);
  margin-bottom: 6px;
}
.aside-row {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 11.5px;
  padding: 4px 0;
}
.aside-row span { color: var(--text-dim); flex-shrink: 0; }
.aside-row b { color: var(--text); font-weight: 500; min-width: 0; }
.aside-active { color: var(--dw-ok); }
.aside-email { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.aside-note { font-size: 11px; color: var(--text-muted); line-height: 1.5; }

/* 空状态（组织概览统计 + 占位卡） */
.org-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
  width: min(560px, 100%);
}
.stat-fake { color: var(--text-muted); font-size: 9px; margin-left: 2px; }
.empty-card {
  width: min(560px, 100%);
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px dashed var(--border);
  border-radius: 6px;
  color: var(--text-muted);
  font-size: 11.5px;
}
.field-row {
  display: flex;
  justify-content: space-between;
  padding: 9px 0;
  font-size: 12px;
  border-bottom: 1px solid var(--border);
}
.field-row:last-child { border-bottom: none; }
.field-label { color: var(--text-dim); }
.field-value { color: var(--text); font-family: var(--mono, monospace); }

/* ===== 移动端（≤900px，与全局断点同步）：看板纵向堆叠，触屏友好 ===== */
@media (max-width: 900px) {
  .admin-board { padding: 8px; }
  .board { grid-template-columns: 1fr; }
  /* 主卡边界取消，右栏改上下排 */
  .uboard { padding-right: 0; border-right: none; }
  .board-aside { padding-left: 0; }
  /* 头部横排可换行：头像 + 信息 + 操作按钮 */
  .uboard-top { flex-wrap: wrap; }
  .ub-actions { margin-left: auto; }
  .ub-actions .btn { padding: 5px 12px; font-size: 12px; }
  /* 统计 4 → 2 列，功能配置 2 → 1 列 */
  .stats-grid { grid-template-columns: repeat(2, 1fr); gap: 8px; }
  .stat-num { font-size: 18px; }
  .features-list { grid-template-columns: 1fr; }
  .org-stats { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 540px) {
  /* 窄屏：操作按钮占满整行 */
  .ub-actions { width: 100%; margin-left: 0; }
  .ub-actions .btn { flex: 1; }
}
.form-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.form-label {
  flex: 0 0 80px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-dim);
  text-align: right;
}
/* .form-input 外观由 styles/desktop.css 统一提供，这里只补本页的弹性宽度 */
.form-row .form-input { flex: 1; min-width: 0; }
</style>
