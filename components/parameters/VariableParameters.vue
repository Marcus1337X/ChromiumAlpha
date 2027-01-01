<script setup>
import NodeIcon from '../nodes/NodeIcon.vue'
import { computed, inject, ref, useId } from 'vue'
import { ParameterChoices, ParameterInput } from './index.js'
import { newPreset, parts, variableToken } from '../variables/model.js'
import VariableName from '../variables/VariableName.vue'
import { busy, status } from '../execution.js'

const props = defineProps({ node: Object, variables: Array, flow: Object })
const id = useId()
const missing = computed(() => props.node.variable && !props.variables.some(item => item.name === props.node.variable))
const sources = computed(() => props.variables.filter(item => item.name !== props.node.variable))
const appendError = computed(() => parts(props.node.text).some(part =>
  part.type === 'variable' && part.text === variableToken(props.node.variable)
) ? '追加内容不能引用目标变量' : '')
const created = ref(null)
const createVariable = inject('createVariable')
function createTarget() {
  const preset = newPreset()
  if (props.variables.some(item => item.name === preset.name)) {
    createVariable(name => { props.node.variable = name })
    return
  }
  props.flow.presets ??= []
  props.flow.presets.push(preset)
  props.node.variable = preset.name
  created.value = props.flow.presets.at(-1)
}
const positions = [
  { label: '头部', icon: 'start', value: 'prepend' },
  { label: '尾部', icon: 'end', value: 'append' },
]
const objects = [
  { label: '整体内容', icon: 'text', value: false },
  { label: '指定部分', icon: 'match', value: true },
]
</script>

<template>
  <div class="param-field">
    <label :for="id">目标变量</label>
    <div class="target-row">
      <select :id="id" v-model="node.variable" :disabled="!variables.length" :aria-invalid="!!missing" required>
        <option v-if="!node.variable" disabled value="">{{ variables.length ? '选择变量' : '暂无变量' }}</option>
        <option v-if="missing" disabled :value="node.variable">{{ node.variable }}</option>
        <option v-for="item in variables" :key="item.name" :value="item.name">{{ item.name }}</option>
      </select>
      <button type="button" title="新建变量" aria-label="新建变量" :disabled="busy && status.Flow === flow.id" @click="createTarget">
        <NodeIcon icon="plus" />
      </button>
    </div>
    <span v-if="missing" class="param-error" role="alert">变量已移除，请重新选择</span>
  </div>
  <template v-if="created && created.name === node.variable">
    <VariableName :flow="flow" :name="created.name" />
    <ParameterInput v-model="created.value" label="变量内容" type="textarea" example="hello word" />
  </template>
  <template v-if="node.name === '追加变量'">
    <ParameterChoices v-model="node.partial" label="追加对象" :options="objects" inline />
    <ParameterInput v-if="node.partial" v-model="node.find" label="指定部分" type="textarea" :rows="1" required example="word" />
    <ParameterInput v-model="node.text" label="追加内容" type="textarea"
                    :variables="sources" :error="appendError" required example="https://" />
    <ParameterChoices v-model="node.mode" label="追加位置" :options="positions" inline />
  </template>
  <template v-else-if="node.name === '替换变量'">
    <ParameterInput v-model="node.find" label="替换部分" type="textarea" :rows="1" required example="word" />
    <ParameterInput v-model="node.text" label="替换内容" type="textarea" :variables="variables"
                    hint="留空将删除匹配内容" example="work" />
  </template>
</template>

<style scoped>
.target-row { display: grid; grid-template-columns: minmax(0, 1fr) 36px; gap: 8px; }
select { text-overflow: ellipsis; cursor: pointer; }
button { display: grid; place-items: center; border: 1px solid var(--control-border); border-radius: 6px; background: var(--content-background); color: var(--accent-pressed); cursor: pointer; }
button:enabled:hover { background: var(--accent-background); }
button:disabled, select:disabled { cursor: default; }
button:focus-visible { outline: 2px solid var(--focus); }
</style>
