import { rolldown } from 'rolldown'
import { createHash } from 'node:crypto'
import { readFile, writeFile } from 'node:fs/promises'

const dir = 'internal/element/'
const bsd = (await readFile(dir + 'upstream/LICENSE', 'utf8')).replaceAll('\r\n', '\n')
const apache = (await readFile(dir + 'upstream/PUPPETEER-LICENSE', 'utf8')).replaceAll('\r\n', '\n')
const finder = (await readFile('node_modules/@medv/finder/LICENSE', 'utf8')).replaceAll('\r\n', '\n')
const apacheComment = apache.split('\n').map(line => '// ' + line).join('\n')

for (const [entry, outputFile, banner] of [
  ['recorder.js', 'recorder.gen.js', bsd + '\n' + apacheComment + '\n/*\n' + finder + '\n*/'],
  ['queries.js', 'queries.gen.js', bsd + '\n' + apacheComment],
]) {
  const build = await rolldown({ input: dir + entry })
  const { output } = await build.generate({ format: 'iife', minify: true })
  await build.close()
  // Prepend licenses after minification so bundled notices are retained.
  const file = dir + outputFile
  await writeFile(file, banner + '\n' + output[0].code)
  console.log(outputFile, 'SHA256', createHash('sha256').update(await readFile(file)).digest('hex'))
}
