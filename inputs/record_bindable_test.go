package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// Every form widget a record-scoped detail form is built from must declare a
// BindInput, or the designer's "Bind field" combo silently never renders for
// it and the scope reads as broken ("the record UX doesn't work — not all
// inputs have it"). The table pins each widget's input contract: operand name,
// the type a record column is coerced to, and the setter the generated
// bindRecords calls.
func TestFormWidgets_AreRecordBindable(t *testing.T) {
	want := map[string]struct{ field, typ, setter string }{
		"TextInput":   {"text", "string", "SetText"},
		"NumberInput": {"value", "float64", "SetValue"},
		"ButtonGroup": {"checked", "bool", "SetSwitchOn"},
		"Slider":      {"value", "float64", "SetValue"},
		"ComboBox":    {"value", "string", "SetValue"},
		"Checkbox":    {"checked", "bool", "SetChecked"},
		"Label":       {"text", "string", "SetText"},
	}
	for name, w := range want {
		e, ok := catalog.Get(name)
		if !ok {
			t.Errorf("%s: not in the catalog", name)
			continue
		}
		if len(e.Inputs) == 0 {
			t.Errorf("%s: no BindInput — its \"Bind field\" combo never renders", name)
			continue
		}
		in := e.Inputs[0]
		if in.Field != w.field || in.Type != w.typ || in.Setter != w.setter {
			t.Errorf("%s: BindInput = {%s %s %s}, want {%s %s %s}",
				name, in.Field, in.Type, in.Setter, w.field, w.typ, w.setter)
		}
	}
}

// The registered setters must really take a record column's value — proven by
// calling each through the type the catalog declares, so a renamed setter or
// changed signature fails here instead of in a page's generated bindRecords.
func TestRecordBindSetters_TakeTheDeclaredType(t *testing.T) {
	ni := NewNumberInput("n")
	ni.SetValue(41.5)
	if ni.Value() != 41.5 {
		t.Errorf("NumberInput.SetValue: value = %v, want 41.5", ni.Value())
	}

	bg := NewSwitchGroup("sw", "Off", "On")
	bg.SetSwitchOn(true)
	if !bg.SwitchOn() {
		t.Error("ButtonGroup.SetSwitchOn(true) did not check the On segment")
	}

	sl := NewSlider("sl")
	sl.Min, sl.Max = 0, 100
	sl.SetValue(62)
	if sl.Value() != 62 {
		t.Errorf("Slider.SetValue: value = %v, want 62", sl.Value())
	}

	cb := NewComboBox("c", []string{"low", "medium", "high"})
	cb.SetValue("high")
	if cb.Value() != "high" {
		t.Errorf("ComboBox.SetValue: value = %q, want %q", cb.Value(), "high")
	}
	if cb.Selected != 2 {
		t.Errorf("ComboBox.SetValue must select the matching option; Selected = %d, want 2", cb.Selected)
	}
}
