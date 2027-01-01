<script setup>
import { onBeforeUnmount, ref, useId } from 'vue'
import NodeIcon from './NodeIcon.vue'

defineProps({ action: Object })
defineEmits(['choose'])

const id = useId()
const visible = ref(false)
let timer

function enter() {
  clearTimeout(timer)
  if (!visible.value) timer = setTimeout(() => { visible.value = true }, 2000)
}

function leave() {
  clearTimeout(timer)
  if (visible.value) timer = setTimeout(() => { visible.value = false }, 200)
}

onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="item" @mouseenter="enter" @mouseleave="leave">
    <button type="button" :aria-describedby="visible ? id : undefined" @click="$emit('choose')">
      <NodeIcon :icon="action.icon" />
      {{ action.name }}
    </button>
    <Transition name="surface">
      <div v-if="visible" :id="id" role="tooltip">
        <strong>
          <NodeIcon :icon="action.icon" :tone="action.tone" />
          {{ action.name }}
        </strong>
        <p>{{ action.description }}</p>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.item { position: relative; }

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

[role="tooltip"] {
  position: absolute;
  inset: 0 auto auto calc(100% + 17px);
  box-sizing: border-box;
  width: 220px;
  padding: 12px 14px;
  border: 1px solid var(--card-border);
  border-radius: 8px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light), 0 6px 18px var(--shadow-medium);
  font-size: var(--ui-body);
  line-height: 20px;
}

strong { font-size: var(--ui-heading); }
strong svg { width: 16px; height: 16px; padding: 4px; }
p { margin: 8px 0 4px; }

@container (max-width: 792px) {
  .item { position: static; }
  [role="tooltip"] { inset: calc(100% + 9px) 0 auto auto; }
}
</style>
