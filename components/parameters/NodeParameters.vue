<script setup>
import { computed } from 'vue'
import { ElementTarget, KeyPicker, ParameterChoices, ParameterForm, ParameterInput } from './index.js'
import { nodeLabel } from '../nodes/operations.js'
import DelayParameters from './DelayParameters.vue'
import VariableName from '../variables/VariableName.vue'
import { definitions, addPreset } from '../variables/model.js'
import { busy, status } from '../execution.js'

const props = defineProps({ node: Object, flow: Object })
const variables = computed(() => definitions(props.flow))
const options = computed(() => variables.value.map(item => ({ value: item.name, label: item.name })))
const locked = computed(() => busy.value && props.flow.id === status.value.Flow)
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
      <ParameterInput v-else-if="node.name === '设置变量'" v-model="node.text" type="textarea" :variables="variables"
                      label="变量内容" :example="'您好，{{用户名}}'" />
      <ParameterInput v-else-if="node.name === '鼠标滚动'" v-model="node.distance" label="滚动距离"
                      inputmode="numeric" unit="像素" required example="120" />
      <span v-else-if="!node.description" class="param-error">此操作已移除，请删除该节点。</span>
      <span v-else-if="!node.intent && !isKey && node.variable === undefined" class="param-empty">无需设置</span>
    </template>
    <template #choices>
      <div v-if="!node.output && node.variable !== undefined" class="targets">
        <ParameterChoices v-if="options.length" v-model="node.variable" :options="options" label="目标变量"
                          :error="node.variable && !options.some(item => item.value === node.variable) ? '变量已移除，请重新选择' : ''" />
        <span v-else-if="node.name !== '设置变量'" class="param-hint">请先添加变量</span>
        <button v-if="node.name === '设置变量'" :disabled="locked" @click="node.variable = addPreset(flow)">新建预设变量</button>
        <VariableName v-if="node.name === '设置变量' && variables.some(item => item.preset && item.name === node.variable)"
                      :flow="flow" :name="node.variable" />
      </div>
      <ParameterChoices v-if="node.name === '鼠标滚动'" v-model="node.direction" label="滚动方向" :options="directions" inline />
      <ElementTarget v-else-if="node.intent" :node="node" :label="node.intent === 'dragStart' ? '拖拽起点' : '网页元素'" />
      <ElementTarget v-if="node.intent === 'dragStart'" :node="node" label="拖拽终点" destination />
      <KeyPicker v-else-if="isKey" v-model="node.keys" :multiple="node.name === '组合按键'" />
    </template>
  </ParameterForm>
</template>

<style scoped>
.targets { display: grid; gap: 16px; min-width: 0; }
button { justify-self: start; border: 1px solid var(--control-border); background: white; color: var(--accent-pressed); border-radius: 6px; padding: 6px 10px; font: inherit; cursor: pointer; }
button:hover { background: var(--accent-background); }
</style>
