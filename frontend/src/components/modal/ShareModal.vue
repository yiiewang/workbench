<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { activeTabPath } from '../../stores/indexStore'
import { showToast, copyToClipboard } from '../../lib/common'
import * as shareApi from '../../api/share'
import {
  shareModalVisible, shareResourceType,
  closeShareModal, notifySharesChanged,
} from '../../composables/useShare'
import ModalShell from '../ui/ModalShell.vue'
import Button from '../ui/Button.vue'
import IconButton from '../ui/IconButton.vue'
import Switch from '../ui/Switch.vue'
import Field from '../ui/Field.vue'
import Input from '../ui/Input.vue'
import DatePicker from '../ui/DatePicker.vue'

const maxAccessCount = ref(0)
const password = ref('')
const remark = ref('')
const dateRange = ref([])
const submitting = ref(false)
const effectiveAt = ref('')
const expiresAt = ref('')

// 桌面表单（原型 06 创建分享弹窗）：密码开关、密码可见性、生效/过期时间
const needPassword = ref(true)
const showPwd = ref(false)
const effectiveLocal = ref('')
const expiresLocal = ref('')

// 桌面 / 移动两套表单：≤900px 沿用原来的 Element Plus 表单，桌面按原型重排
const isWide = ref(false)
let wideMq: MediaQueryList | null = null
function onWideChange() { isWide.value = !!wideMq?.matches }
onMounted(() => {
  wideMq = window.matchMedia('(min-width: 901px)')
  onWideChange()
  wideMq.addEventListener('change', onWideChange)
})
onBeforeUnmount(() => wideMq?.removeEventListener('change', onWideChange))

watch(dateRange, (v) => {
  if (Array.isArray(v) && v.length === 2) {
    // value-format="X" → Unix 秒时间戳字符串，需先按秒换算成毫秒
    effectiveAt.value = new Date(Number(v[0]) * 1000).toISOString()
    expiresAt.value = new Date(Number(v[1]) * 1000).toISOString()
  } else {
    effectiveAt.value = ''
    expiresAt.value = ''
  }
})

// 每次打开重置表单
watch(shareModalVisible, (v) => {
  if (!v) return
  maxAccessCount.value = 0
  password.value = ''
  remark.value = ''
  dateRange.value = []
  submitting.value = false
  needPassword.value = true
  showPwd.value = false
  effectiveLocal.value = ''
  expiresLocal.value = ''
})

// 时间输入是文本（原型即普通输入框）：支持 `2026-12-04 23:59` 与 ISO 两种写法
function toIso(local: string): string {
  const s = local.trim()
  if (!s) return ''
  const t = new Date(s.includes('T') ? s : s.replace(' ', 'T'))
  return isNaN(t.getTime()) ? '' : t.toISOString()
}

function togglePassword(next = !needPassword.value) {
  needPassword.value = next
  if (!next) password.value = ''
}

async function submit() {
  if (submitting.value) return
  const pwd = needPassword.value ? password.value.trim() : ''
  if (isWide.value && needPassword.value && !pwd) {
    showToast('请输入访问密码，或关闭「需要密码访问」')
    return
  }
  submitting.value = true
  try {
    const data = await shareApi.createShare({
      resourcePath: activeTabPath.value,
      resourceType: shareResourceType.value,
      maxAccessCount: maxAccessCount.value,
      password: pwd,
      remark: remark.value,
      effectiveAt: isWide.value ? toIso(effectiveLocal.value) : effectiveAt.value,
      expiresAt: isWide.value ? toIso(expiresLocal.value) : expiresAt.value,
    })
    if (pwd) {
      try { localStorage.setItem('share_pwd_' + data.token, pwd) } catch (e) {}
    }
    // 用 window.location.origin 拼接分享链接，避免 dev 代理模式下后端返回 localhost
    const shareUrl = window.location.origin + '/s/' + data.token
    const clipText = formatShareText(shareUrl, pwd, remark.value)
    copyToClipboard(clipText)
    showToast('Share created, link copied')
    closeShareModal()
    notifySharesChanged()
  } catch (err: any) {
    showToast('Create failed: ' + (err.msg || err.message))
  } finally {
    submitting.value = false
  }
}

function formatShareText(url: string, pwd: string, rem: string) {
  let text = 'Link: ' + url
  if (pwd) text += '\nPassword: ' + pwd
  if (rem) text += '\nRemark: ' + rem
  return text
}
</script>

