<script setup>
import {computed, onMounted, onUnmounted, reactive, ref, watch} from 'vue'
import {backend, call} from './wails.js'

const kinds = ['TCP', 'Ping', 'HTTPS']
const placeholders = {TCP: 'host:port', HTTPS: 'https://example.com', Ping: 'hostname or IP'}
const intervals = [1000, 5000, 10000, 30000, 60000]
const emptySlot = () => ({enabled: false, name: '', kind: '', target: '', intervalMs: 0, timeoutMs: 0, slowAboveMs: 0})

const page = ref('dashboard')
const paused = ref(false)
const saving = ref(false)
const config = reactive({slots: Array.from({length: 9}, emptySlot), shape: 'circle', launchAtLogin: false})
const slots = ref(Array(9).fill(null))
const dialog = ref(null)
const editing = ref(null)
const detail = ref('')
const detailLight = ref('u')
const testing = ref(false)
const notice = ref('')
const pageError = ref('')
const version = ref('')
const reorderStatus = ref('')
const dragFrom = ref(null)
const dropTo = ref(null)
const dragging = ref(false)
const ghost = ref(null)
let dragStart = null
let suppressClick = false
let editorHold = false
let testSeq = 0
const form = reactive({
  enabled: true,
  name: '',
  kind: 'TCP',
  target: '',
  intervalMs: 10000,
  timeoutMs: 4000,
  slowAboveMs: 250
})

const square = computed(() => config.shape === 'square')
const occupiedEditing = computed(() => editing.value !== null && occupied(config.slots[editing.value]))
const trayStates = computed(() => slots.value.map(row => !row || !row.enabled || paused.value ? 'u' : row.state).join(''))

