<script setup>
import { computed, nextTick, ref } from 'vue'
import EmptyFlow from './EmptyFlow.vue'
import FlowIcon from './FlowIcon.vue'
import FlowPanels from './FlowPanels.vue'

const limit = 10
const flows = ref([])
const active = ref(null)
const full = computed(() => flows.value.length >= limit)

function select(id) {
  active.value = id
  nextTick(() => document.getElementById(`tab-${id}`).focus())
}

function create() {
  if (full.value) return
  const id = crypto.randomUUID()
  flows.value.push({ id, name: '流程' })
  select(id)
}

function close(index) {
  const [removed] = flows.value.splice(index, 1)
  if (removed.id !== active.value) return
  const neighbor = flows.value[index] ?? flows.value[index - 1]
  if (neighbor) select(neighbor.id)
  else active.value = null
}
</script>

<template>
  <EmptyFlow v-if="!flows.length" @create="create" />
  <template v-else>
    <div class="bar">
      <div role="tablist" aria-label="流程">
        <div v-for="({ id, name }, index) in flows" :key="id" class="tab">
          <button
            :id="`tab-${id}`"
            role="tab"
            :aria-selected="active === id"
            :aria-controls="`panel-${id}`"
            :tabindex="active === id ? 0 : -1"
            @click="select(id)"
            @keydown.left.prevent="select(flows.at(index - 1).id)"
            @keydown.right.prevent="select(flows[(index + 1) % flows.length].id)"
            @keydown.home.prevent="select(flows[0].id)"
            @keydown.end.prevent="select(flows.at(-1).id)"
            @keydown.delete="close(index)"
          >
            <FlowIcon width="16" height="16" />
            {{ name }}
          </button>
          <button class="close" :aria-label="`关闭${name}`" tabindex="-1" @click="close(index)">
            <svg width="12" height="12" aria-hidden="true"><path d="m2 2 8 8m0-8-8 8" /></svg>
          </button>
        </div>
      </div>
      <button class="add" :disabled="full" aria-label="新建流程"
              :title="full ? `最多同时打开 ${limit} 个流程` : '新建流程'" @click="create">
        <svg width="16" height="16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
      </button>
    </div>
    <section v-for="{ id } in flows" :id="`panel-${id}`" :key="id" role="tabpanel"
             :aria-labelledby="`tab-${id}`" :hidden="id !== active">
      <FlowPanels />
    </section>
  </template>
</template>

<style scoped>
.bar, [role="tablist"] {
  display: flex;
  gap: 4px;
  min-width: 0;
}

.bar {
  padding: 4px 10px 0;
  border-bottom: 1px solid var(--control-border);
  background: var(--app-background);
}

.tab {
  position: relative;
  width: 148px;
  min-width: 0;
}

button {
  border: 0;
  background: transparent;
  color: var(--icon-secondary);
  font-family: inherit;
}

button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }
button:where(:enabled):hover { background: var(--control-hover); }
button:where(:enabled):active { background: var(--control-pressed); }

[role="tab"] {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  height: 36px;
  padding: 0 30px 0 12px;
  border-radius: 8px 8px 0 0;
  color: var(--text-secondary);
  font-size: 13px;
  white-space: nowrap;
}

[role="tab"] svg { color: var(--icon-secondary); }
[aria-selected="true"] svg { color: var(--accent); }

.tab [aria-selected="true"] {
  background: var(--content-background);
  color: var(--text-primary);
  font-weight: 600;
}

[aria-selected="true"]::after {
  content: "";
  position: absolute;
  inset: auto 12px 0;
  height: 3px;
  border-radius: 2px;
  background: var(--accent);
}

.close, .add {
  display: grid;
  place-items: center;
  padding: 0;
  border-radius: 5px;
}

.close {
  position: absolute;
  top: 7px;
  right: 5px;
  width: 22px;
  height: 22px;
}

.add {
  flex: 0 0 30px;
  height: 30px;
  margin-top: 3px;
  color: var(--icon-primary);
}

.add:disabled { color: var(--icon-disabled); }
svg { stroke: currentColor; stroke-linecap: round; }
</style>
