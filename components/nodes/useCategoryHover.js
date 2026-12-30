import { onBeforeUnmount, shallowRef } from 'vue'

const switchDelay = 150
const leaveDelay = 300

export function useCategoryHover() {
  const current = shallowRef(null)
  const actions = shallowRef(null)
  let timer
  let origin

  function cancel() {
    clearTimeout(timer)
  }

  function activate(category) {
    cancel()
    current.value = category
    origin = null
  }

  function schedule(category, delay) {
    cancel()
    timer = setTimeout(() => activate(category), delay)
  }

  // Project the pointer's path onto the near edge of the action list.
  function headingToActions(x, y) {
    if (!origin || x <= origin.x) return false
    const { left, top, bottom } = actions.value.getBoundingClientRect()
    const crossing = origin.y + (y - origin.y) * (left - origin.x) / (x - origin.x)
    return crossing >= top - 12 && crossing <= bottom + 12
  }

  function hover(category, event) {
    const { clientX: x, clientY: y } = event
    if (!current.value || current.value === category) {
      cancel()
      current.value = category
      origin = { x, y }
    } else if (headingToActions(x, y)) {
      schedule(category, leaveDelay)
    } else if (event.type === 'mouseenter') {
      schedule(category, switchDelay)
    }
  }

  function leave() {
    schedule(null, leaveDelay)
  }

  onBeforeUnmount(cancel)
  return { current, actions, activate, hover, cancel, leave }
}
