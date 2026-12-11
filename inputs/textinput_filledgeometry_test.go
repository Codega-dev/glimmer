package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fixedAdorn is a stub adornment with an exact intrinsic size, so the
// geometry tests pin the field's placement math rather than another widget's
// measurement.
type fixedAdorn struct {
	*core.BaseWidget
	w, h int
}

func newFixedAdorn(id string, w, h int) *fixedAdorn {
	a := &fixedAdorn{BaseWidget: core.NewBaseWidget(id), w: w, h: h}
	a.SetSelf(a)
	return a
}

func (f *fixedAdorn) Measure(render.Constraints) render.Size {
	return render.Size{W: f.w, H: f.h}
}

func fillAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// TestTextInputFilledHeightSameWithAndWithoutLabel pins the plan's core
// constraint: a labelled and an unlabelled Filled field of the same Size
// measure the same height, because the label strip lives inside the fill.
// The height is derived from the geometry tokens, not a literal.
func TestTextInputFilledHeightSameWithAndWithoutLabel(t *testing.T) {
	applyDefaultTheme(t)
	t.Cleanup(func() { render.SetUIScale(1.0) })
	// The fixture theme leaves the type roles unset, so its Caption would
	// fall back to the Body face (16px line). Give it the default theme's
	// Caption (FontSize 14, themes/normalize_type.go) so the labelled box
	// holds Caption + Body inside the Medium floor, as it does in the real
	// themes (Plan 690: 4 / 14 / 16 / 6 = 40).
	withCaption := *theme.Active()
	withCaption.Tokens.UITextStyles[theme.UITextStyleCaption].FontSize = 14
	theme.SetTheme(&withCaption)

	heights := func() (labelled, unlabelled int) {
		with := NewTextInput("filled_labelled")
		with.SetVariant(theme.TextInputFilled)
		with.SetLabel("Name")
		labelled = with.Measure(render.Constraints{}).H

		without := NewTextInput("filled_unlabelled")
		without.SetVariant(theme.TextInputFilled)
		unlabelled = without.Measure(render.Constraints{}).H
		return labelled, unlabelled
	}
	// The Medium floor: 10 grid units, the Medium button's height.
	want := func() int { return theme.Active().Tokens.Space(10) }

	if labelled, unlabelled := heights(); labelled != unlabelled {
		t.Errorf("labelled and unlabelled Filled heights differ: labelled=%d unlabelled=%d", labelled, unlabelled)
	} else if got, want := labelled, want(); got != want {
		t.Errorf("Filled height = %d, want floor %d", got, want)
	}

	// Repeat at UI scale 2.0 with matching (doubled) spacing tokens, as
	// textinput_scale_test.go does.
	render.SetUIScale(2.0)
	scaled := *theme.Active()
	scaled.Tokens.SpacingBase = 8
	theme.SetTheme(&scaled)
	if labelled, unlabelled := heights(); labelled != unlabelled {
		t.Errorf("at 2x: labelled and unlabelled Filled heights differ: labelled=%d unlabelled=%d", labelled, unlabelled)
	} else if got, want := labelled, want(); got != want {
		t.Errorf("at 2x: Filled height = %d, want floor %d", got, want)
	}
}

// TestTextInputUnlabelledFilledCentresValue pins the centred value: an
// unlabelled Medium Filled field spreads the labelled field's vertical total
// evenly, and an unlabelled Small Filled field keeps its old total, split
// evenly.
func TestTextInputUnlabelledFilledCentresValue(t *testing.T) {
	applyDefaultTheme(t)

	unlabelled := NewTextInput("unlabelled")
	unlabelled.SetVariant(theme.TextInputFilled)
	pad := unlabelled.themedStyle().Padding
	tok := theme.Active().Tokens

	if pad.Top != pad.Bottom {
		t.Errorf("unlabelled Filled padding not centred: top=%d bottom=%d", pad.Top, pad.Bottom)
	}
	floor := tok.Space(10)
	if want := (floor - render.UITextHeight) / 2; pad.Top != want {
		t.Errorf("unlabelled Filled pad = %d, want (floor-body)/2 = %d", pad.Top, want)
	}

	// Small centres the same way in its dense box.
	small := NewTextInput("small")
	small.SetVariant(theme.TextInputFilled)
	small.SetSize(theme.TextInputSizeSmall)
	spad := small.themedStyle().Padding
	if spad.Top != spad.Bottom {
		t.Errorf("Small unlabelled Filled padding not centred: top=%d bottom=%d", spad.Top, spad.Bottom)
	}
	sfloor := tok.Space(fieldSmallHeightUnits)
	if want := (sfloor - render.UITextHeight) / 2; spad.Top != want {
		t.Errorf("Small unlabelled Filled pad = %d, want (floor-body)/2 = %d", spad.Top, want)
	}
}

