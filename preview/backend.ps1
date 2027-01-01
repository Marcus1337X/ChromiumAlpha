$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path $PSScriptRoot)
$repo = 'Marcus1337X/ChromiumAlpha'
$bin = Join-Path $PWD 'build\bin'
$exe = Join-Path $bin 'ChromiumAlphaPreview.exe'
$stamp = Join-Path $bin 'preview.commit'

# Only backend or workflow changes require a new host.
$revision = git log -1 --format=%H -- '*.go' 'internal/element/**' 'internal/browser/start/**' 'internal/scripts/**' go.mod go.sum .github/workflows/preview.yml
if (!$revision) { throw '无法确定预览后端版本。' }
if ((Test-Path $exe) -and (Test-Path $stamp) -and (Get-Content $stamp) -eq $revision) { return }

if (!(Get-Command gh.exe -ErrorAction SilentlyContinue)) { throw '首次下载开发版需要安装并登录 GitHub CLI。' }
$run = gh run list -R $repo --workflow preview.yml --branch main --commit $revision --status success --limit 1 --json databaseId --jq '.[0].databaseId'
if ($LASTEXITCODE -or !$run) { throw "未找到匹配的开发版，请检查 GitHub Actions 构建状态。版本 $revision" }

New-Item -ItemType Directory -Force -Path $bin | Out-Null
$temp = Join-Path $bin ([IO.Path]::GetRandomFileName())
$download = Join-Path $temp 'ChromiumAlphaPreview.exe'
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    gh run download $run -R $repo -n ChromiumAlphaPreview -D $temp
    if ($LASTEXITCODE -or !(Test-Path $download)) { throw 'GitHub Actions 开发版下载失败。' }
    Move-Item -LiteralPath $download -Destination $exe -Force
    Set-Content -LiteralPath $stamp -Value $revision -Encoding ASCII
} finally {
    if (Test-Path $download) { Remove-Item -LiteralPath $download }
    Remove-Item -LiteralPath $temp
}
