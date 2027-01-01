<script setup>
import { ref } from 'vue'
import TitleBar from './components/TitleBar.vue'
import FlowWorkspace from './components/FlowWorkspace.vue'
import { api, status, screenshot } from './components/execution.js'

const workspaceKey = ref(0)
const workspace = ref(null)
const resetDialog = ref(null)
const resetting = ref(false)
const resetError = ref('')

async function resetState() {
  resetError.value = ''
  resetting.value = true
  try {
    await workspace.value.flush()
    if (api) await api.ResetState()
    status.value = { State: 'idle', Logs: [] }
    screenshot.value = ''
    workspaceKey.value++
    resetDialog.value.close()
  } catch (error) {
    resetError.value = error.message || String(error)
  } finally {
    resetting.value = false
  }
}
</script>

<template>
  <TitleBar @reset="resetDialog.showModal()" />
  <main>
    <FlowWorkspace ref="workspace" :key="workspaceKey" />
  </main>
  <dialog ref="resetDialog" aria-labelledby="reset-title" @close="resetError = ''" @cancel="resetting && $event.preventDefault()">
    <h2 id="reset-title">重置软件状态？</h2>
    <p>将停止当前流程，删除全部流程、运行记录和截图，并清空专用浏览器的缓存、Cookie 和本地存储。已打开的浏览器将返回起始页。此操作无法撤销。</p>
    <p v-if="resetError" role="alert">{{ resetError }}</p>
    <footer>
      <button autofocus :disabled="resetting" @click="resetDialog.close()">取消</button>
      <button class="reset" :disabled="resetting" @click="resetState">{{ resetting ? '重置中…' : '重置' }}</button>
    </footer>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(360px, 80vw);
  padding: 22px;
  border: 1px solid var(--card-border);
  border-radius: 12px;
  color: var(--text-primary);
  background: #FCFCFC;
  box-shadow: 0 12px 36px #00000029;
}
dialog::backdrop { background: #0000004D; }
h2 { font-size: 15px; margin: 0; }
p { margin: 10px 0 20px; color: var(--text-secondary); font-size: var(--ui-heading); line-height: 1.6; }
footer { display: flex; justify-content: flex-end; gap: 8px; }
[role="alert"] { color: var(--danger); overflow-wrap: anywhere; }
button {
  min-width: 88px;
  padding: 7px 12px;
  background: white;
  border: 1px solid var(--control-border);
  border-radius: 6px;
  cursor: pointer;
}
button:hover { background: var(--control-hover); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }
.reset { background: var(--danger); color: white; border-color: transparent; }
.reset:hover { background: var(--danger-background); color: var(--danger); }
button:disabled { opacity: .65; cursor: default; }
</style>

<style>
:root {
  --ui-body: 12px;
  --ui-heading: 13px;
  color-scheme: light;
  --app-background: #F3F3F3;
  --panel-background: #F7F7F7;
  --canvas-background: #E8ECF8;
  --content-background: #FFFFFF;
  --text-primary: #1A1A1A;
  --text-secondary: #5D5D5D;
  --text-muted: #757575;
  --accent: #0078D4;
  --accent-background: #E5F1FB;
  --accent-hover: #106EBE;
  --accent-pressed: #005A9E;
  --shadow-light: #0000000D;
  --shadow-medium: #0000001A;
  --icon-primary: #242424;
  --icon-secondary: #616161;
  --icon-disabled: #A0A0A0;
  --divider: #EBEBEB;
  --card-border: #E5E5E5;
  --control-border: #D1D1D1;
  --control-hover: #EDEDED;
  --control-pressed: #E5E5E5;
  --focus: #60CDFF;
  --success: #0F7B0F;
  --success-background: #DFF6DD;
  --warning: #9D5D00;
  --warning-background: #FFF4CE;
  --disabled-background: #F0F0F0;
  --danger: #C42B1C;
  --danger-background: #FDE7E9;
  --text-inverse: #FFFFFF;

  font-family: "Segoe UI Variable Text", "Segoe UI", sans-serif;
  color: var(--text-primary);
  background: var(--app-background);
}

body { margin: 0; font-size: var(--ui-body); }
button, input, select, textarea { font-family: inherit; font-size: inherit; }

/* Keep the drag target wider than the visible thumb. */
@media (forced-colors: none) {
  ::-webkit-scrollbar { width: 12px; height: 12px; }
  ::-webkit-scrollbar-track, ::-webkit-scrollbar-corner { background: transparent; }
  ::-webkit-scrollbar-button { display: none; }
  ::-webkit-scrollbar-thumb {
    min-height: 32px;
    min-width: 32px;
    border: 4px solid transparent;
    border-radius: 999px;
    background: var(--control-border) padding-box;
  }
  ::-webkit-scrollbar-thumb:hover {
    border-width: 3px;
    background-color: var(--icon-disabled);
  }
  ::-webkit-scrollbar-thumb:active { background-color: var(--icon-secondary); }
}

@keyframes appear {
  from { opacity: 0; }
}

.surface-enter-active, .surface-leave-active {
  transition: opacity 120ms ease-out, translate 120ms ease-out;
}

.surface-enter-from, .surface-leave-to {
  opacity: 0;
  translate: 0 4px;
}

.surface-leave-active, [popover]:not(:popover-open) { pointer-events: none; }

[popover] {
  transition: opacity 120ms, translate 120ms,
              display 120ms allow-discrete, overlay 120ms allow-discrete;
  opacity: 0;
  translate: 0 4px;
}

[popover]:popover-open {
  opacity: 1;
  translate: none;
}

@starting-style {
  [popover]:popover-open { opacity: 0; translate: 0 4px; }
}

@media (prefers-reduced-motion: reduce) {
  #app * { animation: none !important; transition: none !important; }
}

#app {
  display: grid;
  grid-template-rows: auto 1fr;
  height: 100dvh;
}

main {
  display: grid;
  grid-template-rows: minmax(0, 1fr);
  grid-template-columns: minmax(0, 1fr);
  min-width: 0;
  border-top: 1px solid var(--divider);
  background: var(--content-background);
}
</style>
