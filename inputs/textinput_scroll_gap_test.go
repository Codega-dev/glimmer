package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInputScrollbarGap: at W 300 with right padding 16 the text ends at
// 284 — the padding alone keeps it clear of the 12px gutter, the clamp at
// 288 not biting — and the drawn track starts one tight gap further right,
// trackX 288.
func TestTextInputScrollbarGap(t *testing.T) {
	shapeTheme(t, render.Sharp)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 3
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 300, H: 100})
	st := &render.Style{Padding: render.Box{Top: 4, Right: 16, Bottom: 4, Left: 4}}
	th := theme.Active()
	gap := th.Tokens.Space(theme.GapUnitTight)

	_, textRight := ti.textContentBounds(st)
	trackX := textRight + gap
	if textRight != 284 {
		t.Errorf("text right = %d, want 284 (W 300 - padding 16; the gutter clamp at 288 does not bite)", textRight)
	}
	if trackX != 288 {
		t.Errorf("trackX = %d, want 288 (text right 284 + tight gap %d)", trackX, gap)
	}

	surf := newShapeSurface()
	ti.drawMultilineScrollbar(surf, st, th, 10, 12)
	width := th.Tokens.Space(theme.ScrollbarUnits)
	trackTop := 10 + ti.valuePadTop(st)
	trackH := ti.fieldHeight(st) - ti.valuePadTop(st) - st.Padding.Bottom
	thumbH := trackH * ti.MaxRows / 12
	if thumbH < 16 {
		thumbH = 16
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	_, rest, _ := th.ScrollbarColors()
	assertThumbShape(t, surf.Image(), render.Rect{X: trackX, Y: trackTop, W: width, H: thumbH}, rest, render.Sharp)
	if got := surf.Image().RGBAAt(trackX-1, trackTop+thumbH/2); got != shapeBackdrop {
		t.Errorf("gap column x=%d = %v, want backdrop: the track starts one tight gap right of the text", trackX-1, got)
	}
}

// TestTextInputNarrowPaddingSharedEdge: with right padding 4 the clamp bites —
// the text edge narrows to 288 (300 - the 12px gutter) — and the wrap width,
// the drawn rows and the caret hit-test's content box all read that one
// narrowed edge, with the track following it at 292.
func TestTextInputNarrowPaddingSharedEdge(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 3
	ti.SetText(strings.Repeat("word ", 60))
	ti.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})
	st := &render.Style{Padding: render.Box{Top: 4, Right: 4, Bottom: 4, Left: 4}}

	left, right := ti.contentBoundsForWidth(st, 300, ti.fieldHeight(st))
	if right != 288 {
		t.Fatalf("right = %d, want 288 (padding 4 leaves 296; the gutter clamp takes it to 300-12)", right)
	}
	if w := ti.wrapContentWidth(st, 300); w != right-left {
		t.Errorf("wrap width = %d, want %d: the wrap model breaks at the same narrowed edge", w, right-left)
	}
	lines := ti.wrapLines(st, right-left)
	if len(lines) < 2 {
		t.Fatalf("the long value wrapped to %d rows, want several", len(lines))
	}
	for i, ln := range lines {
		if w := render.MeasureUITextWidth(ln.text); w > right-left {
			t.Errorf("row %d is %dpx wide, past the narrowed content width %d", i, w, right-left)
		}
	}
	// caretFromXY hit-tests against textContentBounds; at this width it is
	// the same narrowed box.
	cl, cr := ti.textContentBounds(st)
	if cl != left || cr != right {
		t.Errorf("textContentBounds = [%d, %d], want the narrowed [%d, %d]", cl, cr, left, right)
	}
	if trackX := cr + theme.Active().Tokens.Space(theme.GapUnitTight); trackX != 292 {
		t.Errorf("trackX = %d, want 292 (narrowed text edge 288 + tight gap)", trackX)
	}
}
