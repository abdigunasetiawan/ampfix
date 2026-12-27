#requires -Version 7.2
# Run from PowerShell on Windows. The only inputs from XAMPP are bin and share.
# -FixtureOnly checks that the isolated MariaDB setup works without AmpFix.
param(
    [string]$MySQL = 'C:\xampp\mysql',
    [string]$Executable,
    [switch]$FixtureOnly
)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
if (!$IsWindows) { throw 'This integration test requires Windows named pipes.' }
$repo = Split-Path $PSScriptRoot
$localBefore = $env:LOCALAPPDATA
$base = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
$name = 'AmpFix test ' + [guid]::NewGuid().ToString('N')
$work = (New-Item -Path (Join-Path $base $name) -ItemType Directory).FullName
$root = "$work\XAMPP"
$db = "$root\mysql"
$bin = "$db\bin"
$client = "$bin\mysql.exe"
$stored = "$work\private"
$data = "$db\data"

function New-SyntheticDatabase([string]$path) {
    & "$bin\mysql_install_db.exe" "--datadir=$path" --skip-networking "--socket=fixture$([guid]::NewGuid().ToString('N'))" | Out-Null
    if ($LASTEXITCODE) { throw 'Failed to initialize a synthetic database.' }
}

function Invoke-IsolatedServer([string]$path, [scriptblock]$test, [switch]$SelfShutdown) {
    $socket = 'ampfixtest' + [guid]::NewGuid().ToString('N')
    $conn = @('--no-defaults', '--protocol=PIPE', "--socket=$socket", '--user=root')
    $log = "$work\$socket.log"
    $params = @(
        '--no-defaults', "--basedir=$db", "--datadir=$path", "--tmpdir=$work",
        "--pid-file=$work\$socket.pid", "--log-error=$log", '--skip-networking',
        '--enable-named-pipe', "--socket=$socket", '--skip-slave-start',
        '--event-scheduler=OFF', '--skip-symbolic-links', '--skip-log-bin',
        "--plugin-dir=$work\empty", "--secure-file-priv=$work\empty", '--innodb-buffer-pool-size=32M'
    )
    $quoted = $params | ForEach-Object { '"' + $_ + '"' }
    $server = Start-Process -FilePath "$bin\mysqld.exe" -ArgumentList $quoted -PassThru -WindowStyle Hidden -WorkingDirectory $work -RedirectStandardOutput "$work\$socket.out" -RedirectStandardError "$work\$socket.err"
    try {
        $ready = $false
        for ($i = 0; $i -lt 60 -and !$server.HasExited; $i++) {
            Start-Sleep -Milliseconds 200
            & $client @conn -e 'SELECT 1' 2>$null | Out-Null
            if (!$LASTEXITCODE) { $ready = $true; break }
        }
        if (!$ready) { throw "Synthetic server failed to start. $(Get-Content $log -Tail 8)" }
        & $test
    } finally {
        if (!$server.HasExited) {
            if (!$SelfShutdown) { & $client @conn -e 'SHUTDOWN' 2>$null | Out-Null }
            if (!$server.WaitForExit(15000)) {
                $server.Kill()
                $server.WaitForExit()
                throw 'Synthetic server shutdown timed out.'
            }
        }
        $server.Dispose()
    }
}

function Get-FileInventory {
    Get-ChildItem -LiteralPath $data -File -Recurse -Force | Sort-Object FullName | ForEach-Object {
        "$($_.FullName) $($_.LastWriteTimeUtc.Ticks) $((Get-FileHash -LiteralPath $_.FullName).Hash)"
    }
}

function Invoke-RecoveryCheck([string]$label, [string]$inputLine, [bool]$reject, [switch]$DryRun) {
    $opts = @('mysql','recover','--path',$root,'--lang','en')
    if ($DryRun) { $opts += '--dry-run' }
    $response = $inputLine | & $Executable @opts 2>&1 | Out-String
    if (($LASTEXITCODE -ne 0) -ne $reject) { throw "$label unexpected exit $LASTEXITCODE. $response" }
    if ($label -ne 'export' -and (Get-ChildItem $stored -Force -Recurse -File)) {
        throw "$label created unexpected recovery files. $response"
    }
    if ($label -eq 'export') {
        $file = @(Get-ChildItem $stored -File -Recurse -Filter '*.sql')
        if ($file.Count -ne 1) { throw "Missing or ambiguous SQL output. $response" }
        $hash = (Get-FileHash -LiteralPath $file[0].FullName).Hash
        if ($response -notmatch "SHA-256: $hash" -or !$response.Contains("SQL: $($file[0].FullName)")) {
            throw "CLI path or checksum does not match SQL file. $response"
        }
    }
    Write-Output "PASS $label"
}

