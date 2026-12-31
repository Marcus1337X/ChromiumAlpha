import { rolldown } from 'rolldown'
import { createHash } from 'node:crypto'
import { readFile, writeFile } from 'node:fs/promises'

const dir = 'internal/element/'
const build = await rolldown({ input: dir + 'recorder.js' })
const file = dir + 'recorder.gen.js'
const banner = (await readFile(dir + 'upstream/LICENSE', 'utf8')).replaceAll('\r\n', '\n')
const { output } = await build.generate({ format: 'iife', minify: true })
await build.close()
// Prepend after minification so the binary retains Chromium's redistribution notice.
await writeFile(file, banner + '\n' + output[0].code)
console.log('Recorder SHA256', createHash('sha256').update(await readFile(file)).digest('hex'))
