<script setup>
import { ParameterForm } from './index.js'

defineProps({ node: Object })
</script>

<template>
  <ParameterForm :label="node.name + '参数'"
                 :empty-text="node.description ? undefined : '此操作已移除，请删除该节点。'" />
</template>
