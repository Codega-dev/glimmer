package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installSpinnerIconTheme installs the default test theme plus a real icon
// provider so the spinner step buttons rasterise their add/remove glyphs.
func installSpinnerIconTheme(t *testing.T) {
	t.Helper()
	applyDefaultTheme(t)
	theme.Active().Icons = material.Set
}

// TestNumberInputSpinnerButtonsAreIcons pins the icon-button construction:
// in Spinner style both buttons carry no text label, resolve to the
// theme.IconAdd / theme.IconRemove glyphs, and report IsIconOnly.
func TestNumberInputSpinnerButtonsAreIcons(t *testing.T) {
	installSpinnerIconTheme(t)
	n := NewNumberInput("spinner-icons")
	n.SetSpinnerStyle(NumberInputSpinner)
	if n.upButton == nil || n.downButton == nil {
		t.Fatal("Spinner style should install the flanking +/- buttons")
	}
	if got := n.upButton.Label.Text; got != "" {
		t.Errorf("up button label text = %q, want empty (icon-only)", got)
	}
	if got := n.downButton.Label.Text; got != "" {
		t.Errorf("down button label text = %q, want empty (icon-only)", got)
	}
	if got := n.upButton.Label.IconName; got != theme.IconAdd {
		t.Errorf("up button IconName = %q, want %q", got, theme.IconAdd)
	}
	if got := n.downButton.Label.IconName; got != theme.IconRemove {
		t.Errorf("down button IconName = %q, want %q", got, theme.IconRemove)
	}
	if !n.upButton.IsIconOnly() {
		t.Error("up button should be icon-only")
	}
	if !n.downButton.IsIconOnly() {
		t.Error("down button should be icon-only")
	}
	if got := n.upButton.Tooltip; got != "Increase" {
		t.Errorf("up button tooltip = %q, want %q", got, "Increase")
	}
	if got := n.downButton.Tooltip; got != "Decrease" {
		t.Errorf("down button tooltip = %q, want %q", got, "Decrease")
	}
}

