<script setup lang="ts">
// 输入卡片：textarea 融入卡片；底部工具栏（引用入口 + 快捷键提示 / 模型 / 发送）。
// 待引用文件 chips 由父级维护（@ 选择后注入），本组件只负责展示与移除。
const props = defineProps<{
  modelValue: string
  pendingFiles: string[]
  streaming: boolean
  model?: string
  settingsOpen?: boolean
}>()
const emit = defineEmits<{
  'update:modelValue': [value: string]
  keydown: [e: KeyboardEvent]
  removeFile: [path: string]
  pickFile: []
  send: []
  stop: []
  openSettings: []
}>()

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
}
</script>

<template>
  <div class="ai-input">
    <!-- 待引用文件 chips（@ 选择后出现，可移除，发送时注入） -->
    <div v-if="props.pendingFiles.length" class="ai-ctx-list">
      <span v-for="p in props.pendingFiles" :key="p" class="ai-ctx-chip" :title="p">
        <svg class="ai-ctx-icon" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2">
          <path d="M3 1h6l5 5v9H3V1z"/><path d="M9 1v5h5"/>
        </svg>
        <span class="ai-ctx-name">{{ p.split('/').pop() || p }}</span>
        <button class="ai-ctx-remove" title="移除引用" @click="emit('removeFile', p)">&times;</button>
      </span>
    </div>
    <textarea
      :value="props.modelValue"
      rows="2"
      placeholder="发送消息，输入 @ 引用文件"
      @input="onInput"
      @keydown="emit('keydown', $event)"
    ></textarea>
    <div class="ai-input-toolbar">
      <div class="ai-toolbar-left">
        <button class="ai-chip" title="引用文件（也可直接输入 @）" @click="emit('pickFile')">
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2">
            <path d="M3 1h6l5 5v9H3V1z"/><path d="M9 1v5h5"/>
          </svg>
          @ 引用文件
        </button>
        <span class="ai-input-hint">Enter 发送 · Shift+Enter 换行</span>
      </div>
      <div class="ai-toolbar-right">
        <button v-if="props.model" class="ai-model-pill" :class="{ active: props.settingsOpen }"
          title="模型设置" @click="emit('openSettings')">{{ props.model }}</button>
        <button v-if="props.streaming" class="ai-send stop" title="停止生成" @click="emit('stop')">
          <svg viewBox="0 0 24 24" fill="currentColor"><rect x="7" y="7" width="10" height="10" rx="2"/></svg>
        </button>
        <button v-else class="ai-send" :disabled="!props.modelValue.trim()" title="发送" @click="emit('send')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 19V5M5 12l7-7 7 7"/>
          </svg>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 卡片容器 .ai-input 的布局样式留在 AiChat.vue（根元素共享作用域） */
.ai-input:focus-within { border-color: color-mix(in srgb, var(--c-accent) 45%, transparent); }
.ai-input textarea {
  display: block;
  width: 100%;
  resize: none;
  border: none;
  padding: 0;
  font-size: var(--fs-3);
  font-family: inherit;
  line-height: 1.55;
  background: transparent;
  color: var(--c-text);
  outline: none;
}
.ai-input textarea::placeholder { color: var(--c-text-mute); }

/* 底部工具行：左（引用开关 + 提示）/ 右（模型 + 发送） */
.ai-input-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  margin-top: var(--sp-1);
}
.ai-toolbar-left {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  min-width: 0;
}
.ai-toolbar-right {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  flex-shrink: 0;
}

/* 模型 pill（原型 .pill）：点击展开模型设置 */
.ai-model-pill {
  font-size: var(--fs-code);
  color: var(--c-text-dim);
  background: var(--skin-code-bg);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  padding: var(--sp-1) var(--sp-2);
  white-space: nowrap;
  cursor: pointer;
  transition: color .15s, border-color .15s;
}
.ai-model-pill:hover, .ai-model-pill.active { color: var(--c-accent); border-color: var(--c-accent); }

/* 待引用文件 chips（@ 选择后显示在输入框上方） */
.ai-ctx-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
  margin-bottom: var(--sp-2);
}
.ai-ctx-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  max-width: 100%;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--skin-code-bg);
  color: var(--c-text);
  font-size: var(--fs-1);
  padding: var(--sp-1) var(--sp-1) var(--sp-1) var(--sp-2);
}
.ai-ctx-icon { width: 11px; height: 11px; flex-shrink: 0; color: var(--c-text-dim); }
.ai-ctx-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 140px;
}
.ai-ctx-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  flex-shrink: 0;
  border: none;
  border-radius: 50%;
  background: none;
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  line-height: 1;
  cursor: pointer;
}
.ai-ctx-remove:hover { background: var(--c-err-bg); color: var(--c-err); }

/* 工具行提示 */
.ai-input-hint {
  font-size: var(--fs-1);
  color: var(--c-text-mute);
  user-select: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 工具栏功能按钮：图标 + 文字的轻量 chip */
.ai-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-1);
  flex-shrink: 0;
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: transparent;
  color: var(--c-text-dim);
  font-size: var(--fs-1);
  padding: var(--sp-1) var(--sp-2);
  cursor: pointer;
  transition: color .15s, border-color .15s;
  white-space: nowrap;
}
.ai-chip svg { width: 12px; height: 12px; flex-shrink: 0; }
.ai-chip:hover { color: var(--c-accent); border-color: var(--c-accent); }

/* 发送按钮：圆角方形（原型 32px / border-radius: 9px / 渐变背景） */
.ai-send {
  border: none;
  border-radius: var(--r-lg);
  background: var(--skin-ai-grad);
  color: var(--c-text-on-accent);
  cursor: pointer;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: opacity .15s;
  box-shadow: 0 4px 12px color-mix(in srgb, var(--c-accent) 30%, transparent);
}
.ai-send svg { width: 14px; height: 14px; }
.ai-send:disabled { opacity: .35; cursor: default; box-shadow: none; }
.ai-send.stop { background: var(--c-text-dim); box-shadow: none; }
</style>
