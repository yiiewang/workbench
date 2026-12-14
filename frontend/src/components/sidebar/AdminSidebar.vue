<script setup lang="ts">
// Admin 侧栏：可搜索的用户列表（点击选中 → 主区显示详情）
import { onMounted, onUnmounted, watch } from 'vue'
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

// 向 layout 的 sidebar-header 注入用户数量 badge
const header = injectSidebarHeader()
watch(() => users.value.length, (v) => {
  if (header) header.badge = v ? String(v) : ''
}, { immediate: true })
onUnmounted(() => { if (header) header.badge = '' })

onMounted(() => {
  loadAdminData()
})

function avatarClass(u: { id: number; role: string }) {
  if (u.role === 'admin') return 'violet'
  if (u.role === 'org_admin') return 'amber'
  return 'pink'
}
</script>

<template>
  <div class="admin-sidebar">
    <div class="search-box">
      <input
        v-model="searchQuery"
        class="search-input"
        type="text"
        placeholder="Search name / org…"
        spellcheck="false"
      />
    </div>

    <button class="btn btn-primary new-btn" @click="openCreate">+ New User</button>

    <div class="user-list">
      <div v-if="!filteredUsers.length" class="list-empty">No users</div>
      <div
        v-for="u in filteredUsers"
        :key="u.id"
        class="user-item"
        :class="{ active: selectedId === u.id }"
        @click="selectUser(u.id)"
      >
        <span class="user-avatar sm" :class="avatarClass(u)">{{ (u.nickname || u.name).charAt(0).toUpperCase() }}</span>
        <div class="user-info">
          <div class="user-main">
            <span class="user-name">{{ u.nickname || u.name }}</span>
            <span v-if="u.disabled" class="role-tag">未激活</span>
            <span v-else class="role-tag" :class="u.role">{{ u.role }}</span>
            <span v-if="u.id === currentUser?.userId" class="you-tag">you</span>
          </div>
          <div class="user-sub">{{ u.orgName }}</div>
        </div>
      </div>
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

.search-box {
  padding: 0 12px 8px;
  flex-shrink: 0;
}
.search-input {
  width: 100%;
  padding: 4px 8px;
  font-size: 12px;
  border: 1px solid var(--border);
  border-radius: 3px;
  background: var(--bg);
  color: var(--text);
  box-sizing: border-box;
}
.search-input:focus {
  outline: none;
  border-color: var(--accent);
}

.new-btn {
  margin: 0 12px 8px;
  flex-shrink: 0;
  font-size: 12px;
}

.user-list {
  flex: 1;
  overflow-y: auto;
}
.list-empty {
  padding: 16px 12px;
  font-size: 12px;
  color: var(--text-muted);
  text-align: center;
}

.user-item {
  padding: 8px 12px;
  cursor: pointer;
  border-bottom: 1px solid var(--border);
  transition: background 0.1s;
  display: flex;
  align-items: center;
  gap: 8px;
}
.user-avatar.sm {
  width: 22px; height: 22px; border-radius: 50%; flex-shrink: 0;
  display: flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 600; color: #fff;
  background: linear-gradient(145deg, #c9bcff, var(--dw-v));
}
.user-avatar.sm.amber { background: linear-gradient(145deg, #ffe0ac, var(--dw-y)); }
.user-avatar.sm.pink { background: linear-gradient(145deg, #ffd0e4, var(--dw-p)); }
.user-info { min-width: 0; flex: 1; }
.user-item:hover {
  background: var(--hover);
}
.user-item.active {
  background: var(--active);
}
.user-item.active .user-name {
  color: var(--text);
}

.user-main {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.user-name {
  font-size: 12px;
  font-weight: 500;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-sub {
  font-size: 10px;
  color: var(--text-muted);
  margin-top: 1px;
  padding-left: 2px;
}
.you-tag {
  font-size: 9px;
  color: var(--text-muted);
  font-style: italic;
}

/* 角色标签（与主区一致） */
.role-tag {
  display: inline-block;
  padding: 0 5px;
  border-radius: 3px;
  font-size: 9px;
  line-height: 1.5;
  font-weight: 500;
  flex-shrink: 0;
}
.role-tag.admin {
  background: rgba(255, 77, 157, .12);
  color: var(--dw-err);
}
.role-tag.org_admin {
  background: rgba(255, 176, 32, .14);
  color: var(--dw-warn);
}
.role-tag.user {
  background: var(--code-bg);
  color: var(--text-dim);
}

/* 移动端（≤900px）：抽屉内触屏行高加大 */
@media (max-width: 900px) {
  .user-item { padding: 9px 12px; }
  .user-name { font-size: 13px; }
  .user-sub { font-size: 11px; }
}
</style>
