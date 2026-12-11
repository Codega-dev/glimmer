package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// An editor caches its own painting, so a settled document is served from that
// cache on almost every frame. Where the embeds painted was recorded INSIDE the
// cached painter but reset OUTSIDE it, so the first cached frame cleared the
// bounds and never refilled them — and Children(), which reads them, stopped
// exposing the embed widgets from then on.
//
// A fence embed's widget IS its content (its Paint is a no-op), so this did not
// degrade anything: it made the embed vanish entirely, and made it unclickable
// with it. It took a running app to see, because every test drew one frame, or
// forced a repaint between frames.
func TestEmbedWidget_SurvivesAFrameServedFromTheCache(t *testing.T) {
	rect := render.Rect{X: 0, Y: 0, W: 400, H: 300}
	f := newEmbedFixture(t, rect, 0, render.Size{W: 200, H: 100})

	// Frame 1 repaints (nothing has been painted yet).
	first := f.drawCached(600, 400)
	if inkCount(first) == 0 {
		t.Fatal("the embed never painted at all — the fixture, not the cache, is wrong")
	}
	if f.embedWidget() == nil {
		t.Fatal("the editor exposed no embed widget on the frame it painted")
	}

	// Frames 2..n change nothing, so they come off the cached layer. The embed
	// must still be there — both painted and reachable through Children(), which
	// is what makes it hit-testable.
	for frame := 2; frame <= 4; frame++ {
		img := f.drawCached(600, 400)
		if f.embedWidget() == nil {
			t.Fatalf("frame %d (served from the cache): the editor exposes no embed widget, so it is neither drawn nor clickable", frame)
		}
		if n := inkCount(img); n == 0 {
			t.Fatalf("frame %d (served from the cache): the embed painted nothing", frame)
		}
	}
}

// drawCached draws WITHOUT forcing a repaint, so frames after the first are
// served from the editor's cached layer — the steady state of a settled app.
func (f *embedFixture) drawCached(surfW, surfH int) *image.RGBA {
	surf := canvas.NewCPUSurface(surfW, surfH)
	surf.FillRect(image.Rect(0, 0, surfW, surfH), color.RGBA{R: 8, G: 8, B: 8, A: 255})
	f.e.Draw(surf)
	return surf.Image()
}
