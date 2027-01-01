<script setup>
import { ParameterChoices, ParameterInput } from './index.js'

defineProps({ node: Object, variables: Array })
const positions = [
  { label: '开头', value: 'prepend' },
  { label: '末尾', value: 'append' },
]
const ranges = [
  { label: '全部匹配', value: 'all' },
  { label: '首次匹配', value: 'first' },
  { label: '整体替换', value: 'whole' },
]
</script>

<template>
  <template v-if="node.name === '追加变量'">
    <ParameterInput v-model="node.text" label="追加内容" type="textarea" :variables="variables" required example="https://" />
    <ParameterChoices v-model="node.mode" label="追加位置" :options="positions" inline />
  </template>
  <template v-else>
    <ParameterChoices v-model="node.mode" label="替换范围" :options="ranges" inline />
    <ParameterInput v-if="node.mode !== 'whole'" v-model="node.find" label="查找内容" type="textarea"
                    :variables="variables" required example="http://" />
    <ParameterInput v-model="node.text" label="替换内容" type="textarea" :variables="variables"
                    :hint="node.mode === 'whole' ? '留空将清空变量内容' : '留空将删除匹配内容'" example="https://" />
  </template>
</template>
