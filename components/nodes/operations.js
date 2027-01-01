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
      { name: '获取文本', icon: 'readText', tone: 'blue', intent: 'read', output: '文本', description: '读取目标元素的文本' },
      { name: '获取网址', icon: 'link', tone: 'blue', output: '网址', description: '读取当前网页的网址' },
      { name: '获取标题', icon: 'title', tone: 'blue', output: '标题', description: '读取当前网页的标题' },
    ],
  },
  {
    name: '等待操作', icon: 'clock',
    actions: [
      { name: '时间等待', icon: 'clock', tone: 'amber', mode: 'fixed', seconds: '1', minimum: '1', maximum: '3', description: '支持固定时间或区间随机时间' },
      { name: '页面加载', icon: 'browser', tone: 'blue', description: '等待网页加载完成' },
      { name: '元素出现', icon: 'eye', tone: 'blue', intent: 'appear', description: '等待目标元素出现' },
      { name: '元素消失', icon: 'hidden', tone: 'blue', intent: 'gone', description: '等待目标元素消失' },
    ],
  },
  {
    name: '键盘操作', icon: 'keyboard',
    actions: [
      { name: '输入文本', icon: 'text', tone: 'blue', intent: 'input', text: '', description: '输入指定文本内容' },
      { name: '清空文本', icon: 'erase', tone: 'blue', intent: 'clear', description: '清空输入框内容' },
      { name: '单个按键', icon: 'keycap', tone: 'blue', description: '模拟单个按键操作' },
      { name: '组合按键', icon: 'keys', tone: 'blue', description: '模拟组合快捷键' },
    ],
  },
  {
    name: '鼠标操作', icon: 'mouse',
    actions: [
      { name: '左键单击', icon: 'pointer', tone: 'green', intent: 'click', description: '鼠标左键单击' },
      { name: '左键双击', icon: 'doubleClick', tone: 'green', intent: 'doubleClick', description: '鼠标左键双击' },
      { name: '右键单击', icon: 'rightClick', tone: 'green', intent: 'rightClick', description: '鼠标右键单击' },
      { name: '鼠标悬停', icon: 'hover', tone: 'blue', intent: 'hover', description: '移动至指定元素' },
      { name: '鼠标滚动', icon: 'scroll', tone: 'blue', direction: 'down', distance: '120', description: '滚动至指定方向（上、下）及滚动距离（像素）' },
      { name: '鼠标拖拽', icon: 'drag', tone: 'blue', intent: 'dragStart', description: '从起点拖拽至终点' },
    ],
  },
  {
    name: '变量操作', icon: 'variable',
    actions: [
      { name: '追加变量', icon: 'append', tone: 'blue', mode: 'append', text: '', variable: '', description: '在变量内容的开头或末尾追加内容' },
      { name: '替换变量', icon: 'replace', tone: 'blue', mode: 'all', find: '', text: '', variable: '', description: '替换变量中的指定内容或全部内容' },
      { name: '清空变量', icon: 'erase', tone: 'amber', variable: '', description: '清除指定变量内容' },
      { name: '删除变量', icon: 'trash', tone: 'red', variable: '', description: '彻底删除指定变量' },
    ],
  },
]

export function migrateNode(node) {
  if (node.name === '终止环境') {
    Object.assign(node, categories[0].actions.find(action => action.type === 'end'))
  } else if (node.name === '设置变量') {
    const replacement = categories.flatMap(group => group.actions).find(action => action.name === '替换变量')
    if (node.label === node.name) delete node.label
    Object.assign(node, replacement, { mode: 'whole', variable: node.variable, text: node.text })
  }
}
