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
# Glow paints over the line, so it needs PSReadLine to redraw it afterwards. Without
# these private members there are no effects, only the text animations.
$script:AnitermRender = $null
try {
    $type = [Microsoft.PowerShell.PSConsoleReadLine]
    $flags = [Reflection.BindingFlags]'NonPublic,Static,Instance'
    $singleton = $type.GetField('_singleton', $flags).GetValue($null)
    $script:AnitermQueue = $type.GetField('_queuedKeys', $flags).GetValue($singleton)
    $render = @{
        Singleton = $singleton
        Previous  = $type.GetField('_previousRender', $flags)
        Blank     = $type.GetField('_initialPrevRender', $flags).GetValue($null)
        Force     = $type.GetMethod('ForceRender', $flags, $null, [Type[]]@(), $null)
        Selecting = $type.GetField('_visualSelectionCommandCount', $flags)
    }
    if (@($render.Values) -notcontains $null -and $Host.UI.SupportsVirtualTerminal) { $script:AnitermRender = $render }
} catch {}

function script:Set-AnitermLine([string]$Text, [int]$Cursor) {
    $line = $null; $pos = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$pos)
    [Microsoft.PowerShell.PSConsoleReadLine]::Replace(0, $line.Length, $Text)
    [Microsoft.PowerShell.PSConsoleReadLine]::SetCursorPosition($Cursor)
}

# Frames can hold non-ASCII glyphs, so both directions of the pipe are UTF-8.
function script:Get-AnitermFrames([string]$Kind, [string]$From, [string]$To, [int]$Cursor, [string]$Screen) {
    $previous = [Console]::OutputEncoding
    $OutputEncoding = $script:AnitermUtf8
    try {
        [Console]::OutputEncoding = $script:AnitermUtf8
        "$From`n$To`n$Cursor`n$Screen`n" | & $script:AnitermBin frames $Kind 2>$null
    } finally {
        [Console]::OutputEncoding = $previous
    }
}

# Make PSReadLine forget what it drew, so that it draws the whole line again.
function script:Restore-AnitermLine {
    $r = $script:AnitermRender
    $r.Previous.SetValue($r.Singleton, $r.Blank)
    $null = $r.Force.Invoke($r.Singleton, $null)
}

function script:Clear-AnitermSelection {
    $r = $script:AnitermRender
    if ($r -and $r.Selecting.GetValue($r.Singleton) -gt 0) {
        $r.Selecting.SetValue($r.Singleton, 0)
        Restore-AnitermLine
    }
}

# What power mode needs to know about the screen: "column width a b mask". The mask
# marks the blank cells in 8 columns from the cursor on the rows above, at and below
# it, so sparks never cover text. Empty means: no effects.
function script:Get-AnitermScreen([string]$Line, [int]$A, [int]$B) {
    if (-not $script:AnitermRender -or $Line.Contains("`n")) { return '' }
    try {
        $left = [Console]::CursorLeft; $top = [Console]::CursorTop; $width = [Console]::BufferWidth
        $first = [Console]::WindowTop; $last = $first + [Console]::WindowHeight - 1
        $right = [Math]::Min($left + 7, $width - 1)
        $background = $Host.UI.RawUI.BackgroundColor
        $mask = ''
        foreach ($row in ($top - 1), $top, ($top + 1)) {
            $bits = ''
            if ($row -ge $first -and $row -le $last) {
                $cells = $Host.UI.RawUI.GetBufferContents(
                    [System.Management.Automation.Host.Rectangle]::new($left, $row, $right, $row))
                foreach ($x in 0..($right - $left)) {
                    $cell = $cells[0, $x]
                    $bits += if ($cell.Character -eq ' ' -and $cell.BackgroundColor -eq $background) { '1' } else { '0' }
                }
            }
            $mask += $bits.PadRight(8, '0')
        }
        "$left $width $A $B $mask"
    } catch { '' }
}

# Paint the "fx" lines, stopping early if a key arrives. The "end" line always runs:
# it blanks the sparks, resets the cursor color and has the line redrawn.
function script:Invoke-AnitermEffect($Lines) {
    $end = $null
    foreach ($line in $Lines) { if ($line.StartsWith("end`t")) { $end = $line -split "`t", 3 } }
    if (-not $end) { return }
    try {
        foreach ($line in $Lines) {
            $parts = $line -split "`t", 3
            if ($parts[0] -ne 'fx') { continue }
            if (-not (Test-AnitermIdle 0)) { break }
            [Console]::Write($parts[2])
            Start-Sleep -Milliseconds ([int]$parts[1])
        }
    } finally {
        [Console]::Write($end[2])
        if ($end[1] -eq '1') { Restore-AnitermLine }
    }
}

