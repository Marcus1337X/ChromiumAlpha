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
  return [{ label: '成功', nodes: [] }, { label: '失败', nodes: [] }]
}

// An old success lane continues inline. Preserve the order and IDs of all its steps.
export function migrateRecovery(nodes) {
  for (let i = nodes.length - 1; i >= 0; i--) {
    const node = nodes[i]
    if (!node.branches) continue
    for (const lane of node.branches) migrateRecovery(lane.nodes)
    if (node.failure !== '异常分支') continue
    const [normal, recovery] = node.branches
    nodes.splice(i + 1, 0, ...normal.nodes)
    node.failure = '异常处理'
    node.branches = [{ label: node.failure, nodes: recovery.nodes }]
  }
}
