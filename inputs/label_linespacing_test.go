package inputs

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// setBodyLineSpacing installs a theme whose Body role carries the given
// LineSpacing and restores the previously active theme when the test ends.
// Every FontSize stays 0, so SetTheme binds render's reference em to the UI
// face and render.UITextHeight is the natural line height the cases scale.
func setBodyLineSpacing(t *testing.T, ls float64) {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{}
	th.Tokens.UITextStyles[theme.UITextStyleBody].LineSpacing = ls
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// spacedLineH is the wrapped line height these tests expect: the natural
// height scaled by the multiple and rounded, with 0 and values below 1.0
// acting as 1.0.
func spacedLineH(natural int, ls float64) int {
	if ls <= 1.0 {
		return natural
	}
	return int(math.Round(float64(natural) * ls))
}

// threeLineText is hard-broken so a wide constraint yields exactly three
// display lines whatever face measures them.
const threeLineText = "alpha\nbravo\ncharlie"

func TestLabelLineSpacingHeight(t *testing.T) {
	wide := render.Constraints{MaxW: 1000, MaxH: 4096}
	for _, ls := range []float64{1.5, 0, 1.0, 0.5} {
		setBodyLineSpacing(t, ls)
		l := NewLabel("ls", threeLineText)
		l.Wrap = true
		want := 3 * spacedLineH(render.UITextHeight, ls)
		if got := l.Measure(wide).H; got != want {
			t.Errorf("LineSpacing %v: wrapped three-line height = %d, want %d", ls, got, want)
		}
	}
}

// rectRecorder captures the FillRect geometry a wrapped draw paints, so the
// selection band can be checked against the spaced line it belongs to.
type rectRecorder struct {
	*canvas.CPUSurface
	rects []image.Rectangle
}

func (r *rectRecorder) FillRect(rect image.Rectangle, c color.Color) {
	r.rects = append(r.rects, rect)
	r.CPUSurface.FillRect(rect, c)
}

func TestLabelLineSpacingSelection(t *testing.T) {
	setBodyLineSpacing(t, 1.5)
	lineH := spacedLineH(render.UITextHeight, 1.5)

	l := NewLabel("sel", threeLineText)
	l.Wrap = true
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 4096})

	// A click at a line's vertical centre must resolve to a rune on that
	// line: at the natural height the centre of line 1 would map into line
	// 2. The bands are the lines' rune spans ("alpha\n" 0–5, "bravo\n"
	// 6–11, "charlie" 12–18).
	for i, band := range [][2]int{{0, 6}, {6, 12}, {12, 20}} {
		y := i*lineH + lineH/2
		if idx := l.caretFromAbsPoint(2, y); idx < band[0] || idx >= band[1] {
			t.Errorf("hit at centre of line %d (y=%d) returned rune %d, want [%d,%d)", i, y, idx, band[0], band[1])
		}
	}

	// The selection rectangle for a range on line 2 lies within that line's
	// band — and spans the full spaced band, as the wrapped draw paints it.
	l.selAnchor, l.selHead = 13, 17 // "harl" of "charlie", entirely on line 2
	rec := &rectRecorder{CPUSurface: canvas.NewCPUSurface(200, 4096)}
	l.drawWrapped(rec, l.themedStyle())
	bandTop, bandBot := 2*lineH, 3*lineH
	spans := false
	for _, r := range rec.rects {
		if r.Min.Y < bandTop || r.Max.Y > bandBot {
			t.Errorf("selection rect %v escapes line 2's band [%d,%d)", r, bandTop, bandBot)
		}
		if r.Min.Y == bandTop && r.Max.Y == bandBot {
			spans = true
		}
	}
	if !spans {
		t.Errorf("no selection rect spans line 2's band [%d,%d); got %v", bandTop, bandBot, rec.rects)
	}
}

func TestLabelLineSpacingIgnoresTextAttr(t *testing.T) {
	wide := render.Constraints{MaxW: 1000, MaxH: 4096}
	l := NewLabel("ta", threeLineText)
	l.Wrap = true
	l.TextAttr = &render.TextAttr{FontSize: render.BasicTextHeight}

	setBodyLineSpacing(t, 1.5)
	spaced := l.Measure(wide).H
	setBodyLineSpacing(t, 0)
	plain := l.Measure(wide).H

	if spaced != plain {
		t.Errorf("TextAttr label: height with Body LineSpacing 1.5 = %d, with 0 = %d; an explicit TextAttr keeps natural spacing", spaced, plain)
	}
	if want := 3 * render.BasicTextHeight; spaced != want {
		t.Errorf("TextAttr label height = %d, want 3 × the natural attr line (%d)", spaced, want)
	}
}

func TestLabelLineSpacingSingleLine(t *testing.T) {
	wide := render.Constraints{MaxW: 1000, MaxH: 4096}
	l := NewLabel("sl", "alpha") // Wrap stays false: the single-line path

	setBodyLineSpacing(t, 0)
	h0 := l.Measure(wide).H
	setBodyLineSpacing(t, 2.0)
	h2 := l.Measure(wide).H

	if h0 != h2 {
		t.Errorf("non-wrapping label: height with LineSpacing 0 = %d, with 2.0 = %d; single-line labels are unchanged", h0, h2)
	}
	if h0 != render.UITextHeight {
		t.Errorf("non-wrapping label height = %d, want one natural line (%d)", h0, render.UITextHeight)
	}
}
