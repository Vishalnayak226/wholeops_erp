#Requires -Version 7
<#
.SYNOPSIS
Records an ask in the three working records without anyone reading them (item 615.2).

.DESCRIPTION
docs/micro_checklist.md (about 0.9 MB) and docs/project_ledger.md (about 1.8 MB) are too big to
open. Reading them to add a few lines cost an AI session 20-30k tokens per ask. This script
writes the lines the rules in AGENTS.md ("Records") ask for, so any tool or person records an ask
in a few short commands. It changes only the lines it names, runs the checklist map after a
tracker change, and prints one line per change. What gets recorded is unchanged.

  pwsh docs/record-ask.ps1 new      -Words "owner's words" -TakenAs "what it means" [-Session name]
  pwsh docs/record-ask.ps1 item     -Ask 616 -Sub "PROC › Purchase orders" -Title "What it does." [-Text "detail"] [-Status Building]
  pwsh docs/record-ask.ps1 status   -Id 616.1 -Status Done [-Note "how it was verified"] [-Tick]
  pwsh docs/record-ask.ps1 status   -Id 616 -Status Done        (the ask's run header)
  pwsh docs/record-ask.ps1 ledger   -Heading '"owner words" - what changed (2026-12-20, ask 616; files)' -Text "- what was built"
  pwsh docs/record-ask.ps1 handover -Text "**2026-12-20 ask 616 (...): Done** (ledger §721). What changed."

-Words gets quotes added unless it already starts with one. -Text may hold several lines; for the
ledger each line becomes a "- " bullet, so don't start a value with "-" (pwsh reads it as a
parameter name).
#>
param(
    [Parameter(Mandatory, Position = 0)][ValidateSet('new', 'item', 'status', 'ledger', 'handover')][string]$Do,
    [string]$Words, [string]$TakenAs, [string]$Session,
    [string]$Ask, [string]$Sub, [string]$Title, [string]$Text,
    [ValidateSet('Not started', 'Building', 'Built, not verified', 'Done', 'Needs decision', 'Blocked')][string]$Status = 'Not started',
    [string]$Id, [string]$Note, [switch]$Tick, [string]$Heading
)
$ErrorActionPreference = 'Stop'
$docs = $PSScriptRoot
$utf8 = [Text.UTF8Encoding]::new($false)
$tracker = Join-Path $docs 'micro_checklist.md'
$archive = Join-Path $docs 'archive/micro_checklist_closed_stages.md'
$ledger = Join-Path $docs 'project_ledger.md'
$handover = Join-Path $docs 'ai_handover.md'

function Read-Lines([string]$path) {
    $list = [Collections.Generic.List[string]]::new([string[]]([IO.File]::ReadAllText($path, $utf8) -split "`n"))
    , $list   # the comma keeps PowerShell from unrolling the list into a fixed array
}
function Save-Lines([string]$path, $lines) { [IO.File]::WriteAllText($path, ($lines -join "`n"), $utf8) }
function Stop-Record([string]$msg) { Write-Output "record-ask: $msg"; exit 1 }
function Update-Map { "$(& pwsh -NoProfile -File (Join-Path $docs 'update-checklist-map.ps1') 2>&1 | Select-Object -Last 1)" }

# The ask's run header: the last "**YYYY-MM-DD - ..." line in the Asks log that names (ask N.
function Find-Header($lines, [string]$n) {
    $log = -1
    for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -match '^## Asks log\s*$') { $log = $i; break } }
    if ($log -lt 0) { Stop-Record 'no "## Asks log" heading in the tracker' }
    for ($i = $lines.Count - 1; $i -gt $log; $i--) {
        if ($lines[$i] -match '^\*\*\d{4}-\d{2}-\d{2} - ' -and $lines[$i] -match "\(asks? $([regex]::Escape($n))[;),\s]") { return $i }
    }
    -1
}

