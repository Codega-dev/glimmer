package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/predicate"
)

func init() {
	predicate.RegisterSchema("ruleeditor-test", func() predicate.Schema {
		return predicate.SliceSchema([]predicate.Field{
			{Ref: "wf.state", Label: "WorkflowState", Kind: predicate.KindText},
			{Ref: "wf.assignee", Label: "Assignee", Kind: predicate.KindText},
		})
	})
}

// TestRuleEditorPredicateTextField pins the catalog PredicateText field:
// canonical predicate text seeds the tree silently, unparseable text seeds
// a blank leaf, and Get round-trips through Canonical.
func TestRuleEditorPredicateTextField(t *testing.T) {
	installCardTheme(t)
	spec, ok := catalog.FieldSpecFor("RuleEditor", "PredicateText")
	if !ok {
		t.Fatal("RuleEditor has no PredicateText field")
	}
	if _, ok := catalog.FieldSpecFor("RuleEditor", "SchemaName"); !ok {
		t.Fatal("RuleEditor has no SchemaName field")
	}
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq})
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	text := `v2:{"op":"eq","ref":"ticket.status","val":"open"}`
	want, err := predicate.Parse(text, nil)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	spec.Set(ed, text)
	if got := ed.Node().Canonical(); got != want.Canonical() {
		t.Errorf("Node().Canonical() = %q, want %q", got, want.Canonical())
	}
	if fires != 0 {
		t.Errorf("SetPredicateText published %d times, want 0", fires)
	}
	spec.Set(ed, "garbage ((")
	if blank := ed.Node(); blank.Op != predicate.OpEq || blank.Ref != "" || blank.Val != nil {
		t.Errorf("unparseable text seeded %+v, want a blank leaf", blank)
	}
	if got, _ := spec.Get(ed).(string); got != ed.Node().Canonical() {
		t.Errorf("Get = %q, want %q", got, ed.Node().Canonical())
	}
}

// TestRuleEditorSchemaField pins the catalog SchemaName field: a registered
// name points the editor at that schema (the field picker offers its
// labels), an unknown name changes nothing.
func TestRuleEditorSchemaField(t *testing.T) {
	installCardTheme(t)
	spec, ok := catalog.FieldSpecFor("RuleEditor", "SchemaName")
	if !ok {
		t.Fatal("RuleEditor has no SchemaName field")
	}
	ed := NewRuleEditor("re", nil, predicate.Node{Op: predicate.OpEq})
	spec.Set(ed, "ruleeditor-test")
	if got, _ := spec.Get(ed).(string); got != "ruleeditor-test" {
		t.Errorf("Get = %q, want ruleeditor-test", got)
	}
	cbs := ruleEditorCombos(ed)
	if len(cbs) == 0 {
		t.Fatal("no field picker rendered for the registered schema")
	}
	var found bool
	for _, o := range cbs[0].Options() {
		if o == "WorkflowState" {
			found = true
		}
	}
	if !found {
		t.Errorf("field picker options %v must offer the registered schema's labels", cbs[0].Options())
	}
	spec.Set(ed, "no-such-schema")
	if got, _ := spec.Get(ed).(string); got != "ruleeditor-test" {
		t.Errorf("Get after an unknown name = %q, want ruleeditor-test unchanged", got)
	}
}

// TestRuleEditorChangedSignalRegistered pins the catalog Signals entry: a
// stamped row can bind Changed, and a user edit publishes exactly once.
func TestRuleEditorChangedSignalRegistered(t *testing.T) {
	installCardTheme(t)
	w, ok := catalog.Get("RuleEditor")
	if !ok {
		t.Fatal("RuleEditor is not registered")
	}
	var found bool
	for _, s := range w.Signals {
		if s.Name == "Changed" && s.ParamType == "predicate.Node" {
			found = true
		}
	}
	if !found {
		t.Errorf("catalog Signals = %+v, want Changed with ParamType predicate.Node", w.Signals)
	}
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpEq, Ref: "amount", Val: "5"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	fires := 0
	ed.SubscribeChanged(func(predicate.Node) { fires++ })
	ed.ruleOnDeleteRow(ed.buildLeafRow(&ed.model.Args[0], &ed.model))
	if fires != 1 {
		t.Errorf("a user edit published %d times, want 1", fires)
	}
}
