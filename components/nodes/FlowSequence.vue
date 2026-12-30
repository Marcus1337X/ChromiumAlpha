<script setup>
import NodeIcon from './NodeIcon.vue'

const props = defineProps({
  nodes: { type: Array, required: true },
  branch: String,
  continuation: Object,
  selected: Object,
})
const emit = defineEmits(['select', 'insert', 'menu'])

function addAfter(index) {
  emit('insert', { list: props.nodes, index })
}
</script>

<template>
  <div class="sequence" :class="{ branch }">
    <template v-for="(node, index) in nodes" :key="node.id">
      <button type="button" class="card" :aria-current="node === selected"
              @click="emit('select', node)"
              @contextmenu.prevent="emit('menu', { event: $event, list: nodes, index })">
        <NodeIcon :icon="node.icon" :tone="node.tone" />
        {{ node.name }}
        <span v-if="node.condition" class="condition">{{ node.condition }}</span>
      </button>
      <div v-if="node.branches" class="fork">
        <div v-for="lane in node.branches" :key="lane.label" class="lane">
          <span>{{ lane.label }}</span>
          <FlowSequence :nodes="lane.nodes" :branch="lane.label" :selected="selected"
                        :continuation="nodes[index + 1] ?? continuation"
                        @select="emit('select', $event)" @insert="emit('insert', $event)"
                        @menu="emit('menu', $event)" />
        </div>
      </div>
      <div class="connector">
        <button type="button" :aria-label="(branch || '') + (index === nodes.length - 1 ? '添加节点' : '插入节点')"
                @click="addAfter(index + 1)">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
        </button>
      </div>
    </template>
    <div v-if="!nodes.length" class="connector">
      <button type="button" :aria-label="branch + '添加节点'"
              :title="continuation ? '空分支直接汇合，继续执行「' + continuation.name + '」' : '空分支直接汇合，流程结束'"
              @click="addAfter(0)">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.sequence {
  --line: linear-gradient(var(--control-border), var(--control-border));
  width: max-content;
  min-width: 280px;
  margin-inline: auto;
}

button {
  display: flex;
  align-items: center;
  padding: 0;
  border: 1px solid var(--control-border);
  background: var(--content-background);
  color: var(--icon-secondary);
  font: inherit;
  cursor: pointer;
}

button:hover { color: var(--accent); border-color: var(--accent); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

.card {
  width: 280px;
  height: 56px;
  margin-inline: auto;
  gap: 12px;
  padding: 0 12px;
  color: var(--text-primary);
  border-color: var(--card-border);
  border-radius: 8px;
  box-shadow: 0 2px 4px var(--shadow-light);
}

.card[aria-current="true"] { border-color: var(--accent); }

.condition {
  margin-left: auto;
  font-size: 12px;
  color: var(--text-secondary);
}

.connector {
  display: grid;
  place-items: center;
  height: 48px;
  background: var(--line) center / 1.5px 100% no-repeat;
}

.sequence:not(.branch) > .connector:last-child {
  background-size: 1.5px 50%;
  background-position: top center;
}

.connector button {
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
}

.connector svg {
  width: 16px;
  height: 16px;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
}

.fork {
  --gap: 24px;
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--gap);
  width: max-content;
  margin-inline: auto;
  padding: 36px 0 16px;
  background: var(--line) center top / 1.5px 20px no-repeat;
}

/* The two bends span the distance between the lane centers. */
.fork::before, .fork::after {
  content: "";
  position: absolute;
  justify-self: center;
  width: calc(50% + var(--gap) / 2);
  height: 16px;
  box-sizing: border-box;
  border: 1.5px solid var(--control-border);
}

.fork::before {
  top: 20px;
  border-bottom: none;
  border-radius: 12px 12px 0 0;
}

.fork::after {
  bottom: 0;
  border-top: none;
  border-radius: 0 0 12px 12px;
}

.lane {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.lane > span {
  font-size: 13px;
  font-weight: 600;
  line-height: 22px;
  color: var(--text-secondary);
}

.branch {
  display: flex;
  flex-direction: column;
  flex: 1;
}

/* Extend the line above the final button so both lanes end at the same height. */
.branch > .connector:last-child {
  flex: 1 0 48px;
  box-sizing: border-box;
  align-items: end;
  padding-bottom: 12px;
}

.branch:has(> .card) {
  padding-top: 12px;
  background: var(--line) center top / 1.5px 12px no-repeat;
}
</style>
