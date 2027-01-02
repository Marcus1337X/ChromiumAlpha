<script setup>
import { ParameterChoices, SecondsInput } from './index.js'

defineProps({ node: Object, interval: Boolean })
const modes = [
  { label: '固定时间', icon: 'clock', value: 'fixed' },
  { label: '区间时间', icon: 'range', value: 'range' },
]
</script>

<template>
  <ParameterChoices v-model="node.mode" :label="interval ? '间隔方式' : '等待方式'" :options="modes" inline />
  <SecondsInput v-if="node.mode === 'fixed'" v-model="node.seconds" :label="interval ? '循环间隔' : '等待时间'" />
  <div v-else class="param-pair">
    <SecondsInput v-model="node.minimum" label="最低时间" />
    <SecondsInput v-model="node.maximum" label="最高时间"
                  :error="node.maximum && +node.maximum < +node.minimum ? '不能低于最低时间' : ''" />
  </div>
</template>
