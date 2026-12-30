<script setup>
import FlowIcon from './FlowIcon.vue'

defineProps({ current: Object, flows: Array, limit: Number })
defineEmits(['select', 'create', 'remove'])
</script>

<template>
  <button class="pill" popovertarget="flow-list" title="切换流程">
    <FlowIcon width="16" height="16" />
    {{ current.name }}
    <svg class="arrow" width="12" height="12" aria-hidden="true"><path d="m2 8 4-4 4 4" /></svg>
  </button>
  <div id="flow-list" popover aria-label="流程列表" role="group">
    <div class="items">
      <div v-for="(flow, index) in flows" :key="flow.id" class="row"
           :class="{ active: flow.id === current.id }">
        <button class="choice" :aria-current="flow.id === current.id" :autofocus="flow.id === current.id"
                popovertarget="flow-list" popovertargetaction="hide" @click="$emit('select', flow.id)">
          <FlowIcon width="16" height="16" />
          {{ flow.name }}
        </button>
        <button class="delete" :aria-label="'删除' + flow.name" title="删除流程" @click="$emit('remove', index)">
          <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
            <path d="M2 4h12M6 4V2h4v2M3.5 4l.7 9a1 1 0 0 0 1 1h5.6a1 1 0 0 0 1-1l.7-9M6.5 7v4M9.5 7v4" />
          </svg>
        </button>
      </div>
    </div>
    <button class="add" aria-label="新建流程" :disabled="flows.length >= limit"
            :title="flows.length >= limit ? '最多同时打开 ' + limit + ' 个流程' : '新建流程'"
            @click="$emit('create')">
      <svg width="16" height="16" aria-hidden="true"><path d="M8 2v12M2 8h12" /></svg>
    </button>
  </div>
</template>

<style scoped>
button, .row {
  display: flex;
  align-items: center;
  border-radius: 5px;
}

button {
  height: 34px;
  gap: 8px;
  padding: 0 10px;
  border: none;
  background: transparent;
  color: inherit;
  font-family: inherit;
  font-size: 13px;
  cursor: pointer;
}

svg {
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.pill {
  padding: 0 12px;
  border: 1px solid var(--control-border);
  border-radius: 999px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light);
  font-weight: 600;
}

.pill svg:first-child, .add svg { color: var(--accent); }
.arrow { color: var(--icon-secondary); }
.pill:has(+ :popover-open) .arrow { transform: rotate(180deg); }

#flow-list {
  inset: auto auto 58px 16px;
  margin: 0;
  width: 184px;
  padding: 5px;
  border: 1px solid var(--card-border);
  border-radius: 10px;
  background: #FCFCFC;
  color: var(--text-primary);
  box-shadow: 0 4px 16px var(--shadow-medium), 0 1px 4px var(--shadow-light);
}

.items {
  max-height: calc(5 * 34px);
  overflow-y: auto;
  scrollbar-width: thin;
}

.choice { flex: 1; }
.delete { margin-right: 4px; height: 26px; padding: 0 5px; color: var(--icon-secondary); }
.add { width: 100%; justify-content: center; margin-top: 5px; border-top: 1px solid var(--divider); }
.add:disabled, .add:disabled svg { color: var(--icon-disabled); cursor: default; }
button:enabled:hover { background: var(--control-hover); }
button:enabled:active { background: var(--control-pressed); }
.active, .active .choice:hover { background: var(--accent-background); color: var(--accent-pressed); }
.delete:hover { background: var(--danger-background); color: var(--danger); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }
</style>
