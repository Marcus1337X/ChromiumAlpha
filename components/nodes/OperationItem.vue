<script setup>
import { useId } from 'vue'
import NodeIcon from './NodeIcon.vue'

defineProps({ action: Object })
defineEmits(['choose'])

const id = useId()
</script>

<template>
  <div class="item">
    <button type="button" :aria-describedby="id" @click="$emit('choose')">
      <NodeIcon :icon="action.icon" />
      {{ action.name }}
    </button>
    <div :id="id" role="tooltip">
      <strong>
        <NodeIcon :icon="action.icon" :tone="action.tone" />
        {{ action.name }}
      </strong>
      <p>{{ action.description }}</p>
    </div>
  </div>
</template>

<style scoped>
button, strong {
  display: flex;
  align-items: center;
  gap: 8px;
}

button {
  width: 100%;
  height: 36px;
  padding: 0 10px 0 16px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-primary);
  font-family: inherit;
  font-size: var(--ui-body);
  cursor: pointer;
}

button svg { width: 16px; height: 16px; color: var(--icon-secondary); }
.item:hover button { background: var(--control-hover); }
.item button:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }

.item:not(:hover) [role="tooltip"] { display: none; }
[role="tooltip"] {
  position: absolute;
  inset: 0 auto auto calc(100% + 9px);
  box-sizing: border-box;
  width: 44%;
  padding: 12px;
  border: 1px solid var(--card-border);
  border-radius: 8px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light), 0 6px 18px var(--shadow-medium);
  font-size: var(--ui-body);
  line-height: 18px;
  overflow-wrap: anywhere;
}

strong { font-size: var(--ui-heading); gap: 6px; }
strong svg { width: 16px; height: 16px; padding: 4px; }
p { margin: 8px 0 0; color: var(--text-secondary); }
</style>
