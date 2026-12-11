package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestTreeRegistered(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree not registered")
	}
	inst, ok := w.New("t1").(*Tree)
	if !ok {
		t.Fatalf("Tree.New returned %T, want *Tree", w.New("t1"))
	}
	if inst.ID() != "t1" {
		t.Fatalf("Tree id: got %q, want t1", inst.ID())
	}
}

// Tree, Table, and List are now one catalog entry (the consolidated Tree)
// distinguished by the Variant field; a fresh palette drop defaults to the
// flat Table variant. There is no separate "Table" or "List" registration.
func TestTreeEntryDefaultsToTableVariant(t *testing.T) {
	if _, ok := catalog.Get("Table"); ok {
		t.Fatal("Table should no longer be a separate catalog entry (folded into Tree as a Variant)")
	}
	if _, ok := catalog.Get("List"); ok {
		t.Fatal("List should no longer be a separate catalog entry (folded into Tree as a Variant)")
	}
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree not registered")
	}
	inst := w.New("tbl").(*Tree)
	if inst.Variant() != TreeTable {
		t.Errorf("fresh drop Variant: got %v, want TreeTable", inst.Variant())
	}
	if !inst.SuppressHierarchy || !inst.HideRoot {
		t.Errorf("Table variant config not applied: SuppressHierarchy=%v HideRoot=%v", inst.SuppressHierarchy, inst.HideRoot)
	}
	if inst.Root() == nil {
		t.Error("Table variant did not initialise Root")
	}
}

// The Variant FieldSpec round-trips through SetVariant (not a raw field write),
// so reading it back reflects the applied variant config.
func TestTreeVariantFieldGetSetRoundTrip(t *testing.T) {
	w, _ := catalog.Get("Tree")
	inst := w.New("t").(*Tree)

	for _, spec := range w.AllFields() {
		if spec.Name != "Variant" {
			continue
		}
		spec.Set(inst, TreeGrid)
		if inst.Variant() != TreeGrid {
			t.Fatal("Set did not switch the underlying variant")
		}
		if inst.SuppressHierarchy {
			t.Error("TreeGrid variant should leave SuppressHierarchy false")
		}
		if spec.Get(inst) != TreeGrid {
			t.Fatalf("post-Set Get: got %v, want TreeGrid", spec.Get(inst))
		}
		spec.Set(inst, TreeList)
		if got := spec.Get(inst); got != TreeList {
			t.Fatalf("post-Set Get (List): got %v, want TreeList", got)
		}
		return
	}
	t.Fatal("Variant FieldSpec not found on Tree")
}
