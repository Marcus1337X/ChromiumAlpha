<script setup>
import { computed } from 'vue'
import { ElementTarget, ParameterChoices, ParameterInput, ParameterSelect, SecondsInput } from './index.js'
import DelayParameters from './DelayParameters.vue'
import VariableParameters from './VariableParameters.vue'
import { addSecondary, nextNodeId, unusedDecision, walk } from '../nodes/tree.js'
import { checks } from '../nodes/operations.js'

const props = defineProps({ node: Object, flow: Object, variables: Array })
const kind = computed(() => props.node.check || props.node.name)
const canRecover = computed(() => [...walk(props.flow.nodes)].find(item => item.node === props.node)?.depth < 7)
const recovery = computed({
  get: () => !!props.node.branches[1].nodes.at(-1)?.secondary,
  set(enabled) {
    const steps = props.node.branches[1].nodes
    if (enabled) addSecondary(props.node, nextNodeId(props.flow.nodes))
    else if (unusedDecision(steps.at(-1)) || window.confirm('结束流程将移除最后一次判断及其内部步骤，无法撤销。确定更改？')) steps.pop()
  },
})
const strings = ['等于', '不等于', '包含', '不包含']
const text = [...strings, '为空', '不为空']
const operators = {
  元素判断: ['存在', '不存在', '可见', '不可见', '可点击', '不可点击', '已选中', '未选中'],
  文本判断: text,
  网址判断: strings,
  标题判断: strings,
  变量判断: [...text, '存在', '不存在', '大于', '小于', '大于等于', '小于等于'],
}
const compares = computed(() => kind.value !== '元素判断' && !['存在','不存在','为空','不为空'].includes(props.node.operator))
function changeCheck(name) {
  const check = checks.find(item => item.name === name)
  const { operator, subject, variable } = check
  Object.assign(props.node, { operator, subject, variable, text: '', element: undefined })
  if (props.node.secondary) Object.assign(props.node, check)
  else props.node.check = name
}
</script>

<template>
  <ParameterInput v-if="node.type === 'loop'" v-model="node.count" :variables="variables"
                  :label="node.check ? '最大次数' : '循环次数'" required example="1 至 1000 的整数" />
  <template v-if="node.type === 'check' || node.check">
    <ParameterSelect v-if="node.check || node.secondary" :model-value="kind" label="判断类型"
                     :options="checks.map(item => item.name)" @update:model-value="changeCheck" />
    <VariableParameters v-if="kind === '变量判断'" :node="node" :flow="flow" :variables="variables" />
    <ParameterSelect v-if="kind === '文本判断'" v-model="node.subject" label="判断对象" :options="['网页文本', '元素文本']" />
    <ElementTarget v-if="kind === '元素判断' || node.subject === '元素文本'" :node="node" label="目标元素" />
    <ParameterSelect v-model="node.operator" label="判断方式" :options="operators[kind]" />
    <ParameterInput v-if="compares" v-model="node.text" label="比较内容" :variables="variables" type="textarea" :rows="2" required example="欢迎" />
    <SecondsInput v-model="node.wait" label="等待时间" />
    <ParameterChoices v-if="node.type === 'check' && !node.secondary && canRecover" v-model="recovery"
                      label="不成立分支去向" inline
                      :options="[{ label: '结束流程', value: false }, { label: '继续自救', value: true }]" />
  </template>
  <DelayParameters v-if="node.type === 'loop'" :node="node" interval />
</template>
