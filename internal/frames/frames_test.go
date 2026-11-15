package frames

import (
	"math/rand/v2"
	"strings"
	"testing"

	"aniterm/internal/styles"
)

func seeded() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

func runGen(t *testing.T, k styles.Kind, style, from, to string, cursor int) []Frame {
	t.Helper()
	fs, err := Generate(k, style, Input{From: from, To: to, Cursor: cursor}, Options{Speed: 1, Rand: seeded()})
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// Every animated transition must end on the exact target line.
func TestEveryStyleEndsOnTarget(t *testing.T) {
	cases := []struct {
		k        styles.Kind
		from, to string
	}{
		{styles.Typing, "hello", "hellox"},
		{styles.Backspace, "hello", "hell"},
		{styles.Completion, "git sta", "git status"},
		{styles.History, "ls -la", "git status"},
		{styles.History, "a much longer line", "short"},
	}
	for _, c := range cases {
		for _, s := range styles.For(c.k) {
			if s.Name == "none" {
				continue
			}
			fs := runGen(t, c.k, s.Name, c.from, c.to, -1)
			if len(fs) == 0 {
				t.Errorf("%s/%s produced no frames", c.k, s.Name)
				continue
			}
			if last := fs[len(fs)-1].Text; last != c.to {
				t.Errorf("%s/%s ended on %q, want %q", c.k, s.Name, last, c.to)
			}
		}
	}
}

func TestNoneAndIdenticalLinesProduceNothing(t *testing.T) {
	if fs := runGen(t, styles.Typing, "none", "a", "ab", -1); len(fs) != 0 {
		t.Error("none should produce no frames")
	}
	if fs := runGen(t, styles.History, "wipe", "same", "same", -1); len(fs) != 0 {
		t.Error("identical lines should produce no frames")
	}
}

func TestUnknownStyleIsAnError(t *testing.T) {
	_, err := Generate(styles.Typing, "scramble", Input{From: "a", To: "ab"}, Options{})
	if err == nil {
		t.Error("scramble is not a typing style; expected an error")
	}
}

func TestCursorPositionsAreCharAndByteAware(t *testing.T) {
	fs := runGen(t, styles.Typing, "glitch", "héllo", "héllo!", 6)
	last := fs[len(fs)-1]
	if last.CharCursor != 6 {
		t.Errorf("char cursor = %d, want 6", last.CharCursor)
	}
	if last.ByteCursor != len("héllo!") {
		t.Errorf("byte cursor = %d, want %d", last.ByteCursor, len("héllo!"))
	}
}

func TestDissolveKeepsWidth(t *testing.T) {
	fs := runGen(t, styles.Backspace, "dissolve", "hello world", "hello worl", -1)
	// Every animation frame keeps the old width; only the final frame is the shorter target.
	for _, f := range fs[:len(fs)-1] {
		if len([]rune(f.Text)) != len("hello world") {
			t.Errorf("width changed mid-animation: %q", f.Text)
		}
	}
}

func TestControlCharactersBecomeSpaces(t *testing.T) {
	fs := runGen(t, styles.Typing, "blink", "a", "a\tb", -1)
	for _, f := range fs {
		if strings.ContainsAny(f.Text, "\t\r\n") {
			t.Errorf("frame contains a control character: %q", f.Text)
		}
	}
}

func TestSpeedScalesDelays(t *testing.T) {
	slow, _ := Generate(styles.Completion, "typeout", Input{From: "a", To: "abcdef"}, Options{Speed: 1, Rand: seeded()})
	fast, _ := Generate(styles.Completion, "typeout", Input{From: "a", To: "abcdef"}, Options{Speed: 2, Rand: seeded()})
	if slow[1].DelayMs <= fast[1].DelayMs {
		t.Errorf("speed 2 should shorten delays: slow=%d fast=%d", slow[1].DelayMs, fast[1].DelayMs)
	}
}

func TestLongLinesAreSkipped(t *testing.T) {
	long := strings.Repeat("x", 600)
	if fs := runGen(t, styles.History, "wipe", long, "y", -1); len(fs) != 0 {
		t.Error("very long lines should not animate")
	}
}
