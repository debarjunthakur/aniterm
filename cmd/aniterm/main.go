// Command aniterm adds small animations to the PowerShell prompt line.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"aniterm/internal/config"
	"aniterm/internal/frames"
	"aniterm/internal/hooks"
	"aniterm/internal/install"
	"aniterm/internal/styles"
	"aniterm/internal/theme"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "1.1.1-dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

const usage = `aniterm %s: animations for the PowerShell prompt line

Usage:
  aniterm install               add animations to PowerShell
  aniterm uninstall             remove them again
  aniterm typing <style>        set an animation (also: backspace, tab, history)
  aniterm set <kind> <style>    same, spelled out
  aniterm speed <n>             playback speed, 0.25 to 4 (1 is the default)
  aniterm on | off              turn animations on or off
  aniterm power on | off        sparks, glow and cursor trails
  aniterm particles on | off    smooth GPU effects (Windows Terminal)
  aniterm particles <effect...> only these: typing delete tab history submit move select
  aniterm theme                 pick a theme and opacity from a list
  aniterm theme <name> [0-100]  set the theme (and opacity); "theme off" undoes it
  aniterm opacity <0-100>       how solid the terminal background is
  aniterm wallpaper <image|desktop> [0-100] [ascii|ascii-theme]
                                picture behind the text; the number is its transparency
  aniterm wallpaper <0-100>     change the transparency; "wallpaper off" undoes it
  aniterm styles                list every animation and style
  aniterm preview [kind]        show an animation in this terminal
  aniterm status                show current settings and whether the hook is installed
  aniterm edit                  open the config file in $EDITOR
  aniterm config                print the config file path
  aniterm reset                 restore the default settings
  aniterm version

Kinds: typing, backspace, completion (tab), history (up/down arrows).
`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stdout, usage, version)
		return 0
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "-h", "--help", "help":
		fmt.Fprintf(stdout, usage, version)
		return 0
	case "version", "-v", "--version":
		fmt.Fprintln(stdout, version)
		return 0
	case "frames":
		return cmdFrames(rest, stdin, stdout, stderr)
	case "styles":
		return cmdStyles(rest, stdout)
	case "set":
		if len(rest) != 2 {
			return fail(stderr, "usage: aniterm set <kind> <style>")
		}
		return cmdSet(rest[0], rest[1], stdout, stderr)
	case "speed":
		return cmdSpeed(rest, stdout, stderr)
	case "on", "off":
		return cmdEnabled(cmd == "on", stdout, stderr)
	case "power":
		return cmdPower(rest, stdout, stderr)
	case "particles":
		return cmdParticles(rest, stdout, stderr)
	case "theme", "themes":
		return cmdTheme(rest, stdin, stdout, stderr)
	case "opacity":
		if len(rest) != 1 {
			return fail(stderr, "usage: aniterm opacity <0-100>")
		}
		return cmdTheme([]string{"", rest[0]}, stdin, stdout, stderr)
	case "wallpaper":
		return cmdWallpaper(rest, stdout, stderr)
	case "status":
		return cmdStatus(stdout, stderr)
	case "preview":
		return cmdPreview(rest, stdout, stderr)
	case "config":
		fmt.Fprintln(stdout, config.Path())
		return 0
	case "edit":
		return cmdEdit(stderr)
	case "reset":
		return cmdReset(stdout, stderr)
	case "install":
		return cmdInstall(stdout, stderr)
	case "uninstall":
		return cmdUninstall(stdout, stderr)
	}
	// Shorthand: "aniterm typing glitch" or "aniterm tab scramble".
	if len(rest) == 1 {
		if _, err := styles.ParseKind(cmd); err == nil {
			return cmdSet(cmd, rest[0], stdout, stderr)
		}
	}
	return fail(stderr, fmt.Sprintf("unknown command %q (run aniterm --help)", cmd))
}

func fail(stderr io.Writer, msg string) int {
	fmt.Fprintln(stderr, "aniterm:", msg)
	return 2
}

