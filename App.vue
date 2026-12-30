<script setup>
import TitleBar from './components/TitleBar.vue'
import EmptyFlow from './components/EmptyFlow.vue'
</script>

<template>
  <TitleBar />
  <main>
    <EmptyFlow />
  </main>
</template>

<style>
:root {
  color-scheme: light;
  --app-background: #F3F3F3;
  --content-background: #FFFFFF;
  --text-primary: #1A1A1A;
  --text-secondary: #5D5D5D;
  --accent: #0078D4;
  --accent-hover: #106EBE;
  --accent-pressed: #005A9E;
  --shadow-medium: #0000001A;
  --icon-primary: #242424;
  --divider: #EBEBEB;
  --control-hover: #EDEDED;
  --control-pressed: #E5E5E5;
  --focus: #60CDFF;
  --danger: #C42B1C;
  --danger-background: #FDE7E9;
  --text-inverse: #FFFFFF;

  font-family: "Segoe UI Variable Text", "Segoe UI", sans-serif;
  color: var(--text-primary);
  background: var(--app-background);
}

body { margin: 0; }

#app {
  display: grid;
  grid-template-rows: auto 1fr;
  height: 100dvh;
}

main {
  border-top: 1px solid var(--divider);
  background: var(--content-background);
}
</style>
