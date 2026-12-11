package conditions

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestCheckboxDrivesVisibleCondition proves a widget-level field condition on
// a TextInput's Visible can read another widget's catalog output: the
// `apply-discount.checked` ref shows and hides the field as the checkbox is
// toggled.
func TestCheckboxDrivesVisibleCondition(t *testing.T) {
	theme.SetTheme(themes.Light())
	check := inputs.NewCheckbox("apply-discount", []string{"Apply discount"})
	code := inputs.NewTextInput("discount-code")
	code.Base().SetVisible(false)

	rows := []catalog.Conditional{{
		When:  predicate.Node{Op: predicate.OpEq, Ref: "apply-discount.checked", Val: "true"}.Canonical(),
		Value: "true",
	}}
	f, err := Bind(code, "TextInput", "Visible", rows)
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	resolve := func(ref string) any {
		if ref == "apply-discount.checked" {
			return check.Checked()
		}
		return nil
	}

	check.SetChecked(true)
	f.Eval(resolve)
	if !code.Base().IsVisible() {
		t.Fatal("checking apply-discount should show the discount-code field")
	}

	check.SetChecked(false)
	f.Eval(resolve)
	if code.Base().IsVisible() {
		t.Fatal("unchecking apply-discount should hide the discount-code field (the otherwise)")
	}
}
