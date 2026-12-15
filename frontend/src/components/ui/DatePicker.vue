<script setup lang="ts">
// Element Plus 日期 / 日期时间 / 范围选择器的唯一包装（M4）。
// 业务层禁止直接写 <el-date-picker>；主题变量映射集中在 styles/themes/<name>/element.css。
// 通过 v-bind="$attrs" 透传 type / format / value-format / placeholder / style 等原生属性，
// 仅统一接管 v-model（modelValue + update:modelValue）。
defineOptions({ inheritAttrs: false })

withDefaults(defineProps<{
  modelValue?: any
}>(), {
  modelValue: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: any]
}>()
</script>

<template>
  <el-date-picker
    v-bind="$attrs"
    :model-value="modelValue"
    @update:model-value="(v: any) => emit('update:modelValue', v)"
  />
</template>
