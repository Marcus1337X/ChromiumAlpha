// CI only. Read Chrome's own bundled DevTools recording client, never the app adapter.
// Chrome for Testing 159.0.8154.112, Windows x64, DataPack v5.
import {readFileSync} from 'node:fs'
import {dirname, join} from 'node:path'
import {brotliDecompressSync} from 'node:zlib'
import {createHash} from 'node:crypto'

const pak = readFileSync(join(dirname(process.env.CHROME_TEST_EXE), 'resources.pak'))
if (pak.readUInt32LE(0) !== 5) throw Error('Unexpected Chrome resource format')
const digest = '9dbbc053d8b6fd141946e99b102d8aa860a2dcde507c14b38b7ae382720ea115'
for (let i = 0; i < pak.readUInt16LE(8); i++) {
  const entry = 12 + 6*i
  if (pak.readUInt16LE(entry) !== 53069) continue
  const resource = pak.subarray(pak.readUInt32LE(entry+2),pak.readUInt32LE(entry+8))
  const script = brotliDecompressSync(resource.subarray(8))
  if (createHash('sha256').update(script).digest('hex') !== digest) throw Error('Review changed DevTools Recorder before use')
  process.stdout.write(script)
  break
}
