// 阶段 8.2：UI 世界几何快照类型与不可变纯数据工具。
// 快照脱离 DOM：不含 Element/Node/DOMRect/文本/业务属性/URL/params/滚动历史。

import type { UIWorldRect, UIWorldRegion } from './UIWorldRegion'

export const UIWORLD_SCHEMA_VERSION = 1 as const

export interface UIWorldViewport {
  readonly width: number
  readonly height: number
}

/** 严格最小只读快照：字段与阶段 8.2 任务书一致。 */
export interface UIWorldSnapshot {
  readonly schemaVersion: number
  readonly revision: number
  readonly pageEpoch: number
  readonly capturedAt: number
  readonly viewport: UIWorldViewport
  readonly contentArea: UIWorldRect | null
  readonly contentScrollMoved: boolean
  readonly regions: UIWorldRegion[]
}

/** 窄只读接口：消费者只能获得当前最新不可变快照，无法修改内部状态。 */
export interface UIWorldGeometryReadPort {
  getSnapshot(): UIWorldSnapshot | null
}

function freezeRect(rect: UIWorldRect): UIWorldRect {
  return Object.freeze({
    x: rect.x,
    y: rect.y,
    width: rect.width,
    height: rect.height,
  })
}

function freezeRegion(region: UIWorldRegion): UIWorldRegion {
  return Object.freeze({
    regionId: region.regionId,
    kind: region.kind,
    rect: freezeRect(region.rect),
    clipState: region.clipState,
  })
}

/** 深冻结纯数据快照，确保外部不可修改内部快照对象。 */
export function freezeUIWorldSnapshot(snapshot: UIWorldSnapshot): UIWorldSnapshot {
  const regions = Object.freeze(snapshot.regions.map((region) => freezeRegion(region))) as unknown as UIWorldRegion[]
  return Object.freeze({
    schemaVersion: snapshot.schemaVersion,
    revision: snapshot.revision,
    pageEpoch: snapshot.pageEpoch,
    capturedAt: snapshot.capturedAt,
    viewport: Object.freeze({
      width: snapshot.viewport.width,
      height: snapshot.viewport.height,
    }),
    contentArea: snapshot.contentArea ? freezeRect(snapshot.contentArea) : null,
    contentScrollMoved: snapshot.contentScrollMoved === true,
    regions,
  })
}
