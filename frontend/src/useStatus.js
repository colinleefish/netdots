import {onMounted, onUnmounted} from 'vue'
import {backend} from './wails.js'

// Avoid overlapping polls and discard replies superseded by a manual refresh.
export function useStatus(apply, busy = () => false) {
  let timer
  let sequence = 0
  let stopped = false

  async function refresh() {
    if (stopped || busy()) return
    const request = ++sequence
    const status = await backend('Status')
    if (request === sequence && !stopped && !busy()) apply(status)
  }

  async function poll() {
    try {
      await refresh()
    } catch (err) {
      console.error(err)
    } finally {
      if (!stopped) timer = setTimeout(poll, 500)
    }
  }

  onMounted(poll)
  onUnmounted(() => {
    stopped = true
    clearTimeout(timer)
  })
  return refresh
}
