package inputs

import (
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestComboBoxStyleAccessorsRoundTrip pins the four style accessor pairs:
// each setter followed by its getter returns the value.
func TestComboBoxStyleAccessorsRoundTrip(t *testing.T) {
	applyDefaultTheme(t)
	cb := NewComboBox("cb777", []string{"a", "b"})

	fill := theme.ColorValueForColor(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	cb.SetFill(fill)
	if got := cb.Fill(); got != fill {
		t.Errorf("Fill() = %v, want %v", got, fill)
	}
	text := theme.ColorValueForColor(color.RGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xff})
	cb.SetTextColor(text)
	if got := cb.TextColor(); got != text {
		t.Errorf("TextColor() = %v, want %v", got, text)
	}
	border := theme.ColorValueForColor(color.RGBA{R: 0x77, G: 0x88, B: 0x99, A: 0xff})
	cb.SetBorderColor(border)
	if got := cb.BorderColor(); got != border {
		t.Errorf("BorderColor() = %v, want %v", got, border)
	}
	width := theme.DimValue{Literal: 3}
	cb.SetBorderWidth(width)
	if got := cb.BorderWidth(); got != width {
		t.Errorf("BorderWidth() = %v, want %v", got, width)
	}
}

// TestComboBoxStyleCatalogAgrees pins that the catalog's Get and Set for the
// four style fields agree with the accessors.
func TestComboBoxStyleCatalogAgrees(t *testing.T) {
	applyDefaultTheme(t)
	w, ok := catalog.Get("ComboBox")
	if !ok {
		t.Fatal("ComboBox not registered")
	}
	for _, tc := range []struct {
		name string
		set  func(cb *ComboBox, v any)
		get  func(cb *ComboBox) any
		val  any
	}{
		{"Fill", func(cb *ComboBox, v any) { cb.SetFill(v.(theme.ColorValue)) }, func(cb *ComboBox) any { return cb.Fill() }, theme.ColorValueForColor(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})},
		{"TextColor", func(cb *ComboBox, v any) { cb.SetTextColor(v.(theme.ColorValue)) }, func(cb *ComboBox) any { return cb.TextColor() }, theme.ColorValueForColor(color.RGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xff})},
		{"BorderColor", func(cb *ComboBox, v any) { cb.SetBorderColor(v.(theme.ColorValue)) }, func(cb *ComboBox) any { return cb.BorderColor() }, theme.ColorValueForColor(color.RGBA{R: 0x77, G: 0x88, B: 0x99, A: 0xff})},
		{"BorderWidth", func(cb *ComboBox, v any) { cb.SetBorderWidth(v.(theme.DimValue)) }, func(cb *ComboBox) any { return cb.BorderWidth() }, theme.DimValue{Literal: 3}},
	} {
		spec, ok := w.LookupField(tc.name)
		if !ok {
			t.Fatalf("%s: catalog has no field", tc.name)
		}
		inst := w.New("cb777-" + tc.name).(*ComboBox)
		tc.set(inst, tc.val)
		if got := spec.Get(inst); got != tc.val {
			t.Errorf("%s: catalog Get after accessor Set = %v, want %v", tc.name, got, tc.val)
		}
		inst2 := w.New("cb777b-" + tc.name).(*ComboBox)
		spec.Set(inst2, tc.val)
		if got := tc.get(inst2); got != tc.val {
			t.Errorf("%s: accessor Get after catalog Set = %v, want %v", tc.name, got, tc.val)
		}
	}
}

