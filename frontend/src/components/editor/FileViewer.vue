<script setup lang="ts">
// File viewer component — replaces renderToContainer / showWelcome innerHTML manipulation
import { ref, computed, watch, onUnmounted } from 'vue'
import { dataSource } from '../../composables/useEditor'
import { dsMode } from '../../stores/indexStore'
import { copyToClipboard, isBinaryExt, isImageExt, isVideoExt, isAudioExt, mediaMime, looksBinary, formatSize, showToast, API_CODE } from '../../lib/common'
import { showSharePasswordModal, sharesRevision } from '../../composables/useShare'
import { useEditorActionsHost } from '../../composables/useEditorActionsHost'
import { listShares, type ShareItem } from '../../api/share'
import JsonViewer from './JsonViewer.vue'
import XmlViewer from './XmlViewer.vue'
import CodePreview, { type LocateTarget } from './CodePreview.vue'
import Tag from '../ui/Tag.vue'
import Spinner from '../ui/Spinner.vue'
import Button from '../ui/Button.vue'
import MarkdownPreview from '../markdown/MarkdownPreview.vue'

// srcdoc 文档中 href="#id" 会被解析成导航到 about:srcdoc#id，触发整页重载（表现为点了没反应）。
// 注入这段脚本把页内锚点点击改成 scrollIntoView。sandbox 不含 allow-same-origin，
// 该脚本运行在独立源里，访问不到父页面（DOM / localStorage）。
const ANCHOR_HOOK = `<script>
(function(){
  document.addEventListener('click', function(e){
    var a = e.target && e.target.closest ? e.target.closest('a[href]') : null;
    if (!a) return;
    var href = a.getAttribute('href') || '';
    if (href.charAt(0) !== '#') return;
    var id = decodeURIComponent(href.slice(1));
    if (!id) return;
    var t = document.getElementById(id) || document.getElementsByName(id)[0];
    if (!t) return;
    e.preventDefault();
    t.scrollIntoView();
  }, false);
})();
<\/script>`

function withAnchorHook(html: string): string {
  if (!html) return html
  const i = html.lastIndexOf('</body>')
  return i === -1 ? html + ANCHOR_HOOK : html.slice(0, i) + ANCHOR_HOOK + html.slice(i)
}

const props = defineProps<{ path: string; name: string; ext: string; size: number; locate?: LocateTarget | null; relatedCount?: number }>()

// 移动端微信（X5 / WKWebView）不保证 iframe srcdoc：大单文件会被整块忽略，
// 只剩空白预览区。桌面微信是 Chromium、srcdoc 正常，所以只拦移动端。
const UA = navigator.userAgent
const IN_WECHAT = /micromessenger/i.test(UA) && /android|iphone|ipad|ipod|mobile/i.test(UA)

const loading = ref(true)
const error = ref('')
const blobUrl = ref('')
const textContent = ref('')
const htmlText = ref('')
// 微信内命中：HTML 不渲染，只显示打开方式提示
const htmlBlocked = ref(false)
const jsonText = ref('')
const xmlText = ref('')
// 实际扩展名（来自后端/文件名解析，无扩展名为 ''）
const fileExt = ref('')
// 最终判定为二进制：扩展名命中，或内容嗅探命中（无扩展名的 ELF/PE 等）
const isBinary = ref(false)
const fileSize = ref(0)
// 可内联播放的媒体类型：'video' | 'audio' | ''
const mediaKind = ref('')
// 流式播放地址（带短时效 ticket，支持 Range）；为空表示回退到 blob 播放
const mediaUrl = ref('')
// 流式模式下文件不在本地，大小由 ticket 接口下发
const mediaSize = ref(0)

onUnmounted(() => {
  if (blobUrl.value) URL.revokeObjectURL(blobUrl.value)
})

