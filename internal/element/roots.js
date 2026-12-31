// Host descriptions survive document replacement. Live nodes never leave this world.
globalThis.roots ??= (() => {
  const owner = () => ({origin:location.origin, path:location.pathname})
  const keys = ['data-order-id','data-key','data-testid','name','id','aria-label','title']
  const safe = value => value && value.length <= 128 && !/password|secret|cookie|token|[a-z0-9_-]{36,}|https?:\/\//i.test(value)
  function describe(node, kind) {
    const root = node.getRootNode()
    const tag = node.localName
    const peers = [...root.querySelectorAll(CSS.escape(tag))]
    const name = keys.find(k => safe(node.getAttribute(k)) &&
      peers.filter(n => n.getAttribute(k) === node.getAttribute(k)).length === 1)
    if (!name && peers.length !== 1) return null
    return {kind,tag,name:name || '',value:name ? node.getAttribute(name) : '', ...owner()}
  }
  function chain(node) {
    const path = []
    let root = node.getRootNode()
    while (root instanceof ShadowRoot) {
      if (root.mode !== 'open') return null
      const step = describe(root.host,'shadow')
      if (!step) return null
      path.unshift(step)
      root = root.host.getRootNode()
    }
    return root === document ? path : null
  }
  function follow(path) {
    let root = document
    for (const step of path) {
      if (location.origin !== step.origin || location.pathname !== step.path) return null
      const hosts = [...root.querySelectorAll(CSS.escape(step.tag))].filter(n =>
        !step.name || n.getAttribute(step.name) === step.value)
      if (hosts.length !== 1) return null
      if (step.kind === 'frame') return hosts[0].matches('iframe,frame') ? hosts[0] : null
      root = hosts[0].shadowRoot
      if (!root) return null
    }
    return root
  }
  function frames(root = document) {
    const result = [...root.querySelectorAll('iframe,frame')]
    for (const node of root.querySelectorAll('*')) {
      if (node.shadowRoot) result.push(...frames(node.shadowRoot))
    }
    return result
  }
  function inspectFrame(node) {
    const hosts = chain(node)
    const frame = describe(node,'frame')
    if (!hosts || !frame) return null
    return [...hosts,frame]
  }
  function view(node) {
    const r = node.getBoundingClientRect()
    const x = r.left + node.clientLeft, y = r.top + node.clientTop
    const width = node.clientWidth, height = node.clientHeight
    return {x,y,width,height,scaleX:r.width/node.offsetWidth || 1,scaleY:r.height/node.offsetHeight || 1}
  }
  function topAt(node,x,y) {
    let child = node
    while (child) {
      const root = child.getRootNode()
      if (root.elementFromPoint(x,y) !== child) return false
      child = root.host
    }
    return true
  }
  return {chain,follow,frames,inspectFrame,view,topAt}
})()
