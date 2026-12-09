// Package config loads, validates and saves the user's aniterm settings.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"aniterm/internal/styles"
)

const (
	CurrentVersion = 1
	MinSpeed       = 0.25
	MaxSpeed       = 4.0
)

// Themes are the names the theme field accepts. The theme package has their colors.
var Themes = []string{"tornedo", "mocha", "latte", "macchiato", "frappe", "nord", "tokyonight", "dracula", "gruvbox", "rosepine",
	"kanagawa", "kanagawadragon", "kanagawalotus", "everforest", "everforestlight", "solarized", "solarizedlight", "onedark",
	"onelight", "onehalfdark", "onehalflight", "monokai", "monokairemastered", "ristretto", "ayu", "ayumirage",
	"ayulight", "nightowl", "rosepinemoon", "rosepinedawn", "githubdark", "githublight", "nightfox", "carbonfox",
	"materialocean", "flexoki", "flexokilight", "synthwave", "matrix", "tokyostorm", "gruvboxlight", "melange",
	"iceberg", "oxocarbon", "cyberpunk", "snazzy", "cobalt2", "horizon", "moonfly", "zenburn"}

// ParticleEvents are what can be drawn with particles, each on its own.
var ParticleEvents = []string{"typing", "delete", "tab", "history", "submit", "move", "select"}

// WallpaperStyles are the picture as it is, or redrawn as ASCII art in its own or the theme's colors.
var WallpaperStyles = []string{"image", "ascii", "ascii-theme"}

// Wallpaper is the picture behind the terminal's text.
type Wallpaper struct {
	Image        string `json:"image"` // a file, or "desktop"
	Style        string `json:"style"`
	Transparency int    `json:"transparency"` // 0 fully visible, 100 invisible
}

// Animations maps each kind to the chosen style name.
type Animations struct {
	Typing     string `json:"typing"`
	Backspace  string `json:"backspace"`
	Completion string `json:"completion"`
	History    string `json:"history"`
}

// Config is the on-disk settings file.
type Config struct {
	Version    int        `json:"version"`
	Enabled    bool       `json:"enabled"`
	Speed      float64    `json:"speed"`
	Animations Animations `json:"animations"`
	Power      bool       `json:"power"`             // sparks, glow and trails at the cursor
	Theme      string     `json:"theme,omitempty"`   // empty: the terminal's colors are left alone
	Opacity    *int       `json:"opacity,omitempty"` // nil: left alone
	Particles  []string   `json:"particles,omitempty"`
	Wallpaper  *Wallpaper `json:"wallpaper,omitempty"` // nil: left alone
}

// Default returns the settings a fresh install starts with.
func Default() Config {
	return Config{
		Version: CurrentVersion,
		Enabled: true,
		Speed:   1,
		Power:   true,
		Animations: Animations{
			Typing:     styles.Default(styles.Typing),
			Backspace:  styles.Default(styles.Backspace),
			Completion: styles.Default(styles.Completion),
			History:    styles.Default(styles.History),
		},
	}
}

// Path is where the config file lives. ANITERM_CONFIG overrides it.
func Path() string {
	if p := os.Getenv("ANITERM_CONFIG"); p != "" {
		return p
	}
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "aniterm", "config.json")
		}
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "aniterm", "config.json")
}

// Load reads the config at path. A missing file yields defaults. Unknown keys
// and invalid values are errors, so typos are reported instead of ignored.
func Load(path string) (Config, error) {
	c := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Validate checks every field against the style registry and speed bounds.
func (c Config) Validate() error {
	if c.Version == 0 {
		c.Version = CurrentVersion
	}
	if c.Version != CurrentVersion {
		return fmt.Errorf("unsupported config version %d", c.Version)
	}
	if c.Speed < MinSpeed || c.Speed > MaxSpeed {
		return fmt.Errorf("speed %g is out of range (%g to %g)", c.Speed, MinSpeed, MaxSpeed)
	}
	if c.Opacity != nil && (*c.Opacity < 0 || *c.Opacity > 100) {
		return fmt.Errorf("opacity %d is out of range (0 to 100)", *c.Opacity)
	}
	if c.Theme != "" && !slices.Contains(Themes, c.Theme) {
		return fmt.Errorf("unknown theme %q; choose one of: %s", c.Theme, strings.Join(Themes, ", "))
	}
	if w := c.Wallpaper; w != nil && (w.Image == "" || !slices.Contains(WallpaperStyles, w.Style) || w.Transparency < 0 || w.Transparency > 100) {
		return fmt.Errorf("wallpaper needs an image, a style (%s) and a transparency from 0 to 100", strings.Join(WallpaperStyles, ", "))
	}
	for _, e := range c.Particles {
		if !slices.Contains(ParticleEvents, e) {
			return fmt.Errorf("unknown particle effect %q; choose from: %s", e, strings.Join(ParticleEvents, ", "))
		}
	}
	for _, k := range styles.Kinds {
		if _, err := styles.Lookup(k, c.Style(k)); err != nil {
			return err
		}
	}
	return nil
}

// Style returns the chosen style name for a kind.
func (c Config) Style(k styles.Kind) string {
	switch k {
	case styles.Typing:
		return c.Animations.Typing
	case styles.Backspace:
		return c.Animations.Backspace
	case styles.Completion:
		return c.Animations.Completion
	case styles.History:
		return c.Animations.History
	}
	return ""
}

// SetStyle changes one kind's style after checking that it exists.
func (c *Config) SetStyle(k styles.Kind, name string) error {
	if _, err := styles.Lookup(k, name); err != nil {
		return err
	}
	switch k {
	case styles.Typing:
		c.Animations.Typing = name
	case styles.Backspace:
		c.Animations.Backspace = name
	case styles.Completion:
		c.Animations.Completion = name
	case styles.History:
		c.Animations.History = name
	}
	return nil
}

// SetSpeed changes the playback multiplier after checking its bounds.
func (c *Config) SetSpeed(v float64) error {
	if v < MinSpeed || v > MaxSpeed {
		return fmt.Errorf("speed must be between %g and %g", MinSpeed, MaxSpeed)
	}
	c.Speed = v
	return nil
}

// Save writes the config atomically: temp file, then rename.
func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return WriteAtomic(path, append(data, '\n'))
}

// WriteAtomic replaces path through a temp file and a rename, so it is never half written.
func WriteAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
