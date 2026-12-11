package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"
)

// TestDrawIdempotency_AllWidgets verifies that consecutive Draw calls do not
// mutate observable widget state (bounds, children shape, or catalog field
// values). Hidden mutable state in Draw — cached values recomputed mid-paint,
// fields written as a side-effect of painting — would cause layout to diverge
// between frames or produce subtly inconsistent visual output.
//
// Pixel-level non-determinism (animation, RNG-seeded decoration) is not tested
// here: ebiten's ReadPixels panics when called outside an active game loop
// (see testutil/pngassert.go for details). This test covers the more
// dangerous class: Draw methods that mutate widget state they must not touch.
//
// **invariant:** Draw(img) is a pure rendering call — it reads widget state
// and issues draw commands, but must not modify any field visible through
// Bounds(), Children(), or catalog.FieldSpec.Get.
func TestDrawIdempotency_AllWidgets(t *testing.T) {
	const W, H = 400, 300
	img := ebiten.NewImage(W, H)

	for _, entry := range catalog.All() {
		entry := entry
		t.Run(entry.Name, func(t *testing.T) {
			w := entry.New("draw-idem-" + entry.Name)
			w.Layout(render.Rect{W: W, H: H})

			// Capture state before any Draw.
			before := drawStateSnapshot(w, entry)

			// First Draw — tolerate ebiten command-queue panics (fired by AA
			// primitives that call image.At/Set outside a game loop).
			drawSafe(t, w, img)
			mid := drawStateSnapshot(w, entry)

			// Second Draw — must produce the same state as after the first.
			drawSafe(t, w, img)
			after := drawStateSnapshot(w, entry)

			if before != mid {
				t.Errorf("first Draw mutated widget state:\n  before: %s\n  after:  %s", before, mid)
			}
			if mid != after {
				t.Errorf("second Draw mutated widget state:\n  before: %s\n  after:  %s", mid, after)
			}
		})
	}
}

// drawSafe calls w.Draw(gpu.NewEbitenSurface(img)) and recovers from the ebiten panics that fire
// when AA / gradient primitives touch pixels outside a running game loop —
// the command queue (queued draw commands) and image.At → ReadPixels (per-pixel
// gradient corners). Any other panic is re-thrown so real bugs surface.
func drawSafe(t *testing.T, w core.Widget, img *ebiten.Image) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.Contains(s, "command queue") ||
				strings.Contains(s, "delayed commands") ||
				strings.Contains(s, "ReadPixels") {
				// Expected outside a game loop; draw commands were issued
				// before the panic, so the state snapshot remains valid.
				return
			}
			panic(r)
		}
	}()
	w.Draw(gpu.NewEbitenSurface(img))
}

// drawStateSnapshot captures all observable widget state that Draw must not
// mutate: bounds, children structure (IDs + bounds), and every catalog field
// value accessible via FieldSpec.Get.
func drawStateSnapshot(w core.Widget, entry catalog.Widget) string {
	var sb strings.Builder

	b := w.Bounds()
	fmt.Fprintf(&sb, "bounds=%v", b)

	for _, ch := range w.Children() {
		if ch == nil {
			continue
		}
		cb := ch.Bounds()
		fmt.Fprintf(&sb, " child:%s=%v", ch.ID(), cb)
	}

	for _, f := range entry.AllFields() {
		if f.Get == nil || f.Type == catalog.FieldFunc {
			continue
		}
		fmt.Fprintf(&sb, " %s=%v", f.Name, f.Get(w))
	}

	return sb.String()
}
