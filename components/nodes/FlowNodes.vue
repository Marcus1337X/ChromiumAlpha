<script setup>
import { computed, ref } from 'vue'
import FlowSequence from './FlowSequence.vue'
import OperationPicker from './OperationPicker.vue'
import { stepLabels, walk } from './tree.js'
import { nextName } from '../variables/model.js'

const props = defineProps({ selected: Object, nodes: Array, flow: Object })
const emit = defineEmits(['select'])
const insertAt = defineModel('insertAt', Object)
const menu = ref(null)
const labels = computed(() => stepLabels(props.nodes))
let target

function addNode(operation) {
  const { list, index } = insertAt.value
  let id = Date.now()
  for (const { node } of walk(props.nodes)) id = Math.max(id, node.id + 1)
  const node = { id, ...operation }
  if (node.type === 'check') node.branches = [{ label: '成立', nodes: [] }, { label: '否则', nodes: [] }]
  if (node.type === 'loop') node.branches = [{ label: '循环体', nodes: [] }]
  if (node.output) node.variable = nextName(props.flow, node.output)
  list.splice(index, 0, node)
  insertAt.value = null
  emit('select', null)
}

function showMenu({ event, list, index }) {
  target = { list, index }
  const popup = menu.value
  popup.showPopover()
  popup.style.left = `${Math.min(event.clientX, innerWidth - popup.offsetWidth - 4)}px`
  popup.style.top = `${Math.min(event.clientY, innerHeight - popup.offsetHeight - 4)}px`
}

function containsSelection(node) {
  return node === props.selected || node.branches?.some(lane => lane.nodes.some(containsSelection))
}

function deleteNode() {
  menu.value.hidePopover()
  const node = target.list[target.index]
  const removedIds = new Set([...walk([node])].map(entry => entry.node.id))
  for (const { node: owner } of walk(props.nodes)) {
    if (removedIds.has(owner.id)) continue
    const source = owner.branches?.find(lane => removedIds.has(lane.next))
    if (source) {
      window.alert('请先修改「' + labels.value.get(owner.id) + '」的' + source.label + '分支去向')
      return
    }
  }
  if (node.branches?.some(lane => lane.nodes.length) && !window.confirm('删除该节点及其内部所有步骤？')) return
  const [removed] = target.list.splice(target.index, 1)
  insertAt.value = null
  if (containsSelection(removed)) emit('select', null)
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
    <button v-if="!nodes.length" class="empty" type="button" @click="insertAt = { list: nodes, index: 0 }">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
      添加节点
    </button>
    <FlowSequence v-else :nodes="nodes" :labels="labels" :selected="selected" @select="emit('select', $event)"
                  @insert="insertAt = $event" @menu="showMenu" />
  </div>
  <Transition name="surface" @before-leave="el => { el.inert = true; el.ariaHidden = 'true' }">
    <OperationPicker v-if="insertAt" :in-loop="insertAt.inLoop" :depth="insertAt.depth" @choose="addNode" />
  </Transition>
</template>

<style scoped>
.nodes {
  height: 100%;
  box-sizing: border-box;
  overflow: auto;
  padding: 32px 0 66px;
  scroll-padding-bottom: 66px;
  font-size: var(--ui-heading);
}

button {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  background: transparent;
  font: inherit;
  cursor: pointer;
}

button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

.empty {
  width: 280px;
  margin-inline: auto;
  height: 56px;
  border-radius: 8px;
  border: 2px dashed #A0A0A0;
  color: var(--text-muted);
  gap: 6px;
}

.empty:hover { color: var(--accent); border-color: var(--accent); }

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
  border: 0;
  border-radius: 5px;
}

.menu button:hover { background: var(--danger-background); }
button svg { width: 16px; height: 16px; fill: none; stroke-linejoin: round; }
button path { stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; }
</style>
