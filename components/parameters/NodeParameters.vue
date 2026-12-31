<script setup>
import NodeIcon from '../nodes/NodeIcon.vue'
import ParameterExamples from './ParameterExamples.vue'
import './parameters.css'

defineProps({ node: Object })
const preview = import.meta.env.DEV
</script>

<template>
  <div class="parameters" role="region" :aria-label="node.name + '参数'" tabindex="0">
    <div class="operation-summary">
      <NodeIcon :icon="node.icon" :tone="node.tone" />
      <div>
        <p>{{ node.description || '此操作已移除，请删除该节点。' }}</p>
        <small v-if="node.description">此操作无需设置参数</small>
      </div>
    </div>
    <ParameterExamples v-if="preview" />
  </div>
</template>

<style scoped>
.operation-summary { display: flex; gap: 12px; align-items: center; }
.operation-summary svg { flex: none; }
p { margin: 0; font-size: 14px; font-weight: 600; }
small { display: block; margin-top: 2px; color: var(--text-secondary); font-size: 12px; }
</style>
