<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { api, busy, elementToken, pickerOpen, syncPicker } from '../execution.js'
import NodeIcon from '../nodes/NodeIcon.vue'

const props = defineProps({ node: Object, label: { type: String, default: '网页元素' }, destination: Boolean })
const field = computed(() => props.destination ? 'destination' : 'element')
const target = computed(() => props.node[field.value])
const byOrder = computed(() => target.value?.position)
const confirmOrder = computed(() => byOrder.value && target.value.confidence === 'pending')
const phase = ref('')
const pages = ref([])
const opening = ref(false)
const confirming = ref(false)
const resetting = ref(false)
const error = ref('')
const status = ref('')
const savedStatus = computed(() => {
  if (confirmOrder.value) return `同一区域有 ${byOrder.value.count} 个相似元素，顺序变化可能选错`
  if (byOrder.value) return `按顺序定位 · 第 ${byOrder.value.index} 个，共 ${byOrder.value.count} 个`
  if (target.value?.confidence === 'pending') return '待确认 · 请重新拾取可区分的元素'
  if (target.value?.confidence === 'weak') return '定位依据较少，建议测试定位'
  return '上次验证 · 唯一匹配'
})
const suggestions = ref([])
const locked = computed(() => busy.value || !!elementToken.value || opening.value || resetting.value)
const messages = {
  starting: '正在连接浏览器',
  listing: '正在获取标签页',
  choosing: '请选择目标标签页',
  picking: '左键选取，右键或 Esc 取消',
  analyzing: '正在验证目标',
  testing: '正在测试定位',
}
let token = ''
let testing = false
const off = window.runtime?.EventsOn('element-phase', event => {
  if (token && event.token === token) phase.value = event.phase
})

function pickerMessage(cause) {
  const message = String(cause?.message ?? cause).replace(/^(?:Error:\s*)+/, '')
  return message.replace(/^已取消拾取(?:，原目标已保留)?(?=\n|$)/, target.value ? '已取消拾取，原目标已保留' : '已取消拾取')
}

function cancelFromPanel() {
  error.value = testing ? '已取消测试定位' : pickerMessage('已取消拾取')
  cancel()
}

function cancel() {
  if (!token) return
  const old = token
  const pending = phase.value === 'choosing' || phase.value === 'listing'
  token = ''
  phase.value = ''
  pages.value = []
  if (pending) {
    elementToken.value = ''
    return
  }
  api.CancelElement(old).catch(e => { error.value = pickerMessage(e) })
}
onBeforeUnmount(() => { off?.(); cancel() })

watch(pickerOpen, open => {
  if (!open && ['listing', 'choosing'].includes(phase.value)) cancel()
})

function clear() {
  delete props.node[field.value]
  suggestions.value = []
  status.value = error.value = ''
}

async function toggleEnvironment() {
  opening.value = true
  error.value = ''
  try {
    if (!api?.SetPickerOpen) throw new Error('请使用新版桌面客户端')
    await api.SetPickerOpen(!pickerOpen.value)
    await syncPicker()
  } catch (e) {
    error.value = pickerMessage(e)
  } finally {
    opening.value = false
  }
}

async function resetEnvironment() {
  resetting.value = true
  error.value = ''
  try {
    if (!api?.ResetPickerEnvironment) throw new Error('请使用新版桌面客户端')
    await api.ResetPickerEnvironment()
    suggestions.value = []
    status.value = ''
    confirming.value = false
  } catch (e) {
    error.value = pickerMessage(e)
  } finally {
    resetting.value = false
  }
}

async function request(probe) {
  if (locked.value) return
  if (!api?.PickerPages) {
    error.value = '请使用新版桌面客户端'
    return
  }
  const id = crypto.randomUUID()
  token = elementToken.value = id
  testing = probe
  suggestions.value = []
  phase.value = 'listing'
  error.value = ''
  try {
    const tabs = await api.PickerPages()
    if (token !== id) return
    if (tabs.length === 1) return run(tabs[0].id)
    pages.value = tabs
    phase.value = 'choosing'
  } catch (e) {
    if (token !== id) return
    error.value = pickerMessage(e)
    cancel()
  }
}

async function run(pageId) {
  const id = token
  const probe = testing
  pages.value = []
  phase.value = probe ? 'testing' : 'starting'
  error.value = ''
  const { id: step, name } = props.node
  try {
    const confirm = probe && confirmOrder.value
    const element = confirm ? { ...target.value, confidence: 'weak' } : target.value
    const reply = await api.ElementTask(id, JSON.stringify({ id: step, name, endpoint: props.destination, element: probe ? element : undefined }), probe, pageId)
    if (id !== token) return
    const data = JSON.parse(reply)
    if (probe) {
      if (data.suggestions?.length) {
        error.value = '原规则已失效，请核对后重新拾取'
        suggestions.value = data.suggestions
        return
      }
      if (confirm) {
        if (!data.visible || !data.viewport) {
          error.value = '目标不可见，请滚动到目标后再确认'
          return
        }
        if (data.readiness !== 'OK') {
          error.value = '目标暂不可操作，请检查遮挡或禁用状态'
          return
        }
        props.node[field.value] = element
      }
      const state = !data.visible ? '已隐藏' : data.viewport ? '可见' : '目标在视口外'
      status.value = byOrder.value ? `按顺序定位 · 第 ${byOrder.value.index} 个 · ${state}` : '唯一匹配 · ' + state
    } else {
      props.node[field.value] = data
      status.value = ['pending', 'weak'].includes(data.confidence) ? '' : '唯一匹配'
    }
  } catch (e) {
    if (token === id) error.value = pickerMessage(e)
  } finally {
    if (elementToken.value === id) elementToken.value = ''
    if (token === id) {
      token = ''
      phase.value = ''
    }
  }
}

