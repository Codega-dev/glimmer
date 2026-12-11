package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

// TestCheckboxCheckedOutput verifies the bindable checkedness: Checked follows
// SetChecked and a click on the box, and the catalog exposes it as the
// `checked` output.
func TestCheckboxCheckedOutput(t *testing.T) {
	installSelectionTheme(t)
	c := NewCheckbox("check", []string{"Apply discount"})
	if c.Checked() {
		t.Fatal("fresh Checkbox should report unchecked")
	}
	c.SetChecked(true)
	if !c.Checked() {
		t.Fatal("Checked() should follow SetChecked(true)")
	}
	c.SetChecked(false)
	if c.Checked() {
		t.Fatal("Checked() should follow SetChecked(false)")
	}

	// A click on the box toggles the first option through the same path a
	// user press takes.
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	clickListOption(t, c.SelectableList, 0)
	if !c.Checked() {
		t.Fatal("click on the box should check it")
	}
	clickListOption(t, c.SelectableList, 0)
	if c.Checked() {
		t.Fatal("second click should uncheck it")
	}

	w, ok := catalog.Get("Checkbox")
	if !ok {
		t.Fatal(`catalog has no widget "Checkbox"`)
	}
	for _, o := range w.Outputs {
		if o.Field == "checked" {
			if o.Type != "bool" || o.Accessor != "Checked" || o.Subscribe != "SubscribeChanged" || o.EventArg != "[]int" {
				t.Fatalf("Checkbox checked output = %+v, want {checked bool Checked SubscribeChanged []int}", o)
			}
			return
		}
	}
	t.Fatal(`Checkbox catalog entry should declare the {checked bool Checked SubscribeChanged []int} output`)
}

// TestRadioButtonValueOutput verifies Value reports the selected option's
// text and the catalog exposes it as the `value` output with a Changed signal.
func TestRadioButtonValueOutput(t *testing.T) {
	installSelectionTheme(t)
	r := NewRadioButton("r", []string{"small", "large"})
	if got := r.Value(); got != "" {
		t.Fatalf("fresh RadioButton Value() = %q, want empty", got)
	}
	r.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	var ev RadioChangeEvent
	unsub := r.SubscribeChanged(func(e RadioChangeEvent) { ev = e })
	defer unsub()
	clickListOption(t, r.SelectableList, 1)
	if got := r.Value(); got != "large" {
		t.Fatalf("after clicking option 1, Value() = %q, want %q", got, "large")
	}
	if ev.Value != "large" || ev.Index != 1 {
		t.Fatalf("Changed event = %+v, want {Index:1 Value:large}", ev)
	}

	w, ok := catalog.Get("RadioButton")
	if !ok {
		t.Fatal(`catalog has no widget "RadioButton"`)
	}
	foundSignal := false
	for _, s := range w.Signals {
		if s.Name == "Changed" && s.ParamType == "RadioChangeEvent" {
			foundSignal = true
		}
	}
	if !foundSignal {
		t.Fatal(`RadioButton catalog entry should declare the Changed signal (RadioChangeEvent)`)
	}
	for _, o := range w.Outputs {
		if o.Field == "value" {
			if o.Type != "string" || o.Accessor != "Value" || o.Subscribe != "SubscribeChanged" || o.EventArg != "RadioChangeEvent" {
				t.Fatalf("RadioButton value output = %+v, want {value string Value SubscribeChanged RadioChangeEvent}", o)
			}
			return
		}
	}
	t.Fatal(`RadioButton catalog entry should declare the {value string Value SubscribeChanged RadioChangeEvent} output`)
}

// TestSliderValueOutput verifies Value follows SetValue and the catalog
// exposes it as the `value` output with a Changed signal.
func TestSliderValueOutput(t *testing.T) {
	installSelectionTheme(t)
	s := NewSlider("s")
	var got float64
	unsub := s.SubscribeChanged(func(v float64) { got = v })
	defer unsub()
	s.SetValue(0.5)
	if s.Value() != 0.5 {
		t.Fatalf("Value() = %v after SetValue(0.5), want 0.5", s.Value())
	}
	if got != 0.5 {
		t.Fatalf("Changed fired %v, want 0.5", got)
	}

	w, ok := catalog.Get("Slider")
	if !ok {
		t.Fatal(`catalog has no widget "Slider"`)
	}
	foundSignal := false
	for _, s := range w.Signals {
		if s.Name == "Changed" && s.ParamType == "float64" {
			foundSignal = true
		}
	}
	if !foundSignal {
		t.Fatal(`Slider catalog entry should declare the Changed signal (float64)`)
	}
	for _, o := range w.Outputs {
		if o.Field == "value" {
			if o.Type != "float64" || o.Accessor != "Value" || o.Subscribe != "SubscribeChanged" || o.EventArg != "float64" {
				t.Fatalf("Slider value output = %+v, want {value float64 Value SubscribeChanged float64}", o)
			}
			return
		}
	}
	t.Fatal(`Slider catalog entry should declare the {value float64 Value SubscribeChanged float64} output`)
}
