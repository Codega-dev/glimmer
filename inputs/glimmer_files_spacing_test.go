package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestGlimmerFilesSpacing pins the plan 621 value changes: both colour
// picker tab pages sit one compact-surface inset (InsetUnitSm, 8px at base 4)
// inside the tab content frame (was Space(3), 12px), and the ExpressionBar's
// text-input + chips-button row gap is the toolbar item gap (GapUnitTight,
// 4px at base 4; was Space(2), 8px).
func TestGlimmerFilesSpacing(t *testing.T) {
	spacingRolesTheme(t, 4)
	tok := theme.Active().Tokens
	wantPad := tok.Space(theme.InsetUnitSm)
	if wantPad != 8 {
		t.Fatalf("InsetUnitSm resolves to %d, want 8 at base 4", wantPad)
	}
	wantGap := tok.Space(theme.GapUnitTight)
	if wantGap != 4 {
		t.Fatalf("GapUnitTight resolves to %d, want 4 at base 4", wantGap)
	}

	d := NewColorPickerDialog("spacing")
	chooserPad := render.StyleOrDefault(d.chooser.EffectiveStyle()).Padding
	for side, got := range map[string]int{
		"left": chooserPad.Left, "top": chooserPad.Top,
		"right": chooserPad.Right, "bottom": chooserPad.Bottom,
	} {
		if got != wantPad {
			t.Errorf("chooser page padding %s = %d, want %d (InsetUnitSm)", side, got, wantPad)
		}
	}
	themesPad := render.StyleOrDefault(d.themes.EffectiveStyle()).Padding
	for side, got := range map[string]int{
		"left": themesPad.Left, "top": themesPad.Top,
		"right": themesPad.Right, "bottom": themesPad.Bottom,
	} {
		if got != wantPad {
			t.Errorf("themes page padding %s = %d, want %d (InsetUnitSm)", side, got, wantPad)
		}
	}

	b := NewExpressionBar("spacing-expr", exprTestSchema(), predicate.Node{})
	rowWidget := core.FindByID(b, b.ID()+"-row")
	rowHost, ok := rowWidget.(*core.BaseWidget)
	if !ok {
		t.Fatalf("expression row widget = %T, want *core.BaseWidget", rowWidget)
	}
	row, ok := rowHost.LayoutEngine().(*layout.HorizontalLayout)
	if !ok {
		t.Fatalf("expression row layout = %T, want *layout.HorizontalLayout", rowHost.LayoutEngine())
	}
	if row.Spacing != wantGap {
		t.Errorf("expression input+button row gap = %d, want %d (GapUnitTight)", row.Spacing, wantGap)
	}
}
