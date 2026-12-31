import { rolldown } from 'rolldown'
import { createHash } from 'node:crypto'
import { readFile } from 'node:fs/promises'

const dir = 'internal/element/'
const build = await rolldown({ input: dir + 'recorder.js' })
const file = dir + 'recorder.gen.js'
await build.write({ file, format: 'iife', minify: true })
await build.close()
console.log('Recorder SHA256', createHash('sha256').update(await readFile(file)).digest('hex'))
