package inputs_test

import (
	"image"
	"image/color"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// The Tree paints its frame first and then fills bands inside it — the header
// strip, its bottom rule, the row zebra / selection fills. Those all span the
// full width, so any of them painting over the frame leaves the border a
// different weight for exactly that band's height: the header used to read as a
// lighter line down both sides than the rows above and below it, which looks
// like a second, mismatched border drawn around the header. The repair stroke
// at the end of Draw can only put back a half-covered hairline, so the fix is
// for the bands to keep clear of the frame — and this is the test that holds it.
//
// These live in the external test package because they need the real light
// theme: the in-package applyDefaultTheme stub has a transparent SurfaceHigh,
// which switches the header band off entirely and would make every assertion
// here vacuous.

// lightTheme installs the real light theme for the duration of a test.
func lightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// treeFrameSubject builds a table carrying everything that fills edge-to-edge:
// a top band, a header strip with its bottom rule, and a selected row.
func treeFrameSubject(id string, band bool) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: []inputs.Row{
			{Key: "Apple", Label: "Apple", Texts: []string{"", "Paid"}},
			{Key: "Banana", Label: "Banana", Texts: []string{"", "Pending"}},
			{Key: "Cherry", Label: "Cherry", Texts: []string{"", "Paid"}},
		},
		Key: func(r inputs.Row) inputs.RowKey { return r.Key },
		Row: func(r inputs.Row) inputs.Row { return r },
	})
	if band {
		tt.SubscribeAddRow(func() {}) // presence puts a band above the header
	}
	for _, n := range tt.VisibleNodes() {
		if n.Label == "Banana" {
			tt.Select(n) // a selection fill spans the full width too
		}
	}
	return tt
}

// drawTree renders tt at b onto a CPU surface and returns the pixels.
func drawTree(tt *inputs.Tree, b render.Rect) *image.RGBA {
	s := canvas.NewCPUSurface(b.Right()+8, b.Bottom()+8)
	tt.Layout(b)
	tt.Draw(s)
	return s.Image()
}

// borderColumnAt returns the x of the fully-covered border pixel within four
// pixels of edge x0, scanning in direction step. Sampling rather than assuming
// a position keeps the test honest about where the rounded rect's AA edge lands.
func borderColumnAt(img *image.RGBA, x0, step, y int, want color.RGBA) int {
	for i := 0; i < 4; i++ {
		x := x0 + i*step
		if img.RGBAAt(x, y) == want {
			return x
		}
	}
	return -1
}

// assertFrameUniform walks both straight edges of the frame and requires the
// border pixel to be the Outline token at every row — the corner arcs excluded,
// since their coverage is genuinely partial.
func assertFrameUniform(t *testing.T, tt *inputs.Tree, b render.Rect) {
	t.Helper()
	tok := theme.Active().Tokens
	img := drawTree(tt, b)

	// Clear of the corner arcs; the straight run between them is the subject.
	const arc = 24
	probeY := b.Y + arc

	left := borderColumnAt(img, b.X, +1, probeY, tok.Outline)
	right := borderColumnAt(img, b.Right()-1, -1, probeY, tok.Outline)
	if left < 0 || right < 0 {
		t.Fatalf("no fully-covered border pixel beside the top band (left=%d right=%d) — "+
			"the table drew no frame, so this test would prove nothing", left, right)
	}

	for y := b.Y + arc; y < b.Bottom()-arc; y++ {
		if got := img.RGBAAt(left, y); got != tok.Outline {
			t.Fatalf("left border at y=%d is %v, want the Outline token %v — a band painted over the frame",
				y, got, tok.Outline)
		}
		if got := img.RGBAAt(right, y); got != tok.Outline {
			t.Fatalf("right border at y=%d is %v, want the Outline token %v — a band painted over the frame",
				y, got, tok.Outline)
		}
	}
}

// A rounded table (the default shape) keeps one uniform border down both sides,
// past the top band, the header, its rule, and a selected row.
func TestTreeFrame_BorderUniformDownBothEdges(t *testing.T) {
	lightTheme(t)
	assertFrameUniform(t, treeFrameSubject("frame-soft", true), render.Rect{X: 6, Y: 6, W: 240, H: 220})
}

// The same holds for a square-cornered table, which takes the other branch of
// both the frame paint and the header fill.
func TestTreeFrame_BorderUniformWhenSharp(t *testing.T) {
	lightTheme(t)
	tt := treeFrameSubject("frame-sharp", true)
	tt.SetShape(render.Sharp)
	assertFrameUniform(t, tt, render.Rect{X: 6, Y: 6, W: 240, H: 220})
}

// A table whose header IS its top edge (no band above it) rounds the header
// fill with the container, and must not eat the frame doing it.
func TestTreeFrame_BorderUniformWithHeaderAtTopEdge(t *testing.T) {
	lightTheme(t)
	tt := treeFrameSubject("frame-headertop", false) // no band: the header is the widget's top edge
	assertFrameUniform(t, tt, render.Rect{X: 6, Y: 6, W: 240, H: 220})
}

// The header band still paints its tint — the fix keeps it off the frame, it
// does not remove it. Sampled a few pixels inside the border, where the band's
// fill is the only thing painted.
func TestTreeFrame_HeaderBandStillTinted(t *testing.T) {
	lightTheme(t)
	tok := theme.Active().Tokens
	tt := treeFrameSubject("frame-tint", true)

	b := render.Rect{X: 6, Y: 6, W: 240, H: 220}
	img := drawTree(tt, b)

	if got := img.RGBAAt(b.X+3, tt.HeaderTop()+8); got != tok.SurfaceHigh {
		t.Errorf("header band fill near its left edge = %v, want SurfaceHigh %v", got, tok.SurfaceHigh)
	}
}

