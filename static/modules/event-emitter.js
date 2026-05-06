function createEmitter() {
  const listeners = new Map()

  function on(event, cb) {
    if (!listeners.has(event)) listeners.set(event, [])
    listeners.get(event).push(cb)
  }

  function emit(event, data) {
    if (!listeners.has(event)) return
    listeners.get(event).forEach(cb => cb(data))
  }

  return { on, emit }
}

export const emitter = createEmitter()