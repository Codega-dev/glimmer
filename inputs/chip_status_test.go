package inputs_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// statusThemes are the two shipped themes every status-colour test runs
// under: the contrast rules must hold on the light page and the dark one.
var statusThemes = []struct {
	name  string
	build func() *theme.Theme
}{
	{"Light", themes.Light},
	{"Dark", themes.Dark},
}

// withStatusTheme installs th for the rest of the (sub)test.
func withStatusTheme(t *testing.T, th *theme.Theme) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return th.Tokens
}

var allWidgetColors = []struct {
	name string
	c    inputs.WidgetColor
}{
	{"Primary", inputs.WidgetColorPrimary},
	{"Success", inputs.WidgetColorSuccess},
	{"Warning", inputs.WidgetColorWarning},
	{"Error", inputs.WidgetColorError},
	{"Info", inputs.WidgetColorInfo},
	{"Default", inputs.WidgetColorDefault},
}

// chipMargin is the page left around a painted chip, so its ring and the
// page beside it are both on the canvas.
const chipMargin = 4

// paintedChip is a chip drawn at its measure on a page-filled CPU surface.
type paintedChip struct {
	img    *image.RGBA
	bounds render.Rect
	style  *render.Style
}

// paintChipOnPage lays c out at its own measure, chipMargin in from the
// corner of a CPU surface filled with page, and draws it.
func paintChipOnPage(c *inputs.Chip, page color.RGBA) paintedChip {
	sz := c.Measure(render.Constraints{})
	r := render.Rect{X: chipMargin, Y: chipMargin, W: sz.W, H: sz.H}
	c.Layout(r)
	w, h := sz.W+2*chipMargin, sz.H+2*chipMargin
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), page)
	c.Draw(s)
	return paintedChip{img: s.Image(), bounds: r, style: c.Button.EffectiveStyle()}
}

// body is the chip's composited body pixel: on the vertical centre line, a
// few pixels in from the leading edge — inside the ring and the rounded end,
// clear of the label, which starts a content inset further in.
func (p paintedChip) body() color.RGBA {
	return p.img.RGBAAt(p.bounds.X+3, p.bounds.Y+p.bounds.H/2)
}

// ring is the composited pixel on the chip's leading edge, on its vertical
// centre line: an outlined chip's 1px ring.
func (p paintedChip) ring() color.RGBA {
	return p.img.RGBAAt(p.bounds.X, p.bounds.Y+p.bounds.H/2)
}

// page is a pixel of the surface beside the chip.
func (p paintedChip) page() color.RGBA {
	return p.img.RGBAAt(1, 1)
}

func (p paintedChip) textColor(t *testing.T) color.RGBA {
	t.Helper()
	if p.style == nil || p.style.TextColor == nil {
		t.Fatal("chip resolved no text colour")
	}
	return *p.style.TextColor
}

// near reports whether a and b differ by at most tol on every RGB channel.
func rgbNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func newChip(variant inputs.ChipVariant, c inputs.WidgetColor) *inputs.Chip {
	ch := inputs.NewChip("c", "Status")
	ch.SetChipVariant(variant)
	ch.Color = c
	return ch
}

// Every chip's label reads at render.TextContrastMin against the body it is
// composited on — measured from the painted pixels, not token arithmetic —
// for Filled, Outlined and Soft in every colour role and Label in every
// palette slot, on the light page and the dark one. A coloured outlined
// chip's ring is its text colour (the neutral one keeps its muted Outline
// ring under the fuller OnSurfaceVariant label).
func TestChipTextContrastMeasured(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			check := func(name string, c *inputs.Chip) {
				p := paintChipOnPage(c, tok.Surface)
				text, body := p.textColor(t), p.body()
				if got := render.ContrastRatio(text, body); got < render.TextContrastMin {
					t.Errorf("%s: text %v on measured body %v = %.2f:1, want ≥ %.1f",
						name, text, body, got, render.TextContrastMin)
				}
				if c.ChipVariant == inputs.ChipOutlined {
					want := text
					if c.Color == inputs.WidgetColorDefault {
						want = tok.Outline
					}
					if ring := p.ring(); !rgbNear(ring, want, 3) {
						t.Errorf("%s: ring pixel %v, want %v (±3)", name, ring, want)
					}
				}
			}
			for _, v := range []struct {
				name string
				v    inputs.ChipVariant
			}{
				{"Filled", inputs.ChipFilled},
				{"Outlined", inputs.ChipOutlined},
				{"Soft", inputs.ChipSoft},
			} {
				for _, wc := range allWidgetColors {
					check(v.name+"/"+wc.name, newChip(v.v, wc.c))
				}
			}
			for slot := 0; slot < theme.CategoricalCount; slot++ {
				check(fmt.Sprintf("Label/slot%d", slot), inputs.NewLabelChip("t", "backend", slot))
			}
		})
	}
}

