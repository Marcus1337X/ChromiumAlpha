// This content script is only installed in the picker profile. Store offsets
// per tab and navigation entry, without copying URLs, page text or form values.
(() => {
  const key = 'ChromiumAlpha.pickerScroll'
  const entry = () => navigation.currentEntry?.key
  const valid = p => Number.isFinite(p?.x) && Number.isFinite(p?.y)
  let stored
  try { stored = JSON.parse(sessionStorage.getItem(key)) } catch { return }
  let restoring = valid(stored) && stored.id === entry()
  let pane = null

  function save({target}) {
    if (restoring || !entry()) return
    if (target !== document) {
      if (!(target instanceof HTMLElement) || target.matches('input,textarea,[contenteditable]')) return
      pane = target
    }
    const data = {id:entry(), x:scrollX, y:scrollY}
    if (pane?.isConnected) {
      const path = []
      for (let el=pane; el.parentElement; el=el.parentElement)
        path.unshift(Array.prototype.indexOf.call(el.parentElement.children, el))
      data.pane = {path, tag:pane.localName, x:pane.scrollLeft, y:pane.scrollTop}
    }
    try { sessionStorage.setItem(key, JSON.stringify(data)) }
    catch { document.removeEventListener('scroll', save, true) }
  }
  document.addEventListener('scroll', save, {capture:true, passive:true})
  if (!restoring) return

  // Give asynchronously rendered pages time to grow. User input takes priority.
  const controller = new AbortController()
  const {signal} = controller
  function stop() {
    restoring = false
    controller.abort()
  }
  for (const type of ['wheel','pointerdown','keydown','touchstart','pagehide','popstate'])
    addEventListener(type, stop, {capture:true, passive:true, signal})

  function move(el, point) {
    el.scrollTo({left:point.x, top:point.y, behavior:'instant'})
    return Math.abs(el.scrollLeft-point.x)<1 && Math.abs(el.scrollTop-point.y)<1
  }

  addEventListener('DOMContentLoaded', () => {
    const deadline = performance.now() + 8000
    function restore() {
      if (!restoring || stored.id !== entry() || performance.now() > deadline) return stop()
      let done = move(document.scrollingElement, stored)
      const p = stored.pane
      if (valid(p) && Array.isArray(p.path) && p.path.every(Number.isInteger)) {
        const el = p.path.reduce((parent,i) => parent?.children[i], document.documentElement)
        if (el && el.localName === p.tag) pane = el
        done = pane?.isConnected && move(pane,p) && done
      }
      if (done) return stop()
      setTimeout(restore, 150)
    }
    requestAnimationFrame(restore)
  }, {once:true, signal})
})()
