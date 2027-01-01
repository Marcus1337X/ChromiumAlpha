<script setup>
import NodeIcon from '../nodes/NodeIcon.vue'
import { useId } from 'vue'

defineProps({
  label: { type: String, required: true },
  options: { type: Array, required: true },
  multiple: Boolean,
  inline: Boolean,
  error: String,
})
const model = defineModel()
const id = useId()
</script>

<template>
  <fieldset class="param-choices" :aria-describedby="error ? id + '-error' : undefined">
    <legend>{{ label }}</legend>
    <div class="options" :class="{ inline: inline && !multiple }">
      <label v-for="option in options" :key="option.value" :title="option.icon ? option.label : undefined">
        <input v-model="model" :type="multiple ? 'checkbox' : 'radio'" :name="id"
               :aria-label="option.label" :value="option.value" :disabled="option.disabled">
        <NodeIcon v-if="option.icon" :icon="option.icon" /><span v-else>{{ option.label }}<small v-if="option.hint" class="param-hint">{{ option.hint }}</small></span>
      </label>
    </div>
    <span v-if="error" :id="id + '-error'" class="param-error" role="alert">{{ error }}</span>
  </fieldset>
</template>

<style scoped>
fieldset { margin: 0; padding: 0; border: 0; min-width: 0; }
legend { padding: 0; margin-bottom: 8px; }
.options { display: grid; border: 1px solid var(--control-border); border-radius: 7px; }
label {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 36px;
  padding: 7px 10px;
  cursor: pointer;
  border-radius: 6px;
}
label + label { border-top: 1px solid var(--divider); }
label:hover { background: var(--control-hover); }
label:active { background: var(--control-pressed); }
input { margin: 0; width: 16px; height: 16px; flex: none; accent-color: var(--accent); }
small { display: block; }
.inline { grid-template-columns: repeat(auto-fit, minmax(min(84px, 100%), 1fr)); gap: 3px; padding: 3px; background: var(--panel-background); border-color: var(--card-border); }
label svg { width: 17px; height: 17px; flex: none; }
.inline label { gap: 5px; position: relative; justify-content: center; padding: 5px 6px; min-height: 30px; border: 1px solid transparent; text-align: center; }
.inline input { position: absolute; opacity: 0; inset: 0; width: 100%; height: 100%; cursor: inherit; }
.inline label:has(:enabled:checked) { background: var(--content-background); border-color: var(--control-border); color: var(--accent-pressed); box-shadow: 0 1px 3px var(--shadow-light); }
label:has(:disabled) { background: var(--disabled-background); color: var(--icon-disabled); cursor: default; }
label:has(:focus-visible) { outline: 2px solid var(--focus); outline-offset: 1px; }
.param-error { display: block; margin-top: 6px; }
@container (max-width: 310px) {
  .inline { grid-template-columns: 1fr; }
  .inline:has(label:nth-child(2):last-child) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
