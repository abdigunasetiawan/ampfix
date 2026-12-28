# Builds release/ampfix.exe and the ZIP. The same code always gives the same ZIP.
$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
$settings = @{
    # Exactly the Go version in cli/go.mod. Go downloads it when needed.
    GOTOOLCHAIN = [regex]::Match([IO.File]::ReadAllText("$PSScriptRoot/cli/go.mod"), '(?m)^toolchain (\S+)').Groups[1].Value
    CGO_ENABLED = '0'; GOAMD64 = 'v1'; GOFLAGS = ''; GOEXPERIMENT = ''; GODEBUG = ''
}
$before = @{}
try {
    foreach ($key in $settings.Keys) {
        $before[$key] = [Environment]::GetEnvironmentVariable($key)
        [Environment]::SetEnvironmentVariable($key, $settings[$key])
    }
    $go = if (Test-Path .tools/go/bin/go.exe) { (Resolve-Path .tools/go/bin/go.exe).Path } else { (Get-Command go.exe).Source }
    if ((& $go env GOOS) -ne 'windows' -or (& $go env GOARCH) -ne 'amd64') { throw 'Build requires Windows x64' }
    if ((& $go env GOVERSION) -ne $settings.GOTOOLCHAIN) { throw "Build requires $($settings.GOTOOLCHAIN)" }
    # Reviewers and AI assistants find the code through SOURCES.md.
    $listed = Get-Content SOURCES.md -Raw
    foreach ($source in Get-ChildItem cli -Recurse -Filter *.go) {
        $name = $source.FullName.Substring($PSScriptRoot.Length + 1).Replace('\', '/')
        if ($name -notlike '*_test.go' -and !$listed.Contains("/$name")) { throw "Add $name to SOURCES.md" }
    }
    $out = (New-Item -Type Directory -Force release).FullName
    $web = (New-Item -Type Directory -Force website/public/downloads).FullName
    $exe = Join-Path $out ampfix.exe
    $file = Join-Path $web 'ampfix-windows-amd64.zip'
    # Windows line endings, however Git checked the files out.
    foreach ($pair in @(@('START.txt', 'START.txt'), @('LICENSE', 'LICENSE.txt'))) {
        $text = [IO.File]::ReadAllText((Join-Path $PSScriptRoot $pair[0])) -replace "`r?`n", "`r`n"
        [IO.File]::WriteAllText((Join-Path $out $pair[1]), $text)
    }
    Push-Location cli
    try {
        # One package at a time: a menu test runs a stand-in mysqld.exe, which the recovery tests must not see.
        & $go test -p 1 ./...
        if ($LASTEXITCODE) {throw 'Tests failed'}
        & $go build -trimpath -buildvcs=false -ldflags '-s -w -buildid=' -o $exe .
        if ($LASTEXITCODE) {throw 'Build failed'}
        & $go run ./internal/pack $file $exe (Join-Path $out START.txt) (Join-Path $out LICENSE.txt)
        if ($LASTEXITCODE) {throw 'Packing failed'}
    } finally {Pop-Location}
    $sum = (Get-FileHash $file).Hash.ToLowerInvariant()
    "$sum  ampfix-windows-amd64.zip" | Set-Content "$file.sha256" -Encoding ascii
    Write-Output $sum
} finally {
    foreach ($key in $before.Keys) { [Environment]::SetEnvironmentVariable($key, $before[$key]) }
    Pop-Location
}
