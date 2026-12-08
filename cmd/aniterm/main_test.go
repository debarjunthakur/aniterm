package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runArgs(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func useTempConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("ANITERM_CONFIG", path)
	t.Setenv("WT_SESSION", "") // or setting a style would edit the real terminal settings
	return path
}

func TestSetChangesOneKind(t *testing.T) {
	path := useTempConfig(t)
	if code, _, errs := runArgs(t, "", "set", "tab", "typeout"); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"completion": "typeout"`) {
		t.Errorf("config not updated: %s", data)
	}
}

func TestShorthandSetsKind(t *testing.T) {
	useTempConfig(t)
	if code, _, _ := runArgs(t, "", "typing", "blink"); code != 0 {
		t.Errorf("shorthand should succeed, got %d", code)
	}
}

func TestBadStyleIsRejectedWithChoices(t *testing.T) {
	useTempConfig(t)
	code, _, errs := runArgs(t, "", "set", "typing", "scramble")
	if code == 0 || !strings.Contains(errs, "glitch") {
		t.Errorf("expected rejection listing choices, got %d %q", code, errs)
	}
}

func TestSpeedBounds(t *testing.T) {
	useTempConfig(t)
	if code, _, _ := runArgs(t, "", "speed", "9"); code == 0 {
		t.Error("speed 9 should be rejected")
	}
	if code, out, _ := runArgs(t, "", "speed", "2"); code != 0 || !strings.Contains(out, "speed: 2") {
		t.Errorf("speed 2 should be accepted, got %d %q", code, out)
	}
}

func TestFramesPrintsNothingOnBrokenConfig(t *testing.T) {
	path := useTempConfig(t)
	os.WriteFile(path, []byte("{broken"), 0o644)
	code, out, _ := runArgs(t, "a\nab\n2\n", "frames", "typing")
	if code != 0 || out != "" {
		t.Errorf("a broken config must not disturb the shell: code %d out %q", code, out)
	}
}

func TestFramesDisabledPrintsNothing(t *testing.T) {
	useTempConfig(t)
	runArgs(t, "", "off")
	if _, out, _ := runArgs(t, "a\nab\n2\n", "frames", "typing"); out != "" {
		t.Errorf("disabled aniterm should print no frames, got %q", out)
	}
}

func TestFramesEmitsTabSeparatedLines(t *testing.T) {
	useTempConfig(t)
	_, out, _ := runArgs(t, "git sta\ngit status\n10\n", "frames", "completion")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 {
		t.Fatal("no frames")
	}
	if got := len(strings.Split(lines[0], "\t")); got != 4 {
		t.Errorf("expected 4 tab-separated fields, got %d in %q", got, lines[0])
	}
	if last := strings.Split(lines[len(lines)-1], "\t"); last[3] != "git status" {
		t.Errorf("last frame = %q", last[3])
	}
}

func TestStylesMarkdownListsEverything(t *testing.T) {
	_, out, _ := runArgs(t, "", "styles", "--markdown")
	for _, want := range []string{"| typing |", "| backspace |", "| completion |", "| history |", "`typeout`"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	if code, _, errs := runArgs(t, "", "explode"); code != 2 || !strings.Contains(errs, "unknown command") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestHintFramesOnlyForHintStyles(t *testing.T) {
	useTempConfig(t)
	if _, out, _ := runArgs(t, "git sta\ngit status\n7\n", "frames", "hint"); out != "" {
		t.Errorf("scramble has no hint, got %q", out)
	}
	runArgs(t, "", "tab", "ghost")
	_, out, _ := runArgs(t, "git sta\ngit status\n7\n", "frames", "hint")
	if !strings.HasSuffix(out, "\ttus\n") {
		t.Errorf("ghost hint = %q", out)
	}
}

func useTempTerminal(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"profiles":{"defaults":{"colorScheme":"Batman","opacity":70}},"schemes":[]}`), 0o644)
	t.Setenv("ANITERM_WT_SETTINGS", path)
	return path
}

func TestThemeIsSavedAndSurvivesReset(t *testing.T) {
	cfg := useTempConfig(t)
	wt := useTempTerminal(t)
	if code, _, errs := runArgs(t, "", "theme", "dracula", "85"); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	runArgs(t, "", "reset")
	saved, _ := os.ReadFile(cfg)
	if !strings.Contains(string(saved), `"theme": "dracula"`) || !strings.Contains(string(saved), `"opacity": 85`) {
		t.Errorf("config: %s", saved)
	}
	if data, _ := os.ReadFile(wt); !strings.Contains(string(data), `"aniterm dracula"`) {
		t.Errorf("settings: %s", data)
	}
	if code, _, errs := runArgs(t, "", "theme", "off"); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	data, _ := os.ReadFile(wt)
	if !strings.Contains(string(data), `"colorScheme":"Batman"`) || !strings.Contains(string(data), `"opacity":70`) {
		t.Errorf("not restored: %s", data)
	}
}

