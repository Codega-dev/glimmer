package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSpaceField_DeclaresIntrinsicMin is the regression for the crushed field:
// a SpaceField measured under a tight constraint collapsed to 1x1, so a
// shrinking parent could crush it out of sight. The wrapper must floor its own
// Hints.Min from the rung ComboBox's own minimum.
func TestSpaceField_DeclaresIntrinsicMin(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")
	if f.num.Base().IsVisible() {
		t.Fatal("px input should be hidden for the default unit value")
	}
	f.Measure(render.Constraints{})

	if got := f.Base().Hints.Min.W; got <= 0 {
		t.Errorf("SpaceField declared no intrinsic min width (Hints.Min.W=%d)", got)
	}
	if got := f.Base().Hints.Min.H; got <= 0 {
		t.Errorf("SpaceField declared no intrinsic min height (Hints.Min.H=%d)", got)
	}
	comboNat := f.combo.Measure(render.Constraints{})
	if got := f.Base().Hints.Min.W; got < comboNat.W {
		t.Errorf("SpaceField min width %d holds less than the combo's own minimum %d", got, comboNat.W)
	}
	if got := f.Base().Hints.Min.H; got < comboNat.H {
		t.Errorf("SpaceField min height %d holds less than the combo's own minimum %d", got, comboNat.H)
	}
}

// TestSpaceField_MinNotCrushedByTightConstraint pins that the declared min is
// taken from the natural size, not a clamped Measure result — a parent handing
// down a tiny constraint must not lower the field's own floor, and the reported
// size must stay at the floor.
func TestSpaceField_MinNotCrushedByTightConstraint(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")
	f.Measure(render.Constraints{})
	want := f.Base().Hints.Min
	if want.W <= 0 || want.H <= 0 {
		t.Fatalf("no intrinsic minimum declared (Hints.Min=%v)", want)
	}

	got := f.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if got.W < want.W || got.H < want.H {
		t.Errorf("tight Measure = %v, want at least the declared minimum %v", got, want)
	}
	if after := f.Base().Hints.Min; after != want {
		t.Errorf("tight constraint lowered the declared minimum to %v, want %v", after, want)
	}
}

// TestSpaceField_MinHoldsNumberBox checks that while the Custom number box is
// shown, the minimum holds both parts in the arrangement the widget uses
// (combo + gap + number box side by side).
func TestSpaceField_MinHoldsNumberBox(t *testing.T) {
	withLight(t)

	plain := NewSpaceField("plain")
	plain.Measure(render.Constraints{})
	plainMin := plain.Base().Hints.Min

	f := NewSpaceField("sf")
	f.SetSpaceValue(theme.RawSpace(13))
	if !f.num.Base().IsVisible() {
		t.Fatal("px input should be visible in Custom (raw) mode")
	}
	f.Measure(render.Constraints{})
	got := f.Base().Hints.Min
	if got.W <= 0 || got.H <= 0 {
		t.Fatalf("no intrinsic minimum declared with number box (Hints.Min=%v)", got)
	}
	comboNat := f.combo.Measure(render.Constraints{})
	numNat := f.num.Measure(render.Constraints{})
	gap := theme.Active().Tokens.Space(theme.GapUnitTight)
	wantW := comboNat.W + gap + numNat.W
	if got.W < wantW {
		t.Errorf("min width %d holds less than combo %d + gap %d + number box %d = %d",
			got.W, comboNat.W, gap, numNat.W, wantW)
	}
	if got.W <= plainMin.W {
		t.Errorf("min width with number box %d should exceed the combo-only %d", got.W, plainMin.W)
	}
	if h := max(comboNat.H, numNat.H); got.H < h {
		t.Errorf("min height %d holds less than the taller part %d", got.H, h)
	}

	sz := f.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if sz.W < got.W || sz.H < got.H {
		t.Errorf("tight Measure = %v, want at least the declared minimum %v", sz, got)
	}
}

// TestSpaceField_MinFollowsSetSize checks the floor tracks the Size both parts
// share: a larger Size must not leave the Small floor behind.
func TestSpaceField_MinFollowsSetSize(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")
	f.SetSize(theme.TextInputSizeSmall)
	f.Measure(render.Constraints{})
	small := f.Base().Hints.Min

	f.SetSize(theme.TextInputSizeLarge)
	f.Measure(render.Constraints{})
	large := f.Base().Hints.Min

	if large.H <= small.H {
		t.Errorf("Large min height %d should exceed Small %d", large.H, small.H)
	}
	if large != f.Base().Hints.Min {
		t.Errorf("Hints.Min = %v, want the Large floor %v", f.Base().Hints.Min, large)
	}
}

// TestSpaceField_OwnerMinKept checks that a minimum set by the owner is never
// overwritten by a later Measure.
func TestSpaceField_OwnerMinKept(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")
	f.SetMinSize(500, 500)
	f.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	if got := f.Base().Hints.Min; got != (render.Size{W: 500, H: 500}) {
		t.Errorf("owner SetMinSize(500,500) was overwritten: Hints.Min = %v", got)
	}

	f.SetSpaceValue(theme.RawSpace(13))
	f.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
	if got := f.Base().Hints.Min; got != (render.Size{W: 500, H: 500}) {
		t.Errorf("showing the number box overwrote the owner's minimum: Hints.Min = %v", got)
	}
}
