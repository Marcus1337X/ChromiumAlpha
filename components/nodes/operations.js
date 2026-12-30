export const categories = [
  {
    name: '浏览器操作', icon: 'browser', tone: 'blue',
    actions: [
      { name: '打开网页', icon: 'globe' },
      { name: '新建标签页', icon: 'newTab' },
      { name: '切换标签页', icon: 'tabs' },
      { name: '刷新网页', icon: 'refresh' },
      { name: '关闭标签页', icon: 'closeTab' },
    ],
  },
  {
    name: '元素操作', icon: 'pointer', tone: 'green',
    actions: [
      { name: '点击元素', icon: 'pointer' },
      { name: '鼠标悬停', icon: 'hover' },
      { name: '滚动页面', icon: 'scroll' },
      { name: '选择下拉选项', icon: 'dropdown' },
      { name: '勾选复选框', icon: 'check' },
    ],
  },
  {
    name: '键盘输入', icon: 'keyboard', tone: 'blue',
    actions: [
      { name: '输入文本', icon: 'text' },
      { name: '清空输入框', icon: 'erase' },
      { name: '模拟按键', icon: 'keyboard' },
      { name: '按下组合键', icon: 'keys' },
    ],
  },
  {
    name: '等待控制', icon: 'clock', tone: 'amber',
    actions: [
      { name: '等待指定时间', icon: 'clock' },
      { name: '等待页面加载', icon: 'browser' },
      { name: '等待元素出现', icon: 'eye' },
      { name: '等待元素消失', icon: 'hidden' },
    ],
  },
  {
    name: '数据提取', icon: 'data', tone: 'green',
    actions: [
      { name: '获取元素文本', icon: 'text' },
      { name: '获取元素属性', icon: 'code' },
      { name: '获取网页地址', icon: 'link' },
      { name: '提取表格数据', icon: 'table' },
    ],
  },
]
