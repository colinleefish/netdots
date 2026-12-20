export function occupied(slot) {
  return Boolean(slot?.name)
}

export function outcomeText(result) {
  const error = result?.error || ''
  if (error === 'timeout' || /timeout|deadline exceeded/i.test(error)) return 'Timeout'
  if (error === 'reset' || /connection reset|forcibly closed/i.test(error)) return 'Reset'
  if (error) return error
  if (result?.state === 'offline') return 'Offline'
  return result.latencyMs + ' ms'
}

export function resultLight(result) {
  if (result?.state === 'healthy') return 'g'
  if (result?.state === 'slow') return 'y'
  if (result?.state === 'offline') return 'r'
  return 'u'
}

function valueText(row, result, paused) {
  if (!row.enabled) return 'Disabled'
  if (result?.checkedAt) return outcomeText(result)
  if (paused || result?.state === 'paused') return 'Paused'
  if (result?.state === 'stopped') return 'Stopped'
  return 'Checking'
}

export function monitorRow(slot, result, paused) {
  if (!occupied(slot)) return null
  return {
    ...slot,
    state: slot.enabled && !paused ? resultLight(result) : 'u',
    value: valueText(slot, result, paused)
  }
}