// TestTextInputLabelledFilledKeepsLabelStrip pins the labelled side: a Filled
// field with a label keeps the floated-label strip as top padding, and
// clearing the label returns to the centred padding on the next themedStyle.
func TestTextInputLabelledFilledKeepsLabelStrip(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("strip")
	ti.SetVariant(theme.TextInputFilled)
	ti.SetLabel("Name")
	tok := theme.Active().Tokens
	body := render.UITextHeight
	cap := fieldCaptionLineHeight()
	wantFill := cap + body + tok.Space(2.5)
	if floor := tok.Space(10); floor > wantFill {
		wantFill = floor
	}
	slack := wantFill - cap - body
	top := slack/2 - tok.Space(0.25)
	if top < tok.Space(1) {
		top = tok.Space(1)
	}
	if got := ti.themedStyle().Padding.Top; got != top {
		t.Errorf("labelled Filled top padding = %d, want %d (slack/2 - Space(0.25))", got, top)
	}
	if got, want := ti.themedStyle().Padding.Bottom, slack-top; got != want {
		t.Errorf("labelled Filled bottom padding = %d, want %d", got, want)
	}

	ti.SetLabel("")
	pad := ti.themedStyle().Padding
	if pad.Top != pad.Bottom {
		t.Errorf("unlabelled Filled padding not centred after clearing label: top=%d bottom=%d", pad.Top, pad.Bottom)
	}
}

// TestTextInputAdornmentCentresOnValueRow pins the adornment placement: a
// start or end adornment centres vertically on the padded value row — within
// 1px of the value text row centre — for unlabelled Filled, labelled Filled
// and Outlined fields, at UI scales 1.0 and 2.0.
func TestTextInputAdornmentCentresOnValueRow(t *testing.T) {
	applyDefaultTheme(t)
	t.Cleanup(func() { render.SetUIScale(1.0) })

	for _, scale := range []float64{1.0, 2.0} {
		render.SetUIScale(scale)
		scaled := *theme.Active()
		if scale == 2.0 {
			scaled.Tokens.SpacingBase = 8
		}
		theme.SetTheme(&scaled)

		for _, cfg := range []struct {
			name    string
			variant theme.TextInputVariant
			label   string
		}{
			{"unlabelled filled", theme.TextInputFilled, ""},
			{"labelled filled", theme.TextInputFilled, "Name"},
			{"outlined", theme.TextInputOutlined, "Name"},
		} {
			for _, slot := range []string{"start", "end"} {
				ti := NewTextInput("adorn_" + slot)
				ti.SetVariant(cfg.variant)
				if cfg.label != "" {
					ti.SetLabel(cfg.label)
				}
				adorn := newFixedAdorn("stub", 16, 24)
				if slot == "start" {
					ti.StartAdornment = adorn
				} else {
					ti.EndAdornment = adorn
				}
				h := ti.Measure(render.Constraints{}).H
				ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: h})
				st := ti.themedStyle()
				// The value row starts below the in-fill label strip
				// (valuePadTop), not at the box padding.
				valueCentre := ti.Bounds().Y + ti.labelRow() + ti.valuePadTop(st) + render.UITextHeight/2
				adornCentre := adorn.Bounds().Y + adorn.Bounds().H/2
				if fillAbs(adornCentre-valueCentre) > 1 {
					t.Errorf("scale %.1f %s %s: adornment centre %d, want value row centre %d (within 1px)",
						scale, cfg.name, slot, adornCentre, valueCentre)
				}
			}
		}
	}
}

// TestTextInputAdornmentTallerThanRowStaysInsideBox guards the clamp: an
// adornment taller than the content row (the ColorField swatch case) stays
// inside the field box instead of overflowing it.
func TestTextInputAdornmentTallerThanRowStaysInsideBox(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("bare")
	ti.SetVariant(theme.TextInputBare)
	adorn := newFixedAdorn("swatch", 16, 18)
	ti.StartAdornment = adorn
	h := ti.Measure(render.Constraints{}).H
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: h})
	st := ti.themedStyle()
	fieldTop := ti.Bounds().Y + ti.labelRow()
	fieldH := ti.fieldHeight(st)
	if adorn.Bounds().Y < fieldTop {
		t.Errorf("adornment top %d escapes the field top %d", adorn.Bounds().Y, fieldTop)
	}
	if bottom, want := adorn.Bounds().Y+adorn.Bounds().H, fieldTop+fieldH; bottom > want {
		t.Errorf("adornment bottom %d escapes the field bottom %d", bottom, want)
	}
}
