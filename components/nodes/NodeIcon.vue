<script setup>
defineProps({ icon: { type: String, required: true } })
</script>

<template>
  <svg :class="icon" viewBox="0 0 20 20" aria-hidden="true">
    <g v-if="icon === 'browser'">
      <rect x="2" y="3" width="16" height="14" rx="2" />
      <path d="M2 7h16M5 5h.5" />
    </g>
    <path v-else-if="icon === 'pointer'" d="M5 3l12 7-5 1 3 5-2.5 1.5-3-5L6 16Z" />
    <g v-else-if="icon === 'clock'">
      <circle cx="10" cy="10" r="8" />
      <path d="M10 5v5l3 2" />
    </g>
  </svg>
</template>

<style scoped>
svg {
  width: 20px;
  height: 20px;
  padding: 6px;
  border-radius: 7px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.browser { color: var(--accent); background: var(--accent-background); }
.pointer { color: var(--success); background: var(--success-background); }
.clock { color: var(--warning); background: var(--warning-background); }
</style>
