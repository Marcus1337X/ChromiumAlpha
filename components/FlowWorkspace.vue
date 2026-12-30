<script setup>
import { ref } from 'vue'
import EmptyFlow from './EmptyFlow.vue'
import FlowPanels from './FlowPanels.vue'
import FlowControls from './FlowControls.vue'
import FlowSwitcher from './FlowSwitcher.vue'

const limit = 10
const flows = ref([])
const active = ref(null)

function create() {
  const id = crypto.randomUUID()
  flows.value.push({ id, name: '流程' })
  active.value = id
}

function remove(index) {
  const [removed] = flows.value.splice(index, 1)
  if (removed.id === active.value) {
    active.value = (flows.value[index] ?? flows.value[index - 1])?.id ?? null
  }
}
</script>

<template>
  <EmptyFlow v-if="!flows.length" @create="create" />
  <section v-for="flow in flows" v-show="flow.id === active" :key="flow.id" :aria-label="flow.name">
    <FlowPanels />
    <FlowControls>
      <FlowSwitcher v-if="flow.id === active" :current="flow" :flows="flows" :limit="limit"
                    @select="active = $event" @create="create" @remove="remove" />
    </FlowControls>
  </section>
</template>

<style scoped>
section { position: relative; min-height: 0; }
</style>
