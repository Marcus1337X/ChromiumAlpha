$ErrorActionPreference = 'Stop'
$file = 'python-3.14.10-embed-amd64.zip'
$path = Join-Path $PSScriptRoot $file
if (!(Test-Path -LiteralPath $path)) {
    Invoke-WebRequest "https://www.python.org/ftp/python/3.14.10/$file" -OutFile $path
}
if ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ne '90905e64a840557d8c1bc4f5b74db3d7ee85e3ffb217611cac1c7813acea4159') {
    throw 'Embedded Python package checksum mismatch'
}
