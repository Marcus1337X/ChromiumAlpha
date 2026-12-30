<script setup>
import { ref } from 'vue'
import FlowIcon from './FlowIcon.vue'
import FlowControls from './FlowControls.vue'
import FlowNodes from './nodes/FlowNodes.vue'

const selectedNode = ref(null)

function clearSelection(event) {
  if (!event.target.closest('button, [popover]')) selectedNode.value = null
}
</script>

<template>
  <div class="panels" :class="{ expanded: selectedNode }">
    <section @click="clearSelection">
      <h2>
        <FlowIcon />
        流程编排
      </h2>
      <div class="canvas">
        <FlowNodes :selected="selectedNode" @select="selectedNode = $event" />
      </div>
      <FlowControls />
    </section>
    <aside v-if="selectedNode">
      <h2>
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path d="M2 6h8m5 0h3M2 14h3m5 0h8" />
          <circle cx="12.5" cy="6" r="2.5" />
          <circle cx="7.5" cy="14" r="2.5" />
        </svg>
        参数设置
        <span class="current-node" aria-live="polite">{{ selectedNode.name }}</span>
      </h2>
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

.expanded section::after {
  content: "";
  position: absolute;
  z-index: 2;
  top: 50%;
  right: -1px;
  translate: 0 -50%;
  width: 3px;
  height: 32px;
  border-radius: 2px;
  background: var(--accent);
  opacity: .45;
  pointer-events: none;
}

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
  padding: 0 8px;
  border: 1px solid var(--accent);
  border-radius: 5px;
  background: var(--accent-background);
  color: var(--accent-pressed);
  font-size: 13px;
  font-weight: 600;
  line-height: 18px;
}

h2 svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: var(--icon-primary);
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
