<script setup>
import { computed, useId } from 'vue'
import { ParameterInput, SecondsInput } from './index.js'
import { routeContext, stepLabels } from '../nodes/tree.js'

const props = defineProps({ node: Object, flow: Object })
const id = useId()
const context = computed(() => routeContext(props.flow.nodes, props.node))
const labels = computed(() => stepLabels(props.flow.nodes))
const retryable = ['获取文本', '获取网址', '获取标题', '页面加载', '元素出现', '元素消失']
function change(event) {
  const node = props.node
  const failure = event.target.value
  if (node.branches?.some(lane => lane.nodes.length || lane.next) &&
      !window.confirm('更改失败处理将删除成功和失败分支内的步骤及去向，无法撤销。确定更改？')) {
    event.target.value = node.failure
    return
  }
  node.failure = failure
  delete node.branches
  delete node.retries
  delete node.retryDelay
  if (failure === '异常分支') node.branches = ['成功', '失败'].map(label => ({ label, nodes: [] }))
  if (failure === '重试操作') Object.assign(node, { retries: '1', retryDelay: '1' })
}
</script>

<template>
  <div v-if="!node.type" class="param-field">
    <label :for="id">失败处理</label>
    <select :id="id" :value="node.failure || '停止执行'" @change="change">
      <option>停止执行</option>
      <option>继续执行</option>
      <option v-if="retryable.includes(node.name)">重试操作</option>
      <option v-if="context && context.depth < 8">异常分支</option>
    </select>
  </div>
  <div v-if="node.failure === '重试操作'" class="param-pair">
    <ParameterInput v-model="node.retries" label="重试次数" inputmode="numeric" required example="1 至 5 的整数" />
    <SecondsInput v-model="node.retryDelay" label="重试间隔" />
  </div>
  <div v-if="node.branches && context" class="param-pair">
    <div v-for="(lane, index) in node.branches" :key="lane.label" class="param-field">
      <label :for="id + '-' + index">{{ lane.label }}分支去向</label>
      <select :id="id + '-' + index" :value="lane.next || 0" @change="lane.next = Number($event.target.value)">
        <option value="0">继续执行</option>
        <option value="-1">结束流程</option>
        <option v-if="lane.next > 0 && !context.targets.some(step => step.id === lane.next)" :value="lane.next" disabled>目标已失效</option>
        <optgroup v-if="context.targets.length" label="汇入指定步骤">
          <option v-for="step in context.targets" :key="step.id" :value="step.id">{{ labels.get(step.id) }}</option>
        </optgroup>
      </select>
    </div>
  </div>
</template>

<style scoped>
select { cursor: pointer; text-overflow: ellipsis; }
</style>
