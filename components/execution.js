import { computed, ref } from 'vue'

export const api = window.go?.main.App
export const elementToken = ref('')
export const status = ref({ State: 'idle', Logs: [] })
export const screenshot = ref('')
export const busy = computed(() => ['running', 'paused', 'disconnected', 'connecting'].includes(status.value.State))
export const notify = error => window.alert(String(error))

if (api) {
  const offExecution = window.runtime.EventsOn('execution', event => { status.value = event })
  const offSnapshot = window.runtime.EventsOn('snapshot', png => { screenshot.value = 'data:image/png;base64,' + png })
  api.Current().then(current => {
    if (current && status.value.State === 'idle') status.value = current
  }).catch(notify)
  import.meta.hot?.dispose(() => {
    offExecution()
    offSnapshot()
  })
}

export async function start(flow) {
  if (!api) return notify('请在 ChromiumAlpha 桌面客户端中执行流程。')
  try {
    await api.Start(flow.id, JSON.stringify(flow.nodes), !!flow.headless)
    screenshot.value = ''
  } catch (error) {
    notify(error)
  }
}

export function control(id, action) {
  return api.Control(id, action).catch(notify)
}