// A Soft status chip's pale fill separates from the page about as much as a
// Label chip's (the owner's "comparable to label chips"): at least 0.95 × the
// smallest Label-slot separation, measured, in both themes.
func TestSoftStatusChipSeparatesLikeLabels(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			minLabel := 0.0
			for slot := 0; slot < theme.CategoricalCount; slot++ {
				p := paintChipOnPage(inputs.NewLabelChip("t", "tag", slot), tok.Surface)
				sep := render.ContrastRatio(p.body(), p.page())
				if slot == 0 || sep < minLabel {
					minLabel = sep
				}
			}
			for _, wc := range allWidgetColors {
				switch wc.c {
				case inputs.WidgetColorPrimary, inputs.WidgetColorDefault:
					continue // the four status colours only
				}
				p := paintChipOnPage(newChip(inputs.ChipSoft, wc.c), tok.Surface)
				sep := render.ContrastRatio(p.body(), p.page())
				if sep < 0.95*minLabel {
					t.Errorf("Soft %s: fill %v separates %.3f:1 from the page, want ≥ 0.95 × %.3f (the smallest Label slot)",
						wc.name, p.body(), sep, minLabel)
				}
			}
		})
	}
}

// The neutral default chip is visible: a Default Filled and a Default Soft
// chip measure at least 1.25:1 against the page in both themes. Its body is
// an OnSurface wash at render.SoftContainerOpacity; checked paints a
// different body from rest, and hovering adds render.StateHoverOpacity of
// OnSurface to the wash.
func TestDefaultChipVisible(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			for _, v := range []struct {
				name string
				v    inputs.ChipVariant
			}{
				{"Filled", inputs.ChipFilled},
				{"Soft", inputs.ChipSoft},
			} {
				rest := paintChipOnPage(newChip(v.v, inputs.WidgetColorDefault), tok.Surface)
				if got := render.ContrastRatio(rest.body(), rest.page()); got < 1.25 {
					t.Errorf("%s default: body %v on page %v = %.3f:1, want ≥ 1.25", v.name, rest.body(), rest.page(), got)
				}
				wash := render.WithOpacity(tok.OnSurface, render.SoftContainerOpacity)
				if bg := rest.style.BackgroundColor; bg == nil || *bg != wash {
					t.Errorf("%s default: body %v, want OnSurface at SoftContainerOpacity %v", v.name, bg, wash)
				}

				checkedChip := newChip(v.v, inputs.WidgetColorDefault)
				checkedChip.Checkable = true
				checkedChip.SetChecked(true)
				checked := paintChipOnPage(checkedChip, tok.Surface)
				if checked.body() == rest.body() {
					t.Errorf("%s default: checked body %v equals the resting body", v.name, checked.body())
				}

				hoverChip := newChip(v.v, inputs.WidgetColorDefault)
				hoverChip.Clickable = true
				hoverChip.SetHovered(true)
				hovered := paintChipOnPage(hoverChip, tok.Surface)
				want := render.WithOpacity(tok.OnSurface, render.SoftContainerOpacity+render.StateHoverOpacity)
				if bg := hovered.style.BackgroundColor; bg == nil || *bg != want {
					t.Errorf("%s default: hovered body %v, want OnSurface at SoftContainerOpacity + StateHoverOpacity %v", v.name, bg, want)
				}
				if hovered.body() == rest.body() {
					t.Errorf("%s default: hovered body %v equals the resting body", v.name, hovered.body())
				}
			}
		})
	}
}

// A status colour drawn as a border or text on a surface is the role's
// On*Container shade: an Outlined Warning / Success / Error / Info chip's
// ring and label are that token. The neutral Outlined chip keeps the Outline
// ring and the OnSurfaceVariant label.
func TestOutlinedStatusUsesOnContainer(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			for _, tc := range []struct {
				name         string
				c            inputs.WidgetColor
				border, text color.RGBA
			}{
				{"Warning", inputs.WidgetColorWarning, tok.OnWarningContainer, tok.OnWarningContainer},
				{"Success", inputs.WidgetColorSuccess, tok.OnSuccessContainer, tok.OnSuccessContainer},
				{"Error", inputs.WidgetColorError, tok.OnErrorContainer, tok.OnErrorContainer},
				{"Info", inputs.WidgetColorInfo, tok.OnInfoContainer, tok.OnInfoContainer},
				{"Default", inputs.WidgetColorDefault, tok.Outline, tok.OnSurfaceVariant},
			} {
				p := paintChipOnPage(newChip(inputs.ChipOutlined, tc.c), tok.Surface)
				if bc := p.style.BorderColor; bc == nil || *bc != tc.border {
					t.Errorf("Outlined %s: border %v, want %v", tc.name, bc, tc.border)
				}
				if got := p.textColor(t); got != tc.text {
					t.Errorf("Outlined %s: text %v, want %v", tc.name, got, tc.text)
				}
				if ring := p.ring(); !rgbNear(ring, tc.border, 3) {
					t.Errorf("Outlined %s: ring pixel %v, want %v (±3)", tc.name, ring, tc.border)
				}
			}
		})
	}
}

