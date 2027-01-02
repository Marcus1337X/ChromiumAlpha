export function* walk(nodes, loops = []) {
  for (const node of nodes) {
    yield { node, loops }
    if (!node.branches) continue
    const scope = node.type === 'loop' ? [...loops, node.name] : loops
    for (const lane of node.branches) yield* walk(lane.nodes, scope)
  }
}

export function loopNames(flow, target) {
  for (const { node, loops } of walk(flow.nodes)) {
    if (node !== target || !loops.length) continue
    const names = ['循环次数']
    if (loops.at(-1) !== '条件循环') names.push('循环总数')
    if (loops.includes('列表循环')) names.push('当前内容')
    return names.map(name => ({ name, builtin: true }))
  }
  return []
}

// Only later siblings of this node or one of its ancestors are reachable.
export function routeContext(nodes, target, parents = []) {
  for (const [index, node] of nodes.entries()) {
    if (node !== target && !node.branches) continue
    const paths = [nodes.slice(index + 1), ...parents]
    if (node === target) {
      const targets = []
      for (const path of paths) {
        for (const step of path) {
          targets.push(step)
          if (step.type === 'end' || step.type === 'exit') break
        }
      }
      return { depth: parents.length, targets }
    }
    for (const lane of node.branches) {
      const found = routeContext(lane.nodes, target, paths)
      if (found) return found
    }
  }
}

export function stepLabels(nodes) {
  const labels = new Map()
  for (const { node } of walk(nodes)) {
    labels.set(node.id, String(labels.size + 1).padStart(2, '0') + ' · ' + (node.label?.trim() || node.name))
  }
  return labels
}
