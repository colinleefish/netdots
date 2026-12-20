import {computed, nextTick, ref} from 'vue'

export function useSlotDrag(slots, openSlot, swapSlots) {
  const dragFrom = ref(null)
  const dropTo = ref(null)
  const dragging = ref(false)
  const pressed = ref(false)
  const ghost = ref(null)
  const swapGhost = ref(null)
  let dragStart = null
  let swapSeq = 0
  let suppressClick = false

  const displaySlots = computed(() => {
    const rows = slots.value
    if (!dragging.value || dragFrom.value === null) return rows
    const from = dragFrom.value
    const to = dropTo.value
    const next = rows.slice()
    if (to === null || to === from || !rows[to]) {
      next[from] = null
      return next
    }
    next[from] = swapGhost.value ? null : rows[to]
    next[to] = null
    return next
  })

  function resetDrag() {
    dragStart = null
    dragging.value = false
    pressed.value = false
    dragFrom.value = null
    dropTo.value = null
    ghost.value = null
    swapGhost.value = null
    swapSeq++
  }
  function cellBox(i) {
    return document.querySelector('[data-slot="' + i + '"]')?.getBoundingClientRect()
  }
  function slotGhost(row, box) {
    return {
      x: box.left,
      y: box.top,
      w: box.width,
      h: box.height,
      name: row?.name || '',
      kind: row?.kind || '',
      value: row?.value || '',
      state: row?.state ?? 'u',
      empty: !row,
      moving: false
    }
  }
  async function playSwapPreview(from, to) {
    const seq = ++swapSeq
    const row = slots.value[to]
    if (!row || from === to) {
      swapGhost.value = null
      return
    }
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      swapGhost.value = null
      return
    }
    const start = cellBox(to)
    const end = cellBox(from)
    if (!start || !end) {
      swapGhost.value = null
      return
    }
    swapGhost.value = slotGhost(row, start)
    await nextTick()
    if (seq !== swapSeq || !swapGhost.value) return
    swapGhost.value = {...swapGhost.value, x: end.left, y: end.top, moving: true}
    await new Promise(resolve => setTimeout(resolve, 180))
    if (seq !== swapSeq) return
    swapGhost.value = null
  }
  function slotAt(x, y) {
    const node = document.elementFromPoint(x, y)?.closest('[data-slot]')
    return node ? Number(node.dataset.slot) : null
  }
  function onSlotPointerDown(i, event) {
    if (event.button !== 0 || dragStart) return
    suppressClick = false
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
    pressed.value = true
    event.currentTarget.setPointerCapture(event.pointerId)
  }
  function onSlotPointerMove(event) {
    if (!dragStart || event.pointerId !== dragStart.id) return
    const dx = event.clientX - dragStart.x
    const dy = event.clientY - dragStart.y
    if (!dragging.value && dx * dx + dy * dy < 36) return
    dragging.value = true
    dragFrom.value = dragStart.i
    const nextDrop = slotAt(event.clientX, event.clientY)
    if (nextDrop !== dropTo.value) {
      dropTo.value = nextDrop
      playSwapPreview(dragStart.i, nextDrop)
    }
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
      state: row?.state ?? 'u',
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

  return {
    displaySlots, dragFrom, dropTo, dragging, pressed, ghost, swapGhost,
    onSlotPointerDown, onSlotPointerMove, onSlotPointerUp, onSlotPointerCancel, onSlotClick, onSlotKey
  }
}
