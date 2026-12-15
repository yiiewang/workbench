<script setup lang="ts">
// Admin 用户管理主区：右侧用户看板（信息概览 + 统计卡片）
// 创建/编辑/重置密码/删除均通过弹窗操作
import { ref, computed, watch } from 'vue'
import { showToast, errMsg } from '../lib/common'
import * as adminApi from '../api/admin'
import type { FeatureGroup, UserFeature } from '../api/admin'
import PageTopbar from '../components/shell/PageTopbar.vue'
import ModalShell from '../components/ui/ModalShell.vue'
import Button from '../components/ui/Button.vue'
import Input from '../components/ui/Input.vue'
import Select from '../components/ui/Select.vue'
import Switch from '../components/ui/Switch.vue'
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
// 分组 / 名称 / 描述 / 图标 / 分组 / 顺序全部由后端元数据下发（GET .../features），
// 前端只保留图标库（icon key → 样式 + svg），未知 icon 回退默认图标。
const featureIconLib: Record<string, { bg: string; color: string; svg: string }> = {
  file: {
    bg: 'color-mix(in srgb, var(--c-accent-alt) 16%, transparent)', color: 'var(--c-accent-alt)',
    svg: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
  },
  share: {
    bg: 'color-mix(in srgb, var(--c-err) 14%, transparent)', color: 'var(--c-err)',
    svg: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="M8.6 13.5l6.8 4M15.4 6.5l-6.8 4"/>',
  },
  todo: {
    bg: 'color-mix(in srgb, var(--c-accent) 16%, transparent)', color: 'var(--c-accent)',
    svg: '<path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
  },
  users: {
    bg: 'color-mix(in srgb, var(--c-warn) 14%, transparent)', color: 'var(--c-warn)',
    svg: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
  },
  mail: {
    bg: 'color-mix(in srgb, var(--c-ok) 14%, transparent)', color: 'var(--c-ok)',
    svg: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="M22 7l-10 6L2 7"/>',
  },
  bell: {
    bg: 'color-mix(in srgb, var(--c-accent-warm) 14%, transparent)', color: 'var(--c-accent-warm)',
    svg: '<path d="M18 8a6 6 0 0 0-12 0c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.7 21a2 2 0 0 1-3.4 0"/>',
  },
  grid: {
    bg: 'color-mix(in srgb, var(--c-text) 16%, transparent)', color: 'var(--c-text-mute)',
    svg: '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
  },
}
const defaultFeatureIcon = featureIconLib.grid
function featureIcon(icon?: string) {
  return (icon && featureIconLib[icon]) || defaultFeatureIcon
}

const userFeatures = ref<UserFeature[]>([])
const featureGroups = ref<FeatureGroup[]>([])
const activeFeatureGroup = ref('')
const featuresLoading = ref(false)

// 分组导航：后端 groups 决定顺序与名称；未声明的 group 自动成组（标题用 key 兜底）
const featureNav = computed(() => {
  const map = new Map<string, { key: string; label: string; order: number }>()
  for (const g of featureGroups.value) {
    map.set(g.key, { key: g.key, label: g.label || g.key, order: g.order ?? 999 })
  }
  for (const f of userFeatures.value) {
    const key = f.group || 'general'
    if (!map.has(key)) map.set(key, { key, label: key, order: 1000 + map.size })
  }
  return [...map.values()]
    .sort((a, b) => a.order - b.order)
    .map((g) => {
      const own = userFeatures.value.filter((f) => (f.group || 'general') === g.key)
      return { ...g, total: own.length, on: own.filter((f) => f.enabled).length }
    })
    .filter((g) => g.total > 0)
})

const currentFeatureGroup = computed(
  () => featureNav.value.find((g) => g.key === activeFeatureGroup.value) || featureNav.value[0] || null,
)
const currentGroupFeatures = computed(() => {
  const key = currentFeatureGroup.value?.key
  if (!key) return []
  return userFeatures.value
    .filter((f) => (f.group || 'general') === key)
    .sort((a, b) => (a.order ?? 999) - (b.order ?? 999))
})

