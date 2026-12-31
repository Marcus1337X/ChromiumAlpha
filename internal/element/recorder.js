import { computeCSSSelector } from './upstream/CSSSelector.ts'
import { computeXPath } from './upstream/XPath.ts'

// SelectorComputer's default attributes, no custom attribute configured.
const attributes = ['data-testid','data-test','data-qa','data-cy','data-test-id','data-qa-id','data-testing']
const revision = 'ce43d32f95704058b19f2a15bc27464838851d38'

globalThis.recorder = {
  revision,
  generate(node) {
    return [
      { kind: 'css', order: 0, segments: computeCSSSelector(node, attributes) },
      { kind: 'xpath', order: 1, segments: computeXPath(node, true, attributes) },
      // Supplemental calls use the same upstream algorithms, without the default test keys.
      { kind: 'css', order: 2, segments: computeCSSSelector(node, ['name','aria-label']) },
      { kind: 'xpath', order: 3, segments: computeXPath(node, false) },
    ].filter(rule => rule.segments?.length)
  },
}
