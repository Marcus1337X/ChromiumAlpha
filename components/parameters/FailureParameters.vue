<script setup>
import { computed, useId } from 'vue'
import { ParameterInput, SecondsInput } from './index.js'
import { walk } from '../nodes/tree.js'

const props = defineProps({ node: Object, flow: Object })
const id = useId()
const canBranch = computed(() => [...walk(props.flow.nodes)].find(item => item.node === props.node)?.depth < 8)
const retryable = ['获取文本', '获取网址', '获取标题', '页面加载', '元素出现', '元素消失']
function change(event) {
  const node = props.node
  const failure = event.target.value
  if (node.branches?.some(lane => lane.nodes.length) &&
      !window.confirm('更改失败处理将删除异常处理中的全部步骤，无法撤销。确定更改？')) {
    event.target.value = node.failure
    return
  }
  node.failure = failure
  delete node.branches
  delete node.retries
  delete node.retryDelay
  if (failure === '异常处理') node.branches = [{ label: failure, nodes: [] }]
  if (failure === '重试操作') Object.assign(node, { retries: '1', retryDelay: '1' })
}
</script>

<template>
  <div class="param-field">
    <label :for="id">失败处理</label>
    <select :id="id" :value="node.failure || '停止执行'" @change="change">
      <option>停止执行</option>
      <option v-if="!node.type && node.name !== '暂停环境'">继续执行</option>
      <option v-if="retryable.includes(node.name)">重试操作</option>
      <option v-if="canBranch">异常处理</option>
    </select>
  </div>
  <div v-if="node.failure === '重试操作'" class="param-pair">
    <ParameterInput v-model="node.retries" label="重试次数" inputmode="numeric" required example="1 至 5 的整数" />
    <SecondsInput v-model="node.retryDelay" label="重试间隔" />
  </div>
</template>

<style scoped>
select { cursor: pointer; text-overflow: ellipsis; }
</style>