// spinnerInkBox returns the bounding box of non-ground pixels in img,
// restricted to the inset margin (to exclude a 1px Outlined border).
func spinnerInkBox(img *image.RGBA, inset int) render.Rect {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	b := img.Bounds()
	for y := b.Min.Y + inset; y < b.Max.Y-inset; y++ {
		for x := b.Min.X + inset; x < b.Max.X-inset; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0 && c.A == 0xff {
				continue // white ground
			}
			if c.A == 0 {
				continue // untouched transparent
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
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}
}

// TestNumberInputSpinnerGlyphCentred lays a Spinner NumberInput out for
// Filled and Outlined and demands the rendered glyph's ink bounding box be
// centred on the button's cell within 1px on both axes.
func TestNumberInputSpinnerGlyphCentred(t *testing.T) {
	for _, variant := range []theme.TextInputVariant{theme.TextInputFilled, theme.TextInputOutlined} {
		installSpinnerIconTheme(t)
		n := NewNumberInput("spinner-glyph")
		n.SetVariant(variant)
		n.SetSpinnerStyle(NumberInputSpinner)
		m := n.Measure(render.Constraints{})
		n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		for name, btn := range map[string]*Button{"up": n.upButton, "down": n.downButton} {
			if btn == nil {
				t.Fatalf("variant %v: %s button is nil", variant, name)
			}
			bw, bh := btn.Bounds().W, btn.Bounds().H
			if bw <= 0 || bh <= 0 {
				t.Fatalf("variant %v: %s button bounds %v are empty", variant, name, btn.Bounds())
			}
			// Draw the button in isolation at the origin so the surface
			// holds only this cell's chrome + glyph.
			saved := btn.Bounds()
			btn.Layout(render.Rect{X: 0, Y: 0, W: bw, H: bh})
			surf := canvas.NewCPUSurface(bw, bh)
			surf.FillRect(image.Rect(0, 0, bw, bh), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
			btn.Draw(surf)
			img := surf.Image()
			inset := 0
			if !btn.BorderWidth.IsZero() {
				inset = 2 // exclude the 1px Outlined border + antialiasing
			}
			ink := spinnerInkBox(img, inset)
			// Restore the spinner layout position for the next assertion.
			btn.Layout(saved)
			if ink.W == 0 || ink.H == 0 {
				t.Fatalf("variant %v: %s button painted no glyph ink", variant, name)
			}
			gotCX, gotCY := ink.X+ink.W/2, ink.Y+ink.H/2
			if !within1(gotCX, bw/2) {
				t.Errorf("variant %v: %s glyph centre x = %d, want within 1px of %d (ink %+v in %dx%d)",
					variant, name, gotCX, bw/2, ink, bw, bh)
			}
			if !within1(gotCY, bh/2) {
				t.Errorf("variant %v: %s glyph centre y = %d, want within 1px of %d (ink %+v in %dx%d)",
					variant, name, gotCY, bh/2, ink, bw, bh)
			}
		}
	}
}

// TestNumberInputSpinnerButtonsMatchFieldBody pins the single body-box
// definition: both buttons are squares of the input's box (naturalLabelRow
// offset, fieldHeight tall and wide), and Measure.H equals the frame's own
// extent (label reserve + box + the frame's helper row, painted once), with
// and without helper text.
func TestNumberInputSpinnerButtonsMatchFieldBody(t *testing.T) {
	cases := []struct {
		name    string
		variant theme.TextInputVariant
		label   string
	}{
		{"unlabelled Filled", theme.TextInputFilled, ""},
		{"labelled Filled", theme.TextInputFilled, "Amount"},
		{"labelled Outlined", theme.TextInputOutlined, "Amount"},
	}
	for _, helper := range []string{"", "Pick a number"} {
		for _, tc := range cases {
			installSpinnerIconTheme(t)
			n := NewNumberInput("spinner-body")
			n.SetVariant(tc.variant)
			if tc.label != "" {
				n.SetLabel(tc.label)
			}
			if helper != "" {
				n.SetHelperText(helper)
			}
			n.SetSpinnerStyle(NumberInputSpinner)
			st := n.input.themedStyle()
			labelH := n.input.naturalLabelRow()
			bodyH := n.input.fieldHeight(st)
			m := n.Measure(render.Constraints{})
			helperH := n.input.helperRowFor(m.W - 2*bodyH)
			wantH := labelH + bodyH + helperH
			if m.H != wantH {
				t.Errorf("%s helper=%q: Measure.H = %d, want %d (label %d + body %d + helper %d)",
					tc.name, helper, m.H, wantH, labelH, bodyH, helperH)
			}
			n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
			if got := n.Bounds().H; got != wantH {
				t.Errorf("%s helper=%q: laid-out H = %d, want %d", tc.name, helper, got, wantH)
			}
			for name, btn := range map[string]*Button{"up": n.upButton, "down": n.downButton} {
				if btn == nil {
					t.Fatalf("%s helper=%q: %s button is nil", tc.name, helper, name)
				}
				if got := btn.Bounds().Y; got != n.Bounds().Y+labelH {
					t.Errorf("%s helper=%q: %s button Y = %d, want %d (body top)",
						tc.name, helper, name, got, n.Bounds().Y+labelH)
				}
				if got := btn.Bounds(); got.H != bodyH || got.W != bodyH {
					t.Errorf("%s helper=%q: %s button %dx%d, want a %d square",
						tc.name, helper, name, got.W, got.H, bodyH)
				}
			}
		}
	}
}

// TestNumberInputSpinnerStillStepsAndDisablesAtLimits keeps the stepping
// contract pinned: clicks step by Step, the plus button disables at Max
// and the minus at Min.
func TestNumberInputSpinnerStillStepsAndDisablesAtLimits(t *testing.T) {
	installSpinnerIconTheme(t)
	n := NewNumberInput("spinner-steps")
	n.SetSpinnerStyle(NumberInputSpinner)
	n.Step = 5
	n.upButton.TriggerClick()
	if n.Value() != 5 {
		t.Errorf("up should step by 5, got %v", n.Value())
	}
	n.downButton.TriggerClick()
	n.downButton.TriggerClick()
	if n.Value() != -5 {
		t.Errorf("down twice should leave -5, got %v", n.Value())
	}

	n.Min, n.Max = 0, 10
	n.SetValue(10)
	n.refreshButtonState()
	if n.upButton.Enabled {
		t.Error("up button should be disabled at Max")
	}
	if !n.downButton.Enabled {
		t.Error("down button should be enabled at Max")
	}
	n.upButton.TriggerClick()
	if n.Value() != 10 {
		t.Errorf("clicking disabled up at Max should stay at 10, got %v", n.Value())
	}
	n.SetValue(0)
	n.refreshButtonState()
	if n.downButton.Enabled {
		t.Error("down button should be disabled at Min")
	}
	if !n.upButton.Enabled {
		t.Error("up button should be enabled at Min")
	}
	n.downButton.TriggerClick()
	if n.Value() != 0 {
		t.Errorf("clicking disabled down at Min should stay at 0, got %v", n.Value())
	}
}

// TestNumberInputPrefixOnValueBaseline demands the prefix adornment sit on
// the value text's baseline: the adornment rect's Y + UITextBaseline must
// equal the field's Bounds.Y + labelRow + valuePadTop + UITextBaseline, the
// row drawBody paints the value on. valuePadTop is Padding.Top except in a
// labelled Medium/Large Filled field, whose in-fill label strip (one Caption
// line) sits between the top padding and the value (Plan 690's fieldBoxGeom:
// the top padding no longer includes the strip).
func TestNumberInputPrefixOnValueBaseline(t *testing.T) {
	cases := []struct {
		name    string
		variant theme.TextInputVariant
		label   string
	}{
		{"unlabelled Filled", theme.TextInputFilled, ""},
		{"labelled Filled", theme.TextInputFilled, "Amount"},
		{"labelled Outlined", theme.TextInputOutlined, "Amount"},
	}
	for _, tc := range cases {
		installSpinnerIconTheme(t)
		n := NewNumberInput("prefix-baseline")
		n.SetVariant(tc.variant)
		if tc.label != "" {
			n.SetLabel(tc.label)
		}
		n.SetPrefix("US$")
		m := n.Measure(render.Constraints{})
		n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		adorn, ok := n.input.StartAdornment.(*prefixAdornment)
		if !ok {
			t.Fatalf("%s: StartAdornment is %T, want *prefixAdornment", tc.name, n.input.StartAdornment)
		}
		st := n.input.themedStyle()
		want := n.input.Bounds().Y + n.input.labelRow() + n.input.valuePadTop(st) + render.UITextBaseline
		if got := adorn.Bounds().Y + render.UITextBaseline; got != want {
			t.Errorf("%s: prefix baseline row = %d, want value baseline row %d (adorn %+v, input %+v)",
				tc.name, got, want, adorn.Bounds(), n.input.Bounds())
		}
	}
}
