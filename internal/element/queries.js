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

function ariaPredicate(selector, bindings) {
  let name
  let role
  const roleOnly = /^\[role="([^"]*)"\]$/.exec(selector)
  const nameAndRole = /^(.*)\[role="([^"]*)"\]$/.exec(selector)
  if (roleOnly) role = roleOnly[1]
  else if (nameAndRole) [name, role] = [nameAndRole[1], nameAndRole[2]]
  else name = selector

  return node =>
    (name === undefined || bindings.getAccessibleName(node) === name) &&
    (role === undefined || bindings.getAccessibleRole(node) === role)
}

// elements(parent) includes parent itself and descends into open shadow roots.
// Only the candidate can pass resolve's identity and position intersection.
function matchesPath(candidate, path) {
  if (!path.at(-1)(candidate)) return false
  let node = candidate
  for (let i = path.length - 2; i >= 0; i--) {
    while (!path[i](node)) {
      node = node.parentElement ?? node.getRootNode().host
      if (!node) return false
    }
  }
  return true
}

function ariaMatches(root, matches) {
  const results = []
  for (const node of elements(root)) if (matches(node)) results.push(node)
  return results
}

function queryARIA(segments, root, candidate) {
  const bindings = accessibleBindings()
  const path = segments.map(selector => ariaPredicate(selector, bindings))
  if (candidate && matchesPath(candidate, path)) return [candidate]
  // A miss still requires the full query to distinguish absence from conflict.
  let roots = [root]
  for (const matches of path) {
    roots = roots.flatMap(parent => ariaMatches(parent, matches))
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
