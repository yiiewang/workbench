// Sprite Sheet 加载器（纯 2D，无 WebGL / three 依赖）。
// - 内置角色：通过 Vite import.meta.glob 自动发现 src/pet2d/assets/<id>/manifest.json 与图集文件，
//   新增角色只需新增目录（manifest.json + webp/png），无需改引擎代码。
// - 外部 8×9 宠物包：支持从本地 File 或 manifest URL 读取（仅作兼容/本地验证，不打包第三方素材）。
// 加载/校验/清理结构参考 Sprite Pet（MIT）的 loader/manifest 思路，按 Workbench 多 Clip 格式重写。
import { CHARACTER_REGISTRY, DEFAULT_CHARACTER } from './appConfig'
import { resolveAnimationClip } from './AnimationPlayer'
import { adaptCodexAtlasToPet2D, parseCodexManifest } from './CodexAtlasAdapter'
import type {
  LoadedCharacter,
  Pet2DClipDefinition,
  Pet2DManifest,
  PetFacing,
} from './types'

const manifestModules = import.meta.glob('../assets/*/manifest.json', {
  eager: true,
  import: 'default',
}) as Record<string, unknown>

const imageModules = import.meta.glob('../assets/*/*.{webp,png,jpg,jpeg}', {
  eager: true,
  query: '?url',
  import: 'default',
}) as Record<string, string>

interface LoadedMeta {
  label?: string
  sourceLabel?: string
  isExternal?: boolean
  revokeUrl?: string
  fallbackTotalBytes?: number
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function normalizeFrameSize(value: unknown): [number, number] {
  if (typeof value === 'number') {
    if (!Number.isFinite(value) || value <= 0) throw new RangeError('frameSize 必须为正数')
    return [value, value]
  }
  if (Array.isArray(value) && value.length === 2) {
    const [w, h] = value
    if (
      typeof w !== 'number' ||
      typeof h !== 'number' ||
      !Number.isFinite(w) ||
      !Number.isFinite(h) ||
      w <= 0 ||
      h <= 0
    ) {
      throw new RangeError('frameSize 必须为两个正数')
    }
    return [w, h]
  }
  throw new RangeError('frameSize 必须为正数或 [宽, 高]')
}

export function parsePet2DManifest(value: unknown): Pet2DManifest {
  if (!isRecord(value)) throw new TypeError('Pet2D manifest 必须是 JSON 对象')
  const id = value.id
  const displayName = value.displayName
  if (typeof id !== 'string' || !id.trim()) throw new TypeError('manifest 缺少非空 id')
  if (typeof displayName !== 'string' || !displayName.trim()) {
    throw new TypeError('manifest 缺少非空 displayName')
  }
  const frameSize = normalizeFrameSize(value.frameSize)
  let defaultFacing: PetFacing = 'left'
  if (value.defaultFacing !== undefined) {
    if (value.defaultFacing !== 'left' && value.defaultFacing !== 'right') {
      throw new TypeError('defaultFacing 只能为 left 或 right')
    }
    defaultFacing = value.defaultFacing
  }
  if (!isRecord(value.clips)) throw new TypeError('manifest 缺少 clips 对象')
  const rawClips = value.clips
  const clipKeys = Object.keys(rawClips)
  if (clipKeys.length === 0) throw new TypeError('manifest.clips 不能为空')
  const clips: Record<string, Pet2DClipDefinition> = {}
  for (const key of clipKeys) {
    const raw = rawClips[key]
    if (!isRecord(raw)) throw new TypeError(`Clip "${key}" 必须是对象`)
    // 复用时间轴解析校验字段合法性
    resolveAnimationClip(key, raw as unknown as Pet2DClipDefinition)
    clips[key] = { ...(raw as unknown as Pet2DClipDefinition) }
  }
  const aliases: Record<string, string> = {}
  if (value.aliases !== undefined) {
    if (!isRecord(value.aliases)) throw new TypeError('manifest.aliases 必须是对象')
    for (const [from, to] of Object.entries(value.aliases)) {
      if (typeof to !== 'string' || !clips[to]) {
        throw new TypeError(`manifest.aliases["${from}"] 指向不存在的 Clip`)
      }
      aliases[from] = to
    }
  }
  for (const [key, clip] of Object.entries(clips)) {
    if (clip.fallback !== undefined) {
      if (typeof clip.fallback !== 'string' || !clips[clip.fallback]) {
        throw new TypeError(`Clip "${key}" 的 fallback 指向不存在的 Clip`)
      }
    }
  }
  const optionalString = (key: string): string | undefined =>
    typeof value[key] === 'string' ? (value[key] as string) : undefined
  return {
    version: typeof value.version === 'number' ? value.version : 1,
    id,
    displayName,
    ...(optionalString('description') ? { description: optionalString('description') } : {}),
    ...(optionalString('source') ? { source: optionalString('source') } : {}),
    ...(optionalString('license') ? { license: optionalString('license') } : {}),
    frameSize,
    defaultFacing,
    aliases,
    clips,
    ...(typeof value.totalBytes === 'number' ? { totalBytes: value.totalBytes } : {}),
  }
}

function loadImage(url: string, label: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.decoding = 'async'
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error(`${label} 图片加载失败：${url}`))
    img.src = url
  })
}