// Markdown 元信息药丸：去除空白后的字符数（中英文混排下比单词数更直观）
// 状态栏行数：把各分支加载到的原文长度上报给 EditorArea（媒体/二进制为 0）
const emit = defineEmits<{ meta: [{ lines: number; bytes: number; text: string }] }>()
const loadedText = computed(() => textContent.value || jsonText.value || xmlText.value || '')
const loadedLines = computed(() => (loadedText.value ? loadedText.value.split('\n').length : 0))
watch([loadedLines, loadedText], () => emit('meta', {
  lines: loadedLines.value,
  bytes: loadedText.value ? new Blob([loadedText.value]).size : 0,
  text: loadedText.value,
}), { immediate: true })

const actionsHost = useEditorActionsHost()

// 已分享徽标（真实数据）：当前文件在本人分享列表里即显示；分享只读模式没有本人分享上下文，不拉取
const allShares = ref<ShareItem[]>([])
watch([sharesRevision, () => props.path], async () => {
  if (!props.path || dsMode.value === 'share') return
  try {
    const data = await listShares()
    allShares.value = data?.shares || []
  } catch { allShares.value = [] }
}, { immediate: true })
const shared = computed(() => allShares.value.some(s => s.resourcePath === props.path))

watch(() => props.path, loadFile, { immediate: true })

// 下载：/api/file 带鉴权（Authorization 头），不能直接用裸 <a href> 指向它（会 401），
// 所以走带 token 的请求取字节流再落盘。二进制卡片已持有 blobUrl 时直接复用，避免二次请求。
function onCopyText() {
  if (textContent.value) { copyToClipboard(textContent.value); showToast('Content copied to clipboard') }
}

async function onDownload() {
  let tempUrl = false
  try {
    let url = blobUrl.value
    if (!url) {
      const file = await dataSource.getFile(props.path)
      url = URL.createObjectURL(await file.blob())
      tempUrl = true
    }
    const a = document.createElement('a')
    a.href = url
    a.download = props.name
    document.body.appendChild(a)
    a.click()
    a.remove()
    if (tempUrl) setTimeout(() => URL.revokeObjectURL(url), 5000)
  } catch (err: any) {
    showToast('Download failed: ' + (err.msg || err.message || 'unknown'))
  }
}

async function loadFile() {
  if (!props.path) return
  loading.value = true; error.value = ''
  blobUrl.value = ''; textContent.value = ''; htmlText.value = ''; jsonText.value = ''; xmlText.value = ''
  htmlBlocked.value = false
  isBinary.value = false; fileExt.value = ''; fileSize.value = 0
  mediaKind.value = ''; mediaUrl.value = ''; mediaSize.value = 0

  try {
    const file = await dataSource.getFile(props.path)
    const ext = file.ext || props.ext || ''
    fileExt.value = ext
    isBinary.value = isBinaryExt(ext) || !!file.isBinary

    if (isVideoExt(ext) || isAudioExt(ext)) {
      mediaKind.value = isVideoExt(ext) ? 'video' : 'audio'
      // 优先走 ticket URL 流式播放：后端支持 Range，可拖动进度条且不必整文件入内存。
      // 拿不到（分享模式 / 后端未开放）则回退到 blob 播放——后端 contentType() 对媒体
      // 扩展名返回 application/octet-stream，而 <video>/<audio> 是严格按 MIME 判定的
      //（不像 <img> 会嗅探字节），回退时必须自己带上正确类型重建 Blob。
      const ticket = await dataSource.getMediaTicket(props.path)
      if (ticket) {
        mediaUrl.value = ticket.url
        mediaSize.value = ticket.size
      } else {
        const raw = await file.blob()
        fileSize.value = raw.size
        blobUrl.value = URL.createObjectURL(new Blob([raw], { type: mediaMime(ext) }))
      }
    } else if (isBinary.value) {
      // 二进制（含压缩包）：只展示信息卡片 + 下载，绝不当文本解码
      const blob = await file.blob()
      fileSize.value = blob.size
      blobUrl.value = URL.createObjectURL(blob)
    } else if (isImageExt(ext)) {
      const blob = await file.blob()
      blobUrl.value = URL.createObjectURL(blob)
    } else if (['html', 'htm'].includes(ext)) {
      // 微信内置浏览器：srcdoc 会被忽略（文件越大越容易整块空白），不读文本、不渲染
      if (IN_WECHAT) {
        htmlBlocked.value = true
        fileSize.value = file.size || props.size || 0
      } else {
        // 用 srcdoc 内联渲染：blob: URL 在无 allow-same-origin 的 sandbox iframe 里
        // 会被 Chrome 拒绝（Not allowed to load local resource），锚点完全不可用
        htmlText.value = withAnchorHook(await file.text() || '')
      }
    } else if (ext === 'json') {
      jsonText.value = await file.text() || ''
    } else if (ext === 'xml') {
      xmlText.value = await file.text() || ''
    } else if (['md', 'markdown'].includes(ext)) {
      textContent.value = await file.text() || ''
    } else {
      // 未知/无扩展名：先取字节做内容嗅探，二进制则走下载卡片，避免把乱码当文本渲染
      const blob = await file.blob()
      const head = new Uint8Array(await blob.slice(0, 8192).arrayBuffer())
      if (looksBinary(head)) {
        isBinary.value = true
        fileSize.value = blob.size
        blobUrl.value = URL.createObjectURL(blob)
      } else {
        textContent.value = await blob.text()
      }
    }
    loading.value = false
  } catch (err: any) {
    if (err.code === API_CODE.PASSWORD_REQUIRED || err.code === API_CODE.INVALID_SHARE_PWD) {
      const pwd = await showSharePasswordModal(err.msg)
      if (pwd) {
        dataSource.sharePassword = pwd
        sessionStorage.setItem('workbench-share-pwd', pwd)
        await loadFile()
        return
      }
      loading.value = false
      return
    }
    error.value = err.msg || err.message || 'unknown'
    loading.value = false
  }
}

