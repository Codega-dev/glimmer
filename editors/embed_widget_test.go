package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// An embed's widget lives in DOCUMENT space, which scrolls, while it is drawn
// and hit-tested in SCREEN space. Everything in this file is about that seam:
// where the widget ends up, how big it is, whether it stays inside the editor
// once the document moves under it, and whether what is painted agrees with
// what is clickable.
//
// The bug that motivated the file: Editor.Draw painted embed widgets straight
// onto the surface with no clip, so scrolling an embed half out of view left it
// painting over whatever sat beside the editor.

// --- a widget that actually paints, so containment is observable ------------

// inkWidget fills its whole bounds. A widget that paints nothing cannot show
// whether it painted somewhere it should not have.
type inkWidget struct {
	*core.BaseWidget
	col color.RGBA
}

func newInkWidget(id string, col color.RGBA) *inkWidget {
	w := &inkWidget{BaseWidget: core.NewBaseWidget(id), col: col}
	w.SetSelf(w)
	return w
}

func (w *inkWidget) Draw(s canvas.Surface) {
	b := w.Bounds()
	s.FillRect(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H), w.col)
}

var inkColor = color.RGBA{R: 255, G: 0, B: 255, A: 255}

// inkFence is an interactive FenceEmbed whose widget paints, at a size the test
// chooses.
type inkFence struct {
	body string
	w    *inkWidget
	size render.Size
}

func (f *inkFence) Kind() string                       { return "ink" }
func (f *inkFence) Body() string                       { return f.body }
func (f *inkFence) Measure() render.Size               { return f.size }
func (f *inkFence) Paint(canvas.Surface, render.Point) {}
func (f *inkFence) Widget() core.Widget                { return f.w }

func inkBuilder(size render.Size) FenceEmbedBuilder {
	return func(_, body string, _ FenceEmbedHost) FenceEmbed {
		return &inkFence{body: body, w: newInkWidget("ink-"+nextNodeID(), inkColor), size: size}
	}
}

// --- harness ----------------------------------------------------------------

type embedFixture struct {
	e     *Editor
	embed *EmbedNode
	rect  render.Rect
}

// newEmbedFixture builds an editor whose document is `lead` paragraphs of text
// followed by one ink fence, laid out at rect. The lead paragraphs are what
// push the embed down far enough to scroll it.
func newEmbedFixture(t *testing.T, rect render.Rect, lead int, size render.Size) *embedFixture {
	t.Helper()
	RegisterFenceEmbed("ink", inkBuilder(size))
	t.Cleanup(func() { RegisterFenceEmbed("ink", nil) })

	e := NewEditor("e", MarkdownFlavor{})
	e.SetEditable(false) // present mode exposes every interactive embed
	doc := NewDocNode()
	for i := 0; i < lead; i++ {
		p := NewParagraphNode()
		p.AppendChild(NewTextRunNode("filler line to take up vertical room"))
		doc.AppendChild(p)
	}
	p := NewParagraphNode()
	embed := newFenceEmbed("ink", "body", fenceEmbedBuilderFor("ink"))
	p.AppendChild(embed)
	doc.AppendChild(p)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(rect)
	return &embedFixture{e: e, embed: embed, rect: rect}
}

// draw renders onto a surface larger than the editor and returns the image, so
// a test can look at the region OUTSIDE the editor — which is where a
// containment bug shows up.
// The repaint is what makes a scroll visible: the editor caches its own
// painting, so moving offsetY without dirtying it would redraw the layer the
// document had BEFORE the scroll, and a containment test would pass by
// examining a stale picture. (It is not needed to keep the embed exposed —
// see TestEmbedWidget_SurvivesAFrameServedFromTheCache.)
func (f *embedFixture) draw(surfW, surfH int) *image.RGBA {
	f.e.RepaintSelf()
	surf := canvas.NewCPUSurface(surfW, surfH)
	surf.FillRect(image.Rect(0, 0, surfW, surfH), color.RGBA{R: 8, G: 8, B: 8, A: 255})
	f.e.Draw(surf)
	return surf.Image()
}

