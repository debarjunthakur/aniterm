// Package wallpaper turns a picture into ASCII art, saved as a PNG that Windows
// Terminal shows as its background image.
package wallpaper

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"aniterm/internal/config"
)

const (
	cols    = 160
	cellW   = 12
	cellH   = 16
	maxRows = 240 // very tall pictures are squeezed
	prefix  = "wallpaper-"
)

// glyphs are 5x7 bitmaps from the faintest character to the densest: " .:-=+*#%@".
var glyphs = [10][7]byte{
	{},
	{0, 0, 0, 0, 0, 0b01100, 0b01100},
	{0, 0b01100, 0b01100, 0, 0b01100, 0b01100, 0},
	{0, 0, 0, 0b11111, 0, 0, 0},
	{0, 0, 0b11111, 0, 0b11111, 0, 0},
	{0, 0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0},
	{0, 0b10101, 0b01110, 0b11111, 0b01110, 0b10101, 0},
	{0b01010, 0b01010, 0b11111, 0b01010, 0b11111, 0b01010, 0b01010},
	{0b11001, 0b11010, 0b00010, 0b00100, 0b01000, 0b01011, 0b10011},
	{0b01110, 0b10001, 0b10111, 0b10101, 0b10111, 0b10000, 0b01110},
}

// Render draws img as ASCII art on a transparent canvas. Characters take the
// picture's colors, or tint if given. On a light background dark areas are the dense ones.
func Render(img image.Image, tint *color.NRGBA, light bool) *image.NRGBA {
	b := img.Bounds()
	rows := min(max((cols*cellW*b.Dy()/b.Dx()+cellH/2)/cellH, 1), maxRows)
	out := image.NewNRGBA(image.Rect(0, 0, cols*cellW, rows*cellH))
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			c, density := sample(img, image.Rect(
				b.Min.X+col*b.Dx()/cols, b.Min.Y+row*b.Dy()/rows,
				b.Min.X+(col+1)*b.Dx()/cols, b.Min.Y+(row+1)*b.Dy()/rows), light)
			if tint != nil {
				c = *tint
			}
			glyph := glyphs[int(density*float64(len(glyphs)-1)+0.5)]
			for y := 0; y < 14; y++ { // the bitmap at twice its size, one pixel in from the cell
				for x := 0; x < 10; x++ {
					if glyph[y/2]&(0b10000>>(x/2)) != 0 {
						out.SetNRGBA(col*cellW+1+x, row*cellH+1+y, c)
					}
				}
			}
		}
	}
	return out
}

// sample averages up to 4x4 points of area: its color and how dense its character is (0 to 1).
func sample(img image.Image, area image.Rectangle, light bool) (color.NRGBA, float64) {
	area.Max.X = max(area.Max.X, area.Min.X+1)
	area.Max.Y = max(area.Max.Y, area.Min.Y+1)
	var r, g, b, a, n float64
	for y := area.Min.Y; y < area.Max.Y; y += max(area.Dy()/4, 1) {
		for x := area.Min.X; x < area.Max.X; x += max(area.Dx()/4, 1) {
			pr, pg, pb, pa := img.At(x, y).RGBA()
			r, g, b, a, n = r+float64(pr), g+float64(pg), b+float64(pb), a+float64(pa), n+1
		}
	}
	if a == 0 {
		return color.NRGBA{}, 0 // see-through parts of the picture stay empty
	}
	r, g, b = r/a, g/a, b/a
	brightness := 0.2126*r + 0.7152*g + 0.0722*b
	if light {
		brightness = 1 - brightness
	}
	return color.NRGBA{uint8(r*255 + 0.5), uint8(g*255 + 0.5), uint8(b*255 + 0.5), 255},
		min(max(brightness, 0), 1) * a / n / 0xffff
}

// File renders the picture at src into dir and returns the new file's path. The name
// holds a hash of the content, because Terminal does not reload a changed file.
func File(src, dir string, tint *color.NRGBA, light bool) (string, error) {
	f, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer f.Close()
	// shortcut: EXIF rotation is ignored, read it if sideways phone photos matter.
	img, _, err := image.Decode(f)
	if errors.Is(err, image.ErrFormat) {
		return "", fmt.Errorf("%s: ASCII art needs a PNG, JPEG or GIF picture", src)
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", src, err)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, Render(img, tint, light)); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s%.12x.png", prefix, sha256.Sum256(data.Bytes())))
	return path, config.WriteAtomic(path, data.Bytes())
}

// Clean removes the generated pictures in dir, except keep.
func Clean(dir, keep string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if path != keep && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".png") {
			_ = os.Remove(path) // a leftover picture is harmless
		}
	}
}
