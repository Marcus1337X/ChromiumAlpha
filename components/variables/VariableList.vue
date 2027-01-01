<script setup>
import NodeIcon from '../nodes/NodeIcon.vue'
import { computed, ref, watch } from 'vue'
import { busy, status } from '../execution.js'
import { ParameterForm, ParameterInput } from '../parameters/index.js'
import { addPreset, definitions, inUse } from './model.js'
import VariableName from './VariableName.vue'

const props = defineProps({ flow: Object })
const editing = ref('')
const live = computed(() => busy.value && status.value.Flow === props.flow.id)
watch(live, () => { editing.value = '' })
const rows = computed(() => {
  const values = status.value.Variables ?? {}
  return definitions(props.flow)
    .filter(item => !live.value || Object.hasOwn(values, item.name))
    .map(item => ({ ...item, value: live.value ? values[item.name] : item.preset?.value }))
})
function remove(preset) {
  props.flow.presets.splice(props.flow.presets.indexOf(preset), 1)
  editing.value = ''
}
</script>

<template>
  <ParameterForm label="变量列表">
    <template #inputs>
      <div class="list">
        <button v-if="!live" class="add" title="新建预设变量" aria-label="新建预设变量" @click="editing = addPreset(flow)">
          <NodeIcon icon="plus" />
        </button>
        <p v-if="!rows.length">暂无变量</p>
        <article v-for="(item,index) in rows" :key="item.node?.id ?? 'preset-' + index">
          <header>
            <span>{{ item.name }}</span>
            <small>{{ item.preset ? '预设' : '动态' }}</small>
            <button v-if="!live" :title="editing === item.name ? '完成' : '编辑'" :aria-label="editing === item.name ? '完成' : '编辑'" @click="editing = editing === item.name ? '' : item.name"><NodeIcon :icon="editing === item.name ? 'done' : 'edit'" /></button>
          </header>
          <div v-if="editing === item.name" class="editor">
            <VariableName :flow="flow" :name="item.name" @renamed="editing = $event" />
            <template v-if="item.preset">
              <ParameterInput v-model="item.preset.value" label="初始内容" type="textarea" />
              <button class="remove" title="删除预设变量" aria-label="删除预设变量" :disabled="inUse(flow,item.name)" @click="remove(item.preset)">
                <NodeIcon icon="trash" /><span v-if="inUse(flow,item.name)">流程正在引用此变量</span>
              </button>
            </template>
          </div>
          <div v-else-if="item.value" class="value">{{ item.value }}</div>
          <p v-else>{{ item.value == null ? '待获取' : '空值' }}</p>
        </article>
      </div>
    </template>
  </ParameterForm>
</template>

<style scoped>
.list { min-width: 0; }
button { display: flex; align-items: center; gap: 6px; min-height: 30px; background: transparent; border: 0; color: var(--accent-pressed); padding: 4px 8px; font: inherit; border-radius: 5px; cursor: pointer; }
button:enabled:hover { background: var(--accent-background); }
button:disabled { color: var(--text-muted); cursor: default; }
button:focus-visible { outline: 2px solid var(--focus); }
.add, header { display: flex; align-items: center; gap: 8px; }
.add { border: 1px solid var(--control-border); min-height: 34px; margin-bottom: 16px; }
svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.5; }
article { padding: 14px 0; border-bottom: 1px solid var(--divider); }
header button { margin-left: auto; flex: none; }
small { color: var(--accent-pressed); background: var(--accent-background); border-radius: 4px; padding: 0 6px; font-size: 12px; flex: none; }
p, .value { margin: 6px 0 0; white-space: pre-wrap; }
p { color: var(--text-muted); }
.editor { display: grid; gap: 14px; margin-top: 10px; }
.remove { justify-self: start; color: var(--danger); }
</style>