func TestThemePicker(t *testing.T) {
	cfg := useTempConfig(t)
	wt := useTempTerminal(t)
	if code, out, errs := runArgs(t, "6\n40\n", "theme"); code != 0 || !strings.Contains(out, "Tokyo Night") {
		t.Fatalf("exit %d: %s %s", code, out, errs)
	}
	saved, _ := os.ReadFile(cfg)
	if !strings.Contains(string(saved), `"theme": "nord"`) || !strings.Contains(string(saved), `"opacity": 40`) {
		t.Errorf("config: %s", saved)
	}
	before, _ := os.ReadFile(wt)
	runArgs(t, "\n\n", "theme")
	if after, _ := os.ReadFile(wt); string(after) != string(before) {
		t.Error("Enter, Enter changed the settings")
	}
}

func TestThemeRejectsBadInputWithoutWriting(t *testing.T) {
	useTempConfig(t)
	wt := useTempTerminal(t)
	before, _ := os.ReadFile(wt)
	for _, args := range [][]string{{"theme", "neon"}, {"theme", "nord", "101"}, {"opacity", "-1"}, {"opacity", "half"}} {
		if code, _, _ := runArgs(t, "", args...); code == 0 {
			t.Errorf("%v accepted", args)
		}
	}
	if after, _ := os.ReadFile(wt); string(after) != string(before) {
		t.Error("rejected input still changed the settings")
	}
}

func TestPowerEffectFollowsSetting(t *testing.T) {
	useTempConfig(t)
	input := "ls\nls\n0\n4 80 2 0 " + strings.Repeat("1", 24) + "\n"
	if _, out, _ := runArgs(t, input, "frames", "move"); !strings.Contains(out, "end\t1\t") {
		t.Errorf("no effect: %q", out)
	}
	runArgs(t, "", "power", "off")
	if _, out, _ := runArgs(t, input, "frames", "move"); out != "" {
		t.Errorf("power off still painted: %q", out)
	}
}

func TestParticlesAreChosenOneByOne(t *testing.T) {
	useTempConfig(t)
	wt := useTempTerminal(t)
	t.Setenv("LOCALAPPDATA", t.TempDir()) // the shader file goes here
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	if _, out, _ := runArgs(t, "", "particles", "hook"); out != "" {
		t.Errorf("particles are off by default, hook got %q", out)
	}
	if code, _, errs := runArgs(t, "", "particles", "move", "backspace"); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	_, out, _ := runArgs(t, "", "particles", "hook")
	if f := strings.Fields(out); len(f) != 5 || f[4] != "move=1,delete=9" {
		t.Errorf("hook line = %q", out)
	}
	if data, _ := os.ReadFile(wt); !strings.Contains(string(data), "aniterm.hlsl") {
		t.Errorf("shader not set: %s", data)
	}
	if code, _, _ := runArgs(t, "", "particles", "confetti"); code == 0 {
		t.Error("unknown effect accepted")
	}
	runArgs(t, "", "particles", "off")
	if data, _ := os.ReadFile(wt); strings.Contains(string(data), "aniterm.hlsl") {
		t.Errorf("shader still set: %s", data)
	}
}

func TestParticlesKeepYourOwnShader(t *testing.T) {
	useTempConfig(t)
	wt := useTempTerminal(t)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	own := `{"profiles":{"defaults":{"experimental.pixelShaderPath":"C:\\mine.hlsl"}}}`
	os.WriteFile(wt, []byte(own), 0o644)
	if code, _, _ := runArgs(t, "", "particles", "on"); code == 0 {
		t.Error("replaced the user's shader")
	}
	runArgs(t, "", "particles", "off")
	if data, _ := os.ReadFile(wt); string(data) != own {
		t.Errorf("settings changed: %s", data)
	}
}

func TestPickingAStyleUsesItsSmoothVersion(t *testing.T) {
	useTempConfig(t)
	useTempTerminal(t)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("WT_SESSION", "test")
	hook := func() string {
		_, out, _ := runArgs(t, "", "particles", "hook")
		f := strings.Fields(out)
		if len(f) != 5 {
			return ""
		}
		return f[4]
	}
	runArgs(t, "", "typing", "blur")
	runArgs(t, "", "backspace", "particles")
	if got := hook(); got != "typing=1,delete=6" {
		t.Errorf("hook events = %q", got)
	}
	runArgs(t, "", "typing", "none")
	if got := hook(); got != "delete=6" {
		t.Errorf("none still animates: %q", got)
	}
}
