//go:build !js

package emoji

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestSystemFont reads the emoji of the machine the test runs on.
func TestSystemFont(t *testing.T) {
	path := systemFont()
	if path == "" {
		t.Skip("this system has no emoji font glimmer reads")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("no emoji font at", path)
	}
	src := System()
	sequences := map[string]string{
		"a face":                "😀",
		"a family":              "👨\u200d👩\u200d👧",
		"a flag":                "🇳🇴",
		"a region's flag":       "🏴\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F",
		"a skin tone":           "👍🏿",
		"a keycap":              "1\ufe0f\u20e3",
		"a sign asked as emoji": "⚠\ufe0f",
		"two skin tones":        "🧑🏻\u200d🤝\u200d🧑🏿",
	}
	for name, s := range sequences {
		if !src.HasEmoji(s) {
			t.Errorf("%s (%+q) is not in the font", name, s)
			continue
		}
		img := src.EmojiPicture(s)
		if img == nil {
			t.Errorf("%s (%+q) has no picture", name, s)
			continue
		}
		if side := max(img.Bounds().Dx(), img.Bounds().Dy()); side < 64 || side > canvas.EmojiPictureSize {
			t.Errorf("%s: a picture of %v", name, img.Bounds())
		}
		// Noto has drawn families as grey silhouettes since Unicode 15.1.
		wantsColour := name != "a family"
		if inked, coloured := count(img); inked < 1000 || wantsColour && coloured == 0 {
			t.Errorf("%s: %d pixels are inked and %d in colour", name, inked, coloured)
		}
	}
	for _, s := range []string{"a", "Δ", "\U0001FAFF\U0001FAFF", "\ue123", ""} {
		if src.HasEmoji(s) || src.EmojiPicture(s) != nil {
			t.Errorf("%+q is taken for an emoji", s)
		}
	}
}

func count(img image.Image) (inked, coloured int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0x8000 {
				inked++
				if max(r, g, bl)-min(r, g, bl) > 0x1800 {
					coloured++
				}
			}
		}
	}
	return inked, coloured
}

// TestNoFont: a machine without the font, or with a file that is none, has no
// emoji and no error.
func TestNoFont(t *testing.T) {
	bad := t.TempDir() + "/font.ttf"
	if err := os.WriteFile(bad, bytes.Repeat([]byte("ttcf\x00\x01"), 400), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", t.TempDir() + "/none.ttf", bad} {
		s := &fileSource{find: func() string { return path }}
		if s.HasEmoji("😀") || s.EmojiPicture("😀") != nil {
			t.Errorf("%q has emoji", path)
		}
	}
	_, ttf := canvas.BundledFont(canvas.FamilySans, false)
	if _, err := openPictureFont(bytes.NewReader(ttf)); err == nil {
		t.Error("a font without pictures is taken for an emoji font")
	}
}

// TestFindFile looks in the folders below, as distributions differ in theirs.
func TestFindFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(dir+"/truetype/noto", 0o700); err != nil {
		t.Fatal(err)
	}
	want := dir + "/truetype/noto/NotoColorEmoji.ttf"
	if err := os.WriteFile(want, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := findFile(dir, "NotoColorEmoji.ttf"); got != want {
		t.Errorf("found %q, want %q", got, want)
	}
	if got := findFile(dir, "Other.ttf"); got != "" {
		t.Errorf("found %q, want nothing", got)
	}
}
