package shots

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestCheckReportsABlankBasePicture copies a small widgets tree to a temp
// dir, overwrites one base.png with a flat picture, and requires Check to
// report a "blank" Problem for it.
func TestCheckReportsABlankBasePicture(t *testing.T) {
	src := filepath.Join("..", "..", "..", "docs", "kb", "widgets")
	dir := t.TempDir()
	// Copy one page's assets so Check has a real manifest and a base
	// picture to flatten.
	rel := "display/spacer/default.assets/base.png"
	dst := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read source base.png: %v", err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
	// A second, non-blank-by-design page whose base we flatten.
	rel2 := "inputs/button/text.assets/base.png"
	dst2 := filepath.Join(dir, filepath.FromSlash(rel2))
	if err := os.MkdirAll(filepath.Dir(dst2), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff})
		}
	}
	f, err := os.Create(dst2)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	// Write a manifest that Check accepts: only the spacer entry, which
	// is blank by design and must not be reported.
	m := Manifest{}
	if err := WriteManifest(filepath.Join(dir, ManifestName), m); err != nil {
		t.Fatal(err)
	}
	problems, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range problems {
		if p.Path == rel2 && p.Kind == "blank" {
			found = true
		}
		if p.Path == rel && p.Kind == "blank" {
			t.Errorf("blank-by-design %s reported as blank", rel)
		}
	}
	if !found {
		t.Fatalf("no blank Problem for %s; got %v", rel2, problems)
	}
}