func loadOrFail(stderr io.Writer) (config.Config, bool) {
	c, err := config.Load(config.Path())
	if err != nil {
		fmt.Fprintln(stderr, "aniterm: cannot read settings:", err)
		fmt.Fprintln(stderr, "aniterm: fix the file (aniterm edit) or run: aniterm reset")
		return c, false
	}
	return c, true
}

func save(c config.Config, stdout, stderr io.Writer, msg string) int {
	if err := config.Save(config.Path(), c); err != nil {
		fmt.Fprintln(stderr, "aniterm: cannot save settings:", err)
		return 1
	}
	fmt.Fprintln(stdout, msg)
	return 0
}

// cmdFrames is the internal entry point the shell hook calls. It reads the
// before and after lines on stdin and prints frames, then any power-mode effect.
// The "hint" kind returns the text to draw after the cursor before Tab is pressed.
// "move" and "select" have an effect only. Any error prints nothing
// and exits 0, so a broken config can never break the user's shell.
func cmdFrames(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return 0
	}
	cfg, err := config.Load(config.Path())
	if err != nil || !cfg.Enabled {
		return 0
	}
	from, to, cursor, screen := readInput(stdin)
	var fs []frames.Frame
	event := frames.Event(args[0])
	switch args[0] {
	case "hint":
		fs = frames.Hint(cfg.Style(styles.Completion), suffixOf(from, to), cfg.Speed)
	case "move", "select":
	default:
		kind, err := styles.ParseKind(args[0])
		if err != nil {
			return 0
		}
		event = frames.Event(kind)
		fs, err = frames.Generate(kind, cfg.Style(kind), frames.Input{From: from, To: to, Cursor: cursor},
			frames.Options{Speed: cfg.Speed})
		if err != nil {
			return 0
		}
	}
	err = frames.Write(stdout, fs)
	if sc, ok := frames.ParseScreen(screen); ok && cfg.Power && err == nil {
		err = frames.WriteEffect(stdout, frames.Power(event, to, cursor, sc, paletteFor(cfg.Theme), cfg.Speed, nil))
	}
	if err != nil {
		fmt.Fprintln(stderr, "aniterm:", err)
	}
	return 0
}

// paletteFor picks the effect colors. Without a theme they are Tornedo's.
func paletteFor(name string) frames.Palette {
	t, err := theme.Lookup(name)
	if err != nil {
		t = theme.List[0]
	}
	return frames.Palette{Bg: t.Bg, Accent: t.Accent, Hot: t.Red, Second: t.Cyan}
}

// suffixOf is what to holds beyond the length of from.
func suffixOf(from, to string) string {
	n, r := len([]rune(from)), []rune(to)
	if n > len(r) {
		return ""
	}
	return string(r[n:])
}

// readInput reads: from line, to line, cursor line and screen line (both optional).
func readInput(r io.Reader) (from, to string, cursor int, screen string) {
	cursor = -1
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var lines []string
	for sc.Scan() && len(lines) < 4 {
		lines = append(lines, strings.TrimSuffix(sc.Text(), "\r"))
	}
	if len(lines) > 0 {
		from = lines[0]
	}
	if len(lines) > 1 {
		to = lines[1]
	}
	if len(lines) > 2 {
		if n, err := strconv.Atoi(strings.TrimSpace(lines[2])); err == nil {
			cursor = n
		}
	}
	if len(lines) > 3 {
		screen = lines[3]
	}
	return from, to, cursor, screen
}

func cmdSet(kindArg, styleArg string, stdout, stderr io.Writer) int {
	kind, err := styles.ParseKind(kindArg)
	if err != nil {
		return fail(stderr, err.Error())
	}
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	if styleArg == "random" {
		styleArg = pickRandom(kind)
	}
	if err := c.SetStyle(kind, styleArg); err != nil {
		return fail(stderr, err.Error())
	}
	smooth(&c, kind, styleArg, stderr)
	return save(c, stdout, stderr, fmt.Sprintf("%s animation: %s", kind, styleArg))
}

func pickRandom(kind styles.Kind) string {
	list := styles.For(kind)
	return list[int(time.Now().UnixNano())%len(list)].Name
}