// NewLabelChip builds a Small Label chip in one line; it paints its palette
// slot's Soft fill under its Ink, and the slot wraps modulo the palette
// length. The Label built-in pins the variant and lists Slot.
func TestLabelChipSlot(t *testing.T) {
	for _, th := range statusThemes {
		t.Run(th.name, func(t *testing.T) {
			tok := withStatusTheme(t, th.build())
			c := inputs.NewLabelChip("t", "backend", 0)
			if c.ChipSize != inputs.ChipSizeSmall {
				t.Errorf("NewLabelChip size = %v, want ChipSizeSmall", c.ChipSize)
			}
			if c.ChipVariant != inputs.ChipLabel {
				t.Errorf("NewLabelChip variant = %v, want ChipLabel", c.ChipVariant)
			}
			tone := theme.Active().CategoricalTone(0)
			if tone != tok.CategoricalTone(0) {
				t.Fatalf("the theme's cached tone %v differs from the tokens' %v", tone, tok.CategoricalTone(0))
			}
			p := paintChipOnPage(c, tok.Surface)
			if bg := p.style.BackgroundColor; bg == nil || *bg != tone.Soft {
				t.Errorf("slot 0 fill %v, want CategoricalTone(0).Soft %v", bg, tone.Soft)
			}
			if got := p.textColor(t); got != tone.Ink {
				t.Errorf("slot 0 text %v, want CategoricalTone(0).Ink %v", got, tone.Ink)
			}
			if !rgbNear(p.body(), tone.Soft, 1) {
				t.Errorf("slot 0 measured body %v, want %v", p.body(), tone.Soft)
			}
			// Color is ignored by a Label chip.
			c.Color = inputs.WidgetColorError
			if p := paintChipOnPage(c, tok.Surface); !rgbNear(p.body(), tone.Soft, 1) {
				t.Errorf("slot 0 with Color=Error painted %v, want the slot's Soft %v", p.body(), tone.Soft)
			}

			wrapped := paintChipOnPage(inputs.NewLabelChip("t", "backend", 12), tok.Surface)
			slot2 := theme.Active().CategoricalTone(2)
			if !rgbNear(wrapped.body(), slot2.Soft, 1) {
				t.Errorf("slot 12 painted %v, want slot 2's Soft %v", wrapped.body(), slot2.Soft)
			}
			if got := wrapped.textColor(t); got != slot2.Ink {
				t.Errorf("slot 12 text %v, want slot 2's Ink %v", got, slot2.Ink)
			}
		})
	}

	v, ok := catalog.LookupVariant("Chip", "Label")
	if !ok {
		t.Fatal("Chip has no Label built-in")
	}
	pinned := false
	for _, o := range v.FieldOverrides {
		if o.Field == "ChipVariant" && o.Value == inputs.ChipLabel {
			pinned = true
		}
	}
	if !pinned {
		t.Errorf("Label built-in overrides %+v, want ChipVariant = ChipLabel", v.FieldOverrides)
	}
	lists := false
	for _, f := range v.InspectorFields {
		if f == "Slot" {
			lists = true
		}
	}
	if !lists {
		t.Errorf("Label built-in inspector fields %v, want Slot listed", v.InspectorFields)
	}
	c := inputs.NewChip("c", "tag")
	if err := catalog.ApplyVariant(c, "Chip", "Label"); err != nil {
		t.Fatalf("ApplyVariant Label: %v", err)
	}
	if c.ChipVariant != inputs.ChipLabel {
		t.Errorf("after ApplyVariant Label the variant is %v, want ChipLabel", c.ChipVariant)
	}
	if _, ok := catalog.FieldSpecFor("Chip", "Slot"); !ok {
		t.Error("Chip registers no Slot field")
	}
}

// Filled and Outlined keep the ordinals saved files hold; Soft and Label are
// appended after them.
func TestChipVariantOrdinalsStable(t *testing.T) {
	if inputs.ChipFilled != 0 {
		t.Errorf("ChipFilled = %d, want 0", inputs.ChipFilled)
	}
	if inputs.ChipOutlined != 1 {
		t.Errorf("ChipOutlined = %d, want 1", inputs.ChipOutlined)
	}
	if inputs.ChipSoft <= inputs.ChipOutlined || inputs.ChipLabel <= inputs.ChipSoft {
		t.Errorf("Soft (%d) and Label (%d) must be appended after Outlined", inputs.ChipSoft, inputs.ChipLabel)
	}
}
