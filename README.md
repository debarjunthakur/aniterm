# aniterm

Animations, themes and wallpapers for PowerShell on Windows.

![aniterm demo: typing, delete, completion and history effects, wallpapers and themes](src/aniterm-demo.gif)

- Short effects for typing, deleting, tab completion and history
- Smooth GPU effects in Windows Terminal
- Power mode: sparks and cursor trails
- 50 color themes and adjustable opacity
- Your picture as a wallpaper, as it is or as ASCII art

## Install

```powershell
irm https://raw.githubusercontent.com/debarjunthakur/aniterm/main/install.ps1 | iex
```

Open a new PowerShell window afterwards. Run the same command to upgrade.

**Needs** PowerShell 7 or Windows PowerShell 5.1 with PSReadLine (included with both). Smooth effects, themes, opacity and wallpapers also need Windows Terminal. cmd.exe, Git Bash, Linux and macOS are not supported.

## Quick start

```powershell
aniterm particles on              # smooth GPU effects
aniterm theme dracula 85          # theme and opacity
aniterm wallpaper desktop ascii   # desktop wallpaper as ASCII art
aniterm typing blink              # change one animation
```

## Animations

```powershell
aniterm <kind> <style>    # kinds: typing, backspace, completion (or tab), history
aniterm speed 1.5         # 0.25 to 4, default 1
aniterm preview           # watch the text-character versions
aniterm off               # disable (aniterm on enables)
```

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

- `accelerate` shows best on **Ctrl+Backspace**, which deletes a whole word.
- `ghost` and `keycap` appear after a half-second pause at the end of a line, when Tab has a suggestion that extends your text. Enter runs only what you typed. A slow completer (a network path, for example) can delay the next keystroke.
- Without smooth effects, `blur`, `spring` and `tracking` are approximated with block glyphs, capitals and spaces.

## Smooth effects

A pixel shader draws every style above smoothly, in the text's own color. The `ghost` and `keycap` hints stay plain text.

```powershell
aniterm particles on               # every effect
aniterm particles submit move      # only these
aniterm particles off              # back to text-character versions
```

| effect | when you | you see |
|---|---|---|
| `typing` | type | your typing style |
| `tab` | complete | your tab style, left to right |
| `history` | press up or down | your history style, left to right |
| `delete` | delete | your backspace style |
| `submit` | press Enter | the command blurs away, then returns |
| `move` | move the cursor | a smear follows the cursor |
| `select` | select | a band of light crosses the selection |

- Choosing a style inside Windows Terminal turns on its smooth version.
- Each effect replaces that event's text animation or power effect.
- This sets `experimental.pixelShaderPath` in Windows Terminal. A shader of your own is never replaced.
- While an effect runs, eight cells at the top right carry instructions to the shader.
- Lines with non-ASCII characters or several rows of input are not animated.
- The Enter effect delays the command by 0.65 s at speed 1.

## Power mode

On by default. `aniterm power off` turns it off.

| when you | you see |
|---|---|
| type | the letter flashes and sparks fly off the cursor |
| delete | a red burst |
| move (arrows, Home, End, Ctrl+arrows) | a trail across the text you jumped over |
| select (Shift+arrows, Shift+Home/End, Ctrl+A) | a bright wave across the selection |

Colors follow your theme. Sparks never cover text. Effects are skipped while you type fast and on lines with non-ASCII characters. Your key bindings are kept.

## Themes and opacity

```powershell
aniterm theme                  # pick from a list with color swatches
aniterm theme nord 80          # theme, and optionally opacity
aniterm opacity 70             # 0 to 100, theme unchanged
aniterm theme off              # restore your earlier colors and opacity
```

`tornedo`, `mocha`, `latte`, `macchiato`, `frappe`, `nord`, `tokyonight`, `dracula`, `gruvbox`, `rosepine`, `kanagawa`, `kanagawadragon`, `kanagawalotus`, `everforest`, `everforestlight`, `solarized`, `solarizedlight`, `onedark`, `onelight`, `onehalfdark`, `onehalflight`, `monokai`, `monokairemastered`, `ristretto`, `ayu`, `ayumirage`, `ayulight`, `nightowl`, `rosepinemoon`, `rosepinedawn`, `githubdark`, `githublight`, `nightfox`, `carbonfox`, `materialocean`, `flexoki`, `flexokilight`, `synthwave`, `matrix`, `tokyostorm`, `gruvboxlight`, `melange`, `iceberg`, `oxocarbon`, `cyberpunk`, `snazzy`, `cobalt2`, `horizon`, `moonfly`, `zenburn`

## Wallpaper

