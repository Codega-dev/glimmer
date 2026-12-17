package graphs

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// diagramMarkers are the markers added for diagram rendering.
var diagramMarkers = map[string]EdgeMarker{
	"open-arrow": MarkerOpenArrow, "cross": MarkerCross, "circle": MarkerCircle,
	"lollipop": MarkerLollipop, "one": MarkerOne, "zero-or-one": MarkerZeroOrOne,
	"one-or-more": MarkerOneOrMore, "zero-or-more": MarkerZeroOrMore,
}

// TestMarker_InsetPerKind pins the headroom each marker asks of the router:
// none for MarkerNone, the marker's length plus 2 px for the new kinds
// (growing with stroke width), and the numbers the original five always had.
func TestMarker_InsetPerKind(t *testing.T) {
	if got := markerInset(MarkerNone, 2); got != 0 {
		t.Errorf("MarkerNone inset = %v, want 0", got)
	}
	// The original kinds must not move: existing diagrams draw as before.
	for kind, want := range map[EdgeMarker]float64{
		MarkerArrow: 11, MarkerOpenTriangle: 18, MarkerFilledTriangle: 18,
		MarkerOpenDiamond: 18, MarkerFilledDiamond: 18,
	} {
		if got := markerInset(kind, 1); got != want {
			t.Errorf("kind %d inset at width 1 = %v, want %v", kind, got, want)
		}
	}
	for name, kind := range diagramMarkers {
		prev := 0.0
		for w := 1; w <= 4; w++ {
			length, half := markerDims(kind, w)
			if length <= 0 || half <= 0 {
				t.Fatalf("%s width %d: dims (%v,%v) must be positive", name, w, length, half)
			}
			got := markerInset(kind, w)
			if got != length+2 {
				t.Errorf("%s width %d: inset %v, want length+2 = %v", name, w, got, length+2)
			}
			if got < prev {
				t.Errorf("%s: inset shrank from %v to %v as the stroke grew", name, prev, got)
			}
			prev = got
		}
	}
}

// markerInk draws kind with its tip at the surface centre, pointing along
// dir, and returns the extent of the inked pixels measured along the edge
// (negative = back from the tip) and across it.
func markerInk(t *testing.T, kind EdgeMarker, w int, dir pointF) (alongMin, alongMax, acrossMax float64, any bool) {
	t.Helper()
	const size = 120
	surf := canvas.NewCPUSurface(size, size)
	tip := pointF{X: size / 2, Y: size / 2}
	drawEdgeMarker(surf, tip, dir, kind, w, color.RGBA{A: 255})
	alongMin, alongMax = math.Inf(1), math.Inf(-1)
	img := surf.Image()
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if img.RGBAAt(x, y).A == 0 {
				continue
			}
			any = true
			dx, dy := float64(x)+0.5-tip.X, float64(y)+0.5-tip.Y
			along := dx*dir.X + dy*dir.Y
			across := math.Abs(-dx*dir.Y + dy*dir.X)
			alongMin, alongMax = math.Min(alongMin, along), math.Max(alongMax, along)
			acrossMax = math.Max(acrossMax, across)
		}
	}
	return
}

// TestMarker_DrawsInsideStroke checks every new marker paints something, stays
// within the footprint markerDims/markerInset promise (so it never strays
// into the node or off to the side), and reaches back to the polyline's end
// so no gap shows between the route and the marker. It runs along both axes.
func TestMarker_DrawsInsideStroke(t *testing.T) {
	for name, kind := range diagramMarkers {
		for _, w := range []int{1, 3} {
			for _, dir := range []pointF{{X: 1}, {Y: 1}} {
				alongMin, alongMax, acrossMax, ok := markerInk(t, kind, w, dir)
				if !ok {
					t.Errorf("%s width %d dir %v: nothing drawn", name, w, dir)
					continue
				}
				_, half := markerDims(kind, w)
				inset := markerInset(kind, w)
				slack := float64(w)/2 + 1 // round caps and anti-aliasing
				if alongMax > slack {
					t.Errorf("%s w%d %v: ink %.1fpx past the tip", name, w, dir, alongMax)
				}
				if alongMin < -inset-slack {
					t.Errorf("%s w%d %v: ink reaches %.1fpx back, inset is %.1f", name, w, dir, -alongMin, inset)
				}
				if alongMin > -inset+slack+1 {
					t.Errorf("%s w%d %v: ink stops %.1fpx back, leaving a gap before the route at %.1f", name, w, dir, -alongMin, inset)
				}
				if acrossMax > half+slack {
					t.Errorf("%s w%d %v: ink %.1fpx off the axis, half-width is %.1f", name, w, dir, acrossMax, half)
				}
			}
		}
	}
}
