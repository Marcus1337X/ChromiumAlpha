<template>
  <div class="panels">
    <section>
      <h2>
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <rect x="7" y="2" width="6" height="5" rx="1" />
          <path d="M10 7v3M4.5 13v-3h11v3" />
          <rect x="2" y="13" width="5" height="5" rx="1" />
          <rect x="13" y="13" width="5" height="5" rx="1" />
        </svg>
        流程编排
      </h2>
    </section>
    <aside>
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
  grid-template-columns: 3fr 2fr;
  height: 100%;
}

section {
  background: var(--canvas-background);
}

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
  border-bottom: 1px solid var(--divider);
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
