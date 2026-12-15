<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { setAuth, checkAuth, loggedIn } from '../stores/auth'
import { resetIdentityScopedState } from '../stores/identityReset'
import * as authApi from '../api/auth'
import pkg from '../../package.json'
import Spinner from '../components/ui/Spinner.vue'

const appVersion = pkg.version

const router = useRouter()
const route = useRoute()
const account = ref('')
const password = ref('')
const showPwd = ref(false)
const error = ref('')
const loading = ref(false)

onMounted(() => {
  if (loggedIn.value) {
    router.replace((route.query.redirect as string) || '/')
  }
})

async function doLogin() {
  error.value = ''
  if (!account.value.trim()) { error.value = '请填写邮箱 / 手机号 / 用户名'; return }
  if (!password.value.trim()) { error.value = '请填写密码'; return }
  loading.value = true
  try {
    const data = await authApi.login(account.value.trim(), password.value)
    setAuth(data.token, {
      userId: data.user.userId,
      orgId: data.user.orgId,
      userName: data.user.userName,
      orgName: data.user.orgName,
      role: data.user.role || 'user',
    })
    // 登录成功 = 身份切换：清上一身份的树缓存/tab/todo，防止残留（SPA 内登出后换账号、token 过期重登均走此路径）
    resetIdentityScopedState()
    // 登录后立即拉取完整组织上下文（orgs / features / 默认组织），供组织切换器与动态菜单使用
    await checkAuth()
    const redirect = (route.query.redirect as string) || '/'
    router.replace(redirect)
  } catch (err: any) {
    error.value = err.msg || err.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-app">
      <div class="login-bg"><i></i><i></i><i></i></div>
      <div class="login-orb"></div>

      <div class="login-grid">
        <!-- 左侧：品牌 + 能力说明（移动端隐藏） -->
        <div class="login-left">
          <div class="brand">
            <div class="brand-mark">W</div>
            <div>
              <div class="brand-name">Workbench</div>
              <div class="brand-sub">AI Workspace</div>
            </div>
          </div>

          <div class="login-copy">
            <span class="eyebrow"><span class="dot"></span>AI 工作台 · 组织协同</span>
            <h2>让 AI 读你的代码，<br>把<span>重复劳动</span>交出去</h2>
            <p>文件浏览、Todo 看板、定时任务与 AI 对话收敛在同一个工作台。引用文件、追问实现、让 AI 到点自动执行并把结果邮件送达。</p>
            <div class="login-points">
              <div class="login-point">
                <span class="pt">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3v5h5"/><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h9l5 5v11a2 2 0 0 1-2 2z"/></svg>
                </span>
                <span>在文件上下文里对话，@ 引用即刻生效</span>
              </div>
              <div class="login-point">
                <span class="pt">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
                </span>
                <span>定时任务按 cron 自动跑，结果邮件送达</span>
              </div>
              <div class="login-point">
                <span class="pt">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/></svg>
                </span>
                <span>多组织隔离，成员与权限集中管理</span>
              </div>
            </div>
          </div>

          <div class="login-foot">
            <span>© {{ new Date().getFullYear() }} Workbench</span>
            <span>·</span>
            <span>v{{ appVersion }}</span>
            <span>·</span>
            <span>私有部署</span>
          </div>
        </div>

        <!-- 右侧：玻璃登录卡片 -->
        <div class="login-right">
          <div class="login-card">
            <h3>欢迎回来</h3>
            <p class="sub">登录 Workbench 继续你的工作</p>

            <form @submit.prevent="doLogin">
              <div class="field">
                <label for="account">邮箱 / 手机号 / 用户名</label>
                <div class="input" :class="{ focus: true }">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
                  <input
                    v-model="account"
                    id="account"
                    type="text"
                    autocomplete="username"
                    placeholder="邮箱、手机号或用户名"
                    autofocus
                  />
                </div>
              </div>

              <div class="field">
                <label for="password">Password</label>
                <div class="input">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="10" width="16" height="10" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/></svg>
                  <input
                    v-model="password"
                    id="password"
                    :type="showPwd ? 'text' : 'password'"
                    autocomplete="current-password"
                    placeholder="输入密码"
                  />
                  <button
                    type="button"
                    class="pwd-toggle"
                    :title="showPwd ? '隐藏密码' : '显示密码'"
                    @click="showPwd = !showPwd"
                  >
                    <svg v-if="showPwd" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M17.9 17.9A10.5 10.5 0 0 1 12 20c-7 0-11-8-11-8a19.4 19.4 0 0 1 4.2-5.1"/><path d="M9.9 4.2A10.6 10.6 0 0 1 12 4c7 0 11 8 11 8a19.6 19.6 0 0 1-2.4 3.3"/><path d="M1 1l22 22"/></svg>
                    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z"/><circle cx="12" cy="12" r="2.5"/></svg>
                  </button>
                </div>
              </div>

              <div class="login-row">
                <span class="check"><i>✓</i>记住此设备</span>
                <a href="mailto:contact@example.com">忘记密码？</a>
              </div>

              <transition name="fade">
                <p v-if="error" class="error">
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5">
                    <circle cx="7" cy="7" r="6"/>
                    <path d="M7 4v3M7 9.5v.5"/>
                  </svg>
                  {{ error }}
                </p>
              </transition>

              <button type="submit" class="login-submit" :disabled="loading">
                <Spinner v-if="loading" size="sm" />
                {{ loading ? '登录中…' : '登录' }}
                <svg v-if="!loading" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
              </button>
            </form>

            <div class="login-divider">组织账号</div>
            <div class="login-hint">
              由组织管理员统一开通 · 支持多组织切换<br>
              需要账号请联系 <a href="mailto:contact@example.com">contact@example.com</a>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 登录页占满整个视口（脱离 #app 的 flex 约束） */
.login-page {
  position: fixed;
  inset: 0;
  display: flex;
  flex-direction: column;
  background: var(--c-bg-screen);
  color: var(--c-text);
  overflow: hidden;
  z-index: var(--z-local-100);
}

.login-app { position: relative; flex: 1; min-height: 0; overflow: hidden; }

.login-bg { position: absolute; inset: 0; overflow: hidden; }
.login-bg i { position: absolute; display: block; border-radius: 50%; filter: blur(80px); }
.login-bg i:nth-child(1) { width: 620px; height: 620px; top: -240px; left: -160px; background: var(--c-accent); opacity: .22; }
.login-bg i:nth-child(2) { width: 520px; height: 520px; bottom: -220px; right: 4%; background: var(--c-accent-alt); opacity: .18; }
.login-bg i:nth-child(3) { width: 460px; height: 460px; top: 30%; left: 46%; background: var(--c-accent-hot); opacity: .1; }

.login-orb {
  position: absolute; right: 34%; top: 42%; width: 190px; height: 190px; border-radius: 50%;
  background: radial-gradient(circle at 32% 28%, var(--c-text-on-accent), color-mix(in srgb, var(--c-accent) 45%, var(--c-text-on-accent)) 40%, var(--c-accent-alt) 100%);
  box-shadow: 0 0 70px color-mix(in srgb, var(--c-accent) 38%, transparent); opacity: .9; filter: blur(.4px);
}
.login-orb::before, .login-orb::after {
  content: ""; position: absolute; border-radius: 50%;
  border: 1px solid color-mix(in srgb, var(--c-accent) 16%, transparent);
}
.login-orb::before { inset: -34px; }
.login-orb::after { inset: -74px; border-color: color-mix(in srgb, var(--c-accent) 12%, transparent); }

.login-grid {
  position: relative; z-index: var(--z-local-1); height: 100%;
  display: grid; grid-template-columns: 1.15fr .85fr;
}

/* 左半：品牌叙事 */
.login-left {
  padding: var(--sp-lg-1) var(--sp-lg-3);
  display: flex; flex-direction: column; justify-content: space-between;
  min-height: 0;
}
.brand { display: flex; align-items: center; gap: var(--sp-3); }
.brand-mark {
  width: 38px; height: 38px; border-radius: var(--r-xl); background: var(--skin-grad);
  display: flex; align-items: center; justify-content: center;
  color: var(--skin-avatar-fg); font-weight: var(--fw-bold); font-size: var(--fs-5);
  box-shadow: 0 8px 24px color-mix(in srgb, var(--c-accent) 40%, transparent);
}
.brand-name { font-size: var(--fs-4); font-weight: var(--fw-bold); letter-spacing: .01em; }
.brand-sub { font-size: var(--fs-code); letter-spacing: .18em; text-transform: uppercase; color: var(--c-text-mute); margin-top: var(--sp-1); }

.login-copy { max-width: 500px; }
.eyebrow {
  display: inline-flex; align-items: center; gap: var(--sp-2); font-size: var(--fs-code);
  color: var(--c-accent-text);
  border: 1px solid color-mix(in srgb, var(--c-accent) 30%, transparent); background: color-mix(in srgb, var(--c-accent) 12%, transparent);
  padding: var(--sp-1) var(--sp-3); border-radius: var(--r-xl);
}
.dot { width: 6px; height: 6px; border-radius: 50%; background: var(--skin-grad); box-shadow: 0 0 8px color-mix(in srgb, var(--c-accent) 90%, transparent); }
.login-copy h2 { font-size: var(--fs-display-lg); line-height: 1.25; font-weight: var(--fw-bold); margin: var(--sp-5) 0 var(--sp-3); letter-spacing: .01em; }
.login-copy h2 span {
  background: linear-gradient(120deg, var(--c-accent), var(--c-accent-alt) 78%);
  -webkit-background-clip: text; background-clip: text; color: transparent;
}
.login-copy p { font-size: var(--fs-3); line-height: 1.75; color: var(--c-text-dim); max-width: 420px; }
.login-points { display: flex; flex-direction: column; gap: var(--sp-3); margin-top: var(--sp-7); }
.login-point { display: flex; align-items: center; gap: var(--sp-3); font-size: var(--fs-2); color: var(--c-text-dim); }
.login-point .pt {
  width: 26px; height: 26px; border-radius: var(--r-lg); flex: none;
  display: flex; align-items: center; justify-content: center;
  background: color-mix(in srgb, var(--c-text) 6%, transparent); border: 1px solid var(--c-border);
  color: var(--c-accent-text);
}
.login-point .pt svg { width: 13px; height: 13px; }
.login-foot { display: flex; align-items: center; gap: var(--sp-3); font-size: var(--fs-code); color: var(--c-text-mute); }

/* 右半：表单卡片 */
.login-right { display: flex; align-items: center; justify-content: center; padding: var(--sp-8) var(--sp-lg-2) var(--sp-8) var(--sp-5); }
.login-card {
  width: 100%; max-width: 372px; padding: var(--sp-7) var(--sp-7) var(--sp-6); border-radius: var(--r-xl);
  background: var(--c-bg-panel);
  border: 1px solid var(--c-border);
  -webkit-backdrop-filter: blur(26px) saturate(150%); backdrop-filter: blur(26px) saturate(150%);
  box-shadow: var(--sh-panel), 0 0 40px color-mix(in srgb, var(--c-accent) 10%, transparent);
  animation: cardIn .4s ease;
}
@keyframes cardIn {
  from { opacity: 0; transform: translateY(16px) scale(.98); }
  to { opacity: 1; transform: none; }
}
.login-card h3 { font-size: var(--fs-7); font-weight: var(--fw-bold); }
.login-card .sub { font-size: var(--fs-1); color: var(--c-text-mute); margin-top: var(--sp-2); }

.field { margin-top: var(--sp-4); }
.field label {
  display: block; font-size: var(--fs-code); letter-spacing: .06em; text-transform: uppercase;
  color: var(--c-text-mute); margin-bottom: var(--sp-2);
}
.input {
  height: 42px; border-radius: var(--r-lg); border: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--c-text) 4.5%, transparent);
  display: flex; align-items: center; gap: var(--sp-2); padding: 0 var(--sp-3);
  transition: border-color .15s, box-shadow .15s;
}
.input:focus-within {
  border-color: color-mix(in srgb, var(--c-accent) 55%, transparent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--c-accent) 12%, transparent);
}
.input > svg { width: 14px; height: 14px; color: var(--c-text-mute); flex: none; }
.input input {
  flex: 1; min-width: 0; height: 100%;
  border: none; outline: none; background: transparent;
  font-size: var(--fs-2); color: var(--c-text); font-family: inherit;
}
.input input::placeholder { color: var(--c-text-mute); }
.pwd-toggle {
  border: none; background: none; padding: 0; cursor: pointer;
  color: var(--c-text-mute); display: flex;
}
.pwd-toggle:hover { color: var(--c-text); }
.pwd-toggle svg { width: 15px; height: 15px; }

