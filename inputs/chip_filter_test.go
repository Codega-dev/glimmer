package inputs_test

// Selectable (Filter) chip tests for Plan 696: a Checkable chip that is
// Checked paints the role's fill (Primary for the neutral Default role) with
// no ring and leads with the check glyph in place of its own Icon; the
// builtin Filter variant pins an Outlined, Clickable, Checkable chip.
//
// Chips are laid out at their measure and drawn on a CPU surface filled with
// the theme's Surface token (paintChipOnPage, chip_status_test.go), in
// themes.Light() and themes.Dark().

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newFilterChip builds a chip through the catalog's Filter builtin.
func newFilterChip(t *testing.T, label string) *inputs.Chip {
	t.Helper()
	c := inputs.NewChip("f", label)
	if err := catalog.ApplyVariant(c, "Chip", "Filter"); err != nil {
		t.Fatalf("ApplyVariant Filter: %v", err)
	}
	return c
}

// chipSameImage reports whether a and b have the same bounds and pixels.
func chipSameImage(a, b image.Image) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Bounds() != b.Bounds() {
		return false
	}
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if color.RGBAModel.Convert(a.At(x, y)) != color.RGBAModel.Convert(b.At(x, y)) {
				return false
			}
		}
	}
	return true
}

// textRightEdgeNear is the chip's rightmost column (relative to its left
// edge) holding label ink: scanning leftwards from inside the trailing end,
// the first column whose centre-band pixels are near the text colour. It
// scans against the text colour, not "different from the body", so the body
// colour (which changes when the chip is selected) cannot move the answer.
func textRightEdgeNear(p paintedChip, text color.RGBA) int {
	y0, y1 := p.bounds.Y+p.bounds.H/4, p.bounds.Y+3*p.bounds.H/4
	for x := p.bounds.X + p.bounds.W - 3; x > p.bounds.X+3; x-- {
		for y := y0; y < y1; y++ {
			if rgbNear(p.img.RGBAAt(x, y), text, 24) {
				return x - p.bounds.X
			}
		}
	}
	return -1
}

func TestFilterChipSelectedIsFilledPrimary(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			c := newFilterChip(t, "Mine")

			p := paintChipOnPage(c, tok.Surface)
			if got := p.body(); !rgbNear(got, tok.Surface, 2) {
				t.Errorf("unselected body = %v, want the surface %v", got, tok.Surface)
			}
			if got := p.ring(); !rgbNear(got, tok.Outline, 3) {
				t.Errorf("unselected edge = %v, want the Outline ring %v", got, tok.Outline)
			}

			c.TriggerClick()
			if !c.Checked() {
				t.Fatal("TriggerClick did not select the Filter chip")
			}
			p = paintChipOnPage(c, tok.Surface)
			if got := p.body(); !rgbNear(got, tok.Primary, 2) {
				t.Errorf("selected body = %v, want Primary %v", got, tok.Primary)
			}
			inside := p.img.RGBAAt(p.bounds.X+1, p.bounds.Y+p.bounds.H/2)
			if rgbNear(inside, tok.Outline, 3) {
				t.Errorf("selected chip one pixel inside its left edge = %v: the Outline ring is still drawn", inside)
			}
			if p.style == nil || p.style.BorderWidth != 0 {
				t.Errorf("selected chip paints a border: %+v", p.style)
			}
		})
	}
}

func TestFilterChipCheckReplacesIcon(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			c := newFilterChip(t, "Labelled")
			c.Icon = "label"

			before := paintChipOnPage(c, tok.Surface)
			own := c.Button.Label.Icon
			if own == nil {
				t.Fatal("unselected chip resolved no icon for Icon=label")
			}
			size := own.Bounds().Dx()
			check := theme.Active().ResolveIcon(theme.IconCheck, size)
			labelGlyph := theme.Active().ResolveIcon("label", size)
			if chipSameImage(check, labelGlyph) {
				t.Fatal("check and label glyphs resolve to the same image; the test cannot tell them apart")
			}

			c.SetChecked(true)
			after := paintChipOnPage(c, tok.Surface)
			if got := c.Button.Label.Icon; !chipSameImage(got, check) {
				t.Error("selected chip does not lead with the check glyph")
			}
			if after.bounds.W != before.bounds.W {
				t.Errorf("selecting a chip with an Icon changed its width: %d → %d", before.bounds.W, after.bounds.W)
			}
			// The text itself is compared by its own colour, not by
			// "different from the body": selecting changes the body
			// colour, so a body-relative scan would move even though
			// the glyphs did not.
			b, a := textRightEdgeNear(before, before.textColor(t)), textRightEdgeNear(after, after.textColor(t))
			if b != a || b < 0 {
				t.Errorf("label text moved on select: trailing ink at %d unselected, %d selected", b, a)
			}

			c.SetChecked(false)
			again := paintChipOnPage(c, tok.Surface)
			if got := c.Button.Label.Icon; !chipSameImage(got, labelGlyph) {
				t.Error("deselecting did not restore the chip's own label glyph")
			}
			if b, a := textRightEdgeNear(before, before.textColor(t)), textRightEdgeNear(again, again.textColor(t)); b != a {
				t.Errorf("label text moved on deselect: trailing ink at %d, then %d", b, a)
			}
		})
	}
}

