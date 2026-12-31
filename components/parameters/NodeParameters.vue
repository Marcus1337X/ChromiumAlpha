<script setup>
import { computed } from 'vue'
import { ParameterForm, ParameterInput } from './index.js'
import { nodeLabel } from '../nodes/operations.js'
import ElementTarget from './ElementTarget.vue'

const props = defineProps({ node: Object })
const label = computed({
  get: () => props.node.label ?? props.node.name,
  set: value => { props.node.label = value },
})
</script>

<template>
  <ParameterForm :label="node.name + '参数'">
    <template #inputs>
      <ParameterInput v-model="label" label="节点名称" :example="node.name"
                      @blur="label = nodeLabel(node)" @keydown.enter="!$event.isComposing && $event.target.blur()" />
      <ParameterInput v-if="node.name === '打开网页'" v-model="node.url" label="网页地址"
                      inputmode="url" spellcheck="false" example="example.com&#10;www.example.com&#10;https://example.com" />
      <template v-else-if="node.intent">
        <ParameterInput v-if="node.intent === 'input'" v-model="node.text" label="输入内容" type="textarea" />
        <ElementTarget :node="node" />
      </template>
      <span v-else-if="!node.description" class="param-error">此操作已移除，请删除该节点。</span>
      <span v-else class="param-empty">无需设置</span>
    </template>
  </ParameterForm>
</template>