.login-row {
  display: flex; align-items: center; justify-content: space-between;
  margin-top: var(--sp-3); font-size: var(--fs-1); color: var(--c-text-dim);
}
.check { display: flex; align-items: center; gap: var(--sp-2); }
.check i {
  width: 14px; height: 14px; border-radius: var(--r-sm);
  display: flex; align-items: center; justify-content: center;
  background: var(--c-accent); color: var(--c-text-on-accent); font-size: var(--fs-code); font-style: normal;
}
.login-row a { color: var(--c-accent-text); text-decoration: none; }

.error {
  display: flex; align-items: center; gap: var(--sp-2);
  margin: var(--sp-3) 0 0; padding: var(--sp-2) var(--sp-2);
  border-radius: var(--r-lg); font-size: var(--fs-1);
  color: var(--c-err); background: color-mix(in srgb, var(--c-err) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--c-err) 22%, transparent);
}

.login-submit {
  margin-top: var(--sp-5); height: 44px; border-radius: var(--r-xl); width: 100%;
  display: flex; align-items: center; justify-content: center; gap: var(--sp-2);
  font-size: var(--fs-3); font-weight: var(--fw-semibold); color: var(--c-text-on-accent); background: var(--c-accent);
  border: none; cursor: pointer;
  box-shadow: 0 12px 28px color-mix(in srgb, var(--c-accent) 38%, transparent);
  transition: transform .15s, box-shadow .15s, opacity .15s;
}
.login-submit:hover:not(:disabled) { transform: translateY(-1px); box-shadow: 0 16px 32px color-mix(in srgb, var(--c-accent) 46%, transparent); }
.login-submit:disabled { opacity: .7; cursor: not-allowed; }