func cmdSpeed(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		c, ok := loadOrFail(stderr)
		if !ok {
			return 1
		}
		fmt.Fprintf(stdout, "%g\n", c.Speed)
		return 0
	}
	v, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		return fail(stderr, "speed must be a number, e.g. 1.5")
	}
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	if err := c.SetSpeed(v); err != nil {
		return fail(stderr, err.Error())
	}
	return save(c, stdout, stderr, fmt.Sprintf("speed: %g", v))
}

func cmdEnabled(on bool, stdout, stderr io.Writer) int {
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	c.Enabled = on
	state := "off"
	if on {
		state = "on"
	}
	return save(c, stdout, stderr, "animations "+state)
}

func cmdPower(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || (args[0] != "on" && args[0] != "off") {
		return fail(stderr, "usage: aniterm power on | off")
	}
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	c.Power = args[0] == "on"
	return save(c, stdout, stderr, "power mode "+args[0])
}

// cmdReset restores the animation settings. Theme and wallpaper stay, since the terminal still has them.
func cmdReset(stdout, stderr io.Writer) int {
	c := config.Default()
	if old, err := config.Load(config.Path()); err == nil {
		c.Theme, c.Opacity, c.Wallpaper = old.Theme, old.Opacity, old.Wallpaper
	}
	return save(c, stdout, stderr, "settings restored to defaults (theme, opacity and wallpaper kept)")
}

func cmdStyles(args []string, stdout io.Writer) int {
	markdown := len(args) > 0 && args[0] == "--markdown"
	if markdown {
		fmt.Fprintln(stdout, "| animation | style | what it does |")
		fmt.Fprintln(stdout, "|---|---|---|")
	}
	for _, k := range styles.Kinds {
		for _, s := range styles.For(k) {
			marker := ""
			if s.Name == styles.Default(k) {
				marker = " (default)"
			}
			if markdown {
				fmt.Fprintf(stdout, "| %s | `%s`%s | %s |\n", k, s.Name, marker, s.Description)
				continue
			}
			fmt.Fprintf(stdout, "%-11s %-10s %s%s\n", k, s.Name, s.Description, marker)
		}
	}
	return 0
}

// samples are the example edits used by preview, one per kind.
var samples = map[styles.Kind][2]string{
	styles.Typing:     {"hello, wor", "hello, world"},
	styles.Backspace:  {"hello, world", "hello, wor"},
	styles.Completion: {"git sta", "git status"},
	styles.History:    {"ls -la", "git status"},
}

func cmdPreview(args []string, stdout, stderr io.Writer) int {
	c := config.Default()
	if cfg, err := config.Load(config.Path()); err == nil {
		c = cfg
	}
	kinds := styles.Kinds
	if len(args) == 1 {
		k, err := styles.ParseKind(args[0])
		if err != nil {
			return fail(stderr, err.Error())
		}
		kinds = []styles.Kind{k}
	}
	for _, k := range kinds {
		pair := samples[k]
		from, to := pair[0], pair[1]
		fmt.Fprintf(stdout, "%s (%s):\n", k, c.Style(k))
		fs, err := frames.Generate(k, c.Style(k), frames.Input{From: from, To: to, Cursor: -1}, frames.Options{Speed: c.Speed})
		if err != nil {
			return fail(stderr, err.Error())
		}
		if len(fs) == 0 {
			fmt.Fprintf(stdout, "  %s\n", to)
			continue
		}
		if k == styles.Completion {
			for _, f := range frames.Hint(c.Style(k), suffixOf(from, to), c.Speed) {
				fmt.Fprintf(stdout, "\r\x1b[K  %s\x1b[90m%s\x1b[0m", from, f.Text)
				time.Sleep(time.Duration(f.DelayMs) * time.Millisecond)
			}
			time.Sleep(400 * time.Millisecond)
		}
		for _, f := range fs {
			fmt.Fprintf(stdout, "\r\x1b[K  %s", f.Text)
			time.Sleep(time.Duration(f.DelayMs) * time.Millisecond)
		}
		fmt.Fprintf(stdout, "\r\x1b[K  %s\n\n", to)
	}
	return 0
}

