// 消息列表 stick-to-bottom：流式增量默认跟随底部，用户上滚即暂停、滚回底部恢复。
// 程序拉底自身也会触发 scroll 事件，不能用「程序滚动后 N ms 内忽略事件」来区分：
// 流式增量频率高于窗口时窗口一直开着，用户的滚动事件被全部吞掉，
// 表现为生成过程中完全滚不动。改用滚动方向判定，不依赖时间：
// 贴底就恢复跟随，只有 scrollTop 减小（用户主动向上离开底部）才暂停。
import { ref, nextTick, type Ref } from 'vue'

/** 距底多少 px 内视为贴底 */
const STICK_THRESHOLD = 40

export function useStickyScroll(el: Ref<HTMLElement | null>) {
  const stickBottom = ref(true)
  // 上一次 scrollTop；null = 还没收到过 scroll 事件
  let lastTop: number | null = null

  /** scroll 事件入口：按位置与滚动方向更新跟随状态 */
  function onStickScroll() {
    const node = el.value
    if (!node) return
    const top = node.scrollTop
    const atBottom = node.scrollHeight - top - node.clientHeight < STICK_THRESHOLD
    if (atBottom) {
      stickBottom.value = true
    } else if (lastTop === null || top < lastTop) {
      // 首帧就不在底部、或向上滚动离开底部：视为用户主动离开，暂停跟随。
      // 程序拉底是 scrollTop 增大，内容增长是 scrollTop 不变，都不会误判。
      stickBottom.value = false
    }
    lastTop = top
  }

  /** force=true 无条件拉底（发消息 / 载入会话 / 流结束） */
  async function scrollToBottom(force = false) {
    await nextTick()
    const node = el.value
    if (!node) return
    if (!force && !stickBottom.value) return
    stickBottom.value = true // 强制拉底场景恢复跟随
    lastTop = node.scrollHeight - node.clientHeight
    node.scrollTop = node.scrollHeight
  }

  return { stickBottom, onStickScroll, scrollToBottom }
}