.login-submit :deep(.ui-spinner) {
  width: 14px;
  height: 14px;
  border-color: color-mix(in srgb, var(--c-text-on-accent) 35%, transparent);
  border-top-color: var(--c-text-on-accent);
}

.login-divider {
  display: flex; align-items: center; gap: var(--sp-2);
  margin: var(--sp-5) 0 var(--sp-3); color: var(--c-text-mute); font-size: var(--fs-code); letter-spacing: .1em;
}
.login-divider::before, .login-divider::after {
  content: ""; flex: 1; height: 1px; background: var(--c-border);
}
.login-hint { text-align: center; font-size: var(--fs-code); line-height: 1.7; color: var(--c-text-mute); }
.login-hint a { color: var(--c-accent-text); text-decoration: none; }

.fade-enter-active, .fade-leave-active { transition: opacity .2s, transform .2s; }
.fade-enter-from, .fade-leave-to { opacity: 0; transform: translateY(-4px); }

/* 移动端：收成单列玻璃卡片（不动移动端专属视图，只保证共用登录页可用） */
@media (max-width: 900px) {
  .login-left, .login-orb { display: none; }
  .login-grid { grid-template-columns: 1fr; }
  .login-right { padding: var(--sp-6); }
  .login-card { max-width: 420px; }
  .login-bg i:nth-child(1) { opacity: .3; }
}
</style>
