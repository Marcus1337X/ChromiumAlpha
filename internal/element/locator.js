// Executed only in the managed top frame's isolated world. No page scripts or imported code.
globalThis.locator ??= (() => {
  const controls = 'button,a[href],input,textarea,select,summary,[role=button],[role=link],[contenteditable=true]'
  const groups = 'form,dialog,[role=dialog],tr,li,[role=row],[role=listitem],[data-order-id],[data-row-id],[data-key]'
  const keys = ['data-order-id','data-row-id','data-key','data-id','data-testid','name','aria-label','id']
  const sensitive = /password|passwd|secret|cookie|token|api[-_]?key|bearer |[a-z0-9_-]{36,}|https?:\/\//i
  const clean = s => (s || '').trim().replace(/\s+/g, ' ')
  const safe = s => s && s.length <= 128 && !sensitive.test(s)
  const edit = intent => intent === 'input' || intent === 'clear'
  const error = (code, count = 0) => ({code, count})
  const valid = node => node instanceof Element && node.getRootNode() === document &&
    !node.matches('iframe,frame,object,embed,canvas,body,html') && !node.shadowRoot
  let current

  function target(hit, intent) {
    let node = hit instanceof Element ? hit : hit.parentElement
    if (!valid(node)) return null
    if (edit(intent)) {
      if (!node.matches(controls)) node = node.closest('label')?.control || node.closest('[contenteditable=true]')
    } else if (intent === 'click') {
      for (let n = node, depth = 0; n && depth < 7; n = n.parentElement, depth++) {
        if (n.matches(controls)) { node = n; break }
        if (n.matches(groups)) break
      }
    }
    return valid(node) ? node : null
  }

  function identity(node) {
    const tag = node.localName
    const type = node.matches('input,button') ? node.type : ''
    const role = node.getAttribute('role') || ({button:'button',a:'link',input:'textbox',textarea:'textbox'})[tag] || tag
    const labelled = (node.getAttribute('aria-labelledby') || '').split(/\s+/)
      .map(id => document.getElementById(id)?.textContent).join(' ')
    const label = clean(labelled) || clean(node.getAttribute('aria-label')) ||
      clean(node.labels?.[0]?.textContent) || clean(node.getAttribute('alt')) ||
      (node.isContentEditable || node.matches('input,textarea,select') || node.querySelector('input,textarea,[contenteditable]') ? '' : clean(node.textContent))
    const name = node.getAttribute('name')
    const key = node.getAttribute('data-testid')
    return { tag, type, role, label: safe(label) ? label : '', name: safe(name) ? name : '', key:safe(key) ? key : '' }
  }

  function same(n, id) {
    const actual = identity(n)
    if (id.key && actual.key !== id.key && (actual.key || (!id.label && !id.name))) return false
    return ['tag','type','role','label','name'].every(k => actual[k] === id[k])
  }

  function anchors(node) {
    const scope = []
    for (let n = node.parentElement; n; n = n.parentElement) {
      if (!n.matches(groups)) continue
      const name = keys.find(k => safe(n.getAttribute(k)) &&
        document.querySelectorAll(n.localName + '[' + k + '="' + CSS.escape(n.getAttribute(k)) + '"]').length === 1)
      if (name) scope.unshift({ tag:n.localName, name, value:n.getAttribute(name) })
      else if (n.matches('tr,li,[role=row],[role=listitem]')) return null
    }
    return scope
  }

  function boundary(scope) {
    let root = document
    for (const entry of scope) {
      const matches = [...root.getElementsByTagName(entry.tag)].filter(n => n.getAttribute(entry.name) === entry.value)
      if (matches.length !== 1) return null
      root = matches[0]
    }
    return root
  }

  function query(rule, root) {
    const [s] = rule.segments
    let nodes
    if (rule.kind === 'css') nodes = [...document.querySelectorAll(s)]
    else {
      const list = document.evaluate(s, document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null)
      nodes = Array.from({length:list.snapshotLength}, (_, i) => list.snapshotItem(i))
    }
    return nodes.filter(n => n instanceof Element && root.contains(n))
  }

  function peers(root, id) {
    return [...root.getElementsByTagName(id.tag)].filter(n => same(n, id))
  }

  function pick(hit, intent) {
    if (!globalThis.recorder) return error('RECORDER_UNAVAILABLE')
    if (document.hidden || !hit.isConnected) return error('PAGE_CHANGED')
    const node = target(hit, intent)
    if (!node) return error('CONTEXT_UNSUPPORTED')
    if (edit(intent) && !editable(node)) return error('NOT_READY')
    const id = identity(node)
    if (!id.label && !id.name && !safe(node.getAttribute('data-testid'))) return error('NO_SUPPORTED_SELECTOR')
    const scope = anchors(node)
    if (!scope || scope.length > 6) return error('AMBIGUOUS')
    const root = boundary(scope)
    if (!root) return error('SCOPE_MISSING')
    const matches = peers(root, id)
    if (matches.length !== 1) return error('AMBIGUOUS', matches.length)
    const rules = []
    for (const r of recorder.generate(node)) {
      if (r.segments.length !== 1 || !r.segments[0] || r.segments[0].length > 1024 || sensitive.test(r.segments[0])) continue
      if (rules.some(x => x.kind === r.kind && x.segments[0] === r.segments[0])) continue
      if (scope.length && /:nth-|\/(?:tr|li)\[\d+\]/.test(r.segments[0])) continue
      try {
        const found = query(r, root)
        if (found.length === 1 && found[0] === node) rules.push(r)
      } catch { continue } // Some valid DOM attribute strings cannot be represented in XPath 1.0.
      if (rules.length === 3) break
    }
    if (!rules.length || !/^https?:$/.test(location.protocol) || sensitive.test(location.pathname)) return error('NO_SUPPORTED_SELECTOR')
    const kind = edit(intent) || id.role === 'textbox' ? '输入框' : ({button:'按钮',link:'链接'})[id.role] || '元素'
    const spec = {
      version:2, generator:{source:'devtools-recorder',revision:recorder.revision,adapterVersion:1},
      intent, name:(id.label || id.name || node.getAttribute('data-testid')) + ' · ' + kind,
      page:{origin:location.origin,path:location.pathname}, contextPath:[], scope,
      identity:id, primary:rules[0], fallbacks:rules.slice(1),
    }
    const report = resolve(spec, 'probe')
    if (report.code !== 'OK' || current !== node) return error('IDENTITY_CONFLICT')
    return {...report, spec}
  }

  function editable(n) {
    return !n.readOnly && !n.matches(':disabled') &&
      (n.isContentEditable || n.matches('textarea') || (n.matches('input') && ['text','search','email','url','tel'].includes(n.type)))
  }

  function geometry(n, intent) {
    const r = n.getBoundingClientRect()
    const visible = n.checkVisibility({opacityProperty:true,visibilityProperty:true}) && r.width > 0 && r.height > 0
    const left = Math.max(0,r.left), right = Math.min(innerWidth,r.right)
    const top = Math.max(0,r.top), bottom = Math.min(innerHeight,r.bottom)
    const viewport = visible && right > left && bottom > top
    const x = (left+right)/2, y = (top+bottom)/2
    let readiness = 'OK'
    if (!visible || n.closest('[inert],[aria-disabled=true],:disabled') || (edit(intent) && !editable(n))) readiness = 'NOT_READY'
    else if (!viewport) readiness = 'OFFSCREEN'
    else {
      const hit = document.elementFromPoint(x,y)
      const child = hit?.closest(controls)
      if (!hit || !n.contains(hit) || (child && child !== n && n.contains(child))) readiness = 'BLOCKED'
    }
    return {visible,viewport,x,y,width:r.width,height:r.height,readiness}
  }

  function resolve(spec, phase) {
    if (location.origin !== spec.page.origin || location.pathname !== spec.page.path) return error('PAGE_CHANGED')
    const root = boundary(spec.scope)
    if (!root) return error('SCOPE_MISSING')
    let node, rule
    for (const r of [spec.primary,...spec.fallbacks]) {
      let found
      try { found = query(r, root) } catch { return error('INVALID_RULE') }
      if (!found.length) continue
      const verified = found.filter(n => valid(n) && same(n, spec.identity))
      if (!verified.length || (node && !verified.includes(node))) return error('IDENTITY_CONFLICT', found.length)
      if (verified.length !== 1) return error('AMBIGUOUS', verified.length)
      if (!node) { node = verified[0]; rule = r.kind }
    }
    const candidates = peers(root,spec.identity)
    if (!node) return error(candidates.length ? 'IDENTITY_CONFLICT' : 'NOT_FOUND', candidates.length)
    if (candidates.length !== 1) return error('AMBIGUOUS', candidates.length)
    if (phase === 'verify' && current !== node) return error('REPLACED')
    current = node
    if (phase === 'scroll') node.scrollIntoView({block:'nearest',inline:'nearest',behavior:'instant'})
    const rect = geometry(node,spec.intent)
    return {code:'OK',count:1,rule,...rect,focused:document.activeElement === node}
  }

  return {pick,resolve,get node(){return current},clear(){current=null}}
})()
