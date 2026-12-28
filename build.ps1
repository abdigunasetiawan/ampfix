$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $go = if (Test-Path .tools/go/bin/go.exe) { (Resolve-Path .tools/go/bin/go.exe).Path } else { (Get-Command go.exe).Source }
    if ((& $go env GOOS) -ne 'windows' -or (& $go env GOARCH) -ne 'amd64') { throw 'Build requires Windows x64' }
    # Reviewers and AI assistants find the code through SOURCES.md.
    $listed = Get-Content SOURCES.md -Raw
    foreach ($source in Get-ChildItem cli -Recurse -Filter *.go) {
        $name = $source.FullName.Substring($PSScriptRoot.Length + 1).Replace('\', '/')
        if ($name -notlike '*_test.go' -and !$listed.Contains("/main/$name")) { throw "Add $name to SOURCES.md" }
    }
    $out = New-Item -Type Directory -Force release
    $web = New-Item -Type Directory -Force website/public/downloads
    $exe = Join-Path $out ampfix.exe
    Push-Location cli
    try {
        # One package at a time: a menu test runs a stand-in mysqld.exe, which the recovery tests must not see.
        & $go test -p 1 ./...
        if ($LASTEXITCODE) {throw 'Tests failed'}
        & $go build -trimpath -ldflags '-s -w' -o $exe .
        if ($LASTEXITCODE) {throw 'Build failed'}
    } finally {Pop-Location}
    Copy-Item START.txt $out
    Copy-Item LICENSE (Join-Path $out LICENSE.txt)
    $file = Join-Path $web 'ampfix-windows-amd64.zip'
    Compress-Archive -Path $exe,release/START.txt,release/LICENSE.txt -DestinationPath $file -Force
    $sum = (Get-FileHash $file).Hash.ToLowerInvariant()
    "$sum  ampfix-windows-amd64.zip" | Set-Content "$file.sha256" -Encoding ascii
    Write-Output $sum
} finally {Pop-Location}
