$ErrorActionPreference = 'Stop'
$version = '159.0.8154.112'
$dir = Join-Path $env:LOCALAPPDATA "ChromiumAlpha\$version"
$exe = Join-Path $dir 'chrome-win64\chrome.exe'
if ((Test-Path $exe) -and (Get-Item $exe).VersionInfo.ProductVersion -eq $version) { return }

New-Item -ItemType Directory -Path $dir -Force | Out-Null
$zip = Join-Path $dir 'chrome.zip'
curl.exe --fail --location --retry 2 "https://storage.googleapis.com/chrome-for-testing-public/$version/win64/chrome-win64.zip" -o $zip
if ($LASTEXITCODE -ne 0 -or (Get-FileHash $zip).Hash -ne '15213AFBF51B58D415731AD42D53FAC7E2151B534C4325C2B14C5899E9CA9F31') {
  throw 'Chrome for Testing download or SHA-256 check failed.'
}
tar.exe -xf $zip -C $dir
if ($LASTEXITCODE -ne 0 -or (Get-Item $exe).VersionInfo.ProductVersion -ne $version) {
  throw 'Chrome for Testing installation failed.'
}
Remove-Item -LiteralPath $zip
