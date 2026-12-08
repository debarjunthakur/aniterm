// Package theme holds the color themes and writes them into Windows Terminal's settings.
// The palettes come from Tornedo (src/stream/themes.ts, MIT). Tornedo has no blue,
// so blue is taken from each palette's upstream definition.
package theme

import (
	"fmt"
	"strings"
)

// Theme is one palette. Colors are #rrggbb.
type Theme struct {
	Name, Label                                           string
	Bg, Fg, Dim, Selection, Accent                        string
	Black, Red, Green, Yellow, Blue, Magenta, Cyan, White string
}

// List is every theme in display order.
var List = []Theme{
	{"tornedo", "Tornedo", "#0e0e11", "#e8e8ea", "#8f7225", "#3a3320", "#f2c14e",
		"#26262e", "#d96a5f", "#7fbf7f", "#f2c14e", "#6f9fd8", "#a98cc4", "#5fb0c0", "#e8e8ea"},
	{"mocha", "Catppuccin Mocha", "#1e1e2e", "#cdd6f4", "#7f849c", "#45475a", "#f9e2af",
		"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#cba6f7", "#89dceb", "#a6adc8"},
	{"latte", "Catppuccin Latte", "#eff1f5", "#4c4f69", "#8c8fa1", "#bcc0cc", "#df8e1d",
		"#5c5f77", "#d20f39", "#40a02b", "#df8e1d", "#1e66f5", "#8839ef", "#04a5e5", "#acb0be"},
	{"macchiato", "Catppuccin Macchiato", "#24273a", "#cad3f5", "#8087a2", "#494d64", "#eed49f",
		"#494d64", "#ed8796", "#a6da95", "#eed49f", "#8aadf4", "#c6a0f6", "#91d7e3", "#a5adcb"},
	{"frappe", "Catppuccin Frappe", "#303446", "#c6d0f5", "#838ba7", "#51576d", "#e5c890",
		"#51576d", "#e78284", "#a6d189", "#e5c890", "#8caaee", "#ca9ee6", "#99d1db", "#a5adce"},
	{"nord", "Nord", "#2e3440", "#eceff4", "#81a1c1", "#4c566a", "#ebcb8b",
		"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#88c0d0", "#d8dee9"},
	{"tokyonight", "Tokyo Night", "#1a1b26", "#c0caf5", "#565f89", "#414868", "#e0af68",
		"#292e42", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#89ddff", "#a9b1d6"},
	{"dracula", "Dracula", "#282a36", "#f8f8f2", "#6272a4", "#44475a", "#ff79c6",
		"#21222c", "#ff5555", "#50fa7b", "#f1fa8c", "#bd93f9", "#ff79c6", "#8be9fd", "#f8f8f2"},
	{"gruvbox", "Gruvbox", "#282828", "#fbf1c7", "#a89984", "#665c54", "#fabd2f",
		"#3c3836", "#fb4934", "#b8bb26", "#fabd2f", "#83a598", "#d3869b", "#8ec07c", "#d5c4a1"},
	{"rosepine", "Rose Pine", "#191724", "#e0def4", "#6e6a86", "#403d52", "#ebbcba",
		"#26233a", "#eb6f92", "#9ccfd8", "#f6c177", "#31748f", "#c4a7e7", "#9ccfd8", "#e0def4"},
}

// Lookup finds a theme by name. "default" is Tornedo's own name for its first theme.
func Lookup(name string) (Theme, error) {
	name = strings.ToLower(name)
	if name == "default" {
		name = "tornedo"
	}
	names := make([]string, len(List))
	for i, t := range List {
		if t.Name == name {
			return t, nil
		}
		names[i] = t.Name
	}
	return Theme{}, fmt.Errorf("unknown theme %q; choose one of: %s", name, strings.Join(names, ", "))
}
