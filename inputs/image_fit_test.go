package inputs

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
)

// scaleFor / offsetFor are pure geometry, so they're exercised directly without
// a GPU context. Source is 200x100 into a 100x100 box.
func TestImage_ScaleFor(t *testing.T) {
	img := NewImage("img", nil)
	const sw, sh, bw, bh = 200, 100, 100, 100
	cases := []struct {
		fit   ImageFit
		wantX float64
		wantY float64
	}{
		{FitContain, 0.5, 0.5},   // min(0.5, 1.0)
		{FitCover, 1.0, 1.0},     // max(0.5, 1.0)
		{FitFill, 0.5, 1.0},      // independent axes
		{FitNone, 1.0, 1.0},      // natural
		{FitScaleDown, 0.5, 0.5}, // source bigger than box -> contain
	}
	for _, c := range cases {
		img.Fit = c.fit
		gx, gy := img.scaleFor(sw, sh, bw, bh)
		if gx != c.wantX || gy != c.wantY {
			t.Errorf("Fit=%d: scaleFor=(%v,%v) want (%v,%v)", c.fit, gx, gy, c.wantX, c.wantY)
		}
	}
}

func TestImage_ScaleDownLeavesSmallImageAlone(t *testing.T) {
	img := NewImage("img", nil)
	img.Fit = FitScaleDown
	// Source 40x40 inside 100x100: already fits, so no upscale.
	if gx, gy := img.scaleFor(40, 40, 100, 100); gx != 1 || gy != 1 {
		t.Errorf("ScaleDown of a fitting image should not scale, got (%v,%v)", gx, gy)
	}
}

func TestImage_OffsetForAlignment(t *testing.T) {
	img := NewImage("img", nil)
	// Painted 60x40 inside a 100x100 box: 40px horizontal slack, 60px vertical.
	const dw, dh, bw, bh = 60.0, 40.0, 100.0, 100.0
	cases := []struct {
		align ImageAlign
		wantX float64
		wantY float64
	}{
		{ImageAlignCenter, 20, 30},
		{ImageAlignTopLeft, 0, 0},
		{ImageAlignTopRight, 40, 0},
		{ImageAlignBottomRight, 40, 60},
		{ImageAlignBottom, 20, 60},
	}
	for _, c := range cases {
		img.Align = c.align
		gx, gy := img.offsetFor(dw, dh, bw, bh)
		if gx != c.wantX || gy != c.wantY {
			t.Errorf("Align=%d: offsetFor=(%v,%v) want (%v,%v)", c.align, gx, gy, c.wantX, c.wantY)
		}
	}
}

// stalePath: a second SetPath must discard the first load's delivery, so a slow
// backend that returns out of order never clobbers the newer request.
func TestImage_StaleLoadIsDropped(t *testing.T) {
	img := NewImage("img", nil)
	var first, second func([]byte, error)
	img.SetLoader(func(path string, done func([]byte, error)) {
		if path == "a" {
			first = done
		} else {
			second = done
		}
	}, nil)
	img.SetPath("a")
	img.SetPath("b")
	// Resolve the stale "a" load after "b" superseded it.
	first(pngBytes(t, 2, 2), nil)
	if img.state == imgLoaded {
		t.Fatal("stale load should not transition to loaded")
	}
	if img.state != imgLoading {
		t.Fatalf("expected still loading 'b', got state %d", img.state)
	}
	// The live "b" load should still apply.
	second(pngBytes(t, 2, 2), nil)
	if img.state != imgLoaded {
		t.Fatalf("live load should transition to loaded, got state %d", img.state)
	}
}

func TestImage_LoadErrorShowsErrorState(t *testing.T) {
	img := NewImage("img", nil)
	img.SetLoader(func(path string, done func([]byte, error)) {
		done(nil, errors.New("boom"))
	}, nil)
	img.SetPath("x")
	if img.state != imgError {
		t.Fatalf("failed load should be imgError, got %d", img.state)
	}
}

func TestImage_LoaderThenPathOrderIndependent(t *testing.T) {
	img := NewImage("img", nil)
	img.SetPath("x") // no loader yet -> error placeholder
	if img.state != imgError {
		t.Fatalf("path before loader should be error, got %d", img.state)
	}
	img.SetLoader(func(path string, done func([]byte, error)) {
		done(pngBytes(t, 2, 2), nil)
	}, nil)
	if img.state != imgLoaded {
		t.Fatalf("SetLoader should retry the pending path, got %d", img.state)
	}
}

func TestImage_DefaultLoaderFallback(t *testing.T) {
	prevLoad, prevPoll := defaultLoad, defaultPoller
	defer func() { defaultLoad, defaultPoller = prevLoad, prevPoll }()

	var got string
	SetDefaultImageLoader(func(path string, done func([]byte, error)) {
		got = path
		done(pngBytes(t, 2, 2), nil)
	}, nil)

	img := NewImage("img", nil) // no per-instance loader
	img.SetPath("omni://thing")
	if got != "omni://thing" {
		t.Fatalf("default loader not used, got path %q", got)
	}
	if img.state != imgLoaded {
		t.Fatalf("expected loaded via default loader, got state %d", img.state)
	}
}

func TestImage_PerInstanceLoaderOverridesDefault(t *testing.T) {
	prevLoad, prevPoll := defaultLoad, defaultPoller
	defer func() { defaultLoad, defaultPoller = prevLoad, prevPoll }()

	SetDefaultImageLoader(func(path string, done func([]byte, error)) {
		t.Fatal("default loader should not be called when a per-instance loader is set")
	}, nil)

	img := NewImage("img", nil)
	used := false
	img.SetLoader(func(path string, done func([]byte, error)) {
		used = true
		done(pngBytes(t, 2, 2), nil)
	}, nil)
	img.SetPath("x")
	if !used {
		t.Fatal("per-instance loader should win over the default")
	}
}

func TestImage_ClearedSourceReturnsToEmpty(t *testing.T) {
	img := NewImage("img", nil)
	img.SetLoader(func(path string, done func([]byte, error)) {
		done(pngBytes(t, 2, 2), nil)
	}, nil)
	img.SetPath("x")
	if img.Source == nil {
		t.Fatal("expected a decoded source after load")
	}
	img.SetPath("") // clear
	if img.Source != nil || img.state != imgIdle {
		t.Fatalf("clearing path should drop the source and go idle, got state %d source=%v", img.state, img.Source != nil)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, m); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
