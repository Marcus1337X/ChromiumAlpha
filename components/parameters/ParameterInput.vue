<script setup>
import { computed, onBeforeUnmount, ref, useId } from 'vue'

defineOptions({ inheritAttrs: false })
const props = defineProps({
  label: { type: String, required: true },
  type: { type: String, default: 'text' },
  unit: String,
  example: String,
  hint: String,
  error: String,
  required: Boolean,
})
const model = defineModel()
const id = useId()
const showing = ref(false)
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
    <textarea v-if="type === 'textarea'" v-bind="$attrs" :id="id" v-model="model" rows="3"
              v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy" />
    <input v-else v-bind="$attrs" :id="id" v-model="model" :type="type"
           v-on="events" :required="required" :aria-invalid="!!error" :aria-describedby="describedBy">
    <span v-if="showing && !error" :id="id + '-example'" role="tooltip" class="param-example">{{ example }}</span>
    <span v-if="hint || error" :id="id + '-help'" :class="error ? 'param-error' : 'param-hint'"
          aria-live="polite">{{ error || hint }}</span>
  </div>
</template>
