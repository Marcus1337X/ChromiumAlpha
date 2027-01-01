<script setup>
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'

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
})
const model = defineModel()
const id = useId()
const showing = ref(false)
const choosing = ref(false)
const field = ref(null)
async function insert(name) {
  const input = field.value
  const token = '{{' + name + '}}'
  const start = input.selectionStart
  model.value = input.value.slice(0, start) + token + input.value.slice(input.selectionEnd)
  choosing.value = false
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
    <button v-if="variables" type="button" class="insert" :aria-expanded="choosing"
            @mousedown.prevent @click="choosing = !choosing; hideExample()">插入变量</button>
    <textarea v-if="type === 'textarea'" ref="field" v-bind="$attrs" :id="id" v-model="model" rows="3"
              v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy" />
    <input v-else ref="field" v-bind="$attrs" :id="id" v-model="model" :type="type"
           v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy">
    <div v-if="choosing" class="tokens">
      <span v-if="!variables.length" class="param-hint">请先添加变量</span>
      <button v-for="item in variables" :key="item.name" type="button" @mousedown.prevent @click="insert(item.name)">{{ item.name }}</button>
    </div>
    <span v-if="showing && !error" :id="id + '-example'" role="tooltip" class="param-example">{{ example }}</span>
    <span v-if="hint || error" :id="id + '-help'" :class="error ? 'param-error' : 'param-hint'"
          aria-live="polite">{{ error || hint }}</span>
  </div>
</template>

<style scoped>
.insert { position: absolute; top: 0; right: 0; }
button { border: 0; border-radius: 4px; background: transparent; color: var(--accent-pressed); font: inherit; font-size: 12px; padding: 0 4px; cursor: pointer; }
button:focus-visible { outline: 2px solid var(--focus); }
.tokens { display: flex; flex-wrap: wrap; gap: 6px; }
.tokens button, .insert:hover { background: var(--accent-background); }
.tokens button { padding: 3px 8px; max-width: 100%; overflow-wrap: anywhere; }
.tokens button:hover { color: white; background: var(--accent); }
</style>
