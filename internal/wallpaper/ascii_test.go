package wallpaper

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// halves is black on the left and white on the right.
func halves() image.Image {
	img := image.NewGray(image.Rect(0, 0, 320, 160))
	for y := 0; y < 160; y++ {
		for x := 160; x < 320; x++ {
			img.SetGray(x, y, color.Gray{255})
		}
	}
	return img
}

// ink counts the drawn pixels left and right of the middle.
func ink(img *image.NRGBA) (left, right int) {
	b := img.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			switch {
			case img.NRGBAAt(x, y).A == 0:
			case x < b.Dx()/2:
				left++
			default:
				right++
			}
		}
	}
	return left, right
}

func TestRenderFollowsBrightness(t *testing.T) {
	dark := Render(halves(), nil, false)
	if dark.Bounds().Dx() != 1920 || dark.Bounds().Dy() != 960 {
		t.Fatalf("size = %v", dark.Bounds())
	}
	if l, r := ink(dark); l != 0 || r == 0 {
		t.Errorf("dark theme: ink left %d, right %d", l, r)
	}
	if l, r := ink(Render(halves(), nil, true)); l == 0 || r != 0 {
		t.Errorf("light theme: ink left %d, right %d", l, r)
	}
}

func TestRenderTint(t *testing.T) {
	tint := color.NRGBA{200, 10, 20, 255}
	img := Render(halves(), &tint, false)
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if c := img.NRGBAAt(x, y); c.A != 0 && c != tint {
				t.Fatalf("pixel %d,%d = %v", x, y, c)
			}
		}
	}
}

func TestRenderOddShapes(t *testing.T) {
	for _, size := range []image.Point{{1, 1}, {1, 4000}, {4000, 1}} {
		b := Render(image.NewGray(image.Rectangle{Max: size}), nil, false).Bounds()
		if b.Dy() < cellH || b.Dy() > maxRows*cellH {
			t.Errorf("%v: height %d", size, b.Dy())
		}
	}
}

func TestFileAndClean(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, halves()); err != nil {
		t.Fatal(err)
	}
	f.Close()
	out := filepath.Join(dir, "data")
	first, err := File(src, out, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	second, err := File(src, out, nil, true) // Terminal only reloads a new path
	if err != nil || second == first {
		t.Fatalf("%q, %q, %v", first, second, err)
	}
	Clean(out, second)
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Error("old file kept")
	}
	if _, err := os.Stat(second); err != nil {
		t.Error("new file removed")
	}
	os.WriteFile(src, []byte("not a picture"), 0o644)
	if _, err := File(src, out, nil, false); err == nil {
		t.Error("garbage accepted")
	}
}
