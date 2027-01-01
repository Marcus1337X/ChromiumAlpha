<script setup>
import { computed, ref, watch } from 'vue'
import { ParameterInput } from '../parameters/index.js'
import { nameError, rename } from './model.js'
import { busy, status } from '../execution.js'

const props = defineProps({ flow: Object, name: String })
const emit = defineEmits(['renamed'])
const draft = ref(props.name)
watch(() => props.name, name => { draft.value = name })
const error = computed(() => nameError(props.flow, draft.value.trim(), props.name))
function commit() {
  if (error.value) {
    draft.value = props.name
    return
  }
  draft.value = draft.value.trim()
  rename(props.flow, props.name, draft.value)
  emit('renamed', draft.value)
}
</script>

<template>
  <ParameterInput v-model="draft" label="变量名称" :error="error" :disabled="busy && flow.id === status.Flow"
                  example="用户名" @blur="commit" @keydown.enter="!$event.isComposing && $event.target.blur()"
                  @keydown.esc="draft = name" />
</template>
