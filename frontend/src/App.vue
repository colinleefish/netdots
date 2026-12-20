<script setup>
import {computed, nextTick, onMounted, onUnmounted, reactive, ref, watch} from 'vue'
import {backend, call} from './wails.js'
import {monitorRow, occupied, outcomeText, resultLight} from './monitor.js'
import {useSlotDrag} from './useSlotDrag.js'
import {useStatus} from './useStatus.js'

const kinds = ['PING', 'TCP', 'HTTP']
const placeholders = {TCP: 'host:port', HTTP: 'https://example.com', PING: 'hostname or IP'}
const targetErrors = {
  TCP: 'Expected host:port.',
  PING: 'Expected hostname or IP without port.',
  HTTP: 'Expected an HTTP or HTTPS URL without credentials.'
}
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
const detailBad = ref(false)
const targetShake = ref(false)
const testing = ref(false)
const pageError = ref('')
const version = ref('')
const reorderStatus = ref('')
let editorHold = false
let testSeq = 0
let restoreTimer = 0
let statusBeforeError = null
let holdBeforeError = false
let fillingForm = false
const targetDrafts = {}
const newSlot = ref(null)
const form = reactive(emptySlot())

const square = computed(() => config.shape === 'square')
const occupiedEditing = computed(() => editing.value !== null && occupied(config.slots[editing.value]))
const trayStates = computed(() => slots.value.map(row => row?.state ?? 'u').join(''))
const {
  displaySlots, dragFrom, dropTo, dragging, pressed, ghost, swapGhost,
  onSlotPointerDown, onSlotPointerMove, onSlotPointerUp, onSlotPointerCancel, onSlotClick, onSlotKey
} = useSlotDrag(slots, openSlot, swapSlots)
const refresh = useStatus(apply, () => saving.value || pressed.value)