// TestComboBoxFillChangesDrawnTriggerFill pins that setting Fill on a ComboBox
// changes the drawn trigger fill: the authored color appears in the render.
func TestComboBoxFillChangesDrawnTriggerFill(t *testing.T) {
	applyDefaultTheme(t)
	fill := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	cb := NewComboBox("cb777draw", []string{"Alpha", "Beta"})
	sz := cb.Measure(render.Constraints{})
	cb.Layout(render.Rect{W: sz.W, H: sz.H})
	has := func() bool {
		s := canvas.NewCPUSurface(sz.W, sz.H)
		s.FillRect(image.Rect(0, 0, sz.W, sz.H), color.RGBA{})
		cb.Draw(s)
		img := s.Image()
		for y := 0; y < sz.H; y++ {
			for x := 0; x < sz.W; x++ {
				if img.RGBAAt(x, y) == fill {
					return true
				}
			}
		}
		return false
	}
	if has() {
		t.Fatal("fill color already present before SetFill")
	}
	cb.SetFill(theme.ColorValueForColor(fill))
	cb.Layout(render.Rect{W: sz.W, H: sz.H})
	if !has() {
		t.Error("authored fill color not found in the drawn trigger after SetFill")
	}
	if got := cb.Fill(); got != theme.ColorValueForColor(fill) {
		t.Errorf("Fill() = %v, want the authored fill", got)
	}
}

// TestChipInputErrorTextAuthored pins ErrorText: the setter followed by the
// getter returns the value, a refused entry's message never leaks through,
// and the catalog agrees with the accessors.
func TestChipInputErrorTextAuthored(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci777")
	c.SetErrorText("Pick something")
	if got := c.ErrorText(); got != "Pick something" {
		t.Fatalf("ErrorText() = %q, want the authored text", got)
	}
	c.SetValidator(func(string) error { return errors.New("Not an address") })
	c.entry.SetText("bad")
	c.commit()
	if got := c.ErrorText(); got != "Pick something" {
		t.Errorf("ErrorText() during refusal = %q, want the authored text, never the refusal", got)
	}
	if got := c.field.ErrorText(); got == "Pick something" {
		t.Errorf("frame should show the refusal while refused, got authored %q", got)
	}

	w, ok := catalog.Get("ChipInput")
	if !ok {
		t.Fatal("ChipInput not registered")
	}
	spec, ok := w.LookupField("ErrorText")
	if !ok {
		t.Fatal("ChipInput catalog has no ErrorText")
	}
	inst := w.New("ci777cat").(*ChipInput)
	inst.SetErrorText("authored")
	if got := spec.Get(inst); got != "authored" {
		t.Errorf("catalog Get after accessor Set = %q, want authored", got)
	}
	inst2 := w.New("ci777cat2").(*ChipInput)
	spec.Set(inst2, "via catalog")
	if got := inst2.ErrorText(); got != "via catalog" {
		t.Errorf("accessor Get after catalog Set = %q, want via catalog", got)
	}
}

// TestSpaceFieldSizeAccessors pins Size/SetSize: the setter reaches both parts
// and the getter returns the value, and the catalog agrees with the accessors.
func TestSpaceFieldSizeAccessors(t *testing.T) {
	applyDefaultTheme(t)
	f := NewSpaceField("sf777")
	f.SetSize(theme.TextInputSizeSmall)
	if got := f.Size(); got != theme.TextInputSizeSmall {
		t.Fatalf("Size() = %v, want Small", got)
	}
	combo := core.FindByID(f, "sf777_combo").(*ComboBox)
	num := core.FindByID(f, "sf777_px").(*NumberInput)
	if combo.Size() != theme.TextInputSizeSmall || num.Size() != theme.TextInputSizeSmall {
		t.Errorf("parts: combo %v num %v, want Small for both", combo.Size(), num.Size())
	}

	w, ok := catalog.Get("SpaceField")
	if !ok {
		t.Fatal("SpaceField not registered")
	}
	spec, ok := w.LookupField("Size")
	if !ok {
		t.Fatal("SpaceField catalog has no Size")
	}
	inst := w.New("sf777cat").(*SpaceField)
	inst.SetSize(theme.TextInputSizeLarge)
	if got := spec.Get(inst); got != theme.TextInputSizeLarge {
		t.Errorf("catalog Get after accessor Set = %v, want Large", got)
	}
	inst2 := w.New("sf777cat2").(*SpaceField)
	spec.Set(inst2, theme.TextInputSizeSmall)
	if got := inst2.Size(); got != theme.TextInputSizeSmall {
		t.Errorf("accessor Get after catalog Set = %v, want Small", got)
	}
}
