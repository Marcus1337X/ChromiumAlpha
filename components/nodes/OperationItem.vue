<script>
const help = {
  打开网页: ['在浏览器中访问指定网址。', '打开网站首页。'],
  点击元素: ['单击页面中的指定元素。', '点击“登录”按钮。'],
  输入文本: ['在指定输入框中填写文本。', '在搜索框中输入商品名称。'],
  定时等待: ['暂停指定时长后继续执行。', '等待 3 秒后刷新页面。'],
  等待加载: ['待页面加载完成后继续执行。', '待首页加载完成后搜索。'],
  等待元素: ['待指定元素出现后继续执行。', '待提交按钮出现后点击。'],
  条件判断: ['根据判断结果选择执行分支。', '若登录框存在，则输入账号。'],
  结束流程: ['终止当前流程，跳过后续操作。', '若登录失败，则结束流程。'],
}
</script>

<script setup>
import { onBeforeUnmount, ref, useId } from 'vue'
import NodeIcon from './NodeIcon.vue'

const props = defineProps({ action: Object })
defineEmits(['choose'])

const [description, example] = help[props.action.name]
const id = useId()
const visible = ref(false)
let timer

function enter() {
  clearTimeout(timer)
  if (!visible.value) timer = setTimeout(() => { visible.value = true }, 2000)
}

function leave() {
  clearTimeout(timer)
  if (visible.value) timer = setTimeout(() => { visible.value = false }, 200)
}

onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="item" @mouseenter="enter" @mouseleave="leave">
    <button type="button" :aria-describedby="visible ? id : undefined" @click="$emit('choose')">
      <NodeIcon :icon="action.icon" />
      {{ action.name }}
    </button>
    <Transition name="surface">
      <div v-if="visible" :id="id" role="tooltip">
        <strong>
          <NodeIcon :icon="action.icon" :tone="action.tone" />
          {{ action.name }}
        </strong>
        <p>{{ description }}</p>
        <span>示例：{{ example }}</span>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.item { position: relative; }

button, strong {
  display: flex;
  align-items: center;
  gap: 8px;
}

button {
  width: 100%;
  height: 36px;
  padding: 0 10px 0 16px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-primary);
  font-family: inherit;
  font-size: 13px;
  cursor: pointer;
}

button svg { width: 16px; height: 16px; color: var(--icon-secondary); }
.item:hover button { background: var(--control-hover); }
.item button:active { background: var(--control-pressed); }
button:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }

[role="tooltip"] {
  position: absolute;
  inset: 0 auto auto calc(100% + 17px);
  box-sizing: border-box;
  width: 220px;
  padding: 12px 14px;
  border: 1px solid var(--card-border);
  border-radius: 8px;
  background: var(--content-background);
  box-shadow: 0 2px 4px var(--shadow-light), 0 6px 18px var(--shadow-medium);
  font-size: 13px;
  line-height: 20px;
}

strong { font-size: 14px; }
strong svg { width: 16px; height: 16px; padding: 4px; }
p { margin: 8px 0 4px; }
span { color: var(--text-secondary); font-size: 12px; }

@media (max-width: 792px) {
  .item { position: static; }
  [role="tooltip"] { inset: calc(100% + 9px) 0 auto auto; }
}
</style>
