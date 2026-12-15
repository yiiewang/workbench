<script setup lang="ts">
// 抄送选人（Outlook 式内联 token + 输入即下拉）：
// 已选显示为 token；输入姓名/昵称/邮箱即时过滤下拉，回车/点击选中；
// 输入合法邮箱且目录里没有 → 底部「添加联系人」（落库为未激活账户，仅抄送）。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { createUserContact, getUserDirectory, type UserOption } from '../../api/aiJobs'
import { errMsg, showToast } from '../../lib/common'

const props = withDefaults(defineProps<{
  modelValue: number[]
  max?: number
  placeholder?: string
}>(), {
  max: 10,
  placeholder: '输入姓名 / 昵称 / 邮箱，回车添加',
})

const emit = defineEmits<{ 'update:modelValue': [ids: number[]] }>()

const users = ref<UserOption[]>([])
const query = ref('')
const open = ref(false)
const activeIdx = ref(0)
const adding = ref(false)
const inputEl = ref<HTMLInputElement | null>(null)
const rootEl = ref<HTMLElement | null>(null)

onMounted(async () => {
  document.addEventListener('mousedown', onDocDown)
  try {
    const data = await getUserDirectory()
    users.value = data?.users || []
  } catch {
    users.value = []
  }
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocDown))

function onDocDown(e: MouseEvent) {
  if (!rootEl.value?.contains(e.target as Node)) open.value = false
}

const maxed = computed(() => props.modelValue.length >= props.max)
const keyword = computed(() => query.value.trim().toLowerCase())

/** 已选展示：目录里找不到时用占位（成员被移出组织后 token 不丢） */
const selected = computed(() => props.modelValue.map((id) => {
  const u = users.value.find(x => x.id === id)
  return u || { id, name: `用户 #${id}`, hasEmail: true } as UserOption
}))

const filtered = computed(() => users.value.filter((u) => {
  if (!keyword.value) return true
  return [u.name, u.nickname || '', u.email || ''].some(s => s.toLowerCase().includes(keyword.value))
}))

/** 成员在前、未激活在后（未激活单独分组） */
const rows = computed(() => [
  ...filtered.value.filter(u => !u.disabled),
  ...filtered.value.filter(u => u.disabled),
])

/** 输入合法邮箱且目录里没有 → 可添加外部联系人（支持 邮箱(昵称)） */
const addCandidate = computed(() => {
  const raw = query.value.trim()
  if (!raw.includes('@')) return null
  const m = raw.match(/^(.*?)[（(]\s*([^（()）]*?)\s*[)）]$/)
  const email = (m ? m[1] : raw).trim()
  const nickname = m ? m[2].trim() : ''
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) return null
  if (users.value.some(u => (u.email || '').toLowerCase() === email.toLowerCase())) return null
  return { email, nickname }
})

const optionCount = computed(() => rows.value.length + (addCandidate.value ? 1 : 0))

watch(optionCount, () => { if (activeIdx.value >= optionCount.value) activeIdx.value = Math.max(0, optionCount.value - 1) })

function focusInput() {
  open.value = true
  inputEl.value?.focus()
}

function setValue(ids: number[]) {
  emit('update:modelValue', ids)
}

function add(id: number) {
  if (props.modelValue.includes(id)) return
  if (maxed.value) {
    showToast(`最多抄送 ${props.max} 人`)
    return
  }
  setValue([...props.modelValue, id])
  query.value = ''
  activeIdx.value = 0
  nextTick(() => inputEl.value?.focus())
}

function remove(id: number) {
  setValue(props.modelValue.filter(x => x !== id))
}

async function addContact() {
  const c = addCandidate.value
  if (!c || adding.value) return
  adding.value = true
  try {
    const opt = await createUserContact(c.email, c.nickname)
    const i = users.value.findIndex(u => u.id === opt.id)
    if (i >= 0) users.value.splice(i, 1, opt)
    else users.value.push(opt)
    if (!props.modelValue.includes(opt.id) && !maxed.value) setValue([...props.modelValue, opt.id])
    query.value = ''
    activeIdx.value = 0
  } catch (err: any) {
    showToast('添加失败：' + errMsg(err))
  } finally {
    adding.value = false
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Backspace' && !query.value && props.modelValue.length) {
    remove(props.modelValue[props.modelValue.length - 1])
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    open.value = true
    if (optionCount.value) activeIdx.value = Math.min(activeIdx.value + 1, optionCount.value - 1)
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    activeIdx.value = Math.max(activeIdx.value - 1, 0)
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    if (!open.value) { open.value = true; return }
    const row = rows.value[activeIdx.value]
    if (row) { add(row.id); return }
    if (addCandidate.value && activeIdx.value >= rows.value.length) addContact()
    return
  }
  if (e.key === 'Escape') open.value = false
}
</script>