// 选中用户变化时，加载该用户在当前组织的功能配置
watch(selectedUser, (u) => {
  if (u) {
    loadUserFeatures(u.id)
  } else {
    userFeatures.value = []
    featureGroups.value = []
  }
})

async function loadUserFeatures(userId: number) {
  featuresLoading.value = true
  try {
    const data = await adminApi.listUserFeatures(userId)
    userFeatures.value = data.features || []
    featureGroups.value = data.groups || []
    if (!featureNav.value.some((g) => g.key === activeFeatureGroup.value)) {
      activeFeatureGroup.value = featureNav.value[0]?.key || ''
    }
  } catch {
    userFeatures.value = []
    featureGroups.value = []
  } finally {
    featuresLoading.value = false
  }
}

async function toggleFeature(code: string, enabled: boolean) {
  const u = selectedUser.value
  if (!u) return
  const f = userFeatures.value.find((x) => x.code === code)
  if (!f) return
  const prev = f.enabled
  f.enabled = enabled // 乐观更新：只改当前条目，不重建列表
  const label = f.label || f.code
  try {
    await adminApi.updateUserFeature(u.id, code, enabled)
    showToast(`${label} ${enabled ? 'enabled' : 'disabled'}`)
    // 仅当配置的是当前登录用户自己时，才刷新全局功能集合（动态菜单即时生效）
    if (u.id === currentUser.value?.userId) {
      await refreshFeatures()
    }
  } catch (err: any) {
    f.enabled = prev
    showToast('Update failed: ' + errMsg(err))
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
const roleOptions = computed(() =>
  selectableRoles.value.map((r) => ({ label: r.name, value: r.id })),
)

// 完成率（百分比，避免除零）
const doneRate = computed(() => {
  if (!dashboard.value || dashboard.value.totalTasks === 0) return 0
  return Math.round((dashboard.value.doneTasks / dashboard.value.totalTasks) * 100)
})

// ============ 右栏三卡（对齐原型 16，desktop-ui.html:3463-3483） ============
// 最近活动：无后端活动流数据源，写死四条假数据（同原型文案），占位待接入
const recentActivities = [
  { color: 'var(--c-ok)', text: '完成「分享密码访问链路自测」', time: '今天 11:20' },
  { color: 'var(--c-accent-alt)', text: '创建分享链接 /internal/pipeline', time: '今天 09:42' },
  { color: 'var(--c-accent)', text: '更新任务「定时任务失败重试策略梳理」', time: '昨天 18:40' },
  { color: 'color-mix(in srgb, var(--c-text-on-accent) 30%, transparent)', text: '登录设备：Chrome · 上海', time: '2 小时前' },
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
      <Button variant="primary" @click="openCreate">＋ New User</Button>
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
      <Button variant="primary" @click="openCreate">+ New User</Button>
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
            <Button v-if="selectedUser.disabled" variant="primary" @click="openActivate">启用</Button>
            <Button @click="openEdit">编辑</Button>
            <Button @click="openPwd">重置密码</Button>
            <Button variant="danger" :disabled="deleting" @click="onDelete">删除</Button>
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

        <!-- 成员功能配置：后端下发分组与功能元数据；左侧分组导航，右侧只渲染当前分组 -->
        <div class="features-panel">
          <div class="features-header">
            <span class="features-title">Member Features</span>
            <span class="features-sub">当前组织内的功能开关 · 仅 owner / admin 可操作</span>
          </div>
          <div v-if="featuresLoading" class="features-empty">Loading…</div>
          <div v-else-if="featureNav.length === 0" class="features-empty">暂无功能项</div>
          <div v-else class="features-layout">
            <nav class="features-nav" aria-label="Feature groups">
              <button
                v-for="g in featureNav"
                :key="g.key"
                type="button"
                class="features-nav-item"
                :class="{ 'is-active': g.key === currentFeatureGroup?.key }"
                @click="activeFeatureGroup = g.key"
              >
                <span class="fn-dot" :class="{ 'has-on': g.on > 0 }"></span>
                <span class="fn-label">{{ g.label }}</span>
                <span class="fn-count">{{ g.on }}/{{ g.total }}</span>
              </button>
            </nav>
            <section class="features-content">
              <div class="features-content-head">
                <span class="fc-title">{{ currentFeatureGroup?.label }}</span>
                <span class="fc-count">{{ currentFeatureGroup?.on }} / {{ currentFeatureGroup?.total }} enabled</span>
              </div>
              <div class="features-list">
                <div v-for="f in currentGroupFeatures" :key="f.code" class="feature-item" :class="{ 'is-off': !f.enabled }">
                  <span
                    class="feature-icon"
                    :style="{ background: featureIcon(f.icon).bg, color: featureIcon(f.icon).color }"
                  >
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" v-html="featureIcon(f.icon).svg" />
                  </span>
                  <div class="feature-info">
                    <div class="feature-name">{{ f.label || f.code }}</div>
                    <div class="feature-code">{{ f.code }}</div>
                    <div v-if="f.description" class="feature-desc">{{ f.description }}</div>
                  </div>
                  <Switch
                    :model-value="f.enabled"
                    :label="f.label || f.code"
                    @update:model-value="toggleFeature(f.code, $event)"
                  />
                </div>
              </div>
            </section>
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
            <Input v-model="createForm.org" :readonly="!isAdmin" placeholder="组织名" />
          </div>
          <div class="form-row">
            <label class="form-label">姓名</label>
            <Input v-model="createForm.name" placeholder="登录名（全局唯一）" />
          </div>
          <div class="form-row">
            <label class="form-label">昵称</label>
            <Input v-model="createForm.nickname" placeholder="可选，显示用，留空则显示姓名" maxlength="24" />
          </div>
          <div class="form-row">
            <label class="form-label">初始密码</label>
            <Input v-model="createForm.password" type="password" />
          </div>
          <div class="form-row">
            <label class="form-label">角色</label>
            <Select v-model="createForm.roleId" :options="roleOptions" />
          </div>
          <div class="form-row">
            <label class="form-label">手机号</label>
            <Input v-model="createForm.mobile" placeholder="可选" />
          </div>
          <div class="form-row">
            <label class="form-label">通知邮箱</label>
            <Input v-model="createForm.email" placeholder="接收任务提醒" />
          </div>
      <template #actions>
        <Button @click="closeCreate()">取消</Button>
        <Button variant="primary" :disabled="saving" @click="submitCreate">创建用户</Button>
      </template>
    </ModalShell>

    <!-- 启用禁用账户（邮箱联系人）：补密码后转为正常账户 -->
    <ModalShell v-if="activateVisible" :title="`启用用户：${selectedUser?.nickname || selectedUser?.name || ''}`" width="400px" @close="activateVisible = false">
          <div class="form-row">
            <label class="form-label">姓名</label>
            <Input v-model="activateForm.name" placeholder="登录名（默认沿用邮箱前缀）" />
          </div>
          <div class="form-row">
            <label class="form-label">初始密码</label>
            <Input v-model="activateForm.password" type="password" placeholder="必填，启用后可登录" />
          </div>
      <template #actions>
        <Button @click="activateVisible = false">取消</Button>
        <Button variant="primary" :disabled="saving" @click="submitActivate">启用</Button>
      </template>
    </ModalShell>

    <!-- 编辑用户弹窗 -->
    <ModalShell v-if="editVisible" :title="`编辑用户：${selectedUser?.nickname || selectedUser?.name || ''}`" width="400px" @close="editVisible = false">
          <div class="form-row">
            <label class="form-label">姓名</label>
            <Input v-model="editForm.name" placeholder="登录名（全局唯一）" />
          </div>
          <div class="form-row">
            <label class="form-label">昵称</label>
            <Input v-model="editForm.nickname" placeholder="可选，留空则显示姓名" maxlength="24" />
          </div>
          <div class="form-row">
            <label class="form-label">手机号</label>
            <Input v-model="editForm.mobile" placeholder="可选" />
          </div>
          <div class="form-row">
            <label class="form-label">通知邮箱</label>
            <Input v-model="editForm.email" placeholder="接收任务提醒" />
          </div>
          <div class="form-row">
            <label class="form-label">角色</label>
            <Select v-model="editForm.roleId" :options="roleOptions" />
          </div>
      <template #actions>
        <Button @click="editVisible = false">取消</Button>
        <Button variant="primary" :disabled="saving" @click="submitEdit">保存</Button>
      </template>
    </ModalShell>

    <!-- 重置密码弹窗 -->
    <ModalShell v-if="pwdVisible" :title="`Reset Password — ${selectedUser?.name || ''}`" width="400px" @close="pwdVisible = false">
          <div class="form-row">
            <label class="form-label">新密码</label>
            <Input v-model="pwdForm" type="password" />
          </div>
      <template #actions>
        <Button @click="pwdVisible = false">取消</Button>
        <Button variant="primary" :disabled="saving" @click="submitPwd">重置</Button>
      </template>
    </ModalShell>
  </div>
</template>

<style scoped>
/* 页面骨架（padding / 滚动 / flex 列）由 styles/desktop.css 的 .d-shell .admin-board 统一提供 */

/* 成员功能配置面板 */
.features-panel {
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-bg-screen);
  padding: var(--sp-3) var(--sp-4);
}
.features-header {
  display: flex;
  align-items: baseline;
  gap: var(--sp-2);
  margin-bottom: var(--sp-2);
}
.features-title {
  font-size: var(--fs-3);
  font-weight: var(--fw-semibold);
  color: var(--c-text);
}
.features-sub {
  font-size: var(--fs-1);
  color: var(--c-text-dim);
}
.features-empty {
  font-size: var(--fs-2);
  color: var(--c-text-mute);
  padding: var(--sp-1) 0;
}
.features-layout {
  display: flex;
  gap: var(--sp-4);
  align-items: flex-start;
}
.features-nav {
  flex: none;
  width: 156px;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
}
.features-nav-item {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  width: 100%;
  padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-lg);
  border: 1px solid transparent;
  background: transparent;
  color: var(--c-text-dim);
  font: inherit;
  font-size: var(--fs-2);
  text-align: left;
  cursor: pointer;
  transition: background .15s ease, color .15s ease;
}
.features-nav-item:hover { background: color-mix(in srgb, var(--c-text) 5%, transparent); color: var(--c-text); }
.features-nav-item.is-active {
  background: color-mix(in srgb, var(--c-accent) 16%, transparent);
  border-color: color-mix(in srgb, var(--c-accent) 35%, transparent);
  color: var(--c-text);
  font-weight: var(--fw-semibold);
}
.fn-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--c-text) 22%, transparent);
}
.fn-dot.has-on { background: var(--c-ok); }
.fn-label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.fn-count {
  flex: none;
  font-size: var(--fs-code);
  font-weight: var(--fw-regular);
  color: var(--c-text-mute);
  font-variant-numeric: tabular-nums;
}
.features-nav-item.is-active .fn-count { color: var(--c-accent-text); }
.features-content { flex: 1; min-width: 0; }
.features-content-head {
  display: flex;
  align-items: baseline;
  gap: var(--sp-2);
  margin: 0 0 var(--sp-2);
}
.fc-title { font-size: var(--fs-2); font-weight: var(--fw-semibold); color: var(--c-text); }
.fc-count {
  margin-left: auto;
  font-size: var(--fs-1);
  color: var(--c-text-mute);
  font-variant-numeric: tabular-nums;
}
.features-list {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--sp-2);
  max-height: 420px;
  overflow-y: auto;
}
.feature-item.is-off { opacity: .78; }
.feature-desc {
  font-size: var(--fs-1);
  color: var(--c-text-dim);
  margin-top: var(--sp-1);
}
@media (max-width: 720px) {
  .features-layout { flex-direction: column; }
  .features-nav { width: 100%; flex-direction: row; overflow-x: auto; }
  .features-nav-item { width: auto; flex: none; }
}
.feature-item {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
}
.feature-icon {
  width: 32px;
  height: 32px;
  border-radius: var(--r-lg);
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
}
.feature-icon svg { width: 16px; height: 16px; }
.feature-info { flex: 1; min-width: 0; }
.feature-name {
  font-size: var(--fs-2);
  font-weight: var(--fw-medium);
  color: var(--c-text);
}
.feature-code {
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  font-family: var(--font-mono);
  margin-top: var(--sp-1);
}

