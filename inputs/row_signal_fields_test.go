package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// The row-level signals' projectable surface is a contract with downstream
// code emitters: a wire arg can thread string(v.Key), v.Label, or one
// v.Node.Record column instead of the whole RowActivated. The declarations
// must track the payload struct, so this test pins both halves — the catalog
// entries, and (at compile time, below) the fields they name.
func TestTreeRowSignals_DeclareProjectableFields(t *testing.T) {
	entry, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree is not registered")
	}
	// Every row-level signal delivering RowActivated must declare the same
	// surface — the set grows with the Tree's signal family, so pin by
	// payload type rather than by a name list. Activated must be among them.
	sawActivated := false
	for i := range entry.Signals {
		sig := &entry.Signals[i]
		if sig.ParamType != "RowActivated" {
			continue
		}
		name := sig.Name
		if name == "Activated" {
			sawActivated = true
		}
		if sig.Record != "Node.Record" {
			t.Errorf("%s.Record = %q, want Node.Record", name, sig.Record)
		}
		want := map[string]catalog.SignalField{
			"Key":   {Name: "Key", Type: "string", Cast: "string"},
			"Label": {Name: "Label", Type: "string"},
		}
		for _, f := range sig.Fields {
			w, ok := want[f.Name]
			if !ok {
				t.Errorf("%s declares unexpected field %q", name, f.Name)
				continue
			}
			if f != w {
				t.Errorf("%s field %s = %+v, want %+v", name, f.Name, f, w)
			}
			delete(want, f.Name)
		}
		for missing := range want {
			t.Errorf("%s does not declare field %q", name, missing)
		}
	}
	if !sawActivated {
		t.Error("no Activated signal with a RowActivated payload declared")
	}
}

// Compile-time half of the contract: the declared projections must be legal
// Go against the payload struct, exactly as an emitter renders them.
var _ = func() bool {
	var ev RowActivated
	var _ string = string(ev.Key)
	var _ string = ev.Label
	ev.Node = &TreeNode{}
	var _ map[string]any = ev.Node.Record
	return true
}
