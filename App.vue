<script setup>
import { ref } from 'vue'
import TitleBar from './components/TitleBar.vue'
import FlowWorkspace from './components/FlowWorkspace.vue'

const workspaceKey = ref(0)
</script>

<template>
  <TitleBar @reset="workspaceKey++" />
  <main>
    <FlowWorkspace :key="workspaceKey" />
  </main>
</template>

<style>
:root {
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

body { margin: 0; }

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
