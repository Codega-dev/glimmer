package inputs

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/render"
)

// TestLabel_IconOnlyInline_Centered verifies that an inline label with an icon
// and no text centers the glyph horizontally when the bounds are wider than
// the icon — this is what makes a Button's Icon variant center its glyph
// instead of left-hugging at the padding edge.
func TestLabel_IconOnlyInline_Centered(t *testing.T) {
	l := NewLabel("l", "") // icon only, no text
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	l.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 40})

	r := l.IconRect()
	if r.IsEmpty() {
		t.Fatalf("IconRect empty for icon-only label")
	}
	// Centered in 60 wide with no padding: (60-24)/2 = 18.
	if r.X != 18 {
		t.Errorf("icon-only IconRect.X=%d, want 18 (centered glyph in 60dp)", r.X)
	}
}

// TestInlineIconYOffset_TightContainerNotClipped is the regression for the
// Icon-variant Small clip: with a zero-padding container whose height equals
// the icon (content box == icon, no slack), the icon must draw flush at offset
// 0. The bug was the phantom text height inflating contentH above iconH, which
// produced a downward offset that clipped the glyph in the tight container.
func TestInlineIconYOffset_TightContainerNotClipped(t *testing.T) {
	// Fixed icon-only content box (contentH == iconH): no offset, no clip.
	if got := inlineIconYOffset(16, 16, 16); got != 0 {
		t.Errorf("tight icon-only offset=%d, want 0 (flush, no clip)", got)
	}
	// A taller container centers the icon in the slack.
	if got := inlineIconYOffset(40, 16, 16); got != 12 {
		t.Errorf("tall container offset=%d, want 12 ((40-16)/2)", got)
	}
	// The pre-fix shape: an inflated content box (text height > icon) in a
	// tight container offsets the icon downward — the clip we fixed.
	if got := inlineIconYOffset(16, 16, 18); got == 0 {
		t.Errorf("inflated contentH should offset the icon (the old clip); got 0")
	}
}

// TestLabel_IconWithText_StaysLeading confirms the centering is scoped to the
// icon-only case: an icon+text label keeps its leading-edge icon layout.
func TestLabel_IconWithText_StaysLeading(t *testing.T) {
	l := NewLabel("l", "Hello")
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 40})

	if r := l.IconRect(); r.X != 0 {
		t.Errorf("icon+text IconRect.X=%d, want 0 (leading edge, no padding)", r.X)
	}
}
