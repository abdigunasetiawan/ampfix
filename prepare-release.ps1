# Sets the version everywhere, builds the ZIP and pins its SHA-256 in the launcher.
# Commit the result, then tag it. Example: ./prepare-release.ps1 1.1.2
param([Parameter(Mandatory)][ValidatePattern('^\d+\.\d+\.\d+$')][string]$Version)
$ErrorActionPreference = 'Stop'
function Edit-Text([string]$Path, [hashtable]$Changes) {
    $file = Join-Path $PSScriptRoot $Path
    $text = [IO.File]::ReadAllText($file)
    foreach ($pattern in $Changes.Keys) {
        if (![regex]::IsMatch($text, $pattern)) { throw "Nothing to update in ${Path}: $pattern" }
        $text = [regex]::Replace($text, $pattern, $Changes[$pattern])
    }
    [IO.File]::WriteAllText($file, $text)
}
$number = '\d+\.\d+\.\d+'
Edit-Text 'cli/main.go' @{ "(?<=const version = `")$number" = $Version }
Edit-Text 'START.txt' @{ "(?<=\A.*\| v)$number" = $Version }
Edit-Text 'ROADMAP.md' @{ "(?<=\A# AmpFix )$number" = $Version }
Edit-Text 'README.md' @{ "(?<=(?m)^Versi )$number" = $Version; "(?<=/releases/download/v)$number" = $Version }
Edit-Text 'SOURCES.md' @{ "(?<=/ampfix/)(main|v$number)(?=/)" = "v$Version" }
Edit-Text 'website/package.json' @{ "(?<=\A\{\s+`"name`": `"website`",\s+`"version`": `")$number" = $Version }
Edit-Text 'website/package-lock.json' @{ "(?<=`"name`": `"website`",\s+`"version`": `")$number" = $Version }
$launcher = 'website/public/run/index.html'
Edit-Text $launcher @{ "(?<=/releases/download/v)$number" = $Version; "(?<=AmpFix )$number(?= \|)" = $Version }
& "$PSScriptRoot/build.ps1"
$sum = (Get-FileHash "$PSScriptRoot/website/public/downloads/ampfix-windows-amd64.zip").Hash.ToLowerInvariant()
Edit-Text $launcher @{ "(?<=expected = ')[0-9a-f]{64}" = $sum }