</script>

<template>
  <div class="file-viewer">
    <!-- Loading -->
    <div v-if="loading" class="viewer-loading"><Spinner /></div>

    <!-- Error -->
    <div v-else-if="error" class="viewer-error">Failed to load: {{ error }}</div>

    <!-- 视频：纯播放器，铺满黑底影院区（文件名在 tab 上，下载用 TabBar 右上角全局按钮） -->
    <div v-else-if="mediaKind === 'video' && (mediaUrl || blobUrl)" class="media-stage">
      <video :src="mediaUrl || blobUrl" controls preload="metadata" playsinline />
    </div>

    <div v-else-if="mediaKind === 'audio' && (mediaUrl || blobUrl)" class="media-view">
      <div class="media-audio">
        <span class="media-icon-lg"><svg viewBox="0 0 16 16"><rect x="2" y="1" width="12" height="14" rx="1" fill="currentColor"/><circle cx="8" cy="8" r="3" fill="var(--c-text-on-accent)"/></svg></span>
        <div class="media-name">{{ name }}</div>
        <audio :src="mediaUrl || blobUrl" controls preload="metadata" />
      </div>
    </div>

    <!-- Binary（含无扩展名但内容为二进制的文件）：不预览内容，只给信息 + 下载 -->
    <div v-else-if="isBinary" class="file-detail">
      <div class="name">{{ name }}</div>
      <table>
        <tbody>
          <tr><td>Type</td><td>{{ fileExt ? fileExt.toUpperCase() : 'Binary' }}</td></tr>
          <tr><td>Size</td><td>{{ formatSize(fileSize || size || 0) }}</td></tr>
        </tbody>
      </table>
      <Button v-if="blobUrl" @click="onDownload">Download</Button>
    </div>

    <!-- Image -->
    <img v-else-if="isImageExt(fileExt) && blobUrl" :src="blobUrl"
      style="max-width:100%;max-height:100%;display:block;margin:auto;object-fit:contain;" />

    <!-- 微信内置浏览器：srcdoc 不可靠，不渲染，给出打开方式 -->
    <div v-else-if="htmlBlocked" class="html-fallback">
      <div class="name">{{ name }}</div>
      <p>微信内置浏览器无法预览这类 HTML 文件（内嵌页面会被忽略），只显示空白。</p>
      <p>请点右上角「···」→「在浏览器打开」；或下载后用系统浏览器打开。</p>
      <Button @click="onDownload">下载文件</Button>
      <p class="hint">{{ (fileExt || 'html').toUpperCase() }} · {{ formatSize(fileSize || size || 0) }}</p>
    </div>

    <!-- HTML：srcdoc 内联渲染，sandbox 不含 allow-same-origin（不可访问父页面存储） -->
    <iframe v-else-if="['html','htm'].includes(fileExt) && htmlText" :srcdoc="htmlText"
      sandbox="allow-scripts allow-popups"
      style="width:100%;height:100%;border:none;background:var(--c-bg-panel);" />

    <!-- JSON -->
    <JsonViewer v-else-if="fileExt === 'json'" :text="jsonText" />

    <!-- XML -->
    <XmlViewer v-else-if="['xml'].includes(fileExt)" :text="xmlText" />

    <!-- Markdown：正文直接顶到面包屑下（信息在状态栏，操作挂在面包屑右侧） -->
    <div v-else-if="['md','markdown'].includes(fileExt)" class="md-panel">
      <Teleport :to="actionsHost ?? '#editor-actions'" :disabled="!actionsHost">
        <div class="pv-actions">
          <Tag v-if="shared" tone="info">已分享</Tag>
          <Button size="sm" @click="onCopyText">Copy</Button>
        </div>
      </Teleport>
      <div class="md-panel-body">
        <MarkdownPreview :content="textContent" toc :related-count="relatedCount" />
      </div>
    </div>

    <!-- 其余文本（含无扩展名的 Makefile / LICENSE / .env 等）：统一走代码预览，
         默认带行号 + 折叠 + Wrap 开关，超大文件在组件内自动降级为整段文本 -->
    <CodePreview v-else :text="textContent" :ext="fileExt" :locate="locate" />
  </div>
