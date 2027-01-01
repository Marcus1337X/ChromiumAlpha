<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { api, busy } from '../execution.js'
import { ParameterInput } from '../parameters/index.js'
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
const revision = ref(0)
const dirty = computed(() => name.value !== original.value.name || code.value !== original.value.code)
const current = computed(() => scripts.value.indexOf(original.value))
const saveLabel = computed(() => insert ? '保存并插入' : current.value >= 0 && !dirty.value ? '已保存' : '保存')
const example = 'print("你好，ChromiumAlpha")\n'

function select(item) {
  original.value = item
  name.value = item.name
  code.value = item.code
  result.value = null
  error.value = ''
  revision.value++
}
function create(source = example) {
  let index = 1
  const names = new Set(scripts.value.map(item => item.name))
  let title
  do { title = '脚本' + String(index++).padStart(2, '0') } while (names.has(title))
  select({ name: title, code: source })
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
  if (confirmation.value) confirmation.value = null
  else if (running.value) stop()
  else guard(close)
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
  const title = name.value.trim()
  const index = current.value
  const previous = original.value.name
  const list = scripts.value.slice()
  const item = { name: title, code: code.value }
  if (index < 0) list.push(item)
  else list[index] = item
  if (!await persist(list)) return
  if (index >= 0 && title !== previous) {
    for (const flow of props.flows) rename(flow, previous, title, scriptToken)
  }
  original.value = item
  name.value = title
  if (insert) {
    close()
    insert(scriptToken(title))
  }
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
    if (await persist(list)) list.length ? select(list[0]) : create()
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
if (!insert && scripts.value.length) select(scripts.value[0])
else create()
onMounted(() => dialog.value.showModal())
onBeforeUnmount(() => { if (running.value) stop() })
</script>

<template>
  <dialog ref="dialog" class="library-dialog script-library" aria-label="Python 脚本库" @cancel.prevent="cancel">
    <header>
      <NodeIcon icon="code" /><strong>Python 脚本库</strong>
      <button title="关闭" aria-label="关闭" :disabled="running || saving" @click="guard(close)">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3l10 10M3 13 13 3" /></svg>
      </button>
    </header>
    <div class="library-body" :inert="!!confirmation">
      <nav aria-label="共享脚本">
        <button class="new" title="新建脚本" aria-label="新建脚本" :disabled="locked" @click="guard(() => create())">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
        </button>
        <button v-for="item in scripts" :key="item.name" :disabled="running || saving"
                :aria-pressed="original === item" @click="guard(() => select(item))">
          <NodeIcon icon="code" /><span :title="item.name">{{ item.name }}</span>
        </button>
      </nav>
      <div class="workspace parameters">
        <div class="library-name">
          <ParameterInput v-model="name" label="脚本名称" example="生成用户名" :disabled="locked" />
          <button :disabled="locked" title="复制脚本" aria-label="复制脚本" @click="create(code)"><NodeIcon icon="copy" /></button>
          <button v-if="current >= 0" class="danger" :disabled="locked" title="删除脚本" aria-label="删除脚本" @click="remove"><NodeIcon icon="trash" /></button>
        </div>
        <PythonEditor :key="revision" v-model="code" :inert="locked" @update:model-value="result = null; error = ''" />
        <div class="output" aria-live="polite">
          <div v-if="running">正在运行…</div>
          <template v-else-if="result">
            <strong v-if="!result.error">返回结果</strong>
            <pre v-if="!result.error">{{ result.value === '' ? '空字符串' : result.value }}</pre>
            <strong v-if="result.log">调试日志</strong>
            <pre v-if="result.log">{{ result.log }}</pre>
          </template>
          <div v-else-if="!error">粘贴 Python 代码后点「测试运行」。依次识别 <code>main()</code> 返回值、<code>result</code>、末行表达式和 <code>print()</code> 输出。</div>
          <div v-if="error" role="alert">{{ error }}</div>
        </div>
      </div>
    </div>
    <footer v-if="confirmation">
      <span>{{ confirmation.text }}</span>
      <button @click="confirmation = null">取消</button>
      <button class="danger" @click="confirm">{{ confirmation.label }}</button>
    </footer>
    <footer v-else>
      <span>{{ busy ? '流程结束后可修改脚本' : '各流程共享脚本。脚本可访问本机文件，仅运行可信代码。' }}</span>
      <button v-if="running" class="danger" title="停止" aria-label="停止" @click="stop"><NodeIcon icon="stop" /></button>
      <button v-else :disabled="locked" title="测试运行" aria-label="测试运行" @click="test"><NodeIcon icon="play" /></button>
      <button class="primary" :disabled="locked || (!insert && current >= 0 && !dirty)" @click="save"
              :title="saveLabel" :aria-label="saveLabel">
        <NodeIcon icon="save" />
      </button>
    </footer>
  </dialog>
</template>
