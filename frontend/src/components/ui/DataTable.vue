<script setup lang="ts">
// 数据表格：收编 .data-card / .data-table / .data-row / .data-detail / .data-empty 骨架。
// 列由 columns 声明；单元格默认取 row[key]，可用具名插槽 cell-<key> 自定义；
// activeKey 命中的行高亮，并渲染 detail 插槽（展开行）。
import Spinner from './Spinner.vue'

type DataColumn = {
  key: string
  label: string
  width?: string
  /** 应用到 th / td 的类名（如列宽 / 对齐辅助类） */
  class?: string
  align?: 'left' | 'center' | 'right'
  /** 等宽字体列（时间 / 耗时 / 渠道） */
  mono?: boolean
}

const props = withDefaults(defineProps<{
  columns: DataColumn[]
  rows: Record<string, any>[]
  /** 行 key 字段名或函数；缺省按索引 */
  rowKey?: string | ((row: Record<string, any>, index: number) => string | number)
  /** 当前展开 / 高亮的行 key */
  activeKey?: string | number | null
  clickable?: boolean
  /** 行附加类名（如未读加粗、状态色）；字符串或 (row, index) => string */
  rowClass?: string | ((row: Record<string, any>, index: number) => string)
  loading?: boolean
  loadingText?: string
  emptyText?: string
  emptyHint?: string
}>(), {
  rowKey: undefined,
  activeKey: null,
  clickable: false,
  rowClass: undefined,
  loading: false,
  loadingText: '加载中…',
  emptyText: '暂无数据',
  emptyHint: '',
})

const emit = defineEmits<{
  'row-click': [row: Record<string, any>, index: number]
}>()

function keyOf(row: Record<string, any>, index: number): string | number {
  if (typeof props.rowKey === 'function') return props.rowKey(row, index)
  if (typeof props.rowKey === 'string') return row[props.rowKey] ?? index
  return index
}

function isActive(row: Record<string, any>, index: number): boolean {
  return props.activeKey !== null && props.activeKey !== undefined && keyOf(row, index) === props.activeKey
}

function rowClassOf(row: Record<string, any>, index: number): string {
  if (typeof props.rowClass === 'function') return props.rowClass(row, index)
  return props.rowClass || ''
}

function cellText(row: Record<string, any>, key: string): string {
  const v = row[key]
  if (v === undefined || v === null || v === '') return '—'
  return String(v)
}
</script>

<template>
  <div class="ui-data-card">
    <table class="ui-data-table">
      <colgroup>
        <col v-for="c in columns" :key="c.key" :style="c.width ? { width: c.width } : undefined">
      </colgroup>
      <thead>
        <tr>
          <th
            v-for="c in columns"
            :key="c.key"
            :class="c.class"
            :style="c.align ? { textAlign: c.align } : undefined"
          >{{ c.label }}</th>
        </tr>
      </thead>
      <tbody>
        <template v-for="(row, i) in rows" :key="keyOf(row, i)">
          <tr
            class="ui-data-row"
            :class="[{ clickable, open: isActive(row, i) }, rowClassOf(row, i)]"
            @click="emit('row-click', row, i)"
          >
            <td
              v-for="c in columns"
              :key="c.key"
              :class="[c.class, { mono: c.mono }]"
              :style="c.align ? { textAlign: c.align } : undefined"
            >
              <slot :name="`cell-${c.key}`" :row="row" :value="row[c.key]" :index="i">
                {{ cellText(row, c.key) }}
              </slot>
            </td>
          </tr>
          <tr v-if="isActive(row, i) && $slots.detail" class="ui-data-detail">
            <td :colspan="columns.length">
              <slot name="detail" :row="row" :index="i" />
            </td>
          </tr>
        </template>
        <tr v-if="loading && !rows.length">
          <td :colspan="columns.length" class="ui-data-empty">
            <span class="ui-data-loading"><Spinner size="sm" /> {{ loadingText }}</span>
          </td>
        </tr>
        <tr v-else-if="!rows.length">
          <td :colspan="columns.length" class="ui-data-empty">
            <slot name="empty">
              {{ emptyText }}
              <br v-if="emptyHint"><span v-if="emptyHint" class="ui-data-empty-hint">{{ emptyHint }}</span>
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.ui-data-card {
  width: 100%;
  min-width: 0;
  min-height: 0;
  overflow: auto;
  border: 1px solid var(--c-border);
  border-radius: var(--r-xl);
  background: var(--c-bg-raised);
}
.ui-data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--fs-1);
  table-layout: fixed;
}
.ui-data-table th {
  position: sticky;
  top: 0;
  z-index: var(--z-local-1);
  padding: var(--sp-2) var(--sp-3);
  text-align: left;
  font-weight: var(--fw-semibold);
  color: var(--c-text-mute);
  background: var(--c-bg-raised);
  border-bottom: 1px solid var(--c-border);
  white-space: nowrap;
}
.ui-data-table td {
  padding: var(--sp-2) var(--sp-3);
  border-bottom: 1px solid var(--c-border-soft);
  color: var(--c-text);
  vertical-align: middle;
}
.ui-data-row.clickable {
  cursor: pointer;
}
.ui-data-row.clickable:hover td {
  background: color-mix(in srgb, var(--c-text) 3%, transparent);
}
.ui-data-row.open td {
  background: color-mix(in srgb, var(--c-text) 5%, transparent);
}
.ui-data-detail td {
  padding: 0 var(--sp-3) var(--sp-2);
}
.ui-data-table td.mono {
  font-family: var(--font-mono);
  font-size: var(--fs-1);
  color: var(--c-text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.ui-data-empty {
  text-align: center;
  padding: var(--sp-8) 0;
  color: var(--c-text-mute);
  line-height: 1.9;
}
.ui-data-empty-hint {
  font-size: var(--fs-1);
  opacity: .8;
}
.ui-data-loading {
  display: inline-flex;
  align-items: center;
  gap: var(--sp-2);
}
</style>
