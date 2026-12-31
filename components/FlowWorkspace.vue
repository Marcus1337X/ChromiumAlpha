<script setup>
import { ref, watch, onMounted } from 'vue'
import { api, busy, status, notify } from './execution.js'
import EmptyFlow from './EmptyFlow.vue'
import FlowPanels from './FlowPanels.vue'
import FlowControls from './FlowControls.vue'
import FlowSwitcher from './FlowSwitcher.vue'

const limit = 10
const flows = ref([])
const active = ref(null)

onMounted(async () => {
  if (!api) return
  try {
    flows.value = JSON.parse(await api.Load())
    active.value = flows.value[0]?.id
    let saving = Promise.resolve()
    watch(flows, value => {
      const data = JSON.stringify(value)
      saving = saving.then(() => api.Save(data)).catch(notify)
    }, { deep: true })
  } catch (error) {
    notify(error)
  }
})

function create() {
  const id = crypto.randomUUID()
  flows.value.push({ id, name: '流程', nodes: [], headless: false })
  active.value = id
}

function remove(index) {
  if (busy.value && flows.value[index].id === status.value.Flow) return notify('请先终止流程')
  const [removed] = flows.value.splice(index, 1)
  if (removed.id === active.value) {
    active.value = (flows.value[index] ?? flows.value[index - 1])?.id ?? null
  }
}
</script>

<template>
  <EmptyFlow v-if="!flows.length" @create="create" />
  <section v-for="flow in flows" v-show="flow.id === active" :key="flow.id" :aria-label="flow.name">
    <FlowPanels :nodes="flow.nodes" />
    <FlowControls :flow="flow">
      <FlowSwitcher v-if="flow.id === active" :current="flow" :flows="flows" :limit="limit"
                    @select="active = $event" @create="create" @remove="remove" />
    </FlowControls>
  </section>
</template>

<style scoped>
section { position: relative; min-height: 0; }
</style>
