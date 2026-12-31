<script setup>
import { computed, ref } from 'vue'
import { api, busy, control, screenshot, start, status } from './execution.js'

const props = defineProps({ flow: Object })
const schedule = ref('')
const mine = computed(() => props.flow.id === status.value.Flow)
const state = computed(() => mine.value ? status.value.State : 'idle')
const running = computed(() => state.value === 'running')
const label = computed(() => running.value ? '暂停' : state.value === 'paused' ? '继续运行' : '运行')

function toggle() {
  if (busy.value) return control(props.flow.id, running.value ? 'pause' : 'resume')
  start(props.flow)
}
</script>

<template>
  <div class="controls" role="group" aria-label="流程控制">
    <slot />
    <button
      type="button"
      :class="{ pause: running }"
      :title="label"
      :aria-label="label"
      :disabled="busy && !running && state !== 'paused'"
      @click="toggle"
    >
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <g v-if="running">
          <rect x="3" y="2" width="3.5" height="12" rx="1" />
          <rect x="9.5" y="2" width="3.5" height="12" rx="1" />
        </g>
        <path v-else d="M4 3a1 1 0 0 1 1.5-.87l8 5a1 1 0 0 1 0 1.74l-8 5A1 1 0 0 1 4 13Z" />
      </svg>
    </button>
    <button type="button" class="stop" title="终止" aria-label="终止"
            :disabled="!mine || !busy" @click="control(flow.id, 'stop')">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <rect x="2.5" y="2.5" width="11" height="11" rx="1.5" />
      </svg>
    </button>
    <button v-if="api" class="mode" :popovertarget="'run-' + flow.id" title="运行设置与日志">
      {{ (mine && busy ? status.Headless : flow.headless) ? '无头' : '有头' }}
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="m4 10 4-4 4 4" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>
    </button>
    <button v-if="mine" class="message" :class="{ failed: state === 'failed' }"
            :popovertarget="'run-' + flow.id" :title="status.Logs.at(-1)">
      {{ status.Logs.at(-1)?.slice(10) }}
    </button>
    <div v-if="api" :id="'run-' + flow.id" class="settings" popover>
      <strong>运行设置</strong>
      <label>浏览器模式
        <select v-model="flow.headless" :disabled="busy">
          <option :value="false">有头 · 显示窗口</option>
          <option :value="true">无头 · 后台运行</option>
        </select>
      </label>
      <label>定时启动<input type="datetime-local" v-model="schedule" :disabled="busy"></label>
      <button :disabled="busy || !schedule" @click="start(flow, schedule)">安排任务</button>
      <template v-if="mine">
        <strong>运行日志</strong>
        <div class="logs"><p v-for="(log, index) in status.Logs.slice().reverse()" :key="index">{{ log }}</p></div>
        <img v-if="screenshot" :src="screenshot" alt="最近一次页面截图">
        <div class="actions" v-if="['paused','uncertain','disconnected'].includes(state)">
          <button v-if="status.Headless || state === 'disconnected'" @click="control(flow.id, 'inspect')">有头接管</button>
          <button v-else-if="status.LastURL" :title="status.LastURL" @click="control(flow.id, 'restore')">重开原网址</button>
          <template v-if="state === 'uncertain'">
            <button @click="control(flow.id, 'retry')">重试本步</button>
            <button v-if="status.CanSkip" @click="control(flow.id, 'skip')">跳过本步</button>
          </template>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.controls {
  position: absolute;
  left: 16px;
  bottom: 16px;
  z-index: 1;
  display: flex;
  gap: 8px;
}

button {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border: 1px solid var(--control-border);
  border-radius: 8px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light);
  color: var(--success);
  cursor: pointer;
  transition: background-color 100ms;
}

.pause { color: var(--warning); }
.mode, .message, .settings button {
  display: flex;
  justify-content: center;
  width: auto;
  padding: 0 10px;
  gap: 4px;
  color: var(--text-primary);
}
.message {
  display: block;
  max-width: 250px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.failed { color: var(--danger); }
.settings {
  inset: auto auto 58px 16px;
  margin: 0;
  width: 322px;
  max-height: calc(100dvh - 160px);
  padding: 16px;
  font-size: 13px;
  color: var(--text-primary);
  border: 1px solid var(--card-border);
  border-radius: 10px;
  box-shadow: 0 4px 16px var(--shadow-medium);
  background: #FCFCFC;
}
.settings:popover-open { display: grid; gap: 12px; }
.settings label, .actions { display: flex; align-items: center; justify-content: space-between; }
.settings input, .settings select {
  box-sizing: border-box;
  width: 226px;
  padding: 6px;
  border: 1px solid var(--control-border);
  border-radius: 5px;
}
.logs { overflow: auto; max-height: 104px; color: var(--text-secondary); }
.logs p { margin: 0 0 4px; overflow-wrap: anywhere; }
.settings img { width: 100%; max-height: 145px; object-fit: contain; }
.stop { color: var(--danger); }
button:disabled {
  background: var(--disabled-background);
  color: var(--icon-disabled);
  cursor: default;
}
button:enabled:hover { background: var(--control-hover); }
button:enabled:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }

svg {
  width: 16px;
  height: 16px;
  fill: currentColor;
}
</style>
