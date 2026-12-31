export const categories = [
  {
    name: '环境控制', icon: 'browser',
    actions: [
      { name: '启动环境', icon: 'play', tone: 'green', description: '启动浏览器实例' },
      { name: '暂停环境', icon: 'pause', tone: 'amber', description: '暂停自动化操作，保留当前状态' },
      { name: '终止环境', icon: 'stop', tone: 'red', type: 'end', description: '终止自动化操作并关闭浏览器' },
      { name: '重置环境', icon: 'refresh', tone: 'blue', description: '清除缓存、Cookie及本地存储' },
    ],
  },
]
