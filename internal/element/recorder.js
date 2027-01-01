import { finder } from '@medv/finder'
import { computeCSSSelector } from './upstream/CSSSelector.ts'
import { computeXPath } from './upstream/XPath.ts'
import { computeARIASelector } from './upstream/ARIASelector.ts'
import { computePierceSelector } from './upstream/PierceSelector.ts'
import { computeTextSelector } from './upstream/TextSelector.ts'
import { createTextContent } from './upstream/TextContent.ts'

// SelectorComputer's default attributes, no custom attribute configured.
const attributes = ['data-testid','data-test','data-qa','data-cy','data-test-id','data-qa-id','data-testing']
const revision = 'ce43d32f95704058b19f2a15bc27464838851d38'

globalThis.recorder = {
  revision,
  supplemental(node) {
    if (node.getRootNode() !== document || !document.body?.contains(node)) return []
    const css = finder(node, { attr: () => false, timeoutMs: 50, maxNumberOfPathChecks: 100 })
    return [{kind:'css', order:7, segments:[css]}]
  },
  generate(node) {
    const bindings = globalThis.recorderBindings
    const fields = 'input,textarea,select,[contenteditable]:not([contenteditable="false"])'
    const safeTarget = !node.matches?.(fields) &&
      !node.closest?.('[contenteditable]:not([contenteditable="false"])') &&
      !node.querySelector?.(fields)
    const text = safeTarget ? createTextContent(node).full.trim() : ''
    const sensitiveText = /password|passwd|secret|cookie|token|api[-_]?key|bearer |https?:\/\/|[\w.+-]+@[\w.-]+\.[a-z]{2,}|[a-z0-9_-]{36,}/i
    const safeTextTarget = safeTarget && !sensitiveText.test(text)
    const aria = safeTarget && bindings?.getAccessibleName && bindings?.getAccessibleRole
      ? computeARIASelector(node, bindings)
      : undefined
    const textSelector = safeTextTarget ? computeTextSelector(node) : undefined
    const segments = selector => selector === undefined
      ? undefined
      : Array.isArray(selector) ? selector : [selector]
    return [
      { kind: 'css', order: 0, segments: computeCSSSelector(node, attributes) },
      { kind: 'xpath', order: 1, segments: computeXPath(node, true, attributes) },
      // Supplemental calls use the same upstream algorithms, without the default test keys.
      { kind: 'css', order: 2, segments: computeCSSSelector(node, ['name','aria-label']) },
      { kind: 'xpath', order: 3, segments: computeXPath(node, false) },
      ...(aria === undefined ? [] : [{
        kind: 'aria',
        order: 4,
        segments: segments(aria),
      }]),
      {
        kind: 'pierce',
        order: 5,
        segments: computePierceSelector(node, attributes),
      },
      ...(textSelector === undefined ? [] : [{
        kind: 'text',
        order: 6,
        segments: segments(textSelector),
      }]),
    ].filter(rule => rule.segments?.length)
  },
}
