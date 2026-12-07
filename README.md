# aniterm

Small animations for the PowerShell prompt line. Typing, deleting, tab completion and up/down history each get a short effect, configured in one JSON file.

**Windows and PowerShell only.** zsh, bash, fish, Linux and macOS are not supported for now.

```powershell
irm https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.ps1 | iex
```

Open a new PowerShell window after installing. Change an animation by name, or edit the config file.

```powershell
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
| typing | `blur` | the new character resolves out of a soft blur |
| typing | `spring` | the new character pops up oversized, then settles |
| typing | `tracking` | the new character lands with wide spacing that tightens |
| typing | `none` | no animation |
| backspace | `dissolve` (default) | the character being deleted dissolves before it goes |
| backspace | `blink` | the character being deleted blinks once before it goes |
| backspace | `erase` | the deleted text is eaten from the right by an underscore |
| backspace | `particles` | the deleted text disintegrates into dust |
| backspace | `accelerate` | deleted text goes letter by letter, slow at first and then faster |
| backspace | `blur` | the deleted text dissolves into a soft blur |
| backspace | `none` | no animation |
| completion | `scramble` (default) | the completed text resolves out of noise |
| completion | `typeout` | the completed text is typed out |
| completion | `particles` | the completed text gathers out of dust |
| completion | `ghost` | when you pause, the suggestion types itself in grey; Tab accepts it |
| completion | `snap` | the accepted text snaps into place with a small spring |
| completion | `keycap` | when you pause and Tab has a suggestion, a Tab keycap pulses |
| completion | `none` | no animation |
| history | `wipe` (default) | the recalled command is revealed from the left |
| history | `typeout` | the current line is erased, then the recalled command is typed out |
| history | `scramble` | the recalled command resolves out of noise |
| history | `particles` | the old command disintegrates into dust and the recalled one gathers out of it |
| history | `none` | no animation |

Terminals draw text in character cells, so blur, spring and tracking are made from block glyphs, capitals and spaces.

**Seeing them.**

- `backspace accelerate` shows best on **Ctrl+Backspace**, which deletes a whole word. A single Backspace just lingers briefly before the letter goes.
- `tab ghost` and `tab keycap` appear when you pause for about half a second at the end of a line, and only if Tab has a suggestion that extends what you typed. The hint is painted on screen only: pressing Enter runs just what you typed. These two have no animation when Tab is pressed.
- The pause hint runs PowerShell's Tab completion for you. A slow completer (a network path, for example) can delay the next keystroke.

## Requirements

PowerShell 7 or Windows PowerShell 5.1 on Windows, with PSReadLine (included with both). cmd.exe and Git Bash are not supported.

**Scope.** aniterm animates the PowerShell prompt line. Commands you type there, such as `git`, `npm` or `ssh`, are covered. Full-screen programs such as vim, Claude Code or Codex draw their own screen, so they are not animated.

**Upgrading from 0.2.0 or earlier.** `aniterm install` removes the zsh, bash and fish integrations those versions added.

## Settings

The file is at `%APPDATA%\aniterm\config.json`. `aniterm config` prints the path. Hand edits are checked: unknown keys, unknown styles and out-of-range speeds are reported by `aniterm status` and `aniterm edit`. While the file is invalid, animations stay off, so a typo never breaks your prompt.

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

Each animated keystroke starts one short process (`aniterm frames`). Animations are skipped while keys arrive quickly, so fast typing does not wait for them.

## Commands

| command | does |
|---|---|
| `aniterm install` | write the hook and add one marked block to your PowerShell profile |
| `aniterm uninstall` | remove the hook and block |
| `aniterm <kind> <style>` | set an animation (`aniterm set <kind> <style>` is the same) |
| `aniterm speed <n>` | playback speed |
| `aniterm on` / `aniterm off` | enable or disable |
| `aniterm styles [--markdown]` | list every animation and style |
| `aniterm preview [kind]` | show animations in this terminal |
| `aniterm status` | show settings and whether the hook is installed |
| `aniterm edit` / `aniterm config` | edit the file / print its path |
| `aniterm reset` | restore defaults |

The hook stores the path of the binary it was installed with. If you move aniterm, run `aniterm install` again.

## Uninstall

```powershell
aniterm uninstall      # removes the hook and the marked block from your profile
```

Then delete `%LOCALAPPDATA%\Programs\aniterm` and remove that folder from your user PATH. `aniterm config` prints where the settings file is if you want it gone too.

## Development

```powershell
go test ./...
```

```powershell
go build -o aniterm.exe ./cmd/aniterm
```

```powershell
python test/shell/pwsh_test.py aniterm.exe internal/hooks/scripts/aniterm.ps1
```

The last one drives real PowerShell windows and needs `pip install pywinpty`.

Layout:

```
cmd/aniterm/            command-line entry point
internal/styles/      the one list of kinds and styles (docs and validation read it)
internal/config/      load, validate and save the JSON settings
internal/frames/     turns "line A became line B" into timed frames
internal/hooks/      the PowerShell script (embedded)
internal/install/    writes the hook and edits profiles, reversibly
install.ps1           irm installer for Windows
```

The hook passes the old and new line to `aniterm frames` and plays the result. The animation logic lives in Go.

## License

MIT
