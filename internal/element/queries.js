import { queryPierceSelectorAll } from './upstream/PierceSelector.ts'
import { textQuerySelectorAll } from './upstream/TextQuerySelector.ts'

function accessibleBindings() {
  const bindings = globalThis.recorderBindings
  if (!bindings?.getAccessibleName || !bindings?.getAccessibleRole) {
    throw new Error('Recorder accessibility bindings are unavailable')
  }
  return bindings
}

function* elements(root) {
  if (root instanceof Element) {
    yield root
    if (root.shadowRoot) yield* elements(root.shadowRoot)
  }
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT)
  while (walker.nextNode()) {
    const node = walker.currentNode
    if (node.shadowRoot) yield* elements(node.shadowRoot)
    yield node
  }
}

function ariaMatches(root, selector, bindings, candidate) {
  let name
  let role
  const roleOnly = /^\[role="([^"]*)"\]$/.exec(selector)
  const nameAndRole = /^(.*)\[role="([^"]*)"\]$/.exec(selector)
  if (roleOnly) role = roleOnly[1]
  else if (nameAndRole) [name, role] = [nameAndRole[1], nameAndRole[2]]
  else name = selector

  const matches = node =>
    (name === undefined || bindings.getAccessibleName(node) === name) &&
    (role === undefined || bindings.getAccessibleRole(node) === role)
  // Only the unique identity match can pass resolve's intersection. A miss
  // still requires the full query to distinguish absence from a conflict.
  if (candidate && matches(candidate)) return [candidate]
  const results = []
  for (const node of elements(root)) if (matches(node)) results.push(node)
  return results
}

function queryARIA(segments, root, candidate) {
  const bindings = accessibleBindings()
  if (segments.length === 1) return ariaMatches(root, segments[0], bindings, candidate)
  let roots = [root]
  for (const selector of segments) {
    roots = roots.flatMap(parent => ariaMatches(parent, selector, bindings))
    if (!roots.length) break
  }
  return [...new Set(roots)]
}

globalThis.queries = {
  all(rule, root = document, candidate) {
    if (!rule || !Array.isArray(rule.segments) || !rule.segments.length) {
      throw new Error('Invalid selector rule')
    }
    if (rule.kind === 'aria') return queryARIA(rule.segments, root, candidate)
    if (rule.kind === 'text') {
      if (rule.segments.length !== 1) throw new Error('Unsupported Text selector path')
      return [...textQuerySelectorAll(root, rule.segments[0])]
    }
    if (rule.kind === 'pierce') {
      return queryPierceSelectorAll(rule.segments.slice())
    }
    throw new Error('Unsupported selector type: ' + rule.kind)
  },
}
