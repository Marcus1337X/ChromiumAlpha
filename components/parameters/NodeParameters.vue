<script setup>
import { computed } from 'vue'
import { ElementTarget, KeyPicker, ParameterChoices, ParameterForm, ParameterInput } from './index.js'
import { nodeLabel } from '../nodes/operations.js'
import DelayParameters from './DelayParameters.vue'
import VariableName from '../variables/VariableName.vue'
import { definitions } from '../variables/model.js'
import VariableParameters from './VariableParameters.vue'

const props = defineProps({ node: Object, flow: Object })
const variables = computed(() => definitions(props.flow))
const options = computed(() => variables.value.map(item => ({ value: item.name, label: item.name })))
const directions = [{ label: '向上', value: 'up' }, { label: '向下', value: 'down' }]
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
      <VariableName v-if="node.output" :name="node.variable" :flow="flow" />
      <ParameterInput v-else-if="node.name === '打开网页'" v-model="node.url" label="网页地址" :variables="variables"
                      inputmode="url" spellcheck="false" example="example.com&#10;www.example.com&#10;https://example.com" />
      <DelayParameters v-else-if="node.name === '时间等待'" :node="node" />
      <ParameterInput v-else-if="node.name === '输入文本'" v-model="node.text" type="textarea" :variables="variables"
                      label="输入内容" required example="ChromiumAlpha" />
      <VariableParameters v-else-if="node.name === '追加变量' || node.name === '替换变量'" :node="node" :variables="variables" />
      <ParameterInput v-else-if="node.name === '鼠标滚动'" v-model="node.distance" label="滚动距离"
                      inputmode="numeric" unit="像素" required example="120" />
      <span v-else-if="!node.description" class="param-error">此操作已移除，请删除该节点。</span>
      <span v-else-if="!node.intent && !isKey && node.variable === undefined" class="param-empty">无需设置</span>
    </template>
    <template #choices>
      <template v-if="!node.output && node.variable !== undefined">
        <ParameterChoices v-if="options.length" v-model="node.variable" :options="options" label="目标变量"
                          :error="node.variable && !options.some(item => item.value === node.variable) ? '变量已移除，请重新选择' : ''" />
        <span v-else class="param-hint">请先在「变量」中添加预设变量，或添加获取节点</span>
      </template>
      <ParameterChoices v-if="node.name === '鼠标滚动'" v-model="node.direction" label="滚动方向" :options="directions" inline />
      <ElementTarget v-else-if="node.intent" :node="node" :label="node.intent === 'dragStart' ? '拖拽起点' : '网页元素'" />
      <ElementTarget v-if="node.intent === 'dragStart'" :node="node" label="拖拽终点" destination />
      <KeyPicker v-else-if="isKey" v-model="node.keys" :multiple="node.name === '组合按键'" />
    </template>
  </ParameterForm>
</template>