// scroll moves the document and redraws, which is the only way embedBounds
// catches up with the new offset.
func (f *embedFixture) scroll(off, surfW, surfH int) *image.RGBA {
	f.e.offsetY = off
	return f.draw(surfW, surfH)
}

// embedWidget is the live widget the editor exposes for the fence, or nil when
// the editor is not exposing one this frame.
func (f *embedFixture) embedWidget() core.Widget {
	for _, c := range f.e.Children() {
		if _, ok := c.(*inkWidget); ok {
			return c
		}
	}
	return nil
}

// inkOutside reports the first painted pixel found outside r.
func inkOutside(img *image.RGBA, r render.Rect) (image.Point, bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			inside := x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
			if !inside && img.RGBAAt(x, y) == inkColor {
				return image.Pt(x, y), true
			}
		}
	}
	return image.Point{}, false
}

func inkCount(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == inkColor {
				n++
			}
		}
	}
	return n
}

// --- containment ------------------------------------------------------------

// The regression this file exists for. An embed scrolled half out of view keeps
// painting at its document position; without a clip that lands outside the
// editor, on top of whatever the app draws next to it.
func TestEmbedWidget_ScrolledPartlyOutOfViewStaysInsideTheEditor(t *testing.T) {
	rect := render.Rect{X: 40, Y: 30, W: 400, H: 200}
	f := newEmbedFixture(t, rect, 6, render.Size{W: 300, H: 160})
	f.draw(600, 400) // populate embedBounds

	for _, off := range []int{0, 40, 90, 140, 190} {
		img := f.scroll(off, 600, 400)
		if p, bad := inkOutside(img, rect); bad {
			t.Fatalf("offsetY=%d: embed painted at (%d,%d), outside the editor %v", off, p.X, p.Y, rect)
		}
	}
}

// The same containment must hold horizontally: an embed wider than the editor
// is a layout accident, not a licence to paint over the neighbouring pane.
func TestEmbedWidget_WiderThanTheEditorStaysInsideIt(t *testing.T) {
	rect := render.Rect{X: 40, Y: 30, W: 240, H: 300}
	f := newEmbedFixture(t, rect, 0, render.Size{W: 900, H: 80})
	img := f.draw(700, 400)
	if p, bad := inkOutside(img, rect); bad {
		t.Fatalf("a 900px embed in a 240px editor painted at (%d,%d), outside %v", p.X, p.Y, rect)
	}
}

// An embed taller than the whole editor must still be clipped rather than
// running off the bottom.
func TestEmbedWidget_TallerThanTheEditorStaysInsideIt(t *testing.T) {
	rect := render.Rect{X: 20, Y: 20, W: 400, H: 120}
	f := newEmbedFixture(t, rect, 0, render.Size{W: 300, H: 600})
	img := f.draw(600, 500)
	if p, bad := inkOutside(img, rect); bad {
		t.Fatalf("a 600px embed in a 120px editor painted at (%d,%d), outside %v", p.X, p.Y, rect)
	}
}

// An editor at a non-zero origin must place its embeds in ABSOLUTE coordinates.
// The failure mode is a widget drawn at the surface origin instead of at the
// editor — visible only when the editor is not at (0,0), which is why it
// survives a test suite that always lays out at the origin.
func TestEmbedWidget_PlacedAbsolutelyWhenTheEditorIsOffOrigin(t *testing.T) {
	rect := render.Rect{X: 120, Y: 60, W: 300, H: 200}
	f := newEmbedFixture(t, rect, 0, render.Size{W: 200, H: 60})
	f.draw(600, 400)

	w := f.embedWidget()
	if w == nil {
		t.Fatal("the editor exposed no embed widget")
	}
	b := w.Bounds()
	if b.X < rect.X || b.Y < rect.Y {
		t.Errorf("embed widget at (%d,%d) is above/left of the editor at (%d,%d) — placed in local, not absolute, space",
			b.X, b.Y, rect.X, rect.Y)
	}
}

