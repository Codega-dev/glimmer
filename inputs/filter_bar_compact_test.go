package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// toolTipChild returns the button's *ToolTip child, or nil.
func toolTipChild(b *Button) *ToolTip {
	for _, c := range b.Children() {
		if tt, ok := c.(*ToolTip); ok {
			return tt
		}
	}
	return nil
}

func compactBar(t *testing.T) (*Tree, *FilterBar, *savedFilterPicker) {
	t.Helper()
	tt := newSavedFilterTree()
	tt.ShowFilter = true
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	bar := NewFilterBar("bar", tt)
	t.Cleanup(bar.Close)
	p := findSavedPicker(bar)
	if p == nil {
		t.Fatal("no picker with a store installed")
	}
	return tt, bar, p
}

func TestFilterBar_ControlsAreBandHeightIconButtons(t *testing.T) {
	_, bar, p := compactBar(t)

	if bar.addBtn.Variant != theme.ButtonIcon || bar.addBtn.Label.Text != "" ||
		bar.addBtn.Label.IconName != theme.IconFilter {
		t.Errorf("add button: variant %v text %q icon %q", bar.addBtn.Variant, bar.addBtn.Label.Text, bar.addBtn.Label.IconName)
	}
	if tip := toolTipChild(bar.addBtn); tip == nil || tip.Text != "Add filter" {
		t.Errorf("add button tooltip = %v, want \"Add filter\"", tip)
	}
	if tip := toolTipChild(p.btn); tip == nil || tip.Text != "Saved filters" {
		t.Errorf("picker tooltip = %v, want \"Saved filters\"", tip)
	}

	// Each icon control is a square as tall as the bar's height floor, so it
	// fills the band, and it draws in the primary tone at rest.
	tok := theme.Active().Tokens
	side := tok.Space(filterBarMinHeightUnits)
	for name, b := range map[string]*Button{"add": bar.addBtn, "picker": p.btn} {
		sz := b.Measure(render.Constraints{})
		if sz.W != side || sz.H != side {
			t.Errorf("%s button measures %dx%d, want %dx%d (the bar's height floor)", name, sz.W, sz.H, side, side)
		}
		st := b.resolveVisualStyle()
		if st == nil || st.TextColor == nil || *st.TextColor != tok.Primary {
			t.Errorf("%s button icon tone = %v, want Primary %v", name, st, tok.Primary)
		}
	}
}

// The picker keeps its size and tone across the labelled face (an active
// saved filter) and back to the icon face.
func TestFilterBar_PickerIconFaceSurvivesLabelledFace(t *testing.T) {
	_, _, p := compactBar(t)
	p.syncFace(true, "Mine", false)
	p.syncFace(false, "", false)
	tok := theme.Active().Tokens
	side := tok.Space(filterBarMinHeightUnits)
	if sz := p.btn.Measure(render.Constraints{}); sz.W != side || sz.H != side {
		t.Errorf("picker button measures %dx%d after the labelled face, want %dx%d", sz.W, sz.H, side, side)
	}
	if st := p.btn.resolveVisualStyle(); st == nil || st.TextColor == nil || *st.TextColor != tok.Primary {
		t.Errorf("picker icon tone after the labelled face = %v, want Primary", st)
	}
}

// The two controls and the gap between them are the whole bar while no
// filter is set: two band-height squares and one Space(1) gap.
func TestFilterBar_SpaceBudget(t *testing.T) {
	_, bar, _ := compactBar(t)
	tok := theme.Active().Tokens
	limit := 2*tok.Space(filterBarMinHeightUnits) + tok.Space(1)
	if sz := bar.Measure(render.Constraints{}); sz.W > limit {
		t.Errorf("filter bar measures %d wide, want at most %d", sz.W, limit)
	}
}

func TestFilterBar_IconFacesStillOpenPopovers(t *testing.T) {
	_, bar, p := compactBar(t)
	bar.openPanel(-1, bar.addBtn)
	if bar.pop == nil {
		t.Error("add icon opened no panel")
	}
	p.openSave(saveModeNew, SavedFilter{})
	if p.savePop == nil {
		t.Error("save popover did not anchor to the icon-only picker button")
	}
}

var _ core.Widget = (*Button)(nil)
