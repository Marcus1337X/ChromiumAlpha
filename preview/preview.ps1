param([string]$Action)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path $PSScriptRoot)
$hash = [Security.Cryptography.SHA256]::Create().ComputeHash(
    [Text.Encoding]::UTF8.GetBytes($PWD.Path.ToLowerInvariant()))
$id = [BitConverter]::ToString($hash, 0, 8).Replace('-', '')
$created = $false
$stop = [Threading.EventWaitHandle]::new($false, 'ManualReset', "Local\VitePreview-$id", [ref]$created)
if ($Action -eq 'stop') {
    [void]$stop.Set()
    return
}
if (!$created) { return }

$profilePath = "$env:LOCALAPPDATA\VitePreview\$id"
$log = "$profilePath\preview.log"
try {
    New-Item -ItemType Directory -Force -Path $profilePath | Out-Null
    $edge = @(${env:ProgramFiles(x86)}, $env:ProgramFiles, $env:LOCALAPPDATA) |
        ForEach-Object { "$_\Microsoft\Edge\Application\msedge.exe" } |
        Where-Object { Test-Path -LiteralPath $_ } | Select-Object -First 1
    if (!$edge) { throw '未找到 Microsoft Edge。' }
    $node = Get-Command node.exe -ErrorAction SilentlyContinue
    if (!$node -or !(Get-Command npm.cmd -ErrorAction SilentlyContinue)) {
        throw '请安装包含 npm 的 Node.js 22.12 或更高版本。'
    }
    $version = [version](node.exe -p 'process.versions.node')
    if ($version -lt [version]'22.12.0' -and !($version.Major -eq 20 -and $version.Minor -ge 19)) {
        throw '请升级到 Node.js 22.12 或更高版本。'
    }
    node.exe -e "Promise.all(['vite', 'vue', '@vitejs/plugin-vue'].map(name => import(name))).catch(() => process.exit(1))"
    if ($LASTEXITCODE) {
        cmd.exe /d /c "npm.cmd install --include=dev --no-fund --no-audit 2>&1" > $log
        if ($LASTEXITCODE) { throw "依赖安装失败，请查看 $log" }
    }
    if ($stop.WaitOne(0)) { return }

    $info = [Diagnostics.ProcessStartInfo]::new($node.Source, 'preview/server.js')
    $info.WorkingDirectory = $PWD.Path
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $server = [Diagnostics.Process]::Start($info)
    $errors = $server.StandardError.ReadToEndAsync()
    $url = $server.StandardOutput.ReadLine()
    if (!$url) { throw $errors.Result }
    Add-Type -Path "$PSScriptRoot\PreviewWindow.cs" -ReferencedAssemblies System.Drawing,System.Windows.Forms
    if ($stop.WaitOne(0)) { return }
    $browser = Start-Process -FilePath $edge -ArgumentList @(
        "--user-data-dir=`"$profilePath`"", "--app=$url", '--no-first-run',
        '--force-device-scale-factor=1', '--no-default-browser-check', '--disable-background-mode'
    ) -PassThru
    $line = $server.StandardOutput.ReadLineAsync()
    while (!$stop.WaitOne(20)) {
        if ($browser.HasExited) { break }
        if ($server.HasExited) { throw "Vite 意外退出。$($errors.Result)" }
        if ($window) { $window.UpdateFrame() }
        if (!$line.IsCompleted) { continue }
        $command = $line.Result
        $line = $server.StandardOutput.ReadLineAsync()
        if (!$window) {
            $browser.Refresh()
            $window = [PreviewWindow]::new($browser.MainWindowHandle)
        }
        if ($command -eq 'close') { break }
        switch ($command) {
            'minimize' { $window.Minimize() }
            'drag' { $window.Drag() }
            'toggle' { $window.Toggle() }
        }
        if ($command -in 'state','toggle') {
            $state = if ($window.Maximized) { 'maximized' } else { 'normal' }
            $server.StandardInput.WriteLine($state)
        }
    }
} catch {
    $failure = $_.Exception.Message
} finally {
    if ($browser -and !$browser.HasExited) {
        [void]$browser.CloseMainWindow()
        [void]$browser.WaitForExit(5000)
    }
    if ($server -and !$server.HasExited) {
        $server.StandardInput.Close()
        if (!$server.WaitForExit(5000)) { $server.Kill() }
    }
    $stop.Dispose()
}
if ($failure) {
    Set-Content -LiteralPath "$profilePath\error.txt" -Value $failure -Encoding UTF8
    (New-Object -ComObject WScript.Shell).Popup($failure, 0, '实时预览', 16)
}
