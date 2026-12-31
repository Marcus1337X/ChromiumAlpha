<script setup>
import { computed } from 'vue'
import { ElementTarget, KeyPicker, ParameterForm, ParameterInput } from './index.js'
import { nodeLabel } from '../nodes/operations.js'
import DelayParameters from './DelayParameters.vue'

const props = defineProps({ node: Object })
const isKey = computed(() => ['单个按键', '组合按键'].includes(props.node.name))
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
      <DelayParameters v-else-if="node.name === '时间等待'" :node="node" />
      <ParameterInput v-else-if="node.name === '输入文本'" v-model="node.text" type="textarea"
                      label="输入内容" required example="ChromiumAlpha" />
      <span v-else-if="!node.description" class="param-error">此操作已移除，请删除该节点。</span>
      <span v-else-if="!node.intent && !isKey" class="param-empty">无需设置</span>
    </template>
    <template #choices>
      <ElementTarget v-if="node.intent" :node="node" />
      <KeyPicker v-else-if="isKey" v-model="node.keys" :multiple="node.name === '组合按键'" />
    </template>
  </ParameterForm>
</template>
