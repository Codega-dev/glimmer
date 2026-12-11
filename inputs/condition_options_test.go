package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
)

// fakeOptionSource is a scriptable predicate.OptionSource: tests flip refs
// between Warming and Ready and assert what the widgets do on SyncOptions.
type fakeOptionSource struct {
	lists   map[string][]predicate.Option
	status  map[string]predicate.OptionStatus
	pending []string
}

func newFakeOptionSource() *fakeOptionSource {
	return &fakeOptionSource{lists: map[string][]predicate.Option{}, status: map[string]predicate.OptionStatus{}}
}

func (f *fakeOptionSource) Options(ref string) ([]predicate.Option, predicate.OptionStatus) {
	if st, ok := f.status[ref]; ok {
		return f.lists[ref], st
	}
	return nil, predicate.OptionAbsent
}

func (f *fakeOptionSource) Poll() []string {
	out := f.pending
	f.pending = nil
	return out
}

func (f *fakeOptionSource) setReady(ref string, vals ...string) {
	opts := make([]predicate.Option, len(vals))
	for i, v := range vals {
		opts[i] = predicate.Option{Value: v, Label: v}
	}
	f.lists[ref] = opts
	f.status[ref] = predicate.OptionReady
	f.pending = append(f.pending, ref)
}

func (f *fakeOptionSource) setWarming(ref string) {
	f.status[ref] = predicate.OptionWarming
	f.pending = append(f.pending, ref)
}

// While the source is Warming the leaf edits free text: no error, no
// upgrade, SyncOptions is a no-op.
func TestConditionOptionsWarmingIsFreeText(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "plugin", Label: "Plugin", Kind: predicate.KindText},
	})
	src := newFakeOptionSource()
	src.setWarming("plugin")
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "plugin", Val: "whatever"})
	c.SetOptionSource(src)
	if got := c.Problem(); got != ConditionOK {
		t.Fatalf("warming problem = %v, want OK", got)
	}
	if c.SyncOptions() {
		t.Error("SyncOptions with no ready list must report nothing rebuilt")
	}
}

// When the list lands, SyncOptions rebuilds the value segment around the
// stored value: the leaf is unchanged, but an off-list value now errors.
func TestConditionOptionsArrivalClosesDomain(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "metric", Label: "Metric", Kind: predicate.KindChoice},
	})
	src := newFakeOptionSource()
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "metric", Val: "cpu"})
	c.SetOptionSource(src)
	before := c.Node().Canonical()

	src.setReady("metric", "cpu", "rss")
	if !c.SyncOptions() {
		t.Fatal("SyncOptions must report the upgrade")
	}
	if got := c.Node().Canonical(); got != before {
		t.Errorf("node changed across sync: %q -> %q", before, got)
	}
	if got := c.Problem(); got != ConditionOK {
		t.Errorf("on-list value problem = %v, want OK", got)
	}
	c.SetNode(predicate.Node{Op: predicate.OpEq, Ref: "metric", Val: "bogus"})
	if got := c.Problem(); got != ConditionNotAnOption {
		t.Errorf("off-list value problem = %v, want NotAnOption", got)
	}
	if c.SyncOptions() {
		t.Error("second SyncOptions with an unchanged list must be a no-op")
	}
}

// Typed text carries into the upgraded control: arrival must not eat a
// half-typed value the list happens to contain.
func TestConditionOptionsArrivalCarriesText(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "plugin", Label: "Plugin", Kind: predicate.KindText},
	})
	src := newFakeOptionSource()
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "plugin", Val: "git"})
	c.SetOptionSource(src)
	src.setReady("plugin", "git", "wiki", "mci")
	if !c.SyncOptions() {
		t.Fatal("SyncOptions must report the upgrade")
	}
	if got := c.Node(); got.Val != "git" {
		t.Errorf("value after sync = %v, want git carried over", got.Val)
	}
}

// Overflow and Absent never upgrade: a high-cardinality column stays free
// text, and an arbitrary value stays valid.
func TestConditionOptionsOverflowStaysFreeText(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "trace", Label: "Trace", Kind: predicate.KindText},
	})
	src := newFakeOptionSource()
	src.status["trace"] = predicate.OptionOverflow
	src.pending = append(src.pending, "trace")
	c := NewCondition("c", schema, predicate.Node{Op: predicate.OpEq, Ref: "trace", Val: "abc-123"})
	c.SetOptionSource(src)
	if c.SyncOptions() {
		t.Error("overflow must not rebuild the value segment")
	}
	if got := c.Problem(); got != ConditionOK {
		t.Errorf("overflow problem = %v, want OK", got)
	}
}

