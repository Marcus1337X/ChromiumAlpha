<script setup>
import './parameters.css'

defineProps({ node: Object })
</script>

<template>
  <div class="parameters" role="region" :aria-label="node.name + '参数'">
    <p class="empty">{{ node.description ? '无需设置' : '此操作已移除，请删除该节点。' }}</p>
  </div>
</template>

<style scoped>
.empty {
  display: grid;
  place-items: center;
  height: 100%;
  margin: 0;
  color: var(--text-muted);
}
</style>
