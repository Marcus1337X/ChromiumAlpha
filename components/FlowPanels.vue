<script setup>
import { ref, watch } from 'vue'
import FlowIcon from './FlowIcon.vue'
import NodeIcon from './nodes/NodeIcon.vue'
import { openScripts } from './scripts/library.js'
import VariableList from './variables/VariableList.vue'
import FlowNodes from './nodes/FlowNodes.vue'
import { nodeLabel } from './nodes/operations.js'
import NodeParameters from './parameters/NodeParameters.vue'

const props = defineProps({ flow: Object, active: Boolean })
const variablesOpen = ref(false)
const selectedNode = ref(null)
const insertAt = ref(null)
watch(() => props.active, active => {
  if (!active) {
    variablesOpen.value = false
    selectedNode.value = null
    insertAt.value = null
  }
})

function onBackgroundClick(event) {
  if (event.target.closest('button, [popover], [role="dialog"]')) return
  if (insertAt.value !== null) insertAt.value = null
  else if (!event.target.closest('aside')) {
    selectedNode.value = null
    variablesOpen.value = false
  }
}
</script>

<template>
  <div class="panels" :class="{ expanded: selectedNode || variablesOpen }" @click="onBackgroundClick">
    <section>
      <h2>
        <FlowIcon />
        流程编排
        <button class="scripts" title="脚本库" aria-label="脚本库" @click="openScripts()"><NodeIcon icon="code" /></button>
        <button class="variables" title="变量列表" aria-label="变量列表" :aria-pressed="variablesOpen" @click="variablesOpen = !variablesOpen; selectedNode = null; insertAt = null">
          <NodeIcon icon="variable" />
        </button>
      </h2>
      <div class="canvas">
        <FlowNodes v-model:insert-at="insertAt" :nodes="flow.nodes" :flow="flow" :selected="selectedNode"
                   @select="selectedNode = $event; variablesOpen = false" />
        <slot />
      </div>
      <svg v-if="selectedNode" class="collapse-hint" viewBox="0 0 20 20" aria-hidden="true">
        <path d="m4 5 5 5-5 5m7-10 5 5-5 5" />
      </svg>
    </section>
    <Transition name="settings" @before-leave="el => el.inert = true">
      <aside v-if="selectedNode || variablesOpen">
        <h2 v-if="variablesOpen"><NodeIcon icon="variable" />变量列表</h2>
        <h2 v-else>
          <svg viewBox="0 0 20 20" aria-hidden="true">
            <path d="M2 6h8m5 0h3M2 14h3m5 0h8" />
            <circle cx="12.5" cy="6" r="2.5" />
            <circle cx="7.5" cy="14" r="2.5" />
          </svg>
          参数设置
          <span :key="selectedNode.id" class="current-node" :title="nodeLabel(selectedNode)">{{ nodeLabel(selectedNode) }}</span>
        </h2>
        <VariableList v-if="variablesOpen" :flow="flow" />
        <NodeParameters v-else :key="selectedNode.id" :node="selectedNode" :flow="flow" />
      </aside>
    </Transition>
  </div>
</template>

<style scoped>
.panels {
  --slide: 340ms cubic-bezier(.33, 0, .25, 1);
  display: grid;
  /* Keep settings at full width while the canvas moves its left edge. */
  grid-template-columns: 100% 40%;
  grid-template-rows: minmax(0, 1fr);
  overflow: clip;
  transition: grid-template-columns var(--slide);
  height: 100%;
  background: var(--panel-background);
}

.panels.expanded { grid-template-columns: 60% 40%; }

.settings-enter-active, .settings-leave-active {
  transition: box-shadow var(--slide);
}

aside.settings-enter-from, aside.settings-leave-to { box-shadow: none; }

section {
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}

.canvas {
  position: relative;
  flex: 1;
  container-type: inline-size;
  contain: size;
  background: var(--canvas-background);
}

.collapse-hint {
  position: absolute;
  top: 50%;
  right: 12px;
  translate: 0 -50%;
  width: 20px;
  height: 20px;
  stroke: var(--icon-secondary);
  pointer-events: none;
  animation: hint 1.6s ease-out forwards;
}

@keyframes hint {
  from { opacity: 0; transform: translateX(-8px); }
  25%, 65% { opacity: .65; transform: translateX(0); }
  to { opacity: 0; transform: translateX(4px); }
}

@media (prefers-reduced-motion: reduce) {
  .collapse-hint { animation: none; opacity: .45; }
}

aside {
  container-type: inline-size;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  min-width: 0;
  z-index: 1;
  border-left: 1px solid var(--card-border);
  background: var(--content-background);
  box-shadow: -2px 0 4px var(--shadow-light), -6px 0 18px var(--shadow-medium);
  clip-path: inset(0 0 0 -40px);
}

h2 {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin: 0;
  padding: 12px 16px;
  background: #F3F6FA;
  border-bottom: 1px solid var(--control-border);
  font-size: var(--ui-heading);
  font-weight: 600;
  line-height: 20px;
}

.scripts, .variables {
  position: absolute;
  right: 12px;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 5px 8px;
  color: inherit;
  border: none;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
}
.scripts { right: 48px; }
.scripts:hover, .variables:hover { background: var(--control-hover); }
.variables[aria-pressed=true] { background: var(--accent-background); color: var(--accent-pressed); }
.variables[aria-pressed=true] svg { stroke: currentColor; }
.current-node {
  min-width: 0;
  max-width: 50%;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  animation: appear 140ms ease-out;
  padding: 0 8px;
  border: 1px solid var(--accent);
  border-radius: 5px;
  background: var(--accent-background);
  color: var(--accent-pressed);
  font-size: var(--ui-body);
  font-weight: 400;
  line-height: 18px;
}

h2 svg, .collapse-hint {
  fill: none;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

h2 svg {
  width: 18px;
  height: 18px;
  stroke: var(--icon-primary);
}

@container (max-width: 340px) {
  h2 { padding-inline: 10px; }
}

@media (max-height: 620px) {
  h2 { padding-block: 9px; }
}
</style>
