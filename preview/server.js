import { createServer } from 'vite'

// The WebView serves modules from wails.localhost. Connect HMR directly to Vite.
const port = Number(process.argv[2])
const server = await createServer({
  logLevel: 'error',
  server: { host: '127.0.0.1', port, strictPort: true, ws: { host: '127.0.0.1', clientPort: port } },
})
await server.listen()
console.log(server.resolvedUrls.local[0])
process.stdin.resume()
process.stdin.on('end', async () => {
  await server.close()
  process.exit(0)
})
