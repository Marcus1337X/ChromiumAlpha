# 节点参数设置

这里集中维护 ChromiumAlpha 右侧「参数设置」面板的文案、布局和 Vue 组件。新增操作时先读[文案规范](COPY.md)，再按[布局规范](LAYOUT.md)选控件。

## 入口

- [NodeParameters.vue](NodeParameters.vue) 接收当前节点。标题由外层 [FlowPanels.vue](../FlowPanels.vue) 提供，切换节点时重建参数内容，清除旧节点的临时提示。
- [ParameterExamples.vue](ParameterExamples.vue) 仅在开发预览展示。点击节点即可试用，数据保存在组件内，切换节点或关闭面板后丢弃，不写入流程。
- [parameters.css](parameters.css) 集中管理通用尺寸、间距和输入状态。颜色沿用 [COLORS.md](../../COLORS.md) 和 [App.vue](../../App.vue) 中的变量。

## 组件选择

| 需求 | 组件 | 数据及属性 |
| --- | --- | --- |
| 短文本、网址、数值 | [ParameterInput](ParameterInput.vue) | `v-model`，`label`，`type="text/url/number"` 三选一。数值框可传 `min`、`max`、`step` 和 `unit` |
| 正文、备注 | ParameterInput | `type="textarea"`，默认三行 |
| 2 至 3 个短互斥项 | [ParameterChoices](ParameterChoices.vue) | `inline`，绑定单个值 |
| 长单选列表 | ParameterChoices | 省略 `inline`，绑定单个值 |
| 独立多选列表 | ParameterChoices | `multiple`，绑定数组，空选用 `[]` |
| 一项开关 | [ParameterSwitch](ParameterSwitch.vue) | 布尔值，`label` 和可选的 `hint` |

各组件都支持禁用。选项使用 `{ value, label, hint?, disabled? }`，以稳定的 `value` 保存选择，避免文案改动影响旧流程。输入组件接收 `required`、`hint`、`error`，选项组件接收 `error`。业务校验由具体操作提供，组件只负责展示。数值清空时会得到空字符串，需与数值 0 区分。

## 新增操作

1. 确认执行器接受的参数、默认值、单位和校验条件。无可调参数时只显示操作说明，不添加占位字段。
2. 在本目录为有参数的操作编写表单，复用下方结构。实际参数绑定节点数据，沿用工作区的自动保存。不要把错误、展开状态、示例值写入流程。
3. 在 NodeParameters 按操作接入表单。已有的四个环境节点无可调参数。新增真实表单时，不在同一节点下混排控件示例。
4. 验证默认状态、修改与回读、清空、非法值、键盘操作和窄面板换行。涉及执行语义时同步核对 Go 端。

以下仅示意结构，字段和范围以真实操作为准。

```vue
<section class="param-group" aria-label="页面加载">
  <h3>页面加载</h3>
  <ParameterSwitch v-model="node.waitForLoad" label="等待页面加载完成" />
  <ParameterInput v-model="node.timeout" type="number" label="超时时间"
                  unit="秒" :error="timeoutError" :disabled="!node.waitForLoad" />
</section>
```
