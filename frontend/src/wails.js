export function call(name, ...args) {
  return window.wails.Call.ByName('main.Controller.' + name, ...args)
}

export function backend(name, ...args) {
  return window.wails.Call.ByName('main.Backend.' + name, ...args)
}
