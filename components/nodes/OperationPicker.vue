<script setup>
import NodeIcon from './NodeIcon.vue'
import { categories, conditions } from './operations.js'
import { useCategoryHover } from './useCategoryHover.js'

defineProps({ branch: String })
defineEmits(['choose'])
const { current, actions, activate, hover, cancel, leave } = useCategoryHover()
</script>

<template>
  <div class="overlay">
    <div v-if="branch" class="picker conditions action-list" role="dialog" aria-label="选择预设条件">
      <button v-for="condition in conditions" :key="condition.name" type="button"
              @click="$emit('choose', condition)">
        <NodeIcon :icon="condition.icon" />
        {{ condition.name }}
      </button>
    </div>
    <div v-else class="picker" role="dialog" aria-label="选择操作">
      <div class="categories" role="group" aria-label="操作分类">
        <button v-for="category in categories" :key="category.name" type="button"
                :aria-expanded="current === category"
                @mouseenter="hover(category, $event)" @mousemove="hover(category, $event)"
                @mouseleave="leave" @focus="activate(category)" @click="activate(category)">
          <NodeIcon :icon="category.icon" />
          {{ category.name }}
          <svg class="arrow" viewBox="0 0 16 16" aria-hidden="true">
            <path d="m6 4 4 4-4 4" />
          </svg>
        </button>
      </div>
      <div ref="actions" class="actions" role="group" :aria-label="current?.name"
           @mouseenter="cancel" @mouseleave="leave" @focusin="cancel">
        <Transition name="fade">
          <div v-if="current" :key="current.name" class="action-list">
            <button v-for="action in current.actions" :key="action.name" type="button"
                    @click="$emit('choose', action)">
              <NodeIcon :icon="action.icon" />
              {{ action.name }}
            </button>
          </div>
        </Transition>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  z-index: 2;
  pointer-events: none;
}

.picker {
  pointer-events: auto;
  display: grid;
  box-sizing: border-box;
  width: 320px;
  grid-template-columns: 1fr 1fr;
  grid-template-rows: 128px;
  overflow: hidden;
  background: var(--content-background);
  border: 1px solid var(--card-border);
  border-radius: 12px;
  box-shadow: 0 3px 6px var(--shadow-light), 0 10px 30px var(--shadow-medium);
}

.categories, .action-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px;
}

.categories { background: var(--panel-background); }
.conditions { width: 168px; }
.actions { display: grid; border-left: 1px solid var(--divider); }
.action-list { grid-area: 1 / 1; }
.fade-enter-active, .fade-leave-active { transition: opacity 120ms; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.fade-leave-active { pointer-events: none; }

button {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

button[aria-expanded="true"] {
  color: var(--accent);
  background: var(--accent-background);
}

.arrow {
  margin-left: auto;
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.action-list button {
  padding-left: 16px;
  font-size: 13px;
  font-weight: 400;
}

.action-list button svg {
  width: 16px;
  height: 16px;
  color: var(--icon-secondary);
}

.action-list button:hover { background: var(--control-hover); }
.action-list button:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }
</style>
