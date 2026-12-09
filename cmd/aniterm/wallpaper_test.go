package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useWallpaperEnv gives temp settings, a temp home and a picture to use.
func useWallpaperEnv(t *testing.T) (cfg, wt, photo, data string) {
	t.Helper()
	cfg, wt = useTempConfig(t), useTempTerminal(t)
	home := t.TempDir()
	for _, v := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "XDG_DATA_HOME", "ZDOTDIR"} {
		t.Setenv(v, home)
	}
	photo = filepath.Join(home, "photo.png")
	f, err := os.Create(photo)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewGray(image.Rect(0, 0, 32, 18))); err != nil {
		t.Fatal(err)
	}
	return cfg, wt, photo, filepath.Join(home, "aniterm")
}

func read(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func drawn(data string) []string {
	files, _ := filepath.Glob(filepath.Join(data, "wallpaper-*.png"))
	return files
}

func mustRun(t *testing.T, args ...string) {
	t.Helper()
	if code, _, errs := runArgs(t, "", args...); code != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, errs)
	}
}

func TestWallpaperSetAdjustAndOff(t *testing.T) {
	cfg, wt, photo, _ := useWallpaperEnv(t)
	mustRun(t, "wallpaper", photo, "40")
	if got := read(wt); !strings.Contains(got, "photo.png") || !strings.Contains(got, `"backgroundImageOpacity": 0.6`) || !strings.Contains(got, `"opacity":70`) {
		t.Fatalf("settings: %s", got)
	}
	mustRun(t, "wallpaper", "10")
	mustRun(t, "reset")
	if got := read(cfg); !strings.Contains(got, `"transparency": 10`) || !strings.Contains(got, `"style": "image"`) {
		t.Fatalf("config: %s", got)
	}
	mustRun(t, "wallpaper", "desktop")
	if got := read(wt); !strings.Contains(got, `"desktopWallpaper"`) || !strings.Contains(got, `"backgroundImageOpacity": 0.9`) {
		t.Fatalf("settings: %s", got)
	}
	mustRun(t, "wallpaper", "off")
	if got := read(wt); !strings.Contains(got, `"backgroundImage": null`) {
		t.Errorf("settings: %s", got)
	}
	if got := read(cfg); strings.Contains(got, "wallpaper") {
		t.Errorf("config: %s", got)
	}
}

func TestASCIIWallpaperFollowsTheThemeAndIsRemoved(t *testing.T) {
	_, wt, photo, data := useWallpaperEnv(t)
	mustRun(t, "wallpaper", photo, "ascii-theme")
	first := drawn(data)
	if len(first) != 1 || !strings.Contains(read(wt), filepath.Base(first[0])) {
		t.Fatalf("drawn %v, settings: %s", first, read(wt))
	}
	mustRun(t, "theme", "latte") // light theme: a black picture turns into dense characters
	second := drawn(data)
	if len(second) != 1 || second[0] == first[0] || !strings.Contains(read(wt), filepath.Base(second[0])) {
		t.Fatalf("not redrawn: %v then %v", first, second)
	}
	os.Remove(photo)
	if code, _, errs := runArgs(t, "", "theme", "nord"); code != 0 || !strings.Contains(errs, "wallpaper") {
		t.Fatalf("a missing picture must only warn: %d %q", code, errs)
	}
	if got := drawn(data); len(got) != 1 || got[0] != second[0] {
		t.Fatalf("old drawing lost: %v", got)
	}
	mustRun(t, "theme", "off")
	if !strings.Contains(read(wt), filepath.Base(second[0])) {
		t.Fatalf("theme off removed the wallpaper: %s", read(wt))
	}
	mustRun(t, "wallpaper", "off")
	if len(drawn(data)) != 0 || !strings.Contains(read(wt), `"backgroundImage": null`) {
		t.Errorf("left over: %v %s", drawn(data), read(wt))
	}
}

func TestUninstallRemovesWallpaperAndTheme(t *testing.T) {
	_, wt, photo, data := useWallpaperEnv(t)
	mustRun(t, "theme", "dracula")
	mustRun(t, "wallpaper", photo, "ascii")
	mustRun(t, "uninstall")
	got := read(wt)
	if !strings.Contains(got, `"colorScheme":"Batman"`) || !strings.Contains(got, `"backgroundImage": null`) || len(drawn(data)) != 0 {
		t.Errorf("left over: %v %s", drawn(data), got)
	}
}

func TestWallpaperRejectsBadInputWithoutWriting(t *testing.T) {
	cfg, wt, photo, data := useWallpaperEnv(t)
	text := filepath.Join(t.TempDir(), "notes.txt")
	bmp := filepath.Join(t.TempDir(), "old.bmp")
	os.WriteFile(text, []byte("x"), 0o644)
	os.WriteFile(bmp, []byte("BMxxxx"), 0o644)
	before := read(wt)
	for _, args := range [][]string{
		{"missing.png"}, {text}, {t.TempDir()}, {photo, "101"}, {photo, "blurry"}, {"50"}, {"off", "now"}, {bmp, "ascii"},
	} {
		if code, _, _ := runArgs(t, "", append([]string{"wallpaper"}, args...)...); code == 0 {
			t.Errorf("%v accepted", args)
		}
	}
	if read(wt) != before || read(cfg) != "" || len(drawn(data)) != 0 {
		t.Error("rejected input still changed something")
	}
}