func TestFilterChipGrowsAndShrinksWithCheck(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			withStatusTheme(t, th.build())
			c := newFilterChip(t, "This week")
			plain := c.Measure(render.Constraints{}).W

			// The icon slot (icon size + label gap) is what an Icon adds.
			withIcon := newFilterChip(t, "This week")
			withIcon.Icon = "label"
			slotted := withIcon.Measure(render.Constraints{}).W
			iconW := withIcon.Button.Label.Icon.Bounds().Dx()
			if slotted-plain <= iconW {
				t.Fatalf("icon slot %d px is not wider than the icon (%d px)", slotted-plain, iconW)
			}

			c.TriggerClick()
			if got := c.Measure(render.Constraints{}).W; got != slotted {
				t.Errorf("selected chip measures %d, want %d (plain %d + the icon slot %d)", got, slotted, plain, slotted-plain)
			}
			if got := c.Base().Hints.Min.W; got != slotted {
				t.Errorf("selected chip's floored Min.W = %d, want %d", got, slotted)
			}

			c.TriggerClick()
			if c.Checked() {
				t.Fatal("second click did not deselect")
			}
			if got := c.Measure(render.Constraints{}).W; got != plain {
				t.Errorf("deselected chip measures %d, want its original %d", got, plain)
			}
			if got := c.Base().Hints.Min.W; got > plain {
				t.Errorf("deselected chip keeps Min.W = %d above its natural %d", got, plain)
			}
		})
	}
}

func TestCheckedChipRoleColour(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			for _, v := range []inputs.ChipVariant{inputs.ChipFilled, inputs.ChipOutlined, inputs.ChipSoft} {
				c := inputs.NewChip("c", "Failed")
				c.SetChipVariant(v)
				c.Color = inputs.WidgetColorError
				c.Checkable = true
				c.SetChecked(true)
				p := paintChipOnPage(c, tok.Surface)
				if p.style == nil || p.style.BackgroundColor == nil || *p.style.BackgroundColor != tok.Error {
					t.Errorf("variant %d: selected Error chip fill = %+v, want Error %v", v, p.style, tok.Error)
				}
				if got := p.textColor(t); got != tok.OnError {
					t.Errorf("variant %d: selected Error chip text = %v, want OnError %v", v, got, tok.OnError)
				}
				if got := p.body(); !rgbNear(got, tok.Error, 2) {
					t.Errorf("variant %d: selected Error chip body pixel = %v, want Error %v", v, got, tok.Error)
				}
				if p.style.BorderWidth != 0 {
					t.Errorf("variant %d: selected chip BorderWidth = %d, want 0", v, p.style.BorderWidth)
				}

				// Hover and pressed are the Filled branch's state colours of
				// the selected fill.
				if hs := c.Button.CheckedHoverStyle; hs == nil || hs.BackgroundColor == nil || *hs.BackgroundColor != render.HoverColor(tok.Error) {
					t.Errorf("variant %d: selected hover fill is not render.HoverColor(Error)", v)
				}
				if ps := c.Button.CheckedPressStyle; ps == nil || ps.BackgroundColor == nil || *ps.BackgroundColor != render.PressedColor(tok.Error) {
					t.Errorf("variant %d: selected pressed fill is not render.PressedColor(Error)", v)
				}
			}

			// An explicit Fill override wins over the role while selected.
			c := inputs.NewChip("c", "Custom")
			c.Color = inputs.WidgetColorError
			c.Fill = theme.ColorValueForColor(tok.Success)
			c.Checkable = true
			c.SetChecked(true)
			p := paintChipOnPage(c, tok.Surface)
			if p.style == nil || p.style.BackgroundColor == nil || *p.style.BackgroundColor != tok.Success {
				t.Errorf("selected chip with Fill override paints %+v, want the override %v", p.style, tok.Success)
			}
		})
	}
}

func TestFilterVariantPins(t *testing.T) {
	withStatusTheme(t, statusThemes[0].build())
	c := newFilterChip(t, "Open")
	if c.ChipVariant != inputs.ChipOutlined {
		t.Errorf("Filter ChipVariant = %v, want ChipOutlined", c.ChipVariant)
	}
	if !c.Checkable {
		t.Error("Filter chip is not Checkable")
	}
	if !c.Clickable {
		t.Error("Filter chip is not Clickable")
	}

	v, ok := catalog.LookupVariant("Chip", "Filter")
	if !ok {
		t.Fatal("Chip has no Filter builtin")
	}
	want := []string{"Label", "Icon", "Checked", "Color", "ChipSize"}
	if len(v.InspectorFields) != len(want) {
		t.Errorf("Filter InspectorFields = %v, want %v", v.InspectorFields, want)
	}
	for i, name := range v.InspectorFields {
		if i < len(want) && name != want[i] {
			t.Errorf("Filter InspectorFields[%d] = %q, want %q", i, name, want[i])
		}
		if _, ok := catalog.FieldSpecFor("Chip", name); !ok {
			t.Errorf("Filter inspector field %q is not a registered Chip spec", name)
		}
	}

	spec, ok := catalog.FieldSpecFor("Chip", "Checked")
	if !ok {
		t.Fatal("Chip registers no Checked field")
	}
	spec.Set(c, true)
	if !c.Checked() {
		t.Error("setting Checked through its FieldSpec did not select the chip")
	}
	if got, _ := spec.Get(c).(bool); !got {
		t.Error("Checked FieldSpec.Get does not report the selection")
	}

	w, _ := catalog.Get("Chip")
	bound := false
	for _, in := range w.Inputs {
		if in.Field == "checked" && in.Type == "bool" && in.Setter == "SetChecked" && in.Property == "Checked" {
			bound = true
		}
	}
	if !bound {
		t.Errorf("Chip declares no checked bool BindInput through SetChecked: %+v", w.Inputs)
	}
	if _, ok := catalog.FieldSpecFor("Chip", "Checkable"); !ok {
		t.Error("Chip registers no Checkable feature")
	}
}
