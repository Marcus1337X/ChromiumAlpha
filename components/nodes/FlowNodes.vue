<script setup>
import { ref } from 'vue'
import NodeIcon from './NodeIcon.vue'
import OperationPicker from './OperationPicker.vue'

const props = defineProps({ selected: Object })
const emit = defineEmits(['select'])
const nodes = ref([])
const insertAt = defineModel('insertAt', Number)
const menu = ref(null)
let targetIndex
let nextId = 1

function addNode(operation) {
  const index = insertAt.value
  nodes.value.splice(index, 0, { id: nextId++, ...operation })
  insertAt.value = null
  emit('select', nodes.value[index])
}

function showMenu(event, index) {
  targetIndex = index
  const popup = menu.value
  popup.showPopover()
  popup.style.left = `${Math.min(event.clientX, innerWidth - popup.offsetWidth - 4)}px`
  popup.style.top = `${Math.min(event.clientY, innerHeight - popup.offsetHeight - 4)}px`
}

function deleteNode() {
  menu.value.hidePopover()
  const [removed] = nodes.value.splice(targetIndex, 1)
  if (insertAt.value > targetIndex) insertAt.value--
  if (removed === props.selected) emit('select', null)
}
</script>

<template>
  <div class="nodes">
    <div ref="menu" class="menu" popover>
      <button type="button" autofocus @click="deleteNode">
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <path d="M2 4h12M6 4V2h4v2M3.5 4l.7 9a1 1 0 0 0 1 1h5.6a1 1 0 0 0 1-1l.7-9M6.5 7v4M9.5 7v4" />
        </svg>
        删除
      </button>
    </div>
    <button v-if="!nodes.length" class="empty" type="button" @click="insertAt = 0">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
      添加节点
    </button>
    <template v-for="(node, index) in nodes" :key="node.id">
      <button type="button" class="card" :aria-current="node === selected"
              @click="emit('select', node)" @contextmenu.prevent="showMenu($event, index)">
        <NodeIcon :icon="node.icon" :tone="node.tone" />
        {{ node.name }}
      </button>
      <div class="connector">
        <button type="button" :aria-label="index === nodes.length - 1 ? '添加节点' : '插入节点'"
                @click="insertAt = index + 1">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
        </button>
      </div>
    </template>
  </div>
  <OperationPicker v-if="insertAt !== null" @choose="addNode" />
</template>

<style scoped>
.nodes {
  height: 100%;
  box-sizing: border-box;
  overflow: auto;
  padding: 32px 0;
  font-size: 14px;
}

button {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 1px solid var(--control-border);
  background: var(--content-background);
  color: var(--icon-secondary);
  font: inherit;
  cursor: pointer;
}

button:hover { color: var(--accent); border-color: var(--accent); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

.card, .empty {
  box-sizing: border-box;
  width: 280px;
  margin-inline: auto;
  height: 56px;
  border-radius: 8px;
}

.empty {
  border: 2px dashed #A0A0A0;
  background: transparent;
  color: var(--text-muted);
  gap: 6px;
}

.card {
  justify-content: flex-start;
  color: var(--text-primary);
  gap: 12px;
  padding: 0 12px;
  background: var(--content-background);
  border: 1px solid var(--card-border);
  box-shadow: 0 2px 4px var(--shadow-light);
}

.card[aria-current="true"] {
  border-color: var(--accent);
}

.menu {
  inset: auto;
  margin: 0;
  padding: 4px;
  background: #FCFCFC;
  border: 1px solid var(--card-border);
  border-radius: 8px;
  box-shadow: 0 4px 16px var(--shadow-medium);
}

.menu button {
  gap: 8px;
  padding: 7px 18px;
  color: var(--danger);
  background: transparent;
  border: 0;
  border-radius: 5px;
}

.menu button:hover { background: var(--danger-background); }
.menu button svg { fill: none; stroke-linejoin: round; }

.connector {
  display: grid;
  place-items: center;
  height: 48px;
  background: linear-gradient(var(--control-border), var(--control-border)) center / 1.5px 100% no-repeat;
}

.connector:last-child {
  background-size: 1.5px 50%;
  background-position: top center;
}

.connector button {
  width: 24px;
  height: 24px;
  border-radius: 50%;
}

button:where(:not(.card)) svg { width: 16px; height: 16px; fill: currentColor; }
button:where(:not(.card)) path { stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; }
</style>
