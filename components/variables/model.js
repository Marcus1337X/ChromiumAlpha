export function definitions(flow) {
  const presets = (flow.presets ?? []).map(preset => ({ name: preset.name, preset }))
  const outputs = flow.nodes.filter(node => node.output).map(node => ({ name: node.variable, node }))
  return [...presets, ...outputs]
}

export function nextName(flow, prefix) {
  const taken = new Set(definitions(flow).map(item => item.name))
  let n = 1
  for (;;) {
    const name = prefix + String(n++).padStart(2, '0')
    if (!taken.has(name) && !inUse(flow, name)) return name
  }
}

export function nameError(flow, name, previous) {
  if (!name) return '请输入变量名称'
  if (name.startsWith('脚本:')) return '变量名称不能以「脚本:」开头'
  if (/[{}\r\n]/.test(name)) return '变量名称不能包含花括号或换行'
  if (name !== previous && definitions(flow).some(item => item.name === name)) return '变量名称已存在'
  return ''
}

const token = /\{\{([^{}\r\n]+)\}\}/g
const templateFields = ['text', 'url', 'find']
export function rename(flow, previous, name) {
  if (name === previous) return
  const preset = flow.presets?.find(item => item.name === previous)
  if (preset) preset.name = name
  for (const node of flow.nodes) {
    if (node.variable === previous) node.variable = name
    for (const field of templateFields) {
      if (node[field]) node[field] = node[field].replace(token, (raw, key) => key === previous ? '{{' + name + '}}' : raw)
    }
  }
}

export function addPreset(flow) {
  const name = nextName(flow, '变量')
  flow.presets ??= []
  flow.presets.push({ name, value: '' })
  return name
}

export function inUse(flow, name) {
  return flow.nodes.some(node => node.variable === name ||
    templateFields.some(field => node[field]?.includes('{{' + name + '}}')))
}
