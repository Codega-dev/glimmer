package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chipTestTheme installs the default test theme plus a real icon provider so
// chips with an IconName resolve (and paint) their leading glyph.
func chipTestTheme(t *testing.T) {
	t.Helper()
	applyDefaultTheme(t)
	theme.Active().Icons = material.Set
}

// chipAdorn lays cb out at its natural size and returns its chip adornment.
func chipAdorn(t *testing.T, cb *ComboBox) *comboChipAdornment {
	t.Helper()
	sz := cb.Measure(render.Constraints{})
	cb.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	adorn, ok := cb.input.StartAdornment.(*comboChipAdornment)
	if !ok {
		t.Fatalf("chip set — input.StartAdornment should be *comboChipAdornment, got %T", cb.input.StartAdornment)
	}
	return adorn
}

// TestComboChipAdornmentComposesChip verifies the strip is one small outlined
// Chip (not a hand-painted pill): its measured width equals that chip's, and
// its Draw paints no pixel outside the chip's bounds.
func TestComboChipAdornmentComposesChip(t *testing.T) {
	chipTestTheme(t)
	cb := NewComboBox("chipcompose", []string{"a", "b"})
	cb.Chips = []ComboChip{{IconName: "home", Text: "house"}}
	adorn := chipAdorn(t, cb)

	if len(adorn.chips) != 1 {
		t.Fatalf("want exactly 1 composed chip, got %d", len(adorn.chips))
	}
	c := adorn.chips[0]
	if c.ChipSize != ChipSizeSmall {
		t.Errorf("ChipSize = %v, want ChipSizeSmall", c.ChipSize)
	}
	if c.ChipVariant != ChipOutlined {
		t.Errorf("ChipVariant = %v, want ChipOutlined", c.ChipVariant)
	}
	if c.Clickable {
		t.Errorf("chip should not be Clickable (decoration must not swallow the click)")
	}
	if c.Deletable {
		t.Errorf("chip should not be Deletable")
	}
	for _, ch := range adorn.Children() {
		if _, isChip := ch.(*Chip); isChip {
			t.Errorf("chips must not be exposed through Children() (clicks must fall through to the trigger)")
		}
	}

	if got, want := adorn.Measure(render.Constraints{}).W, c.Measure(render.Constraints{}).W; got != want {
		t.Errorf("adornment width = %d, want the chip's %d", got, want)
	}

	// Isolated draw: the adornment laid out at the origin over a cleared
	// surface must ink only inside the chip's rect.
	asz := adorn.Measure(render.Constraints{})
	adorn.Layout(render.Rect{X: 0, Y: 0, W: asz.W, H: asz.H})
	cr := c.Bounds()
	ground := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	s := canvas.NewCPUSurface(asz.W, asz.H)
	s.FillRect(image.Rect(0, 0, asz.W, asz.H), ground)
	adorn.Draw(s)
	img := s.Image()
	minX, minY, maxX, maxY := asz.W, asz.H, -1, -1
	for y := 0; y < asz.H; y++ {
		for x := 0; x < asz.W; x++ {
			if img.RGBAAt(x, y) == ground {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < 0 {
		t.Fatalf("adornment painted nothing — the chip should ink its pill")
	}
	if minX < cr.X || minY < cr.Y || maxX >= cr.Right() || maxY >= cr.Bottom() {
		t.Errorf("inked box [%d,%d,%d,%d] escapes the chip rect %+v", minX, minY, maxX, maxY, cr)
	}
}

// TestComboChipRebuildOnlyOnChange verifies steady-state passes keep the same
// Chip pointers and a changed Chips slice replaces them.
func TestComboChipRebuildOnlyOnChange(t *testing.T) {
	chipTestTheme(t)
	cb := NewComboBox("chiprebuild", []string{"a"})
	cb.Chips = []ComboChip{{IconName: "home", Text: "house"}}
	adorn := chipAdorn(t, cb)
	if len(adorn.chips) != 1 {
		t.Fatalf("want 1 composed chip, got %d", len(adorn.chips))
	}
	first := adorn.chips[0]

	sz := cb.Measure(render.Constraints{})
	s := canvas.NewCPUSurface(sz.W, sz.H)
	for i := 0; i < 3; i++ {
		adorn.Measure(render.Constraints{})
		adorn.Layout(adorn.Bounds())
		adorn.Draw(s)
		if len(adorn.chips) != 1 || adorn.chips[0] != first {
			t.Fatalf("steady-state pass %d rebuilt the chips", i)
		}
	}

	cb.Chips = []ComboChip{{IconName: "home", Text: "home2"}}
	adorn.Measure(render.Constraints{})
	if len(adorn.chips) != 1 {
		t.Fatalf("want 1 rebuilt chip, got %d", len(adorn.chips))
	}
	if adorn.chips[0] == first {
		t.Fatalf("changed Chips should replace the Chip widgets")
	}
	if got := adorn.chips[0].Label.Text; got != "home2" {
		t.Errorf("rebuilt chip text = %q, want %q", got, "home2")
	}
}

// assertChipClearsLabel pins the chip geometry: its top edge sits at or below
// the floated label's bottom, and its vertical centre matches the value row's
// centre (within 1px) — or, when the chip stands taller than the text row, the
// chip lies inside the field box.
func assertChipClearsLabel(t *testing.T, cb *ComboBox) {
	t.Helper()
	adorn, ok := cb.input.StartAdornment.(*comboChipAdornment)
	if !ok || len(adorn.chips) == 0 {
		t.Fatalf("want a chip adornment with composed chips, got %T (%d chips)", cb.input.StartAdornment, len(adorn.chips))
	}
	chip := adorn.chips[0]
	cr := chip.Bounds()

	// The floated label paints in the Caption role.
	floatH, _ := theme.UITextMetrics(theme.UITextStyleCaption)
	ti := cb.input
	if ti.labelOnly() {
		if labelBottom := cb.Bounds().Y + 2 + floatH; cr.Y < labelBottom {
			t.Errorf("chip top %d sits above the floated label bottom %d", cr.Y, labelBottom)
		}
	}

	st := ti.themedStyle()
	valueCentre := ti.Bounds().Y + ti.labelRow() + ti.valuePadTop(st) + render.UITextHeight/2
	chipCentre := cr.Y + cr.H/2
	if d := chipCentre - valueCentre; d < -1 || d > 1 {
		fieldTop := ti.Bounds().Y + ti.labelRow()
		fieldH := ti.fieldHeight(st)
		if cr.H <= render.UITextHeight || cr.Y < fieldTop || cr.Y+cr.H > fieldTop+fieldH {
			t.Errorf("chip centre %d misses the value row centre %d and the %dpx chip escapes the field box [%d,%d]",
				chipCentre, valueCentre, cr.H, fieldTop, fieldTop+fieldH)
		}
	}
}

// TestComboChipClearsFloatedLabel verifies a text chip in a labelled Filled
// field clears the floated label and centres on the value row, and the same
// holds for an unlabelled Outlined field (chip centred on the box).
func TestComboChipClearsFloatedLabel(t *testing.T) {
	chipTestTheme(t)

	filled := NewComboBox("chipfilled", []string{"Apple"})
	filled.SetVariant(theme.TextInputFilled)
	filled.SetLabel("Fruit")
	filled.Chips = []ComboChip{{Text: "Apple"}}
	chipAdorn(t, filled)
	assertChipClearsLabel(t, filled)

	outlined := NewComboBox("chipoutlined", []string{"Apple"})
	outlined.SetVariant(theme.TextInputOutlined)
	outlined.Chips = []ComboChip{{Text: "Apple"}}
	chipAdorn(t, outlined)
	assertChipClearsLabel(t, outlined)
}

// TestComboChipDisabledDims verifies disabling the trigger disables its chips.
func TestComboChipDisabledDims(t *testing.T) {
	chipTestTheme(t)
	cb := NewComboBox("chipdisabled", []string{"a"})
	cb.Chips = []ComboChip{{Text: "a"}}
	adorn := chipAdorn(t, cb)
	if len(adorn.chips) == 0 {
		t.Fatalf("want composed chips")
	}
	if !adorn.chips[0].Enabled {
		t.Fatalf("chips start enabled")
	}
	cb.Trigger().SetEnabled(false)
	cb.Measure(render.Constraints{})
	if adorn.chips[0].Enabled {
		t.Errorf("disabling the ComboBox should disable its chips")
	}
}

// TestComboChipClickOpensList verifies a click on the chip strip's rectangle
// reaches the ComboBox and opens it — the adornment leaves a press off any ✕
// unhandled, so it falls through to the trigger.
func TestComboChipClickOpensList(t *testing.T) {
	chipTestTheme(t)
	cb := NewComboBox("chipclick", []string{"Apple", "Banana"})
	cb.Chips = []ComboChip{{Text: "Apple"}}
	adorn := chipAdorn(t, cb)
	if len(adorn.chips) == 0 {
		t.Fatalf("want composed chips")
	}
	if cb.Expanded() {
		t.Fatalf("combo should start closed")
	}
	r := adorn.Bounds()
	down := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}}
	adorn.OnMouseDown(down)
	if down.Handled {
		t.Errorf("chip adornment handled a press off any ✕ (the click must fall through to the trigger)")
	}
	cb.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2},
	})
	if !cb.Expanded() {
		t.Errorf("click on the chip strip should open the ComboBox")
	}
}
