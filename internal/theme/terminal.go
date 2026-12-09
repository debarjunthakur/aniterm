package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"aniterm/internal/config"
	"aniterm/internal/hooks"
)

// prefix marks the color schemes aniterm adds, so it never overwrites the user's own.
const prefix = "aniterm "

const backupSuffix = ".aniterm.bak"

// SettingsPaths lists the Windows Terminal settings files that exist.
// ANITERM_WT_SETTINGS overrides the search.
func SettingsPaths() []string {
	candidates := []string{os.Getenv("ANITERM_WT_SETTINGS")}
	if candidates[0] == "" {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			return nil
		}
		candidates = []string{
			filepath.Join(local, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join(local, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
			filepath.Join(local, "Microsoft", "Windows Terminal", "settings.json"),
		}
	}
	var out []string
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// Apply makes t and/or opacity the default for every profile in one settings file.
// A nil argument leaves that setting alone. The file's first state is backed up.
// It returns the profiles whose own settings override these defaults.
func Apply(path string, t *Theme, opacity *int) (overriding []string, err error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := src
	if t != nil {
		name := prefix + t.Name
		if out, err = upsertScheme(out, name, scheme(name, *t)); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if out, err = set(out, quote(name), "profiles", "defaults", "colorScheme"); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if opacity != nil {
		if out, err = set(out, []byte(strconv.Itoa(*opacity)), "profiles", "defaults", "opacity"); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if err := backup(path, src); err != nil {
		return nil, err
	}
	if err := write(path, out); err != nil {
		return nil, err
	}
	var keys []string
	if t != nil {
		keys = append(keys, "colorScheme")
	}
	if opacity != nil {
		keys = append(keys, "opacity")
	}
	return overrides(out, keys...), nil
}

// SetWallpaper shows image behind every profile; transparency 0 is fully visible and
// 100 invisible. Like Apply, it backs up first and returns the overriding profiles.
func SetWallpaper(path, image string, transparency int) (overriding []string, err error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	strength := strconv.FormatFloat(float64(100-transparency)/100, 'g', -1, 64)
	out, err := set(src, quote(image), "profiles", "defaults", "backgroundImage")
	if err == nil {
		out, err = set(out, []byte(strength), "profiles", "defaults", "backgroundImageOpacity")
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := backup(path, src); err != nil {
		return nil, err
	}
	if err := write(path, out); err != nil {
		return nil, err
	}
	return overrides(out, "backgroundImage"), nil
}

// Parts names the settings Restore should put back.
type Parts struct{ Scheme, Opacity, Wallpaper bool }

// Restore puts the named settings back as they were before aniterm first touched the
// file. The color scheme is only replaced while aniterm's is still selected. Pass
// keepBackup while any other aniterm setting remains, so it can be undone later.
func Restore(path string, parts Parts, keepBackup bool) error {
	original, err := os.ReadFile(path + backupSuffix)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	before, now := defaultsOf(original), defaultsOf(src)
	out := src
	// back puts key's earlier value in place, or fallback if it had none.
	back := func(key, fallback string) {
		value := []byte(fallback)
		if v, ok := before[key]; ok {
			value, _ = json.Marshal(v)
		}
		if err == nil {
			out, err = set(out, value, "profiles", "defaults", key)
		}
	}
	if name, _ := now["colorScheme"].(string); parts.Scheme && strings.HasPrefix(name, prefix) {
		back("colorScheme", `"Campbell"`) // Windows Terminal's own default
	}
	if parts.Opacity {
		back("opacity", "100")
	}
	if parts.Wallpaper {
		back("backgroundImage", "null")
		back("backgroundImageOpacity", "1")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	// shortcut: the added schemes stay in the list, remove them if users ask.
	if err := write(path, out); err != nil {
		return err
	}
	if keepBackup {
		return nil
	}
	return os.Remove(path + backupSuffix)
}

const shaderKey = "experimental.pixelShaderPath"

// SetShader makes file the pixel shader of every profile; an empty file removes it.
// A shader that is not aniterm's own is never replaced.
func SetShader(path, file string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	current, _ := defaultsOf(src)[shaderKey].(string)
	if current != "" && filepath.Base(current) != hooks.ShaderName {
		if file == "" {
			return nil
		}
		return fmt.Errorf("%s: you already use a pixel shader (%s); remove it first", path, current)
	}
	if file == "" && current == "" {
		return nil
	}
	out, err := set(src, quote(file), "profiles", "defaults", shaderKey)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := backup(path, src); err != nil {
		return err
	}
	return write(path, out)
}

func backup(path string, src []byte) error {
	f, err := os.OpenFile(path+backupSuffix, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return nil // keep the oldest copy
	}
	if err != nil {
		return err
	}
	_, err = f.Write(src)
	return errors.Join(err, f.Close())
}

func write(path string, data []byte) error {
	if !json.Valid(blank(data)) {
		return fmt.Errorf("%s: refusing to write invalid JSON", path)
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return config.WriteAtomic(path, data)
}

func scheme(name string, t Theme) []byte {
	data, _ := json.MarshalIndent(map[string]string{
		"name": name, "background": t.Bg, "foreground": t.Fg,
		"cursorColor": t.Accent, "selectionBackground": t.Selection,
		"black": t.Black, "red": t.Red, "green": t.Green, "yellow": t.Yellow,
		"blue": t.Blue, "purple": t.Magenta, "cyan": t.Cyan, "white": t.White,
		"brightBlack": t.Dim, "brightRed": t.Red, "brightGreen": t.Green, "brightYellow": t.Yellow,
		"brightBlue": t.Blue, "brightPurple": t.Magenta, "brightCyan": t.Cyan, "brightWhite": t.Fg,
	}, "        ", "    ")
	return data
}

func quote(s string) []byte {
	data, _ := json.Marshal(s)
	return data
}

// blank replaces comments, trailing commas and a BOM with spaces. Windows Terminal
// accepts them and encoding/json does not. Offsets stay the same, so positions
// found in the result are valid in the original, which keeps the user's comments.
func blank(src []byte) []byte {
	out := bytes.Clone(src)
	if bytes.HasPrefix(out, []byte("\xef\xbb\xbf")) {
		copy(out, "   ")
	}
	comma := -1 // last comma with only space and comments after it
	for i := 0; i < len(out); i++ {
		switch c := out[i]; {
		case c == '"':
			for i++; i < len(out) && out[i] != '"'; i++ {
				if out[i] == '\\' {
					i++
				}
			}
			comma = -1
		case c == '/' && i+1 < len(out) && out[i+1] == '/':
			for ; i < len(out) && out[i] != '\n'; i++ {
				out[i] = ' '
			}
		case c == '/' && i+1 < len(out) && out[i+1] == '*':
			end := bytes.Index(out[i+2:], []byte("*/"))
			if end < 0 {
				return out // unterminated: let the parser report it
			}
			for stop := i + end + 4; i < stop; i++ {
				if out[i] != '\n' {
					out[i] = ' '
				}
			}
			i--
		case c == ',':
			comma = i
		case c == '}' || c == ']':
			if comma >= 0 {
				out[comma] = ' '
			}
			comma = -1
		case c != ' ' && c != '\t' && c != '\r' && c != '\n':
			comma = -1
		}
	}
	return out
}

type span struct {
	key        string // object member name, empty for array elements
	start, end int
}

// children returns the opening bracket's position and the member or element spans
// of the object or array that starts at or after offset from.
func children(clean []byte, from int, open json.Delim) (int, []span, error) {
	dec := json.NewDecoder(bytes.NewReader(clean[from:]))
	tok, err := dec.Token()
	if err != nil {
		return 0, nil, err
	}
	if tok != open {
		return 0, nil, fmt.Errorf("expected %q in settings", rune(open))
	}
	at := from + int(dec.InputOffset()) - 1
	var out []span
	for dec.More() {
		var s span
		if open == '{' {
			key, err := dec.Token()
			if err != nil {
				return 0, nil, err
			}
			s.key, _ = key.(string)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, nil, err
		}
		s.end = from + int(dec.InputOffset())
		s.start = s.end - len(raw)
		out = append(out, s)
	}
	return at, out, nil
}

func splice(src []byte, start, end int, repl []byte) []byte {
	out := append(bytes.Clone(src[:start]), repl...)
	return append(out, src[end:]...)
}

// set replaces the value at path, creating missing objects, and touches nothing else.
func set(src, value []byte, path ...string) ([]byte, error) {
	clean := blank(src)
	from := 0
	for i, key := range path {
		at, members, err := children(clean, from, '{')
		if err != nil {
			return nil, err
		}
		found := -1
		for j, m := range members {
			if m.key == key {
				found = j
			}
		}
		if found < 0 {
			for k := len(path) - 1; k > i; k-- {
				value = []byte(fmt.Sprintf("{%s: %s}", quote(path[k]), value))
			}
			entry := fmt.Sprintf("\n%s: %s", quote(key), value)
			if len(members) > 0 {
				entry += ","
			}
			return splice(src, at+1, at+1, []byte(entry)), nil
		}
		if i == len(path)-1 {
			return splice(src, members[found].start, members[found].end, value), nil
		}
		from = members[found].start
	}
	return nil, errors.New("empty path")
}

// upsertScheme replaces the scheme called name, or adds it to the front of the list.
func upsertScheme(src []byte, name string, value []byte) ([]byte, error) {
	clean := blank(src)
	_, root, err := children(clean, 0, '{')
	if err != nil {
		return nil, err
	}
	for _, m := range root {
		if m.key != "schemes" {
			continue
		}
		at, elems, err := children(clean, m.start, '[')
		if err != nil {
			return nil, err
		}
		for _, e := range elems {
			var s struct{ Name string }
			if json.Unmarshal(clean[e.start:e.end], &s) == nil && s.Name == name {
				return splice(src, e.start, e.end, value), nil
			}
		}
		entry := append([]byte("\n        "), value...)
		if len(elems) > 0 {
			entry = append(entry, ',')
		}
		return splice(src, at+1, at+1, entry), nil
	}
	return set(src, append(append([]byte("["), value...), ']'), "schemes")
}

type settings struct {
	Profiles struct {
		Defaults map[string]any   `json:"defaults"`
		List     []map[string]any `json:"list"`
	} `json:"profiles"`
}

func defaultsOf(src []byte) map[string]any {
	var s settings
	_ = json.Unmarshal(blank(src), &s)
	return s.Profiles.Defaults
}

// overrides names the profiles that set their own value, which wins over the default.
func overrides(src []byte, keys ...string) []string {
	var s settings
	_ = json.Unmarshal(blank(src), &s)
	var out []string
	for _, p := range s.Profiles.List {
		if slices.ContainsFunc(keys, func(k string) bool { _, ok := p[k]; return ok }) {
			name, _ := p["name"].(string)
			out = append(out, name)
		}
	}
	return out
}
