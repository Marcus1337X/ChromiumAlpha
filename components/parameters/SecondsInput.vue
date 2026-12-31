<script setup>
import { ref } from 'vue'
import ParameterInput from './ParameterInput.vue'

defineProps({ label: String, error: String })
const value = defineModel({ type: String })
const checked = ref(false)
const valid = /^\d+(?:\.\d{1,3})?$/
</script>

<template>
  <ParameterInput v-model="value" :label="label" unit="秒" inputmode="decimal" example="1.250"
                  :error="checked && !valid.test(value?.trim()) ? '请输入非负秒数，最多 3 位小数' : error"
                  @blur="checked = true" />
</template>
