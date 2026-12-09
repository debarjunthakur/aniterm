package main

import (
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"aniterm/internal/config"
	"aniterm/internal/install"
	"aniterm/internal/theme"
	"aniterm/internal/wallpaper"
)

const wallpaperUsage = "usage: aniterm wallpaper <image|desktop> [0-100] [ascii|ascii-theme] | <0-100> | off"

const defaultTransparency = 70

// pictureTypes are what Windows Terminal can show. The ASCII styles read only some of them.
var pictureTypes = []string{".png", ".jpg", ".jpeg", ".gif", ".bmp", ".tif", ".tiff", ".ico"}

func transparencyOf(arg string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSuffix(arg, "%"))
	return n, err == nil && n >= 0 && n <= 100
}

// cmdWallpaper handles "wallpaper <picture> [transparency] [style]", "wallpaper <transparency>"
// and "wallpaper off". With no arguments it shows the current setting.
func cmdWallpaper(args []string, stdout, stderr io.Writer) int {
	c, ok := loadOrFail(stderr)
	if !ok {
		return 1
	}
	if len(args) == 0 {
		fmt.Fprintf(stdout, "wallpaper: %s\n%s\n", describeWallpaper(c.Wallpaper), wallpaperUsage)
		return 0
	}
	if args[0] == "off" {
		if len(args) != 1 {
			return fail(stderr, wallpaperUsage)
		}
		return wallpaperOff(c, stdout, stderr)
	}
	w := config.Wallpaper{Style: "image", Transparency: defaultTransparency}
	if c.Wallpaper != nil {
		w.Transparency = c.Wallpaper.Transparency
	}
	if n, ok := transparencyOf(args[0]); ok && len(args) == 1 {
		if c.Wallpaper == nil {
			return fail(stderr, "no wallpaper set yet; "+wallpaperUsage)
		}
		w = *c.Wallpaper
		w.Transparency = n
	} else {
		for _, a := range args[1:] {
			if a == "ascii" || a == "ascii-theme" {
				w.Style = a
			} else if w.Transparency, ok = transparencyOf(a); !ok {
				return fail(stderr, wallpaperUsage)
			}
		}
		image, err := pictureArg(args[0])
		if err != nil {
			return fail(stderr, err.Error())
		}
		w.Image = image
	}
	if err := showWallpaper(c.Theme, w, stdout); err != nil {
		fmt.Fprintln(stderr, "aniterm: cannot set the wallpaper:", err)
		return 1
	}
	c.Wallpaper = &w
	return save(c, stdout, stderr, "wallpaper: "+describeWallpaper(&w))
}

func pictureArg(arg string) (string, error) {
	if strings.EqualFold(arg, "desktop") {
		return "desktop", nil
	}
	path, err := filepath.Abs(arg)
	if err != nil {
		return "", err
	}
	if !slices.Contains(pictureTypes, strings.ToLower(filepath.Ext(path))) {
		return "", fmt.Errorf("%s is not a picture; use one of: %s", arg, strings.Join(pictureTypes, " "))
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a folder", arg)
	}
	return path, nil
}

// showWallpaper puts w behind the terminal's text, drawing it first for the ASCII styles.
func showWallpaper(themeName string, w config.Wallpaper, stdout io.Writer) error {
	paths := theme.SettingsPaths()
	if len(paths) == 0 {
		return errors.New("Windows Terminal settings not found; wallpapers need Windows Terminal (open it once first)")
	}
	image := w.Image
	if w.Style != "image" {
		var err error
		if image, err = drawWallpaper(themeName, w); err != nil {
			return err
		}
	} else if image == "desktop" {
		image = "desktopWallpaper" // Terminal's own name for it
	}
	for _, p := range paths {
		overriding, err := theme.SetWallpaper(p, image, w.Transparency)
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, "updated:", p)
		noteOverrides(stdout, overriding)
	}
	wallpaper.Clean(install.DefaultDataDir(), image)
	return nil
}

func drawWallpaper(themeName string, w config.Wallpaper) (string, error) {
	src := w.Image
	if src == "desktop" {
		// Windows keeps a copy of the current desktop picture here.
		src = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Themes", "TranscodedWallpaper")
	}
	t, err := theme.Lookup(themeName)
	if err != nil {
		t = theme.List[0] // no theme set: assume a dark terminal
	}
	var tint *color.NRGBA
	if w.Style == "ascii-theme" {
		accent := rgb(t.Accent)
		tint = &accent
	}
	bg := rgb(t.Bg)
	light := themeName != "" && int(bg.R)+int(bg.G)+int(bg.B) > 3*127
	return wallpaper.File(src, install.DefaultDataDir(), tint, light)
}

// redrawWallpaper keeps an ASCII wallpaper matched to the theme. Failing only warns.
func redrawWallpaper(c config.Config, stderr io.Writer) {
	if c.Wallpaper == nil || c.Wallpaper.Style == "image" {
		return
	}
	if err := showWallpaper(c.Theme, *c.Wallpaper, io.Discard); err != nil {
		fmt.Fprintln(stderr, "aniterm: the ASCII wallpaper was left as it was:", err)
	}
}

func wallpaperOff(c config.Config, stdout, stderr io.Writer) int {
	if c.Wallpaper == nil {
		fmt.Fprintln(stdout, "no wallpaper set")
		return 0
	}
	for _, p := range theme.SettingsPaths() {
		if err := theme.Restore(p, theme.Parts{Wallpaper: true}, c.Theme != "" || c.Opacity != nil); err != nil {
			fmt.Fprintln(stderr, "aniterm: cannot restore Windows Terminal:", err)
			return 1
		}
	}
	wallpaper.Clean(install.DefaultDataDir(), "")
	c.Wallpaper = nil
	return save(c, stdout, stderr, "wallpaper off: your earlier background is back")
}

func describeWallpaper(w *config.Wallpaper) string {
	if w == nil {
		return "not set"
	}
	return fmt.Sprintf("%s (%s, transparency %d%%)", w.Image, w.Style, w.Transparency)
}
