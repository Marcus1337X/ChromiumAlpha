<script setup>
import { ref, watch, onMounted, defineAsyncComponent } from 'vue'
import { editor, loadScripts } from './scripts/library.js'
import { api, busy, status, notify } from './execution.js'
import EmptyFlow from './EmptyFlow.vue'
import FlowPanels from './FlowPanels.vue'
import FlowControls from './FlowControls.vue'
import FlowSwitcher from './FlowSwitcher.vue'
import { walk } from './nodes/tree.js'
import { categories } from './nodes/operations.js'

const limit = 10
const ScriptLibrary = defineAsyncComponent(() => import('./scripts/ScriptLibrary.vue'))
const flows = ref([])
const active = ref(null)
let saving = Promise.resolve()
defineExpose({ flush: () => saving })

function nextFlowName() {
  const names = new Set(flows.value.map(flow => flow.name))
  let number = 1
  while (true) {
    const name = '流程 ' + String(number++).padStart(2, '0')
    if (!names.has(name)) return name
  }
}

onMounted(async () => {
  if (!api) return
  try {
    flows.value = JSON.parse(await api.Load())
    active.value = flows.value[0]?.id
    watch(flows, value => {
      const data = JSON.stringify(value)
      saving = saving.then(() => api.Save(data)).catch(notify)
    }, { deep: true })
    for (const flow of flows.value) {
      if (flow.name === '流程') flow.name = nextFlowName()
      for (const { node } of walk(flow.nodes)) {
        if (node.failure === '异常处理' || node.failure === '重试操作') {
          delete node.failure
          delete node.branches
          delete node.retries
          delete node.retryDelay
        }
        if (node.name === '终止环境') {
          Object.assign(node, categories[0].actions.find(action => action.type === 'end'))
        }
      }
    }
    await loadScripts()
  } catch (error) {
    notify(error)
  }
})

function create() {
  const id = crypto.randomUUID()
  flows.value.push({ id, name: nextFlowName(), nodes: [], headless: false })
  active.value = id
}

function remove(index) {
  if (busy.value && flows.value[index].id === status.value.Flow) return notify('请先停止流程')
  const [removed] = flows.value.splice(index, 1)
  if (removed.id === active.value) {
    active.value = (flows.value[index] ?? flows.value[index - 1])?.id ?? null
  }
}
</script>

<template>
  <EmptyFlow v-if="!flows.length" @create="create" />
  <section v-for="flow in flows" v-show="flow.id === active" :key="flow.id" :aria-label="flow.name">
    <FlowPanels :flow="flow" :active="flow.id === active">
      <FlowControls :flow="flow">
        <FlowSwitcher v-if="flow.id === active" :current="flow" :flows="flows" :limit="limit"
                      @select="active = $event" @create="create" @remove="remove" />
      </FlowControls>
    </FlowPanels>
  </section>
  <ScriptLibrary v-if="editor" :flows="flows" />
</template>

<style scoped>
section { position: relative; min-height: 0; }
</style>
