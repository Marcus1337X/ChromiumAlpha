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
    if (loops.includes('列表循环')) names.push('当前内容')
    return names.map(name => ({ name, builtin: true }))
  }
  return []
}
