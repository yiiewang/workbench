// 每秒推进一次的「当前时间」：运行中的步骤用它本地计算已用时长。
// 长步骤（llm 联网检索 + 长文生成）服务端只在开始/结束时落快照，
// 只靠 SSE 会看起来静止；本地走秒能给到"还在跑"的直观反馈。
import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

export function useNow(active: () => boolean, intervalMs = 1000): Ref<number> {
  const now = ref(Date.now())
  let timer: number | undefined
  const stop = () => {
    if (timer !== undefined) {
      clearInterval(timer)
      timer = undefined
    }
  }
  watch(active, (on) => {
    if (!on) {
      stop()
      return
    }
    now.value = Date.now()
    if (timer === undefined) {
      timer = window.setInterval(() => { now.value = Date.now() }, intervalMs)
    }
  }, { immediate: true })
  onBeforeUnmount(stop)
  return now
}
