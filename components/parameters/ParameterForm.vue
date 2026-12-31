<script setup>
import './parameters.css'

defineProps({
  label: { type: String, required: true },
  emptyText: { type: String, default: '无需设置' },
})
</script>

<template>
  <div class="parameters" role="region" :aria-label="label">
    <div v-if="$slots.inputs || $slots.choices" class="param-group">
      <slot name="inputs" />
      <slot name="choices" />
    </div>
    <p v-else class="empty">{{ emptyText }}</p>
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
