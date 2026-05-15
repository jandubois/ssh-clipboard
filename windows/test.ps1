# test.ps1 - exercise the ssh-clipboard watcher in both directions.
# Run on Windows after starting ssh-clipboard.exe. Exits 0 on success,
# 1 on the first failure.

$ErrorActionPreference = 'Stop'

$dir     = Join-Path $env:USERPROFILE '.clipboard'
$inPath  = Join-Path $dir 'in.txt'
$outPath = Join-Path $dir 'out.txt'

if (-not (Test-Path $dir)) {
    Write-Host "FAIL: $dir does not exist - start ssh-clipboard.exe first"
    exit 1
}

$utf8     = [System.Text.UTF8Encoding]::new($false)
$slackMs  = 600  # poll runs every 250 ms; allow two ticks of slack

function Write-Utf8($path, $content) {
    [System.IO.File]::WriteAllText($path, $content, $utf8)
}

function Read-Utf8($path) {
    [System.IO.File]::ReadAllText($path, $utf8)
}

# Test 1: writing in.txt should update the clipboard.
$probe1 = "in->clip {0}" -f (Get-Random)
Write-Host "test 1: writing '$probe1' to in.txt"
Write-Utf8 $inPath $probe1
Start-Sleep -Milliseconds $slackMs
$got = Get-Clipboard -Raw
if ($got -ne $probe1) {
    Write-Host "FAIL: clipboard is '$got', expected '$probe1'"
    exit 1
}
Write-Host "PASS: clipboard updated"

# Test 2: an external clipboard change should land in out.txt.
$probe2 = "clip->out {0}" -f (Get-Random)
Write-Host "test 2: setting clipboard to '$probe2'"
Set-Clipboard -Value $probe2
Start-Sleep -Milliseconds $slackMs
if (-not (Test-Path $outPath)) {
    Write-Host "FAIL: $outPath does not exist"
    exit 1
}
$got = Read-Utf8 $outPath
if ($got -ne $probe2) {
    Write-Host "FAIL: out.txt is '$got', expected '$probe2'"
    exit 1
}
Write-Host "PASS: out.txt updated"

Write-Host "all tests passed"