function buildLoadedCharacter(
  manifest: Pet2DManifest,
  images: Map<string, HTMLImageElement>,
  meta: LoadedMeta,
): LoadedCharacter {
  const [frameWidth, frameHeight] = normalizeFrameSize(manifest.frameSize)
  const clips: LoadedCharacter['clips'] = {}
  let totalFrames = 0
  let bytesSum = 0
  for (const [key, def] of Object.entries(manifest.clips)) {
    const clip = resolveAnimationClip(key, def)
    const img = images.get(clip.file)
    if (!img) throw new Error(`Clip "${key}" 引用的图片未加载：${clip.file}`)
    const expectedW = clip.cols * frameWidth
    const expectedH = clip.rows * frameHeight
    if (img.naturalWidth !== expectedW || img.naturalHeight !== expectedH) {
      throw new RangeError(
        `Clip "${key}" 图集尺寸不符：期望 ${expectedW}×${expectedH}，实际 ${img.naturalWidth}×${img.naturalHeight}`,
      )
    }
    clips[key] = clip
    totalFrames += clip.frames
    bytesSum += clip.bytes ?? 0
  }

  let disposed = false
  const dispose = (): void => {
    if (disposed) return
    disposed = true
    for (const img of images.values()) {
      img.onload = null
      img.onerror = null
    }
    images.clear()
    if (meta.revokeUrl) {
      try {
        URL.revokeObjectURL(meta.revokeUrl)
      } catch {
        /* ignore */
      }
    }
  }

  return {
    manifest: {
      ...manifest,
      frameSize: [frameWidth, frameHeight],
      defaultFacing: manifest.defaultFacing ?? 'left',
    },
    label: meta.label || manifest.displayName,
    sourceLabel: meta.sourceLabel || manifest.source || `assets/${manifest.id}`,
    isExternal: meta.isExternal === true,
    frameWidth,
    frameHeight,
    defaultFacing: manifest.defaultFacing ?? 'left',
    clips,
    images,
    clipCount: Object.keys(clips).length,
    totalFrames,
    totalBytes: manifest.totalBytes ?? meta.fallbackTotalBytes ?? bytesSum,
    dispose,
  }
}

export class SpriteLoader {
  #disposed = false
  #loaded: LoadedCharacter | null = null

  get disposed(): boolean {
    return this.#disposed
  }

