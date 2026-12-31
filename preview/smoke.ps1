$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true') { throw 'This desktop test requires GitHub Actions.' }
$state = "$env:LOCALAPPDATA\ChromiumAlpha\flows.json"
if (Test-Path $state) { throw 'Expected an empty test profile.' }

# Keep the probe out of production assets and check the desktop bridge from the WebView.
Set-Content preview-probe.js 'export const value = 1'
@'
import { value } from './preview-probe.js'
const launch = crypto.randomUUID()
async function recordPreview(version) {
  const size = await window.runtime.WindowGetSize()
  await window.go.main.App.Current()
  await window.go.main.App.Save(JSON.stringify({ launch, version, size, mounted: !!document.querySelector('header strong') }))
}
import.meta.hot.accept('./preview-probe.js', module => recordPreview(module.value))
recordPreview(value)
'@ | Add-Content main.js

function Wait-PreviewVersion($version) {
    for ($i = 0; $i -lt 80; $i++) {
        Start-Sleep -Milliseconds 500
        if ($process.HasExited) { throw "Preview exited with code $($process.ExitCode)" }
        if (!(Test-Path $state)) { continue }
        $data = Get-Content $state -Raw | ConvertFrom-Json
        if ($data.version -ne $version) { continue }
        Write-Host ($data | ConvertTo-Json -Compress)
        if (!$data.mounted -or $data.size.w -ne 1080 -or $data.size.h -ne 720) { throw 'Unexpected window size or missing Vue app' }
        return $data.launch
    }
    throw "Timed out waiting for Vite update $version"
}

$process = Start-Process powershell.exe -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File preview\preview.ps1 start' -PassThru -WindowStyle Hidden -RedirectStandardError "$env:RUNNER_TEMP\preview-errors.log"
try {
    $launch = Wait-PreviewVersion 1
    Set-Content preview-probe.js 'export const value = 2'
    if ((Wait-PreviewVersion 2) -ne $launch) { throw 'Page reloaded instead of applying HMR' }
} finally {
    & ./preview/preview.ps1 stop
    if (!$process.WaitForExit(15000)) { throw 'Preview did not close' }
    Get-Content "$env:RUNNER_TEMP\preview-errors.log"
    Get-ChildItem "$env:LOCALAPPDATA\VitePreview" -File -Recurse | Get-Content
}
