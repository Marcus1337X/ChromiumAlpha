const letters = row => [...row].map(letter => 'Key' + letter)
export const rows = [
  ['Escape', ...Array.from({ length: 12 }, (_, i) => 'F' + (i + 1))],
  ['Backquote', ...[...'1234567890'].map(n => 'Digit' + n), 'Minus', 'Equal', 'Backspace'],
  ['Tab', ...letters('QWERTYUIOP'), 'BracketLeft', 'BracketRight', 'Backslash'],
  ['CapsLock', ...letters('ASDFGHJKL'), 'Semicolon', 'Quote', 'Enter'],
  ['ShiftLeft', ...letters('ZXCVBNM'), 'Comma', 'Period', 'Slash', 'ShiftRight'],
  ['ControlLeft', 'MetaLeft', 'AltLeft', 'Space', 'AltRight', 'MetaRight', 'ContextMenu', 'ControlRight'],
]
export const navigation = [
  'PrintScreen', 'ScrollLock', 'Pause', 'Insert', 'Home', 'PageUp',
  'Delete', 'End', 'PageDown', 'ArrowUp', 'ArrowLeft', 'ArrowDown', 'ArrowRight',
]
export const numpad = ['NumLock', ...['Divide','Multiply','Subtract','7','8','9','Add','4','5','6','1','2','3','Enter','0','Decimal'].map(k => 'Numpad' + k)]
const labels = {
  Escape:'Esc', PrintScreen:'PrtSc', ScrollLock:'ScrLk', Insert:'Ins', Delete:'Del',
  PageUp:'PgUp', PageDown:'PgDn', CapsLock:'Caps', Space:'空格', NumLock:'Num',
  Minus:'-', Equal:'=', Backquote:'`', Backslash:'\\', BracketLeft:'[', BracketRight:']',
  Semicolon:';', Quote:"'", Comma:',', Period:'.', Slash:'/', Control:'Ctrl', Meta:'Win',
  NumpadDivide:'/', NumpadMultiply:'*', NumpadSubtract:'-', NumpadAdd:'+', NumpadDecimal:'.',
  Backspace:'退格', ContextMenu:'菜单', ArrowUp:'上', ArrowDown:'下', ArrowLeft:'左', ArrowRight:'右',
}
export const symbols = {
  Backspace:'M7 4h11v12H7L2 10zM10 8l4 4m0-4-4 4',
  ContextMenu:'M4 5h12M4 10h12M4 15h12',
  ArrowUp:'M10 17V3m-6 6 6-6 6 6', ArrowDown:'M10 3v14m-6-6 6 6 6-6',
  ArrowLeft:'M17 10H3m6-6-6 6 6 6', ArrowRight:'M3 10h14m-6-6 6 6-6 6',
  NumpadEnter:'M16 4v8H4m4-4-4 4 4 4',
}
export function keyName(code, full = false) {
  if (labels[code] && !code.startsWith('Numpad')) return labels[code]
  const side = code.match(/^(Control|Shift|Alt|Meta)(Left|Right)$/)
  if (side) return (full && side[2] === 'Right' ? '右 ' : '') + (labels[side[1]] || side[1])
  const prefix = full && code.startsWith('Numpad') ? 'Num ' : ''
  return prefix + (labels[code] || code.replace(/^(Key|Digit|Numpad)/, ''))
}
export function toggleKey(keys, code, multiple) {
  if (keys.includes(code)) return keys.filter(key => key !== code)
  return multiple ? [...keys, code] : [code]
}
