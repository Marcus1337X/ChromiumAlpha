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
  if (/[{}\r\n]/.test(name)) return '变量名称不能包含花括号或换行'
  if (name !== previous && definitions(flow).some(item => item.name === name)) return '变量名称已存在'
  return ''
}

const token = /\$\{[^{}\r\n]+\}|\$\[[^\[\]\r\n]+\]/g
export const variableToken = name => '${' + name + '}'
export const scriptToken = name => '$[' + name + ']'
export function parts(value) {
  const segments = []
  let offset = 0
  for (const match of value.matchAll(token)) {
    if (match.index > offset) segments.push({ text: value.slice(offset, match.index) })
    segments.push({ text: match[0], type: match[0][1] === '[' ? 'script' : 'variable' })
    offset = match.index + match[0].length
  }
  if (offset && offset < value.length) segments.push({ text: value.slice(offset) })
  return segments
}
const templateFields = ['text', 'url', 'find']
export function rename(flow, previous, name, format = variableToken) {
  if (name === previous) return
  const preset = format === variableToken && flow.presets?.find(item => item.name === previous)
  if (preset) preset.name = name
  for (const node of flow.nodes) {
    if (format === variableToken && node.variable === previous) node.variable = name
    for (const field of templateFields) {
      if (node[field]) node[field] = node[field].replace(token, raw => raw === format(previous) ? format(name) : raw)
    }
  }
}

export function addPreset(flow) {
  const name = nextName(flow, '变量')
  flow.presets ??= []
  flow.presets.push({ name, value: '' })
  return name
}

export function inUse(flow, name, format = variableToken) {
  const reference = format(name)
  return flow.nodes.some(node => (format === variableToken && node.variable === name) ||
    templateFields.some(field => node[field]?.match(token)?.includes(reference)))
}
