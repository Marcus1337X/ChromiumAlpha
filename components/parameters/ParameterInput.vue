<script setup>
import ReferencePicker from './ReferencePicker.vue'
import { computed, inject, nextTick, onBeforeUnmount, ref, useId, watchPostEffect } from 'vue'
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
const createVariable = inject('createVariable', null)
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
function createReference(kind) {
  const { selectionStart, selectionEnd } = field.value
  const apply = token => insert(token, selectionStart, selectionEnd)
  if (kind === 'variable') createVariable(name => apply(variableToken(name)))
  else openScripts(apply)
}
async function insert(token, start = field.value.selectionStart, end = field.value.selectionEnd) {
  const input = field.value
  model.value = input.value.slice(0, start) + token + input.value.slice(end)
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
      <ReferencePicker icon="variable" label="变量" :items="variables" @open="hideExample"
                       @choose="insert(variableToken($event))" @create="createReference('variable')" />
      <ReferencePicker icon="code" label="脚本" :items="scripts" @open="hideExample"
                       @choose="insert(scriptToken($event))" @create="createReference('script')" />
    </div>
    <div class="control" :class="{ marked: segments.length }">
      <textarea v-if="type === 'textarea'" ref="field" v-bind="$attrs" :id="id" v-model="model" :rows="rows"
                v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy" />
      <input v-else ref="field" v-bind="$attrs" :id="id" v-model="model" :type="type"
             v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy">
      <div v-if="segments.length" ref="highlights" class="highlights" aria-hidden="true"><span
        v-for="(part,index) in segments" :key="index" :class="part.type">{{ part.text }}</span></div>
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
.insert { display: flex; margin-block: -2px; align-items: center; gap: 4px; }
</style>
