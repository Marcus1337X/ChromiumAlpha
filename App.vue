<script setup>
import TitleBar from './components/TitleBar.vue'
</script>

<template>
  <TitleBar />
  <main />
</template>

<style>
:root {
  color-scheme: light;
  --app-background: #F3F3F3;
  --content-background: #FFFFFF;
  --text-primary: #1A1A1A;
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
