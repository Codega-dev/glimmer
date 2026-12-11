package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSegmentedFieldChromeAccessors covers the shared field API of
// DateField, TimeField and DateTimeField — label, helper and error text,
// error, required, enabled, read-only, variant and size, all read from the
// frame: each Set updates what the matching Get reports, and a disabled
// field is no focus stop and still ignores a click.
func TestSegmentedFieldChromeAccessors(t *testing.T) {
	segs := map[string]*segmentedField{
		"DateField":     NewDateField("d").segmentedField,
		"TimeField":     NewTimeField("t").segmentedField,
		"DateTimeField": NewDateTimeField("dt").segmentedField,
	}
	for name, seg := range segs {
		t.Run(name, func(t *testing.T) {
			seg.SetLabel("Ship date")
			if got := seg.Label(); got != "Ship date" {
				t.Errorf("Label() = %q; want %q", got, "Ship date")
			}
			seg.SetHelperText("Pick a day")
			if got := seg.HelperText(); got != "Pick a day" {
				t.Errorf("HelperText() = %q; want %q", got, "Pick a day")
			}
			seg.SetRequired(true)
			if !seg.Required() {
				t.Error("Required() = false after SetRequired(true)")
			}
			seg.SetRequired(false)
			if seg.Required() {
				t.Error("Required() = true after SetRequired(false)")
			}
			seg.SetErrorText("Too early")
			seg.SetError(true)
			if !seg.Error() || seg.ErrorText() != "Too early" {
				t.Errorf("Error() = %v, ErrorText() = %q; want true, %q", seg.Error(), seg.ErrorText(), "Too early")
			}
			if !seg.frame.Error() || seg.frame.ErrorText() != "Too early" {
				t.Error("SetError / SetErrorText did not reach the frame")
			}
			seg.SetError(false)
			seg.SetReadOnly(true)
			if !seg.ReadOnly() || !seg.frame.ReadOnly {
				t.Error("ReadOnly() = false after SetReadOnly(true)")
			}
			seg.SetReadOnly(false)
			seg.SetVariant(theme.TextInputFilled)
			if seg.Variant() != theme.TextInputFilled || seg.frame.Variant() != theme.TextInputFilled {
				t.Errorf("Variant() = %v after SetVariant(Filled)", seg.Variant())
			}
			seg.SetVariant(theme.TextInputOutlined)
			seg.SetSize(theme.TextInputSizeLarge)
			if seg.Size() != theme.TextInputSizeLarge || seg.frame.Size() != theme.TextInputSizeLarge {
				t.Errorf("Size() = %v after SetSize(Large)", seg.Size())
			}
			seg.SetSize(theme.TextInputSizeMedium)
			if !seg.Enabled() {
				t.Error("Enabled() = false on a new field")
			}
			seg.SetEnabled(false)
			if seg.Enabled() || seg.frame.Enabled {
				t.Error("Enabled() = true after SetEnabled(false)")
			}
			if seg.Focusable {
				t.Error("a disabled field is still a focus stop")
			}
			// A disabled field ignores pointer input: no focus move,
			// no handled click.
			ev := &core.MouseEvent{
				Button: core.MouseButtonLeft,
				Pos:    render.Point{X: 100, Y: 20},
			}
			seg.handleMouseDown(ev)
			if ev.Handled {
				t.Error("disabled field handled a click; want it ignored")
			}
			if seg.focused != -1 {
				t.Errorf("disabled click moved focus to %d; want -1", seg.focused)
			}
			seg.SetEnabled(true)
			if !seg.Enabled() || !seg.Focusable {
				t.Error("SetEnabled(true) did not restore the enabled focus stop")
			}
		})
	}
}

// TestSegmentedCatalogEntriesUseTheAccessors drives the catalog Label,
// HelperText, Required and Enabled entries for the three field types
// and reads the result back through the widget accessors, so the
// inspector and the saved schema reach the same state the file sees.
func TestSegmentedCatalogEntriesUseTheAccessors(t *testing.T) {
	for _, base := range []string{"DateField", "TimeField", "DateTimeField"} {
		spec, ok := catalog.Get(base)
		if !ok {
			t.Fatalf("%s: not in the catalog", base)
		}
		w := spec.New(base + "-acc")
		seg := segmentedOf(w)
		if seg == nil {
			t.Fatalf("%s: segmentedOf returned nil", base)
		}

		label, ok := spec.LookupField("Label")
		if !ok {
			t.Fatalf("%s: Label entry missing", base)
		}
		label.Set(w, "Ship date")
		if got := label.Get(w); got != "Ship date" {
			t.Errorf("%s Label entry Get = %v; want %q", base, got, "Ship date")
		}
		if got := seg.Label(); got != "Ship date" {
			t.Errorf("%s widget Label() = %q; want %q", base, got, "Ship date")
		}

		helper, ok := spec.LookupField("HelperText")
		if !ok {
			t.Fatalf("%s: HelperText entry missing", base)
		}
		helper.Set(w, "Pick a day")
		if got := helper.Get(w); got != "Pick a day" {
			t.Errorf("%s HelperText entry Get = %v; want %q", base, got, "Pick a day")
		}
		if got := seg.HelperText(); got != "Pick a day" {
			t.Errorf("%s widget HelperText() = %q; want %q", base, got, "Pick a day")
		}

		required, ok := spec.LookupField("Required")
		if !ok {
			t.Fatalf("%s: Required entry missing", base)
		}
		required.Set(w, true)
		if got := required.Get(w); got != true {
			t.Errorf("%s Required entry Get = %v; want true", base, got)
		}
		if !seg.Required() {
			t.Errorf("%s widget Required() = false after catalog Set(true)", base)
		}

		enabled, ok := spec.LookupField("Enabled")
		if !ok {
			t.Fatalf("%s: Enabled entry missing", base)
		}
		enabled.Set(w, false)
		if got := enabled.Get(w); got != false {
			t.Errorf("%s Enabled entry Get = %v; want false", base, got)
		}
		if seg.Enabled() {
			t.Errorf("%s widget Enabled() = true after catalog Set(false)", base)
		}
		if seg.Focusable {
			t.Errorf("%s: catalog Enabled=false left the field a focus stop", base)
		}
	}
}
