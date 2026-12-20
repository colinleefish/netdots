<script setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {backend, call} from './wails.js'

const paused = ref(false)
const shape = ref('circle')
const cells = ref(Array.from({length: 9}, () => ({name: 'Empty', kind: '', state: 'u', value: ''})))
const square = computed(() => shape.value === 'square')
let timer

function occupied(slot) {
  return Boolean(slot?.name)
}
function lightState(slot, result) {
  if (!occupied(slot) || !slot.enabled || paused.value) return 'u'
  if (result?.state === 'healthy') return 'g'
  if (result?.state === 'slow') return 'y'
  if (result?.state === 'offline') return 'r'
  return 'u'
}
function outcomeText(result) {
  const error = result?.error || ''
  if (error === 'timeout' || /timeout|deadline exceeded/i.test(error)) return 'Timeout'
  if (error === 'reset' || /connection reset|forcibly closed/i.test(error)) return 'Reset'
  if (error) return error
  if (result?.state === 'offline') return 'Offline'
  return result.latencyMs + ' ms'
}
function valueText(slot, result) {
  if (!occupied(slot)) return ''
  if (!slot.enabled) return 'Disabled'
  if (result?.checkedAt) return outcomeText(result)
  if (paused.value || result?.state === 'paused') return 'Paused'
  if (result?.state === 'stopped') return 'Stopped'
  return 'Checking'
}
async function refresh() {
  const [config, snap, isPaused] = await Promise.all([backend('Load'), backend('Snapshot'), backend('Paused')])
  paused.value = Boolean(isPaused)
  shape.value = config.shape
  cells.value = config.slots.map((slot, i) => ({
    name: occupied(slot) ? slot.name : 'Empty',
    kind: occupied(slot) ? slot.kind : '',
    state: lightState(slot, snap[i]),
    value: valueText(slot, snap[i])
  }))
}
function openDashboard() {
  call('OpenDashboard').catch(console.error)
}
function quit() {
  call('Quit').catch(console.error)
}

onMounted(async () => {
  document.body.classList.add('tray')
  for (let i = 0; i < 20; i++) {
    try {
      await refresh()
      timer = setInterval(() => refresh().catch(console.error), 500)
      return
    } catch (err) {
      if (i === 19) throw err
      await new Promise(resolve => setTimeout(resolve, 100))
    }
  }
})
onUnmounted(() => {
  clearInterval(timer)
  document.body.classList.remove('tray')
})
</script>

<template>
  <div class="tray-panel" :class="{square}">
    <header>
      <span>status:</span>
      <strong>{{ paused ? 'paused' : 'running' }}</strong>
    </header>
    <div class="tray-grid" role="group" aria-label="Monitor positions">
      <div v-for="(cell, i) in cells" :key="i" class="tray-cell" :title="cell.name">
        <i class="light" :class="cell.state" aria-hidden="true"></i>
        <span>{{ cell.name }}</span>
        <small v-if="cell.value"><span v-if="cell.kind" class="kind">{{ cell.kind }}</span><span v-if="cell.kind" class="sep" aria-hidden="true">|</span>{{ cell.value }}</small>
      </div>
    </div>
    <nav>
      <button type="button" @click="openDashboard">Dashboard</button>
      <button type="button" @click="quit">Exit</button>
    </nav>
  </div>
</template>
