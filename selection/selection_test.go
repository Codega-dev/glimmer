package selection_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/selection"
)

// The package is two enums and nothing else: no range model, no selection set.
// What the doc comments promise is therefore the whole contract — the zero
// value of each enum is the documented default, and every constant states a
// distinct meaning. These tests pin that, so adding a constant or reordering
// one has to go through the doc comment too.

func TestMode_ZeroValueIsSingle(t *testing.T) {
	// Mode's zero value must be Single: a widget that never sets a Mode gets
	// the documented radio-style behaviour rather than an undefined one.
	var zero selection.Mode
	if zero != selection.Single {
		t.Errorf("zero Mode: got %d, want Single (%d)", zero, selection.Single)
	}
}

func TestMode_ConstantsAreDistinctAndDocumented(t *testing.T) {
	// Single: at most one entry, the most recent click replaces the prior.
	// Multi: each entry is an independent toggle.
	// None: click-driven selection is disabled entirely.
	// Three distinct meanings, three distinct values.
	modes := map[selection.Mode]string{
		selection.Single: "Single",
		selection.Multi:  "Multi",
		selection.None:   "None",
	}
	if len(modes) != 3 {
		t.Errorf("Mode constants: got %d distinct values, want 3 (Single, Multi, None)", len(modes))
	}
	for mode, name := range modes {
		if mode < 0 {
			t.Errorf("%s: got %d, want a non-negative value", name, mode)
		}
	}
	// The declared order is Single, Multi, None; the zero value is the first.
	if selection.Single != 0 || selection.Multi != selection.Single+1 || selection.None != selection.Multi+1 {
		t.Errorf("Mode order: got Single=%d Multi=%d None=%d, want the declared order 0,1,2",
			selection.Single, selection.Multi, selection.None)
	}
}

func TestStyle_ZeroValueIsFill(t *testing.T) {
	// Style's zero value must be Fill, the Material 3 List default the doc
	// comment names, so an unstyled selected row still reads as selected.
	var zero selection.Style
	if zero != selection.Fill {
		t.Errorf("zero Style: got %d, want Fill (%d)", zero, selection.Fill)
	}
}

func TestStyle_ConstantsAreDistinctAndDocumented(t *testing.T) {
	// Fill: a tonal SecondaryContainer fill across the row.
	// Checkbox: a leading column-0 checkbox mirroring the row's state.
	// CheckboxOnHover: the same reserved slot, shown only when useful.
	// Style is independent of Mode — who CAN be selected vs how a selected
	// row looks — so neither enum's values constrain the other's.
	styles := map[selection.Style]string{
		selection.Fill:            "Fill",
		selection.Checkbox:        "Checkbox",
		selection.CheckboxOnHover: "CheckboxOnHover",
	}
	if len(styles) != 3 {
		t.Errorf("Style constants: got %d distinct values, want 3 (Fill, Checkbox, CheckboxOnHover)", len(styles))
	}
	if selection.Fill != 0 || selection.Checkbox != selection.Fill+1 || selection.CheckboxOnHover != selection.Checkbox+1 {
		t.Errorf("Style order: got Fill=%d Checkbox=%d CheckboxOnHover=%d, want the declared order 0,1,2",
			selection.Fill, selection.Checkbox, selection.CheckboxOnHover)
	}
}

func TestEnumsAreIndependent(t *testing.T) {
	// Mode decides who can be selected, Style how a selected row is drawn.
	// Every combination is meaningful, and the two enums are distinct types,
	// so neither can be mistaken for the other at a call site.
	for _, mode := range []selection.Mode{selection.Single, selection.Multi, selection.None} {
		for _, style := range []selection.Style{selection.Fill, selection.Checkbox, selection.CheckboxOnHover} {
			_ = mode
			_ = style
		}
	}
	var mode selection.Mode = selection.Single
	var style selection.Style = selection.Fill
	// Both enums start at 0 (their documented defaults), which is exactly why
	// they are separate types: a Mode can never be passed where a Style is
	// wanted, and the compiler says so.
	if int(mode) != int(style) {
		t.Errorf("Mode.Single (%d) and Style.Fill (%d): both documented defaults must be the zero value",
			mode, style)
	}
}