// --- scrolling --------------------------------------------------------------

// The widget has to follow the document as it scrolls, or what is painted and
// what is clickable drift apart.
func TestEmbedWidget_BoundsFollowTheScrollOffset(t *testing.T) {
	f := newEmbedFixture(t, render.Rect{X: 0, Y: 0, W: 400, H: 300}, 4, render.Size{W: 200, H: 60})
	f.draw(500, 400)
	w := f.embedWidget()
	if w == nil {
		t.Fatal("no embed widget before scrolling")
	}
	before := w.Bounds().Y

	f.scroll(40, 500, 400)
	if w = f.embedWidget(); w == nil {
		t.Fatal("no embed widget after scrolling")
	}
	after := w.Bounds().Y
	if after >= before {
		t.Errorf("embed widget y went %d → %d after scrolling down 40px; it must move up", before, after)
	}
	if d := before - after; d != 40 {
		t.Errorf("embed widget moved %dpx for a 40px scroll — painting and hit-testing will disagree", d)
	}
}

// An embed scrolled entirely out of view must not be exposed as a child: the
// dispatcher would otherwise hit-test a widget nobody can see.
func TestEmbedWidget_ScrolledFullyAwayIsNeitherPaintedNorHittable(t *testing.T) {
	f := newEmbedFixture(t, render.Rect{X: 0, Y: 0, W: 400, H: 120}, 8, render.Size{W: 200, H: 60})
	f.draw(500, 400)

	img := f.scroll(4000, 500, 400) // far past the end of the document
	if n := inkCount(img); n != 0 {
		t.Errorf("%d painted pixels from an embed scrolled fully out of view", n)
	}
	if w := f.embedWidget(); w != nil {
		t.Errorf("an off-screen embed is still exposed as a child at %v — the dispatcher can hit it", w.Bounds())
	}
}

// Scrolling back must restore the embed; a one-way disappearance would be worse
// than never culling it.
func TestEmbedWidget_ReturnsAfterScrollingBack(t *testing.T) {
	// No lead paragraphs, so the embed is on screen at offset 0 and "scrolling
	// back" really does return to a position where it should be visible.
	f := newEmbedFixture(t, render.Rect{X: 0, Y: 0, W: 400, H: 160}, 0, render.Size{W: 200, H: 60})
	if inkCount(f.draw(500, 400)) == 0 {
		t.Fatal("the embed was not visible before scrolling — the fixture proves nothing")
	}
	f.scroll(4000, 500, 400)
	img := f.scroll(0, 500, 400)

	if inkCount(img) == 0 {
		t.Error("the embed did not come back after scrolling away and back")
	}
	if f.embedWidget() == nil {
		t.Error("the embed widget was not re-exposed after scrolling back")
	}
}

// --- sizing -----------------------------------------------------------------

// A fence embed spans the editor's content width rather than opening at its
// natural width — the fill behaviour fenceEmbedRenderer.Measure implements.
func TestEmbedWidget_FillsTheContentWidthNotItsNaturalWidth(t *testing.T) {
	rect := render.Rect{X: 0, Y: 0, W: 420, H: 300}
	f := newEmbedFixture(t, rect, 0, render.Size{W: 80, H: 60})
	f.draw(600, 400)

	w := f.embedWidget()
	if w == nil {
		t.Fatal("no embed widget")
	}
	if got := w.Bounds().W; got <= 80 {
		t.Errorf("embed widget width %d — it kept its natural 80px instead of filling the content width", got)
	}
	if got := w.Bounds().W; got > rect.W {
		t.Errorf("embed widget width %d exceeds the editor's %d", got, rect.W)
	}
}

