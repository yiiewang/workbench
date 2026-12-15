<script setup lang="ts">
// Admin 侧栏：可搜索/筛选的用户列表（点击选中 → 主区显示详情）
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  users,
  filteredUsers,
  searchQuery,
  selectedId,
  loadAdminData,
  selectUser,
  openCreate,
} from '../../stores/adminStore'
import { currentUser } from '../../stores/auth'
import { injectSidebarHeader } from '../../composables/useSidebarHeader'
import Button from '../ui/Button.vue'
import IconButton from '../ui/IconButton.vue'

// 向 layout 的 sidebar-header 注入用户数量 badge
const header = injectSidebarHeader()
watch(() => users.value.length, (v) => {
  if (header) header.badge = v ? String(v) : ''
}, { immediate: true })
onUnmounted(() => { if (header) header.badge = '' })

onMounted(() => {
  loadAdminData()
})

type StatusFilter = 'all' | 'active' | 'inactive'
const statusFilter = ref<StatusFilter>('all')

const activeCount = computed(() => users.value.filter((u) => !u.disabled).length)
const inactiveCount = computed(() => users.value.length - activeCount.value)

const statusOptions = computed<{ key: StatusFilter; label: string; count: number }[]>(() => [
  { key: 'all', label: 'All', count: users.value.length },
  { key: 'active', label: 'Active', count: activeCount.value },
  { key: 'inactive', label: '未激活', count: inactiveCount.value },
])

// 搜索过滤在 store 的 filteredUsers 上再叠加状态筛选
const visibleUsers = computed(() => {
  if (statusFilter.value === 'active') return filteredUsers.value.filter((u) => !u.disabled)
  if (statusFilter.value === 'inactive') return filteredUsers.value.filter((u) => !!u.disabled)
  return filteredUsers.value
})

function clearSearch() {
  searchQuery.value = ''
}

function avatarClass(u: { role: string; disabled?: boolean }) {
  if (u.disabled) return 'muted'
  if (u.role === 'admin') return 'violet'
  if (u.role === 'org_admin') return 'amber'
  return 'pink'
}
</script>

<template>
  <div class="admin-sidebar">
    <div class="toolbar">
      <div class="search-wrap" :class="{ 'has-value': searchQuery.trim() !== '' }">
        <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
          <circle cx="11" cy="11" r="7" />
          <path d="M20 20l-3.5-3.5" />
        </svg>
        <input
          v-model="searchQuery"
          class="search-input"
          type="text"
          placeholder="Search name / org…"
          spellcheck="false"
        />
        <IconButton
          v-if="searchQuery.trim() !== ''"
          size="sm"
          plain
          label="Clear search"
          class="search-clear"
          @click="clearSearch"
        >×</IconButton>
      </div>
      <div class="filter-row">
        <button
          v-for="opt in statusOptions"
          :key="opt.key"
          type="button"
          class="filter-chip"
          :class="{ 'is-active': statusFilter === opt.key }"
          @click="statusFilter = opt.key"
        >
          {{ opt.label }}<span class="n">{{ opt.count }}</span>
        </button>
        <Button variant="primary" size="sm" style="margin-left: auto" @click="openCreate">＋ New</Button>
      </div>
    </div>

    <div class="user-list">
      <div v-if="!visibleUsers.length" class="list-empty">No users</div>
      <div
        v-for="u in visibleUsers"
        :key="u.id"
        class="user-item"
        :class="{ active: selectedId === u.id, 'is-inactive': u.disabled }"
        @click="selectUser(u.id)"
      >
        <span class="user-avatar" :class="avatarClass(u)">{{ (u.nickname || u.name).charAt(0).toUpperCase() }}</span>
        <div class="user-info">
          <div class="user-main">
            <span class="user-name">{{ u.nickname || u.name }}</span>
            <span v-if="u.disabled" class="u-tag inactive">未激活</span>
            <span v-else class="u-tag" :class="u.role">{{ u.role }}</span>
            <span v-if="u.id === currentUser?.userId" class="u-tag you">you</span>
          </div>
          <div class="user-sub">
            <span class="status-dot"></span>
            <span>{{ u.orgName }}</span>
            <span v-if="u.email" class="user-email">· {{ u.email }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="side-foot">
      <span>Active {{ activeCount }} · 未激活 {{ inactiveCount }}</span>
      <span><b>{{ visibleUsers.length }}</b> shown</span>
    </div>
  </div>
</template>

<style scoped>
.admin-sidebar {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* 工具区：搜索 + 状态筛选 + 新建 */
.toolbar {
  flex: none;
  padding: var(--sp-2) var(--sp-2) var(--sp-2);
  border-bottom: 1px solid var(--c-border-soft);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.search-wrap {
  position: relative;
}
.search-icon {
  position: absolute;
  left: 9px;
  top: 50%;
  transform: translateY(-50%);
  width: 13px;
  height: 13px;
  color: var(--c-text-mute);
  pointer-events: none;
}
.search-input {
  width: 100%;
  height: 30px;
  padding: 0 var(--sp-6) 0 var(--sp-6);
  font-size: var(--fs-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
  color: var(--c-text);
  box-sizing: border-box;
  outline: none;
  transition: border-color .15s ease;
}
.search-input::placeholder { color: var(--c-text-mute); }
.search-input:focus { border-color: color-mix(in srgb, var(--c-accent) 55%, transparent); }
.search-clear {
  position: absolute;
  right: 3px;
  top: 50%;
  transform: translateY(-50%);
}

.filter-row {
  display: flex;
  align-items: center;
  gap: var(--sp-1);
  flex-wrap: wrap;
}
.filter-chip {
  appearance: none;
  border: 1px solid var(--c-border);
  background: transparent;
  color: var(--c-text-dim);
  border-radius: var(--r-pill);
  padding: var(--sp-1) var(--sp-2);
  font: inherit;
  font-size: var(--fs-code);
  line-height: 1.4;
  cursor: pointer;
  transition: background .15s ease, color .15s ease, border-color .15s ease;
}
.filter-chip:hover { color: var(--c-text); }
.filter-chip.is-active {
  background: color-mix(in srgb, var(--c-accent) 18%, transparent);
  border-color: color-mix(in srgb, var(--c-accent) 45%, transparent);
  color: var(--c-accent-text);
  font-weight: var(--fw-semibold);
}
.filter-chip .n {
  margin-left: var(--sp-1);
  opacity: .65;
  font-variant-numeric: tabular-nums;
}

/* 用户列表 */
.user-list {
  flex: 1;
  overflow-y: auto;
  padding: var(--sp-2) var(--sp-2) var(--sp-2);
  scrollbar-width: thin;
  scrollbar-color: color-mix(in srgb, var(--c-text) 16%, transparent) transparent;
}
.user-list::-webkit-scrollbar { width: 6px; }
.user-list::-webkit-scrollbar-thumb {
  background: color-mix(in srgb, var(--c-text) 16%, transparent);
  border-radius: var(--r-sm);
}
.list-empty {
  padding: var(--sp-6) var(--sp-3);
  font-size: var(--fs-2);
  color: var(--c-text-mute);
  text-align: center;
}

.user-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-lg);
  cursor: pointer;
  transition: background .12s ease;
}
.user-item + .user-item { margin-top: var(--sp-1); }
.user-item:hover { background: color-mix(in srgb, var(--c-text) 4%, transparent); }
.user-item.active { background: color-mix(in srgb, var(--c-accent) 14%, transparent); }
.user-item.active::before {
  content: "";
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 3px;
  border-radius: 0 var(--r-sm) var(--r-sm) 0;
  background: var(--c-accent);
}
.user-item.active .user-name { color: var(--c-text); }

.user-avatar {
  flex: none;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--fs-2);
  font-weight: var(--fw-bold);
  color: var(--c-text-on-accent);
}
.user-avatar.violet {
  background: linear-gradient(145deg, color-mix(in srgb, var(--c-accent) 55%, var(--c-text-on-accent)), var(--c-accent));
}
.user-avatar.amber {
  background: linear-gradient(145deg, color-mix(in srgb, var(--c-accent-warm) 55%, var(--c-text-on-accent)), var(--c-accent-warm));
}
.user-avatar.pink {
  background: linear-gradient(145deg, color-mix(in srgb, var(--c-accent-hot) 55%, var(--c-text-on-accent)), var(--c-accent-hot));
}
.user-avatar.muted {
  background: color-mix(in srgb, var(--c-text) 8%, transparent);
  color: var(--c-text-mute);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c-text) 8%, transparent);
}

