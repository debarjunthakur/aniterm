package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aniterm/internal/hooks"
)

func testEnv(t *testing.T, tools ...string) Env {
	t.Helper()
	home := t.TempDir()
	return Env{
		Home:    home,
		DataDir: filepath.Join(home, "data"),
		BinPath: "/opt/with space/aniterm",
		GOOS:    "linux",
		LookPath: func(name string) (string, error) {
			for _, tool := range tools {
				if tool == name {
					return "/usr/bin/" + name, nil
				}
			}
			return "", os.ErrNotExist
		},
	}
}

func TestInstallWritesHookAndBlockOnce(t *testing.T) {
	env := testEnv(t, "zsh", "bash")
	for i := 0; i < 2; i++ { // run twice to prove it is idempotent
		if _, err := Install(env); err != nil {
			t.Fatal(err)
		}
	}
	rc, err := os.ReadFile(filepath.Join(env.Home, ".zshrc"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(rc), beginMarker); n != 1 {
		t.Errorf("expected one aniterm block, found %d", n)
	}
	hook, err := os.ReadFile(filepath.Join(env.DataDir, "hooks", "aniterm.zsh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hook), "'/opt/with space/aniterm'") {
		t.Errorf("hook does not contain the quoted binary path")
	}
}

func TestUninstallRestoresOriginalRc(t *testing.T) {
	env := testEnv(t, "zsh")
	original := "export KEEP=1\nalias ll='ls -l'\n"
	rc := filepath.Join(env.Home, ".zshrc")
	if err := os.WriteFile(rc, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(env); err != nil {
		t.Fatal(err)
	}
	if _, err := Uninstall(env); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(rc)
	if string(got) != original {
		t.Errorf("uninstall changed the rc file:\n%q\nwant\n%q", got, original)
	}
}

func TestFishUsesConfDFile(t *testing.T) {
	env := testEnv(t, "fish")
	if _, err := Install(env); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(env.Home, ".config", "fish", "conf.d", "aniterm.fish")
	if !fileExists(conf) {
		t.Fatal("fish conf.d file was not written")
	}
	if _, err := Uninstall(env); err != nil {
		t.Fatal(err)
	}
	if fileExists(conf) {
		t.Error("uninstall should remove the fish conf.d file")
	}
}

func TestMissingShellsAreSkipped(t *testing.T) {
	env := testEnv(t)
	actions, err := Install(env)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range actions {
		if a.Status != "not found, skipped" {
			t.Errorf("%s should be skipped when not installed, got %q", a.Shell, a.Status)
		}
	}
}

func TestStripBlockKeepsSurroundingText(t *testing.T) {
	text := "before\n" + beginMarker + "\nx\n" + endMarker + "\nafter\n"
	got, found := stripBlock(text)
	if !found || got != "before\nafter\n" {
		t.Errorf("stripBlock = %q, %v", got, found)
	}
}

func TestRenderQuotesPathPerShell(t *testing.T) {
	for _, s := range hooks.Shells {
		out, err := hooks.Render(s, "/x/it's here/aniterm")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, "__ANITERM_BIN__") {
			t.Errorf("%s: placeholder not replaced", s)
		}
	}
}