function cloneConfig(next) {
  return JSON.parse(JSON.stringify(next))
}
function timingLabel(ms) {
  if (ms < 1000) return ms + ' ms'
  if (ms === 1000) return '1 second'
  return ms / 1000 + ' seconds'
}
function apply({config: next, results, paused: isPaused}) {
  if (!newSlot.value) {
    backend('EditorDefaults').then(defaults => { newSlot.value = defaults }).catch(console.error)
  }
  if (!version.value) backend('Version').then(v => { version.value = v }).catch(console.error)
  config.slots = next.slots
  config.shape = next.shape
  config.launchAtLogin = next.launchAtLogin
  paused.value = Boolean(isPaused)
  slots.value = config.slots.map((slot, i) => monitorRow(slot, results[i], isPaused))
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
  detailLight.value = row?.state ?? 'u'
  detailBad.value = false
}
function editorErrorText(err, kind) {
  const raw = String(err?.message || err).replace(/^slot \d+:\s*/i, '').trim()
  if (targetErrors[kind] && /^(expected |invalid port|unsupported check)/i.test(raw)) return targetErrors[kind]
  return raw
}
function rememberEditorStatus() {
  if (statusBeforeError) return
  statusBeforeError = {text: detail.value, light: detailLight.value}
  holdBeforeError = editorHold
}
function clearEditorErrorTimer() {
  if (!restoreTimer) return
  clearTimeout(restoreTimer)
  restoreTimer = 0
}
function restoreEditorStatus() {
  restoreTimer = 0
  if (editing.value === null) return
  if (statusBeforeError) {
    detail.value = statusBeforeError.text
    detailLight.value = statusBeforeError.light
  } else {
    showEditorStatus(slots.value[editing.value])
  }
  detailBad.value = false
  editorHold = holdBeforeError
  statusBeforeError = null
}
function showEditorError(message) {
  rememberEditorStatus()
  editorHold = true
  detail.value = message
  detailLight.value = 'r'
  detailBad.value = true
  clearEditorErrorTimer()
  restoreTimer = setTimeout(restoreEditorStatus, 3000)
  if (Object.values(targetErrors).includes(message)) shakeTarget()
}
function shakeTarget() {
  targetShake.value = false
  nextTick(() => {
    targetShake.value = true
  })
}
function onTargetShakeEnd() {
  targetShake.value = false
}
async function persist(next) {
  saving.value = true
  try {
    await backend('Save', cloneConfig(next))
  } finally {
    saving.value = false
  }
  await refresh()
}
function openSlot(i) {
  editing.value = i
  editorHold = false
  fillingForm = true
  Object.assign(form, occupied(config.slots[i]) ? config.slots[i] : newSlot.value)
  for (const kind of kinds) targetDrafts[kind] = ''
  targetDrafts[form.kind] = form.target
  fillingForm = false
  clearEditorErrorTimer()
  statusBeforeError = null
  showEditorStatus(slots.value[i])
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
  clearEditorErrorTimer()
  detailBad.value = false
  targetShake.value = false
  statusBeforeError = null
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
  const next = cloneConfig(config)
  next.slots[i] = currentSlot()
  try {
    await persist(next)
    closeSlot()
  } catch (err) {
    showEditorError(editorErrorText(err, form.kind))
  }
}
async function clearSlot() {
  const i = editing.value
  const next = cloneConfig(config)
  next.slots[i] = emptySlot()
  try {
    await persist(next)
    closeSlot()
  } catch (err) {
    showEditorError(editorErrorText(err, form.kind))
  }
}
async function testSlot() {
  if (testing.value || editing.value === null) return
  const seq = ++testSeq
  const slotIndex = editing.value
  rememberEditorStatus()
  clearEditorErrorTimer()
  detailBad.value = false
  editorHold = true
  testing.value = true
  detail.value = 'Slot ' + (slotIndex + 1) + ' · Checking'
  detailLight.value = 'u'
  await new Promise(resolve => setTimeout(resolve, 1000))
  if (seq !== testSeq || editing.value !== slotIndex) return
  try {
    const result = await backend('Test', currentSlot())
    if (seq !== testSeq || editing.value !== slotIndex) return
    statusBeforeError = null
    holdBeforeError = true
    detail.value = 'Slot ' + (slotIndex + 1) + ' · ' + outcomeText(result)
    detailLight.value = resultLight(result)
  } catch (err) {
    if (seq !== testSeq || editing.value !== slotIndex) return
    showEditorError(editorErrorText(err, form.kind))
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
async function swapSlots(a, b) {
  if (a === b || saving.value) return
  const next = cloneConfig(config)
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

watch(() => form.kind, (kind, prev) => {
  if (fillingForm || editing.value === null || !prev || kind === prev) return
  targetDrafts[prev] = form.target
  form.target = targetDrafts[kind] || ''
}, {flush: 'sync'})

watch([trayStates, square], ([states, isSquare]) => {
  call('Preview', states, isSquare).catch(console.error)
})

onMounted(() => {
  bindLightDismiss(dialog.value)
  window.wails?.Events?.On('show-page', event => {
    const next = event?.data
    if (next === 'dashboard' || next === 'settings') page.value = next
  })
})
onUnmounted(() => {
  testSeq++
  clearEditorErrorTimer()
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
      <div id="grid" role="group" aria-label="Monitor positions" aria-describedby="grid-hint" :class="{dragging, pressed}">
        <div
          v-for="(row, i) in displaySlots"
          :key="i"
          class="cell"
          :class="{source: dragFrom === i, drop: dropTo === i && dragFrom !== i, filled: Boolean(row)}"
          :data-slot="i"
        >
          <button
            type="button"
            :class="{empty: !row}"
            :disabled="!newSlot && !slots[i]"
            :aria-label="slots[i] ? slots[i].name + ', ' + slots[i].kind + ', ' + slots[i].value : 'Add monitor in slot ' + (i + 1)"
            @pointerdown="onSlotPointerDown(i, $event)"
            @pointermove="onSlotPointerMove"
            @pointerup="onSlotPointerUp"
            @pointercancel="onSlotPointerCancel"
            @lostpointercapture="onSlotPointerCancel"
            @click="onSlotClick(i)"
            @keydown="onSlotKey(i, $event)"
          >
            <i class="light" :class="row?.state ?? 'u'"></i>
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
      <div
        v-if="swapGhost"
        class="drag-ghost swap-ghost"
        :class="{empty: swapGhost.empty, moving: swapGhost.moving}"
        aria-hidden="true"
        :style="{left: swapGhost.x + 'px', top: swapGhost.y + 'px', width: swapGhost.w + 'px', height: swapGhost.h + 'px'}"
      >
        <i class="light" :class="swapGhost.state"></i>
        <span v-if="swapGhost.name" class="name">{{ swapGhost.name }}</span>
        <small v-if="swapGhost.name"><span class="kind">{{ swapGhost.kind }}</span><span class="sep" aria-hidden="true">|</span>{{ swapGhost.value }}</small>
      </div>
    </main>

    <section v-else>
      <h2>Settings</h2>
      <h3>Appearance</h3>
      <div class="choices">
        <button type="button" :aria-pressed="!square" @click="setShape('circle')">
          <span class="sample">
            <i v-for="(row, i) in slots" :key="i" class="light" :class="row?.state ?? 'u'"></i>
          </span>
          Circle
        </button>
        <button type="button" :aria-pressed="square" @click="setShape('square')">
          <span class="sample">
            <i v-for="(row, i) in slots" :key="i" class="light" :class="row?.state ?? 'u'"></i>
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
        <p id="detail" role="status" :class="{bad: detailBad}" :aria-busy="testing ? 'true' : undefined">
          <i class="light" :class="detailLight" aria-hidden="true"></i>
          <span>{{ detail }}</span>
        </p>
        <div class="group">
          <label>Enabled<input v-model="form.enabled" type="checkbox" role="switch"></label>
          <label>Name<input v-model="form.name" required maxlength="24" placeholder="Monitor name" autofocus></label>
          <div class="row">Check type
            <div class="segment">
              <label v-for="kind in kinds" :key="kind"><input v-model="form.kind" type="radio" :value="kind">{{ kind }}</label>
            </div>
          </div>
          <label>Target<input class="mono" :class="{shake: targetShake}" v-model="form.target" required autocomplete="off" spellcheck="false" :placeholder="placeholders[form.kind]" :aria-invalid="detailBad && detail === targetErrors[form.kind] ? 'true' : undefined" @animationend="onTargetShakeEnd"></label>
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
