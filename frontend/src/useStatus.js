import {onMounted, onUnmounted, watch} from 'vue'
import {backend} from './wails.js'

// A focus or save response can arrive after a newer push from Go.
export function useStatus(apply, busy = () => false) {
  let sequence = -1
  let stopped = false
  let unsubscribe
  let pending

  function receive(status) {
    if (stopped || status.sequence <= sequence) return
    sequence = status.sequence
    pending = status
    flush()
  }

  function flush() {
    if (pending && !busy()) {
      const status = pending
      pending = undefined
      apply(status)
    }
  }

  async function refresh() {
    receive(await backend('Status'))
  }

  function sync() {
    refresh().catch(console.error)
  }

  watch(busy, flush, {flush: 'sync'})
  onMounted(() => {
    unsubscribe = window.wails.Events?.On('monitor-status', event => receive(event.data))
    window.addEventListener('focus', sync)
    sync()
  })
  onUnmounted(() => {
    stopped = true
    unsubscribe?.()
    window.removeEventListener('focus', sync)
  })
  return refresh
}
