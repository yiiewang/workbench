// Canvas 2D 精灵渲染器：高 DPI 支持（上限 2）、按帧尺寸等比适配、按朝向镜像、
// 多层淡入绘制，轻微的鼠标视线偏移/按压形变，以及素材加载失败时的矢量占位 fallback。
import type { AnimationLayer, LoadedCharacter, PetFacing } from './types'

export interface RendererOptions {
  /** CSS 逻辑尺寸（正方形，px） */
  size?: number
  /** 设备像素比上限，默认 2 */
  dprCap?: number
}

export interface DrawTransform {
  facing: PetFacing
  lookX: number
  lookY: number
  pressed: boolean
}

export interface RenderOptions {
  reducedMotion?: boolean
}

function readCssColor(el: HTMLElement, token: string, fallback: string): string {
  const value = getComputedStyle(el).getPropertyValue(token).trim()
  return value || fallback
}

export class SpriteRenderer {
  readonly #canvas: HTMLCanvasElement
  readonly #ctx: CanvasRenderingContext2D
  readonly #dprCap: number
  #size: number
  #dpr = 1

  constructor(canvas: HTMLCanvasElement, options: RendererOptions = {}) {
    const ctxMaybe = canvas.getContext('2d')
    if (!ctxMaybe) throw new Error('浏览器不支持 2D Canvas')
    this.#canvas = canvas
    this.#ctx = ctxMaybe
    this.#dprCap = Math.max(1, options.dprCap ?? 2)
    this.#size = Math.max(32, options.size ?? 256)
    this.resize(this.#size)
  }

  get size(): number {
    return this.#size
  }

  get dpr(): number {
    return this.#dpr
  }

  resize(sizeCss: number): void {
    if (!Number.isFinite(sizeCss) || sizeCss <= 0) throw new RangeError('渲染尺寸必须为正数')
    this.#size = sizeCss
    const deviceDpr = typeof window === 'undefined' ? 1 : window.devicePixelRatio || 1
    this.#dpr = Math.max(1, Math.min(this.#dprCap, deviceDpr))
    const w = Math.max(1, Math.round(sizeCss * this.#dpr))
    // 仅在像素缓冲尺寸变化时重设 canvas.width/height，避免无意义的缓冲重建与闪烁
    if (this.#canvas.width !== w || this.#canvas.height !== w) {
      this.#canvas.width = w
      this.#canvas.height = w
    }
    this.#canvas.style.width = `${sizeCss}px`
    this.#canvas.style.height = `${sizeCss}px`
    const ctx = this.#ctx
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = 'high'
  }

  clear(): void {
    const ctx = this.#ctx
    ctx.setTransform(1, 0, 0, 1, 0, 0)
    ctx.globalAlpha = 1
    ctx.clearRect(0, 0, this.#canvas.width, this.#canvas.height)
  }

  /** 绘制当前帧/淡入图层。坐标以 CSS 像素为单位，内部自动乘 DPR。 */
  render(
    character: LoadedCharacter,
    layers: AnimationLayer[],
    transform: DrawTransform,
    options: RenderOptions = {},
  ): void {
    const ctx = this.#ctx
    const size = this.#size
    const reduced = options.reducedMotion === true
    ctx.setTransform(this.#dpr, 0, 0, this.#dpr, 0, 0)
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = 'high'
    ctx.clearRect(0, 0, size, size)
    if (layers.length === 0) return

    const lookX = reduced ? 0 : Math.max(-1, Math.min(1, transform.lookX))
    const lookY = reduced ? 0 : Math.max(-1, Math.min(1, transform.lookY))
    const lean = (lookX * 3.2 + lookY * 0.8) * (Math.PI / 180)
    const pressed = transform.pressed && !reduced
    const flip = transform.facing !== character.defaultFacing
    const fw = character.frameWidth
    const fh = character.frameHeight
    const fit = Math.min(size / fw, size / fh)
    const drawW = fw * fit
    const drawH = fh * fit
    const offsetX = (size - drawW) / 2
    const offsetY = (size - drawH) / 2

    ctx.save()
    // 围绕脚底中心做倾斜/按压，再叠加轻微视线位移
    ctx.translate(size / 2 + lookX * size * 0.012, size * 0.94 + (lookY * size * 0.01))
    ctx.rotate(lean)
    if (pressed) ctx.scale(1.035, 0.955)
    ctx.translate(-size / 2, -size * 0.94)
    if (flip) {
      ctx.translate(size, 0)
      ctx.scale(-1, 1)
    }

    for (const layer of layers) {
      const clip = character.clips[layer.clipKey]
      if (!clip) continue
      const img = character.images.get(clip.file)
      if (!img) continue
      const frameIndex = Math.max(0, Math.min(clip.frames - 1, layer.frameIndex))
      const cellIndex = clip.startIndex + frameIndex
      const sx = (cellIndex % clip.cols) * fw
      const sy = Math.floor(cellIndex / clip.cols) * fh
      ctx.globalAlpha = Math.max(0, Math.min(1, layer.alpha))
      ctx.drawImage(img, sx, sy, fw, fh, offsetX, offsetY, drawW, drawH)
    }
    ctx.restore()
    ctx.globalAlpha = 1
  }

  /**
   * 素材加载失败且没有可用旧角色时的兜底绘制：
   * 用主题色在 Canvas 中画一个简单的桌宠剪影占位，避免出现空白或破图。
   */
  renderFallback(label?: string): void {
    const ctx = this.#ctx
    const size = this.#size
    const accent = readCssColor(this.#canvas, '--c-accent', '#7c5cff')
    const accentText = readCssColor(this.#canvas, '--c-accent-text', '#5b46c9')
    const surface = readCssColor(this.#canvas, '--c-bg-raised', '#ffffff')
    const textColor = readCssColor(this.#canvas, '--c-text', '#101528')
    ctx.setTransform(this.#dpr, 0, 0, this.#dpr, 0, 0)
    ctx.clearRect(0, 0, size, size)
    ctx.save()
    ctx.translate(size / 2, size * 0.94)

    // 地面阴影
    ctx.fillStyle = accent
    ctx.globalAlpha = 0.16
    ctx.beginPath()
    ctx.ellipse(0, 0, size * 0.2, size * 0.045, 0, 0, Math.PI * 2)
    ctx.fill()
    ctx.globalAlpha = 1

    // 头部与耳朵剪影
    ctx.fillStyle = accent
    ctx.beginPath()
    ctx.arc(0, -size * 0.34, size * 0.2, 0, Math.PI * 2)
    ctx.fill()
    ctx.beginPath()
    ctx.moveTo(-size * 0.19, -size * 0.45)
    ctx.lineTo(-size * 0.15, -size * 0.62)
    ctx.lineTo(-size * 0.03, -size * 0.5)
    ctx.closePath()
    ctx.fill()
    ctx.beginPath()
    ctx.moveTo(size * 0.19, -size * 0.45)
    ctx.lineTo(size * 0.15, -size * 0.62)
    ctx.lineTo(size * 0.03, -size * 0.5)
    ctx.closePath()
    ctx.fill()

    // 脸部浅色区域与眼睛
    ctx.fillStyle = surface
    ctx.beginPath()
    ctx.ellipse(0, -size * 0.31, size * 0.135, size * 0.1, 0, 0, Math.PI * 2)
    ctx.fill()
    ctx.fillStyle = textColor
    for (const eyeX of [-size * 0.065, size * 0.065]) {
      ctx.beginPath()
      ctx.arc(eyeX, -size * 0.34, size * 0.018, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.fillStyle = accentText
    ctx.beginPath()
    ctx.arc(0, -size * 0.3, size * 0.015, 0, Math.PI * 2)
    ctx.fill()

    // 提示符号
    ctx.fillStyle = surface
    ctx.beginPath()
    ctx.arc(size * 0.24, -size * 0.55, size * 0.08, 0, Math.PI * 2)
    ctx.fill()
    ctx.fillStyle = accentText
    ctx.font = `700 ${Math.max(12, Math.round(size * 0.1))}px system-ui, sans-serif`
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText('!', size * 0.24, -size * 0.545)

    if (label) {
      ctx.fillStyle = textColor
      ctx.globalAlpha = 0.7
      ctx.font = `${Math.max(10, Math.round(size * 0.065))}px system-ui, sans-serif`
      ctx.fillText(label, 0, -size * 0.04)
    }
    ctx.restore()
    ctx.globalAlpha = 1
  }

  /** 清空画布并释放上下文引用；实例销毁后不可再用。 */
  destroy(): void {
    this.clear()
  }
}
