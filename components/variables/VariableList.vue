<script setup>
import { computed, onMounted, ref } from 'vue'
import { busy, status } from '../execution.js'
import NodeIcon from '../nodes/NodeIcon.vue'
import { ParameterInput } from '../parameters/index.js'
import { definitions, inUse, nameError, nextName, variableToken } from './model.js'
import VariableName from './VariableName.vue'
import '../library.css'

const props = defineProps({ flow: Object, insert: Function })
const emit = defineEmits(['close'])
const dialog = ref(null)
const live = computed(() => busy.value && status.value.Flow === props.flow.id)
const rows = computed(() => {
  const values = status.value.Variables ?? {}
  return definitions(props.flow)
    .filter(item => !live.value || Object.hasOwn(values, item.name))
    .map(item => ({ ...item, value: live.value ? values[item.name] : item.preset?.value }))
})
const selected = ref(props.insert ? '' : rows.value[0]?.name ?? '')
const current = computed(() => rows.value.find(item => item.name === selected.value) ?? rows.value[0])
const creating = computed(() => !live.value && !selected.value)
const draft = ref({ name: nextName(props.flow, '变量'), value: '' })
const error = computed(() => nameError(props.flow, draft.value.name.trim()))
const referenced = computed(() => current.value && inUse(props.flow, current.value.name))
const saveLabel = props.insert ? '保存并插入' : '保存'

function save() {
  const name = draft.value.name.trim()
  props.flow.presets ??= []
  props.flow.presets.push({ name, value: draft.value.value })
  if (props.insert) {
    dialog.value.close()
    props.insert(variableToken(name))
  } else {
    selected.value = name
    draft.value = { name: nextName(props.flow, '变量'), value: '' }
  }
}
function remove() {
  props.flow.presets.splice(props.flow.presets.indexOf(current.value.preset), 1)
  selected.value = rows.value[0]?.name ?? ''
}
onMounted(() => dialog.value.showModal())
</script>

<template>
  <dialog ref="dialog" class="library-dialog variable-library" aria-label="变量列表" @close="emit('close')">
    <header>
      <NodeIcon icon="variable" /><strong>变量列表</strong>
      <button title="关闭" aria-label="关闭" @click="dialog.close()">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M3 13 13 3" /></svg>
      </button>
    </header>
    <div class="library-body">
      <nav aria-label="流程变量">
        <button class="new" title="新建预设变量" aria-label="新建预设变量" :disabled="live"
                :aria-pressed="creating" @click="selected = ''">
          <NodeIcon icon="plus" />
        </button>
        <button v-for="item in rows" :key="item.name" :aria-pressed="!creating && item === current" @click="selected = item.name">
          <NodeIcon icon="variable" /><span :title="item.name">{{ item.name }}</span>
        </button>
      </nav>
      <div v-if="creating" class="workspace parameters">
        <ParameterInput v-model="draft.name" label="变量名称" :error="error" example="用户名" />
        <ParameterInput v-model="draft.value" label="初始内容" type="textarea" />
      </div>
      <div v-else-if="current" class="workspace parameters">
        <div class="library-name">
          <VariableName :flow="flow" :name="current.name" @renamed="selected = $event" />
          <button v-if="!live && current.preset" class="danger" title="删除预设变量" aria-label="删除预设变量"
                  :disabled="referenced" @click="remove"><NodeIcon icon="trash" /></button>
        </div>
        <ParameterInput v-if="!live && current.preset" v-model="current.preset.value" label="初始内容" type="textarea" />
        <div v-else class="preview">
          <strong>当前内容</strong>
          <pre class="output">{{ current.value == null ? '待获取' : current.value === '' ? '空值' : current.value }}</pre>
        </div>
      </div>
      <div v-else class="empty">暂无变量</div>
    </div>
    <footer>
      <span>{{ creating || current?.preset ? '预设变量' : current ? '动态变量' : '' }}</span>
      <span v-if="!creating && !live && current?.preset && referenced">流程正在引用此变量</span>
      <button v-if="creating" class="primary" :title="saveLabel" :aria-label="saveLabel" :disabled="!!error" @click="save">
        <NodeIcon icon="save" />
      </button>
    </footer>
  </dialog>
</template>

<style scoped>
.variable-library .workspace.parameters { grid-template-rows: auto minmax(100px, 1fr); }
.preview, .workspace :deep(.param-field:has(textarea)) { display: grid; grid-template-rows: auto minmax(0, 1fr); gap: 8px; }
.workspace :deep(textarea) { height: 100%; resize: none; }
.output { margin: 0; font: inherit; user-select: text; }
.empty { place-self: center; color: var(--text-secondary); }
</style>
