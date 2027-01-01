// Runs in the selected frame's isolated world. Probing never changes focus or scroll.
globalThis.intents ??= (() => {
  const controls = 'button,a[href],input,textarea,select,summary,[contenteditable=true],[role=button],[role=link],[role=checkbox],[role=menuitem],[role=switch],[tabindex],[onclick]'
  const editing = intent => intent === 'input' || intent === 'clear'
  const clicking = intent => ['click','doubleClick','rightClick'].includes(intent)
  const scrolling = intent => intent.startsWith('scroll') || intent.startsWith('pageScroll')
  const observing = intent => intent === 'appear' || intent === 'gone'
  function editable(n) {
    if (!n || n.readOnly || n.matches(':disabled,[aria-readonly=true]')) return false
    return n.isContentEditable || n.localName === 'textarea' ||
      (n.localName === 'input' && ['text','search','url','tel','email','password','number'].includes(n.type))
  }
  function scrollable(n,intent) {
    const horizontal = /Left$|Right$/.test(intent)
    const overflow = horizontal ? getComputedStyle(n).overflowX : getComputedStyle(n).overflowY
    if (n !== document.scrollingElement && !/^(auto|scroll|overlay)$/.test(overflow)) return false
    const offset = horizontal ? n.scrollLeft : n.scrollTop
    const end = horizontal ? n.scrollWidth-n.clientWidth : n.scrollHeight-n.clientHeight
    return /Left$|Up$/.test(intent) ? offset > 0 : offset < end
  }
  function target(hit,intent,groups) {
    if (!hit || hit.matches('canvas,iframe,frame,object,embed')) return hit
    if (intent.startsWith('pageScroll')) return document.scrollingElement
    if (!editing(intent) && !clicking(intent) && !scrolling(intent)) return hit
    let n = hit
    for (let i=0; n && i<12; i++,n=n.parentElement) {
      if (scrolling(intent)) {
        if (scrollable(n,intent)) return n
      } else if (editing(intent)) {
        if (n.localName === 'label') return editable(n.control) ? n.control : null
        if (n.isContentEditable && n.parentElement?.isContentEditable) continue
        if (editable(n)) return n
        if (n.matches(controls)) return null
      } else if (n.matches(controls)) return n
      if (n.matches(groups)) break
    }
    return clicking(intent) ? hit : null
  }
  function readiness(n,intent,rect) {
    if (observing(intent)) return 'OK'
    if (!n.isConnected || document.hidden || !rect.visible || !rect.viewport ||
        n.closest('[inert],[aria-disabled=true]') || n.matches(':disabled') ||
        (editing(intent) && !editable(n)) || (scrolling(intent) && !scrollable(n,intent)) ||
        n.getAnimations().some(a => a.playState === 'running' && a.effect.getTiming().iterations !== Infinity)) return 'NOT_READY'
    const hit = n.getRootNode().elementFromPoint(rect.x,rect.y)
    if (!hit || !n.contains(hit) || !roots.topAt(hit,rect.x,rect.y)) return 'BLOCKED'
    if (clicking(intent) && n.shadowRoot) {
      const inner = n.shadowRoot.elementFromPoint(rect.x,rect.y)
      if (inner?.closest(controls)) return 'BLOCKED'
    }
    if (scrolling(intent)) {
      for (let p=hit; p && p!==n; p=p.parentElement) if (scrollable(p,intent)) return 'BLOCKED'
    } else if (clicking(intent) || editing(intent)) {
      for (let p=hit; p && p!==n; p=p.parentElement) if (p.matches(controls)) return 'BLOCKED'
    }
    return 'OK'
  }
  function activeEditor(n) {
    if (!n?.isConnected || !editable(n) || document.hidden) return false
    for (let el=n; el; el=el.getRootNode().host) {
      if (el.getRootNode().activeElement !== el) return false
    }
    return true
  }
  function focused(n) {
    return document.hasFocus() && activeEditor(n)
  }
  function selectContents(n) {
    if (!focused(n)) return false
    if (n.isContentEditable) {
      const range = document.createRange()
      range.selectNodeContents(n)
      const selection = getSelection()
      selection.removeAllRanges()
      selection.addRange(range)
    } else n.select()
    return focused(n)
  }
  return {target,readiness,activeEditor,focused,selectContents,scrolling}
})()
