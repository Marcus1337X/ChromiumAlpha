<script setup>
import { computed, ref } from 'vue'

const state = ref('idle')
const running = computed(() => state.value === 'running')
const label = computed(() => running.value ? '暂停' : state.value === 'paused' ? '继续运行' : '运行')
</script>

<template>
  <div class="controls" role="group" aria-label="流程控制">
    <slot />
    <button
      type="button"
      :class="{ pause: running }"
      :title="label"
      :aria-label="label"
      @click="state = running ? 'paused' : 'running'"
    >
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <g v-if="running">
          <rect x="3" y="2" width="3.5" height="12" rx="1" />
          <rect x="9.5" y="2" width="3.5" height="12" rx="1" />
        </g>
        <path v-else d="M4 3a1 1 0 0 1 1.5-.87l8 5a1 1 0 0 1 0 1.74l-8 5A1 1 0 0 1 4 13Z" />
      </svg>
    </button>
    <button type="button" class="stop" title="终止" aria-label="终止"
            :disabled="state === 'idle'" @click="state = 'idle'">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <rect x="2.5" y="2.5" width="11" height="11" rx="1.5" />
      </svg>
    </button>
  </div>
</template>

<style scoped>
.controls {
  position: absolute;
  left: 16px;
  bottom: 16px;
  z-index: 1;
  display: flex;
  gap: 8px;
}

button {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border: 1px solid var(--control-border);
  border-radius: 8px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light);
  color: var(--success);
  cursor: pointer;
  transition: background-color 100ms;
}

.pause { color: var(--warning); }
.stop { color: var(--danger); }
button:disabled {
  background: var(--disabled-background);
  color: var(--icon-disabled);
  cursor: default;
}
button:enabled:hover { background: var(--control-hover); }
button:enabled:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

svg {
  width: 16px;
  height: 16px;
  fill: currentColor;
}
</style>