  #accept(loaded: LoadedCharacter): LoadedCharacter {
    if (this.#disposed) {
      loaded.dispose()
      throw new Error('SpriteLoader 已销毁，加载结果被丢弃')
    }
    this.#loaded?.dispose()
    this.#loaded = loaded
    return loaded
  }

  /** 从内置角色目录（assets/<id>/manifest.json）加载角色与全部图集。 */
  async loadCharacter(characterId?: string): Promise<LoadedCharacter> {
    if (this.#disposed) throw new Error('SpriteLoader 已销毁')
    const id = characterId || DEFAULT_CHARACTER
    const manifestKey = `../assets/${id}/manifest.json`
    const rawManifest = manifestModules[manifestKey]
    if (!rawManifest) {
      throw new Error(`未找到角色 "${id}" 的 manifest（期望 src/pet2d/assets/${id}/manifest.json）`)
    }
    const manifest = parsePet2DManifest(rawManifest)
    const files = [...new Set(Object.values(manifest.clips).map((clip) => clip.file))]
    const images = new Map<string, HTMLImageElement>()
    try {
      await Promise.all(
        files.map(async (file) => {
          const assetKey = `../assets/${id}/${file}`
          const url = imageModules[assetKey] ?? new URL(`../assets/${id}/${file}`, import.meta.url).href
          const img = await loadImage(url, `角色 ${id}/${file}`)
          images.set(file, img)
        }),
      )
      if (this.#disposed) throw new Error('SpriteLoader 已销毁')
      const entry = CHARACTER_REGISTRY[id]
      const loaded = buildLoadedCharacter(manifest, images, {
        label: entry?.label || manifest.displayName,
        sourceLabel: manifest.source || `src/pet2d/assets/${id}`,
        isExternal: false,
      })
      return this.#accept(loaded)
    } catch (error) {
      images.clear()
      throw error
    }
  }

  /** 从本地选择的两个文件（pet.json + 8×9 spritesheet）加载 Codex/Sprite Pet 兼容包（仅内存，不落盘）。 */
  async loadCodexFiles(manifestFile: File, sheetFile: File): Promise<LoadedCharacter> {
    if (this.#disposed) throw new Error('SpriteLoader 已销毁')
    let manifestRaw: unknown
    try {
      manifestRaw = JSON.parse(await manifestFile.text())
    } catch (error) {
      throw new SyntaxError(`本地宠物清单不是有效 JSON：${String(error)}`)
    }
    const base = parseCodexManifest(manifestRaw)
    const fileName = 'spritesheet.webp'
    const objectUrl = URL.createObjectURL(sheetFile)
    try {
      const img = await loadImage(objectUrl, `本地 8×9 图集 ${sheetFile.name}`)
      if (this.#disposed) throw new Error('SpriteLoader 已销毁')
      const manifest = adaptCodexAtlasToPet2D(base, img.naturalWidth, img.naturalHeight, fileName)
      const loaded = buildLoadedCharacter(manifest, new Map([[fileName, img]]), {
        label: `${base.displayName}（本地 8×9 包）`,
        sourceLabel: 'Sprite Pet / Codex 8×9 本地文件（仅内存验证，未复制进项目）',
        isExternal: true,
        revokeUrl: objectUrl,
      })
      return this.#accept(loaded)
    } catch (error) {
      URL.revokeObjectURL(objectUrl)
      throw error
    }
  }

  /** 从 pet.json URL 加载 Codex/Sprite Pet 兼容包（用于开发机本地临时目录或在线演示 URL）。 */
  async loadCodexFromUrl(manifestUrl: string | URL): Promise<LoadedCharacter> {
    if (this.#disposed) throw new Error('SpriteLoader 已销毁')
    const resolvedManifestUrl = new URL(manifestUrl, globalThis.location?.href)
    const response = await fetch(resolvedManifestUrl)
    if (!response.ok) throw new Error(`本地 8×9 宠物清单请求失败：HTTP ${response.status}`)
    const base = parseCodexManifest(await response.json())
    const sheetUrl = new URL(base.spritesheetPath || 'spritesheet.webp', resolvedManifestUrl).href
    const img = await loadImage(sheetUrl, `8×9 图集 ${sheetUrl}`)
    if (this.#disposed) throw new Error('SpriteLoader 已销毁')
    const fileName = 'spritesheet.webp'
    const manifest = adaptCodexAtlasToPet2D(base, img.naturalWidth, img.naturalHeight, fileName)
    const loaded = buildLoadedCharacter(manifest, new Map([[fileName, img]]), {
      label: `${base.displayName}（本地 8×9 包）`,
      sourceLabel: `8×9 宠物包 URL：${sheetUrl}`,
      isExternal: true,
    })
    return this.#accept(loaded)
  }

  /** 释放已加载角色与图片引用；之后该加载器不可再用。 */
  dispose(): void {
    if (this.#disposed) return
    this.#disposed = true
    this.#loaded?.dispose()
    this.#loaded = null
  }
}
