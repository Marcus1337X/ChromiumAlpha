// Runs in the selected frame's isolated world. Probing never changes focus or scroll.
globalThis.intents ??= (() => {
  const controls = 'button,a[href],input,textarea,select,summary,[contenteditable=true],[role=tab],[role=option],[role=radio],[role=menuitemcheckbox],[role=menuitemradio],[role=treeitem],[role=button],[role=link],[role=checkbox],[role=menuitem],[role=switch],[tabindex],[onclick]'
  const editing = intent => intent === 'input' || intent === 'clear'
  const clicking = intent => ['click','doubleClick','rightClick'].includes(intent)
  const scrolling = intent => intent.startsWith('scroll') || intent.startsWith('pageScroll')
  const observing = intent => intent === 'appear' || intent === 'gone' || intent === 'read'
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
  // The rendered event path may cross a slot or open shadow boundary.
  function parent(n) {
    if (n.assignedSlot) return n.assignedSlot
    if (n.parentElement) return n.parentElement
    const root = n.getRootNode()
    return root.mode === 'open' ? root.host : null
  }

  function target(hit,intent,groups) {
    if (!hit || hit.matches('canvas,iframe,frame,object,embed')) return hit
    if (intent.startsWith('pageScroll')) return document.scrollingElement
    if (!editing(intent) && !clicking(intent) && !scrolling(intent) && intent !== 'dragStart') return hit
    for (let n=hit; n; n=parent(n)) {
      if (scrolling(intent)) {
        if (scrollable(n,intent)) return n
        continue
      }
      if (editing(intent)) {
        if (n.localName === 'label') return editable(n.control) ? n.control : null
        if (n.isContentEditable && n.parentElement?.isContentEditable) continue
        if (editable(n)) return n
        if (n.matches(controls)) return null
      } else if (intent === 'dragStart') {
        if (n.matches('[draggable=true]')) return n
        if (n.matches('a[href],img,[draggable=false]')) break
      } else if (n.matches(controls)) return n
      if (n.matches(groups)) break
    }
    return clicking(intent) || intent === 'dragStart' ? hit : null
  }

  function hitAt(x,y) {
    let hit = document.elementFromPoint(x,y)
    while (hit?.shadowRoot) {
      const inner = hit.shadowRoot.elementFromPoint(x,y)
      if (!inner || inner === hit) break
      hit = inner
    }
    return hit
  }

  function readiness(n,intent,rect) {
    if (observing(intent)) return 'OK'
    if (!n.isConnected || document.hidden || !rect.visible || !rect.viewport ||
        n.closest('[inert],[aria-disabled=true]') || n.matches(':disabled') ||
        (editing(intent) && !editable(n)) || (scrolling(intent) && !scrollable(n,intent)) ||
        n.getAnimations().some(a => a.playState === 'running' && a.effect.getTiming().iterations !== Infinity)) return 'NOT_READY'
    // Follow the same rendered ancestry as acquisition. Never walk through
    // another control or an unrelated overlay to reach the stored target.
    const hit = hitAt(rect.x,rect.y)
    let reached = false
    for (let p=hit; p; p=parent(p)) {
      if (p.matches('[inert],[aria-disabled=true],:disabled')) return 'NOT_READY'
      if (p === n) reached = true
      if (reached) continue
      if (scrolling(intent) && scrollable(p,intent)) return 'BLOCKED'
      if ((clicking(intent) || editing(intent)) && p.matches(controls)) return 'BLOCKED'
    }
    return reached ? 'OK' : 'BLOCKED'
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
