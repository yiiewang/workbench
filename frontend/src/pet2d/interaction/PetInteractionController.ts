// 指针交互控制器：hover/靠近视线、按压、点击/双击、拖动阈值与指针捕获，统一通过 AbortController 清理。
// 事件模型参考 Sprite Pet 的 PetRuntime（MIT, Copyright (c) 2026 cixiangtao）：
// pointerenter/leave 维护悬停；全局 pointermove 计算相对中心 look 向量、靠近范围与水平速度；
// pointerdown + window pointermove/up 判定拖拽并抑制拖拽后的 click。
import type { PetFacing } from '../core/types'

export interface InteractionCallbacks {
  onEnter?: () => void
  onLeave?: () => void
  onLook?: (look: { x: number; y: number }, velocityX: number) => void
  /** 鼠标进入宠物附近范围（proximityRadius px）时触发 */
  onNearLook?: (look: { x: number; y: number }, velocityX: number) => void
  /** 鼠标离开宠物附近范围时触发 */
  onNearLeave?: () => void
  onDown?: () => void
  onUp?: () => void
  onClick?: () => void
  onDoubleClick?: () => void
  onDragStart?: (facing?: PetFacing) => void
  onDragMove?: (delta: { dx: number; dy: number }) => void
  onDragEnd?: () => void
}

export interface InteractionOptions {
  /** 超过该位移（px）后进入拖拽，默认 4 */
  dragThresholdPx?: number
  /** 两次点击间隔小于该值（ms）判定双击，默认 280 */
  doubleClickMs?: number
  /** 宠物附近感应半径（px，距宠物外接矩形边缘），0 表示关闭 near 张望，默认 140 */
  proximityRadius?: number
}

const clamp = (v: number, min: number, max: number): number => Math.max(min, Math.min(max, v))

export class PetInteractionController {
  readonly #target: HTMLElement
  readonly #docEl: HTMLElement
  readonly #callbacks: InteractionCallbacks
  readonly #threshold: number
  readonly #doubleClickMs: number
  readonly #proximityRadius: number
  readonly #abort = new AbortController()
  #attached = false
  #pointerId: number | null = null
  #downX = 0
  #downY = 0
  #lastX = 0
  #lastY = 0
  #dragging = false
  #lastHoverX: number | null = null
  #lastClickAt = 0
  #lastFacing: PetFacing | undefined
  #wasNear = false
  #rectCache: DOMRect | null = null
  #rectAt = 0

  constructor(
    target: HTMLElement,
    callbacks: InteractionCallbacks,
    options: InteractionOptions = {},
  ) {
    this.#target = target
    this.#docEl = target.ownerDocument.documentElement
    this.#callbacks = callbacks
    this.#threshold = Math.max(1, options.dragThresholdPx ?? 4)
    this.#doubleClickMs = Math.max(100, options.doubleClickMs ?? 280)
    this.#proximityRadius = Math.max(0, options.proximityRadius ?? 140)
  }

  get dragging(): boolean {
    return this.#dragging
  }

  get attached(): boolean {
    return this.#attached
  }

