# aniterm

Small animations for the shell prompt line. Typing, deleting, tab completion and up/down history each get a short effect, configured in one JSON file.

```sh
curl -fsSL https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.sh | sh     # Linux and macOS
irm https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.ps1 | iex          # Windows
```

Open a new terminal after installing. Change an animation by name, or edit the config file.

```sh
aniterm typing blink          # set one animation
aniterm tab typeout           # "tab" is an alias for completion
aniterm speed 1.5             # 0.25 to 4, 1 is the default
aniterm off                   # turn everything off (aniterm on turns it back on)
aniterm preview               # watch each animation in this terminal
aniterm edit                  # open the JSON config in $EDITOR
```

## Animations

| animation | style | what it does |
|---|---|---|
| typing | `glitch` (default) | the new character flickers through noise before it settles |
| typing | `blink` | the new character blinks once |
| typing | `particles` | the new character gathers out of dust |
| typing | `none` | no animation |
| backspace | `dissolve` (default) | the character being deleted dissolves before it goes |
| backspace | `blink` | the character being deleted blinks once before it goes |
| backspace | `erase` | the deleted text is eaten from the right by an underscore |
| backspace | `particles` | the deleted text disintegrates into dust |
| backspace | `none` | no animation |
| completion | `scramble` (default) | the completed text resolves out of noise |
| completion | `typeout` | the completed text is typed out |
| completion | `particles` | the completed text gathers out of dust |
| completion | `none` | no animation |
| history | `wipe` (default) | the recalled command is revealed from the left |
| history | `typeout` | the current line is erased, then the recalled command is typed out |
| history | `scramble` | the recalled command resolves out of noise |
| history | `particles` | the old command disintegrates into dust and the recalled one gathers out of it |
| history | `none` | no animation |

## Shells

| shell | typing | backspace | tab completion | up/down history | status |
|---|---|---|---|---|---|
| zsh | yes | yes | yes | yes | tested |
| fish | yes | yes | yes | yes | not covered by CI yet |
| bash | yes | yes | no | no | tested, limited (see below) |
| PowerShell | yes | yes | yes | yes | tested on PowerShell 7 and Windows PowerShell 5.1 |

**Scope.** aniterm animates the shell's prompt line. Commands you type there, such as `git`, `npm` or `ssh`, are covered. Full-screen programs such as vim, nano, Claude Code or Codex draw their own screen and bypass the shell's line editor, so they are not animated.

**bash.** Readline does not let a key binding call its own completion or history commands, so tab and arrow keys are not animated in bash.

**PowerShell.** The hook uses the PSReadLine API. cmd.exe is not supported.

## Settings

The file is at `~/.config/aniterm/config.json` (on Windows, `%APPDATA%\aniterm\config.json`). `aniterm config` prints the path. Hand edits are checked: unknown keys, unknown styles and out-of-range speeds are reported by `aniterm status` and `aniterm edit`. While the file is invalid, animations stay off, so a typo never breaks your prompt.

```json
{
  "version": 1,
  "enabled": true,
  "speed": 1,
  "animations": {
    "typing": "glitch",
    "backspace": "dissolve",
    "completion": "scramble",
    "history": "wipe"
  }
}
```

Changes apply on the next keystroke. Nothing needs restarting.

## Performance

Each animated keystroke starts one short process (`aniterm frames`). Measured on a Linux VM, one call takes about 2.3 ms at the median. Animations pause while keys arrive quickly, so fast typing never waits for them.

## Commands

| command | does |
|---|---|
| `aniterm install` | write the shell hooks and add one marked block to each rc file |
| `aniterm uninstall` | remove the hooks and blocks |
| `aniterm <kind> <style>` | set an animation (`aniterm set <kind> <style>` is the same) |
| `aniterm speed <n>` | playback speed |
| `aniterm on` / `aniterm off` | enable or disable |
| `aniterm styles [--markdown]` | list every animation and style |
| `aniterm preview [kind]` | show animations in this terminal |
| `aniterm status` | show settings and which shells are installed |
| `aniterm edit` / `aniterm config` | edit the file / print its path |
| `aniterm reset` | restore defaults |

The hooks store the path of the binary they were installed with. If you move aniterm, run `aniterm install` again.

## Uninstall

```sh
aniterm uninstall      # removes the hooks and the marked block from each rc file or profile
```

Then delete the binary: `~/.local/bin/aniterm` on Linux and macOS, or `%LOCALAPPDATA%\Programs\aniterm` on Windows (also remove that folder from your user PATH). `aniterm config` prints where the settings file is if you want it gone too.

## Development

```sh
go test ./...                                    # unit tests
go build -o aniterm ./cmd/aniterm
python3 test/shell/shell_test.py ./aniterm zsh bash   # drives real shells in a pseudo-terminal (add fish once its test is fixed)
python test/shell/pwsh_test.py aniterm.exe internal/hooks/scripts/aniterm.ps1   # Windows
```

The shell tests need zsh, bash and `pip install pexpect`; the PowerShell test needs `pip install pywinpty`.

Layout:

```
cmd/aniterm/            command-line entry point
internal/styles/      the one list of kinds and styles (docs and validation read it)
internal/config/      load, validate and save the JSON settings
internal/frames/     turns "line A became line B" into timed frames
internal/hooks/      per-shell integration scripts (embedded)
internal/install/    writes hooks and edits rc files, reversibly
install.sh            curl installer for Linux and macOS
install.ps1           irm installer for Windows
```

Each shell passes the old and new line to `aniterm frames` and plays the result. All animation logic lives in Go, so every shell behaves the same.

## License

MIT
