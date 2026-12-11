package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestLabel_IconSlotReservesWidthAndPaintsNothing: a Label with iconSlot set
// and no icon of its own measures iconSlot + iconGap wider than the same
// Label without it, starts its text that far right, keeps IconRect empty,
// and paints nothing in the slot area; a Label with a real icon ignores the
// slot entirely.
func TestLabel_IconSlotReservesWidthAndPaintsNothing(t *testing.T) {
	matrixTheme(t)
	const slot = 16

	plain := NewLabel("plain", "Hello")
	plain.SetTextColor(labelInk)
	slotted := NewLabel("slotted", "Hello")
	slotted.SetTextColor(labelInk)
	slotted.iconSlot = slot

	gap := slotted.iconGap()
	wantWider := slot + gap
	pw := plain.Measure(render.Constraints{}).W
	sw := slotted.Measure(render.Constraints{}).W
	if sw-pw != wantWider {
		t.Errorf("slotted width - plain width = %d, want iconSlot + iconGap = %d", sw-pw, wantWider)
	}

	w, h := sw+24, 30
	plain.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	slotted.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	if got := slotted.TextRect().X - plain.TextRect().X; got != wantWider {
		t.Errorf("slotted text starts %dpx right of plain text, want %d", got, wantWider)
	}
	if r := slotted.IconRect(); !r.IsEmpty() {
		t.Errorf("slotted IconRect = %+v, want empty (a slot paints nothing)", r)
	}

	// A CPU render of the slot area is the background colour: nothing painted.
	img := paint(slotted, w, h)
	padLeft := slotted.themedStyle().Padding.Left
	if box := inkBox(img, padLeft, padLeft+slot); !box.IsEmpty() {
		t.Errorf("slot area painted %+v, want background", box)
	}
	if box := inkBox(img, padLeft+slot+gap, w); box.IsEmpty() {
		t.Error("no text ink right of the slot; the text should still paint")
	}

	// A real icon ignores iconSlot.
	iconPlain := NewLabel("ip", "Hello")
	iconPlain.SetTextColor(labelInk)
	iconPlain.IconName = "home"
	iconSlot := NewLabel("is", "Hello")
	iconSlot.SetTextColor(labelInk)
	iconSlot.IconName = "home"
	iconSlot.iconSlot = slot
	iw := iconPlain.Measure(render.Constraints{}).W
	isw := iconSlot.Measure(render.Constraints{}).W
	if iw != isw {
		t.Errorf("icon label with slot measures %d, want %d (slot ignored)", isw, iw)
	}
	iconPlain.Layout(render.Rect{X: 0, Y: 0, W: iw + 24, H: h})
	iconSlot.Layout(render.Rect{X: 0, Y: 0, W: iw + 24, H: h})
	if a, b := iconPlain.TextRect(), iconSlot.TextRect(); a != b {
		t.Errorf("icon label TextRect with slot = %+v, want %+v (slot ignored)", b, a)
	}
}
