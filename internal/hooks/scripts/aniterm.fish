# aniterm: animated line editing for fish.
# Written by `aniterm install`. Local edits are overwritten on reinstall.

status is-interactive; or return
set -g __aniterm_bin '__ANITERM_BIN__'
test -x "$__aniterm_bin"; or return
set -g __aniterm_last 0
set -g __aniterm_tab (printf '\t')

# Animations pause while keys arrive quickly, so typing never feels sluggish.
function __aniterm_ready
    set -l now (date +%s%3N)
    test (math "$now - $__aniterm_last") -gt 40
end

# Whether this transition should animate at all.
function __aniterm_allowed --argument-names kind from to
    if test "$kind" = completion
        test (string sub -l (string length -- "$from") -- "$to") = "$from"
        return
    end
    return 0
end

# Play the frames for one transition, leaving the line on the last frame.
function __aniterm_play --argument-names kind from to cur
    set -l out (printf '%s\n%s\n%s\n' "$from" "$to" "$cur" | "$__aniterm_bin" frames "$kind" 2>/dev/null)
    for line in $out
        set -l parts (string split -m 3 -- "$__aniterm_tab" "$line")
        test (count $parts) -ge 4; or continue
        commandline -r -- "$parts[4]"
        commandline -C $parts[1]
        commandline -f repaint
        command sleep (math -s3 "$parts[3] / 1000")
    end
end

# Run the native action, then replay the change as frames if the line changed.
function __aniterm_run --argument-names kind action
    set -l from (commandline)
    set -l fcur (commandline -C)
    commandline -f $action
    set -l to (commandline)
    set -l tcur (commandline -C)
    if test "$to" != "$from"; and __aniterm_allowed "$kind" "$from" "$to"; and begin; test "$kind" = history; or __aniterm_ready; end
        commandline -r -- "$from"
        commandline -C $fcur
        commandline -f repaint
        __aniterm_play $kind "$from" "$to" $tcur
        set -g __aniterm_last (date +%s%3N)
    end
    commandline -r -- "$to"
    commandline -C $tcur
end

function __aniterm_backspace
    __aniterm_run backspace backward-delete-char
end

function __aniterm_complete
    __aniterm_run completion complete
end

function __aniterm_up
    __aniterm_run history up-or-search
end

function __aniterm_down
    __aniterm_run history down-or-search
end

# Typing: each printable ASCII key inserts itself through the typing animation.
# Keys are bound by hex code so shell-special characters need no quoting.
function __aniterm_typed
    set -l ch (printf "\\x$argv[1]")
    set -l from (commandline)
    set -l fcur (commandline -C)
    commandline -i -- "$ch"
    set -l to (commandline)
    set -l tcur (commandline -C)
    if __aniterm_allowed typing "$from" "$to"; and __aniterm_ready
        commandline -r -- "$from"
        commandline -C $fcur
        commandline -f repaint
        __aniterm_play typing "$from" "$to" $tcur
        set -g __aniterm_last (date +%s%3N)
    end
    commandline -r -- "$to"
    commandline -C $tcur
end

for mode in default insert
    bind -M $mode backspace __aniterm_backspace
    bind -M $mode \cH __aniterm_backspace
    bind -M $mode tab __aniterm_complete
    bind -M $mode up __aniterm_up
    bind -M $mode down __aniterm_down
    for n in (seq 32 126)
        set -l hex (printf '%x' $n)
        set -l key (printf "\\x$hex")
        bind -M $mode -- "$key" "__aniterm_typed $hex"
    end
end