  attach(): void {
    if (this.#attached) return
    this.#attached = true
    const signal = this.#abort.signal
    const el = this.#target
    el.addEventListener('pointerenter', this.#onEnter, { signal })
    el.addEventListener('pointerleave', this.#onLeave, { signal })
    el.addEventListener('pointerdown', this.#onPointerDown, { signal })
    el.addEventListener('dragstart', this.#preventDragStart, { signal })
    window.addEventListener('pointermove', this.#onWindowPointerMove, { signal, passive: false })
    window.addEventListener('pointerup', this.#onWindowUp, { signal })
    window.addEventListener('pointercancel', this.#onWindowCancel, { signal })
    window.addEventListener('blur', this.#onWindowCancel, { signal })
    this.#docEl.addEventListener('pointerleave', this.#onDocPointerLeave, { signal })
    window.addEventListener('scroll', this.#invalidateRect, { signal, capture: true, passive: true })
    window.addEventListener('resize', this.#invalidateRect, { signal, passive: true })
  }

  /** 立即取消当前拖动并移除所有事件监听（组件卸载时调用，可重复调用）。 */
  destroy(): void {
    if (!this.#attached) return
    this.#attached = false
    if (this.#pointerId !== null) {
      try {
        if (this.#target.hasPointerCapture(this.#pointerId)) {
          this.#target.releasePointerCapture(this.#pointerId)
        }
      } catch {
        /* ignore */
      }
    }
    const wasDragging = this.#dragging
    this.#pointerId = null
    this.#dragging = false
    this.#wasNear = false
    this.#rectCache = null
    this.#abort.abort()
    if (wasDragging) this.#callbacks.onDragEnd?.()
  }

  #getRect(force = false): DOMRect {
    const now = performance.now()
    if (force || !this.#rectCache || now - this.#rectAt > 200) {
      this.#rectCache = this.#target.getBoundingClientRect()
      this.#rectAt = now
    }
    return this.#rectCache
  }

  #updateHover(event: PointerEvent): void {
    if (this.#pointerId !== null || this.#dragging) return
    const rect = this.#getRect()
    const centerX = rect.left + rect.width / 2
    const centerY = rect.top + rect.height / 2
    const x = clamp((event.clientX - centerX) / Math.max(1, rect.width / 2), -1, 1)
    const y = clamp((event.clientY - centerY) / Math.max(1, rect.height / 2), -1, 1)
    const velocityX = this.#lastHoverX === null ? 0 : event.clientX - this.#lastHoverX
    this.#lastHoverX = event.clientX
    if (Math.abs(velocityX) > 0.01) this.#lastFacing = velocityX < 0 ? 'left' : 'right'

    const inside =
      event.clientX >= rect.left &&
      event.clientX <= rect.right &&
      event.clientY >= rect.top &&
      event.clientY <= rect.bottom
    if (inside) this.#callbacks.onLook?.({ x, y }, velocityX)

    const edgeX = Math.max(rect.left - event.clientX, 0, event.clientX - rect.right)
    const edgeY = Math.max(rect.top - event.clientY, 0, event.clientY - rect.bottom)
    const near = this.#proximityRadius > 0 && Math.hypot(edgeX, edgeY) <= this.#proximityRadius
    if (near) {
      this.#wasNear = true
      this.#callbacks.onNearLook?.({ x, y }, velocityX)
    } else if (this.#wasNear) {
      this.#wasNear = false
      this.#callbacks.onNearLeave?.()
    }
  }

  #resetPointer(): void {
    const pointerId = this.#pointerId
    if (pointerId !== null) {
      try {
        if (this.#target.hasPointerCapture(pointerId)) this.#target.releasePointerCapture(pointerId)
      } catch {
        /* ignore */
      }
    }
    this.#pointerId = null
    this.#dragging = false
  }

  readonly #invalidateRect = (): void => {
    this.#rectAt = 0
  }

  readonly #onEnter = (event: PointerEvent): void => {
    this.#getRect(true)
    this.#callbacks.onEnter?.()
    this.#updateHover(event)
  }

  readonly #onLeave = (event: PointerEvent): void => {
    this.#lastHoverX = null
    this.#callbacks.onLeave?.()
    this.#updateHover(event)
  }

  readonly #onPointerDown = (event: PointerEvent): void => {
    if (event.button !== 0 || !event.isPrimary) return
    event.preventDefault()
    this.#getRect(true)
    this.#pointerId = event.pointerId
    this.#downX = event.clientX
    this.#downY = event.clientY
    this.#lastX = event.clientX
    this.#lastY = event.clientY
    this.#dragging = false
    try {
      this.#target.setPointerCapture(event.pointerId)
    } catch {
      /* 某些环境不支持 pointer capture，window 监听仍可工作 */
    }
    this.#callbacks.onDown?.()
  }

  readonly #onWindowPointerMove = (event: PointerEvent): void => {
    if (this.#pointerId === null) {
      this.#updateHover(event)
      return
    }
    if (event.pointerId !== this.#pointerId) return
    event.preventDefault()
    const movedX = event.clientX - this.#downX
    const movedY = event.clientY - this.#downY
    if (!this.#dragging && Math.hypot(movedX, movedY) >= this.#threshold) {
      this.#dragging = true
      this.#lastHoverX = null
      this.#lastFacing = movedX < 0 ? 'left' : 'right'
      this.#getRect(true)
      this.#callbacks.onDragStart?.(this.#lastFacing)
    }
    if (this.#dragging) {
      const dx = event.clientX - this.#lastX
      const dy = event.clientY - this.#lastY
      if (dx !== 0 || dy !== 0) this.#callbacks.onDragMove?.({ dx, dy })
    }
    this.#lastX = event.clientX
    this.#lastY = event.clientY
  }

  readonly #onWindowUp = (event: PointerEvent): void => {
    if (this.#pointerId === null || event.pointerId !== this.#pointerId) return
    const wasDragging = this.#dragging
    this.#resetPointer()
    this.#getRect(true)
    if (wasDragging) {
      this.#lastClickAt = 0
      this.#callbacks.onDragEnd?.()
      this.#updateHover(event)
      return
    }
    this.#callbacks.onUp?.()
    const now = performance.now()
    if (this.#lastClickAt > 0 && now - this.#lastClickAt <= this.#doubleClickMs) {
      this.#lastClickAt = 0
      this.#callbacks.onDoubleClick?.()
    } else {
      this.#lastClickAt = now
      this.#callbacks.onClick?.()
    }
    this.#updateHover(event)
  }

  readonly #onWindowCancel = (event: PointerEvent | Event): void => {
    if (this.#pointerId === null) {
      this.#clearNear()
      return
    }
    if ('pointerId' in event && typeof event.pointerId === 'number' && event.pointerId !== this.#pointerId) return
    const wasDragging = this.#dragging
    this.#resetPointer()
    this.#callbacks.onUp?.()
    if (wasDragging) this.#callbacks.onDragEnd?.()
  }

  readonly #onDocPointerLeave = (): void => {
    this.#lastHoverX = null
    this.#clearNear()
  }

  #clearNear(): void {
    if (!this.#wasNear) return
    this.#wasNear = false
    this.#callbacks.onNearLeave?.()
  }

  readonly #preventDragStart = (event: DragEvent): void => {
    event.preventDefault()
  }
}
