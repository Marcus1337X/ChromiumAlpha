export const conditions = [
  { name: '元素存在', icon: 'eye', tone: 'green' },
  { name: '文本匹配', icon: 'text', tone: 'blue' },
  { name: '网址匹配', icon: 'globe', tone: 'amber' },
]

export const categories = [
  {
    name: '网页操作', icon: 'browser',
    actions: [
      { name: '打开网页', icon: 'globe', tone: 'blue' },
      { name: '点击元素', icon: 'pointer', tone: 'green' },
      { name: '输入文本', icon: 'text', tone: 'blue' },
    ],
  },
  {
    name: '等待控制', icon: 'clock',
    actions: [
      { name: '定时等待', icon: 'clock', tone: 'amber' },
      { name: '等待加载', icon: 'browser', tone: 'amber' },
      { name: '等待元素', icon: 'eye', tone: 'amber' },
    ],
  },
  {
    name: '流程控制', icon: 'branch',
    actions: [
      { name: '条件判断', icon: 'branch', tone: 'amber', type: 'condition' },
    ],
  },
]