func cmdStatus(stdout, stderr io.Writer) int {
	path := config.Path()
	fmt.Fprintln(stdout, "config:  ", path)
	c, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stdout, "status:  settings file has an error:", err)
		return 1
	}
	state := "on"
	if !c.Enabled {
		state = "off"
	}
	fmt.Fprintln(stdout, "enabled: ", state)
	fmt.Fprintf(stdout, "speed:      %g\n", c.Speed)
	for _, k := range styles.Kinds {
		fmt.Fprintf(stdout, "%-11s %s\n", k+":", c.Style(k))
	}
	power, name, opacity := "off", "not set", "not set"
	if c.Power {
		power = "on"
	}
	if c.Theme != "" {
		name = c.Theme
	}
	if c.Opacity != nil {
		opacity = fmt.Sprintf("%d%%", *c.Opacity)
	}
	fmt.Fprintf(stdout, "power:      %s\ntheme:      %s\nopacity:    %s\n", power, name, opacity)
	fmt.Fprintf(stdout, "particles:  %s\n", particleList(c))
	fmt.Fprintf(stdout, "wallpaper:  %s\n", describeWallpaper(c.Wallpaper))
	status := "not installed"
	if _, err := os.Stat(filepath.Join(install.DefaultDataDir(), "hooks", hooks.FileName)); err == nil {
		status = "installed"
	}
	fmt.Fprintln(stdout, "hook:    ", status)
	return 0
}

func cmdEdit(stderr io.Writer) int {
	path := config.Path()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := config.Save(path, config.Default()); err != nil {
			return fail(stderr, err.Error())
		}
	}
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
		if runtime.GOOS == "windows" {
			editor = "notepad"
		}
	}
	parts := strings.Fields(editor)
	cmd := exec.Command(parts[0], append(parts[1:], path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, stderr
	if err := cmd.Run(); err != nil {
		return fail(stderr, "editor failed: "+err.Error())
	}
	if _, err := config.Load(path); err != nil {
		fmt.Fprintln(stderr, "aniterm: the file has an error:", err)
		return 1
	}
	return 0
}

func envFor() (install.Env, error) {
	bin, err := os.Executable()
	if err != nil {
		return install.Env{}, err
	}
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		bin = resolved
	}
	return install.DefaultEnv(bin)
}

func cmdInstall(stdout, stderr io.Writer) int {
	if _, err := os.Stat(config.Path()); os.IsNotExist(err) {
		if err := config.Save(config.Path(), config.Default()); err != nil {
			return fail(stderr, err.Error())
		}
	}
	env, err := envFor()
	if err != nil {
		return fail(stderr, err.Error())
	}
	actions, err := install.Install(env)
	for _, a := range actions {
		if a.Path != "" {
			fmt.Fprintf(stdout, "%s: %s\n", a.Status, a.Path)
		} else {
			fmt.Fprintln(stdout, a.Status)
		}
	}
	if err != nil {
		return fail(stderr, err.Error())
	}
	fmt.Fprintln(stdout, "Open a new PowerShell window to see the animations.")
	return 0
}

func cmdUninstall(stdout, stderr io.Writer) int {
	env, err := envFor()
	if err != nil {
		return fail(stderr, err.Error())
	}
	actions, err := install.Uninstall(env)
	for _, a := range actions {
		fmt.Fprintf(stdout, "%s: %s\n", a.Status, a.Path)
	}
	if err != nil {
		return fail(stderr, err.Error())
	}
	for _, p := range theme.SettingsPaths() {
		if err := theme.SetShader(p, ""); err != nil {
			return fail(stderr, err.Error())
		}
	}
	if c, err := config.Load(config.Path()); err == nil {
		if c.Wallpaper != nil {
			if code := wallpaperOff(c, stdout, stderr); code != 0 {
				return code
			}
			c.Wallpaper = nil
		}
		if c.Theme != "" || c.Opacity != nil {
			if code := themeOff(c, stdout, stderr); code != 0 {
				return code
			}
		}
	}
	fmt.Fprintln(stdout, "Done. Your settings file was kept; delete it with: rm \""+config.Path()+"\"")
	return 0
}
