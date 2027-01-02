// The same query engine runs in each selected frame's isolated world.
globalThis.locator ??= (() => {
  const groups = 'form,dialog,[role=dialog],tr,li,[role=row],[role=listitem],[data-order-id],[data-row-id],[data-key]'
  const keys = ['data-order-id','data-row-id','data-key','data-id','data-testid','name','aria-label','id']
  const sensitive = /password|passwd|secret|cookie|token|api[-_]?key|bearer |[a-z0-9_-]{36,}|https?:\/\/|[\w.+-]+@[\w.-]+\.\w+|\d{11,}/i
  const clean = s => (s || '').trim().replace(/\s+/g, ' ')
  const safe = s => s && s.length <= 128 && !sensitive.test(s)
  const error = (code, count = 0) => ({code, count})
  const valid = (node,intent='') => node instanceof Element && node.ownerDocument === document &&
    !node.matches('iframe,frame,object,embed,canvas') &&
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

  function hint(n) {
    for (const k of ['data-test','data-qa','data-cy','data-test-id','title','placeholder']) {
      const v = clean(n.getAttribute(k))
      if (safe(v)) return k + '=' + v
    }
    const cls = [...n.classList].filter(c => safe(c) && /^[a-z][a-z_-]{2,48}$/i.test(c)).sort()
    return cls.length ? '.' + cls.slice(0,3).join('.') : ''
  }

  function differences(n, id, reading = false) {
    const actual = identity(n)
    const fields = ['tag','type','role','name'].filter(k => actual[k] !== id[k])
    if (!reading && actual.label !== id.label) fields.push('label')
    if (id.key && actual.key !== id.key && (actual.key || (!id.label && !id.name))) fields.push('key')
    if (id.hint && hint(n) !== id.hint) fields.push('hint')
    if (id.domId && n.id !== id.domId) fields.push('domId')
    return fields
  }

  // Only use static leaves outside controls as business-row evidence.
  const rows = 'tr,li,[role=row],[role=listitem],article'
  function labels(row) {
    return [...row.querySelectorAll('td,th,span,strong,h2,h3,h4,[role=cell]')]
      .filter(n => !n.childElementCount && !n.isContentEditable &&
        !n.closest('button,a,label,select,textarea,[role=button]') && n.closest(rows) === row)
      .map(n => clean(n.textContent)).filter(s => safe(s) && !/^[\d\s.,%$¥]+$/.test(s))
  }

  function anchors(node, id, reading) {
    const tree = node.getRootNode()
    const repeated = peers(tree,id,reading).length > 1
    let uncertain = false
    let parent = false
    const scope = []
    for (let n = node.parentElement; n; n = n.parentElement) {
      const row = n.matches(rows)
      if (!row && !n.matches(groups) && (!repeated || parent || !n.matches('[id],[data-testid],[data-key]'))) continue
      const name = keys.find(k => safe(n.getAttribute(k)) &&
        node.getRootNode().querySelectorAll(n.localName + '[' + k + '="' + CSS.escape(n.getAttribute(k)) + '"]').length === 1)
      if (name) scope.unshift({ tag:n.localName, name, value:n.getAttribute(name) })
      else if (row) {
        const others = [...tree.querySelectorAll(n.localName)].filter(el => el !== n)
        const used = new Set(others.flatMap(labels))
        const value = labels(n).find(text => !used.has(text) && (!reading || text !== clean(node.textContent)))
        if (value) scope.unshift({tag:n.localName, name:'$text', value})
        else if (repeated || !id.key) uncertain = true
      }
      if (name) parent = true
    }
    return {scope, uncertain}
  }

  // Narrow repeated controls inside the saved scope, without depending on
  // CSS class names or sibling order. Re-evaluate the same boundary on replay.
  const regions = 'section,aside,main,header,footer,nav,form,dialog,fieldset,[role=region],[role=dialog],[role=navigation]'
  function heading(n) {
    const el = n.querySelector(':scope > :is(h1,h2,h3,h4,h5,h6,legend,[role=heading])')
    if (!el || el.isContentEditable || el.querySelector('button,a,input,textarea,[contenteditable]')) return ''
    return clean(el.textContent)
  }

  function distinguish(root,node,matches) {
    for (let n=node.parentElement; n && n!==root && !n.matches('html,body'); n=n.parentElement) {
      if (matches.some(other => other !== node && n.contains(other))) break
      const tag = n.localName
      const title = heading(n)
      if (!n.matches(regions) && !safe(title)) continue
      const all = [...root.querySelectorAll(CSS.escape(tag))]
      if (safe(title) && all.filter(el => heading(el) === title).length === 1)
        return {tag,name:'$heading',value:title}
      if (n.matches(regions) && all.length === 1) return {tag,name:'$region',value:tag}
    }
  }

  function boundary(scope, path) {
    let root = roots.follow(path)
    if (!root) return null
    for (const entry of scope) {
      const matches = [...root.querySelectorAll(CSS.escape(entry.tag))].filter(n => {
        if (entry.name === '$heading') return heading(n) === entry.value
        if (entry.name === '$region') return n.matches(regions) && n.localName === entry.value
        if (entry.name === '$text') return labels(n).includes(entry.value)
        return n.getAttribute(entry.name) === entry.value
      })
      if (matches.length !== 1) return null
      root = matches[0]
    }
    return root
  }

  async function query(rule, root, candidate) {
    const [s] = rule.segments
    let nodes
    if (rule.kind === 'relative') return [...root.querySelectorAll(s)]
    if (rule.kind === 'css') {
      let contexts = [document]
      for (const part of rule.segments) {
        nodes = contexts.flatMap(ctx => [...ctx.querySelectorAll(part)])
        contexts = nodes.map(node => node.shadowRoot).filter(Boolean)
      }
    } else if (rule.kind === 'xpath') {
      const list = document.evaluate(s, document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null)
      nodes = Array.from({length:list.snapshotLength}, (_, i) => list.snapshotItem(i))
    } else nodes = await queries.all(rule, document, candidate)
    return nodes.filter(n => n instanceof Element && root.contains(n))
  }

  function peers(root, id, reading) {
    const matches = [...root.querySelectorAll(CSS.escape(id.tag))].filter(n => !differences(n,id,reading).length)
    // A wrapper and its child often have identical text. Prefer the saved stable key
    // while it exists, and only consider missing keys when the original key is gone.
    if (id.key) {
      const exact = matches.filter(n => identity(n).key === id.key)
      if (exact.length) return exact
    }
    return matches
  }

  const positional = r => r.segments.some(s => /:nth-|\[\d+\]/.test(s))
  // Adapted from Microsoft Playwright selectorGenerator.ts (Apache-2.0).
  // Penalize long chains and positional selectors even when unique today.
  function score(rule) {
    const weights = rule.segments.map(s => {
      if (rule.kind === 'aria') return 100
      if (rule.kind === 'text') return 180
      if (/data-testid/.test(s)) return 1
      if (/data-(test|qa|cy)/.test(s)) return 2
      if (/#[\w-]|@id=/.test(s)) return 500
      if (/\[[@]?(name|aria-label)/.test(s)) return 520
      return rule.kind === 'relative' ? 530 : 600 + s.length
    })
    return weights.reduce((sum,w,i) => sum + w*(weights.length-i),0) + (positional(rule) ? 10000 : 0)
  }

  async function pick(hit, intent) {
    if (!globalThis.recorder) return error('RECORDER_UNAVAILABLE')
    if (document.hidden || !hit.isConnected) return error('PAGE_CHANGED')
    const node = intents.target(hit instanceof Element ? hit : hit.parentElement,intent,groups)
    if (!node) return error('NOT_READY')
    if (node.matches('iframe,frame')) return error('FRAME_HOST')
    if (node.matches('canvas')) return error('CANVAS_CONTENT')
    if (node.matches('object,embed')) return error('EMBEDDED_CONTENT')
    if (!valid(node,intent)) return error('PAGE_BACKGROUND')
    for (let root = node.getRootNode(); root instanceof ShadowRoot; root = root.host.getRootNode()) {
      if (root.mode !== 'open') return error('CLOSED_SHADOW')
    }
    const page = roots.owner()
    if (!/^https?:/.test(page.origin) || sensitive.test(page.path)) return error('NO_SUPPORTED_SELECTOR')
    const contextPath = roots.chain(node)
    if (!contextPath) return error('HOST_AMBIGUOUS')
    const id = identity(node)
    // The output of a read is allowed to change between capture and replay.
    const reading = intent === 'read'
    if (reading) {
      id.label = ''
      if (safe(node.id) && !/\d{5,}|[a-f0-9]{8,}/i.test(node.id)) id.domId = node.id
    }
    if (!id.label && !id.key && !id.name) id.hint = hint(node)
    else if (!id.key && peers(node.getRootNode(),id).length > 1) {
      // Only use explicit attributes to separate otherwise identical controls.
      const evidence = hint(node)
      if (evidence && !evidence.startsWith('.')) id.hint = evidence
    }
    const {scope, uncertain} = anchors(node,id,reading)
    if (scope.length > 6) return error('PATH_DEPTH')
    let root = boundary(scope, contextPath)
    if (!root) return error('SCOPE_MISSING')
    let matches = peers(root, id, reading)
    if (matches.length > 1 && safe(node.id) && !/\d{5,}|[a-f0-9]{8,}/i.test(node.id) &&
        root.querySelectorAll('#'+CSS.escape(node.id)).length === 1) {
      id.domId = node.id
      matches = peers(root,id,reading)
    }
    if (matches.length > 1 && scope.length < 6) {
      const region = distinguish(root,node,matches)
      if (region) {
        scope.push(region)
        root = boundary(scope,contextPath)
        if (!root) return error('SCOPE_MISSING')
        matches = peers(root,id,reading)
      }
    }
    const rules = []
    const candidates = recorder.generate(node)
    if (id.hint && !id.hint.startsWith('.')) {
      const attr = id.hint.split('=')[0]
      const selector = CSS.escape(id.tag) + '[' + attr + '="' + CSS.escape(node.getAttribute(attr)) + '"]'
      candidates.push({kind:'relative',order:9,segments:[selector]})
    }
    try { candidates.push(...recorder.supplemental(node)) }
    catch { /* Finder can exhaust its bounded search. Recorder runs independently. */ }
    if (scope.length || contextPath.length || !id.label && !id.key && !id.name)
      candidates.push({kind:'relative',order:8,segments:[CSS.escape(id.tag)]})
    for (const r of candidates) {
      if (reading && (r.kind === 'text' || r.kind === 'aria')) continue
      if (!r.segments.length || r.segments.length > 16 || r.segments.some(s => !s || s.length > 1024 || sensitive.test(s))) continue
      if (rules.some(x => x.kind === r.kind && JSON.stringify(x.segments) === JSON.stringify(r.segments))) continue
      try {
        const found = await query(r, root)
        if (found.length === 1 && found[0] === node) rules.push(r)
      } catch { continue } // Some valid DOM attribute strings cannot be represented in XPath 1.0.
    }
    rules.sort((a,b) => score(a)-score(b) || a.order-b.order)
    if (!rules.length) return error('NO_SUPPORTED_SELECTOR')
    const kind = id.role === 'textbox' ? '输入框' : ({button:'按钮',link:'链接'})[id.role] || '元素'
    const anonymous = !id.label && !id.key && !id.name
    const pending = (anonymous && !id.hint && !scope.length && !['appear','gone','read'].includes(intent)) || uncertain || matches.length !== 1 || matches[0] !== node
    const confidence = pending ? 'pending' : anonymous ? 'weak' :
      positional(rules[0]) ? 'weak' : id.key && !scope.some(a => a.name === '$text') ? 'high' : 'medium'
    const spec = {
      confidence,
      version:2, generator:{source:'devtools-recorder',revision:recorder.revision,adapterVersion:1},
      intent, name:(id.label || id.name || id.key || id.tag) + ' · ' + kind,
      page, contextPath, scope,
      identity:id, primary:rules[0], fallbacks:rules.slice(1),
    }
    current = node
    if (matches.length > 1 && matches.includes(node))
      spec.position = {index:matches.indexOf(node)+1, count:matches.length}
    if (pending) return {code:'OK', count:matches.length, spec, ...geometry(node)}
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
    if (spec.confidence === 'pending') {
      if (phase !== 'capture' || !current?.isConnected || !root.contains(current)) return error('UNCONFIRMED')
      return {code:'OK', ...geometry(current)}
    }
    if (phase === 'track') {
      if (!current?.isConnected || !root.contains(current)) return error('REPLACED')
      if (differences(current,spec.identity).length) return error('IDENTITY_CONFLICT')
      return describe(current,spec.intent)
    }
    let candidates = peers(root,spec.identity,spec.intent === 'read')
    if (spec.position) {
      if (candidates.length !== spec.position.count) return error('COUNT_CHANGED',candidates.length)
      candidates = [candidates[spec.position.index-1]]
    }
    const unique = candidates.length === 1 ? candidates[0] : undefined
    let node, rule
    for (const r of [spec.primary,...spec.fallbacks]) {
      if (r.kind === 'aria' && !globalThis.recorderBindings) return error('ARIA_UNAVAILABLE')
      let found
      try { found = await query(r, root, unique) } catch { return error('INVALID_RULE') }
      if (!found.length) continue
      if (spec.confidence && positional(r) && node) continue
      if (r.kind === 'relative' && !candidates.length) continue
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
    if (phase === 'capture' && current !== node && (current?.isConnected || spec.confidence === 'weak')) return error('REPLACED')
    current = node
    if (phase === 'inspect') {
      const report = describe(node, 'click', rule)
      if (node.matches('input[type=checkbox],input[type=radio]')) report.checked = node.checked
      else if (node.matches('option')) report.checked = node.selected
      else {
        const state = node.getAttribute('aria-checked') ?? node.getAttribute('aria-selected')
        if (state === 'true' || state === 'false') report.checked = state === 'true'
      }
      return report
    }
    if (phase === 'read') {
      const value = node.matches('input,textarea,select') ? node.value : node.innerText ?? node.textContent
      return {code:'OK',count:1,rule,value}
    }
    return describe(node,spec.intent,rule)
  }

  function describe(node,intent,rule) {
    const rect = geometry(node)
    rect.readiness = intents.readiness(node,intent,rect)
    return {code:'OK',count:1,rule,...rect}
  }

  return {pick,resolve,get node(){return current},clear(){current=null}}
})()
