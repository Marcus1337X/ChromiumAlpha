<script setup>
import { computed, ref } from 'vue'
import ParameterInput from './ParameterInput.vue'
import ParameterChoices from './ParameterChoices.vue'
import ParameterSwitch from './ParameterSwitch.vue'

const url = ref('')
const checked = ref({})
const urlError = computed(() => {
  if (!checked.value.url || !url.value) return ''
  return /^https?:\/\//i.test(url.value) && URL.canParse(url.value)
    ? '' : '请输入完整网址，例如 https://example.com'
})
const target = ref('current')
const timeout = ref(30)
const retries = ref(0)
const wait = ref(true)
const records = ref(['title'])
const note = ref('')
const targets = [
  { label: '当前标签页', value: 'current' },
  { label: '新标签页', value: 'tab' },
  { label: '新窗口', value: 'window' },
]
const fields = [
  { label: '网页标题', value: 'title' },
  { label: '页面网址', value: 'url' },
  { label: '加载耗时', value: 'duration' },
]
</script>

<template>
  <section class="param-group" aria-label="参数控件示例">
    <div class="example-heading">
      <h3>控件示例</h3>
      <span class="param-hint">仅供预览，不保存到流程</span>
    </div>
    <ParameterInput v-model="url" label="网页地址" type="url" placeholder="https://example.com" @blur="checked.url = true"
                    :error="urlError" />
    <ParameterChoices v-model="target" label="打开位置" :options="targets" inline />
    <div class="param-pair">
      <ParameterInput v-model="timeout" label="超时时间" type="number" unit="秒" min="1" max="300" required
                      @blur="checked.timeout = true"
                      :error="checked.timeout && (!Number.isInteger(timeout) || timeout < 1 || timeout > 300) ? '请输入 1 至 300 的整数' : ''" />
      <ParameterInput v-model="retries" label="重试次数" type="number" min="0" max="5"
                      hint="0 表示不重试" @blur="checked.retries = true"
                      :error="checked.retries && retries !== '' && (!Number.isInteger(retries) || retries < 0 || retries > 5) ? '请输入 0 至 5 的整数' : ''" />
    </div>
    <ParameterSwitch v-model="wait" label="等待页面加载完成" hint="关闭后，发出请求即执行下一步" />
    <ParameterChoices v-model="records" label="记录内容（可多选）" :options="fields" multiple />
    <ParameterInput v-model="note" label="备注" type="textarea" placeholder="例如，打开订单列表后核对日期" />
  </section>
</template>

<style scoped>
.example-heading { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
</style>
