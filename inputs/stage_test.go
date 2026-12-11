package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// stageWithContent builds a Stage whose raster is exactly the stage rectangle:
// MarginMult 0 removes the breathing room so the expected numbers in these
// tests are the stage size itself rather than the size plus a themed margin.
func stageWithContent(t *testing.T, w, h int) (*inputs.Stage, *testutil.FakeLeaf) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	content := testutil.NewFakeLeaf("staged", w, h)
	s := inputs.NewStage("stage")
	s.MarginMult = 0
	s.SetMinSize(0, 0)
	s.SetContent(content)
	s.SetStageSize(w, h)
	return s, content
}

// The whole point of a Stage: the content's layout must not depend on the
// bounds the Stage itself is given, because a size-dependent defect vanishes
// the moment the content is laid out at some other size.
func TestStage_ContentLaidOutAtStageSizeNotStageBounds(t *testing.T) {
	s, content := stageWithContent(t, 1000, 700)
	for _, b := range []render.Rect{
		{X: 0, Y: 0, W: 400, H: 300},
		{X: 17, Y: 9, W: 900, H: 640},
	} {
		s.Layout(b)
		if got := content.Bounds(); got.W != 1000 || got.H != 700 {
			t.Errorf("stage bounds %v: content laid out %dx%d, want the stage size 1000x700",
				b, got.W, got.H)
		}
	}
}

// A mark outside the stage rectangle has to enlarge the raster, or the very
// content the picture exists to show is cropped away.
func TestStage_RasterGrowsToHoldMarksOutsideTheViewport(t *testing.T) {
	s, _ := stageWithContent(t, 1000, 700)
	if got := s.Measure(render.Constraints{MaxW: 1000, MaxH: 4000}); got.H != 700 {
		t.Fatalf("unmarked stage measured %dx%d, want 1000x700", got.W, got.H)
	}
	s.AddMark(inputs.Mark{Rect: render.Rect{X: 0, Y: 742, W: 1000, H: 24}, Kind: inputs.MarkTarget})
	got := s.Measure(render.Constraints{MaxW: 1000, MaxH: 4000})
	if got.H != 766 {
		t.Errorf("measured height %d after a mark reaching y=766, want 766 — the overflow is cropped", got.H)
	}
	if got.W != 1000 {
		t.Errorf("measured width %d, want 1000 — a vertical overflow must not widen the raster", got.W)
	}
}

// A mark at a negative coordinate shifts the content instead of being clipped
// off the left/top edge.
func TestStage_NegativeMarkShiftsContentIntoView(t *testing.T) {
	s, content := stageWithContent(t, 200, 100)
	s.AddMark(inputs.Mark{Rect: render.Rect{X: -40, Y: -10, W: 30, H: 5}, Kind: inputs.MarkTarget})
	s.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 110})
	if b := content.Bounds(); b.X != 40 || b.Y != 10 {
		t.Errorf("content at (%d,%d), want (40,10) so a mark reaching (-40,-10) is on the raster", b.X, b.Y)
	}
}

// A Stage reports its ACTUAL size even inside a narrow parent. Shrinking to fit
// is what made the evidence illegible; the caller scrolls instead, and an
// engine-less scrolling Container measures its child unconstrained, so the
// natural size has to survive a constraint to reach it.
func TestStage_MeasuresActualSizeEvenInANarrowParent(t *testing.T) {
	s, _ := stageWithContent(t, 1000, 700)
	got := s.Measure(render.Constraints{MaxW: 450, MaxH: 400})
	if got.W != 1000 || got.H != 700 {
		t.Errorf("measured %dx%d in a 450x400 parent, want the actual 1000x700", got.W, got.H)
	}
}

