<script setup>
import { useId } from 'vue'
defineProps({ label: String, options: Array })
const value = defineModel()
const id = useId()
</script>

<template>
  <div class="param-field">
    <label :for="id">{{ label }}</label>
    <select :id="id" v-model="value">
      <option v-for="item in options" :key="item" :value="item">{{ item }}</option>
    </select>
  </div>
</template>
