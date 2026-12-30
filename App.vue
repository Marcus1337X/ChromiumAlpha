<script setup>
import TitleBar from './components/TitleBar.vue'
</script>

<template>
  <TitleBar />
  <main />
</template>

<style>
:root {
  font-family: "Segoe UI Variable Text", "Segoe UI", sans-serif;
  color: #191919;
  background:
    radial-gradient(ellipse at 0 0, #e2edfc, transparent 65%),
    radial-gradient(ellipse at 100% 0, #eee9fa, transparent 60%),
    #f3f5f9;
}

body { margin: 0; }

#app {
  display: grid;
  grid-template-rows: auto 1fr;
  height: 100dvh;
}

main {
  border-top: 1px solid #0000000e;
  background: rgb(255 255 255 / 65%);
}
</style>
