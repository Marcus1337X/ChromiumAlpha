<script setup>
import { computed } from 'vue'
import { ElementTarget, ParameterInput, ParameterSelect, SecondsInput } from './index.js'
import DelayParameters from './DelayParameters.vue'
import VariableParameters from './VariableParameters.vue'
import { checks } from '../nodes/operations.js'

const props = defineProps({ node: Object, flow: Object, variables: Array })
const kind = computed(() => props.node.check || props.node.name)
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
  const { operator, subject, variable } = checks.find(check => check.name === name)
  Object.assign(props.node, { check: name, operator, subject, variable, text: '', element: undefined })
}
</script>

<template>
  <template v-if="node.name === '列表循环'">
    <ParameterInput v-model="node.text" label="列表内容" type="textarea" :variables="variables" required example="苹果&#10;香蕉" />
    <ParameterSelect v-model="node.separator" label="分隔方式" :options="['换行', '逗号', '自定义']" />
    <ParameterInput v-if="node.separator === '自定义'" v-model="node.delimiter" label="分隔符" required example="|" />
  </template>
  <ParameterInput v-else-if="node.type === 'loop'" v-model="node.count" :variables="variables"
                  :label="node.check ? '最大次数' : '循环次数'" required example="1 至 1000 的整数" />
  <template v-if="node.type === 'check' || node.check">
    <ParameterSelect v-if="node.check" :model-value="node.check" label="判断类型"
                     :options="checks.map(item => item.name)" @update:model-value="changeCheck" />
    <VariableParameters v-if="kind === '变量判断'" :node="node" :flow="flow" :variables="variables" />
    <ParameterSelect v-if="kind === '文本判断'" v-model="node.subject" label="判断对象" :options="['网页文本', '元素文本']" />
    <ElementTarget v-if="kind === '元素判断' || node.subject === '元素文本'" :node="node" label="目标元素" />
    <ParameterSelect v-model="node.operator" label="判断方式" :options="operators[kind]" />
    <ParameterInput v-if="compares" v-model="node.text" label="比较内容" :variables="variables" type="textarea" :rows="2" required example="欢迎" />
    <SecondsInput v-model="node.wait" label="等待时间" />
  </template>
  <DelayParameters v-if="node.type === 'loop'" :node="node" interval />
</template>
