<script>
const paths = {
  loop: 'M6 4h8a4 4 0 0 1 4 4v3M14 16H6a4 4 0 0 1-4-4V9m7-8L6 4l3 3m2 6 3 3-3 3',
  edit: 'M3 13 13 3a2.83 2.83 0 0 1 4 4L7 17l-5 1ZM11 5l4 4',
  plus: 'M10 3v14M3 10h14',
  alertCircle: 'M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0M10 6v5m0 3v.1',
  done: 'M3 10l5 5L17 5',
  copy: 'M6 6h11v11H6ZM3 13V3h10',
  save: 'M3 3h11l3 3v11H3ZM6 3v5h7V3M6 17v-6h8v6',
  up: 'M10 17V3M4 9l6-6 6 6',
  down: 'M10 3v14M4 11l6 6 6-6',
  start: 'M3 4v12M17 10H7m5-5-5 5 5 5',
  end: 'M17 4v12M3 10h10m-5-5 5 5-5 5',
  range: 'M3 5v10M17 5v10M3 10h14M6 7l-3 3 3 3m8-6 3 3-3 3',
  match: 'M13 8a5 5 0 1 1-10 0 5 5 0 0 1 10 0Zm-1 4 5 5M6 8h4',
  variable: 'M6 3H5q-2 0-2 2v3l-2 2 2 2v3q0 2 2 2h1M14 3h1q2 0 2 2v3l2 2-2 2v3q0 2-2 2h-1M8 8l4 4m0-4-4 4',
  readText: 'M7 3H3v4m10-4h4v4M3 13v4h4m6 0h4v-4M6 7h8m-4 0v7m-2 0h4',
  title: 'M2 3h16v14H2zM2 7h16M6 10h8m-4 0v5',
  append: 'M3 4h14M3 9h9M3 14h5m3 0h7m-3.5-3.5v7',
  replace: 'M3 7h14l-4-4M17 13H3l4 4',
  trash: 'M3 5h14M8 5V3h4v2M5 5l1 12h8l1-12M9 8v6m2-6v6',
  openPage: 'M9 4H4a1 1 0 0 0-1 1v11a1 1 0 0 0 1 1h11a1 1 0 0 0 1-1v-5M11 3h6v6M17 3l-9 9',
  reload: 'M17 3v5h-5M17 8a7.2 7.2 0 1 0 0 4',
  back: 'M17 10H3m6-6-6 6 6 6',
  forward: 'M3 10h14m-6-6 6 6-6 6',
  play: 'M6 3.5 16 10 6 16.5Z',
  pause: 'M5 4h3v12H5zM12 4h3v12h-3z',
  stop: 'M5 4h10q1 0 1 1v10q0 1-1 1H5q-1 0-1-1V5q0-1 1-1Z',
  branch: 'M10 2l4 4-4 4-4-4ZM10 10v3M4 18v-5h12v5M2 16l2 2 2-2m8 0 2 2 2-2',
  browser: 'M4 3h12q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V5q0-2 2-2ZM2 7h16M5 5h.5',
  power: 'M10 2v8M6 4.5a7 7 0 1 0 8 0',
  mouse: 'M4.5 8a5.5 5.5 0 0 1 11 0v4a5.5 5.5 0 0 1-11 0ZM10 5v3',
  doubleClick: 'M7 7l10 4-4 1 2 4-2 1-2-4-3 3ZM3 3l2 2M8 1v3M1 8h3M11 5l2-2',
  rightClick: 'M4 8a6 6 0 0 1 12 0v4a6 6 0 0 1-12 0ZM4 9h12M10 2v7m2.5-4v1.5',
  drag: 'M10 2v16M2 10h16M7 5l3-3 3 3M7 15l3 3 3-3M5 7l-3 3 3 3M15 7l3 3-3 3',
  pointer: 'M5 3l12 7-5 1 3 5-2.5 1.5-3-5L6 16Z',
  clock: 'M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0M10 5v5l3 2',
  keyboard: 'M2 4h16v12H2zM5 8h.2M8 8h.2M11 8h.2M14 8h.2M5 10.5h.2M8 10.5h.2M11 10.5h.2M14 10.5h.2M7 13h6',
  data: 'M3 5a7 3 0 1 0 14 0 7 3 0 1 0-14 0v10a7 3 0 0 0 14 0V5M3 10a7 3 0 0 0 14 0',
  globe: 'M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0M2 10h16M10 2c-5 4-5 12 0 16 5-4 5-12 0-16Z',
  newTab: 'M3 3h14v14H3zM6 10h8M10 6v8',
  tabs: 'M7 3h10v10H7zM4 7H3v10h10v-1',
  refresh: 'M3 3v5h5M3 8a7.3 7.3 0 1 1 .5 5',
  closeTab: 'M3 3h14v14H3zM7 7l6 6m0-6-6 6',
  hover: 'M3 7V3h4m6 0h4v4M3 13v4h4m2-8 9 3-4 2-2 4Z',
  scroll: 'M10 2v16M6 6l4-4 4 4M6 14l4 4 4-4',
  dropdown: 'M2 4h16v12H2zM7 9l3 3 3-3',
  check: 'M3 3h14v14H3zM6 10l3 3 5-6',
  text: 'M4 6V4h12v2M10 4v12M7 16h6',
  keycap: 'M5 3h10a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM7 13l3-7 3 7M8 11h4',
  erase: 'M8 4h10v12H8l-6-6ZM10 8l4 4m0-4-4 4',
  keys: 'M7 7H5a2 2 0 1 1 2-2v10a2 2 0 1 1-2-2h10a2 2 0 1 1-2 2V5a2 2 0 1 1 2 2H7',
  eye: 'M1 10Q10-3 19 10 10 23 1 10ZM13 10a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
  hidden: 'M3 3l14 14M8 4q6-1 11 6l-2 3M4 6l-3 4q6 8 13 5',
  code: 'M6 6l-4 4 4 4m8-8 4 4-4 4M12 3 8 17',
  link: 'M8 8l4-4a3 3 0 0 1 4 4l-4 4M8 8l-4 4a3 3 0 0 0 4 4l4-4M7 13l6-6',
  table: 'M2 3h16v14H2zM2 8h16M2 12.5h16M8 8v9',
}
</script>

<script setup>
defineProps({ icon: String, tone: String })
</script>

<template>
  <svg :class="[tone, { tile: tone }]" viewBox="0 0 20 20" aria-hidden="true">
    <path :d="paths[icon]" />
  </svg>
</template>

<style scoped>
svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.tile { padding: 7px; border-radius: 7px; }
.blue { color: var(--accent); background: var(--accent-background); }
.green { color: var(--success); background: var(--success-background); }
.amber { color: var(--warning); background: var(--warning-background); }
.red { color: var(--danger); background: var(--danger-background); fill: currentColor; }
</style>
