import { computed, ref } from 'vue'

export const api = window.go?.main.App
export const status = ref({ State: 'idle', Logs: [] })
export const screenshot = ref('')
export const busy = computed(() => ['running', 'paused', 'uncertain', 'disconnected', 'connecting', 'scheduled'].includes(status.value.State))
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

export async function start(flow, time) {
  if (!api) return notify('请在 ChromiumAlpha 桌面客户端中执行流程。')
  const at = time ? new Date(time).getTime() : 0
  if (at && at <= Date.now()) return notify('请选择未来的执行时间')
  try {
    await api.Start(flow.id, JSON.stringify(flow.nodes), flow.headless, at)
    screenshot.value = ''
  } catch (error) {
    notify(error)
  }
}

export function control(id, action) {
  return api.Control(id, action).catch(notify)
}
