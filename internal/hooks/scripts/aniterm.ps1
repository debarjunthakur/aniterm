# aniterm: animated line editing for PowerShell (PSReadLine).
# Written by `aniterm install`. Local edits are overwritten on reinstall.

if ($Host.Name -ne 'ConsoleHost' -or [Console]::IsInputRedirected) { return }
$script:AnitermBin = '__ANITERM_BIN__'
if (-not (Test-Path -LiteralPath $script:AnitermBin)) { return }
if (-not (Get-Module -ListAvailable PSReadLine)) { return }
$script:AnitermLast = [DateTime]::MinValue
$script:AnitermUtf8 = [System.Text.UTF8Encoding]::new($false)

# PSReadLine reads keys ahead into a private queue that [Console]::KeyAvailable cannot see.
$script:AnitermQueue = $null
try {
    $type = [Microsoft.PowerShell.PSConsoleReadLine]
    $flags = [Reflection.BindingFlags]'NonPublic,Static,Instance'
    $singleton = $type.GetField('_singleton', $flags).GetValue($null)
    $script:AnitermQueue = $type.GetField('_queuedKeys', $flags).GetValue($singleton)
} catch {}

function script:Set-AnitermLine([string]$Text, [int]$Cursor) {
    $line = $null; $pos = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$pos)
    [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $line.Length, $Text)
    [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition($Cursor)
}

# Frames can hold non-ASCII glyphs, so both directions of the pipe are UTF-8.
function script:Get-AnitermFrames([string]$Kind, [string]$From, [string]$To, [int]$Cursor) {
    $previous = [Console]::OutputEncoding
    $OutputEncoding = $script:AnitermUtf8
    try {
        [Console]::OutputEncoding = $script:AnitermUtf8
        "$From`n$To`n$Cursor`n" | & $script:AnitermBin frames $Kind 2>$null
    } finally {
        [Console]::OutputEncoding = $previous
    }
}

function script:Invoke-AnitermPlay([string]$Kind, [string]$From, [string]$To, [int]$Cursor) {
    foreach ($line in (Get-AnitermFrames $Kind $From $To $Cursor)) {
        $parts = $line -split "`t", 4
        if ($parts.Count -lt 4) { continue }
        $text = $parts[3]
        Set-AnitermLine $text ([int]$parts[0])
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
    if ($to -ne $from -and ($Kind -eq 'history' -or ((Get-Date) - $script:AnitermLast).TotalMilliseconds -gt 40)) {
        if ($Kind -ne 'completion' -or $to.StartsWith($from)) {
            Set-AnitermLine $from $fromCursor
            Invoke-AnitermPlay $Kind $from $to $toCursor
            $script:AnitermLast = Get-Date
        }
    }
    Set-AnitermLine $to $toCursor
}

# True when no key arrives for $Ms. If the queue cannot be read, never claim to be idle.
function script:Test-AnitermIdle([int]$Ms) {
    if ($null -eq $script:AnitermQueue) { return $false }
    $until = [DateTime]::UtcNow.AddMilliseconds($Ms)
    do {
        if ($script:AnitermQueue.Count -gt 0 -or [Console]::KeyAvailable) { return $false }
        if ($Ms -gt 0) { Start-Sleep -Milliseconds 15 }
    } while ([DateTime]::UtcNow -lt $until)
    return $true
}

# For the ghost and keycap styles: once typing pauses, draw a hint after the cursor and
# erase it when the next key arrives. It is only painted on screen, never put in the
# line, so Enter cannot run it.
function script:Show-AnitermHint {
    $line = $null; $cursor = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    if ($cursor -ne $line.Length -or $line -notmatch '\S{2}$') { return }
    if (-not (Test-AnitermIdle 450)) { return }
    # Ask first: completion can be slow, so skip it unless the chosen style has a hint.
    if (-not (Get-AnitermFrames 'hint' '' 'x' 1)) { return }
    $drawn = 0
    try {
        $result = TabExpansion2 -inputScript $line -cursorColumn $cursor
        if (-not $result.CompletionMatches.Count) { return }
        $full = $line.Substring(0, $result.ReplacementIndex) + $result.CompletionMatches[0].CompletionText +
            $line.Substring($result.ReplacementIndex + $result.ReplacementLength)
        if ($full.Length -le $line.Length -or -not $full.StartsWith($line, [StringComparison]::OrdinalIgnoreCase)) { return }
        $left = [Console]::CursorLeft; $top = [Console]::CursorTop
        $room = [Console]::WindowWidth - $left - 1
        foreach ($frame in (Get-AnitermFrames 'hint' $line $full $cursor)) {
            $parts = $frame -split "`t", 4
            if ($parts.Count -lt 4 -or $parts[3].Length -gt $room -or -not (Test-AnitermIdle 0)) { break }
            $drawn = [Math]::Max($drawn, $parts[3].Length)
            [Console]::ForegroundColor = [ConsoleColor]::DarkGray
            [Console]::Write($parts[3])
            [Console]::ResetColor()
            [Console]::SetCursorPosition($left, $top)
            if ([int]$parts[2] -gt 0) { Start-Sleep -Milliseconds ([int]$parts[2]) }
        }
        while ($drawn -and (Test-AnitermIdle 30)) {}
    } catch {
        # A failed hint is not worth an error on the user's prompt.
    } finally {
        if ($drawn) {
            [Console]::SetCursorPosition($left, $top)
            [Console]::Write(' ' * $drawn)
            [Console]::SetCursorPosition($left, $top)
        }
    }
}

Set-PSReadLineKeyHandler -Key Backspace -ScriptBlock {
    Invoke-AnitermRun 'backspace' { [Microsoft.PowerShell.PSConsoleReadLine]::BackwardDeleteChar() }
}
Set-PSReadLineKeyHandler -Chord 'Ctrl+Backspace' -ScriptBlock {
    Invoke-AnitermRun 'backspace' { [Microsoft.PowerShell.PSConsoleReadLine]::BackwardKillWord() }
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
        Show-AnitermHint
    }.GetNewClosure()
}
