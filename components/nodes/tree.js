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
  return [{ label: '成立', nodes: [] }, { label: '否则', nodes: [] }]
}

export function addSecondary(node, id) {
  const check = checks.find(item => item.name === node.name)
  node.secondary = false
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
  if (node.secondary === undefined) return lane.next
  return lane === node.branches[1] && !lane.nodes.some(step => step.secondary) ? -1 : 0
}

// Resolve the final fallback after removing unused editor slots.
function executionSteps(nodes) {
  return nodes.filter(node => !node.secondary || !unusedDecision(node)).map(node => {
    if (!node.branches) return node
    const branches = node.branches.map(lane => ({ ...lane, nodes: executionSteps(lane.nodes) }))
    const result = { ...node, branches }
    for (const lane of branches) lane.next = decisionExit(result, lane)
    return result
  })
}

export function executionJSON(nodes) {
  return JSON.stringify(executionSteps(nodes))
}
