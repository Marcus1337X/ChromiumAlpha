import { computed, ref } from 'vue'
import { executionJSON } from './nodes/tree.js'

export const api = window.go?.main.App
export const pickerOpen = ref(false)
let stateRequest = 0
export async function syncPicker() {
  const request = ++stateRequest
  const open = await api.PickerOpen()
  if (request === stateRequest) pickerOpen.value = open
}
export const elementToken = ref('')
export const status = ref({ State: 'idle', Logs: [] })
export const screenshot = ref('')
export const busy = computed(() => ['running', 'paused', 'disconnected', 'connecting'].includes(status.value.State))
export const notify = error => window.alert(String(error))

if (api) {
  const refresh = () => api.PickerOpen && syncPicker().catch(notify)
  const offPicker = window.runtime.EventsOn('picker-state', refresh)
  window.addEventListener('focus', refresh)
  refresh()
  const offExecution = window.runtime.EventsOn('execution', event => { status.value = event })
  const offSnapshot = window.runtime.EventsOn('snapshot', png => { screenshot.value = 'data:image/png;base64,' + png })
  api.Current().then(current => {
    if (current && status.value.State === 'idle') status.value = current
  }).catch(notify)
  import.meta.hot?.dispose(() => {
    offPicker()
    window.removeEventListener('focus', refresh)
    offExecution()
    offSnapshot()
  })
}

export async function start(flow) {
  if (!api) return notify('请在 ChromiumAlpha 桌面客户端中执行流程。')
  try {
    await api.Start(flow.id, executionJSON(flow.nodes), !!flow.headless, flow.presets ?? [])
    screenshot.value = ''
  } catch (error) {
    notify(error)
  }
}

export function control(id, action) {
  return api.Control(id, action).catch(notify)
}
