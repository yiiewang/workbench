<script setup lang="ts">
// 移动端分享访问视图（/m/s/:token(/:path)，公开）：
// 目录分享 → 目录/文件分组卡片下钻；文件分享 / 目录内文件 → FileViewer 预览。
// 密码流复用全局 SharePasswordModal；用户取消后在页内保留密码卡（可直接重试）。
// 卸载时复位 dataSource/dsMode。
import { ref, computed, watch, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getShareData } from '../../api/share'
import { showSharePasswordModal } from '../../composables/useShare'
import { API_CODE, formatSize, errMsg } from '../../lib/common'
import { dataSource } from '../../composables/useEditor'
import { dsMode, shareRootPath } from '../../stores/indexStore'
import FileViewer from '../../components/editor/FileViewer.vue'
import Button from '../../components/ui/Button.vue'
import IconButton from '../../components/ui/IconButton.vue'
import { fileTile } from './fileTile'

const route = useRoute()
const router = useRouter()

const token = computed(() => String(route.params.token || ''))
// path param = static_dir 绝对路径（与 dataSource/treeStore 同体系；分享根访问时为空）
const curPath = computed(() => {
  const p = String(route.params.path || '')
  return p ? '/' + p.replace(/^\/+/, '') : ''
})

// ---- 状态：list（目录列表）/ file（文件预览） ----
const viewMode = ref<'list' | 'file'>('list')
const dirs = ref<{ name: string }[]>([])
const files = ref<{ name: string; size?: number }[]>([])
const filePreview = ref({ path: '', name: '', ext: '' })
const loading = ref(true)
const loadError = ref('')
const shareTitle = ref('分享')
// 密码保护：取消弹窗后改为页内密码卡
const needPassword = ref(false)
const pwdInput = ref('')
const pwdError = ref('')
// 页内密码卡重试：错误密码回卡内提示，不再重复弹窗
let inlineAttempt = false
// 初始化 dataSource（FileViewer 经它取数据，自动带密码）
dataSource.mode = 'share'
dataSource.shareToken = token.value
dataSource.sharePassword = sessionStorage.getItem('workbench-share-pwd') || ''
dsMode.value = 'share'

async function load() {
  loading.value = true
  loadError.value = ''
  needPassword.value = false
  pwdError.value = ''
  dirs.value = []
  files.value = []
  // 密码重试循环（最多 5 次，同 PC useIndexApp）
  for (let attempt = 0; attempt < 5; attempt++) {
    try {
      const data: any = await getShareData(token.value, curPath.value || undefined, dataSource.sharePassword)
      // resourcePath = 分享资源根（文件分享 = 文件路径；目录分享 = 目录路径），dataSource 依赖它算子路径
      shareRootPath.value = data.resourcePath || ''
      if (data.isDir === false) {
        // 文件：进预览态（name/ext 由 FileViewer 内部从 dataSource 拿，这里只给 path）
        viewMode.value = 'file'
        filePreview.value = {
          path: data.resourcePath || '',
          name: data.fileName || '',
          ext: (data.ext || '').replace('.', '').toLowerCase(),
        }
        shareTitle.value = data.fileName || '分享'
      } else {
        viewMode.value = 'list'
        dirs.value = (data.dirs || []) as any[]
        files.value = (data.files || []) as any[]
        // 分享根显示资源名，子目录显示目录名
        shareTitle.value = curPath.value ? (curPath.value.split('/').pop() || '分享') : (data.resourcePath || '分享').split('/').pop() || '分享'
      }
      break
    } catch (e: any) {
      if (e?.code === API_CODE.PASSWORD_REQUIRED || e?.code === API_CODE.INVALID_SHARE_PWD) {
        if (inlineAttempt) {
          inlineAttempt = false
          needPassword.value = true
          pwdError.value = '密码错误，请重新输入'
          break
        }
        const pwd = await showSharePasswordModal(e.msg)
        if (!pwd) {
          // 取消：保留页内密码卡，不显示错误态
          needPassword.value = true
          break
        }
        dataSource.sharePassword = pwd
        try { sessionStorage.setItem('workbench-share-pwd', pwd) } catch { /* 忽略 */ }
        continue
      }
      loadError.value = errMsg(e, '加载失败')
      break
    }
  }
  loading.value = false
}

watch([token, curPath], load, { immediate: true })

// 页内密码卡提交（错误密码在卡内提示，不再重复弹窗）
async function submitPassword() {
  const pwd = pwdInput.value.trim()
  if (!pwd) return
  dataSource.sharePassword = pwd
  try { sessionStorage.setItem('workbench-share-pwd', pwd) } catch { /* 忽略 */ }
  pwdInput.value = ''
  inlineAttempt = true
  await load()
}

// 子项路径：curPath 为空（分享根）时以 shareRootPath 为基准拼接
function childPath(name: string): string {
  const base = curPath.value || shareRootPath.value
  return (base === '/' ? '' : base) + '/' + name
}

function openChild(name: string) {
  // 目录与文件统一 push：load 按 isDir 自动分列表/预览
  const p = childPath(name)
  router.push({ path: `/m/s/${token.value}${p}` })
}

// 返回：有上级则回上级路径，无则退出（浏览器返回/首页）
function goBack() {
  if (router.options.history.state?.back) {
    router.back()
  } else {
    router.push('/m')
  }
}

