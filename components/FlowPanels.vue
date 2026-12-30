<template>
  <div class="panels">
    <section>
      <h2>流程编排</h2>
    </section>
    <aside>
      <h2>参数设置</h2>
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
  margin: 0;
  padding: 12px 16px;
  border-bottom: 1px solid var(--divider);
  font-size: 14px;
  font-weight: 600;
  text-align: center;
  line-height: 20px;
}
</style>