const cancelLabel = computed(() => phase.value === 'testing' ? '取消测试' : '取消拾取')
const pickLabel = computed(() => target.value ? '重新拾取' : '拾取元素')
const testLabel = computed(() => confirmOrder.value ? '测试并确认第 ' + byOrder.value.index + ' 个' : '测试定位')
</script>

<template>
  <section class="target" :aria-label="label">
    <div class="heading">
      <strong>{{ label }}</strong>
      <template v-if="!destination">
        <button class="environment" aria-label="拾取环境" :disabled="locked || confirming" :aria-pressed="pickerOpen"
                :title="opening ? '切换中…' : pickerOpen ? '关闭拾取环境' : '打开拾取环境'" @click="toggleEnvironment">
          <NodeIcon icon="power" />
        </button>
        <button :disabled="locked || confirming" aria-label="重置拾取环境" title="重置拾取环境" @click="confirming = true; error = ''">
          <NodeIcon icon="refresh" />
        </button>
      </template>
    </div>
    <div v-if="confirming" class="card" role="group" aria-label="重置拾取环境">
      <strong>重置拾取环境？</strong>
      <span>将清除缓存、Cookie 和本地存储，所有拾取标签页返回起始页。</span>
      <span v-if="error" class="failure" role="alert">{{ error }}</span>
      <div class="buttons">
        <button :disabled="resetting" @click="confirming = false; error = ''">取消</button>
        <button class="failure" :disabled="locked" @click="resetEnvironment">{{ resetting ? '重置中…' : '确认重置' }}</button>
      </div>
    </div>
    <div v-else class="card">
      <div v-if="target" class="identity">
        <NodeIcon :icon="node.icon" tone="blue" />
        <span>{{ target.name }}</span>
      </div>
      <div aria-live="polite" :class="{ failure: error }">
        {{ messages[phase] || error || (target ? status || savedStatus :
          ['input', 'clear'].includes(node.intent) ? '未拾取时使用当前焦点所在的输入框' : '请选择网页元素') }}
      </div>
      <ol v-if="suggestions.length" class="suggestions">
        <li v-for="(item, index) in suggestions" :key="index">
          {{ item.evidence.join('、') }}一致 · {{ item.position }}
        </li>
      </ol>
      <div v-if="pages.length" class="pages">
        <button v-for="tab in pages" :key="tab.id" @click="run(tab.id)">
          <NodeIcon icon="globe" /><span>{{ tab.title || tab.host }}<small>{{ tab.host }}</small></span>
        </button>
      </div>
      <div class="buttons">
        <button v-if="phase" @click="cancelFromPanel" :title="cancelLabel" :aria-label="cancelLabel">
          <NodeIcon icon="closeTab" />
        </button>
        <template v-else>
          <button class="primary" :title="pickLabel" :aria-label="pickLabel" :disabled="locked || !pickerOpen" @click="request(false)">
            <NodeIcon icon="hover" />
          </button>
          <button v-if="target" :disabled="locked || !pickerOpen" @click="request(true)" :title="testLabel" :aria-label="testLabel">
            <NodeIcon icon="eye" />
          </button>
          <button v-if="target" :disabled="locked" @click="clear" title="清除元素" aria-label="清除元素">
            <NodeIcon icon="erase" />
          </button>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.target { display: grid; gap: 8px; min-width: 0; }
strong { font-weight: 600; }
.heading { display: flex; gap: 4px; align-items: center; flex-wrap: wrap; }
.heading strong { margin-right: auto; }
.heading button { width: 30px; padding: 0; color: var(--accent-pressed); border-color: transparent; min-height: 28px; }
.heading .environment { color: var(--text-secondary); border-color: var(--control-border); }
.heading .environment[aria-pressed="true"] { color: var(--accent-pressed); background: var(--accent-background); border-color: var(--accent); }
.heading .environment[aria-pressed="true"]:enabled:hover { background: var(--accent); color: white; }
.pages { display: grid; gap: 4px; max-height: 170px; overflow: auto; }
.pages button { min-width: 0; justify-content: start; text-align: left; padding-block: 5px; }
.pages button span { min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.pages small { display: block; color: var(--text-secondary); }
.card {
  display: grid;
  gap: 10px;
  padding: 14px;
  border: 1px solid var(--card-border);
  border-radius: 8px;
  background: var(--panel-background);
  color: var(--text-secondary);
}
.identity, .buttons, button { display: flex; align-items: center; gap: 6px; }
.identity { font-weight: 600; color: var(--text-primary); gap: 10px; }
.identity svg { box-sizing: content-box; flex: none; }
.suggestions { padding-left: 22px; margin: 0; }
.failure { color: var(--danger); }
.buttons { flex-wrap: wrap; }
button {
  justify-content: center;
  min-height: 32px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--control-border);
  background: var(--content-background);
  font: inherit;
  color: var(--text-primary);
  cursor: pointer;
}
button svg { width: 15px; height: 15px; }
button:enabled:hover { background: var(--control-hover); }
.primary { color: white; background: var(--accent); border-color: transparent; }
.primary:enabled:hover { background: var(--accent-hover); }
button:disabled { opacity: .55; cursor: default; }
</style>
