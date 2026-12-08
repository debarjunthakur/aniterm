package frames

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

// Effects ("power mode") are painted straight onto the screen with VT sequences.
// Sparks only use cells the hook reports as blank, and End blanks them again.
// Glow paints over the line's own characters, so the hook has the shell redraw
// the line afterwards.

const (
	// MaskWidth columns, starting at the cursor, on the rows above, at and below it.
	MaskWidth = 8
	maxTrail  = 24
	sparkSet  = "*+.'`~"
)

// Event is what happened at the cursor.
type Event string

const (
	Type   Event = "typing"
	Delete Event = "backspace"
	Move   Event = "move"
	Select Event = "select"
)

// Screen describes the line as drawn after the event.
type Screen struct {
	Col, Width int    // cursor column and window width
	A, B       int    // move: old cursor; select: selection start and end
	Mask       string // 3*MaskWidth characters, '1' where the cell is blank
}

// Palette is the colors effects use, each #rrggbb.
type Palette struct {
	Bg, Accent, Hot, Second string
}

// Paint is one effect frame: raw terminal output, then a pause.
type Paint struct {
	DelayMs int
	Ansi    string
}

// Effect is a whole effect. End must always be written, even when frames are cut short.
type Effect struct {
	Frames []Paint
	End    string
	Redraw bool // the line's characters were painted over
}

// ParseScreen reads "col width a b mask".
func ParseScreen(s string) (Screen, bool) {
	f := strings.Fields(s)
	if len(f) != 5 || len(f[4]) != 3*MaskWidth {
		return Screen{}, false
	}
	var n [4]int
	for i := range n {
		v, err := strconv.Atoi(f[i])
		if err != nil || v < 0 {
			return Screen{}, false
		}
		n[i] = v
	}
	if n[1] == 0 || n[0] >= n[1] {
		return Screen{}, false
	}
	return Screen{Col: n[0], Width: n[1], A: n[2], B: n[3], Mask: f[4]}, true
}

