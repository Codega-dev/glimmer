package icons

import (
	"bytes"
	"image"
	"image/png"
	"sync"
	"testing"
)

const minimalSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="white"/></svg>`

// testMask returns a white-with-alpha mask for fallback tests.
func testMask() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+0] = 0xff
		img.Pix[i+1] = 0xff
		img.Pix[i+2] = 0xff
		img.Pix[i+3] = 0xff
	}
	return img
}

func TestRegisterAndGet(t *testing.T) {
	s := NewSet("test")
	if err := s.RegisterImage("square", testMask()); err != nil {
		t.Fatalf("RegisterImage: %v", err)
	}
	img := s.Get("square", 24)
	if img == nil {
		t.Fatal("Get returned nil after RegisterImage")
	}
	if dx, dy := img.Bounds().Dx(), img.Bounds().Dy(); dx != 24 || dy != 24 {
		t.Errorf("expected 24x24, got %dx%d", dx, dy)
	}
}

func TestCacheHit(t *testing.T) {
	s := NewSet("test")
	_ = s.RegisterImage("square", testMask())
	a := s.Get("square", 32)
	b := s.Get("square", 32)
	if a == nil {
		t.Fatal("first Get returned nil")
	}
	if a != b {
		t.Error("second Get should return the same cached *ebiten.Image")
	}
}

func TestRegisterInvalidatesCache(t *testing.T) {
	s := NewSet("test")
	_ = s.RegisterImage("square", testMask())
	before := s.Get("square", 24)
	// Re-register the same name — cache for that name must be dropped.
	_ = s.RegisterImage("square", testMask())
	after := s.Get("square", 24)
	// Both calls should succeed (non-nil); identity may differ.
	if before == nil || after == nil {
		t.Fatal("Get returned nil")
	}
}

func TestGetUnknownReturnsNil(t *testing.T) {
	s := NewSet("test")
	if s.Get("nonexistent", 24) != nil {
		t.Error("expected nil for unknown name")
	}
}

func TestSizeZeroDefaultsTo24(t *testing.T) {
	s := NewSet("test")
	_ = s.RegisterImage("square", testMask())
	img := s.Get("square", 0)
	if img == nil {
		t.Fatal("Get(square, 0) returned nil")
	}
	if dx := img.Bounds().Dx(); dx != 24 {
		t.Errorf("size 0 should default to 24, got %d", dx)
	}
}

func TestNames(t *testing.T) {
	s := NewSet("test")
	_ = s.Register("b", []byte(minimalSVG))
	_ = s.Register("a", []byte(minimalSVG))
	names := s.Names()
	if len(names) != 2 {
		t.Fatalf("expected 2 names, got %d", len(names))
	}
	if names[0] != "a" || names[1] != "b" {
		t.Errorf("expected sorted [a b], got %v", names)
	}
}

func TestRegisterEmptyErrors(t *testing.T) {
	s := NewSet("test")
	if err := s.Register("", []byte(minimalSVG)); err == nil {
		t.Error("expected error for empty name")
	}
	if err := s.Register("x", nil); err == nil {
		t.Error("expected error for nil svg")
	}
	if err := s.RegisterImage("", testMask()); err == nil {
		t.Error("expected error for empty name (image)")
	}
	if err := s.RegisterImage("x", nil); err == nil {
		t.Error("expected error for nil image")
	}
}

// encodeTestPNG encodes img as PNG bytes for RegisterPNG tests.
func encodeTestPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestRegisterPNGDefersDecode(t *testing.T) {
	s := NewSet("test")
	a := encodeTestPNG(t, testMask())
	b := encodeTestPNG(t, testMask())
	c := encodeTestPNG(t, testMask())
	if err := s.RegisterPNG("a", a); err != nil {
		t.Fatalf("RegisterPNG a: %v", err)
	}
	if err := s.RegisterPNG("b", b); err != nil {
		t.Fatalf("RegisterPNG b: %v", err)
	}
	if err := s.RegisterPNG("c", c); err != nil {
		t.Fatalf("RegisterPNG c: %v", err)
	}
	if len(s.imgs) != 0 {
		t.Fatalf("RegisterPNG decoded %d masks, want 0", len(s.imgs))
	}
	// Names lists PNG-only names, consistent with RegisterImage-only names.
	names := s.Names()
	if len(names) != 3 || names[0] != "a" || names[1] != "b" || names[2] != "c" {
		t.Fatalf("Names() = %v, want [a b c]", names)
	}

	// Get of one decodes exactly that one.
	img := s.Get("a", 24)
	if img == nil {
		t.Fatal("Get(a, 24) returned nil after RegisterPNG")
	}
	if len(s.imgs) != 1 {
		t.Fatalf("after one Get, decoded masks = %d, want 1", len(s.imgs))
	}
	if s.imgs["a"] == nil {
		t.Fatal("expected decoded mask stored for a")
	}
	if s.imgs["b"] != nil || s.imgs["c"] != nil {
		t.Fatal("Get(a) must not decode b or c")
	}

	// A second Get at another size does not decode again: same mask instance.
	before := s.imgs["a"]
	bigger := s.Get("a", 48)
	if bigger == nil {
		t.Fatal("Get(a, 48) returned nil")
	}
	if dx := bigger.Bounds().Dx(); dx != 48 {
		t.Errorf("expected 48px, got %d", dx)
	}
	after := s.imgs["a"]
	if before != after {
		t.Error("second Get at another size decoded again: stored mask instance changed")
	}

	// Get returns the same image for the same name and size.
	again := s.Get("a", 24)
	if again != img {
		t.Error("same (name, size) Get should return the same image instance")
	}

	// Re-registering evicts the decoded mask and cached rasters.
	fresh := encodeTestPNG(t, testMask())
	if err := s.RegisterPNG("a", fresh); err != nil {
		t.Fatalf("re-RegisterPNG: %v", err)
	}
	if s.imgs["a"] != nil {
		t.Error("re-RegisterPNG should evict the decoded mask")
	}
	for k, e := range s.cache {
		if k.name == "a" {
			t.Errorf("re-RegisterPNG should evict cached raster %v", k)
			_ = e
		}
	}
	redrawn := s.Get("a", 24)
	if redrawn == nil {
		t.Fatal("Get after re-register returned nil")
	}
	if redrawn == img {
		t.Error("Get after re-register should not return the evicted image")
	}

	// Empty name or empty bytes is an error.
	if err := s.RegisterPNG("", a); err == nil {
		t.Error("expected error for empty name")
	}
	if err := s.RegisterPNG("empty", nil); err == nil {
		t.Error("expected error for empty png bytes")
	}
}

func TestRegisterPNGInvalidBytesResolveNil(t *testing.T) {
	s := NewSet("test")
	if err := s.RegisterPNG("bad", []byte("this is not a png")); err != nil {
		t.Fatalf("RegisterPNG: %v", err)
	}
	// Must not panic, and leaves the icon unresolved by its fallback.
	if got := s.Get("bad", 24); got != nil {
		t.Errorf("Get(bad) = %v, want nil for undecodable PNG", got)
	}
	if s.imgs["bad"] != nil {
		t.Error("undecodable PNG must not store a decoded mask")
	}
}

func TestRegisterPNGConcurrentGet(t *testing.T) {
	s := NewSet("test")
	if err := s.RegisterPNG("conc", encodeTestPNG(t, testMask())); err != nil {
		t.Fatalf("RegisterPNG: %v", err)
	}
	const n = 8
	results := make([]image.Image, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = s.Get("conc", 24)
		}(i)
	}
	wg.Wait()
	if results[0] == nil {
		t.Fatal("concurrent Get returned nil")
	}
	for i := 1; i < n; i++ {
		if results[i] != results[0] {
			t.Fatalf("concurrent Get(%d) returned a different image instance", i)
		}
	}
}

// TestSVGWithoutLeafResolvesNil pins the degraded path: an SVG-only name
// with no fallback image resolves nil unless the svg leaf is linked (the
// leaf's own tests cover the linked path). The test binary for this package
// does not import the leaf, so the hook is nil here.
func TestSVGWithoutLeafResolvesNil(t *testing.T) {
	if rasterizeHook != nil {
		t.Skip("svg leaf linked in this binary; degraded path covered without it")
	}
	s := NewSet("test")
	_ = s.Register("square", []byte(minimalSVG))
	if s.Get("square", 24) != nil {
		t.Error("SVG-only Get without leaf should be nil (fallback missing)")
	}
}