try {
    New-Item -ItemType Directory -Force $bin, $stored, "$work\empty" | Out-Null
    Copy-Item "$MySQL\bin\*.dll" $bin
    foreach ($item in 'mysql_install_db','mysqld','mysqldump','mysql','mysqladmin') {
        Copy-Item -LiteralPath "$MySQL\bin\$item.exe" -Destination $bin
    }
    Copy-Item -LiteralPath "$MySQL\share" -Destination "$db\share" -Recurse
    if (!$FixtureOnly) {
        if ($Executable) {
            $Executable = (Resolve-Path -LiteralPath $Executable).Path
        } else {
            $Executable = "$work\ampfix.exe"
            $go = if (Test-Path "$repo\.tools\go\bin\go.exe") { "$repo\.tools\go\bin\go.exe" } else { 'go.exe' }
            & $go -C "$repo\cli" build -o $Executable .
            if ($LASTEXITCODE) { throw 'CLI build failed.' }
        }
    }
    $env:LOCALAPPDATA = $stored
    New-SyntheticDatabase $data
    $ini = @('[mysqld]', "basedir=""$db""", "datadir=""$data""", 'port=3306')
    $ini.Replace('\','/') | Set-Content "$bin\my.ini" -Encoding utf8NoBOM
    Invoke-IsolatedServer $data {
        & $client @conn -e @'
CREATE DATABASE campus;
CREATE TABLE campus.students(id INT PRIMARY KEY, payload BLOB) ENGINE=InnoDB;
INSERT INTO campus.students VALUES (1,0xFF001AFF), (2,0xDEADBEEF);
CREATE DATABASE lab;
CREATE TABLE lab.projects(id INT PRIMARY KEY, title VARCHAR(50)) ENGINE=MyISAM;
INSERT INTO lab.projects VALUES(999,'Hello, AmpFix');
'@
        if ($LASTEXITCODE) { throw 'Failed to seed synthetic records.' }
        if (!$FixtureOnly) { Invoke-RecoveryCheck 'refuse active source' 'YES' $true }
    }
    $before = Get-FileInventory
    if ($FixtureOnly) {
        Invoke-IsolatedServer $data {
            & "$bin\mysqldump.exe" @conn "--result-file=$stored\fixture.sql" --quick --hex-blob --skip-lock-tables --databases campus lab
            if ($LASTEXITCODE) { throw 'Fixture export failed.' }
        }
    } else {
        $handle = [IO.File]::Open("$data\ibdata1",'Open','Read','None')
        try { Invoke-RecoveryCheck 'refuse locked ibdata1' 'YES' $true }
        finally { $handle.Dispose() }
        Invoke-RecoveryCheck 'preview' '' $false -DryRun
        Invoke-RecoveryCheck 'cancel' '' $false
        # Leave only the table definition and index for the synthetic MyISAM table.
        $table = "$data\lab\projects.MYD"
        $detached = "$work\detached.MYD"
        Move-Item -LiteralPath $table -Destination $detached
        try {
            $damaged = Get-FileInventory
            Invoke-RecoveryCheck 'refuse partial dump when table data is missing' 'YES' $true
            if (Compare-Object $damaged (Get-FileInventory)) { throw 'Source changed during failed export.' }
        } finally {
            Move-Item -LiteralPath $detached -Destination $table
        }
        Invoke-RecoveryCheck 'export' 'YES' $false
        if (Compare-Object $before (Get-FileInventory)) { throw 'Original names, mtimes or checksums changed.' }
        Write-Output 'PASS original names, mtimes and SHA-256 unchanged'
    }
    $sql = @(Get-ChildItem $stored -Filter '*.sql' -Recurse -File)
    if ($sql.Count -ne 1) { throw "Expected one SQL export, found $($sql.Count)." }
    New-SyntheticDatabase "$work\restored"
    Invoke-IsolatedServer "$work\restored" {
        # Only this harness imports, and only into a new, unrelated test database.
        $source = $sql[0].FullName.Replace('\','/')
        & $client @conn -e "source $source"
        if ($LASTEXITCODE) { throw 'SQL import failed.' }
        $rows = & $client @conn --batch --skip-column-names -e "SELECT CONCAT(id,':',HEX(payload)) FROM campus.students ORDER BY id; SELECT CONCAT(id,':',title) FROM lab.projects;"
        if ($LASTEXITCODE -or ($rows -join '|') -ne '1:FF001AFF|2:DEADBEEF|999:Hello, AmpFix') {
            throw "Restored rows do not match fixture: $rows"
        }
    }
    Write-Output 'PASS SQL import into fresh server, InnoDB binary and MyISAM text records restored'
    if (!$FixtureOnly) {
        # Both the generated SQL and test-only password travel over redirected
        # stdin. The test binary passes it through the same API as the CLI.
        $go = if (Test-Path "$repo\.tools\go\bin\go.exe") { "$repo\.tools\go\bin\go.exe" } else { 'go.exe' }
        & $go -C "$repo\cli" test -c -o "$work\protected.exe" ./internal/recovery
        if ($LASTEXITCODE) { throw 'Failed to build protected fixture test.' }
        $password = ' #;\b"''&' + [guid]::NewGuid().ToString('N') + ' end '
        Invoke-IsolatedServer $data {
            $escaped = $password.Replace("'", "''")
            "SET SESSION sql_mode='NO_BACKSLASH_ESCAPES'; SET PASSWORD = PASSWORD('$escaped'); SHUTDOWN;" | & $client @conn --batch --binary-mode 2>$null
            if ($LASTEXITCODE) { throw 'Cannot prepare protected fixture.' }
        } -SelfShutdown
        $before = Get-FileInventory
        $env:LOCALAPPDATA = (New-Item -ItemType Directory "$work\protected-data").FullName
        $previousTestRoot = $env:AMPFIX_TEST_PROTECTED_ROOT
        try {
            $env:AMPFIX_TEST_PROTECTED_ROOT = $root
            $password | & "$work\protected.exe" '-test.run=^TestProtectedFixture$'
            if ($LASTEXITCODE) { throw 'Protected database test failed.' }
        } finally {
            $env:AMPFIX_TEST_PROTECTED_ROOT = $previousTestRoot
            $password = $null
        }
        if (Compare-Object $before (Get-FileInventory)) { throw 'Protected source changed.' }
        Write-Output 'PASS protected root, wrong password rejection, unchanged source and no credential files'
    }
} finally {
    $env:LOCALAPPDATA = $localBefore
    $target = (Resolve-Path -LiteralPath $work).Path
    if ($target -eq (Join-Path $base $name) -and $name -match '^AmpFix test [a-f0-9]{32}$') {
        Remove-Item -LiteralPath $target -Recurse -Force
    }
}
