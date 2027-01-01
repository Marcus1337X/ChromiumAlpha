<script setup>
import { ref, computed, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { api, busy } from '../execution.js'
import { ParameterForm, ParameterInput } from '../parameters/index.js'
import NodeIcon from '../nodes/NodeIcon.vue'
import { rename, inUse, scriptToken } from '../variables/model.js'
import { editor, scripts } from './library.js'
import PythonEditor from './PythonEditor.vue'
import '../library.css'

const props = defineProps({ flows: Array })
const dialog = ref(null)
const insert = editor.value.insert
const original = ref(null)
const name = ref('')
const code = ref('')
const result = ref(null)
const error = ref('')
const running = ref(false)
const saving = ref(false)
const locked = computed(() => running.value || saving.value || busy.value)
const confirmation = ref(null)
const page = ref('list')
const title = computed(() => ({ list: '脚本列表', new: '新建脚本', edit: '编辑脚本' })[page.value])
const dirty = computed(() => page.value === 'edit' && (name.value !== original.value.name || code.value !== original.value.code))
const nameError = computed(() => {
  const value = name.value.trim()
  if (!value) return '请输入脚本名称'
  if (/[\[\]\r\n]/.test(value)) return '脚本名称不能包含方括号或换行'
  if (scripts.value.some(item => item !== original.value && item.name === value)) return '脚本名称已存在'
  return ''
})

function showList() {
  page.value = 'list'
  original.value = null
  result.value = null
  error.value = ''
}
function create(source = '') {
  page.value = 'new'
  original.value = null
  name.value = '新脚本'
  code.value = source
  result.value = null
  error.value = ''
  nextTick(() => dialog.value.querySelector('input').select())
}
function select(item) {
  original.value = item
  name.value = item.name
  code.value = item.code
  result.value = null
  error.value = ''
  page.value = 'edit'
}
function guard(action) {
  if (running.value || saving.value) return
  if (dirty.value) confirmation.value = { text: '放弃未保存的修改？', label: '放弃', action }
  else action()
}
function close() {
  dialog.value.close()
  editor.value = null
}
function cancel() {
  if (saving.value) return
  if (confirmation.value) confirmation.value = null
  else if (running.value) stop()
  else if (page.value === 'list' || (page.value === 'new' && insert)) close()
  else guard(showList)
}
function confirm() {
  const action = confirmation.value.action
  confirmation.value = null
  action()
}
async function persist(list) {
  saving.value = true
  error.value = ''
  try {
    await api.SaveScripts(list)
    scripts.value = list
    return true
  } catch (e) {
    error.value = e.message || String(e)
    return false
  } finally {
    saving.value = false
  }
}
async function save() {
  if (locked.value || nameError.value) return
  const item = { name: name.value.trim(), code: code.value }
  if (page.value === 'new') {
    if (await persist([...scripts.value, item])) showList()
    return
  }
  const previous = original.value.name
  if (dirty.value && !await persist(scripts.value.map(s => s === original.value ? item : s))) return
  if (item.name !== previous) {
    for (const flow of props.flows) rename(flow, previous, item.name, scriptToken)
  }
  if (insert) {
    close()
    insert(scriptToken(item.name))
  } else showList()
}
function remove() {
  const item = original.value
  const used = props.flows.filter(flow => inUse(flow, item.name, scriptToken))
  if (used.length) {
    error.value = '请先移除以下流程中的引用：' + used.map(flow => flow.name).join('、')
    return
  }
  confirmation.value = { text: '删除「' + item.name + '」？此操作无法撤销。', label: '删除', action: async () => {
    const list = scripts.value.filter(s => s !== item)
    if (await persist(list)) showList()
  } }
}
async function test() {
  error.value = ''
  result.value = null
  running.value = true
  try {
    const run = await api.TestScript(code.value)
    result.value = run
    error.value = run.error
  } catch (e) {
    error.value = e.message || String(e)
  } finally {
    running.value = false
  }
}
async function stop() {
  try { await api.StopScript() } catch (e) { error.value = e.message || String(e) }
}
onMounted(() => {
  dialog.value.showModal()
  if (insert) create()
})
onBeforeUnmount(() => { if (running.value) stop() })
</script>

<template>
  <dialog ref="dialog" class="library-dialog script-library" :class="{ 'library-list': page === 'list', creating: page === 'new' }"
          :aria-label="title" @cancel.prevent="cancel">
    <header>
      <NodeIcon icon="code" /><strong>{{ title }}</strong>
      <button v-if="page === 'edit'" class="copy" :disabled="locked || !!confirmation" title="复制脚本" aria-label="复制脚本"
              @click="guard(() => create(code))"><NodeIcon icon="copy" /></button>
      <button title="关闭" aria-label="关闭" :disabled="running || saving" @click="cancel">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M3 13 13 3" /></svg>
      </button>
    </header>
    <template v-if="page === 'list'">
      <nav aria-label="共享脚本">
        <button v-for="item in scripts" :key="item.name" @click="select(item)">
          <NodeIcon icon="code" /><span>{{ item.name }}</span>
          <span class="summary">{{ item.code.split('\n', 1)[0] }}</span>
        </button>
        <p v-if="!scripts.length">暂无脚本</p>
      </nav>
      <footer>
        <button class="new" title="新建脚本" aria-label="新建脚本" :disabled="locked" @click="create()">
          <NodeIcon icon="plus" />
        </button>
      </footer>
    </template>
    <template v-else>
      <ParameterForm :label="title" :inert="!!confirmation">
        <template #inputs>
          <div class="name">
            <ParameterInput v-model="name" label="脚本名称" required :error="nameError" :disabled="locked" example="生成用户名" />
            <button v-if="page === 'new'" class="primary" title="保存" aria-label="保存"
                    :disabled="locked || !!nameError" @click="save"><NodeIcon icon="save" /></button>
            <button v-else class="danger" title="删除脚本" aria-label="删除脚本" :disabled="locked" @click="remove">
              <NodeIcon icon="trash" />
            </button>
          </div>
          <div v-if="page === 'edit'" class="source">
            <strong>脚本内容</strong>
            <PythonEditor v-model="code" :inert="locked" @update:model-value="result = null; error = ''" />
          </div>
          <div v-if="running || result || error" class="output" aria-live="polite">
            <div v-if="running">正在运行…</div>
            <template v-else-if="result">
              <strong v-if="!result.error">返回结果</strong>
              <pre v-if="!result.error">{{ result.value === '' ? '空字符串' : result.value }}</pre>
              <strong v-if="result.log">调试日志</strong>
              <pre v-if="result.log">{{ result.log }}</pre>
            </template>
            <div v-if="error" role="alert">{{ error }}</div>
          </div>
        </template>
      </ParameterForm>
      <footer v-if="confirmation">
        <span>{{ confirmation.text }}</span>
        <button @click="confirmation = null">取消</button>
        <button class="danger" @click="confirm">{{ confirmation.label }}</button>
      </footer>
      <footer v-else-if="page === 'edit'" class="actions">
        <button v-if="running" class="danger" title="停止" aria-label="停止" @click="stop"><NodeIcon icon="stop" /></button>
        <button v-else class="test" title="测试" aria-label="测试" :disabled="locked || !code.trim()" @click="test">
          <NodeIcon icon="play" />
        </button>
        <button class="primary" title="保存" aria-label="保存" :disabled="locked || !!nameError || !code.trim()" @click="save">
          <NodeIcon icon="save" />
        </button>
      </footer>
    </template>
  </dialog>
</template>

<style scoped>
.creating { height: auto; }
.script-library .actions { justify-content: center; }
.script-library .actions button { min-width: 0; width: 36px; height: 36px; padding: 0; }
.actions .test:enabled { color: var(--success); }
.actions :is(.test, .danger) svg { fill: currentColor; }
.copy + button { margin-left: 0; }
.script-library:not(.creating) :deep(.param-group) { height: 100%; grid-template-rows: auto minmax(120px, 1fr); gap: 14px; }
.source { display: grid; grid-template-rows: auto minmax(0, 1fr); gap: 8px; min-width: 0; }
.output { max-height: 94px; user-select: text; }
</style>
