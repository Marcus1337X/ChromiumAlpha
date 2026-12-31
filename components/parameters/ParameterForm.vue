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
    <span v-else>{{ emptyText }}</span>
  </div>
</template>
