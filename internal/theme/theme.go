// Package theme holds the color themes and writes them into Windows Terminal's settings.
// The first ten palettes come from Tornedo (src/stream/themes.ts, MIT). Tornedo has no
// blue, so blue is taken from each palette's upstream definition. The rest come from
// mbadolato/iTerm2-Color-Schemes (MIT). Each palette belongs to its theme's author. Where
// a selection color would hide the selected text, it is a quarter of Fg mixed into Bg.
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
	{"kanagawa", "Kanagawa Wave", "#1f1f28", "#dcd7ba", "#727169", "#4e4d4c", "#c0a36e",
		"#090618", "#c34043", "#76946a", "#c0a36e", "#7e9cd8", "#957fb8", "#6a9589", "#c8c093"},
	{"kanagawadragon", "Kanagawa Dragon", "#181616", "#c5c9c5", "#a6a69c", "#434342", "#c4b28a",
		"#0d0c0c", "#c4746e", "#8a9a7b", "#c4b28a", "#8ba4b0", "#a292a3", "#8ea4a2", "#c8c093"},
	{"kanagawalotus", "Kanagawa Lotus", "#f2ecbc", "#545464", "#8a8980", "#cac6a6", "#77713f",
		"#1f1f28", "#c84053", "#6f894e", "#77713f", "#4d699b", "#b35b79", "#597b75", "#545464"},
	{"everforest", "Everforest Dark", "#232a2e", "#d3c6aa", "#a6b0a0", "#543a48", "#dbbc7f",
		"#7a8478", "#e67e80", "#a7c080", "#dbbc7f", "#7fbbb3", "#d699b6", "#83c092", "#f2efdf"},
	{"everforestlight", "Everforest Light", "#efebd4", "#5c6a72", "#a6b0a0", "#eaedc8", "#c1a266",
		"#7a8478", "#e67e80", "#9ab373", "#c1a266", "#7fbbb3", "#d699b6", "#83c092", "#b2af9f"},
	{"solarized", "Solarized Dark", "#002b36", "#839496", "#335e69", "#073642", "#b58900",
		"#073642", "#dc322f", "#859900", "#b58900", "#268bd2", "#d33682", "#2aa198", "#eee8d5"},
	{"solarizedlight", "Solarized Light", "#fdf6e3", "#657b83", "#002b36", "#eee8d5", "#b58900",
		"#073642", "#dc322f", "#859900", "#b58900", "#268bd2", "#d33682", "#2aa198", "#bbb5a2"},
	{"onedark", "Atom One Dark", "#21252b", "#abb2bf", "#767676", "#323844", "#e5c07b",
		"#21252b", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#abb2bf"},
	{"onelight", "Atom One Light", "#fafafa", "#383a42", "#000000", "#d0dffc", "#d2b67c",
		"#000000", "#de3e35", "#3f953a", "#d2b67c", "#2f5af3", "#950095", "#0184bc", "#bbbbbb"},
	{"onehalfdark", "One Half Dark", "#282c34", "#dcdfe4", "#5d677a", "#474e5d", "#e5c07b",
		"#282c34", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#dcdfe4"},
	{"onehalflight", "One Half Light", "#fafafa", "#383a42", "#4f525e", "#bfceff", "#c18401",
		"#383a42", "#e45649", "#50a14f", "#c18401", "#0184bc", "#a626a4", "#0997b3", "#bababa"},
	{"monokai", "Monokai Pro", "#2d2a2e", "#fcfcfa", "#727072", "#5b595c", "#ffd866",
		"#2d2a2e", "#ff6188", "#a9dc76", "#ffd866", "#fc9867", "#ab9df2", "#78dce8", "#fcfcfa"},
	{"monokairemastered", "Monokai Remastered", "#0c0c0c", "#d9d9d9", "#625e4c", "#343434", "#fd971f",
		"#1a1a1a", "#f4005f", "#98e024", "#fd971f", "#9d65ff", "#f4005f", "#58d1eb", "#c4c5b5"},
	{"ristretto", "Monokai Pro Ristretto", "#2c2525", "#fff1f3", "#72696a", "#5b5353", "#f9cc6c",
		"#2c2525", "#fd6883", "#adda78", "#f9cc6c", "#f38d70", "#a8a9eb", "#85dacc", "#fff1f3"},
	{"ayu", "Ayu", "#0b0e14", "#bfbdb6", "#686868", "#383a3c", "#f9af4f",
		"#11151c", "#ea6c73", "#7fd962", "#f9af4f", "#53bdfa", "#cda1fa", "#90e1c6", "#c7c7c7"},
	{"ayumirage", "Ayu Mirage", "#1f2430", "#cccac2", "#686868", "#4a4e54", "#facc6e",
		"#171b24", "#ed8274", "#87d96c", "#facc6e", "#6dcbfa", "#dabafa", "#90e1c6", "#c7c7c7"},
	{"ayulight", "Ayu Light", "#f8f9fa", "#5c6166", "#686868", "#d1d3d5", "#eca944",
		"#000000", "#ea6c6d", "#6cbf43", "#eca944", "#3199e1", "#9e75c7", "#46ba94", "#bababa"},
	{"nightowl", "Night Owl", "#011627", "#d6deeb", "#575656", "#5f7e97", "#addb67",
		"#011627", "#ef5350", "#22da6e", "#addb67", "#82aaff", "#c792ea", "#21c7a8", "#ffffff"},
	{"rosepinemoon", "Rose Pine Moon", "#232136", "#e0def4", "#6e6a86", "#44415a", "#f6c177",
		"#393552", "#eb6f92", "#3e8fb0", "#f6c177", "#9ccfd8", "#c4a7e7", "#ea9a97", "#e0def4"},
	{"rosepinedawn", "Rose Pine Dawn", "#faf4ed", "#575279", "#9893a5", "#dfdad9", "#ea9d34",
		"#f2e9e1", "#b4637a", "#286983", "#ea9d34", "#56949f", "#907aa9", "#d7827e", "#575279"},
	{"githubdark", "GitHub Dark", "#0d1117", "#f0f6fc", "#656c76", "#464a50", "#d29922",
		"#2f3742", "#ff7b72", "#3fb950", "#d29922", "#58a6ff", "#be8fff", "#39c5cf", "#f0f6fc"},
	{"githublight", "GitHub Light", "#ffffff", "#1f2328", "#393f46", "#c7c8c9", "#4d2d00",
		"#1f2328", "#cf222e", "#116329", "#4d2d00", "#0969da", "#8250df", "#1b7c83", "#59636e"},
	{"nightfox", "Nightfox", "#192330", "#cdcecf", "#575860", "#2b3b51", "#dbc074",
		"#393b44", "#c94f6d", "#81b29a", "#dbc074", "#719cd6", "#9d79d6", "#63cdcf", "#dfdfe0"},
	{"carbonfox", "Carbonfox", "#161616", "#f2f4f8", "#484848", "#2a2a2a", "#08bdba",
		"#282828", "#ee5396", "#25be6a", "#08bdba", "#78a9ff", "#be95ff", "#33b1ff", "#dfdfe0"},
	{"materialocean", "Material Ocean", "#0f111a", "#8f93a2", "#546e7a", "#1f2233", "#ffcb6b",
		"#546e7a", "#ff5370", "#c3e88d", "#ffcb6b", "#82aaff", "#c792ea", "#89ddff", "#ffffff"},
	{"flexoki", "Flexoki Dark", "#100f0f", "#cecdc3", "#575653", "#403e3c", "#d0a215",
		"#100f0f", "#d14d41", "#879a39", "#d0a215", "#4385be", "#ce5d97", "#3aa99f", "#878580"},
	{"flexokilight", "Flexoki Light", "#fffcf0", "#100f0f", "#b7b5ac", "#cecdc3", "#ad8301",
		"#100f0f", "#af3029", "#66800b", "#ad8301", "#205ea6", "#a02f6f", "#24837b", "#6f6e69"},
	{"synthwave", "Synthwave", "#000000", "#dad9c7", "#7f7094", "#363632", "#fdf834",
		"#000000", "#f6188f", "#1ebb2b", "#fdf834", "#2186ec", "#f85a21", "#12c3e2", "#ffffff"},
	{"matrix", "Matrix", "#0f191c", "#426644", "#688060", "#18282e", "#ffd700",
		"#0f191c", "#23755a", "#82d967", "#ffd700", "#3f5242", "#409931", "#50b45a", "#507350"},
	{"tokyostorm", "Tokyo Night Storm", "#24283b", "#c0caf5", "#4e5575", "#364a82", "#e0af68",
		"#1d202f", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6"},
	{"gruvboxlight", "Gruvbox Light", "#fbf1c7", "#3c3836", "#928374", "#cbc3a3", "#d79921",
		"#fbf1c7", "#cc241d", "#98971a", "#d79921", "#458588", "#b16286", "#689d6a", "#7c6f64"},
	{"melange", "Melange Dark", "#292522", "#ece1d7", "#867462", "#5a544f", "#e49b5d",
		"#34302c", "#bd8183", "#78997a", "#e49b5d", "#7f91b2", "#b380b0", "#7b9695", "#c1a78e"},
	{"iceberg", "Iceberg Dark", "#161821", "#c6c8d1", "#6b7089", "#42444d", "#e2a478",
		"#1e2132", "#e27878", "#b4be82", "#e2a478", "#84a0c6", "#a093c7", "#89b8c2", "#c6c8d1"},
	{"oxocarbon", "Oxocarbon", "#161616", "#f2f4f8", "#585858", "#393939", "#ff4297",
		"#161616", "#00dfdb", "#00b4ff", "#ff4297", "#00c15a", "#c693ff", "#ff74b8", "#f2f4f8"},
	{"cyberpunk", "Cyberpunk", "#332a57", "#e5e5e5", "#595959", "#60597a", "#fffa6a",
		"#000000", "#ff7092", "#00fbac", "#fffa6a", "#00bfff", "#df95ff", "#86cbfe", "#ffffff"},
	{"snazzy", "Snazzy", "#1e1f29", "#ebece6", "#555555", "#81aec6", "#f0fb8c",
		"#000000", "#fc4346", "#50fb7c", "#f0fb8c", "#49baff", "#fc4cb4", "#8be9fe", "#ededec"},
	{"cobalt2", "Cobalt 2", "#132738", "#ffffff", "#555555", "#18354f", "#ffe50a",
		"#000000", "#ff0000", "#38de21", "#ffe50a", "#1460d2", "#ff005d", "#00bbbb", "#bbbbbb"},
	{"horizon", "Horizon", "#1c1e26", "#d5d8da", "#666666", "#6c6f93", "#fab795",
		"#000000", "#e95678", "#29d398", "#fab795", "#26bbd9", "#ee64ac", "#59e1e3", "#e5e5e5"},
	{"moonfly", "Moonfly", "#080808", "#bdbdbd", "#949494", "#353535", "#e3c78a",
		"#323437", "#ff5454", "#8cc85f", "#e3c78a", "#80a0ff", "#cf87e8", "#79dac8", "#c6c6c6"},
	{"zenburn", "Zenburn", "#3f3f3f", "#dcdccc", "#709080", "#21322f", "#f0dfaf",
		"#4d4d4d", "#7d5d5d", "#60b48a", "#f0dfaf", "#5d6d7d", "#dc8cc3", "#8cd0d3", "#dcdccc"},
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
