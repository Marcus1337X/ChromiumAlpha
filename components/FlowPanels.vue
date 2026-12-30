<script setup>
import { computed, ref, useId } from 'vue'
import FlowIcon from './FlowIcon.vue'

const settingsId = useId()
const expanded = ref(false)
const toggleLabel = computed(() => expanded.value ? '收起参数设置' : '展开参数设置')
</script>

<template>
  <div class="panels" :class="{ expanded }">
    <section>
      <h2>
        <FlowIcon />
        流程编排
      </h2>
      <button
        type="button"
        :aria-controls="settingsId"
        :aria-expanded="expanded"
        :aria-label="toggleLabel"
        :title="toggleLabel"
        @click="expanded = !expanded"
      >
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path d="M12.5 5 7.5 10l5 5" />
        </svg>
      </button>
    </section>
    <aside v-show="expanded" :id="settingsId">
      <h2>
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <path d="M2 6h8m5 0h3M2 14h3m5 0h8" />
          <circle cx="12.5" cy="6" r="2.5" />
          <circle cx="7.5" cy="14" r="2.5" />
        </svg>
        参数设置
      </h2>
    </aside>
  </div>
</template>

<style scoped>
.panels {
  display: grid;
  grid-template-columns: 1fr;
  height: 100%;
}

.panels.expanded { grid-template-columns: 3fr 2fr; }

section {
  position: relative;
  background: var(--canvas-background);
}

button {
  position: absolute;
  top: 50%;
  right: 0;
  translate: 0 -50%;
  display: grid;
  place-items: center;
  width: 28px;
  height: 48px;
  padding: 0;
  border: 1px solid var(--control-border);
  border-right: none;
  border-radius: 8px 0 0 8px;
  background: var(--content-background);
  cursor: pointer;
}

button:hover { background: var(--control-hover); }
button:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -3px; }
.expanded button svg { rotate: 180deg; }

aside {
  border-left: 1px solid var(--divider);
  background: var(--content-background);
}

h2 {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin: 0;
  padding: 12px 16px;
  border-bottom: 1px solid var(--control-border);
  font-size: 14px;
  font-weight: 600;
  line-height: 20px;
}

svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: var(--icon-primary);
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
</style>
