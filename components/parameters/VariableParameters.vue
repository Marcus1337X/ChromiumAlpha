<script setup>
import { computed, ref } from 'vue'
import { ParameterChoices, ParameterInput } from './index.js'
import { addPreset } from '../variables/model.js'
import VariableName from '../variables/VariableName.vue'
import { busy, status } from '../execution.js'

const props = defineProps({ node: Object, variables: Array, flow: Object })
const options = computed(() => props.variables.map(({ name }) => ({ value: name, label: name })))
const created = ref(null)
function createTarget() {
  props.node.variable = addPreset(props.flow)
  created.value = props.flow.presets.at(-1)
}
const positions = [
  { label: '头部', value: 'prepend' },
  { label: '尾部', value: 'append' },
]
const objects = [
  { label: '整体内容', value: false },
  { label: '指定部分', value: true },
]
</script>

<template>
  <ParameterChoices v-if="options.length" v-model="node.variable" :options="options" label="目标变量"
                    :error="node.variable && !options.some(item => item.value === node.variable) ? '变量已移除，请重新选择' : ''" />
  <div v-else class="empty-target">
    <strong>目标变量</strong>
    <div>
      <span>暂无可选变量</span>
      <button type="button" :disabled="busy && status.Flow === flow.id" @click="createTarget">新建变量</button>
    </div>
  </div>
  <template v-if="created && created.name === node.variable">
    <VariableName :flow="flow" :name="created.name" />
    <ParameterInput v-model="created.value" label="初始内容" type="textarea" example="hello word" />
  </template>
  <template v-if="node.name === '追加变量'">
    <ParameterChoices v-model="node.partial" label="追加对象" :options="objects" inline />
    <ParameterInput v-if="node.partial" v-model="node.find" label="指定部分" type="textarea" :rows="1"
                    :variables="variables" required example="word" />
    <ParameterInput v-model="node.text" label="追加内容" type="textarea" :variables="variables" required example="https://" />
    <ParameterChoices v-model="node.mode" label="追加位置" :options="positions" inline />
  </template>
  <template v-else-if="node.name === '替换变量'">
    <ParameterInput v-model="node.find" label="替换部分" type="textarea" :rows="1"
                    :variables="variables" required example="word" />
    <ParameterInput v-model="node.text" label="替换内容" type="textarea" :variables="variables"
                    hint="留空将删除匹配内容" example="work" />
  </template>
</template>

<style scoped>
.empty-target > div { display: flex; align-items: center; justify-content: space-between; gap: 6px; padding: 6px 10px; margin-top: 8px; border: 1px solid var(--control-border); border-radius: 6px; color: var(--text-secondary); }
button { border: 0; border-radius: 4px; padding: 3px 6px; background: transparent; font: inherit; color: var(--accent-pressed); cursor: pointer; }
button:hover { background: var(--accent-background); }
button:focus-visible { outline: 2px solid var(--focus); }
</style>
