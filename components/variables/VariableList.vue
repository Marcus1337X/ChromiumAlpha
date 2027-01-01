<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { busy, status } from '../execution.js'
import NodeIcon from '../nodes/NodeIcon.vue'
import { ParameterInput } from '../parameters/index.js'
import { definitions, inUse, nameError, newPreset, rename } from './model.js'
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
const selected = ref('')
const current = computed(() => rows.value.find(item => item.name === selected.value) ?? rows.value[0])
const creating = ref(false)
const draft = ref(newPreset())
const touched = ref(false)
const editing = computed(() => !live.value && (creating.value || !!current.value?.preset))
const error = computed(() => nameError(props.flow, draft.value.name.trim(), creating.value ? undefined : selected.value))
const blank = computed(() => !draft.value.value.trim())
const referenced = computed(() => !creating.value && current.value && inUse(props.flow, current.value.name))

function select(item) {
  creating.value = false
  selected.value = item?.name ?? ''
  draft.value = item?.preset ? { ...item.preset } : newPreset()
  touched.value = !!item?.preset
}
function create() {
  if (!creating.value) {
    creating.value = true
    draft.value = newPreset()
    touched.value = false
  }
  nextTick(() => {
    dialog.value.querySelector('.workspace input')?.select()
    dialog.value.querySelector('.pending')?.scrollIntoView({ block: 'nearest' })
  })
}
function commit() {
  if (!editing.value || error.value || blank.value) return
  const name = draft.value.name.trim()
  if (creating.value) {
    props.flow.presets ??= []
    props.flow.presets.push({ name, value: draft.value.value })
    creating.value = false
  } else {
    current.value.preset.value = draft.value.value
    rename(props.flow, selected.value, name)
  }
  selected.value = draft.value.name = name
}
function autosave() {
  if (!(creating.value && props.insert)) commit()
}
function updateContent(value) {
  draft.value.value = value
  touched.value = true
  autosave()
}
function insert() {
  commit()
  dialog.value.close()
  props.insert(selected.value)
}
function remove() {
  if (!creating.value) props.flow.presets.splice(props.flow.presets.indexOf(current.value.preset), 1)
  select(rows.value[0])
}
function close() {
  autosave()
  dialog.value.close()
}
onMounted(() => {
  select(rows.value[0])
  dialog.value.showModal()
  if (props.insert) create()
})
</script>

<template>
  <dialog ref="dialog" class="library-dialog variable-library" aria-label="变量列表" @cancel.prevent="close" @close="emit('close')">
    <header>
      <NodeIcon icon="variable" /><strong>变量列表</strong>
      <button title="关闭" aria-label="关闭" @click="close">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M3 13 13 3" /></svg>
      </button>
    </header>
    <div class="library-body">
      <nav aria-label="流程变量">
        <div class="items">
          <button v-for="item in rows" :key="item.name" :aria-pressed="!creating && item === current" @click="select(item)">
            <NodeIcon icon="variable" /><span :title="item.name">{{ item.name }}</span>
          </button>
          <button v-if="creating" class="pending" aria-pressed="true" @click="create">
            <NodeIcon icon="variable" /><span>{{ draft.name || '新变量' }}</span>
          </button>
        </div>
        <button class="new" title="新建预设变量" aria-label="新建预设变量" :disabled="live || creating" @click="create">
          <NodeIcon icon="plus" />
        </button>
      </nav>
      <div v-if="editing" class="workspace parameters">
        <div class="library-name">
          <ParameterInput v-model="draft.name" label="变量名称" :error="error" required example="用户名"
                          @blur="autosave" @keydown.enter="!$event.isComposing && $event.target.blur()" />
          <button class="danger" title="删除变量" aria-label="删除变量" :disabled="referenced" @click="remove">
            <NodeIcon icon="trash" />
          </button>
        </div>
        <ParameterInput :model-value="draft.value" label="变量内容" type="textarea" required
                        :error="touched && blank ? '变量内容不能为空' : ''"
                        @update:model-value="updateContent" @blur="touched = true" />
      </div>
      <div v-else-if="current" class="workspace parameters">
        <VariableName :flow="flow" :name="current.name" @renamed="selected = $event" />
        <div class="preview">
          <strong>当前内容</strong>
          <pre class="output">{{ current.value == null ? '待获取' : current.value === '' ? '空值' : current.value }}</pre>
        </div>
      </div>
      <div v-else class="empty">暂无变量</div>
    </div>
    <footer v-if="(creating && props.insert) || (!creating && current && !current.preset) || (!live && referenced)">
      <span v-if="!creating && current && !current.preset">动态变量</span>
      <span v-if="!live && referenced && current.preset">流程正在引用此变量</span>
      <button v-if="creating && props.insert" class="primary" title="插入变量" aria-label="插入变量"
              :disabled="!!error || blank" @click="insert">
        <NodeIcon icon="done" />
      </button>
    </footer>
  </dialog>
</template>

<style scoped>
.variable-library nav { display: grid; grid-template-rows: minmax(0, 1fr) auto; }
.items { overflow-y: auto; }
.variable-library nav .new { margin: 8px 0 0; }
.variable-library .workspace.parameters { grid-template-rows: auto minmax(100px, 1fr); }
.primary { margin-left: auto; }
.preview, .workspace :deep(.param-field:has(textarea)) { display: grid; grid-template-rows: auto minmax(0, 1fr); gap: 8px; }
.workspace :deep(textarea) { height: 100%; resize: none; }
.output { margin: 0; font: inherit; user-select: text; }
.empty { place-self: center; color: var(--text-secondary); }
</style>
