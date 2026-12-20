import assert from 'node:assert/strict'
import test from 'node:test'
import {ref} from 'vue'
import {monitorRow} from '../src/monitor.js'
import {useSlotDrag} from '../src/useSlotDrag.js'

const slot = {name: 'Web', kind: 'HTTP', enabled: true}
const reading = {state: 'healthy', checkedAt: 1, latencyMs: 20}

test('show a healthy HTTP check with its latency', () => {
  const row = monitorRow(slot, reading, false)
  assert.equal(row.kind, 'HTTP')
  assert.equal(row.state, 'g')
  assert.equal(row.value, '20 ms')
})

test('paused checks keep their last value with a gray indicator', () => {
  const row = monitorRow(slot, reading, true)
  assert.equal(row.state, 'u')
  assert.equal(row.value, '20 ms')
  assert.equal(monitorRow(slot, {}, true).value, 'Paused')
  assert.equal(monitorRow({}, reading, true), null)
  assert.equal(monitorRow({...slot, enabled: false}, reading, true).value, 'Disabled')
})

test('slow and failed checks share the same presentation in both windows', () => {
  assert.equal(monitorRow(slot, {...reading, state: 'slow'}, false).state, 'y')
  const row = monitorRow(slot, {...reading, state: 'offline', error: 'timeout'}, false)
  assert.equal(row.state, 'r')
  assert.equal(row.value, 'Timeout')
})

test('keyboard swaps stay inside the grid and never wrap rows', async () => {
  const swaps = []
  const drag = useSlotDrag(ref([]), () => {}, (...pair) => swaps.push(pair))
  for (const key of ['ArrowRight', 'ArrowUp', 'ArrowDown']) {
    await drag.onSlotKey(2, {key, altKey: true, preventDefault() {}})
  }
  assert.deepEqual(swaps, [[2, 5]])
})

test('drag preview swaps positions without editing the source rows', async t => {
  const rows = ref([{name: 'A'}, {name: 'B'}])
  const swaps = []
  const drag = useSlotDrag(rows, () => assert.fail('unexpected editor'), (...pair) => swaps.push(pair))
  globalThis.window = {matchMedia: () => ({matches: true})}
  globalThis.document = {elementFromPoint: () => ({closest: () => ({dataset: {slot: '1'}})})}
  t.after(() => {
    delete globalThis.window
    delete globalThis.document
  })
  drag.onSlotPointerDown(0, {
    pointerId: 1, button: 0, clientX: 5, clientY: 5,
    currentTarget: {
      getBoundingClientRect: () => ({left: 0, top: 0, width: 20, height: 20}),
      setPointerCapture() {}
    }
  })
  const move = {pointerId: 1, clientX: 25, clientY: 5}
  drag.onSlotPointerMove(move)
  assert.equal(drag.displaySlots.value[0].name, 'B')
  assert.equal(drag.displaySlots.value[1], null)
  assert.equal(rows.value[0].name, 'A')
  await drag.onSlotPointerUp(move)
  drag.onSlotClick(0)
  assert.deepEqual(swaps, [[0, 1]])
  assert.equal(drag.pressed.value, false)
})
