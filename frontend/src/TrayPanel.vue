<script setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {monitorRow} from './monitor.js'
import {useStatus} from './useStatus.js'
import {call} from './wails.js'

const paused = ref(false)
const shape = ref('circle')
const emptyCell = () => ({name: 'Empty', kind: '', state: 'u', value: ''})
const cells = ref(Array.from({length: 9}, emptyCell))

const square = computed(() => shape.value === 'square')
useStatus(({config, results, paused: isPaused}) => {
  paused.value = isPaused
  shape.value = config.shape
  cells.value = config.slots.map((slot, i) => monitorRow(slot, results[i], isPaused) ?? emptyCell())
})

function openDashboard() {
  call('OpenDashboard').catch(console.error)
}
function quit() {
  call('Quit').catch(console.error)
}

onMounted(() => {
  document.body.classList.add('tray')
})
onUnmounted(() => {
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
