package main

import (
	"bufio"
	"errors"
	"fmt"
	"image/color"
	"io"
	"strconv"
	"strings"

	"aniterm/internal/config"
	"aniterm/internal/theme"
)

// cmdTheme handles "theme", "theme <name> [opacity]" and "theme off".
// With no arguments it lists the themes and asks.
func cmdTheme(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 2 {
		return fail(stderr, "usage: aniterm theme [name [opacity] | off]")
	}
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	var name, opacity string
	if len(args) > 0 {
		name = args[0]
		if len(args) == 2 {
			opacity = args[1]
		}
	} else {
		listThemes(stdout, c)
		in := bufio.NewReader(stdin)
		ask := func(question string) string {
			fmt.Fprint(stdout, question)
			line, _ := in.ReadString('\n')
			return strings.TrimSpace(line)
		}
		name = ask("Theme number or name (Enter keeps the current one): ")
		if n, err := strconv.Atoi(name); err == nil {
			if n < 1 || n > len(theme.List) {
				return fail(stderr, fmt.Sprintf("theme number must be 1 to %d", len(theme.List)))
			}
			name = theme.List[n-1].Name
		}
		opacity = ask("Opacity 0-100 (Enter keeps the current one): ")
		if name == "" && opacity == "" {
			fmt.Fprintln(stdout, "nothing changed")
			return 0
		}
	}
	if name == "off" {
		return themeOff(c, stdout, stderr)
	}
	var picked *theme.Theme
	if name != "" {
		t, err := theme.Lookup(name)
		if err != nil {
			return fail(stderr, err.Error())
		}
		picked = &t
	}
	var level *int
	if opacity != "" {
		n, err := strconv.Atoi(strings.TrimSuffix(opacity, "%"))
		if err != nil || n < 0 || n > 100 {
			return fail(stderr, "opacity must be a whole number from 0 to 100")
		}
		level = &n
	}
	return applyTheme(c, picked, level, stdout, stderr)
}

func applyTheme(c config.Config, t *theme.Theme, opacity *int, stdout, stderr io.Writer) int {
	paths := theme.SettingsPaths()
	if len(paths) == 0 {
		return fail(stderr, "Windows Terminal settings not found; themes and opacity need Windows Terminal (open it once first)")
	}
	var msg []string
	if t != nil {
		c.Theme = t.Name
		msg = append(msg, "theme: "+t.Label)
	}
	if opacity != nil {
		c.Opacity = opacity
		msg = append(msg, fmt.Sprintf("opacity: %d%%", *opacity))
	}
	for _, p := range paths {
		overriding, err := theme.Apply(p, t, opacity)
		if err != nil {
			fmt.Fprintln(stderr, "aniterm: cannot update Windows Terminal:", err)
			return 1
		}
		fmt.Fprintln(stdout, "updated:", p)
		noteOverrides(stdout, overriding)
	}
	if t != nil {
		redrawWallpaper(c, stderr)
	}
	return save(c, stdout, stderr, strings.Join(msg, ", "))
}

func noteOverrides(w io.Writer, profiles []string) {
	if len(profiles) > 0 {
		fmt.Fprintf(w, "note: these profiles have their own setting, which wins: %s\n", strings.Join(profiles, ", "))
	}
}

// restoreTerminal puts the colors and opacity back as they were and forgets the choice.
func restoreTerminal(c *config.Config) error {
	var errs []error
	for _, p := range theme.SettingsPaths() {
		errs = append(errs, theme.Restore(p, theme.Parts{Scheme: true, Opacity: c.Opacity != nil}, c.Wallpaper != nil))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	c.Theme, c.Opacity = "", nil
	return nil
}

func themeOff(c config.Config, stdout, stderr io.Writer) int {
	if err := restoreTerminal(&c); err != nil {
		fmt.Fprintln(stderr, "aniterm: cannot restore Windows Terminal:", err)
		return 1
	}
	redrawWallpaper(c, stderr)
	return save(c, stdout, stderr, "theme off: your earlier colors and opacity are back")
}

// rgb reads a #rrggbb color.
func rgb(hex string) color.NRGBA {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
}

func listThemes(w io.Writer, c config.Config) {
	swatch := func(hex string) string {
		c := rgb(hex)
		return fmt.Sprintf("\x1b[48;2;%d;%d;%dm  \x1b[0m", c.R, c.G, c.B)
	}
	for i, t := range theme.List {
		mark := " "
		if t.Name == c.Theme {
			mark = "*"
		}
		fmt.Fprintf(w, "%s %2d  %-17s %-21s ", mark, i+1, t.Name, t.Label)
		for _, hex := range []string{t.Bg, t.Fg, t.Accent, t.Red, t.Green, t.Blue, t.Magenta, t.Cyan} {
			fmt.Fprint(w, swatch(hex))
		}
		fmt.Fprintln(w)
	}
}
