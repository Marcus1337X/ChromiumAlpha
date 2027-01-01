<script setup>
defineEmits(['create'])
</script>

<template>
  <div class="empty-flow">
    <button type="button" aria-describedby="flow-hint" @click="$emit('create')">
      <svg width="16" height="16" viewBox="0 0 32 32" aria-hidden="true">
        <path d="M16 5v22M5 16h22" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
      创建流程
    </button>
    <p id="flow-hint">暂无流程，请先创建</p>
  </div>
</template>

<style scoped>
.empty-flow {
  display: grid;
  grid-template-rows: 40px 0;
  width: max-content;
  position: absolute;
  top: 50%;
  left: 50%;
  translate: -50% -50%;
}

button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: none;
  border-radius: 999px;
  background: var(--accent);
  color: var(--text-inverse);
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  line-height: 16px;
  box-shadow: 0 2px 6px var(--shadow-medium);
  cursor: pointer;
  transition: background-color 120ms, box-shadow 120ms;
}

button:hover { background: var(--accent-hover); }
button:active {
  background: var(--accent-pressed);
  box-shadow: 0 1px 3px var(--shadow-medium);
}
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 3px; }

p {
  align-self: start;
  margin: 16px 0 0;
  white-space: nowrap;
  color: var(--text-secondary);
  font-size: var(--ui-heading);
  line-height: 20px;
}
</style>
