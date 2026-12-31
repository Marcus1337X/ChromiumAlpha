param([ValidateSet('start','stop')][string]$Action)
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

function Get-FreeLoopbackPort {
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
    $listener.Start()
    try { return $listener.LocalEndpoint.Port } finally { $listener.Stop() }
}

$logDir = "$env:LOCALAPPDATA\VitePreview\$id"
try {
    New-Item -ItemType Directory -Force -Path $logDir | Out-Null
    if (Get-Process -Name ChromiumAlpha -ErrorAction SilentlyContinue) {
        throw '正式版正在运行。为保护当前流程，请先关闭正式版，再启动预览。'
    }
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
        cmd.exe /d /c "npm.cmd ci --include=dev --no-fund --no-audit 2>&1" > "$logDir\npm.log"
        if ($LASTEXITCODE) { throw "依赖安装失败，请查看 $logDir\npm.log" }
    }
    if (!$env:GITHUB_ACTIONS) { & "$PSScriptRoot\backend.ps1" }
    & .\install-chrome.ps1
    if ($stop.WaitOne(0)) { return }

    $port = Get-FreeLoopbackPort
    $info = [Diagnostics.ProcessStartInfo]::new($node.Source, "preview/server.js $port")
    $info.WorkingDirectory = $PWD.Path
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $server = [Diagnostics.Process]::Start($info)
    $errors = $server.StandardError.ReadToEndAsync()
    $url = $server.StandardOutput.ReadLine()
    if ($url -ne "http://127.0.0.1:$port/") { throw 'Vite 启动失败，请检查预览日志。' }
    if ($stop.WaitOne(0)) { return }

    $env:frontenddevserverurl = $url
    $env:devserver = "127.0.0.1:$(Get-FreeLoopbackPort)"
    $app = Start-Process -FilePath "$PWD\build\bin\ChromiumAlphaPreview.exe" -PassThru
    while (!$stop.WaitOne(250)) {
        if ($app.HasExited) {
            if ($app.ExitCode) { throw "预览客户端异常退出，退出码 $($app.ExitCode)" }
            break
        }
        if ($server.HasExited) { throw 'Vite 意外退出，请检查预览日志。' }
    }
} catch {
    $failure = $_.Exception.Message
} finally {
    if ($app -and !$app.HasExited) {
        $app.Refresh()
        [void]$app.CloseMainWindow()
        [void]$app.WaitForExit(10000)
    }
    if ($server) {
        if (!$server.HasExited) {
            $server.StandardInput.Close()
            if (!$server.WaitForExit(5000)) { $server.Kill() }
        }
        Set-Content -LiteralPath "$logDir\vite.log" -Value $errors.Result -Encoding UTF8
    }
    $stop.Dispose()
}
if ($failure) {
    Set-Content -LiteralPath "$logDir\error.txt" -Value $failure -Encoding UTF8
    if ($env:GITHUB_ACTIONS) { throw $failure }
    (New-Object -ComObject WScript.Shell).Popup($failure, 0, '实时预览', 16)
}
