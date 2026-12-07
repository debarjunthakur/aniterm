// Package frames turns "line A became line B" into a short list of timed frames.
// Shells do not compute animation themselves: they pass the before and after
// lines here and play back whatever comes out. That keeps the logic in one
// tested place and out of the PowerShell hook.
package frames

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"strings"
	"unicode"

	"aniterm/internal/styles"
)

const (
	maxRunes     = 500 // longer lines are not animated
	maxFrames    = 40
	noise        = "!<>-_\\/[]{}=+*^?#~"
	particleDust = ".:'`,*"
)

// Frame is one line state to draw, followed by a pause.
type Frame struct {
	CharCursor int    // cursor position in characters
	ByteCursor int    // cursor position in bytes
	DelayMs    int    // pause after drawing this frame
	Text       string // full line contents
}

// Input is the transition to animate.
type Input struct {
	From   string
	To     string
	Cursor int // cursor in To, in characters; negative means end of line
}

// Options controls randomness. A nil Rand uses the global generator.
type Options struct {
	Speed float64
	Rand  *rand.Rand
}

// Generate returns frames that take the line from In.From to In.To.
// It returns nothing when the style is "none", the line is too long, or the
// two lines are identical. The last frame always shows In.To.
func Generate(kind styles.Kind, style string, in Input, opt Options) ([]Frame, error) {
	st, err := styles.Lookup(kind, style)
	if err != nil {
		return nil, err
	}
	if st.Name == "none" || in.From == in.To {
		return nil, nil
	}
	from, to := []rune(in.From), []rune(in.To)
	if len(from)+len(to) > maxRunes {
		return nil, nil
	}
	speed := opt.Speed
	if speed <= 0 {
		speed = 1
	}
	rnd := opt.Rand
	if rnd == nil {
		rnd = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	cursor := in.Cursor
	if cursor < 0 || cursor > len(to) {
		cursor = len(to)
	}
	g := &gen{from: from, to: to, cursor: cursor, speed: speed, rnd: rnd}

	switch st.Name {
	case "glitch":
		g.glitch()
	case "blink":
		g.blink()
	case "dissolve":
		g.dissolve()
	case "scramble":
		g.scramble()
	case "typeout":
		g.typeout()
	case "erase":
		g.erase()
	case "particles":
		g.particles()
	case "wipe":
		g.wipe()
	case "blur":
		g.blur(kind == styles.Backspace)
	case "spring":
		g.spring()
	case "tracking":
		g.tracking()
	case "accelerate":
		g.accelerate()
	case "snap":
		g.snap()
	case "ghost", "keycap": // their animation is the Hint shown before Tab
	default:
		return nil, fmt.Errorf("no generator for style %q", st.Name)
	}
	g.add(to, 0) // always finish on the exact target line
	return g.frames, nil
}

// Hint returns the text to draw after the cursor while the user is idle and Tab
// has a suggestion. suffix is what Tab would add. Only ghost and keycap have one.
func Hint(style, suffix string, speed float64) []Frame {
	rest := []rune(suffix)
	if len(rest) == 0 || len(rest) > maxRunes {
		return nil
	}
	if speed <= 0 {
		speed = 1
	}
	g := &gen{speed: speed}
	switch style {
	case "ghost":
		chunk := ceilDiv(len(rest), 20)
		for k := chunk; ; k += chunk {
			if k >= len(rest) {
				g.add(rest, 0)
				break
			}
			g.add(rest[:k], 30)
		}
	case "keycap":
		for i := 0; i < 3; i++ {
			g.add([]rune("  [Tab]  "), 250)
			g.add([]rune(" [ Tab ] "), 250)
		}
		g.add([]rune("  [Tab]  "), 0)
	}
	return g.frames
}

// Write prints frames as tab-separated lines: charCursor, byteCursor, delay, text.
// Tabs and control characters in the text are already replaced with spaces.
func Write(w io.Writer, fs []Frame) error {
	for _, f := range fs {
		if _, err := fmt.Fprintf(w, "%d\t%d\t%d\t%s\n", f.CharCursor, f.ByteCursor, f.DelayMs, f.Text); err != nil {
			return err
		}
	}
	return nil
}

type gen struct {
	from, to []rune
	cursor   int
	speed    float64
	rnd      *rand.Rand
	frames   []Frame
}

// add records one frame. baseMs is the pause at speed 1; it is scaled by speed.
func (g *gen) add(line []rune, baseMs float64) {
	if len(g.frames) >= maxFrames {
		return
	}
	c := g.cursor
	if c > len(line) {
		c = len(line)
	}
	ms := 0
	if baseMs > 0 {
		ms = int(math.Max(4, math.Round(baseMs/g.speed)))
	}
	g.frames = append(g.frames, Frame{
		CharCursor: c,
		ByteCursor: len(string(line[:c])),
		DelayMs:    ms,
		Text:       sanitize(string(line)),
	})
}

// diff returns the common prefix length and the end of the differing span in both lines.
func (g *gen) diff() (p, fromEnd, toEnd int) {
	for p < len(g.from) && p < len(g.to) && g.from[p] == g.to[p] {
		p++
	}
	s := 0
	for s < len(g.from)-p && s < len(g.to)-p && g.from[len(g.from)-1-s] == g.to[len(g.to)-1-s] {
		s++
	}
	return p, len(g.from) - s, len(g.to) - s
}

// layout is the longer of the two lines, with the span that changes in it.
func (g *gen) layout() (line []rune, start, end int) {
	p, fromEnd, toEnd := g.diff()
	if len(g.to) >= len(g.from) {
		return g.to, p, toEnd
	}
	return g.from, p, fromEnd
}

func (g *gen) noiseRune() rune {
	return rune(noise[g.rnd.IntN(len(noise))])
}

// withSpan returns line with [start,end) replaced using fill.
func withSpan(line []rune, start, end int, fill func(i int) rune) []rune {
	out := make([]rune, len(line))
	copy(out, line)
	for i := start; i < end && i < len(out); i++ {
		out[i] = fill(i)
	}
	return out
}

func (g *gen) glitch() {
	line, start, end := g.layout()
	if end <= start {
		return
	}
	for round := 0; round < 2; round++ {
		g.add(withSpan(line, start, end, func(int) rune { return g.noiseRune() }), 22)
	}
}

func (g *gen) blink() {
	line, start, end := g.layout()
	if end <= start {
		return
	}
	g.add(line, 70)
	g.add(withSpan(line, start, end, func(int) rune { return ' ' }), 50)
	g.add(line, 70)
}

func (g *gen) dissolve() {
	line, start, end := g.layout()
	if end <= start {
		return
	}
	// Noise first, then the span thins to blanks, one step at a time.
	g.add(withSpan(line, start, end, func(int) rune { return g.noiseRune() }), 25)
	g.add(withSpan(line, start, end, func(i int) rune {
		if (i-start)%2 == 0 {
			return g.noiseRune()
		}
		return ' '
	}), 25)
	g.add(withSpan(line, start, end, func(int) rune { return ' ' }), 25)
}

// scramble resolves the changed region left to right out of noise.
func (g *gen) scramble() {
	p, _, _ := g.diff()
	n := maxInt(len(g.from), len(g.to))
	regionLen := n - p
	if regionLen <= 0 {
		return
	}
	steps := clamp(regionLen+4, 8, 24)
	settle := make([]float64, n)
	for i := p; i < n; i++ {
		settle[i] = float64(i-p)/float64(regionLen)*0.7 + g.rnd.Float64()*0.3
	}
	for s := 1; s <= steps; s++ {
		t := float64(s) / float64(steps)
		line := make([]rune, n)
		for i := 0; i < n; i++ {
			switch {
			case i < p:
				line[i] = g.to[i]
			case t >= settle[i]:
				if i < len(g.to) {
					line[i] = g.to[i]
				} else {
					line[i] = ' '
				}
			default:
				line[i] = g.noiseRune()
			}
		}
		g.add(line, 26)
	}
}

// typeout erases from the current line down to the common prefix, then types the rest.
func (g *gen) typeout() {
	p, _, _ := g.diff()
	if len(g.from) > p {
		chunk := maxInt(1, ceilDiv(len(g.from)-p, 10))
		for k := len(g.from); k > p; k -= chunk {
			keep := maxInt(p, k-chunk)
			g.add(g.from[:keep], 18)
		}
	}
	if len(g.to) > p {
		chunk := maxInt(1, ceilDiv(len(g.to)-p, 16))
		for k := p + chunk; ; k += chunk {
			if k > len(g.to) {
				k = len(g.to)
			}
			g.add(g.to[:k], 28)
			if k == len(g.to) {
				break
			}
		}
	}
}

// wipe reveals the new line from the left, replacing the old one as it goes.
func (g *gen) wipe() {
	p, _, _ := g.diff()
	n := maxInt(len(g.from), len(g.to))
	steps := clamp(n-p, 4, 10)
	for s := 1; s <= steps; s++ {
		k := p + ceilDiv((n-p)*s, steps)
		line := make([]rune, n)
		for i := 0; i < n; i++ {
			src := g.from
			if i < k {
				src = g.to
			}
			if i < len(src) {
				line[i] = src[i]
			} else {
				line[i] = ' '
			}
		}
		g.add(line, 18)
	}
}

// sanitize keeps the line on one row: control characters become spaces and
// the rune count stays the same, so cursor positions stay valid.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}

// erase eats the deleted span from the right, one chunk per frame, leaving an underscore as the eraser.
func (g *gen) erase() {
	p, fromEnd, _ := g.diff()
	if fromEnd <= p {
		return
	}
	chunk := maxInt(1, ceilDiv(fromEnd-p, 10))
	for k := fromEnd; k > p; k -= chunk {
		lo := maxInt(p, k-chunk)
		g.add(withSpan(g.from, lo, fromEnd, func(i int) rune {
			if i < k {
				return '_'
			}
			return ' '
		}), 22)
	}
}

// particles breaks the old span into dust, then gathers dust into the new span.
func (g *gen) particles() {
	p, fromEnd, toEnd := g.diff()
	if fromEnd > p {
		g.dust(g.from, p, fromEnd, false)
	}
	if toEnd > p {
		g.dust(g.to, p, toEnd, true)
	}
}

// dust animates line[start:end]: each character gets a random moment to turn
// to dust. Disintegrating, it goes character, dust, blank; gathering, the reverse.
func (g *gen) dust(line []rune, start, end int, gather bool) {
	steps := clamp(end-start+3, 5, 10)
	when := make([]float64, end-start)
	for i := range when {
		when[i] = g.rnd.Float64() * 0.75
	}
	for s := 1; s <= steps; s++ {
		t := float64(s) / float64(steps)
		if gather {
			t = 1 - t
		}
		g.add(withSpan(line, start, end, func(i int) rune {
			switch w := when[i-start]; {
			case line[i] == ' ' || t < w:
				return line[i]
			case t < w+0.25:
				return rune(particleDust[g.rnd.IntN(len(particleDust))])
			default:
				return ' '
			}
		}), 24)
	}
}

// shade replaces line[start:end] with one glyph, leaving spaces alone.
func shade(line []rune, start, end int, glyph rune) []rune {
	return withSpan(line, start, end, func(i int) rune {
		if line[i] == ' ' {
			return ' '
		}
		return glyph
	})
}

// blur sharpens the new span out of shade blocks, or, going out, melts the old one into them.
func (g *gen) blur(out bool) {
	p, fromEnd, toEnd := g.diff()
	line, end, steps := g.to, toEnd, "░▒▓"
	if out {
		line, end, steps = g.from, fromEnd, "▓▒░"
	}
	if end <= p {
		return
	}
	for _, glyph := range steps {
		g.add(shade(line, p, end, glyph), 25)
	}
}

// spring shows a small dot, then an oversized letter, before the real one.
func (g *gen) spring() {
	p, _, toEnd := g.diff()
	if toEnd <= p {
		return
	}
	g.add(shade(g.to, p, toEnd, '·'), 25)
	g.add(withSpan(g.to, p, toEnd, func(i int) rune {
		r := g.to[i]
		if up := unicode.ToUpper(r); up != r || r == ' ' {
			return up
		}
		return '●'
	}), 70)
}

// spread draws the new span pushed right by lead cells, with gap cells between letters.
func (g *gen) spread(start, end, lead, gap int, baseMs float64) {
	line := append([]rune{}, g.to[:start]...)
	line = append(line, []rune(strings.Repeat(" ", lead))...)
	for i := start; i < end; i++ {
		if i > start {
			line = append(line, []rune(strings.Repeat(" ", gap))...)
		}
		line = append(line, g.to[i])
	}
	extra := len(line) - end
	line = append(line, g.to[end:]...)
	cursor := g.cursor
	if cursor >= end {
		g.cursor += extra
	}
	g.add(line, baseMs)
	g.cursor = cursor
}

func (g *gen) tracking() {
	p, _, toEnd := g.diff()
	if toEnd <= p {
		return
	}
	for gap := 3; gap > 0; gap-- {
		g.spread(p, toEnd, gap, gap, 35)
	}
}

// snap flies the new text in from the right, hits, bounces once and rests.
func (g *gen) snap() {
	p, _, toEnd := g.diff()
	if toEnd <= p {
		return
	}
	for _, lead := range []int{3, 1, 0, 1} {
		g.spread(p, toEnd, lead, 0, 40)
	}
}

// accelerate removes the deleted span from the right, waiting less after each step.
func (g *gen) accelerate() {
	p, fromEnd, _ := g.diff()
	if fromEnd <= p {
		return
	}
	chunk := ceilDiv(fromEnd-p, 20) // stays under maxFrames on long deletes
	cursor, ms := g.cursor, 90.0
	for k := fromEnd; k > p; k -= chunk {
		g.cursor = k
		g.add(append(append([]rune{}, g.from[:k]...), g.from[fromEnd:]...), ms)
		ms = math.Max(12, ms*0.75)
	}
	g.cursor = cursor
}
