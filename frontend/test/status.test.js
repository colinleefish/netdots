import assert from 'node:assert/strict'
import test from 'node:test'
import {createRenderer, ref} from 'vue'
import {useStatus} from '../src/useStatus.js'

test('windows ignore stale replies and keep the latest change during drag', async t => {
  const initial = Promise.withResolvers()
  let push
  globalThis.window = new EventTarget()
  window.wails = {
    Call: {ByName: () => initial.promise},
    Events: {On(name, handler) {
      assert.equal(name, 'monitor-status')
      push = sequence => handler({data: {sequence}})
      return () => { push = undefined }
    }}
  }
  t.after(() => { delete globalThis.window })

  const busy = ref(false)
  const seen = []
  const renderer = createRenderer({createComment: () => ({}), insert() {}, remove() {}})
  const app = renderer.createApp({
    setup() {
      useStatus(status => seen.push(status.sequence), () => busy.value)
      return () => null
    }
  })
  app.mount({})
  push(2)
  initial.resolve({sequence: 1})
  await initial.promise
  assert.deepEqual(seen, [2])
  busy.value = true
  push(3)
  push(5)
  push(4)
  assert.deepEqual(seen, [2])
  busy.value = false
  assert.deepEqual(seen, [2, 5])
  app.unmount()
  assert.equal(push, undefined)
})