// Nothing may paint outside the Stage's own bounds, however much bigger its
// content is — the invariant that keeps an oversized picture from spilling over
// the document that hosts it.
func TestStage_PaintsNothingOutsideItsBounds(t *testing.T) {
	s, _ := stageWithContent(t, 1000, 700)
	s.Layout(render.Rect{X: 10, Y: 10, W: 120, H: 90})

	const w, h = 300, 260
	surf := canvas.NewCPUSurface(w, h)
	bg := theme.Active().Tokens.Surface
	surf.FillRect(image.Rect(0, 0, w, h), bg)
	s.Draw(surf)

	img := surf.Image()
	base := img.RGBAAt(0, 0)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			inside := x >= 10 && x < 130 && y >= 10 && y < 100
			if !inside && img.RGBAAt(x, y) != base {
				t.Fatalf("painted at (%d,%d), outside bounds (10,10 120x90)", x, y)
			}
		}
	}
}

// The raster is cached across frames, so the theme has to be part of its key:
// otherwise a theme switch leaves the staged content in the old palette while
// the app around it repaints, and the "live" picture is a stale image. That is
// worst for a contrast finding, which is a claim about the palette itself.
func TestStage_RerastersWhenTheThemeChanges(t *testing.T) {
	s, _ := stageWithContent(t, 60, 40)
	s.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 80})

	shot := func() *image.RGBA {
		surf := canvas.NewCPUSurface(100, 80)
		surf.FillRect(image.Rect(0, 0, 100, 80), theme.Active().Tokens.Surface)
		s.Draw(surf)
		out := image.NewRGBA(image.Rect(0, 0, 100, 80))
		copy(out.Pix, surf.Image().Pix)
		return out
	}
	light := shot()
	theme.SetTheme(themes.Dark())
	dark := shot()

	same := true
	for i := range light.Pix {
		if light.Pix[i] != dark.Pix[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("the staged raster is identical after a theme change — it was served from a stale cache")
	}
}

// A scrolling parent needs somewhere to scroll TO: the top-left corner of a
// 1000px page is not where the defect is.
func TestStage_FocusPointCentresTheTargetMark(t *testing.T) {
	s, _ := stageWithContent(t, 200, 100)
	if _, ok := s.FocusPoint(); ok {
		t.Error("an unmarked stage claims a focus point")
	}
	s.AddMark(inputs.Mark{Rect: render.Rect{X: 0, Y: 0, W: 200, H: 100}, Kind: inputs.MarkViewport})
	s.AddMark(inputs.Mark{Rect: render.Rect{X: 40, Y: 60, W: 20, H: 10}, Kind: inputs.MarkTarget})
	p, ok := s.FocusPoint()
	if !ok {
		t.Fatal("no focus point with a target mark")
	}
	if p.X != 50 || p.Y != 65 {
		t.Errorf("focus at (%d,%d), want the target's centre (50,65)", p.X, p.Y)
	}
}

// A stage draws its content even when the content is far bigger than the bounds
// — the failure this guards is drawing nothing at all.
func TestStage_DrawsInkWhenContentIsLargerThanBounds(t *testing.T) {
	s, _ := stageWithContent(t, 1000, 700)
	s.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 220})
	surf := canvas.NewCPUSurface(300, 220)
	surf.FillRect(image.Rect(0, 0, 300, 220), theme.Active().Tokens.Surface)
	s.Draw(surf)

	// The surface starts as Surface; anything the stage composites arrives on
	// its own SurfaceDim ground, so a pixel inside the bounds that still
	// reads as the original fill means nothing was drawn at all.
	img := surf.Image()
	untouched := theme.Active().Tokens.Surface
	for y := 0; y < 220; y++ {
		for x := 0; x < 300; x++ {
			if img.RGBAAt(x, y) != untouched {
				return
			}
		}
	}
	t.Fatal("every pixel inside the bounds is still the background — nothing was composited")
}

