// The same query engine runs in each selected frame's isolated world.
globalThis.locator ??= (() => {
  const groups = 'form,dialog,[role=dialog],tr,li,[role=row],[role=listitem],[data-order-id],[data-row-id],[data-key]'
  const keys = ['data-order-id','data-row-id','data-key','data-id','data-testid','name','aria-label','id']
  const sensitive = /password|passwd|secret|cookie|token|api[-_]?key|bearer |[a-z0-9_-]{36,}|https?:\/\/|[\w.+-]+@[\w.-]+\.\w+|\d{11,}/i
  const clean = s => (s || '').trim().replace(/\s+/g, ' ')
  const safe = s => s && s.length <= 128 && !sensitive.test(s)
  const error = (code, count = 0) => ({code, count})
  const valid = (node,intent='') => node instanceof Element && node.ownerDocument === document &&
    !node.matches('iframe,frame,object,embed,canvas') && !node.shadowRoot &&
    (!node.matches('body,html') || (node === document.scrollingElement && intents.scrolling(intent)))
  let current

  function identity(node) {
    const tag = node.localName
    if (node === document.scrollingElement) return {tag,type:'',role:'document',label:'页面',name:'',key:''}
    const type = node.matches('input,button') ? node.type : ''
    const role = node.getAttribute('role') || ({button:'button',a:'link',input:'textbox',textarea:'textbox'})[tag] || tag
    const labelled = (node.getAttribute('aria-labelledby') || '').split(/\s+/)
      .map(id => node.getRootNode().getElementById(id)?.textContent).join(' ')
    const label = clean(labelled) || clean(node.getAttribute('aria-label')) ||
      clean(node.labels?.[0]?.textContent) || clean(node.getAttribute('alt')) ||
      (node.isContentEditable || node.matches('input,textarea,select') || node.querySelector('input,textarea,[contenteditable]') ? '' : clean(node.textContent))
    const name = node.getAttribute('name')
    const key = node.getAttribute('data-testid') || (!label && !name && !/\d{5,}|[a-f0-9]{8,}/i.test(node.id) ? node.id : '')
    return { tag, type, role, label: safe(label) ? label : '', name: safe(name) ? name : '', key:safe(key) ? key : '' }
  }

  function differences(n, id) {
    const actual = identity(n)
    const fields = ['tag','type','role','label','name'].filter(k => actual[k] !== id[k])
    if (id.key && actual.key !== id.key && (actual.key || (!id.label && !id.name))) fields.push('key')
    return fields
  }

  function anchors(node) {
    const scope = []
    for (let n = node.parentElement; n; n = n.parentElement) {
      if (!n.matches(groups)) continue
      const name = keys.find(k => safe(n.getAttribute(k)) &&
        node.getRootNode().querySelectorAll(n.localName + '[' + k + '="' + CSS.escape(n.getAttribute(k)) + '"]').length === 1)
      if (name) scope.unshift({ tag:n.localName, name, value:n.getAttribute(name) })
      else if (n.matches('tr,li,[role=row],[role=listitem]')) return null
    }
    return scope
  }

  function boundary(scope, path) {
    let root = roots.follow(path)
    if (!root) return null
    for (const entry of scope) {
      const matches = [...root.querySelectorAll(CSS.escape(entry.tag))].filter(n => n.getAttribute(entry.name) === entry.value)
      if (matches.length !== 1) return null
      root = matches[0]
    }
    return root
  }

  async function query(rule, root) {
    const [s] = rule.segments
    let nodes
    if (rule.kind === 'css') {
      let contexts = [document]
      for (const part of rule.segments) {
        nodes = contexts.flatMap(ctx => [...ctx.querySelectorAll(part)])
        contexts = nodes.map(node => node.shadowRoot).filter(Boolean)
      }
    } else if (rule.kind === 'xpath') {
      const list = document.evaluate(s, document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null)
      nodes = Array.from({length:list.snapshotLength}, (_, i) => list.snapshotItem(i))
    } else nodes = await queries.all(rule, document)
    return nodes.filter(n => n instanceof Element && root.contains(n))
  }

  function peers(root, id) {
    const matches = [...root.querySelectorAll(CSS.escape(id.tag))].filter(n => !differences(n,id).length)
    // A wrapper and its child often have identical text. Prefer the saved stable key
    // while it exists, and only consider missing keys when the original key is gone.
    if (id.key) {
      const exact = matches.filter(n => identity(n).key === id.key)
      if (exact.length) return exact
    }
    return matches
  }

  async function pick(hit, intent) {
    if (!globalThis.recorder) return error('RECORDER_UNAVAILABLE')
    if (document.hidden || !hit.isConnected) return error('PAGE_CHANGED')
    const node = intents.target(hit instanceof Element ? hit : hit.parentElement,intent,groups)
    if (!node) return error('NOT_READY')
    if (!valid(node,intent)) return error('CONTEXT_UNSUPPORTED')
    const contextPath = roots.chain(node)
    if (!contextPath) return error('CONTEXT_UNSUPPORTED')
    const id = identity(node)
    if (!id.label && !id.name && !id.key) return error('NO_SUPPORTED_SELECTOR')
    const scope = anchors(node)
    if (!scope || scope.length > 6) return error('AMBIGUOUS')
    const root = boundary(scope, contextPath)
    if (!root) return error('SCOPE_MISSING')
    const matches = peers(root, id)
    if (matches.length !== 1) return error('AMBIGUOUS', matches.length)
    const rules = []
    for (const r of recorder.generate(node)) {
      if (!r.segments.length || r.segments.length > 16 || r.segments.some(s => !s || s.length > 1024 || sensitive.test(s))) continue
      if (rules.some(x => x.kind === r.kind && JSON.stringify(x.segments) === JSON.stringify(r.segments))) continue
      if (scope.length && r.segments.some(s => /:nth-|\/(?:tr|li)\[\d+\]/.test(s))) continue
      try {
        const found = await query(r, root)
        if (found.length === 1 && found[0] === node) rules.push(r)
      } catch { continue } // Some valid DOM attribute strings cannot be represented in XPath 1.0.
    }
    // Prefer independent evidence to a second expression for the same test key.
    if (rules.length > 3) {
      const first = rules.splice(0,2)
      const evidence = r => /data-(?:test|qa|cy)|#|@id=/.test(r.segments.join(' ')) ? 1 : 0
      rules.sort((a,b) => evidence(a)-evidence(b) || a.order-b.order)
      rules.splice(1)
      rules.unshift(...first)
    }
    const page = roots.owner()
    if (!rules.length || !/^https?:/.test(page.origin) || sensitive.test(page.path)) return error('NO_SUPPORTED_SELECTOR')
    const kind = id.role === 'textbox' ? '输入框' : ({button:'按钮',link:'链接'})[id.role] || '元素'
    const spec = {
      version:2, generator:{source:'devtools-recorder',revision:recorder.revision,adapterVersion:1},
      intent, name:(id.label || id.name || id.key) + ' · ' + kind,
      page, contextPath, scope,
      identity:id, primary:rules[0], fallbacks:rules.slice(1),
    }
    const report = await resolve(spec, 'probe')
    if (report.code !== 'OK' || current !== node) return error('IDENTITY_CONFLICT')
    return {...report, spec}
  }

  function geometry(n) {
    const r = n.getBoundingClientRect()
    const visible = n.checkVisibility({opacityProperty:true,visibilityProperty:true}) && r.width > 0 && r.height > 0
    const left = Math.max(0,r.left), right = Math.min(innerWidth,r.right)
    const top = Math.max(0,r.top), bottom = Math.min(innerHeight,r.bottom)
    const viewport = visible && right > left && bottom > top
    return {visible,viewport,readiness:'OK',x:(left+right)/2,y:(top+bottom)/2,width:right-left,height:bottom-top}
  }

  // Suggestions are read-only. Never pass them to the execution path.
  function suggest(root, id) {
    const ranked = []
    for (const n of root.querySelectorAll(CSS.escape(id.tag))) {
      const a = identity(n)
      if (id.role !== a.role || id.type !== a.type || !valid(n)) continue
      if (['key','name','label'].some(k => id[k] && a[k] && id[k] !== a[k])) continue
      const evidence = [['key','标识'],['name','名称'],['label','标签']].filter(([key]) => id[key] && id[key] === a[key])
      if (!evidence.length) continue
      const {visible,viewport,x,y} = geometry(n)
      const row = y < innerHeight/3 ? 0 : y < innerHeight*2/3 ? 1 : 2
      const column = x < innerWidth/3 ? 0 : x < innerWidth*2/3 ? 1 : 2
      const position = !visible ? '已隐藏' : !viewport ? '视口外' :
        ['左上方','上方','右上方','左侧','中央','右侧','左下方','下方','右下方'][row*3+column]
      ranked.push({evidence:evidence.map(pair=>pair[1]),visible,position})
    }
    ranked.sort((a,b)=>b.evidence.length-a.evidence.length || Number(b.visible)-Number(a.visible))
    return ranked.slice(0,3)
  }

  async function resolve(spec, phase) {
    const page = roots.owner()
    if (page.origin !== spec.page.origin || page.path !== spec.page.path) return error('PAGE_CHANGED')
    const root = boundary(spec.scope, spec.contextPath)
    if (!root) return error('SCOPE_MISSING')
    const candidates = peers(root,spec.identity)
    let node, rule
    for (const r of [spec.primary,...spec.fallbacks]) {
      if (r.kind === 'aria' && !globalThis.recorderBindings) return error('ARIA_UNAVAILABLE')
      let found
      try { found = await query(r, root) } catch { return error('INVALID_RULE') }
      if (!found.length) continue
      const verified = found.filter(n => valid(n,spec.intent) && candidates.includes(n))
      if (!verified.length || (node && !verified.includes(node))) {
        const conflicts = verified.length ? ['node'] : [...new Set(found.flatMap(n=>differences(n,spec.identity)))]
        return {...error('IDENTITY_CONFLICT',found.length),rule:r.kind,conflicts}
      }
      if (verified.length !== 1) return error('AMBIGUOUS', verified.length)
      if (!node) { node = verified[0]; rule = r.kind }
    }
    if (!node) {
      const result = error(candidates.length ? 'IDENTITY_CONFLICT' : 'NOT_FOUND', candidates.length)
      if (phase === 'probe') result.suggestions = suggest(root, spec.identity)
      return result
    }
    if (candidates.length !== 1) return error('AMBIGUOUS', candidates.length)
    if (phase === 'verify' && current !== node) return error('REPLACED')
    current = node

    const rect = geometry(node)
    rect.readiness = intents.readiness(node,spec.intent,rect)
    return {code:'OK',count:1,rule,...rect}
  }

  return {pick,resolve,get node(){return current},clear(){current=null}}
})()
