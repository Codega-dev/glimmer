package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestComboBoxErrorForwardersReachTheTrigger: SetErrorText / SetError show on
// Trigger(); getters read back.
func TestComboBoxErrorForwardersReachTheTrigger(t *testing.T) {
	c := NewComboBox("c", nil)
	c.SetErrorText("bad choice")
	if got := c.Trigger().ErrorText(); got != "bad choice" {
		t.Errorf("Trigger().ErrorText() = %q, want %q", got, "bad choice")
	}
	if got := c.ErrorText(); got != "bad choice" {
		t.Errorf("ErrorText() = %q, want %q", got, "bad choice")
	}
	c.SetError(true)
	if !c.Trigger().Error() {
		t.Error("Trigger().Error() = false after SetError(true)")
	}
	if !c.Error() {
		t.Error("Error() = false after SetError(true)")
	}
}

// catalogField finds base's field name across Fields, Features and Style.
func catalogField(t *testing.T, base, name string) catalog.FieldSpec {
	t.Helper()
	w, ok := catalog.Get(base)
	if !ok {
		t.Fatalf("catalog has no widget %q", base)
	}
	for _, fs := range w.AllFields() {
		if fs.Name == name {
			return fs
		}
	}
	t.Fatalf("catalog widget %q has no field %q", base, name)
	return catalog.FieldSpec{}
}

// catalogHasField reports whether base registers name.
func catalogHasField(base, name string) bool {
	w, ok := catalog.Get(base)
	if !ok {
		return false
	}
	for _, fs := range w.AllFields() {
		if fs.Name == name {
			return true
		}
	}
	return false
}

// TestCatalogErrorEntriesAreNamedLikeTheirSetters: TextInput, ComboBox and
// NumberInput each carry a field named Error (none named HasError), and Set
// then Get round-trips.
func TestCatalogErrorEntriesAreNamedLikeTheirSetters(t *testing.T) {
	for _, base := range []string{"TextInput", "ComboBox", "NumberInput"} {
		if catalogHasField(base, "HasError") {
			t.Errorf("%s catalog still names a field HasError", base)
		}
		fs := catalogField(t, base, "Error")
		switch base {
		case "TextInput":
			ti := NewTextInput("e")
			fs.Set(ti, true)
			if got := fs.Get(ti); got != true {
				t.Errorf("TextInput Error round-trip = %v, want true", got)
			}
		case "ComboBox":
			c := NewComboBox("e", nil)
			fs.Set(c, true)
			if got := fs.Get(c); got != true {
				t.Errorf("ComboBox Error round-trip = %v, want true", got)
			}
		case "NumberInput":
			n := NewNumberInput("e")
			fs.Set(n, true)
			if got := fs.Get(n); got != true {
				t.Errorf("NumberInput Error round-trip = %v, want true", got)
			}
		}
	}
}

// TestButtonCatalogNamesTheEndIconField: catalog field EndIconName exists,
// EndIcon does not, and setting it sets Label.EndIconName.
func TestButtonCatalogNamesTheEndIconField(t *testing.T) {
	if catalogHasField("Button", "EndIcon") {
		t.Error("Button catalog still names a field EndIcon")
	}
	fs := catalogField(t, "Button", "EndIconName")
	b := NewButton("b", "")
	fs.Set(b, "expand_more")
	if got := fs.Get(b); got != "expand_more" {
		t.Errorf("EndIconName round-trip = %v, want expand_more", got)
	}
	if b.Label.EndIconName != "expand_more" {
		t.Errorf("Label.EndIconName = %q, want expand_more", b.Label.EndIconName)
	}
}

// TestTextInputCatalogExposesCounterFields: MaxLength and ShowCounter exist
// and Set changes the widget.
func TestTextInputCatalogExposesCounterFields(t *testing.T) {
	max := catalogField(t, "TextInput", "MaxLength")
	cntr := catalogField(t, "TextInput", "ShowCounter")
	ti := NewTextInput("t")
	max.Set(ti, 10)
	if ti.MaxLength != 10 {
		t.Errorf("MaxLength = %d, want 10", ti.MaxLength)
	}
	if got := max.Get(ti); got != 10 {
		t.Errorf("MaxLength Get = %v, want 10", got)
	}
	cntr.Set(ti, true)
	if !ti.ShowCounter {
		t.Error("ShowCounter = false after Set(true)")
	}
	if got := cntr.Get(ti); got != true {
		t.Errorf("ShowCounter Get = %v, want true", got)
	}
}

// TestIconDropdownTooltipReachesTheTrigger: SetTooltip("Align") makes the
// trigger button's Tooltip "Align"; catalog field present.
func TestIconDropdownTooltipReachesTheTrigger(t *testing.T) {
	d := NewIconDropdown("d")
	d.SetTooltip("Align")
	if d.button.Tooltip != "Align" {
		t.Errorf("trigger Tooltip = %q, want Align", d.button.Tooltip)
	}
	if got := d.Tooltip(); got != "Align" {
		t.Errorf("Tooltip() = %q, want Align", got)
	}
	fs := catalogField(t, "IconDropdown", "Tooltip")
	fs.Set(d, "Bold")
	if d.Tooltip() != "Bold" {
		t.Errorf("catalog Tooltip Set then Tooltip() = %q, want Bold", d.Tooltip())
	}
}

// TestTreeCatalogExposesPageLimit: the Features entry exists; the Paginated
// variant's InspectorFields contain PageLimit.
func TestTreeCatalogExposesPageLimit(t *testing.T) {
	fs := catalogField(t, "Tree", "PageLimit")
	tt := NewTree("tt")
	fs.Set(tt, 25)
	if tt.PageLimit != 25 {
		t.Errorf("PageLimit = %d, want 25", tt.PageLimit)
	}
	if got := fs.Get(tt); got != 25 {
		t.Errorf("PageLimit Get = %v, want 25", got)
	}
	v, ok := catalog.LookupVariant("Tree", "Paginated")
	if !ok {
		t.Fatal("Tree variant Paginated not found")
	}
	found := false
	for _, f := range v.InspectorFields {
		if f == "PageLimit" {
			found = true
		}
	}
	if !found {
		t.Errorf("Paginated InspectorFields = %v, want it to contain PageLimit", v.InspectorFields)
	}
	ev, ok := catalog.LookupVariant("Tree", "Embedded")
	if !ok {
		t.Fatal("Tree variant Embedded not found")
	}
	found = false
	for _, f := range ev.InspectorFields {
		if f == "PageLimit" {
			found = true
		}
	}
	if !found {
		t.Errorf("Embedded InspectorFields = %v, want it to contain PageLimit", ev.InspectorFields)
	}
}