# Particles are drawn by a Windows Terminal pixel shader (aniterm.hlsl). The shader
# reads what to draw from eight cells painted at the top right of the window.
$script:AnitermConfig = if ($env:ANITERM_CONFIG) { $env:ANITERM_CONFIG } else { "$env:APPDATA\aniterm\config.json" }
$script:AnitermStamp = $null
$script:AnitermFx = $null
$script:AnitermEsc = [string][char]27
# event name = shader code, milliseconds at speed 1
$script:AnitermEvents = @{
    typing = 6, 550; tab = 1, 700; history = 1, 800; delete = 2, 450; submit = 3, 650; move = 4, 260; select = 5, 280
}
# Letters still animating while you type, oldest first.
$script:AnitermTrail = [Collections.Generic.List[object]]::new()
$script:AnitermClock = [Diagnostics.Stopwatch]::StartNew()

# Forget the typed letters and let go of a screen update held for the next one.
function script:Stop-AnitermParticles {
    if ($script:AnitermTrail.Count) {
        $script:AnitermTrail.Clear()
        [Console]::Write("$($script:AnitermEsc)[?2026l")
    }
}

# True when this event is drawn with particles. The settings are re-read only when they change.
function script:Test-AnitermParticles([string]$Name) {
    if (-not $env:WT_SESSION -or -not $script:AnitermRender) { return $false }
    $stamp = [IO.File]::GetLastWriteTimeUtc($script:AnitermConfig)
    if ($stamp -ne $script:AnitermStamp) {
        $script:AnitermStamp = $stamp
        $script:AnitermFx = $null
        $parts = -split (& $script:AnitermBin particles hook 2>$null)
        if ($parts.Count -eq 5) {
            $colors = foreach ($hex in $parts[1..3]) {
                $n = [Convert]::ToInt32($hex.TrimStart('#'), 16)
                "$($n -shr 16);$(($n -shr 8) -band 255);$($n -band 255)"
            }
            $motions = @{}
            foreach ($pair in $parts[4] -split ',') { $n, $m = $pair -split '='; $motions[$n] = [int]$m }
            $script:AnitermFx = @{
                Speed = [double]::Parse($parts[0], [Globalization.CultureInfo]::InvariantCulture)
                Accent = $colors[0]; Hot = $colors[1]; Second = $colors[2]
                Motions = $motions
            }
        }
    }
    return [bool]($script:AnitermFx -and $script:AnitermFx.Motions.ContainsKey($Name))
}

