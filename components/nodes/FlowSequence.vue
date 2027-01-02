<script setup>
import { computed, reactive } from 'vue'
import NodeIcon from './NodeIcon.vue'
import { nodeLabel } from './operations.js'
import { busy, status } from '../execution.js'

const props = defineProps({
  nodes: { type: Array, required: true },
  branch: String,
  depth: { type: Number, default: 0 },
  inLoop: Boolean,
  selected: Object,
})
const emit = defineEmits(['select', 'insert', 'menu'])

function endsFlow(node) {
  return node.type === 'end' || node.type === 'exit' ||
    (node.branches?.length === 2 && node.branches.every(lane => lane.nodes.some(endsFlow)))
}

// Keep unreachable nodes in the model so removing an end restores the path.
const endIndex = computed(() => props.nodes.findIndex(endsFlow))
const visibleNodes = computed(() => endIndex.value < 0
  ? props.nodes
  : props.nodes.slice(0, endIndex.value + 1))

const collapsed = reactive(new Set())
const activePath = computed(() => new Map((busy.value ? status.value.Path ?? [] : []).map(item => [item.ID, item])))
function toggle(lane) {
  if (collapsed.has(lane)) collapsed.delete(lane)
  else collapsed.add(lane)
}

function addAfter(index) {
  emit('insert', { list: props.nodes, index, inLoop: props.inLoop, depth: props.depth })
}
</script>

<template>
  <div class="sequence" :class="{ branch }">
    <template v-for="(node, index) in visibleNodes" :key="node.id">
      <button type="button" class="card" :aria-current="node === selected"
              :class="{ executing: busy && status.Node === node.id }"
              @click="emit('select', node)"
              @contextmenu.prevent="emit('menu', { event: $event, list: nodes, index })">
        <NodeIcon :icon="node.icon" :tone="node.tone" />
        <span class="node-name" :title="nodeLabel(node)">{{ nodeLabel(node) }}</span>
        <span v-if="node.type && node.branches && node.failure !== '异常处理'" class="condition">
          {{ activePath.get(node.id)?.Progress || node.operator }}
        </span>
      </button>
      <div v-if="node.branches" :class="node.failure === '异常处理' ? 'handler' : node.type === 'loop' ? 'loop' : 'fork'">
        <div v-for="(lane, side) in node.branches" :key="lane.label" class="lane"
             :class="{ active: activePath.get(node.id)?.Lane === side, ended: (node.type === 'check' ? side === 1 && !node.skipOnMiss && !node.resumeOnMatch : !!lane.next) || lane.nodes.some(endsFlow) }">
          <button class="lane-label"
                  :class="node.type !== 'loop' && (side || node.failure === '异常处理' ? 'failure' : 'success')"
                  :aria-expanded="!collapsed.has(lane)" @click="toggle(lane)">
            <NodeIcon v-if="node.type !== 'loop'" class="outcome" :icon="side || node.failure === '异常处理' ? 'alertCircle' : 'done'" />
            {{ lane.label }}<span v-if="collapsed.has(lane)"> ({{ lane.nodes.length }})</span>
            <svg class="chevron" viewBox="0 0 12 12" aria-hidden="true"><path d="M2 4l4 4 4-4" /></svg>
          </button>
          <FlowSequence v-if="!collapsed.has(lane)" :nodes="lane.nodes" :branch="lane.label" :selected="selected"
                        :depth="depth + 1" :in-loop="inLoop || node.type === 'loop'"
                        @select="emit('select', $event)" @insert="emit('insert', $event)"
                        @menu="emit('menu', $event)" />
          <div v-else class="folded" />
          <span v-if="node.type === 'check' && side === 0 && !lane.nodes.some(endsFlow)" class="resume">汇入主流程</span>
          <div v-if="node.type === 'check' && side === 1 && !lane.nodes.some(endsFlow) && !collapsed.has(lane)" class="recheck">
            <span class="recheck-title"><NodeIcon icon="refresh" />复查原条件</span>
            <div class="fork">
              <div class="lane" :class="{ ended: !node.resumeOnMatch }">
                <strong class="success">成功</strong>
                <button type="button" class="destination toggle-exit match" :class="{ skip: node.resumeOnMatch }" :disabled="busy"
                        :title="node.resumeOnMatch ? '切换为返回成功分支' : '切换为直接汇入主流程'"
                        @click="node.resumeOnMatch = !node.resumeOnMatch">
                  <NodeIcon :icon="node.resumeOnMatch ? 'forward' : 'branch'" />
                  {{ node.resumeOnMatch ? '直接汇入主流程' : '返回成功分支' }}
                </button>
              </div>
              <div class="lane" :class="{ ended: !node.skipOnMiss }">
                <strong class="failure">失败</strong>
                <button type="button" class="destination toggle-exit" :class="{ skip: node.skipOnMiss }" :disabled="busy"
                        :title="node.skipOnMiss ? '切换为结束流程' : '切换为跳过步骤'"
                        @click="node.skipOnMiss = !node.skipOnMiss">
                  <NodeIcon :icon="node.skipOnMiss ? 'forward' : 'stop'" />
                  {{ node.skipOnMiss ? '跳过步骤' : '结束流程' }}
                </button>
              </div>
            </div>
          </div>
          <span v-if="node.failure === '异常处理' && !collapsed.has(lane) && !lane.nodes.some(endsFlow)" class="retry">
            <NodeIcon icon="refresh" />重试原操作一次
          </span>
        </div>
      </div>
      <div v-if="index !== endIndex" class="connector">
        <button type="button" :title="index === nodes.length - 1 ? '添加节点' : '插入节点'"
                :aria-label="(branch || '') + (index === nodes.length - 1 ? '添加节点' : '插入节点')"
                @click="addAfter(index + 1)">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
        </button>
      </div>
    </template>
    <div v-if="!nodes.length" class="connector">
      <button type="button" :title="branch + '添加节点'" :aria-label="branch + '添加节点'" @click="addAfter(0)">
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
  transition: border-color 120ms, color 120ms;
}

