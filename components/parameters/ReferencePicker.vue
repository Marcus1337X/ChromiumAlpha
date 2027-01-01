<script setup>
import { useId } from 'vue'
import NodeIcon from '../nodes/NodeIcon.vue'
import { busy } from '../execution.js'

defineProps({ label: String, icon: String, items: Array })
defineEmits(['open', 'choose', 'create'])
const id = useId()
</script>

<template>
  <button type="button" class="trigger" :popovertarget="id" :title="'插入' + label"
          :aria-label="'插入' + label" @mousedown.prevent @click="$emit('open')">
    <NodeIcon :icon="icon" />
  </button>
  <div :id="id" popover class="references" role="group" :aria-label="label + '列表'">
    <div class="items">
      <span v-if="!items.length" class="param-hint">暂无可用{{ label }}</span>
      <button v-for="item in items" :key="item.name" type="button" :title="item.name"
              :popovertarget="id" popovertargetaction="hide" @mousedown.prevent @click="$emit('choose', item.name)">
        <NodeIcon :icon="icon" /><span>{{ item.name }}</span>
      </button>
    </div>
    <button type="button" class="add" :popovertarget="id" popovertargetaction="hide" :disabled="busy"
            :aria-label="'新建' + label" :title="'新建' + label" @mousedown.prevent @click="$emit('create')">
      <NodeIcon icon="plus" />
    </button>
  </div>
</template>

<style scoped>
button {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 32px;
  padding: 0 8px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
button svg { width: 16px; height: 16px; flex: none; }
.add, .trigger { justify-content: center; color: var(--accent-pressed); }
.trigger { width: 26px; height: 24px; padding: 0; }
button:enabled:hover, .trigger:has(+ :popover-open) { background: var(--accent-background); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }
button:disabled { cursor: default; }
.references {
  position: fixed;
  inset: auto;
  position-area: bottom span-left;
  position-try-fallbacks: flip-block;
  justify-self: end;
  margin: 4px 0;
  width: 196px;
  padding: 5px;
  border: 1px solid var(--card-border);
  border-radius: 9px;
  background: var(--content-background);
  color: var(--text-primary);
  box-shadow: 0 4px 16px var(--shadow-medium), 0 1px 4px var(--shadow-light);
}
.items { max-height: 160px; overflow-y: auto; }
.items svg { color: var(--icon-secondary); }
.items button span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.param-hint { display: block; text-align: center; padding: 8px; }
.add { margin-top: 4px; border-top: 1px solid var(--divider); }
</style>
