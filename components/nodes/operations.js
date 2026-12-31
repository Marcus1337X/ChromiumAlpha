// Keep the operation name stable for the execution engine.
export function nodeLabel(node) {
  return node.label?.trim() || node.name
}

export const categories = [
  {
    name: '环境控制', icon: 'browser',
    actions: [
      { name: '启动环境', icon: 'play', tone: 'green', description: '启动浏览器实例' },
      { name: '暂停环境', icon: 'pause', tone: 'amber', description: '暂停自动化操作，保留当前状态' },
      { name: '停止环境', icon: 'stop', tone: 'red', type: 'end', description: '停止自动化操作并关闭浏览器' },
      { name: '重置环境', icon: 'refresh', tone: 'blue', description: '清除缓存、Cookie及本地存储' },
    ],
  },
  {
    name: '网页操作', icon: 'globe',
    actions: [
      { name: '打开网页', icon: 'openPage', tone: 'blue', description: '访问指定网址' },
      { name: '刷新网页', icon: 'reload', tone: 'blue', description: '重新加载当前网页' },
      { name: '页面后退', icon: 'back', tone: 'blue', description: '返回上一页面' },
      { name: '页面前进', icon: 'forward', tone: 'blue', description: '前往下一页面' },
    ],
  },
  {
    name: '元素操作', icon: 'hover',
    actions: [
      { name: '单击元素', icon: 'pointer', tone: 'blue', intent: 'click', description: '单击指定网页元素' },
      { name: '输入文本', icon: 'keyboard', tone: 'blue', intent: 'input', description: '用指定文本替换输入框内容' },
      { name: '清空内容', icon: 'erase', tone: 'blue', intent: 'clear', description: '清空输入框内容' },
      { name: '元素出现', icon: 'eye', tone: 'blue', intent: 'appear', description: '等待元素出现在页面结构中' },
      { name: '元素消失', icon: 'hidden', tone: 'blue', intent: 'gone', description: '等待元素从页面结构中移除，仅隐藏不算移除' },
    ],
  },
]
