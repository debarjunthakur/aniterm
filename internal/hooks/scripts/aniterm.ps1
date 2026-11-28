# aniterm: animated line editing for PowerShell (PSReadLine).
# Written by `aniterm install`. Local edits are overwritten on reinstall.
# Not yet verified on a real PowerShell install; see the README.

if ($Host.Name -ne 'ConsoleHost' -or [Console]::IsInputRedirected) { return }
$script:AnitermBin = '__ANITERM_BIN__'
if (-not (Test-Path -LiteralPath $script:AnitermBin)) { return }
if (-not (Get-Module -ListAvailable PSReadLine)) { return }
$script:AnitermLast = [DateTime]::MinValue

function script:Invoke-AnitermPlay([string]$Kind, [string]$From, [string]$To, [int]$Cursor) {
    $payload = "$From`n$To`n$Cursor`n"
    $lines = $payload | & $script:AnitermBin frames $Kind 2>$null
    foreach ($line in $lines) {
        $parts = $line -split "`t", 4
        if ($parts.Count -lt 4) { continue }
        $text = $parts[3]
        [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferLength(), $text)
        [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition([int]$parts[0])
        $ms = [int]$parts[2]
        if ($ms -gt 0) { Start-Sleep -Milliseconds $ms }
    }
}

# Run the native action, then replay the change as frames if the line changed.
function script:Invoke-AnitermRun([string]$Kind, [scriptblock]$Action) {
    $line = $null; $cursor = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    $from = $line; $fromCursor = $cursor
    & $Action
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    $to = $line; $toCursor = $cursor
    if ($to -ne $from -and ((Get-Date) - $script:AnitermLast).TotalMilliseconds -gt 40) {
        if ($Kind -ne 'completion' -or $to.StartsWith($from)) {
            [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $to.Length, $from)
            [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition($fromCursor)
            Invoke-AnitermPlay $Kind $from $to $toCursor
            $script:AnitermLast = Get-Date
        }
    }
    [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferLength(), $to)
    [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition($toCursor)
}

Set-PSReadLineKeyHandler -Key Backspace -ScriptBlock {
    Invoke-AnitermRun 'backspace' { [Microsoft.PowerShell.PSConsoleReadLine]::BackwardDeleteChar() }
}
Set-PSReadLineKeyHandler -Key Tab -ScriptBlock {
    Invoke-AnitermRun 'completion' { [Microsoft.PowerShell.PSConsoleReadLine]::TabCompleteNext() }
}
Set-PSReadLineKeyHandler -Key UpArrow -ScriptBlock {
    Invoke-AnitermRun 'history' { [Microsoft.PowerShell.PSConsoleReadLine]::PreviousHistory() }
}
Set-PSReadLineKeyHandler -Key DownArrow -ScriptBlock {
    Invoke-AnitermRun 'history' { [Microsoft.PowerShell.PSConsoleReadLine]::NextHistory() }
}
foreach ($code in 32..126) {
    $ch = [char]$code
    Set-PSReadLineKeyHandler -Chord $ch -ScriptBlock {
        param($key, $arg)
        Invoke-AnitermRun 'typing' { [Microsoft.PowerShell.PSConsoleReadLine]::Insert($key.KeyChar) }
    }.GetNewClosure()
}