// Re-laying the editor narrower must re-place the embed, not leave it at the
// old width. A stale width is how an embed ends up overhanging its editor.
func TestEmbedWidget_TracksTheEditorBeingResized(t *testing.T) {
	f := newEmbedFixture(t, render.Rect{X: 0, Y: 0, W: 500, H: 300}, 0, render.Size{W: 100, H: 60})
	f.draw(700, 400)
	wide := f.embedWidget().Bounds().W

	narrow := render.Rect{X: 0, Y: 0, W: 260, H: 300}
	f.e.Layout(narrow)
	f.rect = narrow
	img := f.draw(700, 400)

	w := f.embedWidget()
	if w == nil {
		t.Fatal("no embed widget after the resize")
	}
	if w.Bounds().W >= wide {
		t.Errorf("embed widget stayed %dpx wide after the editor shrank to %d", w.Bounds().W, narrow.W)
	}
	if p, bad := inkOutside(img, narrow); bad {
		t.Errorf("after the resize the embed painted at (%d,%d), outside %v", p.X, p.Y, narrow)
	}
}

// A zero-size editor must not panic or paint. It happens for real: a pane gets
// laid out before it has been given any room.
func TestEmbedWidget_ZeroSizedEditorDrawsNothing(t *testing.T) {
	f := newEmbedFixture(t, render.Rect{X: 10, Y: 10, W: 0, H: 0}, 0, render.Size{W: 100, H: 60})
	img := f.draw(400, 300)
	if n := inkCount(img); n != 0 {
		t.Errorf("%d painted pixels from an embed in a zero-sized editor", n)
	}
}

// --- painted vs clickable ---------------------------------------------------

// Whatever the scroll offset, the rectangle the widget is hit-tested at must be
// the rectangle it was painted at. This is the invariant that keeps a click
// landing on the thing under the cursor.
func TestEmbedWidget_HitRectMatchesThePaintedRect(t *testing.T) {
	rect := render.Rect{X: 30, Y: 20, W: 400, H: 240}
	f := newEmbedFixture(t, rect, 5, render.Size{W: 200, H: 60})

	for _, off := range []int{0, 25, 60} {
		img := f.scroll(off, 600, 400)
		w := f.embedWidget()
		if w == nil {
			continue // culled at this offset; other tests cover that
		}
		b := w.Bounds()
		// Every painted pixel must fall inside the widget's own bounds.
		if p, bad := inkOutside(img, b); bad {
			t.Errorf("offsetY=%d: painted at (%d,%d) but the hit rect is %v", off, p.X, p.Y, b)
		}
	}
}

// Two embeds in one document must get distinct, correct bounds — a shared or
// last-one-wins rect would make the first embed unclickable.
func TestEmbedWidget_TwoEmbedsGetDistinctBounds(t *testing.T) {
	RegisterFenceEmbed("ink", inkBuilder(render.Size{W: 200, H: 40}))
	t.Cleanup(func() { RegisterFenceEmbed("ink", nil) })

	e := NewEditor("e", MarkdownFlavor{})
	e.SetEditable(false)
	doc := NewDocNode()
	for i := 0; i < 2; i++ {
		p := NewParagraphNode()
		p.AppendChild(newFenceEmbed("ink", "body", fenceEmbedBuilderFor("ink")))
		doc.AppendChild(p)
	}
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	surf := canvas.NewCPUSurface(500, 400)
	e.Draw(surf)

	var ys []int
	for _, c := range e.Children() {
		if _, ok := c.(*inkWidget); ok {
			ys = append(ys, c.Bounds().Y)
		}
	}
	if len(ys) != 2 {
		t.Fatalf("exposed %d embed widgets, want 2", len(ys))
	}
	if ys[0] == ys[1] {
		t.Errorf("both embeds are at y=%d — they share a rect, so one of them is unclickable", ys[0])
	}
}
