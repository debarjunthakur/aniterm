# aniterm

Small animations for the PowerShell prompt line. Typing, deleting, tab completion and up/down history each get a short effect, power mode adds sparks and cursor trails, and themes color your terminal. All of it is configured in one JSON file.

**Windows and PowerShell only.** zsh, bash, fish, Linux and macOS are not supported for now.

```powershell
irm https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.ps1 | iex
```

Open a new PowerShell window after installing. In Windows Terminal, run `aniterm particles on` for the [smooth GPU effects](#smooth-effects-particles). Change an animation by name, or edit the config file.

```powershell
aniterm typing blink          # set one animation
aniterm tab typeout           # "tab" is an alias for completion
aniterm speed 1.5             # 0.25 to 4, 1 is the default
aniterm off                   # turn everything off (aniterm on turns it back on)
aniterm preview               # watch the text-character animations in this terminal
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
| completion | `blur` | the completed text comes into focus out of a blur |
| completion | `keycap` | when you pause and Tab has a suggestion, a Tab keycap pulses |
| completion | `none` | no animation |
| history | `wipe` (default) | the recalled command is revealed from the left |
| history | `blur` | the recalled command comes into focus out of a blur |
| history | `typeout` | the current line is erased, then the recalled command is typed out |
| history | `scramble` | the recalled command resolves out of noise |
| history | `particles` | the old command disintegrates into dust and the recalled one gathers out of it |
| history | `none` | no animation |

Terminals draw text in character cells, so blur, spring and tracking are made from block glyphs, capitals and spaces. In Windows Terminal the same styles are drawn smoothly by the GPU instead (see below).

**Seeing them.**

- `backspace accelerate` shows best on **Ctrl+Backspace**, which deletes a whole word. A single Backspace just lingers briefly before the letter goes.
- `tab ghost` and `tab keycap` appear when you pause for about half a second at the end of a line, and only if Tab has a suggestion that extends what you typed. The hint is painted on screen only: pressing Enter runs just what you typed. These two have no animation when Tab is pressed.
- The pause hint runs PowerShell's Tab completion for you. A slow completer (a network path, for example) can delay the next keystroke.

## Power mode

On by default. `aniterm power off` turns it off and keeps the other animations.

| when you | you see |
|---|---|
| type | the letter flashes, sparks fly off the cursor |
| delete | a red burst |
| move (arrows, Home, End, Ctrl+arrows) | a trail across the text the cursor jumped over |
| select (Shift+arrows, Shift+Home/End, Ctrl+A) | a bright wave across the selection |

Colors follow your theme. Sparks only use blank cells around the cursor, so they never cover text, and there are fewer of them where the screen is full. Effects are skipped while a key is held or you type fast, and on lines with non-ASCII characters. The cursor and word keys keep whatever they were already bound to.

## Smooth effects (particles)

Every animation style above has a smooth version drawn by a pixel shader, in the text's own color (the `ghost` and `keycap` pause hints stay plain text). **Windows Terminal only.** Choosing a style from inside Windows Terminal turns its smooth version on; `aniterm particles on` turns on every effect, and `aniterm particles off` goes back to the text-character versions.

```powershell
aniterm particles on               # every effect
aniterm particles submit move      # only these
aniterm particles off
```

| effect | when you | you see |
|---|---|---|
| `typing` | type | the letter animates in your typing style; with `blur`, several come into focus at once |
| `tab` | complete | the new text arrives from left to right in your tab style |
| `history` | press up or down | the recalled command arrives from left to right in your history style |
| `delete` | delete | the text leaves in your backspace style |
| `submit` | press Enter | the command blurs away from right to left, then returns |
| `move` | move the cursor | a smear follows the cursor |
| `select` | select | a band of light crosses the selection |

Each effect you turn on replaces that event's text animation or power effect. Text keeps its own color; the cursor smear and selection light follow your theme. `aniterm speed` applies.

- Turning particles on sets `experimental.pixelShaderPath` for every profile in Windows Terminal's `settings.json` (backed up first). A pixel shader of your own is never replaced. `aniterm particles off` clears it.
- While an effect runs, aniterm uses eight cells at the top right to tell the shader what to draw, and puts them back afterwards.
- Lines with non-ASCII characters or several rows of input are not animated. A key press ends the running effect, except that typed letters carry on animating as you type.
- The effect on Enter delays the command by its length (0.65 s at speed 1).

## Themes and opacity

```powershell
aniterm theme                  # list themes, then pick one and an opacity
aniterm theme dracula          # set a theme
aniterm theme nord 80          # theme and opacity together
aniterm opacity 70             # 0 to 100, theme unchanged
aniterm theme off              # put your earlier colors and opacity back
```

Themes: `tornedo`, `mocha`, `latte`, `macchiato`, `frappe`, `nord`, `tokyonight`, `dracula`, `gruvbox`, `rosepine`. The palettes come from Tornedo; the Catppuccin, Nord, Tokyo Night, Dracula, Gruvbox and Rose Pine palettes belong to their authors.

Your choice stays until you change it. Themes and opacity **need Windows Terminal**, and aniterm sets them by editing its `settings.json`:

- They become the default for **every profile**, including cmd and Git Bash. A profile with its own color scheme or opacity keeps it, and aniterm names those profiles.
- Only the color scheme, the opacity and the added `aniterm …` schemes change. Your comments and other settings stay as they were.
- Before the first change the file is copied to `settings.json.aniterm.bak`.
- `aniterm theme off` and `aniterm uninstall` restore the earlier color scheme and opacity. The added schemes stay in the list.
- Whether a see-through background is also blurred is your own `useAcrylic` setting.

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
  },
  "power": true,
  "theme": "dracula",
  "opacity": 80,
  "particles": ["typing", "delete", "tab", "history", "submit", "move", "select"]
}
```

Changes apply on the next keystroke. Nothing needs restarting. The exception: editing `theme`, `opacity` or `particles` here does not change Windows Terminal, so use the commands for those.

## Performance

With text-character animations, each animated keystroke or cursor move starts one short process (`aniterm frames`), a few tens of milliseconds; they are skipped while keys arrive quickly. Smooth effects are drawn by the GPU and start no process per keystroke. Either way, fast typing does not wait for them.

## Commands

| command | does |
|---|---|
| `aniterm install` | write the hook and add one marked block to your PowerShell profile |
| `aniterm uninstall` | remove the hook and block |
| `aniterm <kind> <style>` | set an animation (`aniterm set <kind> <style>` is the same) |
| `aniterm speed <n>` | playback speed |
| `aniterm power on` / `off` | sparks, glow and cursor trails |
| `aniterm particles on` / `off` / `<effect...>` | smooth GPU effects |
| `aniterm theme [name [opacity]]` | pick or set a theme; `theme off` undoes it |
| `aniterm opacity <0-100>` | background opacity |
| `aniterm on` / `aniterm off` | enable or disable |
| `aniterm styles [--markdown]` | list every animation and style |
| `aniterm preview [kind]` | show animations in this terminal |
| `aniterm status` | show settings and whether the hook is installed |
| `aniterm edit` / `aniterm config` | edit the file / print its path |
| `aniterm reset` | restore default animations and turn smooth effects off (theme and opacity stay) |
| `aniterm version` | print the version |

The hook stores the path of the binary it was installed with. If you move aniterm, run `aniterm install` again.

## Uninstall

```powershell
aniterm uninstall      # removes the hook and profile block, and restores Windows Terminal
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
internal/frames/     turns "line A became line B" into timed frames and effects
internal/theme/      color themes and the Windows Terminal settings edit
internal/hooks/      the PowerShell script and particle shader (embedded)
internal/install/    writes the hook and edits profiles, reversibly
install.ps1           irm installer for Windows
```

The hook passes the old and new line to `aniterm frames` and plays the result. The animation logic lives in Go.

## License

Copyright (C) 2026 debarjunthakur.

aniterm is free software under the [GNU General Public License, version 3](LICENSE) or any later version. In short:

- You may use it for anything, free of charge, and change it as you like.
- If you share it, changed or not, you must keep the copyright and license notices and offer the source code under the same license. It cannot be turned into closed-source software.
- It comes with no warranty.

The [LICENSE](LICENSE) file is the binding text. Versions up to and including 1.0.0 were published as MIT.
