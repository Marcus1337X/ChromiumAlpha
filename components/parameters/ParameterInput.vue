<script setup>
import NodeIcon from '../nodes/NodeIcon.vue'
import { computed, nextTick, onBeforeUnmount, ref, useId, watchPostEffect } from 'vue'
import { openScripts, scripts } from '../scripts/library.js'
import { variableToken, scriptToken, parts } from '../variables/model.js'

defineOptions({ inheritAttrs: false })
const props = defineProps({
  label: { type: String, required: true },
  type: { type: String, default: 'text' },
  unit: String,
  example: String,
  hint: String,
  error: String,
  required: Boolean,
  variables: Array,
  rows: { type: Number, default: 3 },
})
const model = defineModel()
const id = useId()
const showing = ref(false)
const choosing = ref('')
function toggle(kind) {
  choosing.value = choosing.value === kind ? '' : kind
  hideExample()
}
const field = ref(null)
const highlights = ref(null)
const composing = ref(false)
const segments = computed(() => props.variables && model.value && !composing.value ? parts(model.value) : [])
function syncScroll() {
  if (!highlights.value || !field.value) return
  highlights.value.scrollTop = field.value.scrollTop
  highlights.value.scrollLeft = field.value.scrollLeft
}
watchPostEffect(cleanup => {
  if (!highlights.value) return
  const resize = new ResizeObserver(() => {
    if (!highlights.value) return
    highlights.value.style.width = field.value.clientWidth + 'px'
    syncScroll()
  })
  resize.observe(field.value)
  cleanup(() => resize.disconnect())
})
async function insert(token) {
  const input = field.value
  const start = input.selectionStart
  model.value = input.value.slice(0, start) + token + input.value.slice(input.selectionEnd)
  choosing.value = ''
  await nextTick()
  input.focus()
  input.setSelectionRange(start + token.length, start + token.length)
}
const describedBy = computed(() => {
  if (props.error || props.hint) return id + '-help'
  if (showing.value) return id + '-example'
})
let timer

function hideExample() {
  clearTimeout(timer)
  showing.value = false
}

const events = {
  scroll: syncScroll,
  compositionstart() { composing.value = true },
  compositionend() { composing.value = false },
  mouseenter() {
    if (props.example && !props.error) timer = setTimeout(() => { showing.value = true }, 2000)
  },
  mouseleave: hideExample,
  input: hideExample,
  blur: hideExample,
  keydown(event) {
    if (event.key === 'Escape') hideExample()
  },
}
onBeforeUnmount(hideExample)
</script>

<template>
  <div class="param-field">
    <label :for="id">
      {{ label }}<span v-if="unit">（{{ unit }}）</span>
      <span v-if="required" class="param-required" aria-hidden="true">必填</span>
    </label>
    <div v-if="variables" class="insert">
      <button type="button" :aria-expanded="choosing === 'variables'" @mousedown.prevent @click="toggle('variables')" title="插入变量" aria-label="插入变量"><NodeIcon icon="variable" /></button>
      <button type="button" :aria-expanded="choosing === 'scripts'" @mousedown.prevent @click="toggle('scripts')" title="插入脚本" aria-label="插入脚本"><NodeIcon icon="code" /></button>
    </div>
    <div class="control" :class="{ marked: segments.length }">
      <textarea v-if="type === 'textarea'" ref="field" v-bind="$attrs" :id="id" v-model="model" :rows="rows"
                v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy" />
      <input v-else ref="field" v-bind="$attrs" :id="id" v-model="model" :type="type"
             v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy">
      <div v-if="segments.length" ref="highlights" class="highlights" aria-hidden="true"><span
        v-for="(part,index) in segments" :key="index" :class="part.type">{{ part.text }}</span></div>
    </div>
    <div v-if="choosing === 'scripts'" class="tokens">
      <button v-for="item in scripts" :key="item.name" type="button" @mousedown.prevent @click="insert(scriptToken(item.name))">{{ item.name }}</button>
      <button type="button" @mousedown.prevent @click="openScripts(insert)" title="新建脚本" aria-label="新建脚本"><NodeIcon icon="plus" /></button>
    </div>
    <div v-else-if="choosing === 'variables'" class="tokens">
      <span v-if="!variables.length" class="param-hint">请先添加变量</span>
      <button v-for="item in variables" :key="item.name" type="button" @mousedown.prevent @click="insert(variableToken(item.name))">{{ item.name }}</button>
    </div>
    <span v-if="showing && !error" :id="id + '-example'" role="tooltip" class="param-example">{{ example }}</span>
    <span v-if="hint || error" :id="id + '-help'" :class="error ? 'param-error' : 'param-hint'"
          aria-live="polite">{{ error || hint }}</span>
  </div>
</template>

<style scoped>
.control { position: relative; min-width: 0; }
.control :is(textarea,input) { display: block; }
.highlights { position: absolute; inset: 1px; padding: 7px 10px; overflow: hidden; pointer-events: none; user-select: none; white-space: pre; }
textarea + .highlights { white-space: pre-wrap; overflow-wrap: break-word; }
textarea + .highlights::after { content: '\200b'; }
.highlights .variable { color: var(--accent); }
.highlights .script { color: #744DA9; }
@media (forced-colors: none) {
  .control.marked :is(textarea,input) { -webkit-text-fill-color: transparent; caret-color: var(--text-primary); }
  .control.marked :is(textarea,input)::selection { background: var(--accent-background); }
}
@media (forced-colors: active) { .highlights { display: none; } }
.param-field:has(.insert) { grid-template-columns: minmax(0, 1fr) auto; }
.param-field:has(.insert) > :not(label, .insert) { grid-column: 1 / -1; }
.insert button, .tokens button[aria-label] { display: grid; place-items: center; width: 26px; height: 24px; padding: 0; }
button svg { width: 16px; height: 16px; }
.insert { display: flex; margin-block: -2px; align-items: center; gap: 4px; }
button { border: 0; border-radius: 4px; background: transparent; color: var(--accent-pressed); font: inherit; font-size: 12px; padding: 0 4px; cursor: pointer; }
button:focus-visible { outline: 2px solid var(--focus); }
.tokens { display: flex; flex-wrap: wrap; gap: 6px; }
.tokens button, .insert button:hover, .insert button[aria-expanded=true] { background: var(--accent-background); }
.tokens button { padding: 3px 8px; max-width: 100%; overflow-wrap: anywhere; }
.tokens button:hover { color: white; background: var(--accent); }
</style>
