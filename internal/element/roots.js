// Host descriptions survive document replacement. Live nodes never leave this world.
globalThis.roots ??= (() => {
  function owner() {
    const embedded = window !== top && location.protocol === 'about:' && ['srcdoc','blank'].includes(location.pathname)
    return {origin:self.origin, path:embedded ? 'about:' + location.pathname : location.pathname}
  }
  const keys = ['data-order-id','data-key','data-testid','data-test','data-qa','data-cy','data-row-id','data-id','name','id','aria-label','title']
  const sensitive = /password|secret|cookie|token|[a-z0-9_-]{36,}|https?:\/\/|[\w.+-]+@[\w.-]+\.\w+|\d{11,}/i
  const safe = value => value && value.length <= 128 && !sensitive.test(value)
  function uniqueKey(node, peers) {
    return keys.find(k => safe(node.getAttribute(k)) &&
      peers.filter(n => n.getAttribute(k) === node.getAttribute(k)).length === 1)
  }
  function describe(node, kind) {
    if (!/^https?:/.test(owner().origin) || sensitive.test(owner().path)) return null
    const root = node.getRootNode()
    const tag = node.localName
    const peers = [...root.querySelectorAll(CSS.escape(tag))]
    const name = uniqueKey(node, peers)
    const step = {kind,tag,name:name || '',value:name ? node.getAttribute(name) : '', ...owner()}
    if (name || peers.length === 1) return step
    // Repeated web components often have a key only on the containing card.
    for (let p = node.parentElement; p; p = p.parentElement) {
      if (p.querySelectorAll(CSS.escape(tag)).length !== 1) break
      if (!keys.some(k => p.hasAttribute(k))) continue
      const key = uniqueKey(p,[...root.querySelectorAll(CSS.escape(p.localName))])
      if (key) return {...step,container:{tag:p.localName,name:key,value:p.getAttribute(key)}}
    }
    return null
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
    if (!Array.isArray(path)) return null
    let root = document
    for (const step of path) {
      if (owner().origin !== step.origin || owner().path !== step.path) return null
      if (step.container) {
        const {tag,name,value} = step.container
        const parents = [...root.querySelectorAll(CSS.escape(tag))].filter(n => n.getAttribute(name) === value)
        if (parents.length !== 1) return null
        root = parents[0]
      }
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
    const scaleX = r.width/node.offsetWidth || 1, scaleY = r.height/node.offsetHeight || 1
    return {x:r.left + node.clientLeft*scaleX, y:r.top + node.clientTop*scaleY, scaleX, scaleY}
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
  return {owner,chain,follow,frames,inspectFrame,view,topAt}
})()
