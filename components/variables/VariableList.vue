<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { busy, status } from '../execution.js'
import NodeIcon from '../nodes/NodeIcon.vue'
import { ParameterForm, ParameterInput } from '../parameters/index.js'
import { definitions, inUse, nameError, newPreset, rename } from './model.js'
import '../library.css'

const props = defineProps({ flow: Object, insert: Function })
const emit = defineEmits(['close'])
const dialog = ref(null)
const editing = ref(!!props.insert)
const live = computed(() => busy.value && status.value.Flow === props.flow.id)
const rows = computed(() => {
  const values = status.value.Variables ?? {}
  return definitions(props.flow)
    .filter(item => !live.value || Object.hasOwn(values, item.name))
    .map(item => ({ ...item, value: live.value ? values[item.name] : item.preset?.value }))
})
const original = ref(null)
const draft = ref(newPreset())
const touched = ref(false)
const hasContent = computed(() => !original.value || !!original.value.preset)
const error = computed(() => nameError(props.flow, draft.value.name.trim(), original.value?.name))
const blank = computed(() => hasContent.value && !draft.value.value.trim())
const referenced = computed(() => original.value?.preset && inUse(props.flow, original.value.name))
const title = computed(() => {
  if (!editing.value) return '变量列表'
  if (live.value) return '查看变量'
  return original.value ? '编辑变量' : '新建变量'
})
const saveLabel = props.insert ? '保存并插入' : '保存'
const currentValue = computed(() => rows.value.find(item => item.name === original.value?.name)?.value)

async function open(item = null) {
  original.value = item
  draft.value = item ? { name: item.name, value: item.preset?.value ?? '' } : newPreset()
  touched.value = false
  editing.value = true
  await nextTick()
  if (!live.value) dialog.value.querySelector('input').select()
  else dialog.value.querySelector('header button').focus()
}
function back() {
  if (props.insert || !editing.value) dialog.value.close()
  else editing.value = false
}
function save() {
  if (live.value || error.value || blank.value) return
  const name = draft.value.name.trim()
  if (original.value) {
    if (original.value.preset) original.value.preset.value = draft.value.value
    rename(props.flow, original.value.name, name)
  } else {
    props.flow.presets ??= []
    props.flow.presets.push({ name, value: draft.value.value })
  }
  back()
  props.insert?.(name)
}
function remove() {
  props.flow.presets.splice(props.flow.presets.indexOf(original.value.preset), 1)
  back()
}
onMounted(() => {
  dialog.value.showModal()
  if (props.insert) open()
})
</script>

<template>
  <dialog ref="dialog" class="library-dialog variable-library" :class="{ 'variable-list': !editing }"
          :aria-label="title" @cancel.prevent="back" @close="emit('close')">
    <header>
      <NodeIcon icon="variable" /><strong>{{ title }}</strong>
      <button title="关闭" aria-label="关闭" @click="back">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M3 13 13 3" /></svg>
      </button>
    </header>
    <template v-if="!editing">
      <nav aria-label="流程变量">
        <button v-for="item in rows" :key="item.name" @click="open(item)">
          <NodeIcon icon="variable" /><span>{{ item.name }}</span>
          <span class="summary">{{ item.value == null ? '待获取' : item.value === '' ? '空值' : item.value }}</span>
        </button>
        <p v-if="!rows.length">暂无变量</p>
      </nav>
      <footer v-if="!live">
        <button class="new" title="新建预设变量" aria-label="新建预设变量" @click="open()"><NodeIcon icon="plus" /></button>
      </footer>
    </template>
    <template v-else>
      <ParameterForm :label="title">
        <template #inputs>
          <div class="name">
            <ParameterInput v-model="draft.name" label="变量名称" :error="error" required :readonly="live" example="用户名" />
            <button v-if="!original" class="primary" :title="saveLabel" :aria-label="saveLabel"
                    :disabled="!!error || blank" @click="save"><NodeIcon icon="save" /></button>
            <button v-else-if="!live && original.preset" class="danger" title="删除变量" aria-label="删除变量"
                    :disabled="referenced" @click="remove"><NodeIcon icon="trash" /></button>
            <span v-if="!live && referenced" class="param-hint">流程正在引用此变量</span>
          </div>
          <ParameterInput v-if="!live && hasContent" v-model="draft.value" label="变量内容" type="textarea" :rows="original ? 6 : 9" required
                          :error="touched && blank ? '变量内容不能为空' : ''" @input="touched = true" @blur="touched = true" />
          <div v-else>
            <strong>当前内容</strong>
            <pre class="output">{{ currentValue == null ? '待获取' : currentValue === '' ? '空值' : currentValue }}</pre>
          </div>
        </template>
      </ParameterForm>
      <footer v-if="original && !live">
        <button @click="back">取消</button>
        <button class="primary" :disabled="!!error || blank" @click="save">保存</button>
      </footer>
    </template>
  </dialog>
</template>

<style scoped>
.variable-library { width: min(460px, 88vw); height: min(450px, 86vh); }
.variable-list nav { padding: 0; border: 0; background: var(--content-background); }
.variable-list nav button:not(.new) {
  display: grid;
  grid-template-columns: 16px minmax(0, 2fr) minmax(0, 3fr);
  margin: 0;
  padding: 10px 18px;
  border-radius: 0;
  text-align: left;
  outline-offset: -2px;
}
.variable-list nav button + button { border-top: 1px solid var(--divider); }
.summary, p { color: var(--text-secondary); }
p { text-align: center; margin-top: 25%; }
.variable-list footer { padding: 8px 12px; }
.new { width: 100%; }
.variable-library footer { justify-content: flex-end; }
.variable-library footer button { min-width: 76px; }
.name { position: relative; display: grid; gap: 8px; }
.name:has(> button) { grid-template-columns: minmax(0, 1fr) 36px; }
.name :deep(.param-field) { display: contents; }
.name :deep(.param-field > :not(.control)), .name > span { grid-column: 1 / -1; }
.name > button { grid-area: 2 / 2; padding: 0; }
.variable-library .output { margin: 8px 0 0; font: inherit; user-select: text; }
</style>
