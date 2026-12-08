package frames

import (
	"bytes"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var pal = Palette{Bg: "#000000", Accent: "#ff0000", Hot: "#00ff00", Second: "#0000ff"}

// painted matches one at() call: row move, column, printable character.
var painted = regexp.MustCompile("\x1b7(?:\x1b\\[(\\d+)([AB]))?\x1b\\[(\\d+)G(?:\x1b\\[[0-9;]*m)*(.)\x1b\\[0m\x1b8")

func cellsIn(ansi string) map[[2]int]string {
	out := map[[2]int]string{}
	for _, m := range painted.FindAllStringSubmatch(ansi, -1) {
		row, _ := strconv.Atoi(m[1])
		if m[2] == "A" {
			row = -row
		}
		col, _ := strconv.Atoi(m[3])
		out[[2]int{row, col - 1}] = m[4]
	}
	return out
}

func power(ev Event, line string, cursor int, sc Screen) Effect {
	return Power(ev, line, cursor, sc, pal, 1, rand.New(rand.NewPCG(1, 2)))
}

func TestSparksStayOnBlankCellsAndAreErased(t *testing.T) {
	// Only the cursor's row is blank, to the right of the cursor.
	mask := strings.Repeat("0", MaskWidth) + strings.Repeat("1", MaskWidth) + strings.Repeat("0", MaskWidth)
	for _, ev := range []Event{Type, Delete} {
		e := power(ev, "ls", 2, Screen{Col: 10, Width: 80, Mask: mask})
		used := map[[2]int]bool{}
		for _, f := range e.Frames {
			for cell, ch := range cellsIn(f.Ansi) {
				if cell[0] == 0 && cell[1] <= 9 {
					continue // the glow on the line's own text
				}
				if cell[0] != 0 || cell[1] <= 10 || cell[1] >= 10+MaskWidth {
					t.Fatalf("%s: spark %q outside the blank cells at %v", ev, ch, cell)
				}
				used[cell] = true
			}
		}
		if len(used) == 0 {
			t.Fatalf("%s: no sparks", ev)
		}
		end := cellsIn(e.End)
		for cell := range used {
			if end[cell] != " " {
				t.Errorf("%s: spark at %v not erased", ev, cell)
			}
		}
		if !strings.HasSuffix(e.End, "\x1b]112\x07") {
			t.Errorf("%s: cursor color not reset", ev)
		}
	}
}

func TestTrailCoversPassedCharacters(t *testing.T) {
	mask := strings.Repeat("0", 3*MaskWidth)
	// Home: from 5 back to 0, prompt ends at column 4.
	e := power(Move, "abcde", 0, Screen{Col: 4, Width: 80, A: 5, Mask: mask})
	got := cellsIn(e.Frames[0].Ansi)
	for i, ch := range "abcde" {
		if got[[2]int{0, 4 + i}] != string(ch) {
			t.Fatalf("left jump painted %v", got)
		}
	}
	if len(got) != 5 || !e.Redraw {
		t.Fatalf("left jump painted %v redraw=%v", got, e.Redraw)
	}
	// End: from 0 to 5, cursor now past the last character.
	e = power(Move, "abcde", 5, Screen{Col: 9, Width: 80, A: 0, Mask: mask})
	if got := cellsIn(e.Frames[0].Ansi); len(got) != 5 || got[[2]int{0, 4}] != "a" || got[[2]int{0, 8}] != "e" {
		t.Fatalf("right jump painted %v", got)
	}
	if e := power(Move, "abc", 1, Screen{Col: 5, Width: 80, A: 1, Mask: mask}); len(e.Frames) != 0 {
		t.Error("a move of zero distance painted")
	}
}

func TestSelectionFollowsWrapping(t *testing.T) {
	// Width 10, cursor at index 8 on column 2 of the second row: index 5 is on the row above.
	e := power(Select, "abcdefgh", 8, Screen{Col: 2, Width: 10, A: 5, B: 8, Mask: strings.Repeat("0", 24)})
	got := cellsIn(e.Frames[len(e.Frames)-1].Ansi)
	want := map[[2]int]string{{-1, 9}: "f", {0, 0}: "g", {0, 1}: "h"}
	for cell, ch := range want {
		if got[cell] != ch {
			t.Fatalf("painted %v, want %v", got, want)
		}
	}
}

func TestNoEffectOnLinesOfUnknownWidth(t *testing.T) {
	sc := Screen{Col: 4, Width: 80, Mask: strings.Repeat("1", 24)}
	for _, line := range []string{"日本", "a\x1b[2Jb", "a\tb"} {
		if e := power(Type, line, 1, sc); len(e.Frames) != 0 {
			t.Errorf("%q painted", line)
		}
	}
}

func TestParseScreenAndWrite(t *testing.T) {
	mask := strings.Repeat("1", 24)
	sc, ok := ParseScreen("3 80 1 2 " + mask)
	if !ok || sc != (Screen{Col: 3, Width: 80, A: 1, B: 2, Mask: mask}) {
		t.Fatal(sc, ok)
	}
	for _, bad := range []string{"", "3 80 1 2", "3 0 1 2 " + mask, "-1 80 1 2 " + mask, "80 80 1 2 " + mask, "3 80 1 2 111"} {
		if _, ok := ParseScreen(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
	var b bytes.Buffer
	if err := WriteEffect(&b, power(Type, "x", 1, sc)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if !strings.HasPrefix(lines[0], "fx\t") || !strings.HasPrefix(lines[len(lines)-1], "end\t1\t") {
		t.Fatalf("%q", lines)
	}
}