// A nil schema still takes suggestions: the kind stays Text (free text,
// never an error), but the landed list is offered.
func TestConditionOptionsNilSchemaTakesSuggestions(t *testing.T) {
	installCardTheme(t)
	src := newFakeOptionSource()
	c := NewCondition("c", nil, predicate.Node{Op: predicate.OpEq, Ref: "plugin", Val: "anything"})
	c.SetOptionSource(src)
	src.setReady("plugin", "git", "wiki")
	if !c.SyncOptions() {
		t.Fatal("SyncOptions must report the upgrade")
	}
	if got := c.Problem(); got != ConditionOK {
		t.Errorf("nil-schema suggestion problem = %v, want OK", got)
	}
	if got := c.Node(); got.Val != "anything" {
		t.Errorf("value after sync = %v, want it carried", got.Val)
	}
}

// The source's Poll names exactly the refs that changed, once each.
func TestOptionSourcePollDrains(t *testing.T) {
	src := newFakeOptionSource()
	src.setReady("a", "1")
	src.setWarming("b")
	if got := src.Poll(); len(got) != 2 {
		t.Fatalf("poll = %v, want both changed refs", got)
	}
	if got := src.Poll(); len(got) != 0 {
		t.Fatalf("second poll = %v, want drained", got)
	}
}

func choiceSourceSchema() predicate.Schema {
	return predicate.SliceSchema([]predicate.Field{
		{Ref: "plugin", Label: "Plugin", Kind: predicate.KindChoice},
		{Ref: "count", Label: "Count", Kind: predicate.KindNumber},
	})
}

func pluginPickerSource() []ValueSource {
	return []ValueSource{{Widget: "pluginPicker", Field: "value", Label: "Plugin picker"}}
}

func treeNameSource() []ValueSource {
	return []ValueSource{
		{Widget: "Tree1", Field: "selectedRow", Label: "Tree1 SelectedRowKey"},
		{Widget: "Tree1", Field: "selectedRow", Column: "name", Label: "Tree1 selectedRow name"},
	}
}

// A column-pinned pick stores the triple; seeding it selects the same
// entry back.
func TestConditionValueSourceColumnRoundTrip(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", choiceSourceSchema(), predicate.Node{Op: predicate.OpEq, Ref: "plugin"})
	c.SetValueSources(treeNameSource())
	kids := c.shell.Children()
	if len(kids) == 0 {
		t.Fatal("no segments to pick from")
	}
	cb, ok := kids[len(kids)-1].(*ComboBox)
	if !ok {
		t.Fatalf("value segment is %T, want the value combo", kids[len(kids)-1])
	}
	cb.commitIndex(1)
	w, f, col, ok := valueRefOf(c.Node().Val)
	if !ok || w != "Tree1" || f != "selectedRow" || col != "name" {
		t.Fatalf("node val = %#v, want the column triple", c.Node().Val)
	}
	if got := c.Problem(); got != ConditionOK {
		t.Fatalf("driven problem = %v, want OK", got)
	}
}

// A picked widget output stores {"widget","field"} as the leaf value: the
// host resolves it, so the editor never faults it and Complete holds.
func TestConditionValueSourcePickStoresRef(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", choiceSourceSchema(), predicate.Node{Op: predicate.OpEq, Ref: "plugin"})
	c.SetValueSources(pluginPickerSource())
	kids := c.shell.Children()
	if len(kids) == 0 {
		t.Fatal("no segments to pick from")
	}
	cb, ok := kids[len(kids)-1].(*ComboBox)
	if !ok {
		t.Fatalf("value segment is %T, want the value combo", kids[len(kids)-1])
	}
	cb.commitIndex(0)
	w, f, col, ok := valueRefOf(c.Node().Val)
	if !ok || w != "pluginPicker" || f != "value" || col != "" {
		t.Fatalf("node val = %#v, want the widget ref stored", c.Node().Val)
	}
	if got := c.Problem(); got != ConditionOK {
		t.Fatalf("driven problem = %v, want OK", got)
	}
	if !c.Complete() {
		t.Fatal("driven leaf must be complete")
	}
}

// Sources are offered only for text-like scalar comparisons: set operators
// keep their const member lists, numbers keep their typed editor.
func TestConditionValueSourcesOfferedScope(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("c", choiceSourceSchema(), predicate.Node{Op: predicate.OpEq, Ref: "plugin"})
	c.SetValueSources(pluginPickerSource())
	if len(c.offeredValueSources()) != 1 {
		t.Error("eq on Choice must offer the source")
	}
	c.SetNode(predicate.Node{Op: predicate.OpIn, Ref: "plugin", Val: []string{"a"}})
	if len(c.offeredValueSources()) != 0 {
		t.Error("is-any-of must not offer a scalar source")
	}
	c.SetNode(predicate.Node{Op: predicate.OpGt, Ref: "count", Val: "3"})
	if len(c.offeredValueSources()) != 0 {
		t.Error("numbers must not offer a string source")
	}
}
