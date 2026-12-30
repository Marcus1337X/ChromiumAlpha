<script setup>
import { computed, ref, useId } from 'vue'
import FlowIcon from './FlowIcon.vue'
import FlowControls from './FlowControls.vue'
import FlowNodes from './nodes/FlowNodes.vue'
import NodeIcon from './nodes/NodeIcon.vue'

const settingsId = useId()
const expanded = ref(false)
const selectedNode = ref(null)
const toggleLabel = computed(() => expanded.value ? '收起参数设置' : '展开参数设置')

function selectNode(node) {
  selectedNode.value = node
  if (node) expanded.value = true
}
</script>

<template>
  <div class="panels" :class="{ expanded }">
    <section>
      <h2>
        <FlowIcon />
        流程编排
      </h2>
      <div class="canvas">
        <FlowNodes :selected="selectedNode" @select="selectNode" />
      </div>
      <FlowControls />
      <button
        type="button"
        :aria-controls="settingsId"
        :aria-expanded="expanded"
        :aria-label="toggleLabel"
        :title="toggleLabel"
        @click="expanded = !expanded"
      >
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path d="M12.5 5 7.5 10l5 5" />
        </svg>
      </button>
    </section>
    <aside v-show="expanded" :id="settingsId">
      <h2>
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path d="M2 6h8m5 0h3M2 14h3m5 0h8" />
          <circle cx="12.5" cy="6" r="2.5" />
          <circle cx="7.5" cy="14" r="2.5" />
        </svg>
        参数设置
      </h2>
      <div class="current-node" aria-live="polite">
        <template v-if="selectedNode">
          <NodeIcon :icon="selectedNode.icon" />
          <div>当前节点<strong>{{ selectedNode.name }}</strong></div>
        </template>
        <span v-else>请选择要设置的节点</span>
      </div>
    </aside>
  </div>
</template>

<style scoped>
.panels {
  display: grid;
  grid-template-columns: 1fr;
  height: 100%;
  background: var(--panel-background);
}

.panels.expanded { grid-template-columns: 3fr 2fr; }

section {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.canvas {
  flex: 1;
  contain: size;
  overflow: auto;
  background: var(--canvas-background);
}

button {
  position: absolute;
  top: 50%;
  right: 0;
  translate: 0 -50%;
  display: grid;
  place-items: center;
  width: 28px;
  height: 48px;
  padding: 0;
  border: 1px solid var(--control-border);
  border-right: none;
  border-radius: 8px 0 0 8px;
  background: var(--content-background);
  cursor: pointer;
}

button:hover { background: var(--control-hover); }
button:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -3px; }
.expanded button {
  z-index: 2;
  border-color: var(--card-border);
  box-shadow: -3px 2px 8px var(--shadow-medium);
}
.expanded button svg { rotate: 180deg; }

aside {
  z-index: 1;
  border-left: 1px solid var(--card-border);
  background: var(--content-background);
  box-shadow: -2px 0 4px var(--shadow-light), -6px 0 18px var(--shadow-medium);
  clip-path: inset(0 0 0 -40px);
}

h2 {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin: 0;
  padding: 12px 16px;
  border-bottom: 1px solid var(--control-border);
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
}

.current-node {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 16px;
  color: var(--text-secondary);
  font-size: 13px;
}

.current-node strong {
  display: block;
  font-size: 15px;
  color: var(--text-primary);
}

h2 svg, button svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: var(--icon-primary);
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