.user-info { min-width: 0; flex: 1; }
.user-main {
  display: flex;
  align-items: center;
  gap: var(--sp-1);
  min-width: 0;
}
.user-name {
  font-size: var(--fs-2);
  font-weight: var(--fw-semibold);
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-item.is-inactive .user-name { color: var(--c-text-dim); }

/* 标签：角色 / 未激活 / you */
.u-tag {
  flex: none;
  display: inline-flex;
  align-items: center;
  height: 16px;
  padding: 0 var(--sp-1);
  border-radius: var(--r-sm);
  font-size: var(--fs-code);
  font-weight: var(--fw-semibold);
  line-height: 1;
  white-space: nowrap;
}
.u-tag.admin { background: var(--c-err-bg); color: var(--c-err); }
.u-tag.org_admin { background: var(--c-warn-bg); color: var(--c-warn); }
.u-tag.user { background: color-mix(in srgb, var(--c-text) 6%, transparent); color: var(--c-text-mute); }
.u-tag.inactive {
  background: color-mix(in srgb, var(--c-text) 5%, transparent);
  color: var(--c-text-mute);
  border: 1px dashed color-mix(in srgb, var(--c-text) 16%, transparent);
}
.u-tag.you { background: var(--c-accent-bg); color: var(--c-accent-text); }

.user-sub {
  display: flex;
  align-items: center;
  gap: var(--sp-1);
  margin-top: var(--sp-1);
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  overflow: hidden;
  white-space: nowrap;
}
.status-dot {
  flex: none;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--c-ok);
}
.user-item.is-inactive .status-dot { background: color-mix(in srgb, var(--c-text) 25%, transparent); }
.user-email {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 底部汇总 */
.side-foot {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-3);
  border-top: 1px solid var(--c-border-soft);
  font-size: var(--fs-code);
  color: var(--c-text-mute);
  white-space: nowrap;
}
.side-foot b { color: var(--c-text-dim); font-weight: var(--fw-semibold); font-variant-numeric: tabular-nums; }

/* 移动端（≤900px）：抽屉内触屏行高加大 */
@media (max-width: 900px) {
  .user-item { padding: var(--sp-2) var(--sp-3); }
  .user-name { font-size: var(--fs-3); }
  .user-sub { font-size: var(--fs-1); }
  .filter-chip { font-size: var(--fs-1); }
}
</style>
