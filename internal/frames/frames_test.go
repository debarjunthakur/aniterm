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

func texts(fs []Frame) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.Text
	}
	return out
}

func TestNewStyleShapes(t *testing.T) {
	cases := []struct {
		k               styles.Kind
		style, from, to string
		want            []string
	}{
		{styles.Typing, "blur", "ab", "abc", []string{"ab░", "ab▒", "ab▓", "abc"}},
		{styles.Typing, "spring", "ab", "abc", []string{"ab·", "abC", "abc"}},
		{styles.Typing, "tracking", "ab", "abc", []string{"ab   c", "ab  c", "ab c", "abc"}},
		{styles.Backspace, "blur", "abc", "ab", []string{"ab▓", "ab▒", "ab░", "ab"}},
		{styles.Backspace, "accelerate", "ls abc", "ls ", []string{"ls abc", "ls ab", "ls a", "ls "}},
		{styles.Completion, "snap", "git sta", "git status", []string{"git sta   tus", "git sta tus", "git status", "git sta tus", "git status"}},
		{styles.Completion, "ghost", "git sta", "git status", []string{"git status"}},
		{styles.Completion, "keycap", "git sta", "git status", []string{"git status"}},
	}
	for _, c := range cases {
		got := texts(runGen(t, c.k, c.style, c.from, c.to, -1))
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s/%s = %q, want %q", c.k, c.style, got, c.want)
		}
	}
}

func TestAccelerateSpeedsUpAndFinishesLongDeletes(t *testing.T) {
	long := "echo " + strings.Repeat("x", 200)
	fs := runGen(t, styles.Backspace, "accelerate", long, "echo ", -1)
	if fs[len(fs)-1].Text != "echo " {
		t.Fatal("long delete did not reach the target within the frame limit")
	}
	for i := 1; i < len(fs)-1; i++ {
		if fs[i].DelayMs > fs[i-1].DelayMs {
			t.Fatalf("delay grew at frame %d: %d then %d", i, fs[i-1].DelayMs, fs[i].DelayMs)
		}
	}
	if fs[0].DelayMs <= fs[len(fs)-2].DelayMs {
		t.Error("should start slower than it ends")
	}
}

func TestCursorFollowsSpreadText(t *testing.T) {
	fs := runGen(t, styles.Typing, "tracking", "ab", "abc", -1)
	if fs[0].CharCursor != len([]rune(fs[0].Text)) {
		t.Errorf("cursor %d should sit after %q", fs[0].CharCursor, fs[0].Text)
	}
}

func TestHint(t *testing.T) {
	if got := strings.Join(texts(Hint("ghost", "tus", 1)), "|"); got != "t|tu|tus" {
		t.Errorf("ghost hint = %q", got)
	}
	keycap := Hint("keycap", "tus", 1)
	if len(keycap) < 3 || !strings.Contains(keycap[len(keycap)-1].Text, "Tab") {
		t.Errorf("keycap hint = %q", texts(keycap))
	}
	// The hint is written straight to the console, so escapes must not survive.
	for _, f := range Hint("ghost", "a\x1b[2J\u009bb", 1) {
		if strings.ContainsAny(f.Text, "\x1b\u009b") {
			t.Errorf("control character in hint: %q", f.Text)
		}
	}
	if Hint("scramble", "tus", 1) != nil || Hint("ghost", "", 1) != nil {
		t.Error("no hint expected")
	}
}
