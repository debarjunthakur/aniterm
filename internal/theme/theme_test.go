package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"aniterm/internal/config"
)

const sample = "\xef\xbb\xbf" + `{
    // my comment
    "profiles": {
        "defaults": { "colorScheme": "Batman", "opacity": 70, /* keep */ "useAcrylic": true, },
        "list": [ { "name": "Git Bash", "opacity": 50 }, { "name": "PowerShell" } ]
    },
    "schemes": [ { "name": "Batman", "background": "#1B1D1E" } ],
    "url": "https://example.com//not-a-comment",
}
`

func fixture(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func parse(t *testing.T, path string) (string, map[string]any, []any) {
	t.Helper()
	data, _ := os.ReadFile(path)
	var v struct {
		Schemes []any `json:"schemes"`
	}
	if err := json.Unmarshal(blank(data), &v); err != nil {
		t.Fatalf("invalid result: %v\n%s", err, data)
	}
	return string(data), defaultsOf(data), v.Schemes
}

func TestApplyAndRestore(t *testing.T) {
	path := fixture(t, sample)
	nord, _ := Lookup("nord")
	eighty := 80
	for i := 0; i < 2; i++ { // applying twice must not duplicate the scheme
		over, err := Apply(path, &nord, &eighty)
		if err != nil {
			t.Fatal(err)
		}
		if len(over) != 1 || over[0] != "Git Bash" {
			t.Fatalf("overrides = %v", over)
		}
	}
	text, def, schemes := parse(t, path)
	if def["colorScheme"] != "aniterm nord" || def["opacity"] != float64(80) || def["useAcrylic"] != true {
		t.Fatalf("defaults = %v", def)
	}
	if len(schemes) != 2 {
		t.Fatalf("schemes = %d", len(schemes))
	}
	for _, keep := range []string{"// my comment", "/* keep */", "//not-a-comment", "\xef\xbb\xbf"} {
		if !strings.Contains(text, keep) {
			t.Errorf("lost %q", keep)
		}
	}
	if err := Restore(path, true); err != nil {
		t.Fatal(err)
	}
	_, def, _ = parse(t, path)
	if def["colorScheme"] != "Batman" || def["opacity"] != float64(70) {
		t.Fatalf("restored defaults = %v", def)
	}
}

func TestOpacityAloneKeepsScheme(t *testing.T) {
	path := fixture(t, sample)
	zero := 0
	if _, err := Apply(path, nil, &zero); err != nil {
		t.Fatal(err)
	}
	_, def, schemes := parse(t, path)
	if def["colorScheme"] != "Batman" || def["opacity"] != float64(0) || len(schemes) != 1 {
		t.Fatalf("defaults = %v, schemes = %d", def, len(schemes))
	}
}

func TestApplyCreatesMissingSections(t *testing.T) {
	for _, content := range []string{`{}`, `{"profiles": {}, "schemes": []}`, `{"profiles": {"list": []}}`} {
		path := fixture(t, content)
		latte, _ := Lookup("latte")
		if _, err := Apply(path, &latte, nil); err != nil {
			t.Fatalf("%s: %v", content, err)
		}
		_, def, schemes := parse(t, path)
		if def["colorScheme"] != "aniterm latte" || len(schemes) != 1 {
			t.Fatalf("%s: %v %v", content, def, schemes)
		}
	}
}

func TestBrokenFileIsLeftAlone(t *testing.T) {
	for _, content := range []string{`{"profiles": [`, `{"profiles": []}`, ``} {
		path := fixture(t, content)
		nord, _ := Lookup("nord")
		if _, err := Apply(path, &nord, nil); err == nil {
			t.Fatalf("%q: no error", content)
		}
		if data, _ := os.ReadFile(path); string(data) != content {
			t.Fatalf("%q was changed to %q", content, data)
		}
	}
}

func TestPalettes(t *testing.T) {
	hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for _, th := range List {
		var m map[string]string
		if err := json.Unmarshal(scheme(th.Name, th), &m); err != nil {
			t.Fatal(err)
		}
		for k, v := range m {
			if k != "name" && !hex.MatchString(v) {
				t.Errorf("%s %s = %q", th.Name, k, v)
			}
		}
	}
	if th, err := Lookup("Default"); err != nil || th.Name != "tornedo" {
		t.Errorf("default alias: %v %v", th.Name, err)
	}
}

func TestConfigNamesMatch(t *testing.T) {
	if len(config.Themes) != len(List) {
		t.Fatalf("config has %d names, List has %d", len(config.Themes), len(List))
	}
	for i, th := range List {
		if config.Themes[i] != th.Name {
			t.Errorf("config.Themes[%d] = %q, want %q", i, config.Themes[i], th.Name)
		}
	}
}
