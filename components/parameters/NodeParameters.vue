<script setup>
import { computed, ref } from 'vue'
import { ParameterForm, ParameterInput } from './index.js'

const props = defineProps({ node: Object })
const checked = ref(false)
const urlError = computed(() => {
  if (!checked.value) return ''
  const url = props.node.url?.trim()
  if (!url) return '请输入网页地址'
  return /^https?:\/\//i.test(url) && URL.canParse(url)
    ? '' : '请输入完整网址，例如 https://example.com'
})
</script>

<template>
  <ParameterForm :label="node.name + '参数'"
                 :empty-text="node.description ? undefined : '此操作已移除，请删除该节点。'">
    <template v-if="node.name === '打开网页'" #inputs>
      <ParameterInput v-model.trim="node.url" label="网页地址" type="url" required
                      placeholder="https://example.com" :error="urlError" @blur="checked = true" />
    </template>
  </ParameterForm>
</template>
