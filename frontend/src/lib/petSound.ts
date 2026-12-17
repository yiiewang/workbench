// 桌宠音效：纯 Web Audio 合成短促猫叫（无需音频资源文件）。
// 浏览器要求用户手势后播放；调用方在 click / 双击等手势里触发。
// 静音或重复触发时主动停止上一段合成音，避免重叠/静音后仍有尾音。
let audioCtx: AudioContext | null = null
let activeMeow: { osc: OscillatorNode; gain: GainNode; filter: BiquadFilterNode } | null = null

function ctx(): AudioContext | null {
  if (typeof window === 'undefined') return null
  const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!AC) return null
  if (!audioCtx) {
    try {
      audioCtx = new AC()
    } catch {
      return null
    }
  }
  return audioCtx
}

function disposeNodes(target: { osc: OscillatorNode; gain: GainNode; filter: BiquadFilterNode }): void {
  try {
    target.osc.disconnect()
    target.filter.disconnect()
    target.gain.disconnect()
  } catch {
    /* 已断开时忽略 */
  }
}

/** 立即停止当前仍在播放的猫叫（静音、关闭宠物、组件卸载时调用） */
export function stopMeow(): void {
  const current = activeMeow
  if (!current) return
  activeMeow = null
  try {
    const now = audioCtx ? audioCtx.currentTime : 0
    current.gain.gain.cancelScheduledValues(now)
    current.gain.gain.setValueAtTime(0.0001, now)
    current.osc.stop(now)
  } catch {
    /* 节点已结束或未启动时忽略 */
  }
  disposeNodes(current)
}

/** 播放一声猫叫（muted 时立即静音并停止已有音效） */
export function playMeow(muted = false) {
  if (muted) {
    stopMeow()
    return
  }
  const ac = ctx()
  if (!ac) return
  try {
    stopMeow()
    if (ac.state === 'suspended') void ac.resume()
    const now = ac.currentTime
    const dur = 0.34
    const osc = ac.createOscillator()
    const gain = ac.createGain()
    const filter = ac.createBiquadFilter()
    osc.type = 'triangle'
    filter.type = 'bandpass'
    filter.frequency.setValueAtTime(1100, now)
    filter.Q.setValueAtTime(1.6, now)
    // 喵：先升后降的音高曲线（约 650 → 1050 → 620Hz）
    osc.frequency.setValueAtTime(640, now)
    osc.frequency.exponentialRampToValueAtTime(1020, now + 0.09)
    osc.frequency.exponentialRampToValueAtTime(760, now + 0.2)
    osc.frequency.exponentialRampToValueAtTime(600, now + dur)
    gain.gain.setValueAtTime(0.0001, now)
    gain.gain.exponentialRampToValueAtTime(0.16, now + 0.03)
    gain.gain.exponentialRampToValueAtTime(0.0001, now + dur)
    osc.connect(filter)
    filter.connect(gain)
    gain.connect(ac.destination)
    activeMeow = { osc, gain, filter }
    osc.onended = () => {
      if (activeMeow && activeMeow.osc === osc) activeMeow = null
      disposeNodes({ osc, gain, filter })
    }
    osc.start(now)
    osc.stop(now + dur + 0.02)
  } catch {
    activeMeow = null
    /* 音频初始化失败时忽略 */
  }
}
