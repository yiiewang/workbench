// Sprite Pet / Codex 8×9 雪碧图契约适配器：
// - 图集严格 1536×1872（8 列 × 9 行，单格 192×208）
// - 保留每行非均匀帧时长
// 仅作为“格式兼容层”，不包含也不下载任何 Sprite Pet 宠物素材；
// 素材授权与本地使用边界见 frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md 与项目 README。
import type { Pet2DClipDefinition, Pet2DManifest } from './types'

export const CODEX_ATLAS = {
  width: 1536,
  height: 1872,
  columns: 8,
  rows: 9,
  frameWidth: 192,
  frameHeight: 208,
} as const

export const CODEX_ROW_DURATIONS = {
  idle: { row: 0, durationsMs: [280, 110, 110, 140, 140, 320] },
  'running-right': { row: 1, durationsMs: [120, 120, 120, 120, 120, 120, 120, 220] },
  'running-left': { row: 2, durationsMs: [120, 120, 120, 120, 120, 120, 120, 220] },
  waving: { row: 3, durationsMs: [140, 140, 140, 280] },
  jumping: { row: 4, durationsMs: [140, 140, 140, 140, 280] },
  failed: { row: 5, durationsMs: [140, 140, 140, 140, 140, 140, 140, 240] },
  waiting: { row: 6, durationsMs: [150, 150, 150, 150, 150, 260] },
  running: { row: 7, durationsMs: [120, 120, 120, 120, 120, 220] },
  review: { row: 8, durationsMs: [150, 150, 150, 150, 150, 280] },
} as const satisfies Record<string, { row: number; durationsMs: readonly number[] }>

export type CodexRowKey = keyof typeof CODEX_ROW_DURATIONS

export interface CodexPackManifest {
  id: string
  displayName: string
  description?: string
  /** 8×9 图集相对清单的路径（本地文件加载时可为占位值） */
  spritesheetPath?: string
  kind?: string
}

/** 将 8×9 Codex 图集映射到 Workbench 语义 Clip（只映射真实存在的行，不伪造动作）。 */
const CODEX_TO_PET2D_CLIPS: Array<{
  key: string
  rowKey: CodexRowKey
  loop: boolean
  speed?: number
  fallback?: string
}> = [
  { key: 'idle', rowKey: 'idle', loop: true },
  { key: 'walk', rowKey: 'running', loop: true },
  // running-right 为朝右素材；默认朝向 right，朝左时由渲染器水平翻转
  { key: 'run', rowKey: 'running-right', loop: true },
  { key: 'jump', rowKey: 'jumping', loop: false, fallback: 'idle' },
  { key: 'sit', rowKey: 'waiting', loop: true },
  // 8×9 契约没有独立 sleep 行：用慢速 idle 语义降级（与 Sprite Pet 默认映射一致）
  { key: 'sleep', rowKey: 'idle', loop: true, speed: 0.5 },
  { key: 'stretch', rowKey: 'review', loop: false, fallback: 'idle' },
  { key: 'groom', rowKey: 'review', loop: true },
  { key: 'look', rowKey: 'waiting', loop: true, speed: 0.8 },
  { key: 'paw', rowKey: 'waving', loop: false, fallback: 'idle' },
]

export function validateCodexAtlasDimensions(width: number, height: number): void {
  if (width !== CODEX_ATLAS.width) {
    throw new RangeError(`8×9 图集宽度必须为 ${CODEX_ATLAS.width}px，实际为 ${width}px`)
  }
  if (height !== CODEX_ATLAS.height) {
    throw new RangeError(`8×9 图集高度必须为 ${CODEX_ATLAS.height}px，实际为 ${height}px`)
  }
}

export function parseCodexManifest(value: unknown): CodexPackManifest {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    throw new TypeError('8×9 宠物清单必须是 JSON 对象')
  }
  const raw = value as Record<string, unknown>
  const id = raw.id
  const displayName = raw.displayName
  if (typeof id !== 'string' || !id.trim()) throw new TypeError('8×9 清单缺少非空 id')
  if (typeof displayName !== 'string' || !displayName.trim()) throw new TypeError('8×9 清单缺少非空 displayName')
  if (raw.description !== undefined && typeof raw.description !== 'string') {
    throw new TypeError('8×9 清单 description 必须为字符串')
  }
  if (raw.spritesheetPath !== undefined && typeof raw.spritesheetPath !== 'string') {
    throw new TypeError('8×9 清单 spritesheetPath 必须为字符串')
  }
  return {
    id: id.trim(),
    displayName: displayName.trim(),
    ...(typeof raw.description === 'string' ? { description: raw.description } : {}),
    ...(typeof raw.spritesheetPath === 'string' ? { spritesheetPath: raw.spritesheetPath } : {}),
    ...(typeof raw.kind === 'string' ? { kind: raw.kind } : {}),
  }
}

/**
 * 把 Codex/Sprite Pet 8×9 清单适配成 Workbench Pet2DManifest。
 * 所有 Clip 共用同一张 spritesheet 图片（file 为图集逻辑文件名，由加载器提供映射）。
 */
export function adaptCodexAtlasToPet2D(
  base: CodexPackManifest,
  imageWidth: number,
  imageHeight: number,
  file = 'spritesheet.webp',
): Pet2DManifest {
  validateCodexAtlasDimensions(imageWidth, imageHeight)
  const clips: Record<string, Pet2DClipDefinition> = {}
  for (const mapping of CODEX_TO_PET2D_CLIPS) {
    const rowDef = CODEX_ROW_DURATIONS[mapping.rowKey]
    clips[mapping.key] = {
      file,
      frames: rowDef.durationsMs.length,
      cols: CODEX_ATLAS.columns,
      rows: CODEX_ATLAS.rows,
      row: rowDef.row,
      durations: [...rowDef.durationsMs],
      loop: mapping.loop,
      ...(mapping.speed === undefined ? {} : { speed: mapping.speed }),
      ...(mapping.fallback === undefined ? {} : { fallback: mapping.fallback }),
    }
  }
  return {
    version: 1,
    id: base.id,
    displayName: base.displayName,
    ...(base.description ? { description: base.description } : {}),
    source: 'Sprite Pet / Codex 8×9 宠物包（仅本地开发验证，不随项目分发）',
    license: '非 MIT 第三方素材；仅限本地非公开开发验证，不得提交/发布/分发/商用，正式发布前替换为原创素材',
    frameSize: [CODEX_ATLAS.frameWidth, CODEX_ATLAS.frameHeight],
    defaultFacing: 'right',
    aliases: {
      think: 'look',
      drag: 'sit',
      thrown: 'jump',
      click: 'paw',
      touch: 'paw',
      puff: 'idle',
      pounce: 'jump',
      crouch: 'sleep',
      bump: 'stretch',
    },
    clips,
  }
}
