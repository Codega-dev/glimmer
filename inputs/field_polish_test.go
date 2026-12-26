package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func polishLayout(t *testing.T, w interface {
	Measure(render.Constraints) render.Size
	Layout(render.Rect)
}, wpx int) render.Size {
	t.Helper()
	m := w.Measure(render.Constraints{MaxW: wpx})
	w.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	return m
}

func overlap(a, b render.Rect) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

func TestTextInputSmallOutlinedLabelClearsValue(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("polish-small-outlined")
	ti.SetVariant(theme.TextInputOutlined)
	ti.SetSize(theme.TextInputSizeSmall)
	ti.SetLabel("Name")
	ti.SetText("Jane")
	polishLayout(t, ti, 220)
	runs := ti.PaintedText()
	var label, value *render.Rect
	for i := range runs {
		switch runs[i].Text {
		case "Name *", "Name":
			r := runs[i].Box
			label = &r
		case "Jane":
			r := runs[i].Box
			value = &r
		}
	}
	if label == nil || value == nil {
		t.Fatalf("PaintedText missing label/value: %+v", runs)
	}
	if overlap(*label, *value) {
		t.Errorf("label box %+v overlaps value box %+v", *label, *value)
	}
	// The top border must be whole: the border colour runs uninterrupted
	// across the top of the box.
	st := ti.themedStyle()
	surf := canvas.NewCPUSurface(ti.Bounds().W, ti.Bounds().H)
	ti.Draw(surf)
	top := ti.Bounds().Y + ti.labelRow() + ti.verticalOffset(st)
	for x := 1; x < ti.Bounds().W-1; x++ {
		if got := surf.Image().RGBAAt(x, top); got != *st.BorderColor {
			t.Fatalf("top border interrupted at x=%d: got %v want %v", x, got, *st.BorderColor)
		}
	}
}

func TestTextInputSmallOutlinedHeightMatchesSmallFilled(t *testing.T) {
	applyDefaultTheme(t)
	mk := func(v theme.TextInputVariant) *TextInput {
		ti := NewTextInput("polish-h")
		ti.SetVariant(v)
		ti.SetSize(theme.TextInputSizeSmall)
		ti.SetLabel("Name")
		ti.SetText("Jane")
		return ti
	}
	out := mk(theme.TextInputOutlined)
	fil := mk(theme.TextInputFilled)
	mo := polishLayout(t, out, 220)
	mf := polishLayout(t, fil, 220)
	if mo.H != mf.H {
		t.Errorf("labelled Small Outlined H=%d, Small Filled H=%d", mo.H, mf.H)
	}
	un := NewTextInput("polish-unlabelled")
	un.SetVariant(theme.TextInputOutlined)
	un.SetSize(theme.TextInputSizeSmall)
	un.SetText("Jane")
	mu := polishLayout(t, un, 220)
	if want := fieldBoxFloor(theme.TextInputSizeSmall); mu.H != want {
		t.Errorf("unlabelled Small Outlined H=%d, want %d (box floor)", mu.H, want)
	}
}

func TestNumberInputSpinnerSingleDivider(t *testing.T) {
	installSpinnerIconTheme(t)
	n := NewNumberInput("polish-spinner-divider")
	n.SetVariant(theme.TextInputOutlined)
	n.SetSpinnerStyle(NumberInputSpinner)
	m := n.Measure(render.Constraints{})
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	surf := canvas.NewCPUSurface(m.W, m.H)
	n.Draw(surf)
	st := n.input.themedStyle()
	if st.BorderWidth != 1 {
		t.Fatalf("border width = %d, want 1", st.BorderWidth)
	}
	y := n.input.Bounds().Y + n.input.naturalLabelRow() + n.spinnerSide()/2
	_ = y
	// Exactly one border column at the left seam: the field's left border
	// (drawn once, over the cleared column) and the minus button's right
	// border land on the same x.
	if got := surf.Image().RGBAAt(n.input.Bounds().X, y); got != *st.BorderColor {
		t.Errorf("seam x=%d: got %v, want border colour", n.input.Bounds().X, got)
	}
	if got := surf.Image().RGBAAt(n.input.Bounds().X+1, y); got == *st.BorderColor {
		t.Errorf("second border column at x=%d: divider is two wide", n.input.Bounds().X+1)
	}
	// The right seam: the field's right border is a single column too.
	if got := surf.Image().RGBAAt(n.input.Bounds().Right()-1, y); got != *st.BorderColor {
		t.Errorf("right seam x=%d: got %v, want border colour", n.input.Bounds().Right()-1, got)
	}
	if got := surf.Image().RGBAAt(n.input.Bounds().Right()-2, y); got == *st.BorderColor {
		t.Errorf("second border column at x=%d: divider is two wide", n.input.Bounds().Right()-2)
	}
}

