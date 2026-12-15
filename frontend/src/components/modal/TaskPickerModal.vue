<script setup lang="ts">
// 任务选择器弹窗：列出未完成任务供多选，把指定文件挂到所选任务（反向建立关联）。
import { ref, onMounted } from 'vue'
import ModalShell from '../ui/ModalShell.vue'
import Button from '../ui/Button.vue'
import { getOpenTasks, type Task } from '../../api/tasks'

const props = defineProps<{
  /** 要挂载的文件路径 */
  filePath: string
  /** 已关联该文件的任务 id（列表中禁选，避免重复挂载） */
  linkedIds?: string[]
}>()

const emit = defineEmits<{ close: []; confirm: [taskIds: string[]] }>()

const tasks = ref<Task[]>([])
const loading = ref(true)
const checked = ref<Set<string>>(new Set())

onMounted(async () => {
  try {
    const data = await getOpenTasks()
    tasks.value = (data?.tasks || []) as Task[]
  } catch {
    tasks.value = []
  } finally {
    loading.value = false
  }
})

function isLinked(t: Task): boolean {
  return (props.linkedIds || []).includes(String(t.id)) || (t.files || []).includes(props.filePath)
}

function toggle(t: Task) {
  const id = String(t.id)
  if (checked.value.has(id)) checked.value.delete(id)
  else checked.value.add(id)
}

function confirm() {
  if (!checked.value.size) return
  emit('confirm', [...checked.value])
}

const statusLabel: Record<string, string> = { todo: '待办', progress: '进行中' }
</script>

<template>
  <ModalShell title="挂到任务" width="420px" @close="emit('close')">
    <div class="tp-hint">
      勾选任务后，当前文件 <code>{{ filePath }}</code> 将加入其关联文件列表。
    </div>
    <div class="tp-list">
      <div v-if="loading" class="tp-empty">加载中…</div>
      <div v-else-if="!tasks.length" class="tp-empty">暂无未完成任务</div>
      <label
        v-for="t in tasks"
        :key="t.id"
        class="tp-item"
        :class="{ checked: checked.has(String(t.id)), linked: isLinked(t), disabled: isLinked(t) }"
        @click="!isLinked(t) && toggle(t)"
      >
        <input
          type="checkbox"
          :checked="checked.has(String(t.id)) || isLinked(t)"
          :disabled="isLinked(t)"
          @click.stop="!isLinked(t) && toggle(t)"
        >
        <div class="tp-main">
          <div class="tp-title">{{ t.title }}</div>
          <div class="tp-meta">
            <span class="tp-status" :class="t.status">{{ statusLabel[t.status] || t.status }}</span>
            <span v-if="t.due">截止 {{ t.due }}</span>
          </div>
        </div>
        <span v-if="isLinked(t)" class="tp-linked-tag">已关联</span>
      </label>
    </div>
    <template #actions>
      <Button variant="secondary" @click="emit('close')">取消</Button>
      <Button variant="primary" :disabled="!checked.size" @click="confirm">
        挂载 {{ checked.size || '' }}{{ checked.size ? ' 个任务' : '' }}
      </Button>
    </template>
  </ModalShell>
</template>

<style scoped>
.tp-hint { font-size: var(--fs-2); color: var(--c-text-dim); margin-bottom: var(--sp-2); line-height: 1.6; }
.tp-hint code {
  font-family: var(--font-mono);
  background: var(--skin-code-bg);
  border-radius: var(--r-sm);
  padding: 0 var(--sp-1);
  word-break: break-all;
}
.tp-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  max-height: 320px;
  overflow-y: auto;
}
.tp-empty { padding: var(--sp-5); text-align: center; font-size: var(--fs-2); color: var(--c-text-mute); }
.tp-item {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  padding: var(--sp-2) var(--sp-2);
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  cursor: pointer;
}
.tp-item:hover { border-color: var(--c-text-dim); }
.tp-item.checked { border-color: var(--c-accent); background: var(--c-bg-active); }
.tp-item.disabled { cursor: default; opacity: .6; }
.tp-item input { margin-top: var(--sp-1); accent-color: var(--c-accent); }
.tp-main { flex: 1; min-width: 0; }
.tp-title {
  font-size: var(--fs-3);
  color: var(--c-text);
  line-height: 1.5;
  word-break: break-word;
}
.tp-meta { display: flex; align-items: center; gap: var(--sp-2); margin-top: var(--sp-1); font-size: var(--fs-1); color: var(--c-text-dim); }
.tp-status { padding: 0 var(--sp-1); border-radius: var(--r-sm); background: var(--skin-code-bg); }
.tp-status.progress { color: var(--c-warn); background: var(--c-warn-bg); }
.tp-linked-tag {
  flex-shrink: 0;
  font-size: var(--fs-code);
  color: var(--c-text-dim);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  padding: var(--sp-1) var(--sp-2);
}
</style>
