export function webAddressError(value) {
  const address = value?.trim()
  if (!address) return '请输入网页地址'
  const short = !/^https?:\/\//i.test(address)
  const url = URL.parse(short ? 'https://' + address : address)
  const invalid = '请输入有效网址，例如 example.com'
  if (!url || /^(?:https?:\/\/)?[\\/]/i.test(address)) return invalid
  if (short) {
    const labels = url.hostname.split('.')
    if (url.username || url.password || labels.length < 2 || labels.includes('')) return invalid
  }
  return ''
}