// A mark near an edge — which an escaping widget always is — must not push its
// own name off the side. A truncated id names nothing.
func TestStage_LabelStaysOnThePicture(t *testing.T) {
	s, _ := stageWithContent(t, 300, 120)
	s.AddMark(inputs.Mark{
		Rect:  render.Rect{X: 250, Y: 40, W: 60, H: 20},
		Label: "a-very-long-widget-identifier-indeed",
		Kind:  inputs.MarkTarget,
	})
	s.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})

	surf := canvas.NewCPUSurface(320, 140)
	surf.FillRect(image.Rect(0, 0, 320, 140), theme.Active().Tokens.Surface)
	s.Draw(surf)

	// The chip is drawn in the mark's colour; find its horizontal extent and
	// require it to fall inside the stage.
	img := surf.Image()
	minX, maxX := 1<<30, -1
	for y := 0; y < 120; y++ {
		for x := 0; x < 320; x++ {
			if c := img.RGBAAt(x, y); c.R > 120 && c.G < 90 && c.B < 90 {
				minX, maxX = min(minX, x), max(maxX, x)
			}
		}
	}
	if maxX < 0 {
		t.Fatal("no mark was painted")
	}
	if minX < 0 || maxX >= 300 {
		t.Errorf("mark chrome spans x=%d..%d, outside the stage's 0..299", minX, maxX)
	}
}

// The caption is translucent so the content it covers still reads. Opaque, it
// is a hole in the picture exactly where the picture matters.
func TestStage_LabelIsTranslucent(t *testing.T) {
	s, _ := stageWithContent(t, 200, 100)
	s.AddMark(inputs.Mark{Rect: render.Rect{X: 20, Y: 40, W: 60, H: 20}, Label: "lbl", Kind: inputs.MarkTarget})
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	surf := canvas.NewCPUSurface(200, 100)
	surf.FillRect(image.Rect(0, 0, 200, 100), theme.Active().Tokens.Surface)
	s.Draw(surf)

	solid := theme.Active().Tokens.Error
	img := surf.Image()
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			if c := img.RGBAAt(x, y); c == solid {
				// The outline is drawn opaque; the chip must not be. Restrict
				// the check to the chip's own band, above the mark.
				if y < 40-render.UICapHeightSmall()-8 || y >= 40 {
					continue
				}
				t.Fatalf("caption pixel at (%d,%d) is fully opaque", x, y)
			}
		}
	}
}

// Two captions in one corner leave neither readable, so the viewport's goes
// below its bottom edge — out in the washed band, which is empty by definition.
//
// Asserted with the viewport mark ALONE, and by where its chrome lands rather
// than by colour: the viewport outline is drawn in the same token as its
// caption, so a colour probe finds the outline and proves nothing.
func TestStage_ViewportLabelSitsBelowTheViewportNotOnIt(t *testing.T) {
	s, _ := stageWithContent(t, 200, 100)
	s.AddMark(inputs.Mark{Rect: render.Rect{X: 0, Y: 0, W: 200, H: 100}, Label: "200x100", Kind: inputs.MarkViewport})
	s.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 160})

	surf := canvas.NewCPUSurface(240, 160)
	bg := theme.Active().Tokens.Surface
	surf.FillRect(image.Rect(0, 0, 240, 160), bg)
	s.Draw(surf)
	img := surf.Image()

	// The stage fills its own raster with SurfaceDim, so "unpainted" means
	// either the surface behind it or that ground — anything else is chrome.
	ground := theme.Active().Tokens.SurfaceDim
	painted := func(x0, y0, x1, y1 int) bool {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if c := img.RGBAAt(x, y); c != bg && c != ground {
					return true
				}
			}
		}
		return false
	}
	// The caption is the only thing that can paint below the viewport's edge.
	if !painted(0, 101, 240, 160) {
		t.Error("nothing painted below the viewport edge — the caption is not in the band")
	}
	// ...and nothing may paint in the top-right corner, where a target caption
	// goes. The first rows are the viewport outline and its anti-aliased edge,
	// so the check starts clear of them; a caption placed there would still be
	// ~20px tall and reach well into this band.
	if painted(120, 6, 190, 26) {
		t.Error("the viewport caption is in the top-right corner, where a target caption belongs")
	}
}

// The content must stay out of the widget tree: it lives in a scaled coordinate
// space, so an enclosing layout arranging it or a hit test routing a click to it
// would both be wrong.
func TestStage_ContentIsNotAChild(t *testing.T) {
	s, _ := stageWithContent(t, 100, 100)
	if n := len(s.Children()); n != 0 {
		t.Errorf("stage exposes %d children, want 0 — staged content is not part of the tree", n)
	}
}