# Animate $Length characters from buffer index $Start; the console cursor is at index
# $Cursor. For "move", $Start is the new cursor and $Old the one before. $Then runs
# while the last frame is still showing, so deleted text does not flash back.
# Typing does not wait: a key ends the loop, and the next letter carries on animating
# the ones before it. The screen update is held in between, so they do not flash sharp.
# The cells are restored either way, and the terminal releases a held update by itself.
function script:Show-AnitermParticles([string]$Name, [string]$Line, [int]$Cursor, [int]$Start, [int]$Length, [int]$Old, [scriptblock]$Then) {
    $typing = $Name -eq 'typing'
    # The cell arithmetic only holds for one line of plain ASCII.
    if ($Line -match '[^ -~]' -or (-not $typing -and -not (Test-AnitermIdle 0))) { Stop-AnitermParticles; return }
    $code, $ms = $script:AnitermEvents[$Name]
    $fx = $script:AnitermFx
    $code += 16 * $fx.Motions[$Name]
    $trail = $script:AnitermTrail
    if ($typing) {
        if ($trail.Count -and $trail[$trail.Count - 1].Index -ne $Start - 1) { $trail.Clear() }
        $trail.Add(@{ Index = $Start; Born = $script:AnitermClock.Elapsed.TotalMilliseconds })
        if ($trail.Count -gt 7) { $trail.RemoveAt(0) }
        $Start = $trail[0].Index
        $Length = $trail.Count
    } else {
        $trail.Clear()
    }
    $e = $script:AnitermEsc
    $width = [Console]::BufferWidth
    $origin = ([Console]::CursorTop - [Console]::WindowTop) * $width + [Console]::CursorLeft - $Cursor
    $at = $origin + $Start
    $before = $origin + $Old
    $row = [Math]::Floor($at / $width)
    if ($at -lt 0 -or $before -lt 0 -or $row -gt 255 -or $width -lt 20 -or $width -gt 4095) { Stop-AnitermParticles; return }
    $col = $at % $width
    $second = [Math]::Max(0, [Math]::Min($Length, 4095))
    $oldCol = 0
    if ($Name -eq 'move') {
        $second = [int][Math]::Min([Math]::Floor($before / $width), 255)
        $oldCol = $before % $width
    }
    $first = if ($Name -eq 'delete') { $fx.Hot } else { $fx.Accent }
    $pack = { param($a, $b) "$e[48;2;$($a -shr 4);$((($a -band 15) -shl 4) -bor ($b -shr 8));$($b -band 255)m " }
    $fixed = "$e[48;2;$($fx.Second)m $e[48;2;${first}m " + (& $pack $width $oldCol) + (& $pack $col $second)
    $left = $width - 7
    # Keep what those eight cells held on another page, and copy it back afterwards.
    [Console]::Write("$e[1;$left;1;$width;1;1;$left;2`$v")
    $began = $script:AnitermClock.Elapsed.TotalMilliseconds
    $t = 1.0
    try {
        do {
            $now = $script:AnitermClock.Elapsed.TotalMilliseconds
            $born = if ($typing) { $trail[$trail.Count - 1].Born } else { $began }
            $t = [Math]::Min(1.0, ($now - $born) * $fx.Speed / $ms)
            # Progress of the six letters before the newest one.
            $older = foreach ($k in 1..6) {
                if ($k -lt $trail.Count) {
                    [int](255 * [Math]::Min(1.0, ($now - $trail[$trail.Count - 1 - $k].Born) * $fx.Speed / $ms))
                } else { 255 }
            }
            [Console]::Write("${e}7$e[1;${left}H$e[48;2;$($older[3..5] -join ';')m $e[48;2;$($older[0..2] -join ';')m $fixed" +
                "$e[48;2;$code;$([int](255 * $t));${row}m $e[48;2;1;254;3m $e[0m${e}8$e[?2026l")
            Start-Sleep -Milliseconds 8
        } while ($t -lt 1 -and (Test-AnitermIdle 0))
        if ($Then) { & $Then }
    } finally {
        $hold = if ($typing -and $t -lt 1) { "$e[?2026h" } else { '' }
        [Console]::Write("$hold$e[1;$left;1;$width;2;1;$left;1`$v")
    }
}

# The characters that differ between two lines: start, end in $From, end in $To.
function script:Get-AnitermChange([string]$From, [string]$To) {
    $p = 0
    while ($p -lt $From.Length -and $p -lt $To.Length -and $From[$p] -ceq $To[$p]) { $p++ }
    $s = 0
    while ($s -lt $From.Length - $p -and $s -lt $To.Length - $p -and $From[$From.Length - 1 - $s] -ceq $To[$To.Length - 1 - $s]) { $s++ }
    $p, ($From.Length - $s), ($To.Length - $s)
}

