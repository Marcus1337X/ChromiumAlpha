<script setup>
import { ref } from 'vue'
import NodeIcon from './NodeIcon.vue'

const nodes = ref([])
const icons = ['browser', 'pointer', 'clock']

function addNode(index) {
  const count = nodes.value.length
  nodes.value.splice(index, 0, {
    name: `节点${String(count + 1).padStart(2, '0')}`,
    icon: icons[count % icons.length],
  })
}
</script>

<template>
  <div class="nodes">
    <button v-if="!nodes.length" class="empty" type="button" @click="addNode(0)">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
      添加节点
    </button>
    <template v-for="(node, index) in nodes" :key="node.name">
      <div class="card">
        <NodeIcon :icon="node.icon" />
        {{ node.name }}
        <button class="more" type="button" disabled :aria-label="node.name + '更多选项'">
          <svg viewBox="0 0 16 16" aria-hidden="true">
            <circle v-for="x in [3, 8, 13]" :key="x" :cx="x" cy="8" r="1.25" />
          </svg>
        </button>
      </div>
      <div class="connector">
        <button type="button" :aria-label="index === nodes.length - 1 ? '添加节点' : '插入节点'"
                @click="addNode(index + 1)">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.nodes {
  width: 280px;
  margin-inline: auto;
  padding-block: 32px;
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
}

button:enabled { cursor: pointer; }
button:enabled:hover { color: var(--accent); border-color: var(--accent); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

.card, .empty {
  box-sizing: border-box;
  width: 100%;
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
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px;
  background: var(--content-background);
  border: 1px solid var(--card-border);
  box-shadow: 0 2px 4px var(--shadow-light);
}

.more {
  margin-left: auto;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 5px;
}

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

button svg { width: 16px; height: 16px; fill: currentColor; }
button path { stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; }
</style>
