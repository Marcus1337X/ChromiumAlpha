<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { api, busy, elementToken } from '../execution.js'
import NodeIcon from '../nodes/NodeIcon.vue'

const props = defineProps({ node: Object })
const phase = ref('')
const error = ref('')
const status = ref('')
const locked = computed(() => busy.value || !!elementToken.value)
const messages = {
  starting: '正在连接浏览器',
  picking: '移到目标上，单击选取，Esc 取消',
  analyzing: '正在验证目标',
  testing: '正在测试定位',
}
const readiness = { OK: '可操作', OFFSCREEN: '目标在视口外', BLOCKED: '目标被遮挡', NOT_READY: '暂不可操作' }
let token = ''
const off = window.runtime?.EventsOn('element-phase', event => {
  if (token && event.token === token) phase.value = event.phase
})

function cancel() {
  if (!token) return
  const old = token
  token = ''
  phase.value = ''
  api.CancelElement(old).catch(e => { error.value = String(e) })
}
onBeforeUnmount(() => { off?.(); cancel() })

function clear() {
  delete props.node.element
  status.value = error.value = ''
}

async function request(probe) {
  if (locked.value) return
  if (!api?.ElementTask) {
    error.value = '请使用新版桌面客户端'
    return
  }
  const id = crypto.randomUUID()
  token = elementToken.value = id
  phase.value = probe ? 'testing' : 'starting'
  error.value = ''
  const { name, element } = props.node
  try {
    const reply = await api.ElementTask(id, JSON.stringify({ name, element: probe ? element : undefined }), probe)
    if (id !== token) return
    const data = JSON.parse(reply)
    if (probe) {
      const state = ['appear', 'gone'].includes(props.node.intent)
        ? (data.visible ? '可见' : '已隐藏') : readiness[data.readiness]
      status.value = '唯一匹配 · ' + state
    } else {
      props.node.element = data
      status.value = '唯一匹配'
    }
  } catch (e) {
    if (token === id) error.value = String(e)
  } finally {
    if (elementToken.value === id) elementToken.value = ''
    if (token === id) {
      token = ''
      phase.value = ''
    }
  }
}
</script>

<template>
  <section class="target" aria-label="网页元素">
    <strong>网页元素</strong>
    <div class="card">
      <div v-if="node.element" class="identity">
        <NodeIcon :icon="node.icon" tone="blue" />
        <span>{{ node.element.name }}</span>
      </div>
      <div aria-live="polite" :class="{ failure: error }">
        {{ messages[phase] || error || (node.element ? status || '上次验证 · 唯一匹配' : '请选择网页元素') }}
      </div>
      <div class="buttons">
        <button v-if="phase" @click="cancel">
          <NodeIcon icon="closeTab" />{{ phase === 'testing' ? '取消测试' : '取消拾取' }}
        </button>
        <template v-else>
          <button class="primary" :disabled="locked" @click="request(false)">
            <NodeIcon icon="hover" />{{ node.element ? '重新拾取' : '拾取元素' }}
          </button>
          <button v-if="node.element" :disabled="locked" @click="request(true)">
            <NodeIcon icon="eye" />测试定位
          </button>
          <button v-if="node.element" :disabled="locked" @click="clear">
            <NodeIcon icon="erase" />清除元素
          </button>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.target { display: grid; gap: 8px; min-width: 0; }
strong { font-weight: 600; }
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