<template>
  <div ref="rootEl" class="cc-token-input" :class="{ open, maxed }" @click="focusInput">
    <span v-for="u in selected" :key="u.id" class="cc-token">
      {{ u.nickname || u.name }}<em v-if="u.disabled">未激活</em>
      <button type="button" title="移除" @click.stop="remove(u.id)">×</button>
    </span>
    <input
      ref="inputEl"
      v-model="query"
      class="cc-input"
      type="text"
      :disabled="maxed"
      :placeholder="maxed ? `已达上限 ${max} 人` : placeholder"
      @focus="open = true"
      @keydown="onKeydown"
    />

    <div v-if="open && !maxed" class="cc-drop">
      <template v-for="(u, i) in rows" :key="u.id">
        <div v-if="u.disabled && (i === 0 || !rows[i - 1].disabled)" class="cc-sep">未激活 · 仅抄送（管理员可启用）</div>
        <div
          class="cc-opt"
          :class="{ hover: i === activeIdx, on: modelValue.includes(u.id), off: !u.hasEmail }"
          @mousedown.prevent="u.hasEmail && add(u.id)"
        >
          <span class="cc-opt-name">{{ u.nickname || u.name }}</span>
          <span class="cc-opt-mail" :class="{ miss: !u.hasEmail }">{{ u.email || (u.hasEmail ? '—' : '未配置邮箱') }}</span>
          <em v-if="u.disabled" class="cc-opt-badge">未激活</em>
          <span v-else-if="modelValue.includes(u.id)" class="cc-opt-check">✓</span>
        </div>
      </template>

      <div v-if="addCandidate" class="cc-opt cc-opt-add" :class="{ hover: activeIdx === rows.length }"
        @mousedown.prevent="addContact">
        ＋ 添加联系人 {{ addCandidate.email }}{{ addCandidate.nickname ? `（${addCandidate.nickname}）` : '' }}
        <em>未激活 · 仅抄送</em>
      </div>
      <div v-else-if="!rows.length" class="cc-empty">没有匹配的成员，继续输入完整邮箱可直接添加</div>
    </div>
  </div>
</template>

<style scoped>
.cc-token-input {
  position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-1);
  min-height: 32px; padding: var(--sp-1) var(--sp-2); cursor: text;
  border: 1px solid var(--c-border); border-radius: var(--r-md);
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
  transition: border-color var(--dur-fast), box-shadow var(--dur-fast);
}
.cc-token-input.open {
  border-color: var(--c-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--c-accent) 14%, transparent);
}
.cc-token-input.maxed { cursor: default; }

.cc-token {
  display: inline-flex; align-items: center; gap: var(--sp-1); height: 22px; padding: 0 var(--sp-1) 0 var(--sp-2);
  border-radius: var(--r-sm); border: 1px solid color-mix(in srgb, var(--c-accent) 35%, transparent);
  background: var(--c-accent-bg); color: var(--c-accent-text); font-size: var(--fs-code);
  white-space: nowrap;
}
.cc-token em {
  font-style: normal; font-size: var(--fs-code); padding: 0 var(--sp-1); border-radius: var(--r-sm);
  background: var(--c-err-bg); color: var(--c-err);
}
.cc-token button {
  width: 15px; height: 15px; line-height: 15px; padding: 0; border: none; border-radius: 50%;
  background: transparent; color: inherit; cursor: pointer; opacity: .65; font-size: var(--fs-2);
}
.cc-token button:hover { opacity: 1; background: color-mix(in srgb, var(--c-accent) 18%, transparent); }

.cc-input {
  flex: 1; min-width: 120px; height: 22px; border: none; outline: none; background: transparent;
  color: var(--c-text); font-size: var(--fs-2); font-family: inherit; padding: 0;
}
.cc-input::placeholder { color: var(--c-text-mute); }

.cc-drop {
  position: absolute; left: 0; right: 0; top: calc(100% + 4px); z-index: var(--z-local-30);
  max-height: 264px; overflow-y: auto;
  border: 1px solid var(--c-border); border-radius: var(--r-lg);
  background: var(--c-bg-raised); box-shadow: var(--sh-popover);
  padding: var(--sp-1);
}
.cc-opt {
  display: flex; align-items: center; gap: var(--sp-2); padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-sm); font-size: var(--fs-2); color: var(--c-text); cursor: pointer;
}
.cc-opt.hover { background: color-mix(in srgb, var(--c-text) 6%, transparent); }
.cc-opt.on { color: var(--c-accent-text); }
.cc-opt.off { cursor: not-allowed; opacity: .5; }
.cc-opt-name { flex: none; max-width: 42%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cc-opt-mail {
  flex: 1; min-width: 0; text-align: right; font-size: var(--fs-code); color: var(--c-text-mute);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.cc-opt-mail.miss { color: var(--c-err); opacity: .8; }
.cc-opt-badge {
  flex: none; font-style: normal; font-size: var(--fs-code); padding: var(--sp-1) var(--sp-1); border-radius: var(--r-sm);
  background: var(--c-err-bg); color: var(--c-err);
}
.cc-opt-check { flex: none; font-size: var(--fs-code); color: var(--c-accent-text); }
.cc-sep {
  padding: var(--sp-2) var(--sp-2) var(--sp-1); font-size: var(--fs-code); letter-spacing: .06em; color: var(--c-text-mute);
}
.cc-opt-add {
  color: var(--c-accent-text);
  border-top: 1px dashed var(--c-border);
  border-radius: 0 0 var(--r-sm) var(--r-sm);
}
.cc-opt-add em { margin-left: auto; font-style: normal; font-size: var(--fs-code); color: var(--c-text-mute); }
.cc-empty { padding: var(--sp-3) var(--sp-2); text-align: center; font-size: var(--fs-code); color: var(--c-text-mute); }
</style>
