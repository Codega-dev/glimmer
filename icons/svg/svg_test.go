package svg

import (
	"testing"

	"github.com/ricochet2200/glimmer/icons"
)

const minimalSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="white"/></svg>`

func TestRasterizeAndCache(t *testing.T) {
	s := icons.NewSet("test")
	if err := s.Register("square", []byte(minimalSVG)); err != nil {
		t.Fatalf("Register: %v", err)
	}
	img := s.Get("square", 24)
	if img == nil {
		t.Fatal("Get returned nil with leaf linked")
	}
	if dx, dy := img.Bounds().Dx(), img.Bounds().Dy(); dx != 24 || dy != 24 {
		t.Errorf("expected 24x24, got %dx%d", dx, dy)
	}
	again := s.Get("square", 24)
	if again != img {
		t.Error("second Get should return the cached instance")
	}
}
