<script setup>
import { computed, ref } from 'vue'
import { rows, navigation, numpad, keyName, symbols, toggleKey } from './keyboard.js'
import NodeIcon from '../nodes/NodeIcon.vue'

const props = defineProps({ multiple: Boolean })
const selected = defineModel({ type: Array, default: () => [] })
const dialog = ref(null)
const draft = ref([])
const incomplete = computed(() => props.multiple && draft.value.length === 1)

function open() {
  draft.value = [...selected.value]
  dialog.value.showModal()
}
function apply() {
  selected.value = draft.value
  dialog.value.close()
}
</script>

<template>
  <div class="param-field">
    <strong>已选按键</strong>
    <button type="button" class="summary" title="选择按键" aria-label="选择按键" aria-haspopup="dialog" @click="open">
      <span class="caps">
        <kbd v-for="code in selected" :key="code">{{ keyName(code, true) }}</kbd>
      </span>
      <span class="choose"><NodeIcon icon="keyboard" /></span>
    </button>
    <dialog ref="dialog" :aria-label="multiple ? '选择组合键' : '选择单键'" @click.self="dialog.close()">
      <div class="sheet">
        <header>
          <strong>{{ multiple ? '选择组合键' : '选择单键' }}</strong>
          <div class="caps" aria-live="polite">
            <kbd v-for="code in draft" :key="code">{{ keyName(code, true) }}</kbd>
          </div>
          <button type="button" class="clear" title="清空按键" aria-label="清空按键" :disabled="!draft.length" @click="draft = []"><NodeIcon icon="erase" /></button>
        </header>
        <div class="board">
          <div v-for="(group, i) in [...rows, navigation, numpad]" :key="i"
               :class="i < 6 ? 'row' : i === 6 ? 'navigation' : 'number-pad'">
            <button v-for="code in group" :key="code" type="button" :data-code="code"
                    :aria-label="keyName(code, true)" :aria-pressed="draft.includes(code)"
                    @click="draft = toggleKey(draft, code, multiple)">
              <svg v-if="symbols[code]" viewBox="0 0 20 20" aria-hidden="true">
                <path :d="symbols[code]" />
              </svg>
              <template v-else>{{ keyName(code) }}</template>
            </button>
          </div>
        </div>
        <footer>
          <span v-if="incomplete" class="param-hint">请再选择一个按键</span>
          <button type="button" @click="dialog.close()">取消</button>
          <button type="button" class="primary" :disabled="incomplete" @click="apply">完成</button>
        </footer>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
button {
  background: var(--content-background);
  color: var(--text-primary);
  border: 1px solid var(--control-border);
  border-radius: 6px;
  font: inherit;
  cursor: pointer;
  user-select: none;
}
button:enabled:hover { background: var(--control-hover); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: 1px; }
button:disabled { opacity: .45; cursor: default; }
.summary, .choose, header, footer, .caps { display: flex; align-items: center; gap: 8px; }
.summary { justify-content: space-between; padding: 6px 10px; min-height: 40px; }
.choose { color: var(--accent); white-space: nowrap; gap: 6px; }
.caps { flex-wrap: wrap; gap: 4px; min-width: 0; }
kbd {
  display: inline-flex;
  align-items: center;
  font: inherit;
  font-size: 12px;
  line-height: 22px;
  padding: 0 7px;
  background: var(--panel-background);
  border: 1px solid var(--control-border);
  border-radius: 5px;
  white-space: nowrap;
}
kbd + kbd { margin-left: 14px; position: relative; }
kbd + kbd::before { content: '+'; position: absolute; left: -14px; color: var(--text-secondary); }
dialog {
  border: 1px solid var(--card-border);
  border-radius: 12px;
  background: var(--content-background);
  color: var(--text-primary);
  box-shadow: 0 12px 40px var(--shadow-medium);
  width: min(950px, 96vw);
  max-width: 96vw;
  max-height: 94vh;
  padding: 0;
  font: inherit;
  user-select: none;
}
dialog::backdrop { background: #0000004D; }
.sheet { padding: clamp(12px, 2vw, 22px); }
header { min-height: 32px; margin-bottom: 16px; gap: 16px; }
header strong { flex: none; font-size: var(--ui-heading); }
header .caps { max-height: 80px; overflow: auto; }
.clear { display: grid; place-items: center; margin-left: auto; flex: none; border: none; color: var(--accent); padding: 5px 10px; }
.board {
  --gap: clamp(3px, .48vw, 6px);
  display: grid;
  grid-template-columns: minmax(0, 15fr) minmax(0, 3.4fr) minmax(0, 4fr);
  grid-template-rows: repeat(6, clamp(28px, 3.95vw, 41px));
  gap: var(--gap) calc(2.3 * var(--gap));
  padding: 10px;
  border-radius: 9px;
  background: var(--panel-background);
}
.row { grid-column: 1; display: flex; gap: var(--gap); }
.navigation, .number-pad { display: grid; gap: var(--gap); grid-template-rows: subgrid; }
.navigation { grid-area: 1 / 2 / 7 / 3; grid-template-columns: repeat(3,minmax(0,1fr)); }
.number-pad { grid-area: 2 / 3 / 7 / 4; grid-template-columns: repeat(4,minmax(0,1fr)); }
.board button {
  flex: 1;
  min-width: 0;
  padding: 0;
  display: grid;
  place-items: center;
  font-size: clamp(10px, 1.32vw, var(--ui-body));
  line-height: 1;
  white-space: nowrap;
  box-shadow: 0 1px 1px var(--shadow-light);
  transition: background 100ms, border-color 100ms, color 100ms;
}
.board button:hover { border-color: var(--accent); background: var(--accent-background); }
button.primary, .board button[aria-pressed=true] {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--text-inverse);
}
button.primary:enabled:hover, .board button[aria-pressed=true]:hover { background: var(--accent-hover); }
.board svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
.row:first-child :is(:nth-child(2), :nth-child(6), :nth-child(10)) { margin-left: calc(3 * var(--gap)); }
.row [data-code=Backspace] { flex: 2; }
.row :is([data-code=Tab],[data-code=Backslash]) { flex: 1.5; }
.row [data-code=CapsLock] { flex: 1.75; }
.row :is([data-code=Enter],[data-code=ShiftLeft]) { flex: 2.25; }
.row [data-code=ShiftRight] { flex: 2.75; }
.row [data-code=Space] { flex: 5; }
[data-code=ArrowUp] { grid-area: 5 / 2; }
[data-code=ArrowLeft] { grid-area: 6 / 1; }
[data-code=ArrowDown] { grid-area: 6 / 2; }
[data-code=ArrowRight] { grid-area: 6 / 3; }
[data-code=NumpadAdd], [data-code=NumpadEnter] { grid-row: span 2; }
[data-code=Numpad0] { grid-column: span 2; }
footer { margin-top: 18px; justify-content: flex-end; }
footer span { margin-right: auto; }
footer button { min-width: 80px; height: 34px; }
</style>
