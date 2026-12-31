<script setup>
import { computed, ref } from 'vue'
import { ParameterForm, ParameterInput } from './index.js'
import { nodeLabel } from '../nodes/operations.js'

const props = defineProps({ node: Object })
const label = computed({
  get: () => props.node.label ?? props.node.name,
  set: value => { props.node.label = value },
})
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
  <ParameterForm :label="node.name + '参数'">
    <template #inputs>
      <ParameterInput v-model="label" label="节点名称" :placeholder="node.name"
                      @blur="label = nodeLabel(node)" @keydown.enter="!$event.isComposing && $event.target.blur()" />
      <ParameterInput v-if="node.name === '打开网页'" v-model.trim="node.url" label="网页地址" type="url" required
                      placeholder="https://example.com" :error="urlError" @blur="checked = true" />
      <span v-else-if="!node.description" class="param-error">此操作已移除，请删除该节点。</span>
      <span v-else class="param-empty">无需设置</span>
    </template>
  </ParameterForm>
</template>
