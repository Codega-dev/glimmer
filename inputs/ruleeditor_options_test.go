package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
)

// SetSchema forwards to the materialized leaves: a leaf the new schema no
// longer knows reads invalid, without touching the stored model.
func TestRuleEditorSetSchemaForwards(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "auth"})
	ed.Measure(render.Constraints{MaxW: 400})
	if len(ed.live) != 1 {
		t.Fatalf("live leaves = %d, want the materialized leaf", len(ed.live))
	}
	bare := predicate.SliceSchema([]predicate.Field{
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
	})
	ed.SetSchema(bare)
	for _, cond := range ed.live {
		if got := cond.Problem(); got != ConditionUnknownField {
			t.Errorf("leaf problem after schema swap = %v, want UnknownField", got)
		}
	}
	if got := ed.Node(); got.Ref != "title" {
		t.Errorf("stored leaf ref = %q after schema swap, want it kept", got.Ref)
	}
}

// SyncOptions upgrades materialized leaves in place: the node is preserved,
// a second call is a no-op, and leaves on other refs are untouched.
func TestRuleEditorSyncOptions(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "plugin", Label: "Plugin", Kind: predicate.KindChoice},
		{Ref: "metric", Label: "Metric", Kind: predicate.KindText},
	})
	ed := NewRuleEditor("re", schema, predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "plugin", Val: "git"},
		{Op: predicate.OpEq, Ref: "metric", Val: "cpu"},
	}})
	src := newFakeOptionSource()
	ed.SetOptionSource(src)
	ed.Measure(render.Constraints{MaxW: 400})
	if len(ed.live) != 2 {
		t.Fatalf("live leaves = %d, want both", len(ed.live))
	}
	before := ed.Node().Canonical()

	src.setReady("plugin", "git", "wiki")
	if !ed.SyncOptions() {
		t.Fatal("SyncOptions must report the upgrade")
	}
	if got := ed.Node().Canonical(); got != before {
		t.Errorf("model changed across sync:\n got %q\nwant %q", got, before)
	}
	if ed.SyncOptions() {
		t.Error("second SyncOptions with an unchanged list must be a no-op")
	}
}

// SetValueSources reaches the materialized leaves, so a picked widget
// output stores on the leaf the host resolves.
func TestRuleEditorSetValueSourcesForwards(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "auth"})
	ed.SetValueSources([]ValueSource{{Widget: "pluginPicker", Field: "value"}})
	ed.Measure(render.Constraints{MaxW: 400})
	if len(ed.live) != 1 {
		t.Fatalf("live leaves = %d, want the materialized leaf", len(ed.live))
	}
	for _, cond := range ed.live {
		if len(cond.offeredValueSources()) != 1 {
			t.Error("live leaf must offer the forwarded source")
		}
	}
}
