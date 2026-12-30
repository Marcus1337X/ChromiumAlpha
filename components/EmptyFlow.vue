<template>
  <div class="empty-flow">
    <button type="button" aria-describedby="flow-hint">
      <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
        <path d="M16 5v22M5 16h22" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
      创建流程
    </button>
    <p id="flow-hint">暂无流程，请先创建</p>
  </div>
</template>

<style scoped>
.empty-flow {
  position: absolute;
  top: 50%;
  left: 50%;
  translate: -50% -50%;
}

button {
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 8px;
  width: 184px;
  height: 96px;
  border: none;
  border-radius: 999px;
  background: var(--accent);
  color: var(--text-inverse);
  font-family: inherit;
  font-size: 15px;
  font-weight: 600;
  line-height: 22px;
  box-shadow: 0 2px 4px var(--shadow-medium), 0 6px 16px var(--shadow-medium);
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
  position: absolute;
  left: 50%;
  translate: -50% 0;
  margin: 16px 0 0;
  white-space: nowrap;
  color: var(--text-secondary);
  font-size: 14px;
  line-height: 20px;
}
</style>