```powershell
aniterm wallpaper C:\pics\hills.jpg          # the picture as it is
aniterm wallpaper desktop 40                 # your desktop wallpaper
aniterm wallpaper C:\pics\hills.jpg ascii    # ASCII art in the picture's colors
aniterm wallpaper desktop ascii-theme        # ASCII art in your theme's accent color
aniterm wallpaper 20                         # change only the transparency
aniterm wallpaper off                        # restore your earlier background
```

The number is **transparency**, not opacity:

| value | picture |
|---|---|
| `0` | fully visible |
| `20` to `40` | good for ASCII art |
| `70` | faint (default) |
| `100` | invisible |

- Pictures can be PNG, JPEG, GIF, BMP, TIFF or ICO. ASCII art needs PNG, JPEG or GIF (first frame).
- ASCII art is redrawn when you change the theme.
- ASCII art from `desktop` is a snapshot. Run the command again after changing your wallpaper.
- Stretch and alignment follow your Windows Terminal settings.

## What changes in Windows Terminal

Themes, opacity, wallpapers and smooth effects edit Terminal's `settings.json`:

- They apply to **every profile**. A profile with its own color scheme, opacity or background image keeps it. aniterm names those profiles when you set one.
- Your comments and other settings stay as they are.
- The file is first copied to `settings.json.aniterm.bak`.
- The `off` commands and `aniterm uninstall` undo the changes. Added color schemes stay in the list.
- Background blur is your own `useAcrylic` setting.

## Settings

Stored in `%APPDATA%\aniterm\config.json`:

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
  "wallpaper": { "image": "desktop", "style": "ascii", "transparency": 70 },
  "particles": ["typing", "delete", "tab", "history", "submit", "move", "select"]
}
```

Edits apply on the next keystroke, except `theme`, `opacity`, `wallpaper` and `particles`: use the commands for those. An invalid file turns animations off, so a typo never breaks your prompt. `aniterm status` shows the error.

## Commands

| command | does |
|---|---|
| `aniterm install` / `uninstall` | add or remove the PowerShell hook |
| `aniterm <kind> <style>` | set an animation (same as `aniterm set`) |
| `aniterm speed <n>` | playback speed |
| `aniterm on` / `off` | enable or disable |
| `aniterm power on` / `off` | sparks, glow and cursor trails |
| `aniterm particles on` / `off` / `<effect...>` | smooth GPU effects |
| `aniterm theme [name [opacity]]` / `theme off` | set or undo a theme |
| `aniterm opacity <0-100>` | background opacity |
| `aniterm wallpaper <image\|desktop> [0-100] [ascii\|ascii-theme]` | set a wallpaper |
| `aniterm wallpaper <0-100>` / `off` | change its transparency, or remove it |
| `aniterm styles [--markdown]` | list animations and styles |
| `aniterm preview [kind]` | show animations in this terminal |
| `aniterm status` | show settings and hook state |
| `aniterm edit` / `config` | edit the settings file, or print its path |
| `aniterm reset` | default animations, smooth effects off; theme, opacity and wallpaper stay |
| `aniterm version` | print the version |

## Limits and performance

- Only the PowerShell prompt line is animated. Commands you run there are covered; full-screen programs such as vim or Claude Code draw their own screen.
- Text-character animations start one short process per animated keystroke (a few tens of milliseconds). Smooth effects start none. Fast typing never waits.
- The hook stores the path of aniterm. If you move it, run `aniterm install` again.

## Uninstall

```powershell
aniterm uninstall
```

This removes the hook and restores Windows Terminal. Then delete `%LOCALAPPDATA%\Programs\aniterm` and remove it from your user PATH. `aniterm config` shows where your settings file is.

## Development

```powershell
go test ./...
go build -o aniterm.exe ./cmd/aniterm
pip install pywinpty
python test/shell/pwsh_test.py aniterm.exe internal/hooks/scripts/aniterm.ps1
```

| path | holds |
|---|---|
| `cmd/aniterm` | command line |
| `internal/styles` | the one list of kinds and styles |
| `internal/config` | the JSON settings |
| `internal/frames` | turns "line A became line B" into timed frames and effects |
| `internal/theme` | themes and Windows Terminal edits |
| `internal/wallpaper` | ASCII art rendering |
| `internal/hooks` | PowerShell script and shader (embedded) |
| `internal/install` | writes the hook and edits profiles, reversibly |
| `install.ps1` | installer |

## License

[MIT](LICENSE).

The first ten themes come from Tornedo, the rest from [iTerm2-Color-Schemes](https://github.com/mbadolato/iTerm2-Color-Schemes), both MIT. Each palette belongs to its theme's author. Where a selection color would hide selected text, aniterm uses a dimmer one.
