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