function cloneConfig(next) {
  return JSON.parse(JSON.stringify(next))
}
function occupied(slot) {
  return Boolean(slot?.name)
}
function lightState(row, result) {
  if (!row || !row.enabled || paused.value) return 'u'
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
function resultLight(result) {
  if (result?.state === 'healthy') return 'g'
  if (result?.state === 'slow') return 'y'
  if (result?.state === 'offline') return 'r'
  return 'u'
}
function valueText(row, result) {
  if (!row) return 'Empty'
  if (!row.enabled) return 'Disabled'
  if (result?.checkedAt) return outcomeText(result)
  if (paused.value || result?.state === 'paused') return 'Paused'
  if (result?.state === 'stopped') return 'Stopped'
  return 'Checking'
}
function timingLabel(ms) {
  if (ms < 1000) return ms + ' ms'
  if (ms === 1000) return '1 second'
  return ms / 1000 + ' seconds'
}
function apply(next, snap, isPaused) {
  config.slots = next.slots
  config.shape = next.shape
  config.launchAtLogin = next.launchAtLogin
  paused.value = Boolean(isPaused)
  slots.value = config.slots.map((slot, i) => {
    if (!occupied(slot)) return null
    const result = snap[i] || {}
    return {
      enabled: slot.enabled,
      name: slot.name,
      kind: slot.kind,
      target: slot.target,
      intervalMs: slot.intervalMs,
      timeoutMs: slot.timeoutMs,
      slowAboveMs: slot.slowAboveMs,
      state: lightState(slot, result),
      value: valueText(slot, result),
      error: result.error || ''
    }
  })
  if (editing.value !== null && !editorHold && slots.value[editing.value] && !dialog.value?.contains(document.activeElement)) {
    showEditorStatus(slots.value[editing.value])
  }
}
function describe(row) {
  if (editing.value === null) return ''
  if (!row) return 'Slot ' + (editing.value + 1) + ' · Empty'
  return 'Slot ' + (editing.value + 1) + ' · ' + (row.enabled ? row.value : 'Disabled')
}
function showEditorStatus(row) {
  detail.value = describe(row)
  detailLight.value = !row || !row.enabled || paused.value ? 'u' : row.state
}
async function refresh() {
  if (saving.value || dragStart) return
  const [next, snap, isPaused] = await Promise.all([backend('Load'), backend('Snapshot'), backend('Paused')])
  apply(next, snap, isPaused)
}
async function persist(next) {
  saving.value = true
  try {
    await backend('Save', cloneConfig(next))
    saving.value = false
    await refresh()
  } catch (err) {
    saving.value = false
    throw err
  }
}
function fillForm(row) {
  form.enabled = row?.enabled ?? true
  form.name = row?.name || ''
  form.kind = row?.kind || 'TCP'
  form.target = row?.target || ''
  form.intervalMs = row?.intervalMs || 10000
  form.timeoutMs = row?.timeoutMs || 4000
  form.slowAboveMs = row?.slowAboveMs || 250
}
function openSlot(i) {
  editing.value = i
  editorHold = false
  fillForm(slots.value[i])
  showEditorStatus(slots.value[i])
  notice.value = ''
  dialog.value.showModal()
}
function closeSlot() {
  if (dialog.value?.open) dialog.value.close()
}
function onDialogClose() {
  editing.value = null
  editorHold = false
  testing.value = false
  testSeq++
}
function currentSlot() {
  return {
    enabled: form.enabled,
    name: form.name.trim(),
    kind: form.kind,
    target: form.target.trim(),
    intervalMs: Number(form.intervalMs),
    timeoutMs: Number(form.timeoutMs),
    slowAboveMs: Number(form.slowAboveMs)
  }
}
async function saveSlot() {
  const i = editing.value
  const next = cloneConfig({slots: config.slots, shape: config.shape, launchAtLogin: config.launchAtLogin})
  next.slots[i] = currentSlot()
  try {
    await persist(next)
    closeSlot()
  } catch (err) {
    notice.value = String(err?.message || err)
  }
}
async function clearSlot() {
  const i = editing.value
  const next = cloneConfig({slots: config.slots, shape: config.shape, launchAtLogin: config.launchAtLogin})
  next.slots[i] = emptySlot()
  try {
    await persist(next)
    closeSlot()
  } catch (err) {
    notice.value = String(err?.message || err)
  }
}
async function testSlot() {
  if (testing.value || editing.value === null) return
  const seq = ++testSeq
  const slotIndex = editing.value
  editorHold = true
  testing.value = true
  notice.value = ''
  detail.value = 'Slot ' + (slotIndex + 1) + ' · Checking'
  detailLight.value = 'u'
  await new Promise(resolve => setTimeout(resolve, 1000))
  if (seq !== testSeq || editing.value !== slotIndex) return
  try {
    const result = await backend('Test', currentSlot())
    if (seq !== testSeq || editing.value !== slotIndex) return
    detail.value = 'Slot ' + (slotIndex + 1) + ' · ' + outcomeText(result)
    detailLight.value = resultLight(result)
  } catch (err) {
    if (seq !== testSeq || editing.value !== slotIndex) return
    detail.value = String(err?.message || err)
    detailLight.value = 'r'
  } finally {
    if (seq === testSeq) testing.value = false
  }
}
async function togglePause() {
  pageError.value = ''
  try {
    await backend('Pause', !paused.value)
    await refresh()
  } catch (err) {
    pageError.value = String(err?.message || err)
  }
}
async function setShape(shape) {
  pageError.value = ''
  try {
    await persist({slots: config.slots, shape, launchAtLogin: config.launchAtLogin})
  } catch (err) {
    pageError.value = String(err?.message || err)
  }
}
async function setLogin(event) {
  pageError.value = ''
  try {
    await persist({slots: config.slots, shape: config.shape, launchAtLogin: event.target.checked})
  } catch (err) {
    event.target.checked = config.launchAtLogin
    pageError.value = String(err?.message || err)
  }
}
async function openPrivacy() {
  pageError.value = ''
  try {
    await backend('OpenPrivacy')
  } catch (err) {
    pageError.value = String(err?.message || err)
  }
}
async function openSupport() {
  pageError.value = ''
  try {
    await backend('OpenSupport')
  } catch (err) {
    pageError.value = String(err?.message || err)
  }
}
function slotName(i) {
  return slots.value[i]?.name || 'slot ' + (i + 1)
}
function resetDrag() {
  dragStart = null
  dragging.value = false
  dragFrom.value = null
  dropTo.value = null
  ghost.value = null
}
function slotAt(x, y) {
  const node = document.elementFromPoint(x, y)?.closest('[data-slot]')
  return node ? Number(node.dataset.slot) : null
}
function onSlotPointerDown(i, event) {
  if (event.button !== 0) return
  const box = event.currentTarget.getBoundingClientRect()
  dragStart = {
    i,
    x: event.clientX,
    y: event.clientY,
    id: event.pointerId,
    ox: event.clientX - box.left,
    oy: event.clientY - box.top,
    w: box.width,
    h: box.height
  }
  event.currentTarget.setPointerCapture(event.pointerId)
}
function onSlotPointerMove(event) {
  if (!dragStart || event.pointerId !== dragStart.id) return
  const dx = event.clientX - dragStart.x
  const dy = event.clientY - dragStart.y
  if (!dragging.value && dx * dx + dy * dy < 36) return
  dragging.value = true
  dragFrom.value = dragStart.i
  dropTo.value = slotAt(event.clientX, event.clientY)
  const row = slots.value[dragStart.i]
  ghost.value = {
    x: event.clientX,
    y: event.clientY,
    ox: dragStart.ox,
    oy: dragStart.oy,
    w: dragStart.w,
    h: dragStart.h,
    name: row?.name || '',
    kind: row?.kind || '',
    value: row?.value || '',
    state: row && row.enabled && !paused.value ? row.state : 'u',
    empty: !row
  }
}
async function onSlotPointerUp(event) {
  if (!dragStart || event.pointerId !== dragStart.id) return
  const from = dragStart.i
  const to = dragging.value ? slotAt(event.clientX, event.clientY) : null
  const moved = dragging.value
  resetDrag()
  if (!moved) return
  suppressClick = true
  if (to === null || to === from) return
  await swapSlots(from, to)
}
function onSlotPointerCancel(event) {
  if (!dragStart || event.pointerId !== dragStart.id) return
  if (dragging.value) suppressClick = true
  resetDrag()
}
function onSlotClick(i) {
  if (suppressClick) {
    suppressClick = false
    return
  }
  openSlot(i)
}
async function swapSlots(a, b) {
  if (a === b || saving.value) return
  const next = cloneConfig({slots: config.slots, shape: config.shape, launchAtLogin: config.launchAtLogin})
  const left = slotName(a)
  const right = slotName(b)
  ;[next.slots[a], next.slots[b]] = [next.slots[b], next.slots[a]]
  pageError.value = ''
  try {
    await persist(next)
    reorderStatus.value = ''
    reorderStatus.value = 'Swapped ' + left + ' and ' + right
  } catch (err) {
    pageError.value = String(err?.message || err)
  }
}
async function onSlotKey(i, event) {
  if (event.key === 'Escape') {
    if (dragStart) {
      suppressClick = dragging.value
      resetDrag()
      return
    }
  }
  if (!event.altKey) return
  const step = {ArrowLeft: -1, ArrowRight: 1, ArrowUp: -3, ArrowDown: 3}[event.key]
  if (!step) return
  const next = i + step
  if (next < 0 || next > 8) return
  if ((event.key === 'ArrowLeft' && i % 3 === 0) || (event.key === 'ArrowRight' && i % 3 === 2)) return
  event.preventDefault()
  await swapSlots(i, next)
}
function outside(event, node) {
  const box = node.getBoundingClientRect()
  return event.clientX < box.left || event.clientX > box.right || event.clientY < box.top || event.clientY > box.bottom
}
function bindLightDismiss(node) {
  if ('closedBy' in HTMLDialogElement.prototype) return
  let pressedOutside = false
  node.addEventListener('pointerdown', event => { pressedOutside = outside(event, node) })
  node.addEventListener('pointerup', event => { if (pressedOutside && outside(event, node)) node.close() })
}

watch([trayStates, square], ([states, isSquare]) => {
  call('Preview', states, isSquare).catch(console.error)
})

let timer
onMounted(async () => {
  bindLightDismiss(dialog.value)
  window.wails?.Events?.On('show-page', event => {
    const next = event?.data
    if (next === 'dashboard' || next === 'settings') page.value = next
  })
  for (let i = 0; i < 20; i++) {
    try {
      version.value = await backend('Version')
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
  testSeq++
})
</script>

<template>
  <div class="shell" :class="{square}">
    <aside>
      <h1><span class="logo" aria-hidden="true"><i v-for="n in 9" :key="n"></i></span>NetDots</h1>
      <nav>
        <button type="button" :aria-current="page === 'dashboard' ? 'page' : undefined" @click="page = 'dashboard'">
          <svg aria-hidden="true" viewBox="0 0 20 20"><rect x="2" y="2" width="6" height="6"/><rect x="12" y="2" width="6" height="6"/><rect x="2" y="12" width="6" height="6"/><rect x="12" y="12" width="6" height="6"/></svg>
          Dashboard
        </button>
        <button type="button" :aria-current="page === 'settings' ? 'page' : undefined" @click="page = 'settings'">
          <svg aria-hidden="true" viewBox="0 0 20 20"><path d="M2 4h16M2 10h16M2 16h16"/><circle cx="6" cy="4" r="2"/><circle cx="14" cy="10" r="2"/><circle cx="6" cy="16" r="2"/></svg>
          Settings
        </button>
      </nav>
      <div class="foot">
        <p v-if="pageError" id="page-error" role="status">{{ pageError }}</p>
        <button id="pause" type="button" @click="togglePause">
          <svg v-if="paused" aria-hidden="true" viewBox="0 0 20 20"><path d="M6.2 4.4v11.2L16 10z"/></svg>
          <svg v-else aria-hidden="true" viewBox="0 0 20 20"><rect x="5" y="4" width="3.4" height="12" rx="0.8"/><rect x="11.6" y="4" width="3.4" height="12" rx="0.8"/></svg>
          {{ paused ? 'Resume checks' : 'Pause checks' }}
        </button>
        <p v-if="version" class="version">{{ version }}</p>
      </div>
    </aside>

    <main v-if="page === 'dashboard'">
      <h2>Dashboard</h2>
      <p id="grid-hint">Click to edit, drag to swap</p>
      <div id="grid" role="group" aria-label="Monitor positions" aria-describedby="grid-hint" :class="{dragging}">
        <div
          v-for="(row, i) in slots"
          :key="i"
          class="cell"
          :class="{source: dragFrom === i, drop: dropTo === i && dragFrom !== i}"
          :data-slot="i"
        >
          <button
            type="button"
            :class="{empty: !row}"
            :aria-label="row ? row.name + ', ' + row.kind + ', ' + row.value : 'Add monitor in slot ' + (i + 1)"
            @pointerdown="onSlotPointerDown(i, $event)"
            @pointermove="onSlotPointerMove"
            @pointerup="onSlotPointerUp"
            @pointercancel="onSlotPointerCancel"
            @lostpointercapture="onSlotPointerCancel"
            @click="onSlotClick(i)"
            @keydown="onSlotKey(i, $event)"
          >
            <i class="light" :class="row && row.enabled && !paused ? row.state : 'u'"></i>
            <span v-if="row" class="name">{{ row.name }}</span>
            <small v-if="row"><span class="kind">{{ row.kind }}</span><span class="sep" aria-hidden="true">|</span>{{ row.value }}</small>
          </button>
        </div>
      </div>
      <p id="reorder-status" class="visually-hidden" role="status">{{ reorderStatus }}</p>
      <div
        v-if="ghost"
        class="drag-ghost"
        :class="{empty: ghost.empty}"
        aria-hidden="true"
        :style="{left: ghost.x - ghost.ox + 'px', top: ghost.y - ghost.oy + 'px', width: ghost.w + 'px', height: ghost.h + 'px'}"
      >
        <i class="light" :class="ghost.state"></i>
        <span v-if="ghost.name" class="name">{{ ghost.name }}</span>
        <small v-if="ghost.name"><span class="kind">{{ ghost.kind }}</span><span class="sep" aria-hidden="true">|</span>{{ ghost.value }}</small>
      </div>
    </main>

    <section v-else>
      <h2>Settings</h2>
      <h3>Appearance</h3>
      <div class="choices">
        <button type="button" :aria-pressed="!square" @click="setShape('circle')">
          <span class="sample">
            <i v-for="(row, i) in slots" :key="i" class="light" :class="row && row.enabled && !paused ? row.state : ''"></i>
          </span>
          Circle
        </button>
        <button type="button" :aria-pressed="square" @click="setShape('square')">
          <span class="sample">
            <i v-for="(row, i) in slots" :key="i" class="light" :class="row && row.enabled && !paused ? row.state : ''"></i>
          </span>
          Square
        </button>
      </div>
      <h3>Startup</h3>
      <label class="group">Launch at login<input type="checkbox" role="switch" :checked="config.launchAtLogin" @change="setLogin"></label>
      <h3>About</h3>
      <div class="about">
        <button type="button" @click="openPrivacy">Privacy Policy</button>
        <button type="button" @click="openSupport">Support</button>
      </div>
    </section>

    <dialog ref="dialog" closedby="any" aria-labelledby="slot-title" @close="onDialogClose">
      <form @submit.prevent="saveSlot">
        <header>
          <h1 id="slot-title">{{ form.name || 'New monitor' }}</h1>
          <button type="button" class="icon" aria-label="Close" @click="closeSlot">×</button>
        </header>
        <p id="detail" role="status" :aria-busy="testing ? 'true' : undefined">
          <i class="light" :class="detailLight" aria-hidden="true"></i>
          <span>{{ detail }}</span>
        </p>
        <p v-if="notice" id="notice" role="status">{{ notice }}</p>
        <div class="group">
          <label>Enabled<input v-model="form.enabled" type="checkbox" role="switch"></label>
          <label>Name<input v-model="form.name" required maxlength="24" placeholder="Monitor name" autofocus></label>
          <div class="row">Check type
            <div class="segment">
              <label v-for="kind in kinds" :key="kind"><input v-model="form.kind" type="radio" :value="kind">{{ kind }}</label>
            </div>
          </div>
          <label>Target<input class="mono" v-model="form.target" required autocomplete="off" spellcheck="false" :placeholder="placeholders[form.kind]"></label>
        </div>
        <div class="group">
          <label>Check interval
            <select v-model.number="form.intervalMs">
              <option v-for="ms in intervals" :key="ms" :value="ms">{{ timingLabel(ms) }}</option>
            </select>
          </label>
          <label>Timeout
            <span class="unit">
              <input v-model.number="form.timeoutMs" type="number" inputmode="numeric" min="1" max="300000" step="1" required>
              <span>ms</span>
            </span>
          </label>
          <label>Slow above
            <span class="unit">
              <input v-model.number="form.slowAboveMs" type="number" inputmode="numeric" min="1" :max="form.timeoutMs || 300000" step="1" required>
              <span>ms</span>
            </span>
          </label>
        </div>
        <footer>
          <button type="button" :disabled="testing" @click="testSlot">Test</button>
          <button v-if="occupiedEditing" type="button" id="remove" @click="clearSlot">Remove</button>
          <button type="button" id="cancel" @click="closeSlot">Cancel</button>
          <button class="primary">Save</button>
        </footer>
      </form>
    </dialog>
  </div>
</template>