// Power builds the effect for an event. It returns an empty Effect for lines
// holding anything but printable ASCII, whose screen width it cannot know.
func Power(ev Event, line string, cursor int, sc Screen, pal Palette, speed float64, rnd *rand.Rand) Effect {
	if len(line) > maxRunes || strings.IndexFunc(line, func(r rune) bool { return r < ' ' || r > '~' }) >= 0 {
		return Effect{}
	}
	if cursor < 0 || cursor > len(line) {
		cursor = len(line)
	}
	if speed <= 0 {
		speed = 1
	}
	if rnd == nil {
		rnd = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	p := &painter{line: line, cursor: cursor, sc: sc, pal: pal, speed: speed, rnd: rnd}
	switch ev {
	case Type:
		p.burst(cursor-1, pal.Accent, pal.Second)
	case Delete:
		p.burst(cursor, pal.Hot, pal.Accent)
	case Move:
		p.trail(sc.A)
	case Select:
		p.sweep(sc.A, sc.B)
	}
	if len(p.out.Frames) == 0 {
		return Effect{}
	}
	p.out.End += "\x1b]112\x07" // cursor color back to the theme's
	return p.out
}

// WriteEffect prints "fx" lines for the frames and one "end" line.
func WriteEffect(w io.Writer, e Effect) error {
	if len(e.Frames) == 0 {
		return nil
	}
	for _, f := range e.Frames {
		if _, err := fmt.Fprintf(w, "fx\t%d\t%s\n", f.DelayMs, f.Ansi); err != nil {
			return err
		}
	}
	redraw := 0
	if e.Redraw {
		redraw = 1
	}
	_, err := fmt.Fprintf(w, "end\t%d\t%s\n", redraw, e.End)
	return err
}

type painter struct {
	line   string
	cursor int
	sc     Screen
	pal    Palette
	speed  float64
	rnd    *rand.Rand
	out    Effect
}

func (p *painter) frame(ansi string, baseMs float64) {
	p.out.Frames = append(p.out.Frames, Paint{int(math.Max(4, math.Round(baseMs/p.speed))), ansi})
}

// at writes text at a column of a row counted from the cursor's, then puts the cursor back.
func at(row, col int, style, text string) string {
	move := ""
	if row < 0 {
		move = fmt.Sprintf("\x1b[%dA", -row)
	} else if row > 0 {
		move = fmt.Sprintf("\x1b[%dB", row)
	}
	return fmt.Sprintf("\x1b7%s\x1b[%dG\x1b[0m%s%s\x1b[0m\x1b8", move, col+1, style, text)
}

// cell paints the line's character i with style, following line wrapping.
func (p *painter) cell(i int, style string) string {
	if i < 0 || i >= len(p.line) {
		return ""
	}
	pos := p.sc.Col + i - p.cursor
	row := pos / p.sc.Width
	if pos%p.sc.Width < 0 {
		row--
	}
	p.out.Redraw = true
	return at(row, pos-row*p.sc.Width, style, p.line[i:i+1])
}

func rgb(hex string) (r, g, b int) {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return int(v >> 16 & 255), int(v >> 8 & 255), int(v & 255)
}

func fg(hex string) string {
	r, g, b := rgb(hex)
	return fmt.Sprintf("\x1b[1;38;2;%d;%d;%dm", r, g, b)
}

// block is the theme's background color as text on a hex background.
func (p *painter) block(hex string) string {
	r, g, b := rgb(hex)
	x, y, z := rgb(p.pal.Bg)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm", x, y, z, r, g, b)
}

// blend moves a toward b: 0 is a, 1 is b.
func blend(a, b string, t float64) string {
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	m := func(x, y int) int { return int(math.Round(float64(x) + float64(y-x)*t)) }
	return fmt.Sprintf("#%02x%02x%02x", m(ar, br), m(ag, bg), m(ab, bb))
}

func cursorColor(hex string) string { return "\x1b]12;" + hex + "\x07" }

type spot struct{ row, col int }

// free lists the blank cells around the cursor, never the cursor's own cell.
func (p *painter) free() []spot {
	var out []spot
	for r := -1; r <= 1; r++ {
		for c := 0; c < MaskWidth; c++ {
			if r == 0 && c == 0 || p.sc.Col+c >= p.sc.Width-1 || p.sc.Mask[(r+1)*MaskWidth+c] != '1' {
				continue
			}
			out = append(out, spot{r, p.sc.Col + c})
		}
	}
	return out
}

// burst flashes the character at i and throws sparks that fly outward and die.
func (p *painter) burst(i int, color, second string) {
	spots := p.free()
	p.rnd.Shuffle(len(spots), func(a, b int) { spots[a], spots[b] = spots[b], spots[a] })
	spots = spots[:min(10, len(spots))]
	near, far := []spot{}, []spot{}
	for _, s := range spots {
		if s.col-p.sc.Col <= MaskWidth/2 && len(near) < 4 {
			near = append(near, s)
		} else if len(far) < 4 {
			far = append(far, s)
		}
	}
	sparks := func(cells []spot, hex string) string {
		var b strings.Builder
		for _, s := range cells {
			b.WriteString(at(s.row, s.col, fg(hex), string(sparkSet[p.rnd.IntN(len(sparkSet))])))
		}
		return b.String()
	}
	erase := func(cells []spot) string {
		var b strings.Builder
		for _, s := range cells {
			b.WriteString(at(s.row, s.col, "", " "))
		}
		return b.String()
	}
	p.frame(cursorColor(second)+p.cell(i, p.block(color))+sparks(near, color), 30)
	p.frame(cursorColor(color)+p.cell(i, fg(color))+erase(near)+sparks(far, second), 35)
	p.frame(erase(far)+sparks(near, blend(color, p.pal.Bg, 0.5)), 25)
	p.out.End = erase(near) + erase(far)
}

// trail lights the characters the cursor jumped over, brightest at the destination.
func (p *painter) trail(old int) {
	dist := p.cursor - old
	if dist == 0 {
		return
	}
	step := 1
	if dist > 0 {
		step = -1 // walk from the destination back toward where the cursor was
	}
	n := min(maxTrail, dist*-step)
	for _, fade := range []float64{0, 0.35, 0.65} {
		ansi := cursorColor(blend(p.pal.Accent, p.pal.Second, fade))
		for k := 1; k <= n; k++ {
			i := p.cursor + step*k
			if step > 0 {
				i-- // moving left, the passed characters start at the cursor
			}
			glow := fade + float64(k-1)/float64(n)*(1-fade)
			ansi += p.cell(i, p.block(blend(p.pal.Accent, p.pal.Bg, glow*0.85)))
		}
		p.frame(ansi, 28)
	}
}

// sweep runs a bright wave across the selected characters.
func (p *painter) sweep(start, end int) {
	start, end = max(0, start), min(end, len(p.line))
	if end <= start {
		return
	}
	if end-start > 4*maxTrail { // a huge selection is not worth painting
		return
	}
	chunk := ceilDiv(end-start, 4)
	for head := start + chunk; ; head += chunk {
		ansi := cursorColor(p.pal.Second)
		for i := start; i < min(head, end); i++ {
			hex := p.pal.Accent
			if i >= head-chunk {
				hex = p.pal.Second
			}
			ansi += p.cell(i, p.block(hex))
		}
		p.frame(ansi, 22)
		if head >= end {
			return
		}
	}
}