func TestNumberInputSpinnerDisabledStepKeepsFrame(t *testing.T) {
	installSpinnerIconTheme(t)
	n := NewNumberInput("polish-spinner-disabled")
	n.SetVariant(theme.TextInputOutlined)
	n.SetSpinnerStyle(NumberInputSpinner)
	n.Min, n.Max = 0, 10
	m := n.Measure(render.Constraints{})
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	paint := func(b *Button) *image.RGBA {
		saved := b.Bounds()
		b.Layout(render.Rect{X: 0, Y: 0, W: saved.W, H: saved.H})
		surf := canvas.NewCPUSurface(saved.W, saved.H)
		surf.FillRect(image.Rect(0, 0, saved.W, saved.H), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		b.Draw(surf)
		b.Layout(saved)
		return surf.Image()
	}
	st := n.input.themedStyle()
	// Up button at Max: same frame as enabled, dimmer glyph.
	n.SetValue(10)
	n.refreshButtonState()
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	dis := paint(n.upButton)
	centreDis := dis.RGBAAt(n.upButton.Bounds().W/2, n.upButton.Bounds().H/2)
	n.SetValue(5)
	n.refreshButtonState()
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	en := paint(n.upButton)
	centreEn := en.RGBAAt(n.upButton.Bounds().W/2, n.upButton.Bounds().H/2)
	// Frame pixels (border ring, inset 0) match.
	for _, p := range []image.Point{{0, n.upButton.Bounds().H / 2}, {n.upButton.Bounds().W - 1, n.upButton.Bounds().H / 2}, {n.upButton.Bounds().W / 2, 0}, {n.upButton.Bounds().W / 2, n.upButton.Bounds().H - 1}} {
		if dis.RGBAAt(p.X, p.Y) != en.RGBAAt(p.X, p.Y) {
			t.Errorf("up frame pixel %v differs: disabled %v, enabled %v", p, dis.RGBAAt(p.X, p.Y), en.RGBAAt(p.X, p.Y))
		}
	}
	if centreDis == centreEn {
		t.Error("disabled up glyph is not dimmed vs enabled")
	}
	// Down button at Min.
	n.SetValue(0)
	n.refreshButtonState()
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	dis = paint(n.downButton)
	n.SetValue(5)
	n.refreshButtonState()
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	en = paint(n.downButton)
	for _, p := range []image.Point{{0, n.downButton.Bounds().H / 2}, {n.downButton.Bounds().W - 1, n.downButton.Bounds().H / 2}, {n.downButton.Bounds().W / 2, 0}, {n.downButton.Bounds().W / 2, n.downButton.Bounds().H - 1}} {
		if dis.RGBAAt(p.X, p.Y) != en.RGBAAt(p.X, p.Y) {
			t.Errorf("down frame pixel %v differs: disabled %v, enabled %v", p, dis.RGBAAt(p.X, p.Y), en.RGBAAt(p.X, p.Y))
		}
	}
	_ = st
}

func TestNumberInputSpinnerOuterCornersFollowFieldShape(t *testing.T) {
	installSpinnerIconTheme(t)
	theme.Active().Tokens.Shape = render.Soft
	n := NewNumberInput("polish-spinner-corners")
	n.SetVariant(theme.TextInputOutlined)
	n.SetSpinnerStyle(NumberInputSpinner)
	m := n.Measure(render.Constraints{})
	n.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
	want := theme.ShapeRadius(n.input.Shape(), n.spinnerSide(), n.spinnerSide())
	if want == 0 {
		t.Fatal("field shape radius is 0 in test theme")
	}
	check := func(b *Button, tl, tr, bl, br int, name string) {
		st := b.resolveVisualStyle()
		if st.BorderRadiusTL != tl || st.BorderRadiusTR != tr || st.BorderRadiusBL != bl || st.BorderRadiusBR != br {
			t.Errorf("%s corners = %d,%d,%d,%d, want %d,%d,%d,%d", name, st.BorderRadiusTL, st.BorderRadiusTR, st.BorderRadiusBL, st.BorderRadiusBR, tl, tr, bl, br)
		}
	}
	check(n.downButton, want, 0, want, 0, "down")
	check(n.upButton, 0, want, 0, want, "up")
}

func TestColorFieldSwatchGap(t *testing.T) {
	applyDefaultTheme(t)
	for _, variant := range []theme.TextInputVariant{theme.TextInputBare, theme.TextInputFilled, theme.TextInputOutlined} {
		for _, token := range []bool{false, true} {
			f := NewColorField("polish-color")
			f.SetVariant(variant)
			f.SetColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff})
			if token {
				f.SetColorRef("token:Theme/Primary")
			}
			m := f.Measure(render.Constraints{MaxW: 240})
			f.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
			// Measure the swatch's right edge and the first text glyph via PaintedText.
			runs := f.input.PaintedText()
			var textBox *render.Rect
			for i := range runs {
				if runs[i].Text != "" && runs[i].Text != "#" {
					r := runs[i].Box
					textBox = &r
					break
				}
			}
			if textBox == nil {
				t.Fatalf("variant %v token=%v: no value run in %+v", variant, token, runs)
			}
			// The first glyph paints at the value-box left minus the "#"
			// width when the "#" is hidden (token), or right of the "#"
			// (hex) — both are >= GapUnitTight from the swatch's right edge
			// because the adornment carries that gap between swatch and "#".
			// The value run's Box is the content box, so measure from the
			// adornment's measured width (swatch + tight gap + "#").
			swatchRight := f.swatch.Bounds().Right()
			gap := textBox.X - swatchRight
			_ = gap
			// The "#"-to-glyph distance is flush by design; the swatch-to-
			// glyph distance includes the "#" width plus the tight gap.
			if f.hash.IsVisible() {
				gap = textBox.X - swatchRight
			} else {
				// Token: text starts at the content-box left, which sits
				// after the swatch (hidden "#" leaves the tight gap).
				gap = textBox.X - swatchRight
			}
			if want := theme.Active().Tokens.Space(theme.GapUnitTight); gap < want {
				t.Errorf("variant %v token=%v: swatch-to-text gap %d < %d (swatch right %d, text x %d)", variant, token, gap, want, swatchRight, textBox.X)
			}
		}
	}
}
