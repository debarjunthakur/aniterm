package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"aniterm/internal/styles"
)

func TestMissingFileGivesDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Errorf("got %+v, want defaults", c)
	}
}

func TestRoundTripKeepsChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := Default()
	if err := c.SetStyle(styles.Completion, "typeout"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetSpeed(1.5); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Style(styles.Completion) != "typeout" || got.Speed != 1.5 {
		t.Errorf("round trip lost data: %+v", got)
	}
}

func TestHandEditedFileIsValidated(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"unknown key":   `{"version":1,"enabled":true,"speed":1,"animations":{},"colour":"red"}`,
		"bad style":     `{"version":1,"enabled":true,"speed":1,"animations":{"typing":"scramble"}}`,
		"speed too big": `{"version":1,"enabled":true,"speed":99,"animations":{}}`,
		"bad json":      `{"version":1,`,
	}
	for name, body := range cases {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "_")+".json")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPathHonoursOverride(t *testing.T) {
	t.Setenv("ANITERM_CONFIG", "/tmp/custom.json")
	if got := Path(); got != "/tmp/custom.json" {
		t.Errorf("Path() = %q", got)
	}
}
