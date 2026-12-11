package dock

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestDockAreaStandardVariantApplies(t *testing.T) {
	v, ok := catalog.LookupVariant("DockArea", "Standard")
	if !ok || !v.BuiltIn {
		t.Fatalf("Standard: registered=%v builtin=%v", ok, v.BuiltIn)
	}
	if err := catalog.ApplyVariant(NewDockArea("d"), "DockArea", "Standard"); err != nil {
		t.Fatal(err)
	}
}
