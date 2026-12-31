// Evaluated only in the isolated world. The original value never leaves the renderer.
function(request) {
  const node = this
  const {mode,text} = request
  let lost = false
  const lose = () => { lost = true }
  const active = () => {
    if (lost || document.hidden || !node.isConnected || !document.hasFocus() ||
        node.matches(':disabled') || node.closest('[inert],[aria-disabled=true]')) return false
    if (mode !== 'keys') return intents.focused(node)
    for (let el=node; el; el=el.getRootNode().host) {
      if (el.getRootNode().activeElement !== el) return false
    }
    return true
  }
  function read() {
    if (!node.isContentEditable) {
      if (typeof node.selectionStart !== 'number' || typeof node.selectionEnd !== 'number') return null
      return {value:node.value,start:node.selectionStart,end:node.selectionEnd}
    }
    // DOM range offsets and JS slices both count UTF-16 units. Reject ambiguous rich text.
    const selection = getSelection()
    if (!selection || selection.rangeCount !== 1) return null
    const range = selection.getRangeAt(0)
    if (!node.contains(range.commonAncestorContainer)) return null
    const prefix = document.createRange()
    prefix.selectNodeContents(node)
    prefix.setEnd(range.startContainer,range.startOffset)
    const start = prefix.toString().length
    if (node.querySelector('img,video,iframe,[contenteditable=false]') ||
        (node.innerText !== node.textContent && !(node.textContent === '' && node.innerHTML === '<br>'))) return null
    return {value:node.textContent,start,end:start+range.toString().length}
  }
  if (!active()) return {error:'FOCUS'}
  let state,expected
  if (mode !== 'keys') {
    state = read()
    if (!state) return {error:'UNREADABLE'}
    expected = mode === 'clear' ? '' : state.value.slice(0,state.start) + text + state.value.slice(state.end)
    if (mode === 'input' && node.maxLength >= 0 && expected.length > node.maxLength) return {error:'LIMIT'}
  }
  const clusters = mode === 'input' ?
    Array.from(new Intl.Segmenter('und',{granularity:'grapheme'}).segment(text),part=>part.segment) : []
  node.addEventListener('blur',lose,true)
  document.addEventListener('visibilitychange',lose)
  globalThis.keyboardGuard = (phase,cluster) => {
    if (phase === 'close') {
      node.removeEventListener('blur',lose,true)
      document.removeEventListener('visibilitychange',lose)
      delete globalThis.keyboardGuard
      return 'OK'
    }
    if (!active()) return 'FOCUS'
    if (mode === 'keys') return 'OK'
    if (phase === 'select') {
      if (!intents.selectContents(node)) return 'FOCUS'
      state.start=0
      state.end=state.value.length
    }
    const actual=read()
    if (!actual) return 'UNREADABLE'
    if (phase === 'advance') {
      state.value=state.value.slice(0,state.start)+cluster+state.value.slice(state.end)
      state.start+=cluster.length
      state.end=state.start
    }
    if (actual.value!==state.value || (phase==='finish' && actual.value!==expected)) return 'MISMATCH'
    if (actual.start!==state.start || actual.end!==state.end) return 'SELECTION'
    return 'OK'
  }
  return {clusters}
}
