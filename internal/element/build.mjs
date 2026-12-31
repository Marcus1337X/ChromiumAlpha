import { rolldown } from 'rolldown'
import { createHash } from 'node:crypto'
import { readFile } from 'node:fs/promises'

const dir = 'internal/element/'
const build = await rolldown({ input: dir + 'recorder.js' })
const file = dir + 'recorder.gen.js'
const banner = (await readFile(dir + 'upstream/LICENSE', 'utf8')).replaceAll('\r\n', '\n')
await build.write({ file, format: 'iife', minify: true, banner })
await build.close()
console.log('Recorder SHA256', createHash('sha256').update(await readFile(file)).digest('hex'))
