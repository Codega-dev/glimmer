package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestLinkDialogIsRegistered pins the catalog entry that keeps garnish's
// catalog-drift rule satisfied: every exported widget constructor in glimmer
// must be registered, and LinkDialog's entry has to say what it is — an
// overlay the editor opens in code, in the editors package.
func TestLinkDialogIsRegistered(t *testing.T) {
	w, ok := catalog.Get("LinkDialog")
	if !ok {
		t.Fatal("catalog.Get(\"LinkDialog\") = false: NewLinkDialog is not registered")
	}
	if got, want := w.Constructor, "NewLinkDialog"; got != want {
		t.Errorf("Constructor = %q, want %q", got, want)
	}
	if got, want := w.Qualifier, "editors"; got != want {
		t.Errorf("Qualifier = %q, want %q", got, want)
	}
	if got, want := w.Category, "dialogs"; got != want {
		t.Errorf("Category = %q, want %q", got, want)
	}
	if !w.Overlay {
		t.Error("Overlay = false, want true: the dialog paints in the overlay layer only")
	}
	if w.New == nil {
		t.Fatal("New is nil")
	}

	inst, ok := w.New("x").(*LinkDialog)
	if !ok {
		t.Fatalf("New(\"x\") returned %T, want *LinkDialog", w.New("x"))
	}
	if got, want := inst.Title, "Insert link"; got != want {
		t.Errorf("Title = %q, want %q", got, want)
	}

	// The Title spec reads through the dialog the widget embeds, and its
	// Default is the constructor's title, not the Dialog's empty one.
	title, ok := w.LookupField("Title")
	if !ok {
		t.Fatal("the entry declares no Title field")
	}
	if got, want := title.Default, "Insert link"; got != want {
		t.Errorf("Title Default = %v, want %q", got, want)
	}
	if got, want := title.Get(inst), "Insert link"; got != want {
		t.Errorf("Title field reads %v, want %q", got, want)
	}
}