// The header's bottom rule stops at the frame instead of crossing it: no pixel
// of the border column inside the header wears the rule's lighter colour.
func TestTreeFrame_HeaderRuleStopsAtTheFrame(t *testing.T) {
	lightTheme(t)
	tok := theme.Active().Tokens
	tt := treeFrameSubject("frame-rule", true)

	b := render.Rect{X: 6, Y: 6, W: 240, H: 220}
	img := drawTree(tt, b)

	left := borderColumnAt(img, b.X, +1, b.Y+24, tok.Outline)
	if left < 0 {
		t.Fatal("no border pixel found beside the top band")
	}
	for y := tt.HeaderTop(); y < tt.HeaderTop()+64 && y < b.Bottom(); y++ {
		if got := img.RGBAAt(left, y); got == tok.OutlineVariant {
			t.Fatalf("the header rule painted over the frame at y=%d", y)
		}
	}
}

// A table crushed smaller than its own border must still paint without
// panicking: the clamped band collapses to an empty rect rather than an
// inverted one.
func TestTreeFrame_DegenerateSizeDoesNotPanic(t *testing.T) {
	lightTheme(t)
	for _, size := range []render.Rect{
		{X: 2, Y: 2, W: 0, H: 0},
		{X: 2, Y: 2, W: 1, H: 1},
		{X: 2, Y: 2, W: 3, H: 40},
		{X: 2, Y: 2, W: 40, H: 3},
	} {
		tt := treeFrameSubject("frame-tiny", true)
		s := canvas.NewCPUSurface(64, 64)
		tt.Layout(size)
		tt.Draw(s) // must not panic
	}
}

// The frame is geometry, not colour: the dark theme's header band is opaque
// too, so it can bury the border exactly the same way. Shots only render light,
// which is why this case needs a test rather than an eyeball.
func TestTreeFrame_BorderUniformInDarkTheme(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Dark())
	t.Cleanup(func() { theme.SetTheme(prev) })

	assertFrameUniform(t, treeFrameSubject("frame-dark", true), render.Rect{X: 6, Y: 6, W: 240, H: 220})
}

// scrollingTable builds a table that overflows vertically with OverflowAuto, so
// the Tree reserves a scrollbar gutter out of its column area.
func scrollingTable(id string) *inputs.Tree {
	tt := treeFrameSubject(id, true)
	tt.OverflowY = inputs.OverflowAuto
	items := make([]inputs.Row, 0, 40)
	for i := 0; i < 40; i++ {
		items = append(items, inputs.Row{
			Key:   inputs.RowKey("row" + strconv.Itoa(i)),
			Label: "row",
			Texts: []string{"", "Paid"},
		})
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	return tt
}

// The vertical scrollbar's gutter is reserved for the BODY — its track starts
// below the header — so the header band must still reach the frame. Stopping it
// at the gutter left a bare strip of body surface between the band and the
// border: a vertical seam the height of the header that read as a second,
// mismatched border drawn around it.
func TestTreeFrame_HeaderBandReachesFrameOverTheScrollGutter(t *testing.T) {
	lightTheme(t)
	tok := theme.Active().Tokens
	tt := scrollingTable("frame-gutter")

	b := render.Rect{X: 6, Y: 6, W: 240, H: 220}
	img := drawTree(tt, b)
	if tt.TotalRowsHeight() <= b.H {
		t.Fatalf("subject does not overflow (%d <= %d), so no gutter is reserved and "+
			"this test would prove nothing", tt.TotalRowsHeight(), b.H)
	}

	// Walk in from the right border across the whole header: every pixel of the
	// band must be the header's own tint, with no strip of body Surface.
	y := tt.HeaderTop() + 8
	right := borderColumnAt(img, b.Right()-1, -1, y, tok.Outline)
	if right < 0 {
		t.Fatal("no border pixel found on the right edge")
	}
	for x := right - 1; x > right-16; x-- {
		if got := img.RGBAAt(x, y); got == tok.Surface {
			t.Fatalf("body surface at x=%d inside the header band (border at x=%d) — "+
				"the band stopped at the scrollbar gutter and left a seam", x, right)
		}
	}
}

// The header's bottom rule reaches the frame for the same reason — a rule that
// stops at the gutter leaves a notch beside the border.
func TestTreeFrame_HeaderRuleReachesFrameOverTheScrollGutter(t *testing.T) {
	lightTheme(t)
	tok := theme.Active().Tokens
	tt := scrollingTable("frame-gutter-rule")

	b := render.Rect{X: 6, Y: 6, W: 240, H: 220}
	img := drawTree(tt, b)

	right := borderColumnAt(img, b.Right()-1, -1, tt.HeaderTop()+8, tok.Outline)
	if right < 0 {
		t.Fatal("no border pixel found on the right edge")
	}
	// The rule is the last row of the header band; find it by colour just left
	// of the columns, then require it to run to the border.
	ruleY := -1
	for y := tt.HeaderTop(); y < tt.HeaderTop()+64 && y < b.Bottom(); y++ {
		if img.RGBAAt(b.X+4, y) == tok.OutlineVariant {
			ruleY = y
			break
		}
	}
	if ruleY < 0 {
		t.Fatal("no header rule found")
	}
	if got := img.RGBAAt(right-1, ruleY); got != tok.OutlineVariant {
		t.Errorf("header rule at the frame's inner edge = %v, want the rule colour %v — "+
			"it stopped short at the scrollbar gutter", got, tok.OutlineVariant)
	}
}
