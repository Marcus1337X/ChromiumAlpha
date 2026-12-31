<script setup>
defineProps({ label: { type: String, required: true }, hint: String, disabled: Boolean })
const model = defineModel({ type: Boolean, required: true })
</script>

<template>
  <label class="param-switch">
    <span>{{ label }}<small v-if="hint" class="param-hint">{{ hint }}</small></span>
    <input type="checkbox" role="switch" v-model="model" :disabled="disabled">
  </label>
</template>

<style scoped>
label { display: flex; gap: 12px; align-items: center; justify-content: space-between; min-height: 36px; cursor: pointer; }
small { display: block; font-weight: 400; }
input {
  appearance: none;
  flex: none;
  margin: 0;
  width: 40px;
  height: 22px;
  padding: 4px;
  border-radius: 12px;
  border: 1px solid var(--icon-secondary);
  color: var(--icon-secondary);
  cursor: inherit;
}
input::before { content: ''; display: block; width: 12px; height: 12px; border-radius: 50%; background: currentColor; }
input:checked { color: white; background: var(--accent); border-color: transparent; }
input:checked::before { transform: translateX(18px); }
label:hover input:enabled { background: var(--control-hover); }
label:hover input:enabled:checked { background: var(--accent-hover); }
label:has(:disabled) { color: var(--icon-disabled); cursor: default; }
input:disabled { color: var(--icon-disabled); border-color: currentColor; background: var(--disabled-background); }
input:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }
@media (prefers-reduced-motion: no-preference) {
  input::before { transition: transform 140ms ease; }
}
</style>
