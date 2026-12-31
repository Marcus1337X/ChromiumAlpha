<script setup>
import { ref } from 'vue'
import FlowIcon from './FlowIcon.vue'
import FlowNodes from './nodes/FlowNodes.vue'
import { conditions } from './nodes/operations.js'

defineProps({ nodes: Array })
const selectedNode = ref(null)
const insertAt = ref(null)

function onBackgroundClick(event) {
  if (event.target.closest('button, [popover], [role="dialog"]')) return
  if (insertAt.value !== null) insertAt.value = null
  else if (!event.target.closest('aside')) selectedNode.value = null
}
</script>

<template>
  <div class="panels" :class="{ expanded: selectedNode }" @click="onBackgroundClick">
    <section>
      <h2>
        <FlowIcon />
        流程编排
      </h2>
      <div class="canvas">
        <FlowNodes v-model:insert-at="insertAt" :nodes="nodes" :selected="selectedNode"
                   @select="selectedNode = $event?.type === 'end' ? null : $event" />
      </div>
      <svg v-if="selectedNode" class="collapse-hint" viewBox="0 0 20 20" aria-hidden="true">
        <path d="m4 5 5 5-5 5m7-10 5 5-5 5" />
      </svg>
    </section>
    <Transition name="settings" @before-leave="el => el.inert = true">
      <aside v-if="selectedNode">
        <h2>
          <svg viewBox="0 0 20 20" aria-hidden="true">
            <path d="M2 6h8m5 0h3M2 14h3m5 0h8" />
            <circle cx="12.5" cy="6" r="2.5" />
            <circle cx="7.5" cy="14" r="2.5" />
          </svg>
          参数设置
          <span :key="selectedNode.id" class="current-node" aria-live="polite">{{ selectedNode.name }}</span>
        </h2>
        <label v-if="selectedNode.type === 'condition'" class="condition-field">
          判断条件
          <select v-model="selectedNode.condition">
            <option disabled value="">请选择条件</option>
            <option v-for="condition in conditions" :key="condition">{{ condition }}</option>
          </select>
        </label>
        <label v-if="selectedNode.name === '打开网页'" class="condition-field">
          网址
          <input v-model.trim="selectedNode.url" type="url" placeholder="https://example.com">
        </label>
        <label v-if="['点击元素','输入文本','等待元素'].includes(selectedNode.name) || selectedNode.condition === '元素存在'" class="condition-field">
          CSS 选择器
          <input v-model.trim="selectedNode.selector" placeholder="#search">
        </label>
        <label v-if="selectedNode.name === '输入文本' || ['文本匹配','网址匹配'].includes(selectedNode.condition)" class="condition-field">
          {{ selectedNode.name === '输入文本' ? '输入内容' : '包含内容' }}
          <input v-model="selectedNode.text">
        </label>
        <label v-if="selectedNode.name === '定时等待'" class="condition-field">
          等待时间（秒）
          <input v-model.number="selectedNode.seconds" type="number" min="0.1" max="3600" step="0.1">
        </label>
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
  min-height: 0;
}

.canvas {
  position: relative;
  flex: 1;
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
  background: #F3F6FA;
  border-bottom: 1px solid var(--control-border);
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
}

.condition-field {
  display: grid;
  gap: 8px;
  margin: 16px;
  font-size: 14px;
}

select, input {
  padding: 7px 10px;
  border: 1px solid var(--control-border);
  border-radius: 6px;
  background: var(--content-background);
  color: inherit;
  font: inherit;
}

select:focus-visible, input:focus-visible { outline: 2px solid var(--focus); }

.current-node {
  animation: appear 140ms ease-out;
  padding: 0 8px;
  border: 1px solid var(--accent);
  border-radius: 5px;
  background: var(--accent-background);
  color: var(--accent-pressed);
  font-size: 13px;
  font-weight: 600;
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
</style>