/* 空状态 */
.empty-state {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--sp-2);
  color: var(--c-text-mute);
}
.empty-icon { font-size: var(--fs-display-md); opacity: 0.4; }
.empty-title { font-size: var(--fs-4); font-weight: var(--fw-medium); color: var(--c-text-dim); }
.empty-hint { font-size: var(--fs-2); margin-bottom: var(--sp-2); }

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
  gap: var(--sp-3);
  min-height: 0;
  min-width: 0;
  padding-right: var(--sp-4);
  border-right: 1px solid var(--c-border);
}
.uboard-top {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-1) 0 var(--sp-1);
}
.av {
  width: 56px;
  height: 56px;
  border-radius: var(--r-xl);
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--fs-7);
  font-weight: var(--fw-bold);
  color: var(--skin-avatar-fg);
  background: var(--skin-avatar-grad);
  box-shadow: 0 10px 26px color-mix(in srgb, var(--c-accent) 35%, transparent);
}
.ub-meta { min-width: 0; }
.ub-name {
  font-size: var(--fs-6);
  font-weight: var(--fw-bold);
  color: var(--c-text);
  display: flex;
  align-items: baseline;
  gap: var(--sp-2);
}
.you-tag {
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  font-style: italic;
  font-weight: var(--fw-regular);
}
.ub-org {
  font-size: var(--fs-1);
  color: var(--c-text-dim);
  margin-top: var(--sp-1);
}
.ub-tags {
  display: flex;
  gap: var(--sp-2);
  margin-top: var(--sp-2);
}
.ub-actions {
  display: flex;
  gap: var(--sp-2);
  flex-shrink: 0;
}

