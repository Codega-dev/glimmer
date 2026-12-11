package inputs_test

import (
	"image"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const ovW, ovH = 400, 300

func overlayTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// newOverlay builds a laid-out overlay hosting a fake leaf of the given
// natural size.
func newOverlay(t *testing.T, cw, ch int) (*inputs.DrawOverlay, *testutil.FakeLeaf) {
	t.Helper()
	overlayTheme(t)
	d := inputs.NewDrawOverlay("ov")
	leaf := testutil.NewFakeLeaf("content", cw, ch)
	d.SetContent(leaf)
	d.Layout(render.Rect{X: 0, Y: 0, W: ovW, H: ovH})
	return d, leaf
}

func gestureEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

func runSteps(t *testing.T, root core.Widget, steps ...testutil.Step) {
	t.Helper()
	d, si := gestureEnv(t)
	for _, p := range testutil.RunGesture(t, root, ovW, ovH, testutil.Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
}

func mv(x, y int) testutil.Step    { return testutil.Step{Kind: testutil.GestureMove, X: x, Y: y} }
func press(x, y int) testutil.Step { return testutil.Step{Kind: testutil.GesturePress, X: x, Y: y} }
func release(x, y int) testutil.Step {
	return testutil.Step{Kind: testutil.GestureRelease, X: x, Y: y}
}

func drag(x0, y0, x1, y1 int) []testutil.Step {
	return []testutil.Step{mv(x0, y0), press(x0, y0), mv((x0+x1)/2, (y0+y1)/2), mv(x1, y1), release(x1, y1)}
}

func click(x, y int) []testutil.Step { return []testutil.Step{mv(x, y), press(x, y), release(x, y)} }

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestDrawOverlay_ContentRectFitContain(t *testing.T) {
	// A 2:1 content in a 4:3 overlay sits at the top, spare height below; a square
	// content is pillarboxed left and right.
	d, _ := newOverlay(t, 200, 100)
	if got, want := d.ContentRect(), (render.Rect{X: 0, Y: 0, W: 400, H: 200}); got != want {
		t.Errorf("2:1 ContentRect = %+v, want %+v", got, want)
	}
	d2, _ := newOverlay(t, 100, 100)
	if got, want := d2.ContentRect(), (render.Rect{X: 50, Y: 0, W: 300, H: 300}); got != want {
		t.Errorf("1:1 ContentRect = %+v, want %+v", got, want)
	}
	if got := d2.Content().Bounds(); got != d2.ContentRect() {
		t.Errorf("content bounds %+v != ContentRect %+v", got, d2.ContentRect())
	}
}

func TestDrawOverlay_CommitNormalisesAtTwoAspectRatios(t *testing.T) {
	cases := []struct {
		name   string
		cw, ch int
		rect   render.Rect
	}{
		{"wide", 200, 100, render.Rect{X: 0, Y: 0, W: 400, H: 200}},
		{"square", 100, 100, render.Rect{X: 50, Y: 0, W: 300, H: 300}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := newOverlay(t, c.cw, c.ch)
			d.SetTool(inputs.ToolBox)
			var got []inputs.Stroke
			d.SubscribeStrokeCommitted(func(s inputs.Stroke) { got = append(got, s) })
			x0, y0 := c.rect.X+c.rect.W/4, c.rect.Y+c.rect.H/4
			x1, y1 := c.rect.X+c.rect.W*3/4, c.rect.Y+c.rect.H*3/4
			runSteps(t, d, drag(x0, y0, x1, y1)...)
			if len(got) != 1 {
				t.Fatalf("committed %d strokes, want 1", len(got))
			}
			s := got[0]
			if s.Mark != 1 || s.Tool != inputs.ToolBox || len(s.Points) != 2 {
				t.Fatalf("stroke = %+v", s)
			}
			want := []inputs.Point{{X: 0.25, Y: 0.25}, {X: 0.75, Y: 0.75}}
			for i, p := range s.Points {
				if !near(p.X, want[i].X) || !near(p.Y, want[i].Y) {
					t.Errorf("point %d = %+v, want %+v", i, p, want[i])
				}
			}
			if n := len(d.Strokes()); n != 1 {
				t.Errorf("Strokes() = %d, want 1", n)
			}
		})
	}
}

func TestDrawOverlay_DragOutsideContentClampsTo01(t *testing.T) {
	d, _ := newOverlay(t, 100, 100) // content spans x 50..350
	d.SetTool(inputs.ToolArrow)
	runSteps(t, d, drag(100, 100, 395, 290)...)
	s := d.Strokes()
	if len(s) != 1 || len(s[0].Points) != 2 {
		t.Fatalf("strokes = %+v", s)
	}
	if p := s[0].Points[1]; p.X != 1 || !near(p.Y, 290.0/300) {
		t.Errorf("tip = %+v, want X clamped to 1", p)
	}
}

func TestDrawOverlay_MarkNumberingIsMaxPlusOne(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	d.SetStrokes([]inputs.Stroke{
		{Mark: 2, Tool: inputs.ToolBox, Points: []inputs.Point{{X: .1, Y: .1}, {X: .2, Y: .2}}},
		{Mark: 7, Tool: inputs.ToolBox, Points: []inputs.Point{{X: .5, Y: .5}, {X: .6, Y: .6}}},
	})
	d.SetTool(inputs.ToolPen)
	var marks []int
	d.SubscribeStrokeCommitted(func(s inputs.Stroke) { marks = append(marks, s.Mark) })
	runSteps(t, d, drag(300, 80, 360, 120)...)
	if len(marks) != 1 || marks[0] != 8 {
		t.Errorf("committed marks = %v, want [8]", marks)
	}
}

func TestDrawOverlay_PenIsSimplifiedAndBounded(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	d.SetTool(inputs.ToolPen)
	steps := []testutil.Step{mv(20, 100), press(20, 100)}
	// A long wavy path of many samples. Under -short a shorter path keeps the
	// same simplification promise with fewer gesture steps.
	n := 300
	stride := 1
	if testing.Short() {
		n = 99
		stride = 3
	}
	for i := 0; i < n; i += stride {
		x := 20 + i
		y := 150 + int(40*math.Sin(float64(i)/7))
		if x >= 395 {
			break
		}
		steps = append(steps, mv(x, y))
	}
	steps = append(steps, release(390, 150))
	runSteps(t, d, steps...)
	s := d.Strokes()
	if len(s) != 1 {
		t.Fatalf("strokes = %d, want 1", len(s))
	}
	if n := len(s[0].Points); n < 3 || n > 64 {
		t.Errorf("pen polyline has %d points, want 3..64", n)
	}
}

func TestDrawOverlay_ClickVersusDrag(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	d.SetTool(inputs.ToolBox)
	// 2px of travel is below the threshold: a click, not a stroke.
	runSteps(t, d, drag(100, 100, 102, 100)...)
	if n := len(d.Strokes()); n != 0 {
		t.Fatalf("a sub-threshold drag committed %d strokes", n)
	}
	runSteps(t, d, drag(100, 100, 160, 140)...)
	if n := len(d.Strokes()); n != 1 {
		t.Fatalf("a real drag committed %d strokes, want 1", n)
	}
}

func boxStroke(mark int, x0, y0, x1, y1 float64) inputs.Stroke {
	return inputs.Stroke{Mark: mark, Tool: inputs.ToolBox, Points: []inputs.Point{{X: x0, Y: y0}, {X: x1, Y: y1}}}
}

func TestDrawOverlay_ClickSelectsStrokeAndBadge(t *testing.T) {
	d, _ := newOverlay(t, 200, 100) // content rect 0,0,400,200
	d.SetStrokes([]inputs.Stroke{boxStroke(1, .1, .2, .4, .6), boxStroke(2, .6, .2, .9, .6)})
	var sel []int
	d.SubscribeMarkSelected(func(n int) { sel = append(sel, n) })
	// Left edge of box 2: x = .6*400 = 240, y = .4*200 = 80.
	runSteps(t, d, click(240, 80)...)
	if d.SelectedMark() != 2 {
		t.Fatalf("SelectedMark = %d after clicking box 2's edge, want 2", d.SelectedMark())
	}
	// Box 1's badge sits at its first point (40, 40).
	runSteps(t, d, click(40, 40)...)
	if d.SelectedMark() != 1 {
		t.Fatalf("SelectedMark = %d after clicking box 1's badge, want 1", d.SelectedMark())
	}
	if len(sel) != 2 || sel[0] != 2 || sel[1] != 1 {
		t.Errorf("MarkSelected events = %v, want [2 1]", sel)
	}
}

func TestDrawOverlay_ClickOnEmptyContentPassesThrough(t *testing.T) {
	d, leaf := newOverlay(t, 200, 100)
	d.SetStrokes([]inputs.Stroke{boxStroke(1, .1, .2, .4, .6)})
	downs := 0
	leaf.Base().OnMouseDown = func(*core.MouseEvent) { downs++ }
	runSteps(t, d, click(300, 150)...) // nowhere near the stroke
	if downs != 1 {
		t.Errorf("content received %d presses, want 1", downs)
	}
	if d.SelectedMark() != 0 {
		t.Errorf("empty click selected mark %d", d.SelectedMark())
	}
}

func TestDrawOverlay_EraseRemovesClickedStroke(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	d.SetStrokes([]inputs.Stroke{boxStroke(1, .1, .2, .4, .6), boxStroke(2, .6, .2, .9, .6)})
	d.SelectMark(2)
	d.SetTool(inputs.ToolErase)
	var erased []inputs.Stroke
	d.SubscribeStrokeErased(func(s inputs.Stroke) { erased = append(erased, s) })
	runSteps(t, d, click(240, 80)...)
	if len(erased) != 1 || erased[0].Mark != 2 {
		t.Fatalf("erased = %+v, want mark 2", erased)
	}
	if s := d.Strokes(); len(s) != 1 || s[0].Mark != 1 {
		t.Errorf("remaining strokes = %+v", s)
	}
	if d.SelectedMark() != 0 {
		t.Errorf("erasing the selected stroke left mark %d selected", d.SelectedMark())
	}
}

func TestDrawOverlay_ReadOnlyTakesNoInputAndPassesClicksThrough(t *testing.T) {
	d, leaf := newOverlay(t, 200, 100)
	d.SetVariant(inputs.DrawOverlayReadOnly)
	d.SetTool(inputs.ToolBox)
	d.SetStrokes([]inputs.Stroke{boxStroke(1, .1, .2, .4, .6)})
	if b := d.Base(); b.OnMouseDown != nil || b.OnMouseUp != nil || b.OnMouseMove != nil {
		t.Fatal("ReadOnly overlay installed pointer handlers")
	}
	downs := 0
	leaf.Base().OnMouseDown = func(*core.MouseEvent) { downs++ }
	runSteps(t, d, drag(250, 100, 330, 160)...) // would draw a box in Overlay
	runSteps(t, d, click(40, 40)...)            // would select via the badge
	if n := len(d.Strokes()); n != 1 {
		t.Errorf("ReadOnly drag changed strokes: %d", n)
	}
	if d.SelectedMark() != 0 {
		t.Errorf("ReadOnly click selected mark %d", d.SelectedMark())
	}
	if downs != 2 {
		t.Errorf("content received %d presses, want 2", downs)
	}
	d.SetVariant(inputs.DrawOverlayOverlay)
	if d.Base().OnMouseDown == nil {
		t.Error("switching back to Overlay did not restore the handlers")
	}
}

func TestDrawOverlay_StrokesAreCopied(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	in := []inputs.Stroke{boxStroke(1, .1, .2, .4, .6)}
	d.SetStrokes(in)
	in[0].Points[0].X = 0.9
	out := d.Strokes()
	out[0].Points[1].Y = 0.9
	if p := d.Strokes()[0]; p.Points[0].X != .1 || p.Points[1].Y != .6 {
		t.Errorf("owner mutation leaked into the overlay: %+v", p)
	}
}

func TestDrawOverlay_SelectUnknownMarkClears(t *testing.T) {
	d, _ := newOverlay(t, 200, 100)
	d.SetStrokes([]inputs.Stroke{boxStroke(3, .1, .2, .4, .6)})
	d.SelectMark(3)
	if d.SelectedMark() != 3 {
		t.Fatal("SelectMark(3) did not select")
	}
	d.SelectMark(9)
	if d.SelectedMark() != 0 {
		t.Errorf("selecting an unknown mark left %d selected", d.SelectedMark())
	}
}

// boxEdgePrimaries counts fully-opaque Primary pixels in a band around the
// right edge of the (.1,.2)-(.4,.6) box stroke's rect (px x 40..160, y
// 90..170 on the 400x300 overlay over 200x100 content). The unselected box
// strokes its crisp outline ring in solid Primary there, while the selection
// wash is translucent and never matches Primary exactly; the badge sits at
// the far top-left corner, outside the band.
func boxEdgePrimaries(img image.Image, prim [4]uint32) int {
	n := 0
	for y := 100; y <= 160; y++ {
		for x := 157; x <= 163; x++ {
			if r, g, b, a := img.At(x, y).RGBA(); r == prim[0] && g == prim[1] && b == prim[2] && a == prim[3] {
				n++
			}
		}
	}
	return n
}

// TestDrawOverlay_SelectedBoxPaintsFillWithoutRing pins the
// single-active-signal rule for stroke selection: a selected box keeps its
// translucent selection wash (fill) with no crisp outline ring, while an
// unselected box keeps its outline ring and paints no fill. DrawOverlay has
// no keyboard focus; the unselected stroke is the "focused, unselected" case
// — targeted, carrying no selection fill, so the ring stays.
func TestDrawOverlay_SelectedBoxPaintsFillWithoutRing(t *testing.T) {
	d, _ := newOverlay(t, 200, 100) // content rect 0,0,400,200
	d.SetStrokes([]inputs.Stroke{boxStroke(1, .1, .2, .4, .6)})
	tok := theme.Active().Tokens
	pr, pg, pb, pa := tok.Primary.RGBA()
	prim := [4]uint32{pr, pg, pb, pa}
	br, bg, bb, ba := tok.SurfaceDim.RGBA()
	bgPx := [4]uint32{br, bg, bb, ba}

	paint := func() image.Image {
		surf := canvas.NewCPUSurface(ovW, ovH)
		surf.FillRect(image.Rect(0, 0, ovW, ovH), tok.SurfaceDim)
		d.Draw(surf)
		return surf.Image()
	}
	mid := func(img image.Image) [4]uint32 {
		r, g, b, a := img.At(100, 80).RGBA() // box interior, clear of every edge
		return [4]uint32{r, g, b, a}
	}

	plain := paint()
	if n := boxEdgePrimaries(plain, prim); n == 0 {
		t.Fatal("unselected box painted no outline ring (control case)")
	}
	if got := mid(plain); got != bgPx {
		t.Errorf("unselected box interior = %v, want background %v (outline only, no fill)", got, bgPx)
	}

	d.SelectMark(1)
	sel := paint()
	if n := boxEdgePrimaries(sel, prim); n != 0 {
		t.Errorf("selected box painted %d outline pixels, want 0 (fill without ring)", n)
	}
	if got := mid(sel); got == bgPx {
		t.Error("selected box painted no wash — suppressing the ring must not drop the fill")
	}
}
