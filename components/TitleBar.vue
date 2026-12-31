<script setup>
import { computed, ref } from 'vue'

defineEmits(['reset'])
const preview = import.meta.env.DEV && !window.runtime
const maximized = ref(false)
const toggleLabel = computed(() => maximized.value ? '还原' : '最大化')

function send(action) {
  if (window.runtime) {
    if (action === 'close') window.runtime.Quit()
    if (action === 'minimize') window.runtime.WindowMinimise()
    if (action === 'toggle') {
      window.runtime.WindowToggleMaximise()
      maximized.value = !maximized.value
    }
    return
  }
  import.meta.hot?.send('alpha:window', action)
}

if (import.meta.hot) {
  import.meta.hot.on('alpha:state', value => { maximized.value = value })
  send('state')
}
</script>

<template>
  <header @mousedown.left="send('drag')" @dblclick="send('toggle')">
    <strong>
      <img src="../assets/chrome.svg" width="18" height="18" alt="" draggable="false">
      ChromiumAlpha
    </strong>
    <div role="group" aria-label="窗口控制" @mousedown.stop @dblclick.stop>
      <button v-if="preview" aria-label="重置状态" title="重置状态：清空所有流程并返回首页" @click="$emit('reset')">
        <svg viewBox="0 0 12 12" aria-hidden="true">
          <path d="M1.5 1v3.5H5M1.5 4.5a4.6 4.6 0 1 1 .2 3.5" />
        </svg>
      </button>
      <button aria-label="最小化" title="最小化" @click="send('minimize')">
        <svg viewBox="0 0 12 12"><path d="M1 6.5h10" /></svg>
      </button>
      <button :aria-label="toggleLabel" :title="toggleLabel" @click="send('toggle')">
        <svg viewBox="0 0 12 12">
          <path v-if="maximized" d="M3.5 3.5v-2h7v7h-2 M1.5 3.5h7v7h-7z" />
          <rect v-else x="1.5" y="1.5" width="9" height="9" rx="1" />
        </svg>
      </button>
      <button class="close" aria-label="关闭" title="关闭" @click="send('close')">
        <svg viewBox="0 0 12 12"><path d="m1 1 10 10M11 1 1 11" /></svg>
      </button>
    </div>
  </header>
</template>

<style scoped>
header, strong, div {
  display: flex;
  align-items: center;
}

strong { gap: 8px; }

header {
  --wails-draggable: drag;
  justify-content: space-between;
  height: 32px;
  padding-left: 14px;
  background: #3E4C63;
  color: var(--text-inverse);
  font-size: 13px;
  user-select: none;
}

button {
  --wails-draggable: no-drag;
  display: grid;
  place-items: center;
  width: 46px;
  height: 32px;
  border: 0;
  padding: 0;
  background: transparent;
  color: #E5E7EB;
  transition: background-color 90ms, color 90ms;
}

button:hover { background: #FFFFFF1A; }
button:active { background: #FFFFFF29; }
.close:hover { background: var(--danger); color: var(--text-inverse); }
.close:active { background: var(--danger-background); color: var(--danger); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -3px; }

svg {
  width: 12px;
  height: 12px;
  fill: none;
  stroke: currentColor;
}
</style>