/* 角色标签 */
.role-tag {
  display: inline-block;
  padding: var(--sp-1) var(--sp-2);
  border-radius: var(--r-sm);
  font-size: var(--fs-1);
  font-weight: var(--fw-medium);
}
.role-tag.admin { background: color-mix(in srgb, var(--c-err) 12%, transparent); color: var(--c-err); }
.role-tag.org_admin { background: color-mix(in srgb, var(--c-warn) 14%, transparent); color: var(--c-warn); }
.role-tag.user { background: var(--skin-code-bg); color: var(--c-text-dim); }

/* 统计卡片 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--sp-3);
}
.stat-card {
  padding: var(--sp-4) var(--sp-4);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: var(--c-bg-screen);
  text-align: left;
}
.stat-num {
  font-size: var(--fs-7);
  font-weight: var(--fw-bold);
  color: var(--c-text);
  line-height: 1.2;
}
.stat-label {
  font-size: var(--fs-code);
  color: var(--c-text-dim);
  margin-top: var(--sp-2);
}

/* 详细信息 */
.detail-card {
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  background: var(--c-bg-screen);
  padding: var(--sp-2) var(--sp-4);
}

/* 右栏三卡（最近活动 / 账号状态 / 权限提示） */
.board-aside {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
  min-width: 0;
  padding-left: var(--sp-4);
}
.aside-card {
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-bg-screen);
  padding: var(--sp-3) var(--sp-3);
}
.aside-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  color: var(--c-text);
  margin-bottom: var(--sp-2);
}
.aside-more { font-size: var(--fs-1); font-weight: var(--fw-regular); color: var(--c-text-mute); }
.ua-item {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  padding: var(--sp-1) 0;
}
.ua-item i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  margin-top: var(--sp-1);
  flex-shrink: 0;
}
.ua-text { font-size: var(--fs-1); color: var(--c-text-dim); line-height: 1.4; }
.ua-time { font-size: var(--fs-code); font-weight: var(--fw-regular); color: var(--c-text-mute); margin-top: var(--sp-1); }
.aside-label {
  font-size: var(--fs-code);
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--c-text-mute);
  margin-bottom: var(--sp-2);
}
.aside-row {
  display: flex;
  justify-content: space-between;
  gap: var(--sp-2);
  font-size: var(--fs-1);
  padding: var(--sp-1) 0;
}
.aside-row span { color: var(--c-text-dim); flex-shrink: 0; }
.aside-row b { color: var(--c-text); font-weight: var(--fw-medium); min-width: 0; }
.aside-active { color: var(--c-ok); }
.aside-email { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.aside-note { font-size: var(--fs-1); color: var(--c-text-mute); line-height: 1.5; }

/* 空状态（组织概览统计 + 占位卡） */
.org-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--sp-2);
  width: min(560px, 100%);
}
.stat-fake { color: var(--c-text-mute); font-size: var(--fs-code); margin-left: var(--sp-1); }
.empty-card {
  width: min(560px, 100%);
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px dashed var(--c-border);
  border-radius: var(--r-sm);
  color: var(--c-text-mute);
  font-size: var(--fs-1);
}
.field-row {
  display: flex;
  justify-content: space-between;
  padding: var(--sp-2) 0;
  font-size: var(--fs-2);
  border-bottom: 1px solid var(--c-border);
}
.field-row:last-child { border-bottom: none; }
.field-label { color: var(--c-text-dim); }
.field-value { color: var(--c-text); font-family: var(--font-mono); }

