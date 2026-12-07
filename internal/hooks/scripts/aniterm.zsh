# aniterm: animated line editing for zsh.
# Written by `aniterm install`. Local edits are overwritten on reinstall.

[[ -o interactive && -t 0 ]] || return 0
typeset -g _aniterm_bin='__ANITERM_BIN__'
[[ -x $_aniterm_bin ]] || return 0

zmodload -F zsh/datetime p:EPOCHREALTIME 2>/dev/null
zmodload zsh/zselect 2>/dev/null
typeset -g _aniterm_last=0

# Animations pause while keys arrive quickly, so typing never feels sluggish.
_aniterm_ready() {
  (( EPOCHREALTIME - _aniterm_last > 0.04 ))
}

# Play the frames for one transition. Leaves BUFFER/CURSOR on the last frame.
_aniterm_play() {
  local kind=$1 from=$2 to=$3 cur=$4
  local frames line cc cb ms txt
  frames=$(print -r -- "$from" "$to" "$cur" | command "$_aniterm_bin" frames "$kind" 2>/dev/null) || return 0
  local -a lines
  lines=("${(@f)frames}")
  for line in "${lines[@]}"; do
    IFS=$'\t' read -r cc cb ms txt <<< "$line"
    [[ -n $cc ]] || continue
    BUFFER=$txt
    CURSOR=$cc
    zle -R
    if (( ms > 0 )) && (( $+builtins[zselect] )); then
      zselect -t $(( (ms + 5) / 10 )) 2>/dev/null
    fi
  done
}

# Run the native widget first, then, if the line changed, replay the change as frames.
# The native widget is called through an alias made before we override its name.
# Calling the builtin with a dot prefix from a differently named widget breaks completion.
_aniterm_run() {
  local kind=$1 orig=$2 from=$BUFFER fcur=$CURSOR to tcur
  zle "$orig"
  to=$BUFFER
  tcur=$CURSOR
  if [[ $to != "$from" ]] && { [[ $kind == history ]] || _aniterm_ready; }; then
    if [[ $kind != completion || $to == "$from"* ]]; then
      BUFFER=$from
      CURSOR=$fcur
      zle -R
      _aniterm_play "$kind" "$from" "$to" "$tcur"
      _aniterm_last=$EPOCHREALTIME
    fi
  fi
  BUFFER=$to
  CURSOR=$tcur
}

_aniterm_self_insert()     { _aniterm_run typing _aniterm_orig_self_insert }
_aniterm_backspace()       { _aniterm_run backspace _aniterm_orig_backward_delete }
_aniterm_complete()        { _aniterm_run completion _aniterm_orig_expand_or_complete }
_aniterm_history_up()      { _aniterm_run history _aniterm_orig_up_history }
_aniterm_history_down()    { _aniterm_run history _aniterm_orig_down_history }

# Keep a copy of each native widget under a new name, once. Re-sourcing this
# file must not alias our own wrapper, which would recurse forever.
if (( ! $+_aniterm_installed )); then
  zle -A self-insert _aniterm_orig_self_insert
  zle -A backward-delete-char _aniterm_orig_backward_delete
  zle -A expand-or-complete _aniterm_orig_expand_or_complete
  zle -A up-line-or-history _aniterm_orig_up_history
  zle -A down-line-or-history _aniterm_orig_down_history
  typeset -g _aniterm_installed=1
fi

zle -N self-insert _aniterm_self_insert
zle -N backward-delete-char _aniterm_backspace
zle -N expand-or-complete _aniterm_complete
zle -N up-line-or-history _aniterm_history_up
zle -N down-line-or-history _aniterm_history_down