<template>
  <ModalShell v-if="shareModalVisible" :title="isWide ? undefined : '创建分享'" :width="isWide ? '470px' : '480px'" @close="closeShareModal">
    <template v-if="isWide" #header>
      <div class="sd-head">
        <div>
          <div class="t">创建分享</div>
          <div class="sub">创建后自动复制「链接 + 密码 + 备注」</div>
        </div>
        <span class="spacer"></span>
        <IconButton label="关闭" class="sd-close" @click="closeShareModal">×</IconButton>
      </div>
    </template>

    <!-- 桌面：按原型 06 的 dialog 重排（标签 + 输入框 + 密码开关） -->
    <template v-if="isWide">
      <div class="sd-fld">
        <label>Resource path</label>
        <div class="sd-ibox mono focus">{{ activeTabPath }}</div>
        <div class="hint">Type: {{ shareResourceType === 'dir' ? 'Folder' : 'File' }} · 在用户根目录内，服务端强制校验</div>
      </div>
      <div class="sd-row">
        <div class="sd-fld">
          <label>Max access（0 = 不限）</label>
          <div class="sd-ibox">
            <input v-model.number="maxAccessCount" class="sd-input" type="number" min="0" step="1">
            <span class="caret">次</span>
          </div>
        </div>
        <div class="sd-fld">
          <label>访问密码</label>
          <div class="sd-ibox mono" :class="{ disabled: !needPassword }">
            <input
              v-model="password"
              class="sd-input"
              :type="showPwd ? 'text' : 'password'"
              :disabled="!needPassword"
              :placeholder="needPassword ? '设置访问密码' : '不设置密码'"
            >
            <button class="caret" type="button" :disabled="!needPassword" @click="showPwd = !showPwd">
              {{ showPwd ? '隐藏' : '显示' }}
            </button>
          </div>
        </div>
      </div>
      <div class="sd-fld">
        <label>备注（随链接一起复制）</label>
        <div class="sd-ibox">
          <input v-model="remark" class="sd-input" maxlength="200" placeholder="例如：设计评审 · 给外部评审人">
        </div>
      </div>
      <div class="sd-row">
        <div class="sd-fld">
          <label>生效时间</label>
          <div class="sd-ibox">
            <input v-model="effectiveLocal" class="sd-input" placeholder="留空 = 立即生效">
          </div>
        </div>
        <div class="sd-fld">
          <label>过期时间</label>
          <div class="sd-ibox">
            <input v-model="expiresLocal" class="sd-input" placeholder="留空 = 永久有效">
          </div>
        </div>
      </div>
      <div class="sd-switch">
        <div class="meta">
          <div class="n">需要密码访问</div>
          <div class="s">密码明文仅保存在本机，用于复制；服务端存 bcrypt 哈希</div>
        </div>
        <Switch
          :model-value="needPassword"
          label="需要密码访问"
          @update:model-value="togglePassword"
        />
      </div>
    </template>

    <!-- 移动端（≤900px）：与桌面同走基础组件，表单控件统一由 components/ui 提供 -->
    <div v-else class="share-mobile-form">
      <Field
        label="Resource path"
        :hint="`Type: ${shareResourceType === 'dir' ? 'Folder' : 'File'}`"
      >
        <Input :model-value="activeTabPath" readonly />
      </Field>
      <div class="share-mobile-row">
        <Field label="Max access (0=unlimited)">
          <Input
            :model-value="maxAccessCount"
            type="number"
            min="0"
            step="1"
            @update:model-value="v => (maxAccessCount = Number(v) || 0)"
          />
        </Field>
        <Field label="Password (optional)">
          <Input v-model="password" placeholder="Leave empty for no password" />
        </Field>
      </div>
      <Field label="Remark (optional)">
        <Input v-model="remark" placeholder="Included when copying link" maxlength="200" />
      </Field>
      <Field label="Time range (optional)">
        <DatePicker
          v-model="dateRange"
          type="datetimerange"
          range-separator="to"
          start-placeholder="Effective"
          end-placeholder="Expires"
          format="YYYY-MM-DD HH:mm"
          value-format="X"
          style="width: 100%"
        />
      </Field>
    </div>

    <template #actions>
      <Button v-if="isWide" variant="ghost" @click="closeShareModal">取消</Button>
      <Button v-if="isWide" variant="primary" :loading="submitting" @click="submit">创建并复制</Button>
      <Button v-if="!isWide" variant="secondary" @click="closeShareModal">Cancel</Button>
      <Button v-if="!isWide" variant="primary" :loading="submitting" @click="submit">Create</Button>
    </template>
  </ModalShell>
</template>

<style scoped>
.share-mobile-form {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}
.share-mobile-row {
  display: flex;
  gap: var(--sp-3);
}
.share-mobile-row > * {
  flex: 1;
  min-width: 0;
}
</style>
