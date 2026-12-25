# unlock-user.ps1 - opens a locked sign-in on the live server from this laptop.
#
# For the one case the app cannot serve: nobody else can sign in to press
# Users > Unlock (item 655.4). It asks three questions, then runs the live
# server's own -unlock-user command over ssh, which writes the audit log.
#
#   pwsh scripts/unlock-user.ps1
#   pwsh scripts/unlock-user.ps1 -Client app -User admin -Do 1
param(
    [string]$Client,
    [string]$User,
    [ValidateSet('', '1', '2', '3', '4')][string]$Do = ''
)
$ErrorActionPreference = 'Stop'
$cfg = Get-Content -Raw (Join-Path $PSScriptRoot '..\release\config.json') | ConvertFrom-Json

if (-not $Client) { $Client = Read-Host 'Client (Enter = app)' }
if (-not $Client -or $Client -eq 'app') { $Client = 'default' }
if (-not $User) { $User = Read-Host 'User name (Enter = admin)' }
if (-not $User) { $User = 'admin' }
if (-not $Do) {
    Write-Host '1  Locked, password known'
    Write-Host '2  Forgot the password'
    Write-Host '3  Lost the phone (two-factor)'
    Write-Host '4  Forgot the password and lost the phone'
    $Do = Read-Host 'Which (Enter = 1)'
    if (-not $Do) { $Do = '1' }
}
# These go into a command line on the server, so only plain characters pass.
foreach ($v in $Client, $User) { if ($v -notmatch '^[A-Za-z0-9_][A-Za-z0-9_.@+-]*$') { throw "not a client or user name: $v" } }
if ($Do -notin '1', '2', '3', '4') { throw "choose 1, 2, 3 or 4" }
$by = 'laptop-' + ($env:USERNAME -replace '[^A-Za-z0-9_.-]', '')

$flags = "-unlock-user $User -tenant $Client -by $by"
if ($Do -in '2', '4') { $flags += ' -new-password' }
if ($Do -in '3', '4') { $flags += ' -reset-2fa' }
# systemd-run reads erp.env the way the service does; a shell does not.
$rd = $cfg.remoteDir
$out = @(& ssh -o ConnectTimeout=20 $cfg.target "systemd-run --quiet --pipe --wait --collect -p User=erp -p WorkingDirectory=$rd -p EnvironmentFile=/etc/erp/erp.env $rd/erp-server $flags" 2>&1 | ForEach-Object { "$_" })
$code = $LASTEXITCODE
if ($out -match 'flag provided but not defined') { throw 'the live server is older than this command - deploy the release that has it first' }
$out | Where-Object { $_ -match 'is unlocked|^One-time password|^Two-factor|^not done' } | ForEach-Object { Write-Host $_ -ForegroundColor $(if ($code) { 'Red' } else { 'Green' }) }
if ($code) {
    if (-not ($out -match '^not done')) { $out | Select-Object -Last 5 | ForEach-Object { Write-Host $_ } }
    exit 1
}
if ($Do -in '2', '4') { Write-Host 'Sign in with it now; you choose your own password next.' }