# Replaces the line's last *Status: ...* (or adds one), with an optional note before it.
function Set-Status([string]$line, [string]$st, [string]$why) {
    $new = if ($why) { "$($why.Trim()) *Status: $st*" } else { "*Status: $st*" }
    $m = [regex]::Matches($line, '\*Status: [^*]*\*')
    if (-not $m.Count) { return "$($line.TrimEnd()) $new" }
    $last = $m[$m.Count - 1]
    $line.Substring(0, $last.Index) + $new + $line.Substring($last.Index + $last.Length)
}

switch ($Do) {
    'new' {
        if (-not $Words) { Stop-Record "new needs -Words (the owner's words)" }
        $map = Update-Map
        if ($map -notmatch 'Next ask number: (\d+)') { Stop-Record "could not read the next ask number: $map" }
        $n = $Matches[1]
        $q = if ($Words.TrimStart().StartsWith('"')) { $Words.Trim() } else { '"' + $Words.Trim() + '"' }
        $who = if ($Session) { "ask $n; $Session" } else { "ask $n" }
        $taken = if ($TakenAs) { " Taken as: $($TakenAs.Trim().TrimEnd('.'))." } else { '' }
        $lines = Read-Lines $tracker
        while ($lines.Count -and $lines[$lines.Count - 1].Trim() -eq '') { $lines.RemoveAt($lines.Count - 1) }
        $lines.Add(''); $lines.Add("**$(Get-Date -Format yyyy-MM-dd) - $q** ($who).$taken Items: none yet. *Status: Not started*"); $lines.Add('')
        Save-Lines $tracker $lines
        "ask $n recorded at the end of the Asks log. $(Update-Map)"
    }
    'item' {
        if (-not $Ask -or -not $Sub -or -not $Title) { Stop-Record 'item needs -Ask, -Sub "MOD › Sub-module" and -Title' }
        $lines = Read-Lines $tracker
        $h = -1
        for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i].TrimEnd() -eq "### $Sub") { $h = $i; break } }
        if ($h -lt 0) { Stop-Record "no sub-module '### $Sub'; list them with: grep -n '^### ' docs/micro_checklist.md" }
        $hdr = Find-Header $lines $Ask
        if ($hdr -lt 0) { Stop-Record "no run header for ask $Ask; run 'new' first" }
        $k = 0
        foreach ($f in @($tracker, $archive)) {
            foreach ($m in [regex]::Matches([IO.File]::ReadAllText($f, $utf8), '\*\*' + [regex]::Escape($Ask) + '\.(\d+)\b')) {
                $k = [Math]::Max($k, [int]$m.Groups[1].Value)
            }
        }
        $id = "$Ask.$($k + 1)"
        # The run header lists the item and its sub-module (it sits below every sub-module, so edit it first).
        $hl = $lines[$hdr]
        if ($hl -match 'Items: none yet\.') { $lines[$hdr] = $hl -replace 'Items: none yet\.', "Items: $id ($Sub)." }
        elseif ($hl -match '^(.*Items: .*?)\. (\*Status: [^*]*\*)\s*$') { $lines[$hdr] = "$($Matches[1]), $id ($Sub). $($Matches[2])" }
        else { Write-Output "record-ask: ask $Ask's run header has no 'Items: ... *Status:' part; add $id to it by hand." }
        $end = $h + 1
        while ($end -lt $lines.Count -and $lines[$end] -notmatch '^#{2,3} ') { $end++ }
        $at = $end
        while ($at -gt $h + 1 -and $lines[$at - 1].Trim() -eq '') { $at-- }
        $t = $Title.Trim(); if ($t -notmatch '[.!?]$') { $t += '.' }
        $body = if ($Text) { " $($Text.Trim())" } else { '' }
        $lines.Insert($at, "- [ ] **$id $t** For ask $Ask.$body *Status: $Status*")
        if ($at -eq $h + 1) { $lines.Insert($at, '') }
        Save-Lines $tracker $lines
        "$id added under $Sub. $(Update-Map)"
    }
    'status' {
        if (-not $Id) { Stop-Record 'status needs -Id (an item such as 616.1, or an ask such as 616)' }
        $lines = Read-Lines $tracker
        $i = -1
        if ($Id -match '^\d+$') { $i = Find-Header $lines $Id; if ($i -lt 0) { Stop-Record "no run header for ask $Id" } }
        else {
            $pat = '^\s*- \[[ x]\] \*\*' + [regex]::Escape($Id) + '(?=[\s*.])'
            for ($j = 0; $j -lt $lines.Count; $j++) { if ($lines[$j] -match $pat) { $i = $j; break } }
            if ($i -lt 0) { Stop-Record "no item $Id in the live tracker (an archived item is closed)" }
        }
        $lines[$i] = Set-Status $lines[$i] $Status $Note
        if ($Tick) { $lines[$i] = $lines[$i] -replace '^(\s*- )\[ \]', '$1[x]' }
        Save-Lines $tracker $lines
        "$Id is now $Status$(if ($Tick) { ', ticked' }). $(Update-Map)"
    }
    'ledger' {
        if (-not $Heading -or -not $Text) { Stop-Record 'ledger needs -Heading and -Text' }
        # Same check as the Release click's 576.2 gate: the words after the owner's quoted ones are
        # the release title clients see, cut at the first comma, semicolon or colon.
        $ownerWords = '^\s*(?:"[^"]*"\s*(?:\([^)]*\)\s*)?(?:/|\+|,)?\s*)+[-:' + [char]0x2014 + [char]0x2013 + ']\s+(\S.*)$'
        $t = ($Heading.Trim() -replace '^## \d+\.\s*', '') -replace '\s*\(\d{4}-.*$', ''
        $plain = if ($t -match $ownerWords) { $Matches[1] } elseif ($t.StartsWith('"')) { '' } else { $t }
        $first = ((($plain -replace '"', '') -replace 'https?://\S+', '') -split '[:;,]', 2)[0].Trim()
        if (-not $first) { Stop-Record "the heading needs a plain line after the owner's words: `"words`" - what changed (date, ask n)" }
        if ($first.Length -gt 32) { Stop-Record "the release title would read `"$first`" ($($first.Length) characters); keep it to 32 before the first comma, semicolon or colon" }
        $lines = Read-Lines $ledger
        $max = 0; $at = -1
        for ($i = 0; $i -lt $lines.Count; $i++) {
            if ($lines[$i] -match '^## (\d+)\. ' -and [int]$Matches[1] -gt $max) { $max = [int]$Matches[1]; $at = $i }
        }
        if ($at -lt 0) { Stop-Record 'no numbered section in the ledger' }
        $n = $max + 1
        $bullets = @($Text.Trim() -split "`r?`n" | Where-Object { $_.Trim() } | ForEach-Object { if ($_ -match '^\s*- ') { $_ } else { "- $($_.Trim())" } })
        $block = @("## $n. $($Heading.Trim() -replace '^## \d+\.\s*', '')", '') + $bullets + @('')
        $lines.InsertRange($at, [string[]]$block)
        Save-Lines $ledger $lines
        "ledger section $n added above section $max."
    }
    'handover' {
        if (-not $Text) { Stop-Record 'handover needs -Text' }
        $lines = Read-Lines $handover
        $i = -1
        for ($j = 0; $j -lt $lines.Count; $j++) { if ($lines[$j] -match '^## 6\.') { $i = $j; break } }
        if ($i -lt 0) { Stop-Record 'no "## 6." heading in docs/ai_handover.md' }
        $line = $Text.Trim(); if (-not $line.StartsWith('- ')) { $line = "- $line" }
        $lines.Insert($i + 1, $line)
        Save-Lines $handover $lines
        'handover §6 line added at the top.'
    }
}
