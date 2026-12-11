package conditions

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func when(n predicate.Node) string { return n.Canonical() }

func TestFieldFirstMatchWinsAndOtherwiseRestores(t *testing.T) {
	theme.SetTheme(themes.Light())
	btn := inputs.NewButton("b", "Go")
	btn.SetEnabled(true)
	f, err := Bind(btn, "Button", "Enabled", []catalog.Conditional{
		{When: when(predicate.Node{Op: predicate.OpEq, Ref: "status.value", Val: "locked"}), Value: "false"},
		{When: when(predicate.Node{Op: predicate.OpEq, Ref: "status.value", Val: "open"}), Value: "true"},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	ctx := map[string]any{"status.value": "locked"}
	resolve := func(ref string) any { return ctx[ref] }

	f.Eval(resolve)
	if btn.Enabled {
		t.Fatal("locked must disable the button")
	}
	ctx["status.value"] = "anything else"
	f.Eval(resolve)
	if !btn.Enabled {
		t.Error("no match must restore the otherwise value (enabled)")
	}
}

// TestFieldWritesOnlyOnChange: re-evaluating with the same winner must not
// re-apply — a manual edit between evaluations survives an unrelated change.
func TestFieldWritesOnlyOnChange(t *testing.T) {
	theme.SetTheme(themes.Light())
	btn := inputs.NewButton("b", "Go")
	f, _ := Bind(btn, "Button", "Enabled", []catalog.Conditional{
		{When: when(predicate.Node{Op: predicate.OpNotEmpty, Ref: "x"}), Value: "false"},
	})
	resolve := func(string) any { return "set" }
	f.Eval(resolve)
	btn.SetEnabled(true) // someone else touches it
	f.Eval(resolve)
	if !btn.Enabled {
		t.Error("an unchanged winner must not be re-applied")
	}
}

func TestBindReportsWhatItDrops(t *testing.T) {
	theme.SetTheme(themes.Light())
	btn := inputs.NewButton("b", "Go")
	f, err := Bind(btn, "Button", "Enabled", []catalog.Conditional{
		{When: "{not json", Value: "false"},
		{When: when(predicate.Node{Op: predicate.OpNotEmpty, Ref: "x"}), Value: "maybe"},
		{When: when(predicate.Node{Op: predicate.OpNotEmpty, Ref: "x"}), Value: "false"},
	})
	if err == nil {
		t.Error("an unparseable condition and an undecodable value must be reported")
	}
	if f == nil || len(f.progs) != 1 {
		t.Fatalf("the valid condition must survive; got %+v", f)
	}
	if _, err := Bind(btn, "Button", "NoSuchField", nil); err == nil {
		t.Error("an unknown field must be refused")
	}
}

func TestColorFieldConditions(t *testing.T) {
	theme.SetTheme(themes.Light())
	btn := inputs.NewButton("b", "Go")
	btn.SetVariant(theme.ButtonFilled)
	// Otherwise is what the field's getter reports at Bind: for a style slot
	// that is the effective, token-bound colour, so restoring it looks exactly
	// like the unset field and still follows the theme.
	spec, _ := catalog.FieldSpecFor("Button", "Fill")
	before := spec.Get(btn)
	f, err := Bind(btn, "Button", "Fill", []catalog.Conditional{
		{When: when(predicate.Node{Op: predicate.OpEq, Ref: "x", Val: "bad"}), Value: theme.TokenColor(theme.ColorError).String()},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	f.Eval(func(string) any { return "bad" })
	if btn.Fill != theme.TokenColor(theme.ColorError) {
		t.Errorf("Fill = %v, want the Error token", btn.Fill)
	}
	f.Eval(func(string) any { return "ok" })
	if got := spec.Get(btn); got != before {
		t.Errorf("otherwise must restore the fill it had at Bind (%v), got %v", before, got)
	}
	if c, _ := before.(theme.ColorValue); !c.IsToken() {
		t.Errorf("the restored fill must stay token-bound, got %v", before)
	}
}
