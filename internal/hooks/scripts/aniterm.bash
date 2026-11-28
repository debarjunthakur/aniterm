# aniterm: animated line editing for bash (typing and backspace).
# Written by `aniterm install`. Local edits are overwritten on reinstall.
#
# Limits in bash: readline does not let a bind -x function call its own
# completion or history commands, so tab and arrow-key animations are not
# available here. Typing and backspace are animated. Multibyte characters
# edit correctly, since readline positions are counted in characters.

[[ $- == *i* ]] || return 0
_aniterm_bin='__ANITERM_BIN__'
[[ -x $_aniterm_bin ]] || return 0
_aniterm_last=0

_aniterm_ready() {
  local now=${EPOCHREALTIME/./}
  (( now - _aniterm_last > 40000 ))
}

# Paint one frame directly. Readline redraws the real line when the bind -x function returns.
_aniterm_paint() {
  printf '\r%s%s\033[K' "${PS1@P}" "$1"
}

_aniterm_play() {
  local kind=$1 from=$2 to=$3 cur=$4 cc cb ms txt line out
  out=$(printf '%s\n%s\n%s\n' "$from" "$to" "$cur" | "$_aniterm_bin" frames "$kind" 2>/dev/null) || return 0
  while IFS= read -r line; do
    IFS=$'\t' read -r cc cb ms txt <<< "$line"
    [[ -n $cc ]] || continue
    _aniterm_paint "$txt"
    READLINE_LINE=$txt
    READLINE_POINT=$cc
    if (( ms > 0 )); then
      command sleep "0.$(printf '%03d' "$ms")" 2>/dev/null
    fi
  done <<< "$out"
}

# _aniterm_run KIND [CHAR]. READLINE_LINE and READLINE_POINT are measured in
# characters in a UTF-8 locale, so plain substring arithmetic is correct.
_aniterm_run() {
  local kind=$1 ch=$2
  local from=$READLINE_LINE fcur=$READLINE_POINT to tcur
  case $kind in
    typing)
      to=${from:0:fcur}$ch${from:fcur}
      tcur=$((fcur + 1))
      ;;
    backspace)
      (( fcur > 0 )) || return 0
      to=${from:0:fcur-1}${from:fcur}
      tcur=$((fcur - 1))
      ;;
  esac

  if [[ $to != "$from" ]] && _aniterm_ready; then
    READLINE_LINE=$from
    READLINE_POINT=$fcur
    _aniterm_play "$kind" "$from" "$to" "$tcur"
    _aniterm_last=${EPOCHREALTIME/./}
  fi
  READLINE_LINE=$to
  READLINE_POINT=$tcur
}

_aniterm_backspace_key() { _aniterm_run backspace; }

bind -x '"\C-?": _aniterm_backspace_key'
bind -x '"\C-h": _aniterm_backspace_key'

# Printable ASCII keys go through the typing animation. Each key is quoted so
# characters like $ and ` reach the bound command unchanged.
__aniterm_bind_printable() {
  local i ch q
  for (( i = 32; i <= 126; i++ )); do
    printf -v ch "\\$(printf '%03o' "$i")"
    case $ch in
      '"' | '\') continue ;;
    esac
    printf -v q '%q' "$ch"
    bind -x "\"$ch\": _aniterm_run typing $q"
  done
}
__aniterm_bind_printable
unset -f __aniterm_bind_printable
