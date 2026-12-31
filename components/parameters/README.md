# 节点参数设置

这里集中维护 ChromiumAlpha 右侧「参数设置」面板的文案、布局和 Vue 组件。新增操作时先读[文案规范](COPY.md)，再按[布局规范](LAYOUT.md)选控件。

## 入口

- 统一从 [index.js](index.js) 按需导入。每个节点表单只使用一个 [ParameterForm](ParameterForm.vue)，由它加载公共样式并固定字段顺序。
- [NodeParameters.vue](NodeParameters.vue) 接收当前节点。标题由外层 [FlowPanels.vue](../FlowPanels.vue) 提供，切换节点时重建参数内容，清除旧节点的临时提示。
- [ParameterExamples.vue](ParameterExamples.vue) 只作开发参考。预览和正式版都不在节点面板中加载示例。
- [parameters.css](parameters.css) 集中管理通用尺寸、间距和输入状态。颜色沿用 [COLORS.md](../../COLORS.md) 和 [App.vue](../../App.vue) 中的变量。

## 排列规则

| 位置 | 内容 |
| --- | --- |
| `#inputs` | 单行、多行、数字输入框。两个关联短数值可用 `param-pair` 并排 |
| `#choices` | 单选、多选、分段选择器、开关。若某个选择决定输入框是否显示，将该输入框紧跟在控制项后 |

只提供需要的插槽。两个插槽都省略时显示「无需设置」。`label` 是面板的无障碍名称，不额外渲染标题。不要用 CSS 改变字段顺序，也不要为每个操作复制边框、间距或窄栏样式。

## 组件选择

| 需求 | 组件 | 数据及属性 |
| --- | --- | --- |
| 短文本、网址、数值 | [ParameterInput](ParameterInput.vue) | 网址使用普通文本框和 `inputmode="url"`，原样保存和显示，仅执行时处理协议及首尾空格。数值框可传 `min`、`max`、`step` 和 `unit` |
| 正文、备注 | ParameterInput | `type="textarea"`，默认三行 |
| 时间 | SecondsInput | `v-model` 绑定秒数字符串，最多 3 位小数。固定时间显示单个字段，区间时间按最低、最高排列 |
| 网页元素 | ElementTarget | `:node="node"`。使用节点对应的操作意图，仅成功拾取后替换 `node.element`。拖拽终点通过 `destination` 属性单独写入 `node.destination`，两个目标共用拾取环境。测试定位只查询和高亮 |
| 网页按键 | [KeyPicker](KeyPicker.vue) | 绑定 `node.keys`，按点选顺序保存物理键码数组。默认单键，组合键使用 `multiple`。再次点击已选键取消选择 |
| 2 至 3 个短互斥项 | [ParameterChoices](ParameterChoices.vue) | `inline`，绑定单个值 |
| 长单选列表 | ParameterChoices | 省略 `inline`，绑定单个值 |
| 独立多选列表 | ParameterChoices | `multiple`，绑定数组，空选用 `[]` |
| 一项开关 | [ParameterSwitch](ParameterSwitch.vue) | 布尔值，`label` 和可选的 `hint` |

各组件都支持禁用。选项使用 `{ value, label, hint?, disabled? }`，以稳定的 `value` 保存选择，避免文案改动影响旧流程。输入组件接收 `required`、`hint`、`error`，选项组件接收 `error`。业务校验由具体操作提供，组件只负责展示。数值清空时会得到空字符串，需与数值 0 区分。

## 新增操作

1. 「节点名称」始终可编辑，默认使用操作名，清空后失焦恢复默认名。没有其他参数时，在名称框下方居中显示「无需设置」。
2. 在本目录为有参数的操作编写表单，按[输入在上、选择在下](LAYOUT.md#输入在上选择在下)排列。实际参数绑定节点数据，沿用工作区的自动保存。不要把错误、展开状态、示例值写入流程。
3. 在 NodeParameters 按操作接入表单。例如「打开网页」在名称下方显示「网页地址」，不显示空状态。
4. 验证默认状态、修改与回读、清空、非法值、键盘操作和窄面板换行。涉及执行语义时同步核对 Go 端。

以下仅示意结构，字段和范围以真实操作为准。

```vue
<script setup>
import { ParameterForm, ParameterInput, ParameterSwitch } from './index.js'

defineProps({ node: Object })
</script>

<template>
  <ParameterForm label="页面加载参数">
    <template #inputs>
      <ParameterInput v-model="node.url" inputmode="url" spellcheck="false" label="网页地址" example="example.com" />
    </template>
    <template #choices>
      <ParameterSwitch v-model="node.waitForLoad" label="等待页面加载完成" />
    </template>
  </ParameterForm>
</template>
```