/* ===== 移动端（≤900px，与全局断点同步）：看板纵向堆叠，触屏友好 ===== */
@media (max-width: 900px) {
  .admin-board { padding: var(--sp-2); }
  .board { grid-template-columns: 1fr; }
  /* 主卡边界取消，右栏改上下排 */
  .uboard { padding-right: 0; border-right: none; }
  .board-aside { padding-left: 0; }
  /* 头部横排可换行：头像 + 信息 + 操作按钮 */
  .uboard-top { flex-wrap: wrap; }
  .ub-actions { margin-left: auto; }
  .ub-actions .ui-btn { padding: var(--sp-1) var(--sp-3); font-size: var(--fs-2); }
  /* 统计 4 → 2 列，功能配置 2 → 1 列 */
  .stats-grid { grid-template-columns: repeat(2, 1fr); gap: var(--sp-2); }
  .stat-num { font-size: var(--fs-6); }
  .features-list { grid-template-columns: 1fr; }
  .org-stats { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 540px) {
  /* 窄屏：操作按钮占满整行 */
  .ub-actions { width: 100%; margin-left: 0; }
  .ub-actions .ui-btn { flex: 1; }
}
.form-row {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  margin-bottom: var(--sp-3);
}
.form-label {
  flex: 0 0 80px;
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  color: var(--c-text-dim);
  text-align: right;
}
/* 控件外观由基础组件提供，这里只补本页的弹性宽度 */
.form-row .ui-input,
.form-row .ui-select-wrap { flex: 1; min-width: 0; }
</style>
