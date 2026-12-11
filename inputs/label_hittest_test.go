package inputs

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/render"
)

// TestLabel_IconRect_InlineLeading covers the common inline case: a
// leading icon parks at the leading edge, vertically centered when the
// label has vertical slack. The rect width/height matches the icon's
// own bounds.
func TestLabel_IconRect_InlineLeading(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	l.Layout(render.Rect{X: 10, Y: 20, W: 200, H: 40})

	r := l.IconRect()
	if r.IsEmpty() {
		t.Fatalf("IconRect empty with explicit Icon set")
	}
	if r.W != 24 || r.H != 24 {
		t.Errorf("IconRect dims = %dx%d, want 24x24", r.W, r.H)
	}
	// Leading edge: x equals bounds.X (+ no padding by default).
	if r.X != 10 {
		t.Errorf("IconRect.X = %d, want bounds.X = 10", r.X)
	}
	// Centered vertically in a 40-tall label: (40-24)/2 = 8 above bounds.Y.
	if r.Y != 28 {
		t.Errorf("IconRect.Y = %d, want bounds.Y+8 = 28", r.Y)
	}
}

// TestLabel_IconRect_Stacked covers the IconAbove case: the icon centers
// horizontally inside the inner width at the top of the content block
// (which itself centers vertically when there's slack).
func TestLabel_IconRect_Stacked(t *testing.T) {
	l := NewLabel("l", "x") // short text so the content block is short
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 20, 20)))
	l.IconAbove = true
	l.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 80})

	r := l.IconRect()
	if r.IsEmpty() {
		t.Fatalf("IconRect empty for stacked layout with icon set")
	}
	if r.W != 20 || r.H != 20 {
		t.Errorf("stacked IconRect dims = %dx%d, want 20x20", r.W, r.H)
	}
	// Horizontally centered in 80-wide: (80-20)/2 = 30.
	if r.X != 30 {
		t.Errorf("stacked IconRect.X = %d, want 30 (centered in 80)", r.X)
	}
}

// TestLabel_IconRect_EmptyWhenNoIcon makes sure callers get a zero rect
// when there's no leading icon — so a "click on icon" branch in the
// designer can be guarded by IsEmpty.
func TestLabel_IconRect_EmptyWhenNoIcon(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 40})
	if got := l.IconRect(); !got.IsEmpty() {
		t.Errorf("IconRect = %+v with no Icon set, want empty rect", got)
	}
}

// TestLabel_EndIconRect_RightEdge confirms the trailing icon sits at
// the right edge of the inner padded box.
func TestLabel_EndIconRect_RightEdge(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.EndIcon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 16, 16)))
	l.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 40})

	r := l.EndIconRect()
	if r.IsEmpty() {
		t.Fatalf("EndIconRect empty with explicit EndIcon set")
	}
	if r.W != 16 || r.H != 16 {
		t.Errorf("EndIconRect dims = %dx%d, want 16x16", r.W, r.H)
	}
	// Right-aligned: X = bounds.W - endW = 100 - 16 = 84.
	if r.X != 84 {
		t.Errorf("EndIconRect.X = %d, want 84 (right-aligned)", r.X)
	}
}

// TestLabel_TextRect_CarvesOutIcons verifies TextRect = inner padded
// bounds minus the leading and trailing icon slots — what the designer
// uses to route a "click landed on text" double-click to BeginEdit.
func TestLabel_TextRect_CarvesOutIcons(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	l.EndIcon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 16, 16)))
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 40})

	tr := l.TextRect()
	if tr.IsEmpty() {
		t.Fatalf("TextRect empty with text between icons")
	}
	// Text starts right of the leading icon plus the label's OWN leading gap —
	// the same iconGap Draw offsets the text by, not a second literal. Pinning a
	// bare 4 here is what let TextRect claim 12px of gap as clickable text while
	// Draw started the glyphs past it.
	wantX := 24 + l.iconGap()
	if tr.X != wantX {
		t.Errorf("TextRect.X = %d, want %d (icon.Right + iconGap)", tr.X, wantX)
	}
	// Text ends left of the trailing icon, past the end-icon gap.
	wantRight := 200 - 16 - l.endIconGap()
	if tr.Right() != wantRight {
		t.Errorf("TextRect.Right = %d, want %d (endIcon.X - endIconGap)", tr.Right(), wantRight)
	}
}

// TestLabel_TextRect_Stacked covers the IconAbove case where text sits
// below the icon (icon + 4dp gap).
func TestLabel_TextRect_Stacked(t *testing.T) {
	l := NewLabel("l", "x")
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 20, 20)))
	l.IconAbove = true
	l.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 80})

	icon := l.IconRect()
	tr := l.TextRect()
	if tr.IsEmpty() {
		t.Fatalf("TextRect empty in stacked layout")
	}
	// Text starts at icon.Bottom + 4.
	if tr.Y != icon.Bottom()+4 {
		t.Errorf("stacked TextRect.Y = %d, want icon.Bottom+4 = %d",
			tr.Y, icon.Bottom()+4)
	}
}
