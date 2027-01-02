import { checks } from './operations.js'

export function* walk(nodes, loops = [], depth = 0) {
  for (const node of nodes) {
    yield { node, loops, depth }
    if (!node.branches) continue
    const scope = node.type === 'loop' ? [...loops, node.name] : loops
    for (const lane of node.branches) yield* walk(lane.nodes, scope, depth + 1)
  }
}

export function loopNames(flow, target) {
  for (const { node, loops } of walk(flow.nodes)) {
    if (node !== target || !loops.length) continue
    const names = ['循环次数']
    if (loops.at(-1) !== '条件循环') names.push('循环总数')
    return names.map(name => ({ name, builtin: true }))
  }
  return []
}

export function nextNodeId(nodes) {
  let id = Date.now()
  for (const { node } of walk(nodes)) id = Math.max(id, node.id + 1)
  return id
}

export function decisionLanes() {
  return [{ label: '成立', nodes: [] }, { label: '不成立', nodes: [] }]
}

export function addSecondary(node, id) {
  const check = checks.find(item => item.name === node.name)
  node.branches[1].nodes.push({
    ...check, id, secondary: true, type: 'check', tone: 'amber',
    wait: '0', text: '', branches: decisionLanes(),
  })
}

export function unusedDecision(node) {
  return !node.element && !node.text && !node.variable && !node.label &&
    !node.branches.some(lane => lane.nodes.length || lane.next)
}

export function decisionExit(node, lane) {
  if (node.type !== 'check') return lane.next
  if (lane === node.branches[0]) return 0
  if (node.secondary) return node.skipOnMiss ? 0 : -1
  return lane.nodes.at(-1)?.secondary ? 0 : -1
}