</template>

<style scoped>
.file-viewer { width: 100%; height: 100%; overflow: auto; }
/* 媒体预览：顶栏 + 播放区 */
.media-view { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.media-icon { display: flex; color: var(--c-text-dim); }
.media-icon svg { width: 18px; height: 18px; }
.media-name { font-size: var(--fs-3); font-weight: var(--fw-semibold); color: var(--c-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.media-sub { margin-top: var(--sp-1); font-size: var(--fs-2); color: var(--c-text-dim); }
/* 影院区：黑底铺满整个预览区，播放器按原始比例居中 */
.media-stage { width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; background: var(--skin-media-bg); }
.media-stage video { display: block; max-width: 100%; max-height: 100%; }
.media-audio { flex: 1; min-height: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--sp-3); padding: var(--sp-6); }
.media-audio .media-icon-lg { display: flex; color: var(--c-text-mute); }
.media-audio .media-icon-lg svg { width: 56px; height: 56px; }
.media-audio .media-name { max-width: 100%; }
/* Markdown：工具栏固定，正文自己滚（双栏时 .md-split 内部滚动） */
.md-panel { display: flex; flex-direction: column; height: 100%; min-height: 0; }
.md-panel-body { flex: 1; min-height: 0; overflow: auto; }
.md-panel-body :deep(.md-split) { height: 100%; }
.media-audio audio { width: 100%; max-width: 480px; }
.viewer-loading { display: flex; align-items: center; justify-content: center; height: 100%; }
.viewer-error { padding: var(--sp-5); color: var(--c-err); }
/* 微信内的 HTML 兜底提示：居中说明 + 下载 */
.html-fallback { display: flex; flex-direction: column; align-items: center; justify-content: center;
  height: 100%; gap: var(--sp-2); padding: var(--sp-6); text-align: center; }
.html-fallback .name { font-size: var(--fs-4); font-weight: var(--fw-semibold); color: var(--c-text); word-break: break-all; }
.html-fallback p { margin: 0; max-width: 420px; font-size: var(--fs-3); line-height: 1.7; color: var(--c-text-dim); }
.html-fallback .hint { font-size: var(--fs-2); color: var(--c-text-mute); }
</style>
