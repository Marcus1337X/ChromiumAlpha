import { createInterface } from 'node:readline'
import { createServer } from 'vite'

const server = await createServer({ logLevel: 'error' })
const actions = new Set(['state', 'drag', 'minimize', 'toggle', 'close'])
server.ws.on('alpha:window', action => {
  if (actions.has(action)) console.log(action)
})
await server.listen()
console.log(server.resolvedUrls.local[0])

// Only exchange window commands and state with the parent process.
const input = createInterface({ input: process.stdin })
input.on('line', state => server.ws.send('alpha:state', state === 'maximized'))
input.on('close', async () => {
  await server.close()
  process.exit(0)
})