button:hover { color: var(--accent); border-color: var(--accent); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

.card {
  animation: appear 150ms ease-out;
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

.recheck { font-size: 13px; text-align: center; }
.recheck-title { display: inline-flex; align-items: center; gap: 5px; color: var(--text-secondary); }
.recheck-title svg { width: 14px; height: 14px; }
.recheck > .fork > .lane { min-width: 110px; gap: 8px; }
.recheck .success { color: var(--success); }
.recheck .failure { color: var(--danger); }
.recheck .destination { font-size: 12px; }

.card[aria-current="true"] { border-color: var(--accent); }
.card > svg { flex: none; }
.node-name { min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.card.executing { box-shadow: 0 0 0 2px var(--accent), 0 3px 8px var(--shadow-medium); }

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

.fork, .loop {
  display: flex;
  justify-content: center;
  width: max-content;
  margin-inline: auto;
  padding-top: 20px;
  background: var(--line) center top / 1.5px 20px no-repeat;
}
.lane {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 140px;
}
.fork > .lane { padding: 16px 10px; }
.fork > .lane::before, .fork > .lane::after {
  content: "";
  position: absolute;
  width: 50%;
  height: 16px;
  box-sizing: border-box;
  border: 1.5px solid var(--control-border);
}
.fork > .lane:first-child::before, .fork > .lane:first-child::after { right: 0; border-right: 0; }
.fork > .lane:last-child::before, .fork > .lane:last-child::after { left: 0; border-left: 0; }
.fork > .lane::before { top: 0; border-bottom: 0; }
.fork > .lane::after { bottom: 0; border-top: 0; }
.fork > .lane:first-child::before { border-top-left-radius: 12px; }
.fork > .lane:last-child::before { border-top-right-radius: 12px; }
.fork > .lane:first-child::after { border-bottom-left-radius: 12px; }
.fork > .lane:last-child::after { border-bottom-right-radius: 12px; }
.fork:has(> .ended) { display: grid; grid-template-columns: 1fr 1fr; }
.fork > .ended::after { display: none; }
.handler {
  display: grid;
  grid-template-columns: 1fr 1fr;
  padding-block: 16px;
  background: var(--line) center / 1.5px 100% no-repeat;
}
.handler > .lane {
  grid-column: 2;
  padding-inline: 16px;
}
.handler > .lane::before {
  content: "";
  width: 50%;
  height: 14px;
  position: absolute;
  left: 0;
  top: 0;
  border-top: 1.5px solid var(--control-border);
  border-right: 1.5px solid var(--control-border);
  border-top-right-radius: 10px;
}
/* Keep nested recovery paths from doubling the canvas width at each level. */
.handler .handler {
  position: relative;
  grid-template-columns: 24px 1fr;
  padding-block: 30px;
  background-size: 1.5px 16px;
  background-position: center top, center bottom;
  background-image: var(--line), var(--line);
}
.handler .handler::before {
  content: "";
  position: absolute;
  inset: 16px 50% 16px 24px;
  border: 1.5px solid var(--control-border);
  border-right: 0;
  border-radius: 10px 0 0 10px;
}
.handler .handler > .lane::before { top: -14px; }
.handler .handler > .lane > .lane-label { margin-top: 0; }
.handler > .lane > .lane-label { position: relative; margin-top: 14px; }
.handler > .lane > .branch { flex: none; }
.retry {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--text-secondary);
  font-size: 12px;
}
.retry svg { width: 14px; height: 14px; }
.resume {
  font-size: var(--ui-body);
  color: var(--success);
  line-height: 24px;
}
.branch:has(> .fork:last-child)::after {
  content: "";
  flex: 1 0 16px;
  background: var(--line) center / 1.5px 100% no-repeat;
}
.destination {
  display: block;
  max-width: 260px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  padding: 3px 10px;
  font-size: var(--ui-body);
  color: var(--danger);
  border-radius: 6px;
}
.destination.toggle-exit { display: inline-flex; gap: 5px; align-items: center; }
.toggle-exit svg { width: 14px; height: 14px; }
.toggle-exit.match { color: var(--success); }
.toggle-exit.match:not(.skip):enabled:hover { background: var(--success-background); }
.toggle-exit.skip { color: var(--accent-pressed); }
.toggle-exit:enabled:hover { border-color: currentColor; background: var(--danger-background); }
.toggle-exit.skip:enabled:hover { background: var(--accent-background); }
.toggle-exit:disabled { cursor: default; }
.lane-label {
  gap: 4px;
  padding: 2px 8px;
  border: none;
  background: transparent;
  font-weight: 600;
  line-height: 20px;
  border-radius: 6px;
}
.lane-label svg { width: 12px; height: 12px; fill: none; stroke: currentColor; stroke-width: 1.5; }
.lane-label[aria-expanded=false] .chevron { transform: rotate(-90deg); }
.lane-label:hover, .active > .lane-label { background: var(--accent-background); color: var(--accent-pressed); }
.lane-label.success { color: var(--success); background: var(--success-background); }
.lane-label.failure { color: var(--danger); background: var(--danger-background); }
.lane-label:is(.success, .failure) { border-radius: 12px; padding-inline: 10px; }
.lane-label .outcome { width: 15px; height: 15px; stroke-width: 2; }
.lane-label:is(.success, .failure):hover { box-shadow: inset 0 0 0 1px currentColor; }
.active > .lane-label:is(.success, .failure) { box-shadow: 0 0 0 2px var(--accent); }
.folded { flex: 1 0 24px; width: 100%; background: var(--line) center / 1.5px 100% no-repeat; }
.loop > .lane::after {
  content: "循环结束";
  font-size: var(--ui-body);
  color: var(--text-secondary);
  line-height: 24px;
}
.loop > .lane.ended::after { margin-top: 10px; }
.branch:empty, .branch:not(:has(> .card)) { min-width: 140px; }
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
