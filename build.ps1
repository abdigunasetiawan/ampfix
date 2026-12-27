$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $go = if (Test-Path .tools/go/bin/go.exe) { (Resolve-Path .tools/go/bin/go.exe).Path } else { (Get-Command go.exe).Source }
    if ((& $go env GOOS) -ne 'windows' -or (& $go env GOARCH) -ne 'amd64') { throw 'Build requires Windows x64' }
    $out = New-Item -Type Directory -Force release
    $web = New-Item -Type Directory -Force website/public/downloads
    $exe = Join-Path $out ampfix.exe
    Push-Location cli
    try {
        & $go test ./...
        if ($LASTEXITCODE) {throw 'Tests failed'}
        & $go build -trimpath -ldflags '-s -w' -o $exe .
        if ($LASTEXITCODE) {throw 'Build failed'}
    } finally {Pop-Location}
    Copy-Item START.txt $out
    $file = Join-Path $web 'ampfix-windows-amd64.zip'
    Compress-Archive -Path $exe,release/START.txt -DestinationPath $file -Force
    $sum = (Get-FileHash $file).Hash.ToLowerInvariant()
    "$sum  ampfix-windows-amd64.zip" | Set-Content "$file.sha256" -Encoding ascii
    Write-Output $sum
} finally {Pop-Location}
