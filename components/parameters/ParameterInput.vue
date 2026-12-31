<script setup>
import { useId } from 'vue'

defineOptions({ inheritAttrs: false })
defineProps({
  label: { type: String, required: true },
  type: { type: String, default: 'text' },
  unit: String,
  hint: String,
  error: String,
  required: Boolean,
})
const model = defineModel()
const id = useId()
</script>

<template>
  <div class="param-field">
    <label :for="id">
      {{ label }}<span v-if="unit">（{{ unit }}）</span>
      <span v-if="required" class="param-required" aria-hidden="true">必填</span>
    </label>
    <textarea v-if="type === 'textarea'" v-bind="$attrs" :id="id" v-model="model" rows="3"
              :required="required" :aria-invalid="!!error" :aria-describedby="hint || error ? id + '-help' : undefined" />
    <input v-else v-bind="$attrs" :id="id" v-model="model" :type="type"
           :required="required" :aria-invalid="!!error" :aria-describedby="hint || error ? id + '-help' : undefined">
    <span v-if="hint || error" :id="id + '-help'" :class="error ? 'param-error' : 'param-hint'"
          aria-live="polite">{{ error || hint }}</span>
  </div>
</template>
