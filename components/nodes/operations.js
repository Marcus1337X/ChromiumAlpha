// Keep the operation name stable for the execution engine.
export function nodeLabel(node) {
  return node.label?.trim() || node.name
}

const interval = { mode: 'fixed', seconds: '0', minimum: '0', maximum: '1', type: 'loop', tone: 'blue' }
export const checks = [
  { name: '元素判断', icon: 'eye', operator: '存在', description: '判断网页元素的状态' },
  { name: '文本判断', icon: 'readText', subject: '网页文本', operator: '包含', description: '判断网页或指定元素的文本' },
  { name: '网址判断', icon: 'link', operator: '包含', description: '判断当前网页的网址' },
  { name: '标题判断', icon: 'title', operator: '包含', description: '判断当前网页的标题' },
  { name: '变量判断', icon: 'variable', variable: '', operator: '等于', description: '判断变量是否存在或比较变量内容' },
]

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
      { name: '追加变量', icon: 'append', tone: 'blue', mode: 'append', partial: false, find: '', text: '', variable: '', description: '在变量整体或指定部分的头部、尾部追加内容' },
      { name: '替换变量', icon: 'replace', tone: 'blue', find: '', text: '', variable: '', description: '替换变量中所有匹配的指定内容' },
      { name: '清空变量', icon: 'erase', tone: 'amber', variable: '', description: '清除指定变量内容' },
      { name: '删除变量', icon: 'trash', tone: 'red', variable: '', description: '彻底删除指定变量' },
    ],
  },
  {
    name: '条件判断', icon: 'branch',
    actions: checks.map(check => ({ type: 'check', tone: 'amber', wait: '0', text: '', ...check })),
  },
  {
    name: '循环控制', icon: 'loop',
    actions: [
      { ...interval, name: '次数循环', icon: 'loop', count: '3', description: '按指定次数重复执行循环内的步骤' },
      { ...interval, name: '条件循环', icon: 'reload', count: '10', check: '元素判断', operator: '存在', wait: '0', text: '', description: '每轮开始前判断条件，达到最大次数后结束' },
      { ...interval, name: '列表循环', icon: 'table', text: '', separator: '换行', delimiter: '', description: '逐项读取列表，跳过空白项' },
      { name: '跳出循环', icon: 'end', tone: 'amber', type: 'exit', description: '结束最近一层循环，执行循环后的步骤' },
      { name: '跳过本次', icon: 'forward', tone: 'blue', type: 'exit', description: '跳过剩余步骤，进入下一轮' },
    ],
  },
]