# Run the native action, then replay the change as frames if the line changed.
function script:Invoke-AnitermRun([string]$Kind, [scriptblock]$Action) {
    $line = $null; $cursor = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    $from = $line; $fromCursor = $cursor
    $name = @{ typing = 'typing'; backspace = 'delete'; completion = 'tab'; history = 'history' }[$Kind]
    if ($Kind -ne 'typing') { Stop-AnitermParticles }
    if (Test-AnitermParticles $name) {
        # Hold the screen (synchronized output) so the new text does not show before its particles.
        [Console]::Write("$($script:AnitermEsc)[?2026h")
        try {
            & $Action
            [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
            $to = $line; $toCursor = $cursor
            if ($to -cne $from -and ($name -eq 'typing' -or (Test-AnitermIdle 0))) {
                Clear-AnitermSelection
                $start, $fromEnd, $toEnd = Get-AnitermChange $from $to
                if ($name -ne 'delete') {
                    if ($toEnd -gt $start) { Show-AnitermParticles $name $to $toCursor $start ($toEnd - $start) }
                } elseif ($fromEnd -gt $start) {
                    # Put the old text back, burst it, then delete it.
                    Set-AnitermLine $from $fromCursor
                    try {
                        Show-AnitermParticles $name $from $fromCursor $start ($fromEnd - $start) -Then { Set-AnitermLine $to $toCursor }
                    } finally {
                        Set-AnitermLine $to $toCursor
                    }
                }
            }
        } finally {
            [Console]::Write("$($script:AnitermEsc)[?2026l")
        }
        return
    }
    & $Action
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    $to = $line; $toCursor = $cursor
    $output = @()
    if ($to -ne $from -and ($Kind -eq 'history' -or ((Get-Date) - $script:AnitermLast).TotalMilliseconds -gt 40)) {
        if ($Kind -ne 'completion' -or $to.StartsWith($from)) {
            # An edit ends any selection; drop the highlight before animating.
            Clear-AnitermSelection
            $screen = if ($Kind -eq 'typing' -or $Kind -eq 'backspace') { Get-AnitermScreen $to 0 0 } else { '' }
            $output = @(Get-AnitermFrames $Kind $from $to $toCursor $screen)
            Set-AnitermLine $from $fromCursor
            foreach ($frame in $output) {
                $parts = $frame -split "`t", 4
                if ($parts.Count -lt 4) { continue }
                Set-AnitermLine $parts[3] ([int]$parts[0])
                $ms = [int]$parts[2]
                if ($ms -gt 0) { Start-Sleep -Milliseconds $ms }
            }
            $script:AnitermLast = Get-Date
        }
    }
    Set-AnitermLine $to $toCursor
    Invoke-AnitermEffect $output
}

# Cursor movement and selection: PSReadLine does the work, power mode decorates it.
function script:Invoke-AnitermCursor([string]$Function, $Key, $Arg) {
    Stop-AnitermParticles
    $line = $null; $before = $null; $after = $null
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$before)
    $old = $line
    [Microsoft.PowerShell.PSConsoleReadLine]::$Function($Key, $Arg)
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$after)
    # A held key leaves more keys waiting: skip the effect so movement stays instant.
    if ($line -cne $old -or -not (Test-AnitermIdle 0)) { return }
    if ($Function.StartsWith('Select')) {
        $start = $null; $length = $null
        [Microsoft.PowerShell.PSConsoleReadLine]::GetSelectionState([ref]$start, [ref]$length)
        if ($length -le 0) { return }
        if (Test-AnitermParticles 'select') {
            Show-AnitermParticles 'select' $line $after $start $length
            return
        }
        $screen = Get-AnitermScreen $line $start ($start + $length)
        $kind = 'select'
    } else {
        if ($after -eq $before) { return }
        Clear-AnitermSelection
        if (Test-AnitermParticles 'move') {
            Show-AnitermParticles 'move' $line $after $after 0 $before
            return
        }
        $screen = Get-AnitermScreen $line $before 0
        $kind = 'move'
    }
    if ($screen) { Invoke-AnitermEffect @(Get-AnitermFrames $kind $line $line $after $screen) }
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
# Wrap whatever each key is already bound to, so Windows, Emacs and custom layouts keep working.
$bound = Get-PSReadLineKeyHandler -Bound
foreach ($chord in 'LeftArrow', 'RightArrow', 'Home', 'End', 'Ctrl+LeftArrow', 'Ctrl+RightArrow',
    'Shift+LeftArrow', 'Shift+RightArrow', 'Shift+Home', 'Shift+End',
    'Shift+Ctrl+LeftArrow', 'Shift+Ctrl+RightArrow', 'Ctrl+a') {
    $function = ($bound | Where-Object { $_.Key -eq $chord } | Select-Object -First 1).Function
    # Skips unbound keys and the user's own script blocks.
    if (-not $function -or -not [Microsoft.PowerShell.PSConsoleReadLine].GetMember($function).Count) { continue }
    Set-PSReadLineKeyHandler -Chord $chord -ScriptBlock {
        param($key, $arg)
        Invoke-AnitermCursor $function $key $arg
    }.GetNewClosure()
}
# Only wrap Enter when it still means "run the line".
if (($bound | Where-Object { $_.Key -eq 'Enter' } | Select-Object -First 1).Function -eq 'AcceptLine') {
    Set-PSReadLineKeyHandler -Key Enter -ScriptBlock {
        param($key, $arg)
        $line = $null; $cursor = $null
        [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
        try {
            Stop-AnitermParticles
            if ($line.Trim() -and (Test-AnitermParticles 'submit')) {
                Clear-AnitermSelection
                Show-AnitermParticles 'submit' $line $cursor 0 $line.Length
            }
        } finally {
            [Microsoft.PowerShell.PSConsoleReadLine]::AcceptLine($key, $arg)
        }
    }
}
foreach ($code in 32..126) {
    $ch = [char]$code
    Set-PSReadLineKeyHandler -Chord $ch -ScriptBlock {
        param($key, $arg)
        # SelfInsert, unlike Insert, replaces selected text.
        Invoke-AnitermRun 'typing' { [Microsoft.PowerShell.PSConsoleReadLine]::SelfInsert($key, $arg) }
        Show-AnitermHint
    }.GetNewClosure()
}
