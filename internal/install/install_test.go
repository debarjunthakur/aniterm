package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aniterm/internal/hooks"
)

func testEnv(t *testing.T) Env {
	t.Helper()
	t.Setenv("ZDOTDIR", "")
	home := t.TempDir()
	return Env{
		Home:     home,
		DataDir:  filepath.Join(home, "data"),
		BinPath:  `C:\with space\aniterm.exe`,
		LookPath: func(string) (string, error) { return "", os.ErrNotExist },
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInstallOnceThenUninstallRestoresProfile(t *testing.T) {
	env := testEnv(t)
	profile := pwshProfiles(env)[0]
	original := "$env:KEEP = 1\n"
	writeFile(t, profile, original)
	for i := 0; i < 2; i++ { // run twice to prove it is idempotent
		if _, err := Install(env); err != nil {
			t.Fatal(err)
		}
	}
	if n := strings.Count(read(t, profile), beginMarker); n != 1 {
		t.Errorf("expected one aniterm block, found %d", n)
	}
	if hook := read(t, filepath.Join(env.DataDir, "hooks", hooks.FileName)); !strings.Contains(hook, `'C:\with space\aniterm.exe'`) {
		t.Error("hook does not contain the quoted binary path")
	}
	if _, err := Uninstall(env); err != nil {
		t.Fatal(err)
	}
	if got := read(t, profile); got != original {
		t.Errorf("uninstall changed the profile: %q", got)
	}
}

func TestInstallRemovesOldShellIntegrations(t *testing.T) {
	env := testEnv(t)
	bashrc := filepath.Join(env.Home, ".bashrc")
	writeFile(t, bashrc, "keep\n"+beginMarker+"\nold\n"+endMarker+"\n")
	fish := filepath.Join(env.Home, ".config", "fish", "conf.d", "aniterm.fish")
	writeFile(t, fish, "source x\n")
	if _, err := Install(env); err != nil {
		t.Fatal(err)
	}
	if got := read(t, bashrc); got != "keep\n" {
		t.Errorf("bashrc = %q", got)
	}
	if fileExists(fish) {
		t.Error("old fish file should be removed")
	}
}

func TestNoPowerShellIsSkipped(t *testing.T) {
	env := testEnv(t)
	if _, err := Install(env); err != nil {
		t.Fatal(err)
	}
	if fileExists(pwshProfiles(env)[0]) || fileExists(filepath.Join(env.DataDir, "hooks", hooks.FileName)) {
		t.Error("nothing should be written when PowerShell is absent")
	}
}

func TestStripBlockKeepsSurroundingText(t *testing.T) {
	text := "before\n" + beginMarker + "\nx\n" + endMarker + "\nafter\n"
	got, found := stripBlock(text)
	if !found || got != "before\nafter\n" {
		t.Errorf("stripBlock = %q, %v", got, found)
	}
}

func TestRenderEscapesQuotes(t *testing.T) {
	out := hooks.Render(`C:\it's here\aniterm.exe`)
	if strings.Contains(out, "__ANITERM_BIN__") || !strings.Contains(out, `'C:\it''s here\aniterm.exe'`) {
		t.Error("binary path not filled in and quoted")
	}
}
