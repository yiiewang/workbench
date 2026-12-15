<script setup lang="ts">
// 任务级冲突对比卡（乐观锁 409）：本地修改 vs 服务端版本并排展示，
// 差异字段逐项选择保留哪边，一次弹窗解决——替代旧版三层冲突弹窗链。
import { reactive, computed } from 'vue'
import ModalShell from '../ui/ModalShell.vue'

const props = defineProps<{
  /** useTodoApp 的 conflictCard：{ localTask, serverTask, changedFields, serverRevision } */
  card: {
    localTask: any
    serverTask: any
    changedFields: string[]
    serverRevision: number
  }
}>()

const emit = defineEmits<{
  resolve: [choice: Record<string, 'local' | 'server'>]
  discard: []
}>()

const FIELD_LABELS: Record<string, string> = {
  title: '标题', content: '内容', status: '状态', priority: '优先级',
  progress: '进度', due: '截止', scheduled: '计划', assignee: '负责人',
  postponedCount: '延期次数', confirmedDate: '确认日期', files: '关联文件',
  autoPostponed: '自动延期', sortOrder: '排序',
}
const STATUS_LABELS: Record<string, string> = { todo: '待办', progress: '进行中', done: '已完成' }

const choice = reactive<Record<string, 'local' | 'server'>>(
  Object.fromEntries(props.card.changedFields.map(f => [f, 'local']))
)

const fields = computed(() => {
  const fs = [...props.card.changedFields]
  if (!fs.includes('title')) fs.unshift('title')
  return fs
})

function fmt(f: string, v: any): string {
  if (f === 'status') return STATUS_LABELS[v] || v || '—'
  if (f === 'files') return (v || []).length ? (v as string[]).map(x => x.split('/').pop()).join('、') : '—'
  if (v === '' || v == null) return '—'
  return String(v)
}

function isDiff(f: string): boolean {
  return props.card.changedFields.includes(f)
}

function submit() {
  emit('resolve', { ...choice })
}
</script>

<template>
  <ModalShell title="任务冲突" width="520px" @close="emit('discard')">
    <div class="tcc-hint">
      该任务在其他设备上被修改过。请逐字段选择要保留的版本：
    </div>

    <div class="tcc-table">
      <div class="tcc-row tcc-head">
        <span class="tcc-field">字段</span>
        <span class="tcc-col">我的修改</span>
        <span class="tcc-col">服务器版本</span>
        <span class="tcc-op">保留</span>
      </div>
      <div v-for="f in fields" :key="f" class="tcc-row" :class="{ diff: isDiff(f) }">
        <span class="tcc-field">{{ FIELD_LABELS[f] || f }}</span>
        <span class="tcc-col" :class="{ sel: isDiff(f) && choice[f] === 'local' }">{{ fmt(f, card.localTask[f]) }}</span>
        <span class="tcc-col" :class="{ sel: isDiff(f) && choice[f] === 'server' }">{{ fmt(f, card.serverTask[f]) }}</span>
        <span class="tcc-op">
          <template v-if="isDiff(f)">
            <label class="tcc-radio"><input type="radio" :name="f" value="local" v-model="choice[f]">我的</label>
            <label class="tcc-radio"><input type="radio" :name="f" value="server" v-model="choice[f]">服务器</label>
          </template>
          <span v-else class="tcc-same">一致</span>
        </span>
      </div>
    </div>

    <template #actions>
      <button class="tcc-btn" @click="emit('discard')">全部采用服务器</button>
      <button class="tcc-btn tcc-primary" @click="submit">按选择合并</button>
    </template>
  </ModalShell>
</template>

<style scoped>
.tcc-hint {
  font-size: var(--fs-3);
  color: var(--c-text-dim);
  line-height: 1.6;
  margin-bottom: var(--sp-3);
}
.tcc-table {
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  overflow: hidden;
}
.tcc-row {
  display: grid;
  grid-template-columns: 90px 1fr 1fr 130px;
  align-items: center;
  font-size: var(--fs-3);
  border-bottom: 1px solid var(--c-border);
  min-height: 40px;
}
.tcc-row:last-child { border-bottom: none; }
.tcc-head {
  background: var(--c-bg-panel);
  font-size: var(--fs-1);
  font-weight: var(--fw-semibold);
  color: var(--c-text-dim);
  min-height: 32px;
}
/* 差异行：半透明琥珀叠色，明暗主题都不必另配一份 */
.tcc-row.diff { background: color-mix(in srgb, var(--c-warn) 12%, transparent); }
.tcc-field { padding: 0 var(--sp-2); color: var(--c-text-dim); }
.tcc-col {
  padding: var(--sp-2) var(--sp-2);
  color: var(--c-text);
  word-break: break-word;
  max-height: 120px;
  overflow-y: auto;
}
.tcc-col.sel {
  outline: 2px solid var(--c-accent);
  outline-offset: -2px;
  border-radius: var(--r-sm);
  font-weight: var(--fw-medium);
}
.tcc-op {
  display: flex;
  gap: var(--sp-2);
  padding: 0 var(--sp-2);
}
.tcc-radio {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  font-size: var(--fs-2);
  cursor: pointer;
  color: var(--c-text-dim);
}
.tcc-radio input { accent-color: var(--c-accent); }
.tcc-same { font-size: var(--fs-2); color: var(--c-text-mute); }
.tcc-btn {
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  background: var(--c-bg-screen);
  color: var(--c-text);
  font-size: var(--fs-3);
  padding: var(--sp-2) var(--sp-4);
  cursor: pointer;
}
.tcc-btn.tcc-primary {
  background: var(--c-accent);
  border-color: var(--c-accent);
  color: var(--c-text-on-accent);
}
</style>