// 卸载：复位 dataSource/dsMode，避免污染移动端文件浏览（browser 模式）
onUnmounted(() => {
  dataSource.mode = 'browser'
  dataSource.shareToken = ''
  dataSource.sharePassword = ''
  dsMode.value = 'browser'
  shareRootPath.value = ''
})
</script>

<template>
<div class="m-page wide">
  <!-- 顶部：返回 + 标题 -->
  <header class="m-page-header">
    <IconButton label="返回" @click="goBack">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 18l-6-6 6-6"/></svg>
    </IconButton>
    <div class="m-page-title sm" :title="shareTitle">{{ shareTitle }}</div>
  </header>

  <!-- 只读提示 -->
  <div v-if="!needPassword" class="ms-notice">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="9"/><path d="M12 16v-4M12 8h.01"/></svg>
    只读分享 · 有效期内可查看
  </div>

  <!-- 加载/错误 -->
  <div v-if="loading" class="m-page-empty">加载中…</div>
  <div v-else-if="loadError" class="m-page-empty is-error">{{ loadError }}</div>

  <!-- 需要密码：页内密码卡（取消弹窗后的兜底入口） -->
  <div v-else-if="needPassword" class="ms-pwd">
    <div class="ms-pwd-label">需要密码</div>
    <div class="ms-pwd-row">
      <input
        v-model="pwdInput"
        type="password"
        placeholder="请输入访问密码"
        inputmode="text"
        @keyup.enter="submitPassword"
      />
      <Button variant="primary" :disabled="!pwdInput.trim()" @click="submitPassword">进入</Button>
    </div>
    <div v-if="pwdError" class="ms-pwd-err">{{ pwdError }}</div>
    <div v-else class="ms-pwd-tip">该分享已开启密码保护，向分享者索取密码</div>
  </div>

  <!-- 文件预览（FileViewer 内部走 dataSource share 模式，含密码重试/媒体回退/下载） -->
  <div v-else-if="viewMode === 'file'" class="ms-viewer">
    <FileViewer
      :path="filePreview.path"
      :name="filePreview.name"
      :ext="filePreview.ext"
      :size="0"
    />
  </div>

  <!-- 目录列表：目录 / 文件分组 -->
  <div v-else class="ms-body">
    <div v-if="!dirs.length && !files.length" class="m-page-empty">空目录</div>
    <template v-else>
      <div v-if="dirs.length" class="m-card-list">
        <div class="m-dir-head">目录 · {{ dirs.length }}</div>
        <div v-for="d in dirs" :key="d.name" class="m-row" @click="openChild(d.name)">
          <span class="m-tile p"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg></span>
          <div class="m-row-meta"><div class="m-row-nm">{{ d.name }}</div></div>
          <svg class="m-row-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
        </div>
      </div>
      <div v-if="files.length" class="m-card-list">
        <div class="m-dir-head">文件 · {{ files.length }}</div>
        <div v-for="f in files" :key="f.name" class="m-row" @click="openChild(f.name)">
          <span class="m-tile" :class="fileTile(f.name).tone">{{ fileTile(f.name).text }}</span>
          <div class="m-row-meta">
            <div class="m-row-nm">{{ f.name }}</div>
            <div class="m-row-sub">{{ f.size ? formatSize(f.size) : '—' }}</div>
          </div>
          <svg class="m-row-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 18l6-6-6-6"/></svg>
        </div>
      </div>
    </template>
  </div>
</div>
</template>
<style scoped>
/* 宽内容页（预览类）超出公共 640px 限宽 */
.m-page.wide { max-width: 768px; }

.ms-notice {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  margin: var(--sp-1) var(--sp-4) 0;
  padding: var(--sp-2) var(--sp-3);
  border-radius: var(--r-xl);
  background: color-mix(in srgb, var(--c-ok) 7%, transparent);
  border: 1px solid color-mix(in srgb, var(--c-ok) 22%, transparent);
  font-size: var(--fs-code);
  color: var(--c-ok);
  flex-shrink: 0;
}
.ms-notice svg { width: 14px; height: 14px; flex-shrink: 0; }

.ms-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: var(--sp-2) var(--sp-4) var(--sp-5);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  -webkit-overflow-scrolling: touch;
}

/* 页内密码卡 */
.ms-pwd {
  margin: var(--sp-3) var(--sp-4);
  padding: var(--sp-4);
  border-radius: var(--r-xl);
  background: var(--skin-glass);
  border: 1px solid var(--c-border);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.ms-pwd-label { font-size: var(--fs-code); color: var(--c-text-mute); }
.ms-pwd-row { display: flex; align-items: center; gap: var(--sp-2); }
.ms-pwd-row input {
  flex: 1;
  min-width: 0;
  height: 38px;
  padding: 0 var(--sp-3);
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--skin-glass);
  color: var(--c-text-dim);
  font-size: var(--fs-2);
  outline: none;
}
.ms-pwd-row input:focus { border-color: color-mix(in srgb, var(--c-accent) 55%, transparent); }
.ms-pwd-row :deep(.ui-btn) { flex-shrink: 0; height: 38px; }
.m-page-header :deep(.ui-icon-btn) { color: var(--c-accent); background: var(--skin-glass); }
.ms-pwd-tip { font-size: var(--fs-code); color: var(--c-text-mute); }
.ms-pwd-err { font-size: var(--fs-code); color: var(--c-err); }

/* 文件预览容器（FileViewer 内部滚动） */
.ms-viewer {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}
</style>
