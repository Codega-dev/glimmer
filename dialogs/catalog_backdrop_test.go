package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestDialogCatalogExposesBackdropFlags: both entries exist; Set writes
// HideBackdrop / BackdropBlur and Get reads them back.
func TestDialogCatalogExposesBackdropFlags(t *testing.T) {
	w, ok := catalog.Get("Dialog")
	if !ok {
		t.Fatal("catalog has no widget Dialog")
	}
	find := func(name string) catalog.FieldSpec {
		t.Helper()
		for _, fs := range w.AllFields() {
			if fs.Name == name {
				return fs
			}
		}
		t.Fatalf("Dialog catalog has no field %q", name)
		return catalog.FieldSpec{}
	}
	hide := find("HideBackdrop")
	blur := find("BackdropBlur")
	d := NewDialog("d")
	hide.Set(d, true)
	if !d.HideBackdrop {
		t.Error("HideBackdrop = false after Set(true)")
	}
	if got := hide.Get(d); got != true {
		t.Errorf("HideBackdrop Get = %v, want true", got)
	}
	blur.Set(d, true)
	if !d.BackdropBlur {
		t.Error("BackdropBlur = false after Set(true)")
	}
	if got := blur.Get(d); got != true {
		t.Errorf("BackdropBlur Get = %v, want true", got)
	}
}
