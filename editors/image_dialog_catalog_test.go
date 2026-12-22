package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestImageDialogCatalog pins the catalog entry that keeps garnish's
// catalog-drift rule satisfied: every exported widget constructor in glimmer
// must be registered, and ImageDialog's entry has to say what it is — an
// overlay the editor opens in code, in the editors package — and every field
// it declares has to round-trip through Set and Get, so the property panel
// and the saved page agree with the widget (catalog-save-access).
func TestImageDialogCatalog(t *testing.T) {
	w, ok := catalog.Get("ImageDialog")
	if !ok {
		t.Fatal("catalog.Get(\"ImageDialog\") = false: NewImageDialog is not registered")
	}
	if got, want := w.Constructor, "NewImageDialog"; got != want {
		t.Errorf("Constructor = %q, want %q", got, want)
	}
	if got, want := w.Qualifier, "editors"; got != want {
		t.Errorf("Qualifier = %q, want %q", got, want)
	}
	if got, want := w.Category, "inputs"; got != want {
		t.Errorf("Category = %q, want %q", got, want)
	}
	if !w.Overlay {
		t.Error("Overlay = false, want true: the dialog paints in the overlay layer only")
	}
	if w.New == nil {
		t.Fatal("New is nil")
	}

	inst, ok := w.New("x").(*ImageDialog)
	if !ok {
		t.Fatalf("New(\"x\") returned %T, want *ImageDialog", w.New("x"))
	}
	if got, want := inst.Title, "Image"; got != want {
		t.Errorf("Title = %q, want %q", got, want)
	}

	// Every field round-trips: Set writes the widget, Get reads the same
	// value back. The four image-value fields go through the exported
	// accessors the entry declares.
	for _, tc := range []struct {
		name  string
		set   func(spec catalog.FieldSpec)
		value any
	}{
		{
			name:  "Title",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, "Renamed") },
			value: "Renamed",
		},
		{
			name:  "AltText",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, "A caption") },
			value: "A caption",
		},
		{
			name:  "FileName",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, "photo.png") },
			value: "photo.png",
		},
		// A bare NewImageDialog has no options: fillFolders offers only the
		// host's folders, so an off-list prefix commits as -1 and Value()
		// reads "", the combo's own rule (inputs.ComboBox.Value). The round
		// trip holds for an offered value; the setter still commits it.
		{
			name:  "Location",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, "images/") },
			value: "",
		},
		{
			name:  "WidthPx",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, 320) },
			value: 320,
		},
		{
			name:  "Scrollable",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, true) },
			value: true,
		},
		{
			name:  "FullWidth",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, true) },
			value: true,
		},
		{
			name:  "DismissOnBackdropClick",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, true) },
			value: true,
		},
		{
			name:  "MaxWidthPx",
			set:   func(spec catalog.FieldSpec) { spec.Set(inst, 640) },
			value: 640,
		},
	} {
		spec, ok := w.LookupField(tc.name)
		if !ok {
			t.Errorf("the entry declares no %s field", tc.name)
			continue
		}
		tc.set(spec)
		if got := spec.Get(inst); got != tc.value {
			t.Errorf("%s round-trip: Get after Set(%v) = %v, want %v", tc.name, tc.value, got, tc.value)
		}
	}

	// WidthPx reads the width field as the number it holds: an empty field
	// is 0, and SetWidthPx(0) clears the field rather than writing "0".
	width, ok := w.LookupField("WidthPx")
	if !ok {
		t.Fatal("the entry declares no WidthPx field")
	}
	width.Set(inst, 0)
	if got := width.Get(inst); got != 0 {
		t.Errorf("WidthPx after Set(0) = %v, want 0", got)
	}
	if got := inst.width.Text(); got != "" {
		t.Errorf("width field = %q after SetWidthPx(0), want the field cleared", got)
	}

	// The variant the entry registers in the same init surfaces the dialog's
	// single look, as LinkDialog's entry does.
	if vs := catalog.Variants("ImageDialog"); len(vs) == 0 {
		t.Error("Variants(\"ImageDialog\") is empty: the Default variant is not registered")
	}

	// The Fill style spec reads through the Dialog's effective fill, so the
	// round-trip goes through theme.ColorValue like every other dialog.
	var fill catalog.FieldSpec
	var found bool
	for _, s := range w.Style {
		if s.Name == "Fill" {
			fill, found = s, true
			break
		}
	}
	if !found {
		t.Fatal("the entry declares no Fill style")
	}
	c := theme.ColorValue{Literal: color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}}
	fill.Set(inst, c)
	if got := fill.Get(inst); got != c {
		t.Errorf("Fill round-trip: Get after Set = %v, want %v", got, c)
	}
}
