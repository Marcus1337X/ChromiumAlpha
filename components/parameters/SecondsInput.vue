<script setup>
import { ref } from 'vue'
import ParameterInput from './ParameterInput.vue'

defineProps({ label: String, error: String, timeout: Boolean })
const value = defineModel({ type: String })
const checked = ref(false)
const valid = /^\d+(?:\.\d{1,3})?$/
</script>

<template>
  <ParameterInput v-model="value" :label="label" unit="秒" inputmode="decimal" :example="timeout ? '留空默认 15 秒' : '1.250'"
                  :error="checked && timeout && value?.trim() && (!valid.test(value.trim()) || Number(value) <= 0)
                    ? '请输入正数，最多 3 位小数'
                    : checked && !timeout && !valid.test(value?.trim()) ? '请输入非负秒数，最多 3 位小数' : error"
                  @blur="checked = true" />
</template>
